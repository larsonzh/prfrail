//go:build p134native && windows && c6slot

package adapters

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/larsonzh/prfrail/internal/evidence"
)

// This file is the P134 durability evidence producer (CONTRACTS.md §7
// 「发布耐久等级与升级条件」 + 附件 C process-kill column). It kills a real
// child process at every C6 slot publication stage for the R and C record
// classes and classifies what a reopened store sees.
//
// The injection is a process kill (TerminateProcess via os.Process.Kill): the OS
// page cache is retained, so this is visibility/arbitration evidence and NEVER
// power-loss durability. The evidence bundle produced here is the traceable
// source for the single request-completion evidence entry in
// agent_runner_replay_store_c6_evidence.go (windows && c6slot only).
//
// Environment contract:
//
//	PROOFRAIL_P134_HELPER=1   child mode (set by the matrix test when it spawns the helper)
//	PROOFRAIL_P134_CLASS      R | C
//	PROOFRAIL_P134_STAGE      target slot stage
//	PROOFRAIL_P134_ROOT       replay store root
//	PROOFRAIL_P134_MARKER     marker file the child publishes when the target stage is hit
//	PROOFRAIL_P134_ROUND      round id
//	PROOFRAIL_P134_REQUEST_ID / PROOFRAIL_P134_COMPLETION_ID
//	PROOFRAIL_P134_OUT        output directory for premise/matrix/rounds/journal
//	                          (default: t.TempDir(), test assertions only)
//	PROOFRAIL_P134_ROUNDS     rounds per cell (default 5, minimum 5)

const (
	p134HelperEnv       = "PROOFRAIL_P134_HELPER"
	p134ClassEnv        = "PROOFRAIL_P134_CLASS"
	p134StageEnv        = "PROOFRAIL_P134_STAGE"
	p134RootEnv         = "PROOFRAIL_P134_ROOT"
	p134MarkerEnv       = "PROOFRAIL_P134_MARKER"
	p134RoundEnv        = "PROOFRAIL_P134_ROUND"
	p134RequestIDEnv    = "PROOFRAIL_P134_REQUEST_ID"
	p134CompletionIDEnv = "PROOFRAIL_P134_COMPLETION_ID"
	p134OutEnv          = "PROOFRAIL_P134_OUT"
	p134RoundsEnv       = "PROOFRAIL_P134_ROUNDS"

	p134DefaultRounds       = 5
	p134MinRounds           = 5
	p134HelperBlockDuration = 5 * time.Minute
	p134StageTimeout        = 90 * time.Second
	p134ExitTimeout         = 30 * time.Second

	// p134RunID is the replay-store runId bound to every matrix store and
	// record, so prebuild-set.jsonl and the R/C payloads carry a real run
	// binding the verifier can reconcile (P134 fix round 4, HIGH).
	p134RunID = "p134-round-run"

	p134ClassRequest    = "R"
	p134ClassCompletion = "C"

	p134SlotAbsent     = "absent"
	p134SlotPublished  = "published"
	p134SlotCorruption = "corruption"
	p134SlotMissing    = "missing"
	p134SlotError      = "error"

	p134RoundOK   = "ok"
	p134RoundFail = "fail"
)

func p134Stages() []string {
	return []string{
		replaySlotStageCreated,
		replaySlotStageWritten,
		replaySlotStageDataSynced,
		replaySlotStageHeaderWritten,
		replaySlotStageHeaderSynced,
	}
}

func p134StageIndex(stage string) int {
	for index, candidate := range p134Stages() {
		if candidate == stage {
			return index
		}
	}
	return -1
}

func p134IsDecisionStage(stage string) bool {
	return stage == replaySlotStageHeaderWritten || stage == replaySlotStageHeaderSynced
}

func p134ExpectedSlotState(stage string) string {
	index := p134StageIndex(stage)
	if index < 0 {
		return ""
	}
	if index <= p134StageIndex(replaySlotStageDataSynced) {
		return p134SlotAbsent
	}
	return p134SlotPublished
}

func p134ReplayStateForSlot(class, slotState string) string {
	switch class {
	case p134ClassRequest:
		switch slotState {
		case p134SlotAbsent:
			return string(AgentRunnerReplayStateAbsent)
		case p134SlotPublished:
			return string(AgentRunnerReplayStateDispatchedUnknown)
		}
	case p134ClassCompletion:
		switch slotState {
		case p134SlotAbsent:
			return string(AgentRunnerReplayStateDispatchedUnknown)
		case p134SlotPublished:
			return string(AgentRunnerReplayStateTerminalReceiptPresent)
		}
	}
	return ""
}

func p134ExpectedReplayState(class, stage string) string {
	return p134ReplayStateForSlot(class, p134ExpectedSlotState(stage))
}

func p134TraceMatches(stage string, trace []string) bool {
	index := p134StageIndex(stage)
	if index < 0 {
		return false
	}
	expected := p134Stages()[:index+1]
	if len(trace) != len(expected) {
		return false
	}
	for i := range expected {
		if trace[i] != expected[i] {
			return false
		}
	}
	return true
}

func p134RoundsPerCell(t *testing.T) int {
	t.Helper()
	raw := strings.TrimSpace(os.Getenv(p134RoundsEnv))
	if raw == "" {
		return p134DefaultRounds
	}
	rounds, err := strconv.Atoi(raw)
	if err != nil || rounds < p134MinRounds {
		t.Fatalf("invalid %s=%q: require an integer >= %d", p134RoundsEnv, raw, p134MinRounds)
	}
	return rounds
}

func p134PremiseText(rounds int) string {
	return fmt.Sprintf("Windows host; local NTFS volume; windows && c6slot build with C6 prebuilt slots active (PrebuildReplaySlots); injection = process kill (TerminateProcess via os.Process.Kill, page cache retained), NOT power loss; record-level ~1 KiB payload; single host; N=%d rounds per cell; 10 cells (R/C record class x 5 slot stages) = %d rounds; does not cover power loss, physical hardware/firmware, other platforms, other filesystems, SMB/shared volumes, elevated runs, launch/terminal record classes, or long-term guarantees.", rounds, rounds*10)
}

func p134ClaimScope(rounds int) string {
	return fmt.Sprintf("within premise P (Windows host, local NTFS volume, windows && c6slot build with prebuilt slots active, process kill with page cache retained (not power loss), record-level ~1 KiB payload, single host, N=%d per cell): no counterexample observed in the allowed set, the slot header-commit mechanism demonstrably executed in the decision cells, and the device demonstrated discrimination; not a long-term guarantee, not power-loss durability, and not a claim about other platforms, filesystems, payload sizes or record classes (launch/terminal not covered)", rounds)
}

func p134DigestBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func p134MustPayload(t *testing.T, record any) ([]byte, string) {
	t.Helper()
	canonical, err := evidence.EncodeCanonical(record)
	if err != nil {
		t.Fatalf("encode canonical payload: %v", err)
	}
	payload := append(canonical, '\n')
	return payload, p134DigestBytes(payload)
}

// p134RequestRecord builds the request record bound to p134RunID so the
// prebuild set, the slot payload and round.json all carry the same run binding.
func p134RequestRecord(t *testing.T, requestID string) AgentRunnerRequestRecord {
	t.Helper()
	body := agentRunnerRequest(requestID)
	body.RunID = p134RunID
	record, err := NewAgentRunnerRequestRecord(body)
	if err != nil {
		t.Fatalf("new p134 request record: %v", err)
	}
	return record
}

// p134CompletionRecord builds the completion record bound to the request and
// p134RunID.
func p134CompletionRecord(t *testing.T, request AgentRunnerRequestRecord, completionID string) AgentRunnerCompletionRecord {
	t.Helper()
	body := agentRunnerCompletion(completionID)
	body.RequestID = request.Request.RequestID
	body.RequestHash = request.RecordHash
	body.RunID = request.Request.RunID
	body.TaskID = request.Request.TaskID
	body.StepID = request.Request.StepID
	body.Attempt = request.Request.Attempt
	body.AdapterID = request.Request.AdapterID
	record, err := NewAgentRunnerCompletionRecord(body)
	if err != nil {
		t.Fatalf("new p134 completion record: %v", err)
	}
	return record
}

func p134FileDigestOf(snapshot p134FileSnapshot) p134FileDigest {
	return p134FileDigest{Exists: snapshot.Exists, Size: snapshot.Size, SHA256: snapshot.SHA256, Identity: snapshot.Identity}
}

func p134BuildReopenSnapshot(requestSlot, completionSlot, prebuildSet p134FileSnapshot, requestEntries, completionEntries, rootEntries []string) p134ReopenSnapshot {
	return p134ReopenSnapshot{
		RequestSlot:       p134FileDigestOf(requestSlot),
		CompletionSlot:    p134FileDigestOf(completionSlot),
		PrebuildSet:       p134FileDigestOf(prebuildSet),
		RequestEntries:    append([]string{}, requestEntries...),
		CompletionEntries: append([]string{}, completionEntries...),
		RootEntries:       append([]string{}, rootEntries...),
	}
}

func p134WriteJSON(t *testing.T, path string, value any) {
	t.Helper()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatalf("marshal %s: %v", path, err)
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create directory for %s: %v", path, err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func p134WriteFileAtomic(path string, data []byte) error {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(directory, ".p134-marker-*.tmp")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	_, writeErr := temp.Write(data)
	closeErr := temp.Close()
	if writeErr == nil {
		writeErr = closeErr
	}
	if writeErr != nil {
		_ = os.Remove(tempName)
		return writeErr
	}
	if err := os.Rename(tempName, path); err != nil {
		_ = os.Remove(tempName)
		return err
	}
	return nil
}

type p134Marker struct {
	Round     string   `json:"round"`
	Class     string   `json:"class"`
	Stage     string   `json:"stage"`
	Path      string   `json:"path"`
	Trace     []string `json:"trace"`
	Timestamp string   `json:"timestamp"`
}

type p134PlanCell struct {
	Class  string `json:"class"`
	Stage  string `json:"stage"`
	Rounds int    `json:"rounds"`
}

type p134PlanEntry struct {
	RoundID      string `json:"roundId"`
	Class        string `json:"class"`
	Stage        string `json:"stage"`
	Round        int    `json:"round"`
	RequestID    string `json:"requestId"`
	CompletionID string `json:"completionId"`
	Root         string `json:"root"`
}

type p134PlanDoc struct {
	Schema        string          `json:"schema"`
	V             int             `json:"v"`
	RoundsPerCell int             `json:"roundsPerCell"`
	Rounds        int             `json:"rounds"`
	Cells         []p134PlanCell  `json:"cells"`
	Entries       []p134PlanEntry `json:"entries"`
}

type p134CutEntry struct {
	RoundID          string `json:"roundId"`
	Class            string `json:"class"`
	Stage            string `json:"stage"`
	Round            int    `json:"round"`
	ChildPid         int    `json:"childPid"`
	StageHitAt       string `json:"stageHitAt"`
	CutAt            string `json:"cutAt"`
	ExitConfirmedAt  string `json:"exitConfirmedAt"`
	RoundCompletedAt string `json:"roundCompletedAt"`
	ExitConfirmed    bool   `json:"exitConfirmed"`
	MarkerDigest     string `json:"markerDigest"`
	MarkerStage      string `json:"markerStage"`
	StageHit         bool   `json:"stageHit"`
	TargetSlot       string `json:"targetSlot"`
}

type p134CutDoc struct {
	Schema  string         `json:"schema"`
	V       int            `json:"v"`
	Entries []p134CutEntry `json:"entries"`
}

type p134Invariants struct {
	PrebuildReopenOk          bool `json:"prebuildReopenOk"`
	SlotBytesUnchanged        bool `json:"slotBytesUnchanged"`
	PrebuildSetUnchanged      bool `json:"prebuildSetUnchanged"`
	DirectoryEntriesUnchanged bool `json:"directoryEntriesUnchanged"`
}

type p134RoundRecord struct {
	Schema                 string             `json:"schema"`
	V                      int                `json:"v"`
	RoundID                string             `json:"roundId"`
	Class                  string             `json:"class"`
	Stage                  string             `json:"stage"`
	Round                  int                `json:"round"`
	RunID                  string             `json:"runId"`
	RequestID              string             `json:"requestId"`
	CompletionID           string             `json:"completionId"`
	Root                   string             `json:"root"`
	TargetSlot             string             `json:"targetSlot"`
	StageHitAt             string             `json:"stageHitAt"`
	CutAt                  string             `json:"cutAt"`
	ExitConfirmedAt        string             `json:"exitConfirmedAt"`
	RoundCompletedAt       string             `json:"roundCompletedAt"`
	ExitConfirmed          bool               `json:"exitConfirmed"`
	MarkerFile             string             `json:"markerFile"`
	MarkerDigest           string             `json:"markerDigest"`
	MarkerStage            string             `json:"markerStage"`
	StageHit               bool               `json:"stageHit"`
	StageTrace             []string           `json:"stageTrace"`
	MechanismEvidence      bool               `json:"mechanismEvidence"`
	MechanismRequired      bool               `json:"mechanismRequired"`
	SlotState              string             `json:"slotState"`
	ReplayState            string             `json:"replayState"`
	RequestSlotState       string             `json:"requestSlotState"`
	CompletionSlotState    string             `json:"completionSlotState"`
	ExpectedSlotState      string             `json:"expectedSlotState"`
	ExpectedReplayState    string             `json:"expectedReplayState"`
	AllowedSetOk           bool               `json:"allowedSetOk"`
	StateInspectConsistent bool               `json:"stateInspectConsistent"`
	OrphanCompletion       bool               `json:"orphanCompletion"`
	Corruption             bool               `json:"corruption"`
	PayloadBytes           int                `json:"payloadBytes"`
	PayloadDigest          string             `json:"payloadDigest"`
	RequestPayloadBytes    int                `json:"requestPayloadBytes"`
	RequestPayloadDigest   string             `json:"requestPayloadDigest"`
	RequestRecordHash      string             `json:"requestRecordHash"`
	CompletionRecordHash   string             `json:"completionRecordHash"`
	ObservedPayloadDigest  string             `json:"observedPayloadDigest"`
	PayloadMatched         bool               `json:"payloadMatched"`
	Invariants             p134Invariants     `json:"invariants"`
	ReopenBefore           p134ReopenSnapshot `json:"reopenBefore"`
	ReopenAfter            p134ReopenSnapshot `json:"reopenAfter"`
	RoundVerdict           string             `json:"roundVerdict"`
	Error                  string             `json:"error"`
}

type p134ReconcileRound struct {
	RoundID           string `json:"roundId"`
	Class             string `json:"class"`
	Stage             string `json:"stage"`
	Round             int    `json:"round"`
	SlotState         string `json:"slotState"`
	ReplayState       string `json:"replayState"`
	MechanismEvidence bool   `json:"mechanismEvidence"`
	AllowedSetOk      bool   `json:"allowedSetOk"`
	RoundVerdict      string `json:"roundVerdict"`
}

type p134ReconcileSummary struct {
	Rounds                   int  `json:"rounds"`
	AllowedSetOk             bool `json:"allowedSetOk"`
	DecisionCellsMechanismOk bool `json:"decisionCellsMechanismOk"`
	DiscriminationGateOk     bool `json:"discriminationGateOk"`
	Corruption               int  `json:"corruption"`
	OrphanCompletion         int  `json:"orphanCompletion"`
	PrebuildReopenOk         bool `json:"prebuildReopenOk"`
	SlotBytesUnchanged       bool `json:"slotBytesUnchanged"`
	JournalChainOk           bool `json:"journalChainOk"`
}

type p134ReconcileDoc struct {
	Schema  string               `json:"schema"`
	V       int                  `json:"v"`
	Rounds  []p134ReconcileRound `json:"rounds"`
	Summary p134ReconcileSummary `json:"summary"`
}

type p134DiscriminationGate struct {
	Ok                         bool   `json:"ok"`
	NegativeControlTotal       int    `json:"negativeControlTotal"`
	NegativeControlLost        int    `json:"negativeControlLost"`
	NegativeControlRequiredMin int    `json:"negativeControlRequiredMin"`
	PositiveControlTotal       int    `json:"positiveControlTotal"`
	PositiveControlSurvived    int    `json:"positiveControlSurvived"`
	Note                       string `json:"note"`
}

type p134GlobalInvariants struct {
	Corruption             int  `json:"corruption"`
	OrphanCompletion       int  `json:"orphanCompletion"`
	PrebuildReopenOk       bool `json:"prebuildReopenOk"`
	SlotBytesUnchanged     bool `json:"slotBytesUnchanged"`
	StateInspectConsistent bool `json:"stateInspectConsistent"`
}

type p134VerdictDoc struct {
	Schema                   string                 `json:"schema"`
	V                        int                    `json:"v"`
	Verdict                  string                 `json:"verdict"`
	Premise                  string                 `json:"premise"`
	ClaimScope               string                 `json:"claimScope"`
	Rounds                   int                    `json:"rounds"`
	Cells                    int                    `json:"cells"`
	RoundsPerCell            int                    `json:"roundsPerCell"`
	AllowedSetOk             bool                   `json:"allowedSetOk"`
	DecisionCellsMechanismOk bool                   `json:"decisionCellsMechanismOk"`
	DiscriminationGate       p134DiscriminationGate `json:"discriminationGate"`
	GlobalInvariants         p134GlobalInvariants   `json:"globalInvariants"`
	JournalChainOk           bool                   `json:"journalChainOk"`
	Counterexamples          int                    `json:"counterexamples"`
	Failures                 []string               `json:"failures"`
}

type p134PremiseDoc struct {
	Schema                 string   `json:"schema"`
	V                      int      `json:"v"`
	PremiseID              string   `json:"premiseId"`
	PremiseText            string   `json:"premiseText"`
	Host                   string   `json:"host"`
	OS                     string   `json:"os"`
	GOOS                   string   `json:"goos"`
	GOARCH                 string   `json:"goarch"`
	GoVersion              string   `json:"goVersion"`
	OSVersion              string   `json:"osVersion"`
	VolumeRoot             string   `json:"volumeRoot"`
	DriveType              string   `json:"driveType"`
	FileSystem             string   `json:"fileSystem"`
	BuildTags              []string `json:"buildTags"`
	Mechanism              string   `json:"mechanism"`
	InjectionMethod        string   `json:"injectionMethod"`
	InjectionDetail        string   `json:"injectionDetail"`
	RecordClass            string   `json:"recordClass"`
	Cells                  int      `json:"cells"`
	RoundsPerCell          int      `json:"roundsPerCell"`
	Rounds                 int      `json:"rounds"`
	SingleHost             bool     `json:"singleHost"`
	Probes                 int      `json:"probes"`
	RequestPayloadBytes    int      `json:"requestPayloadBytes"`
	CompletionPayloadBytes int      `json:"completionPayloadBytes"`
	PayloadBytes           int      `json:"payloadBytes"`
	Boundary               string   `json:"boundary"`
}

type p134JournalBody struct {
	Schema           string  `json:"schema"`
	V                int     `json:"v"`
	RoundID          string  `json:"roundId"`
	Class            string  `json:"class"`
	Stage            string  `json:"stage"`
	Round            int     `json:"round"`
	RequestID        string  `json:"requestId"`
	StageHitAt       string  `json:"stageHitAt"`
	CutAt            string  `json:"cutAt"`
	ExitConfirmedAt  string  `json:"exitConfirmedAt"`
	RoundCompletedAt string  `json:"roundCompletedAt"`
	ExitConfirmed    bool    `json:"exitConfirmed"`
	MarkerDigest     string  `json:"markerDigest"`
	SlotState        string  `json:"slotState"`
	ReplayState      string  `json:"replayState"`
	Result           string  `json:"result"`
	PrevHash         *string `json:"prevHash"`
}

// p134FileIdentity is the durable Windows file identity of one file: volume
// serial, file index high/low and creation time. Two files with the same bytes,
// size, name and creation time but a different file index are different file
// objects; the verifier requires the before/after reopen identities to agree.
type p134FileIdentity struct {
	VolumeSerial  uint32 `json:"volumeSerial"`
	FileIndexHigh uint32 `json:"fileIndexHigh"`
	FileIndexLow  uint32 `json:"fileIndexLow"`
	CreationTime  int64  `json:"creationTime"`
}

func p134IdentityEqual(left, right p134FileIdentity) bool {
	return left.VolumeSerial == right.VolumeSerial &&
		left.FileIndexHigh == right.FileIndexHigh &&
		left.FileIndexLow == right.FileIndexLow &&
		left.CreationTime == right.CreationTime
}

func p134IdentityPresent(identity p134FileIdentity) bool {
	return identity.VolumeSerial != 0 && identity.CreationTime != 0 &&
		(identity.FileIndexHigh != 0 || identity.FileIndexLow != 0)
}

// p134FileDigest is the verifier-comparable digest of one on-disk file
// snapshot: existence, byte size, SHA-256 and the durable file identity. The
// verifier recomputes the bytes/digest from the current disk and reconciles the
// recorded identity across reopen instead of trusting the invariant booleans.
type p134FileDigest struct {
	Exists   bool             `json:"exists"`
	Size     int64            `json:"size"`
	SHA256   string           `json:"sha256"`
	Identity p134FileIdentity `json:"identity"`
}

// p134ReopenSnapshot is the before/after reopen snapshot of one round root:
// both R/C slot files, prebuild-set.jsonl and every directory entry list.
type p134ReopenSnapshot struct {
	RequestSlot       p134FileDigest `json:"requestSlot"`
	CompletionSlot    p134FileDigest `json:"completionSlot"`
	PrebuildSet       p134FileDigest `json:"prebuildSet"`
	RequestEntries    []string       `json:"requestEntries"`
	CompletionEntries []string       `json:"completionEntries"`
	RootEntries       []string       `json:"rootEntries"`
}

type p134FileSnapshot struct {
	Exists               bool             `json:"exists"`
	Size                 int64            `json:"size"`
	SHA256               string           `json:"sha256"`
	Identity             p134FileIdentity `json:"identity"`
	CreationTimeUnixNano int64            `json:"creationTimeUnixNano"`
	ModTimeUnixNano      int64            `json:"modTimeUnixNano"`
}

// p134SnapshotFile captures the existence, size/modtime/creation time, SHA-256
// bytes and durable file identity of path from ONE open file handle (P134 fix
// round 6, MEDIUM). Reading the metadata, the bytes and the identity from the
// same handle object closes the TOCTOU gap where a replacement between two
// path-based reads could attribute the old bytes' digest to the new file
// object (or vice versa).
func p134SnapshotFile(path string) (p134FileSnapshot, error) {
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return p134FileSnapshot{}, nil
	}
	if err != nil {
		return p134FileSnapshot{}, err
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return p134FileSnapshot{}, err
	}
	var native syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(syscall.Handle(file.Fd()), &native); err != nil {
		return p134FileSnapshot{}, fmt.Errorf("read file identity of %s: %w", path, err)
	}
	identity := p134FileIdentity{
		VolumeSerial:  native.VolumeSerialNumber,
		FileIndexHigh: native.FileIndexHigh,
		FileIndexLow:  native.FileIndexLow,
		CreationTime:  int64(native.CreationTime.HighDateTime)<<32 | int64(native.CreationTime.LowDateTime),
	}
	if !p134IdentityPresent(identity) {
		return p134FileSnapshot{}, fmt.Errorf("file identity of %s is incomplete: %+v", path, identity)
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return p134FileSnapshot{}, err
	}
	snapshot := p134FileSnapshot{
		Exists:          true,
		Size:            info.Size(),
		SHA256:          p134DigestBytes(data),
		Identity:        identity,
		ModTimeUnixNano: info.ModTime().UnixNano(),
	}
	if windowsInfo, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		snapshot.CreationTimeUnixNano = windowsInfo.CreationTime.Nanoseconds()
	}
	return snapshot, nil
}

func p134SnapshotChanged(before, after p134FileSnapshot) bool {
	return before.Exists != after.Exists || before.Size != after.Size ||
		before.SHA256 != after.SHA256 || before.CreationTimeUnixNano != after.CreationTimeUnixNano ||
		!p134IdentityEqual(before.Identity, after.Identity)
}

func p134DirEntries(directory string) ([]string, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names, nil
}

type p134SlotObservation struct {
	State         string
	Payload       []byte
	PayloadDigest string
	ErrorText     string
}

func p134ObserveSlot(path string) p134SlotObservation {
	payload, state, err := inspectReplaySlot(path)
	if err == nil {
		switch state {
		case replaySlotStateEmpty:
			return p134SlotObservation{State: p134SlotAbsent}
		case replaySlotStatePublished:
			return p134SlotObservation{State: p134SlotPublished, Payload: payload, PayloadDigest: p134DigestBytes(payload)}
		default:
			return p134SlotObservation{State: p134SlotError, ErrorText: fmt.Sprintf("unknown replaySlotState %d", state)}
		}
	}
	if errors.Is(err, fs.ErrNotExist) {
		return p134SlotObservation{State: p134SlotMissing, ErrorText: err.Error()}
	}
	if errors.Is(err, ErrAgentRunnerReplayStoreCorruption) {
		return p134SlotObservation{State: p134SlotCorruption, ErrorText: err.Error()}
	}
	return p134SlotObservation{State: p134SlotError, ErrorText: err.Error()}
}

// TestP134NativeDurabilityHelper is the child half. It runs only when the
// matrix test spawns the test binary with PROOFRAIL_P134_HELPER=1.
func TestP134NativeDurabilityHelper(t *testing.T) {
	if os.Getenv(p134HelperEnv) != "1" {
		t.Skip("the P134 helper runs only when the matrix test spawns it")
	}
	p134RunChildHelper(t)
}

func p134RunChildHelper(t *testing.T) {
	t.Helper()
	class := strings.TrimSpace(os.Getenv(p134ClassEnv))
	stage := strings.TrimSpace(os.Getenv(p134StageEnv))
	root := strings.TrimSpace(os.Getenv(p134RootEnv))
	markerPath := strings.TrimSpace(os.Getenv(p134MarkerEnv))
	roundID := strings.TrimSpace(os.Getenv(p134RoundEnv))
	requestID := strings.TrimSpace(os.Getenv(p134RequestIDEnv))
	completionID := strings.TrimSpace(os.Getenv(p134CompletionIDEnv))
	if class != p134ClassRequest && class != p134ClassCompletion {
		t.Fatalf("unknown %s=%q", p134ClassEnv, class)
	}
	if p134StageIndex(stage) < 0 {
		t.Fatalf("unknown %s=%q", p134StageEnv, stage)
	}
	if root == "" || markerPath == "" || roundID == "" || requestID == "" || completionID == "" {
		t.Fatal("P134 helper requires root, marker, round, requestId and completionId")
	}
	store, err := newAgentRunnerReplayStoreAt(root)
	if err != nil {
		t.Fatalf("helper construct replay store: %v", err)
	}
	store.runID = p134RunID
	if got := store.PublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("helper store durability before prebuild = %s, want unproven on the c6slot build", got)
	}
	if err := store.PrebuildReplaySlots([]string{requestID}); err != nil {
		t.Fatalf("helper prebuild replay slots: %v", err)
	}
	if !store.slotsActive {
		t.Fatal("helper prebuild did not activate the slot path")
	}
	if got := store.PublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("helper store durability after prebuild = %s, want proven on the c6slot build", got)
	}
	request := p134RequestRecord(t, requestID)
	var completion AgentRunnerCompletionRecord
	if class == p134ClassCompletion {
		completion = p134CompletionRecord(t, request, completionID)
	}
	var trace []string
	replayStorePublishStageHook = func(current string, path string) {
		trace = append(trace, current)
		if current != stage {
			return
		}
		marker := p134Marker{
			Round:     roundID,
			Class:     class,
			Stage:     current,
			Path:      path,
			Trace:     append([]string{}, trace...),
			Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		}
		encoded, err := json.Marshal(marker)
		if err != nil {
			panic(err)
		}
		if err := p134WriteFileAtomic(markerPath, append(encoded, '\n')); err != nil {
			panic(err)
		}
		// The parent kills this process while it waits here. A bare sleep keeps the
		// runtime deadlock detector quiet (A7 lesson) and bounds a missed kill.
		time.Sleep(p134HelperBlockDuration)
	}
	switch class {
	case p134ClassRequest:
		if _, err := store.RecordRequest(request); err != nil {
			t.Fatalf("helper RecordRequest: %v", err)
		}
		t.Fatalf("helper returned from RecordRequest without stopping at stage %s", stage)
	case p134ClassCompletion:
		if _, err := store.RecordCompletion(request, completion); err != nil {
			t.Fatalf("helper RecordCompletion: %v", err)
		}
		t.Fatalf("helper returned from RecordCompletion without stopping at stage %s", stage)
	}
}

// p134WaitOutcome is the explicit wait result of one helper process. waited
// reports that Wait returned (so the os/exec output copier goroutines have
// joined and the shared output buffer may be read); exitConfirmed is true only
// when Wait returned with a non-nil ProcessState that reports exit and the Wait
// error is either nil or the expected *exec.ExitError from the kill path.
type p134WaitOutcome struct {
	waited        bool
	exitConfirmed bool
	err           error
}

// p134ClassifyWaitOutcome classifies one Wait result. A non-ExitError wait
// failure or a nil ProcessState is never a confirmed exit: it is surfaced as an
// explicit error instead of being discarded (P134 fix round 5, MEDIUM).
func p134ClassifyWaitOutcome(waitErr error, state *os.ProcessState) p134WaitOutcome {
	if state == nil {
		return p134WaitOutcome{waited: true, err: fmt.Errorf("wait returned without a process state: %v", waitErr)}
	}
	if !state.Exited() {
		return p134WaitOutcome{waited: true, err: fmt.Errorf("process state does not report a completed exit: %v", waitErr)}
	}
	if waitErr != nil {
		var exitErr *exec.ExitError
		if !errors.As(waitErr, &exitErr) {
			return p134WaitOutcome{waited: true, err: fmt.Errorf("wait failed: %w", waitErr)}
		}
	}
	return p134WaitOutcome{waited: true, exitConfirmed: true}
}

// p134WaitProcessConfirmed waits for the killed helper to be reaped inside
// timeout and reports the explicit wait outcome. A timeout always fails the
// round: an unreaped child leaves the kill step unproven, and Wait has not
// returned so the shared output buffer must not be read. On the success branch
// Wait has joined the stdout/stderr copier goroutines, so callers may read the
// output buffer after this returns.
func p134WaitProcessConfirmed(cmd *exec.Cmd, waitCh <-chan error, timeout time.Duration) p134WaitOutcome {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case waitErr := <-waitCh:
		return p134ClassifyWaitOutcome(waitErr, cmd.ProcessState)
	case <-timer.C:
		return p134WaitOutcome{err: fmt.Errorf("timed out after %s waiting for the helper to exit", timeout)}
	}
}

func p134AppendJournal(t *testing.T, path, prev string, record p134RoundRecord) string {
	t.Helper()
	var prevField *string
	if prev != "" {
		value := prev
		prevField = &value
	}
	body := p134JournalBody{
		Schema:           "p134-journal",
		V:                1,
		RoundID:          record.RoundID,
		Class:            record.Class,
		Stage:            record.Stage,
		Round:            record.Round,
		RequestID:        record.RequestID,
		StageHitAt:       record.StageHitAt,
		CutAt:            record.CutAt,
		ExitConfirmedAt:  record.ExitConfirmedAt,
		RoundCompletedAt: record.RoundCompletedAt,
		ExitConfirmed:    record.ExitConfirmed,
		MarkerDigest:     record.MarkerDigest,
		SlotState:        record.SlotState,
		ReplayState:      record.ReplayState,
		Result:           record.RoundVerdict,
		PrevHash:         prevField,
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal journal body: %v", err)
	}
	hashedText := string(encoded)
	prefix := "null"
	if prev != "" {
		prefix = prev
	}
	sum := sha256.Sum256(append([]byte(prefix), []byte(hashedText)...))
	hash := hex.EncodeToString(sum[:])
	line := hashedText[:len(hashedText)-1] + `,"recordHash":"` + hash + `"}`
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open journal: %v", err)
	}
	if _, err := file.WriteString(line + "\n"); err != nil {
		_ = file.Close()
		t.Fatalf("append journal: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close journal: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read journal back: %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) == 0 || lines[len(lines)-1] != line {
		t.Fatalf("journal read-back did not match the appended line")
	}
	return hash
}

func p134VerifyJournalChain(path string, expected []p134RoundRecord) (bool, string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err.Error()
	}
	text := string(data)
	if !strings.HasSuffix(text, "\n") {
		return false, "journal does not end with a newline"
	}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	if len(lines) != len(expected) {
		return false, fmt.Sprintf("journal has %d lines, want %d", len(lines), len(expected))
	}
	prev := "null"
	const marker = `,"recordHash":"`
	for index, line := range lines {
		hashIndex := strings.LastIndex(line, marker)
		if hashIndex < 0 {
			return false, fmt.Sprintf("journal line %d has no recordHash field", index+1)
		}
		hashedText := line[:hashIndex] + "}"
		tail := line[hashIndex+len(marker):]
		if !strings.HasSuffix(tail, `"}`) {
			return false, fmt.Sprintf("journal line %d has a malformed recordHash tail", index+1)
		}
		stored := strings.TrimSuffix(tail, `"}`)
		if len(stored) != 64 {
			return false, fmt.Sprintf("journal line %d recordHash length = %d, want 64", index+1, len(stored))
		}
		reconstructed := hashedText[:len(hashedText)-1] + marker + stored + `"}`
		if reconstructed != line {
			return false, fmt.Sprintf("journal line %d is not canonical", index+1)
		}
		sum := sha256.Sum256(append([]byte(prev), []byte(hashedText)...))
		if hex.EncodeToString(sum[:]) != stored {
			return false, fmt.Sprintf("journal line %d recordHash mismatch", index+1)
		}
		var body p134JournalBody
		if err := json.Unmarshal([]byte(hashedText), &body); err != nil {
			return false, fmt.Sprintf("journal line %d decode failed: %v", index+1, err)
		}
		bodyPrev := "null"
		if body.PrevHash != nil {
			bodyPrev = *body.PrevHash
		}
		if bodyPrev != prev {
			return false, fmt.Sprintf("journal line %d prevHash discontinuity", index+1)
		}
		round := expected[index]
		if body.RoundID != round.RoundID || body.Class != round.Class || body.Stage != round.Stage ||
			body.Round != round.Round || body.RequestID != round.RequestID ||
			body.StageHitAt != round.StageHitAt || body.CutAt != round.CutAt ||
			body.ExitConfirmedAt != round.ExitConfirmedAt || body.RoundCompletedAt != round.RoundCompletedAt ||
			body.ExitConfirmed != round.ExitConfirmed ||
			body.MarkerDigest != round.MarkerDigest || body.SlotState != round.SlotState ||
			body.ReplayState != round.ReplayState || body.Result != round.RoundVerdict {
			return false, fmt.Sprintf("journal line %d disagrees with round %s", index+1, round.RoundID)
		}
		prev = stored
	}
	return true, ""
}

func p134RunRound(t *testing.T, out string, entry p134PlanEntry) (p134RoundRecord, p134CutEntry) {
	t.Helper()
	roundDir := filepath.Join(out, "rounds", entry.RoundID)
	root := filepath.Join(roundDir, "root")
	markerPath := filepath.Join(roundDir, "marker.json")
	requestPath := filepath.Join(root, "requests", "request."+entry.RequestID+".jsonl")
	completionPath := filepath.Join(root, "completions", "completion."+entry.RequestID+".jsonl")
	prebuildSetPath := filepath.Join(root, agentRunnerReplayPrebuildSetFileName)

	request := p134RequestRecord(t, entry.RequestID)
	var completion AgentRunnerCompletionRecord
	if entry.Class == p134ClassCompletion {
		completion = p134CompletionRecord(t, request, entry.CompletionID)
	}
	requestPayload, requestPayloadDigest := p134MustPayload(t, request)
	completionRecordHash := ""
	targetPayload, targetPayloadDigest := requestPayload, requestPayloadDigest
	targetSlotRelative := filepath.ToSlash(filepath.Join("requests", "request."+entry.RequestID+".jsonl"))
	expectedTargetPath := requestPath
	if entry.Class == p134ClassCompletion {
		completionPayload, completionPayloadDigest := p134MustPayload(t, completion)
		completionRecordHash = completion.RecordHash
		targetPayload, targetPayloadDigest = completionPayload, completionPayloadDigest
		targetSlotRelative = filepath.ToSlash(filepath.Join("completions", "completion."+entry.RequestID+".jsonl"))
		expectedTargetPath = completionPath
	}

	record := p134RoundRecord{
		Schema:               "p134-round",
		V:                    1,
		RoundID:              entry.RoundID,
		Class:                entry.Class,
		Stage:                entry.Stage,
		Round:                entry.Round,
		RunID:                p134RunID,
		RequestID:            entry.RequestID,
		CompletionID:         entry.CompletionID,
		Root:                 filepath.ToSlash(filepath.Join("rounds", entry.RoundID, "root")),
		TargetSlot:           targetSlotRelative,
		MarkerFile:           "marker.json",
		MechanismRequired:    p134IsDecisionStage(entry.Stage),
		ExpectedSlotState:    p134ExpectedSlotState(entry.Stage),
		ExpectedReplayState:  p134ExpectedReplayState(entry.Class, entry.Stage),
		PayloadBytes:         len(targetPayload),
		PayloadDigest:        targetPayloadDigest,
		RequestPayloadBytes:  len(requestPayload),
		RequestPayloadDigest: requestPayloadDigest,
		RequestRecordHash:    request.RecordHash,
		CompletionRecordHash: completionRecordHash,
		RoundVerdict:         p134RoundFail,
	}
	cut := p134CutEntry{
		RoundID:    entry.RoundID,
		Class:      entry.Class,
		Stage:      entry.Stage,
		Round:      entry.Round,
		TargetSlot: targetSlotRelative,
	}
	problems := make([]string, 0, 12)
	if err := os.MkdirAll(root, 0o755); err != nil {
		record.Error = err.Error()
		return record, cut
	}

	// C rounds: the parent prebuilds and publishes R before the child is spawned,
	// so the child's measured publication is the completion slot only.
	if entry.Class == p134ClassCompletion {
		setup, err := newAgentRunnerReplayStoreAt(root)
		if err != nil {
			record.Error = "setup store: " + err.Error()
			return record, cut
		}
		setup.runID = p134RunID
		if err := setup.PrebuildReplaySlots([]string{entry.RequestID}); err != nil {
			record.Error = "setup prebuild: " + err.Error()
			return record, cut
		}
		decision, err := setup.RecordRequest(request)
		if err != nil || decision != AgentRunnerReplayDecisionFirstDispatch {
			record.Error = fmt.Sprintf("setup RecordRequest decision=%s err=%v", decision, err)
			return record, cut
		}
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestP134NativeDurabilityHelper$", "-test.v")
	cmd.Env = append(os.Environ(),
		p134HelperEnv+"=1",
		p134ClassEnv+"="+entry.Class,
		p134StageEnv+"="+entry.Stage,
		p134RootEnv+"="+root,
		p134MarkerEnv+"="+markerPath,
		p134RoundEnv+"="+entry.RoundID,
		p134RequestIDEnv+"="+entry.RequestID,
		p134CompletionIDEnv+"="+entry.CompletionID,
	)
	var helperOutput bytes.Buffer
	cmd.Stdout = &helperOutput
	cmd.Stderr = &helperOutput
	if err := cmd.Start(); err != nil {
		record.Error = "start helper: " + err.Error()
		return record, cut
	}
	childPid := cmd.Process.Pid
	waitCh := make(chan error, 1)
	go func() { waitCh <- cmd.Wait() }()
	deadline := time.Now().Add(p134StageTimeout)
	var markerRaw []byte
	for {
		data, readErr := os.ReadFile(markerPath)
		if readErr == nil && len(data) > 0 {
			markerRaw = data
			break
		}
		select {
		case waitErr := <-waitCh:
			record.Error = fmt.Sprintf("helper exited before stage %s: %v; output: %s", entry.Stage, waitErr, helperOutput.String())
			return record, cut
		default:
		}
		if time.Now().After(deadline) {
			timeoutAt := time.Now().UTC().Format(time.RFC3339Nano)
			record.CutAt = timeoutAt
			cut.CutAt = timeoutAt
			killErr := cmd.Process.Kill()
			outcome := p134WaitProcessConfirmed(cmd, waitCh, p134ExitTimeout)
			exitConfirmed := outcome.exitConfirmed
			record.ExitConfirmed = exitConfirmed
			cut.ExitConfirmed = exitConfirmed
			if exitConfirmed {
				exitAt := time.Now().UTC().Format(time.RFC3339Nano)
				record.ExitConfirmedAt = exitAt
				cut.ExitConfirmedAt = exitAt
			}
			errorText := fmt.Sprintf("helper did not reach stage %s within %s (exitConfirmed=%t", entry.Stage, p134StageTimeout, exitConfirmed)
			if killErr != nil {
				errorText += "; kill: " + killErr.Error()
			}
			if outcome.err != nil {
				errorText += "; wait: " + outcome.err.Error()
			}
			errorText += ")"
			// Only read the shared output buffer after Wait returned: Wait joins
			// the stdout/stderr copier goroutines. On a wait timeout do not read.
			if outcome.waited {
				errorText += "; output: " + helperOutput.String()
			}
			record.Error = errorText
			return record, cut
		}
		time.Sleep(5 * time.Millisecond)
	}
	cutAt := time.Now().UTC().Format(time.RFC3339Nano)
	record.CutAt = cutAt
	cut.CutAt = cutAt
	killErr := cmd.Process.Kill()
	outcome := p134WaitProcessConfirmed(cmd, waitCh, p134ExitTimeout)
	exitConfirmed := outcome.exitConfirmed
	record.ExitConfirmed = exitConfirmed
	cut.ExitConfirmed = exitConfirmed
	exitConfirmedAt := ""
	if exitConfirmed {
		exitConfirmedAt = time.Now().UTC().Format(time.RFC3339Nano)
		record.ExitConfirmedAt = exitConfirmedAt
		cut.ExitConfirmedAt = exitConfirmedAt
	}
	// Wait returned means the copier goroutines joined; reading or writing the
	// shared buffer is only safe on that branch. A timed-out wait never reads it.
	if outcome.waited {
		_ = os.WriteFile(filepath.Join(roundDir, "helper-output.txt"), helperOutput.Bytes(), 0o644)
	}
	if killErr != nil {
		record.Error = "kill helper: " + killErr.Error()
		record.RoundVerdict = p134RoundFail
		return record, cut
	}
	if outcome.err != nil {
		record.Error = "wait helper: " + outcome.err.Error()
		record.RoundVerdict = p134RoundFail
		return record, cut
	}
	if !exitConfirmed {
		record.Error = fmt.Sprintf("helper did not exit within %s after kill", p134ExitTimeout)
		record.RoundVerdict = p134RoundFail
		return record, cut
	}

	var marker p134Marker
	if err := json.Unmarshal(markerRaw, &marker); err != nil {
		record.Error = fmt.Sprintf("decode marker: %v", err)
		return record, cut
	}
	markerDigest := p134DigestBytes(markerRaw)
	cut.ChildPid = childPid
	cut.MarkerDigest = markerDigest
	cut.MarkerStage = marker.Stage
	record.MarkerDigest = markerDigest
	record.MarkerStage = marker.Stage
	record.StageTrace = append([]string{}, marker.Trace...)
	record.MechanismEvidence = p134TraceMatches(entry.Stage, marker.Trace)
	markerMatch := marker.Round == entry.RoundID && marker.Class == entry.Class &&
		marker.Stage == entry.Stage && filepath.Clean(marker.Path) == filepath.Clean(expectedTargetPath)
	cut.StageHit = markerMatch
	record.StageHit = markerMatch
	if !markerMatch {
		record.Error = fmt.Sprintf("marker mismatch: got round=%s class=%s stage=%s path=%s", marker.Round, marker.Class, marker.Stage, marker.Path)
		return record, cut
	}
	stageHitTicks, stageHitErr := time.Parse(time.RFC3339Nano, marker.Timestamp)
	cutTicks, cutErr := time.Parse(time.RFC3339Nano, cutAt)
	exitTicks, exitErr := time.Parse(time.RFC3339Nano, exitConfirmedAt)
	if stageHitErr != nil || cutErr != nil || exitErr != nil || stageHitTicks.After(cutTicks) || cutTicks.After(exitTicks) {
		record.Error = fmt.Sprintf("kill timing order invalid: stageHitAt=%s cutAt=%s exitConfirmedAt=%s", marker.Timestamp, cutAt, exitConfirmedAt)
		record.RoundVerdict = p134RoundFail
		return record, cut
	}
	record.StageHitAt = marker.Timestamp
	cut.StageHitAt = marker.Timestamp

	// Snapshots before the reopen: constructor, prebuild verification and
	// observation must not rewrite any slot byte or recreate a directory entry.
	preRequestSlot, err := p134SnapshotFile(requestPath)
	if err != nil {
		record.Error = "snapshot request slot: " + err.Error()
		return record, cut
	}
	preCompletionSlot, err := p134SnapshotFile(completionPath)
	if err != nil {
		record.Error = "snapshot completion slot: " + err.Error()
		return record, cut
	}
	prePrebuildSet, err := p134SnapshotFile(prebuildSetPath)
	if err != nil {
		record.Error = "snapshot prebuild set: " + err.Error()
		return record, cut
	}
	preRequestEntries, err := p134DirEntries(filepath.Join(root, "requests"))
	if err != nil {
		record.Error = "list requests entries: " + err.Error()
		return record, cut
	}
	preCompletionEntries, err := p134DirEntries(filepath.Join(root, "completions"))
	if err != nil {
		record.Error = "list completions entries: " + err.Error()
		return record, cut
	}
	preRootEntries, err := p134DirEntries(root)
	if err != nil {
		record.Error = "list root entries: " + err.Error()
		return record, cut
	}
	record.ReopenBefore = p134BuildReopenSnapshot(preRequestSlot, preCompletionSlot, prePrebuildSet, preRequestEntries, preCompletionEntries, preRootEntries)

	reopened, reopenErr := newAgentRunnerReplayStoreAt(root)
	if reopenErr != nil {
		record.Error = "reopen store: " + reopenErr.Error()
		return record, cut
	}
	reopened.runID = p134RunID
	if got := reopened.PublicationDurability(); got != PublishDurabilityUnproven {
		record.Error = fmt.Sprintf("reopened store durability before prebuild = %s, want unproven", got)
		return record, cut
	}
	prebuildErr := reopened.PrebuildReplaySlots([]string{entry.RequestID})
	if prebuildErr != nil {
		problems = append(problems, "reopen prebuild verification failed: "+prebuildErr.Error())
	} else if got := reopened.PublicationDurability(); got != PublishDurabilityProven {
		problems = append(problems, fmt.Sprintf("reopened store durability after prebuild = %s, want proven", got))
	}

	postRequestSlot, err := p134SnapshotFile(requestPath)
	if err != nil {
		record.Error = "snapshot request slot after reopen: " + err.Error()
		return record, cut
	}
	postCompletionSlot, err := p134SnapshotFile(completionPath)
	if err != nil {
		record.Error = "snapshot completion slot after reopen: " + err.Error()
		return record, cut
	}
	postPrebuildSet, err := p134SnapshotFile(prebuildSetPath)
	if err != nil {
		record.Error = "snapshot prebuild set after reopen: " + err.Error()
		return record, cut
	}
	postRequestEntries, err := p134DirEntries(filepath.Join(root, "requests"))
	if err != nil {
		record.Error = "list requests entries after reopen: " + err.Error()
		return record, cut
	}
	postCompletionEntries, err := p134DirEntries(filepath.Join(root, "completions"))
	if err != nil {
		record.Error = "list completions entries after reopen: " + err.Error()
		return record, cut
	}
	postRootEntries, err := p134DirEntries(root)
	if err != nil {
		record.Error = "list root entries after reopen: " + err.Error()
		return record, cut
	}
	record.ReopenAfter = p134BuildReopenSnapshot(postRequestSlot, postCompletionSlot, postPrebuildSet, postRequestEntries, postCompletionEntries, postRootEntries)
	// The reopen must observe the SAME file objects on the same volume, not
	// merely identical bytes/timestamps: require the durable file identity to be
	// present and equal before and after the reopen for every recorded file.
	if !p134IdentityEqual(preRequestSlot.Identity, postRequestSlot.Identity) {
		problems = append(problems, fmt.Sprintf("request slot file identity changed across reopen (before=%+v after=%+v)", preRequestSlot.Identity, postRequestSlot.Identity))
	}
	if !p134IdentityEqual(preCompletionSlot.Identity, postCompletionSlot.Identity) {
		problems = append(problems, fmt.Sprintf("completion slot file identity changed across reopen (before=%+v after=%+v)", preCompletionSlot.Identity, postCompletionSlot.Identity))
	}
	if !p134IdentityEqual(prePrebuildSet.Identity, postPrebuildSet.Identity) {
		problems = append(problems, fmt.Sprintf("prebuild-set file identity changed across reopen (before=%+v after=%+v)", prePrebuildSet.Identity, postPrebuildSet.Identity))
	}
	record.Invariants = p134Invariants{
		PrebuildReopenOk:          prebuildErr == nil,
		PrebuildSetUnchanged:      !p134SnapshotChanged(prePrebuildSet, postPrebuildSet),
		SlotBytesUnchanged:        !p134SnapshotChanged(preRequestSlot, postRequestSlot) && !p134SnapshotChanged(preCompletionSlot, postCompletionSlot),
		DirectoryEntriesUnchanged: slices.Equal(preRequestEntries, postRequestEntries) && slices.Equal(preCompletionEntries, postCompletionEntries) && slices.Equal(preRootEntries, postRootEntries),
	}

	requestObs := p134ObserveSlot(requestPath)
	completionObs := p134ObserveSlot(completionPath)
	targetObs := requestObs
	if entry.Class == p134ClassCompletion {
		targetObs = completionObs
	}
	record.RequestSlotState = requestObs.State
	record.CompletionSlotState = completionObs.State
	record.SlotState = targetObs.State
	if targetObs.State == p134SlotPublished {
		record.ObservedPayloadDigest = targetObs.PayloadDigest
	}
	record.Corruption = requestObs.State == p134SlotCorruption || requestObs.State == p134SlotError || requestObs.State == p134SlotMissing ||
		completionObs.State == p134SlotCorruption || completionObs.State == p134SlotError || completionObs.State == p134SlotMissing
	record.OrphanCompletion = completionObs.State == p134SlotPublished && requestObs.State != p134SlotPublished

	payloadMatched := true
	switch targetObs.State {
	case p134SlotPublished:
		payloadMatched = bytes.Equal(targetObs.Payload, targetPayload)
	case p134SlotAbsent:
		payloadMatched = true
	default:
		payloadMatched = false
	}
	record.PayloadMatched = payloadMatched

	state, stateErr := reopened.State(entry.RequestID)
	if stateErr != nil {
		if errors.Is(stateErr, ErrAgentRunnerReplayStoreCorruption) {
			record.ReplayState = p134SlotCorruption
		} else {
			record.ReplayState = p134SlotError
		}
		record.Corruption = true
		problems = append(problems, "State failed: "+stateErr.Error())
	} else {
		record.ReplayState = string(state)
	}
	expectedReplayFromInspect := p134ReplayStateForSlot(entry.Class, targetObs.State)
	record.StateInspectConsistent = expectedReplayFromInspect != "" && record.ReplayState == expectedReplayFromInspect
	record.AllowedSetOk = targetObs.State == record.ExpectedSlotState && record.ReplayState == record.ExpectedReplayState

	if !record.MechanismEvidence {
		problems = append(problems, fmt.Sprintf("stage trace %v does not carry the complete path to %s", marker.Trace, entry.Stage))
	}
	if !record.AllowedSetOk {
		problems = append(problems, fmt.Sprintf("state outside allowed set: slot=%s replay=%s (want slot=%s replay=%s)",
			record.SlotState, record.ReplayState, record.ExpectedSlotState, record.ExpectedReplayState))
	}
	if !record.StateInspectConsistent {
		problems = append(problems, fmt.Sprintf("State %s disagrees with slot classification %s", record.ReplayState, targetObs.State))
	}
	if record.OrphanCompletion {
		problems = append(problems, "completion slot is published while the request slot is not (true orphan C)")
	}
	if record.Corruption {
		problems = append(problems, "corruption detected")
	}
	if !record.PayloadMatched {
		problems = append(problems, "published slot payload does not match the expected canonical record")
	}
	if !slices.Equal(preRequestEntries, []string{"request." + entry.RequestID + ".jsonl"}) {
		problems = append(problems, fmt.Sprintf("requests directory holds unexpected entries %v", preRequestEntries))
	}
	if !slices.Equal(preCompletionEntries, []string{"completion." + entry.RequestID + ".jsonl"}) {
		problems = append(problems, fmt.Sprintf("completions directory holds unexpected entries %v", preCompletionEntries))
	}
	if !slices.Equal(preRootEntries, []string{"completions", agentRunnerReplayPrebuildSetFileName, "requests"}) {
		problems = append(problems, fmt.Sprintf("round root holds unexpected entries %v", preRootEntries))
	}
	if !prePrebuildSet.Exists {
		problems = append(problems, "prebuild-set.jsonl is missing")
	}
	if !record.Invariants.PrebuildReopenOk {
		problems = append(problems, "reopen prebuild verification did not succeed")
	}
	if !record.Invariants.PrebuildSetUnchanged {
		problems = append(problems, "prebuild-set.jsonl changed across reopen verification")
	}
	if !record.Invariants.SlotBytesUnchanged {
		problems = append(problems, "a slot file changed across reopen verification")
	}
	if !record.Invariants.DirectoryEntriesUnchanged {
		problems = append(problems, "directory entries changed across reopen verification")
	}
	if entry.Class == p134ClassCompletion && requestObs.State != p134SlotPublished {
		problems = append(problems, "C round request slot is not published: "+requestObs.State)
	}
	if entry.Class == p134ClassRequest && completionObs.State != p134SlotAbsent {
		problems = append(problems, "R round completion slot is not absent: "+completionObs.State)
	}

	roundCompletedAt := time.Now().UTC().Format(time.RFC3339Nano)
	record.RoundCompletedAt = roundCompletedAt
	cut.RoundCompletedAt = roundCompletedAt
	exitTicks, exitErr = time.Parse(time.RFC3339Nano, exitConfirmedAt)
	completedTicks, completedErr := time.Parse(time.RFC3339Nano, roundCompletedAt)
	if exitErr != nil || completedErr != nil || exitTicks.After(completedTicks) {
		problems = append(problems, fmt.Sprintf("round completion order invalid: exitConfirmedAt=%s roundCompletedAt=%s", exitConfirmedAt, roundCompletedAt))
	}

	if len(problems) == 0 {
		record.RoundVerdict = p134RoundOK
	} else {
		record.RoundVerdict = p134RoundFail
		record.Error = strings.Join(problems, "; ")
	}
	return record, cut
}

func p134LoadRounds(out string, entries []p134PlanEntry) ([]p134RoundRecord, error) {
	records := make([]p134RoundRecord, 0, len(entries))
	for _, entry := range entries {
		path := filepath.Join(out, "rounds", entry.RoundID, "round.json")
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var record p134RoundRecord
		if err := json.Unmarshal(data, &record); err != nil {
			return nil, fmt.Errorf("decode %s: %w", path, err)
		}
		records = append(records, record)
	}
	return records, nil
}

func p134Aggregate(records []p134RoundRecord, premise p134PremiseDoc, journalOK bool, journalProblem string) p134VerdictDoc {
	doc := p134VerdictDoc{
		Schema:         "p134-matrix-verdict",
		V:              1,
		Premise:        premise.PremiseText,
		ClaimScope:     p134ClaimScope(premise.RoundsPerCell),
		Rounds:         len(records),
		Cells:          premise.Cells,
		RoundsPerCell:  premise.RoundsPerCell,
		JournalChainOk: journalOK,
		Failures:       []string{},
	}
	if journalProblem != "" {
		doc.Failures = append(doc.Failures, "journal chain: "+journalProblem)
	}
	allowedSetOK := true
	decisionMechanismOK := true
	negTotal, negLost, posTotal, posSurvived := 0, 0, 0, 0
	corruption, orphans, counterexamples := 0, 0, 0
	prebuildOK, slotBytesOK, stateConsistentOK := true, true, true
	cellCounts := map[string]int{}
	for _, record := range records {
		if record.RoundVerdict != p134RoundOK {
			doc.Failures = append(doc.Failures, fmt.Sprintf("round %s verdict is %s: %s", record.RoundID, record.RoundVerdict, record.Error))
		}
		if !record.AllowedSetOk {
			allowedSetOK = false
		}
		if p134IsDecisionStage(record.Stage) && !record.MechanismEvidence {
			decisionMechanismOK = false
		}
		if record.Corruption {
			corruption++
		}
		if record.OrphanCompletion {
			orphans++
		}
		if !record.StateInspectConsistent {
			stateConsistentOK = false
		}
		if !record.Invariants.PrebuildReopenOk {
			prebuildOK = false
		}
		if !record.Invariants.SlotBytesUnchanged || !record.Invariants.PrebuildSetUnchanged || !record.Invariants.DirectoryEntriesUnchanged {
			slotBytesOK = false
		}
		cellCounts[record.Class+"|"+record.Stage]++
		expectedSlot := p134ExpectedSlotState(record.Stage)
		expectedReplay := p134ExpectedReplayState(record.Class, record.Stage)
		inAllowed := record.SlotState == expectedSlot && record.ReplayState == expectedReplay
		if record.StageHit && record.MechanismEvidence && !inAllowed && !record.Corruption {
			counterexamples++
		}
		switch record.Stage {
		case replaySlotStageWritten, replaySlotStageDataSynced:
			negTotal++
			if record.SlotState == p134SlotAbsent && record.ReplayState == expectedReplay {
				negLost++
			}
		case replaySlotStageHeaderSynced:
			posTotal++
			if record.SlotState == p134SlotPublished && record.ReplayState == expectedReplay {
				posSurvived++
			}
		}
	}
	completeCoverage := len(records) == premise.Cells*premise.RoundsPerCell
	negCellsComplete := true
	posCellsComplete := true
	for _, class := range []string{p134ClassRequest, p134ClassCompletion} {
		for _, stage := range p134Stages() {
			if cellCounts[class+"|"+stage] != premise.RoundsPerCell {
				completeCoverage = false
				if stage == replaySlotStageWritten || stage == replaySlotStageDataSynced {
					negCellsComplete = false
				}
				if stage == replaySlotStageHeaderSynced {
					posCellsComplete = false
				}
			}
		}
	}
	gateOK := negCellsComplete && posCellsComplete &&
		negTotal == 4*premise.RoundsPerCell && negLost == negTotal && negLost >= 1 &&
		posTotal == 2*premise.RoundsPerCell && posSurvived == posTotal
	doc.DiscriminationGate = p134DiscriminationGate{
		Ok:                         gateOK,
		NegativeControlTotal:       negTotal,
		NegativeControlLost:        negLost,
		NegativeControlRequiredMin: 1,
		PositiveControlTotal:       posTotal,
		PositiveControlSurvived:    posSurvived,
		Note:                       "negative control = kill before header commit (slot-written, slot-data-synced) must lose every round; positive control = kill after slot-header-synced must survive every round",
	}
	doc.AllowedSetOk = allowedSetOK
	doc.DecisionCellsMechanismOk = decisionMechanismOK
	doc.GlobalInvariants = p134GlobalInvariants{
		Corruption:             corruption,
		OrphanCompletion:       orphans,
		PrebuildReopenOk:       prebuildOK,
		SlotBytesUnchanged:     slotBytesOK,
		StateInspectConsistent: stateConsistentOK,
	}
	doc.Counterexamples = counterexamples
	allOK := len(doc.Failures) == 0 && completeCoverage && allowedSetOK && decisionMechanismOK && gateOK &&
		corruption == 0 && orphans == 0 && prebuildOK && slotBytesOK && stateConsistentOK && journalOK && counterexamples == 0
	if !allOK && len(doc.Failures) == 0 {
		doc.Failures = append(doc.Failures, "matrix conditions are not all satisfied")
	}
	switch {
	case counterexamples > 0:
		doc.Verdict = "disproven"
	case allOK:
		doc.Verdict = "proven"
	default:
		doc.Verdict = "unresolved"
	}
	return doc
}

func p134RegistryValue(name string) string {
	output, err := exec.Command("reg", "query", `HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion`, "/v", name).CombinedOutput()
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(output))
	for index := 0; index+2 < len(fields); index++ {
		if fields[index] == name {
			return fields[index+2]
		}
	}
	return ""
}

func p134OSVersion() string {
	build := p134RegistryValue("CurrentBuild")
	display := p134RegistryValue("DisplayVersion")
	if build == "" {
		return "unknown"
	}
	if display == "" {
		return "Windows build " + build
	}
	return "Windows " + display + " build " + build
}

func TestP134NativeDurabilityMatrix(t *testing.T) {
	roundsPerCell := p134RoundsPerCell(t)
	out := strings.TrimSpace(os.Getenv(p134OutEnv))
	if out == "" {
		out = t.TempDir()
	} else {
		absolute, err := filepath.Abs(out)
		if err != nil {
			t.Fatalf("resolve %s: %v", p134OutEnv, err)
		}
		out = absolute
	}
	for _, stale := range []string{"rounds", "matrix", "premise.json", "journal.jsonl"} {
		if _, err := os.Stat(filepath.Join(out, stale)); err == nil {
			t.Fatalf("output directory %s already contains %s: use a fresh output directory", out, stale)
		}
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatalf("create output directory: %v", err)
	}
	volumePremise, volumeErr := probeP134VolumePremise(out)
	if volumeErr != nil {
		t.Fatalf("probe evidence volume premise: %v", volumeErr)
	}
	if !p134VolumePremiseSatisfied(volumePremise) {
		t.Fatalf("evidence volume %s (driveType=%s fileSystem=%s) does not satisfy premise P (local fixed drive + NTFS)",
			volumePremise.VolumeRoot, volumePremise.DriveType, volumePremise.FileSystem)
	}

	cells := make([]p134PlanCell, 0, 10)
	entries := make([]p134PlanEntry, 0, roundsPerCell*10)
	index := 0
	for _, class := range []string{p134ClassRequest, p134ClassCompletion} {
		for _, stage := range p134Stages() {
			cells = append(cells, p134PlanCell{Class: class, Stage: stage, Rounds: roundsPerCell})
			for round := 1; round <= roundsPerCell; round++ {
				index++
				roundID := fmt.Sprintf("r%03d", index)
				entries = append(entries, p134PlanEntry{
					RoundID:      roundID,
					Class:        class,
					Stage:        stage,
					Round:        round,
					RequestID:    "p134-" + strings.ToLower(roundID),
					CompletionID: "p134-c" + strings.TrimPrefix(strings.ToLower(roundID), "r"),
					Root:         filepath.ToSlash(filepath.Join("rounds", roundID, "root")),
				})
			}
		}
	}

	first := entries[0]
	requestSample := p134RequestRecord(t, first.RequestID)
	requestPayload, _ := p134MustPayload(t, requestSample)
	completionSample := p134CompletionRecord(t, requestSample, first.CompletionID)
	completionPayload, _ := p134MustPayload(t, completionSample)
	payloadBytes := len(requestPayload)
	if len(completionPayload) > payloadBytes {
		payloadBytes = len(completionPayload)
	}
	hostname, hostErr := os.Hostname()
	if hostErr != nil {
		hostname = "unknown"
	}
	premise := p134PremiseDoc{
		Schema:                 "p134-premise",
		V:                      1,
		PremiseID:              "P134-C6-WINDOWS-PROCESS-KILL",
		PremiseText:            p134PremiseText(roundsPerCell),
		Host:                   hostname,
		OS:                     "windows",
		GOOS:                   runtime.GOOS,
		GOARCH:                 runtime.GOARCH,
		GoVersion:              runtime.Version(),
		OSVersion:              p134OSVersion(),
		VolumeRoot:             volumePremise.VolumeRoot,
		DriveType:              volumePremise.DriveType,
		FileSystem:             volumePremise.FileSystem,
		BuildTags:              []string{"p134native", "c6slot"},
		Mechanism:              "C6 prebuilt slot (windows && c6slot; PrebuildReplaySlots active)",
		InjectionMethod:        "process-kill",
		InjectionDetail:        "TerminateProcess via os.Process.Kill; page cache retained; NOT power loss",
		RecordClass:            "request-completion",
		Cells:                  len(cells),
		RoundsPerCell:          roundsPerCell,
		Rounds:                 len(entries),
		SingleHost:             true,
		Probes:                 0,
		RequestPayloadBytes:    len(requestPayload),
		CompletionPayloadBytes: len(completionPayload),
		PayloadBytes:           payloadBytes,
		Boundary:               "Does not cover power loss, physical hardware or firmware write-back, other platforms, other filesystems, SMB or shared volumes, elevated runs, launch/terminal record classes, or long-term guarantees.",
	}
	p134WriteJSON(t, filepath.Join(out, "premise.json"), premise)
	plan := p134PlanDoc{
		Schema:        "p134-matrix-plan",
		V:             1,
		RoundsPerCell: roundsPerCell,
		Rounds:        len(entries),
		Cells:         cells,
		Entries:       entries,
	}
	p134WriteJSON(t, filepath.Join(out, "matrix", "plan.json"), plan)
	journalPath := filepath.Join(out, "journal.jsonl")
	journalPrev := ""
	cuts := make([]p134CutEntry, 0, len(entries))
	for _, entry := range entries {
		record, cut := p134RunRound(t, out, entry)
		p134WriteJSON(t, filepath.Join(out, "rounds", entry.RoundID, "round.json"), record)
		cuts = append(cuts, cut)
		journalPrev = p134AppendJournal(t, journalPath, journalPrev, record)
		t.Logf("P134 round %s class=%s stage=%-19s slot=%-9s replay=%-24s mechanism=%t verdict=%s",
			record.RoundID, record.Class, record.Stage, record.SlotState, record.ReplayState, record.MechanismEvidence, record.RoundVerdict)
		if record.RoundVerdict != p134RoundOK {
			t.Fatalf("P134 round %s failed closed: %s", record.RoundID, record.Error)
		}
	}
	p134WriteJSON(t, filepath.Join(out, "matrix", "cut.json"), p134CutDoc{Schema: "p134-matrix-cut", V: 1, Entries: cuts})

	diskRounds, err := p134LoadRounds(out, entries)
	if err != nil {
		t.Fatalf("reload rounds from disk: %v", err)
	}
	journalOK, journalProblem := p134VerifyJournalChain(journalPath, diskRounds)
	verdict := p134Aggregate(diskRounds, premise, journalOK, journalProblem)
	reconcileRounds := make([]p134ReconcileRound, 0, len(diskRounds))
	for _, record := range diskRounds {
		reconcileRounds = append(reconcileRounds, p134ReconcileRound{
			RoundID:           record.RoundID,
			Class:             record.Class,
			Stage:             record.Stage,
			Round:             record.Round,
			SlotState:         record.SlotState,
			ReplayState:       record.ReplayState,
			MechanismEvidence: record.MechanismEvidence,
			AllowedSetOk:      record.AllowedSetOk,
			RoundVerdict:      record.RoundVerdict,
		})
	}
	reconcile := p134ReconcileDoc{
		Schema: "p134-matrix-reconcile",
		V:      1,
		Rounds: reconcileRounds,
		Summary: p134ReconcileSummary{
			Rounds:                   len(diskRounds),
			AllowedSetOk:             verdict.AllowedSetOk,
			DecisionCellsMechanismOk: verdict.DecisionCellsMechanismOk,
			DiscriminationGateOk:     verdict.DiscriminationGate.Ok,
			Corruption:               verdict.GlobalInvariants.Corruption,
			OrphanCompletion:         verdict.GlobalInvariants.OrphanCompletion,
			PrebuildReopenOk:         verdict.GlobalInvariants.PrebuildReopenOk,
			SlotBytesUnchanged:       verdict.GlobalInvariants.SlotBytesUnchanged,
			JournalChainOk:           verdict.JournalChainOk,
		},
	}
	p134WriteJSON(t, filepath.Join(out, "matrix", "reconcile.json"), reconcile)
	p134WriteJSON(t, filepath.Join(out, "matrix", "verdict.json"), verdict)
	if verdict.Verdict != "proven" {
		t.Fatalf("P134 matrix verdict = %s, want proven (failures=%v)", verdict.Verdict, verdict.Failures)
	}
	t.Logf("P134 native matrix: verdict=%s rounds=%d cells=%d roundsPerCell=%d allowedSetOk=%t decisionCellsMechanismOk=%t gateOk=%t corruption=%d orphanCompletion=%d prebuildReopenOk=%t slotBytesUnchanged=%t journalChainOk=%t counterexamples=%d",
		verdict.Verdict, verdict.Rounds, verdict.Cells, verdict.RoundsPerCell, verdict.AllowedSetOk, verdict.DecisionCellsMechanismOk,
		verdict.DiscriminationGate.Ok, verdict.GlobalInvariants.Corruption, verdict.GlobalInvariants.OrphanCompletion,
		verdict.GlobalInvariants.PrebuildReopenOk, verdict.GlobalInvariants.SlotBytesUnchanged, verdict.JournalChainOk, verdict.Counterexamples)
}

// TestP134VerdictVerifierPin is the Go-side verifier self-check pin required by
// the P134 design (A.4): the independent PowerShell recomputer must keep the
// five C6 slot stage constants, the PASS marker and the proven verdict token
// so the evidence producer and the verifier cannot drift silently.
func TestP134VerdictVerifierPin(t *testing.T) {
	path := filepath.Join("..", "..", "tools", "p134-rig", "Get-P134Verdict.ps1")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read verifier script %s: %v", path, err)
	}
	text := string(raw)
	required := []string{
		"'slot-created'",
		"'slot-written'",
		"'slot-data-synced'",
		"'slot-header-written'",
		"'slot-header-synced'",
		"GET-P134-VERDICT: PASS",
		"$verdict = 'proven'",
		// P134 fix round 5: strict JSON booleans, durable file identities in
		// the reopen snapshots and the premise volumeRoot reconciliation.
		"Get-P134StrictBool",
		"-IncludeIdentity",
		"disagrees on identity",
		"marker path root",
		"must be a JSON boolean",
	}
	for _, token := range required {
		if !strings.Contains(text, token) {
			t.Fatalf("verifier script %s is missing required token %q", path, token)
		}
	}
}

// TestP134WaitOutcomeClassification is the focused negative/unit test for the
// kill/wait helper (P134 fix round 5, MEDIUM): a nil ProcessState or a
// non-ExitError wait failure never confirms exit; the expected kill path
// (ExitError with a valid ProcessState) does; and a wait timeout is surfaced as
// not confirmed with waited=false so the shared output buffer is never read.
func TestP134WaitOutcomeClassification(t *testing.T) {
	if outcome := p134ClassifyWaitOutcome(nil, nil); outcome.exitConfirmed || outcome.err == nil {
		t.Fatalf("nil ProcessState must not confirm exit: %+v", outcome)
	}

	normal := exec.Command("cmd.exe", "/c", "exit", "0")
	if err := normal.Run(); err != nil {
		t.Fatalf("run normal helper: %v", err)
	}
	if outcome := p134ClassifyWaitOutcome(nil, normal.ProcessState); !outcome.exitConfirmed || outcome.err != nil {
		t.Fatalf("normal exit classification = %+v, want confirmed", outcome)
	}

	failing := exec.Command("cmd.exe", "/c", "exit", "7")
	waitErr := failing.Run()
	var exitErr *exec.ExitError
	if !errors.As(waitErr, &exitErr) {
		t.Fatalf("exit 7 error = %v, want *exec.ExitError", waitErr)
	}
	if outcome := p134ClassifyWaitOutcome(waitErr, failing.ProcessState); !outcome.exitConfirmed || outcome.err != nil {
		t.Fatalf("ExitError with a valid ProcessState classification = %+v, want confirmed", outcome)
	}
	if outcome := p134ClassifyWaitOutcome(errors.New("non-exit wait failure"), failing.ProcessState); outcome.exitConfirmed || outcome.err == nil {
		t.Fatalf("non-ExitError wait failure must not confirm exit: %+v", outcome)
	}

	// A real Wait round-trip through the helper: Start + Wait channel.
	helper := exec.Command("cmd.exe", "/c", "exit", "0")
	if err := helper.Start(); err != nil {
		t.Fatalf("start helper: %v", err)
	}
	waitCh := make(chan error, 1)
	go func() { waitCh <- helper.Wait() }()
	if outcome := p134WaitProcessConfirmed(helper, waitCh, 10*time.Second); !outcome.exitConfirmed || !outcome.waited || outcome.err != nil {
		t.Fatalf("wait helper outcome = %+v, want confirmed and waited", outcome)
	}

	// A wait timeout never confirms exit and reports waited=false.
	never := make(chan error, 1)
	timeoutOutcome := p134WaitProcessConfirmed(&exec.Cmd{}, never, 10*time.Millisecond)
	if timeoutOutcome.exitConfirmed || timeoutOutcome.waited || timeoutOutcome.err == nil {
		t.Fatalf("wait timeout outcome = %+v, want not confirmed and waited=false", timeoutOutcome)
	}
}
