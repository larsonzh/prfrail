//go:build p136native && windows && c6slot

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

// This file is the P136 launch/terminal durability evidence producer. It kills
// a real child process at every plain-link publication stage
// (writeReplayRecordNoReplace) for the L (launch-intent) and T
// (terminal-intent) record classes and classifies what a reopened store sees.
//
// Stop-1 ruling D (honest unresolved): the plain no-replace link path is NOT a
// persistence mechanism recognized by CONTRACTS.md (the contract only admits
// slot flush / fsync class mechanisms). The matrix therefore records what a
// reader can see after a process kill (visibility under a retained page cache),
// but mechanism evidence is deliberately ABSENT for every round
// (mechanismEvidence=false), so the decision cells are not eligible and the
// final verdict is unresolved. Record-linked visibility is an observation
// fact only and never a durability grade.
//
// The injection is a process kill (TerminateProcess via os.Process.Kill): the OS
// page cache is retained, so this is visibility evidence and NEVER power-loss
// durability.
//
// Environment contract:
//
//	PROOFRAIL_P136_HELPER=1   child mode (set by the matrix test when it spawns the helper)
//	PROOFRAIL_P136_CLASS      L | T
//	PROOFRAIL_P136_STAGE      target plain-link stage
//	PROOFRAIL_P136_ROOT       replay store root
//	PROOFRAIL_P136_MARKER     marker file the child publishes when the target stage is hit
//	PROOFRAIL_P136_ROUND      round id
//	PROOFRAIL_P136_REQUEST_ID / PROOFRAIL_P136_COMPLETION_ID
//	PROOFRAIL_P136_OUT        output directory for premise/matrix/rounds/journal
//	                          (default: t.TempDir(), test assertions only)
//	PROOFRAIL_P136_ROUNDS     rounds per cell (default 5, pinned at exactly 5)

const (
	p136HelperEnv       = "PROOFRAIL_P136_HELPER"
	p136ClassEnv        = "PROOFRAIL_P136_CLASS"
	p136StageEnv        = "PROOFRAIL_P136_STAGE"
	p136RootEnv         = "PROOFRAIL_P136_ROOT"
	p136MarkerEnv       = "PROOFRAIL_P136_MARKER"
	p136RoundEnv        = "PROOFRAIL_P136_ROUND"
	p136RequestIDEnv    = "PROOFRAIL_P136_REQUEST_ID"
	p136CompletionIDEnv = "PROOFRAIL_P136_COMPLETION_ID"
	p136OutEnv          = "PROOFRAIL_P136_OUT"
	p136RoundsEnv       = "PROOFRAIL_P136_ROUNDS"

	// Negative-test injection points (device arm only). They never affect a
	// production matrix run; they exist so the session-block guard has
	// hermetic negative tests that do not wait for the full stage timeout.
	p136EscapeStageEnv     = "PROOFRAIL_P136_ESCAPE_STAGE"
	p136MarkerDelayEnv     = "PROOFRAIL_P136_MARKER_DELAY_MS"
	p136CorruptMarkerEnv   = "PROOFRAIL_P136_CORRUPT_MARKER"
	p136StageTimeoutEnv    = "PROOFRAIL_P136_STAGE_TIMEOUT_MS"
	p136InventoryJitterEnv = "PROOFRAIL_P136_INVENTORY_JITTER"

	// Codec probe (read-only production decode / build for fixtures).
	p136CodecEnv      = "PROOFRAIL_P136_CODEC"
	p136CodecInputEnv = "PROOFRAIL_P136_CODEC_INPUT"
	p136CodecBuildEnv = "PROOFRAIL_P136_CODEC_BUILD"

	p136DefaultRounds       = 5
	p136MinRounds           = 5
	p136MaxRounds           = 5 // the P136 premise is pinned at N=5 rounds per cell
	p136HelperBlockDuration = 5 * time.Minute
	p136StageTimeout        = 90 * time.Second
	p136ExitTimeout         = 30 * time.Second
	p136InventoryMaxReads   = 4

	// p136RunID is the replay-store runId bound to every matrix store and
	// record, so the persisted R request payload and round.json carry a real
	// run binding the verifier can reconcile. (P138 M-1 known boundary: the
	// plain-link L/T arm does not prebuild, so prebuild-set.jsonl is not part
	// of this arm's output.)
	p136RunID = "p136-round-run"

	p136ClassLaunch   = "L"
	p136ClassTerminal = "T"

	p136StateAbsent          = "absent"
	p136StatePresentComplete = "present-complete"
	p136StateCorrupt         = "corrupt"

	p136RoundOK   = "ok"
	p136RoundFail = "fail"

	// p136MechanismReason is the fixed reason recorded on every round: the
	// plain link path is not a persistence mechanism recognized by contract.
	p136MechanismReason = "plain-link-not-contract-recognized-persistence-mechanism"
)

func p136Stages() []string {
	return []string{
		replayStorePublishStageTempWritten,
		replayStorePublishStageTempSynced,
		replayStorePublishStageTempClosed,
		replayStorePublishStageRecordLinked,
		replayStorePublishStageParentSynced,
	}
}

func p136StageIndex(stage string) int {
	for index, candidate := range p136Stages() {
		if candidate == stage {
			return index
		}
	}
	return -1
}

func p136IsDecisionStage(stage string) bool {
	return stage == replayStorePublishStageRecordLinked || stage == replayStorePublishStageParentSynced
}

func p136ExpectedState(stage string) string {
	index := p136StageIndex(stage)
	if index < 0 {
		return ""
	}
	if index <= p136StageIndex(replayStorePublishStageTempClosed) {
		return p136StateAbsent
	}
	return p136StatePresentComplete
}

func p136StageTraceMatches(stage string, trace []string) bool {
	index := p136StageIndex(stage)
	if index < 0 {
		return false
	}
	expected := p136Stages()[:index+1]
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

func p136ExpectedTargetRecord(class, requestID string) string {
	if class == p136ClassTerminal {
		return filepath.ToSlash(filepath.Join("terminals", "terminal-intent."+requestID+".jsonl"))
	}
	return filepath.ToSlash(filepath.Join("launches", "intent."+requestID+".jsonl"))
}

func p136TargetDirName(class string) string {
	if class == p136ClassTerminal {
		return "terminals"
	}
	return "launches"
}

func p136RoundsPerCell(t *testing.T) int {
	t.Helper()
	raw := strings.TrimSpace(os.Getenv(p136RoundsEnv))
	if raw == "" {
		return p136DefaultRounds
	}
	rounds, err := strconv.Atoi(raw)
	if err != nil || rounds < p136MinRounds || rounds > p136MaxRounds {
		t.Fatalf("invalid %s=%q: require an integer >= %d and <= %d (the premise is pinned at N=%d rounds per cell)", p136RoundsEnv, raw, p136MinRounds, p136MaxRounds, p136MaxRounds)
	}
	return rounds
}

func p136PremiseText(rounds, requestBytes, launchBytes, terminalBytes int) string {
	return fmt.Sprintf("Windows host; local NTFS volume; windows && c6slot build with the persisted request prerequisite published on the ordinary record path (P138 M-1: the plain-link L/T arm does not prebuild, so C6 slots stay inactive); launch-intent and terminal-intent publication uses the plain no-replace link path (writeReplayRecordNoReplace), whose parent-directory durability step is a no-op on Windows; injection = process kill (TerminateProcess via os.Process.Kill, page cache retained), NOT power loss; payload sizes measured per record class: request R = %d B; launch-intent L = %d B; terminal-intent T = %d B (reported per class from the measured sizes); single host; N=%d rounds per cell; 10 cells (L/T record class x 5 plain-link stages) = %d rounds; launch-identity and terminal-closure records are explicitly UNCOVERED (not run); does not cover power loss, physical hardware/firmware, other platforms, other filesystems, SMB/shared volumes, elevated runs, or long-term guarantees.", requestBytes, launchBytes, terminalBytes, rounds, rounds*10)
}

func p136MechanismNote() string {
	return "plain no-replace link path (writeReplayRecordNoReplace) is not a persistence mechanism recognized by CONTRACTS.md (only slot flush / fsync class mechanisms are admitted); mechanism evidence is missing (decisionCellsMechanismOk=false), so the verdict is unresolved; record-linked visibility is an observation fact only and is not a durability grade"
}

func p136ClaimScope(rounds, requestBytes, launchBytes, terminalBytes int) string {
	return fmt.Sprintf("within premise P (Windows host, local NTFS volume, windows && c6slot build, process kill with page cache retained (not power loss), payload sizes measured per record class: request R = %d B; launch-intent L = %d B; terminal-intent T = %d B, single host, N=%d per cell): no counterexample was observed in the slice device allowed set (temp-written/temp-synced/temp-closed absent; record-linked/parent-synced present-complete) and the link visibility control was observed (%d/%d absent before link and %d/%d visible after link per class; %d/%d across the L and T record classes); however, NO persistence mechanism recognized by the contract was exercised (plain link path, Windows parent-directory step is a no-op), so the verdict is honestly unresolved and record-linked visibility is an observation fact only, not a durability grade; not a long-term guarantee, not power-loss durability, and not a claim about other platforms, filesystems, payload sizes, launch-identity/terminal-closure records, or other record classes", requestBytes, launchBytes, terminalBytes, rounds, rounds, rounds, rounds, rounds, 2*rounds, 2*rounds)
}

func p136DigestBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func p136MustPayload(t *testing.T, record any) ([]byte, string) {
	t.Helper()
	canonical, err := evidence.EncodeCanonical(record)
	if err != nil {
		t.Fatalf("encode canonical payload: %v", err)
	}
	payload := append(canonical, '\n')
	return payload, p136DigestBytes(payload)
}

// p136RequestRecord builds the request record bound to p136RunID so the
// persisted R request record and round.json carry the same run binding.
func p136RequestRecord(t *testing.T, requestID string) AgentRunnerRequestRecord {
	t.Helper()
	body := agentRunnerRequest(requestID)
	body.RunID = p136RunID
	record, err := NewAgentRunnerRequestRecord(body)
	if err != nil {
		t.Fatalf("new p136 request record: %v", err)
	}
	return record
}

// p136LaunchReceiptRecord builds the launch-intent receipt bound to the
// persisted request. It mirrors the tenant fixture used by the launch receipt
// tests while keeping every identity field tied to the request record.
func p136LaunchReceiptRecord(t *testing.T, request AgentRunnerRequestRecord) AgentRunnerLaunchReceiptRecord {
	t.Helper()
	receipt, err := NewAgentRunnerLaunchReceiptRecord(AgentRunnerLaunchReceipt{
		LaunchID:          "launch-" + request.Request.RequestID,
		RequestID:         request.Request.RequestID,
		RequestHash:       request.RecordHash,
		RunID:             request.Request.RunID,
		TaskID:            request.Request.TaskID,
		StepID:            request.Request.StepID,
		Attempt:           request.Request.Attempt,
		AdapterID:         request.Request.AdapterID,
		ReconfirmedAt:     "2026-12-22T00:00:00Z",
		AuthorizationHash: request.Request.AuthorizationHash,
		BudgetHash:        request.Request.BudgetHash,
	})
	if err != nil {
		t.Fatalf("new p136 launch receipt record: %v", err)
	}
	return receipt
}

func p136WriteJSON(t *testing.T, path string, value any) {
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

func p136WriteFileAtomic(path string, data []byte) error {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(directory, ".p136-marker-*.tmp")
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

type p136Marker struct {
	Round     string   `json:"round"`
	Class     string   `json:"class"`
	Stage     string   `json:"stage"`
	Path      string   `json:"path"`
	Trace     []string `json:"trace"`
	Timestamp string   `json:"timestamp"`
	Pid       int      `json:"pid"`
}

type p136PlanCell struct {
	Class  string `json:"class"`
	Stage  string `json:"stage"`
	Rounds int    `json:"rounds"`
}

type p136PlanEntry struct {
	RoundID      string `json:"roundId"`
	Class        string `json:"class"`
	Stage        string `json:"stage"`
	Round        int    `json:"round"`
	RequestID    string `json:"requestId"`
	CompletionID string `json:"completionId"`
	Root         string `json:"root"`
}

type p136PlanDoc struct {
	Schema        string          `json:"schema"`
	V             int             `json:"v"`
	RoundsPerCell int             `json:"roundsPerCell"`
	Rounds        int             `json:"rounds"`
	Cells         []p136PlanCell  `json:"cells"`
	Entries       []p136PlanEntry `json:"entries"`
}

type p136CutEntry struct {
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
	TargetRecord     string `json:"targetRecord"`
}

type p136CutDoc struct {
	Schema  string         `json:"schema"`
	V       int            `json:"v"`
	Entries []p136CutEntry `json:"entries"`
}

type p136Invariants struct {
	PrebuildReopenOk          bool `json:"prebuildReopenOk"`
	RequestSlotUnchanged      bool `json:"requestSlotUnchanged"`
	CompletionSlotUnchanged   bool `json:"completionSlotUnchanged"`
	PrebuildSetUnchanged      bool `json:"prebuildSetUnchanged"`
	TargetRecordUnchanged     bool `json:"targetRecordUnchanged"`
	DirectoryEntriesUnchanged bool `json:"directoryEntriesUnchanged"`
}

type p136RoundRecord struct {
	Schema                      string             `json:"schema"`
	V                           int                `json:"v"`
	RoundID                     string             `json:"roundId"`
	Class                       string             `json:"class"`
	Stage                       string             `json:"stage"`
	Round                       int                `json:"round"`
	RunID                       string             `json:"runId"`
	RequestID                   string             `json:"requestId"`
	CompletionID                string             `json:"completionId"`
	Root                        string             `json:"root"`
	TargetRecord                string             `json:"targetRecord"`
	StageHitAt                  string             `json:"stageHitAt"`
	CutAt                       string             `json:"cutAt"`
	ExitConfirmedAt             string             `json:"exitConfirmedAt"`
	RoundCompletedAt            string             `json:"roundCompletedAt"`
	ExitConfirmed               bool               `json:"exitConfirmed"`
	ChildPid                    int                `json:"childPid"`
	MarkerFile                  string             `json:"markerFile"`
	MarkerDigest                string             `json:"markerDigest"`
	MarkerStage                 string             `json:"markerStage"`
	StageHit                    bool               `json:"stageHit"`
	StageTrace                  []string           `json:"stageTrace"`
	StageTraceOk                bool               `json:"stageTraceOk"`
	MechanismEvidence           bool               `json:"mechanismEvidence"`
	MechanismRequired           bool               `json:"mechanismRequired"`
	MechanismReason             string             `json:"mechanismReason"`
	RecordState                 string             `json:"recordState"`
	ReopenState                 string             `json:"reopenState"`
	ExpectedRecordState         string             `json:"expectedRecordState"`
	AllowedSetOk                bool               `json:"allowedSetOk"`
	StateInspectConsistent      bool               `json:"stateInspectConsistent"`
	Corruption                  bool               `json:"corruption"`
	PartialReadable             bool               `json:"partialReadable"`
	PayloadBytes                int                `json:"payloadBytes"`
	PayloadDigest               string             `json:"payloadDigest"`
	ObservedPayloadDigest       string             `json:"observedPayloadDigest"`
	PayloadMatched              bool               `json:"payloadMatched"`
	RequestPayloadBytes         int                `json:"requestPayloadBytes"`
	RequestPayloadDigest        string             `json:"requestPayloadDigest"`
	RequestRecordHash           string             `json:"requestRecordHash"`
	TargetRecordHash            string             `json:"targetRecordHash"`
	RequestSlotState            string             `json:"requestSlotState"`
	CompletionSlotState         string             `json:"completionSlotState"`
	ReopenPublicationDurability string             `json:"reopenPublicationDurability"`
	ReopenLaunchDurability      string             `json:"reopenLaunchDurability"`
	ReopenTerminalDurability    string             `json:"reopenTerminalDurability"`
	Invariants                  p136Invariants     `json:"invariants"`
	ReopenBefore                p136ReopenSnapshot `json:"reopenBefore"`
	ReopenAfter                 p136ReopenSnapshot `json:"reopenAfter"`
	// SessionBlock is the machine-state guard (stop-1 ruling item 4): true
	// when the helper could not be confirmed at the target stage or could not
	// be confirmed exited after kill. The matrix must abort and must not
	// start the next helper; this round's evidence is still written.
	SessionBlock   bool                  `json:"sessionBlock"`
	InventoryReads p136InventoryReadsDoc `json:"inventoryReads"`
	RoundVerdict   string                `json:"roundVerdict"`
	Error          string                `json:"error"`
}

type p136ReconcileRound struct {
	RoundID           string `json:"roundId"`
	Class             string `json:"class"`
	Stage             string `json:"stage"`
	Round             int    `json:"round"`
	RecordState       string `json:"recordState"`
	ReopenState       string `json:"reopenState"`
	MechanismEvidence bool   `json:"mechanismEvidence"`
	AllowedSetOk      bool   `json:"allowedSetOk"`
	RoundVerdict      string `json:"roundVerdict"`
}

type p136ReconcileSummary struct {
	Rounds                   int  `json:"rounds"`
	AllowedSetOk             bool `json:"allowedSetOk"`
	DecisionCellsMechanismOk bool `json:"decisionCellsMechanismOk"`
	DiscriminationGateOk     bool `json:"discriminationGateOk"`
	Corruption               int  `json:"corruption"`
	PartialReadable          int  `json:"partialReadable"`
	PrebuildReopenOk         bool `json:"prebuildReopenOk"`
	RequestSlotUnchanged     bool `json:"requestSlotUnchanged"`
	JournalChainOk           bool `json:"journalChainOk"`
}

type p136ReconcileDoc struct {
	Schema  string               `json:"schema"`
	V       int                  `json:"v"`
	Rounds  []p136ReconcileRound `json:"rounds"`
	Summary p136ReconcileSummary `json:"summary"`
}

type p136DiscriminationGate struct {
	// Ok and Established are both fixed to false under stop-1 ruling D: the
	// temp-written-vs-record-linked contrast can only tell "published" from
	// "not yet published" (a visibility observation), never "durable" from
	// "merely visible". The A7 discrimination gate is therefore recorded as
	// NOT ESTABLISHED and the counts are listed as an observation only.
	Ok          bool                      `json:"ok"`
	Established bool                      `json:"established"`
	Visibility  p136VisibilityObservation `json:"visibilityObservation"`
}

type p136VisibilityObservation struct {
	NegativeControlStage       string `json:"negativeControlStage"`
	NegativeControlTotal       int    `json:"negativeControlTotal"`
	NegativeControlLost        int    `json:"negativeControlLost"`
	NegativeControlRequiredMin int    `json:"negativeControlRequiredMin"`
	PositiveControlStage       string `json:"positiveControlStage"`
	PositiveControlTotal       int    `json:"positiveControlTotal"`
	PositiveControlSurvived    int    `json:"positiveControlSurvived"`
	Note                       string `json:"note"`
}

type p136GlobalInvariants struct {
	Corruption                int    `json:"corruption"`
	PartialReadable           int    `json:"partialReadable"`
	PrebuildReopenOk          bool   `json:"prebuildReopenOk"`
	RequestSlotUnchanged      bool   `json:"requestSlotUnchanged"`
	PrebuildSetUnchanged      bool   `json:"prebuildSetUnchanged"`
	DirectoryEntriesUnchanged bool   `json:"directoryEntriesUnchanged"`
	StateInspectConsistent    bool   `json:"stateInspectConsistent"`
	ReopenLaunchDurability    string `json:"reopenLaunchDurability"`
	ReopenTerminalDurability  string `json:"reopenTerminalDurability"`
}

type p136VerdictDoc struct {
	Schema                   string                 `json:"schema"`
	V                        int                    `json:"v"`
	Verdict                  string                 `json:"verdict"`
	Premise                  string                 `json:"premise"`
	ClaimScope               string                 `json:"claimScope"`
	MechanismNote            string                 `json:"mechanismNote"`
	Rounds                   int                    `json:"rounds"`
	Cells                    int                    `json:"cells"`
	RoundsPerCell            int                    `json:"roundsPerCell"`
	AllowedSetOk             bool                   `json:"allowedSetOk"`
	DecisionCellsMechanismOk bool                   `json:"decisionCellsMechanismOk"`
	DiscriminationGate       p136DiscriminationGate `json:"discriminationGate"`
	GlobalInvariants         p136GlobalInvariants   `json:"globalInvariants"`
	JournalChainOk           bool                   `json:"journalChainOk"`
	Counterexamples          int                    `json:"counterexamples"`
	VisibilityAnomalies      []p136RoundRef         `json:"visibilityAnomalies"`
	InvalidRounds            []p136RoundRef         `json:"invalidRounds"`
	Failures                 []string               `json:"failures"`
}

type p136PremiseDoc struct {
	Schema                     string   `json:"schema"`
	V                          int      `json:"v"`
	PremiseID                  string   `json:"premiseId"`
	PremiseText                string   `json:"premiseText"`
	Host                       string   `json:"host"`
	OS                         string   `json:"os"`
	GOOS                       string   `json:"goos"`
	GOARCH                     string   `json:"goarch"`
	GoVersion                  string   `json:"goVersion"`
	OSVersion                  string   `json:"osVersion"`
	VolumeRoot                 string   `json:"volumeRoot"`
	DriveType                  string   `json:"driveType"`
	FileSystem                 string   `json:"fileSystem"`
	BuildTags                  []string `json:"buildTags"`
	Mechanism                  string   `json:"mechanism"`
	MechanismNote              string   `json:"mechanismNote"`
	InjectionMethod            string   `json:"injectionMethod"`
	InjectionDetail            string   `json:"injectionDetail"`
	RecordClass                string   `json:"recordClass"`
	Cells                      int      `json:"cells"`
	RoundsPerCell              int      `json:"roundsPerCell"`
	Rounds                     int      `json:"rounds"`
	SingleHost                 bool     `json:"singleHost"`
	Probes                     int      `json:"probes"`
	RequestPayloadBytes        int      `json:"requestPayloadBytes"`
	LaunchReceiptPayloadBytes  int      `json:"launchReceiptPayloadBytes"`
	TerminalIntentPayloadBytes int      `json:"terminalIntentPayloadBytes"`
	PayloadBytes               int      `json:"payloadBytes"`
	UncoveredRecordKinds       []string `json:"uncoveredRecordKinds"`
	Boundary                   string   `json:"boundary"`
}

type p136JournalBody struct {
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
	RecordState      string  `json:"recordState"`
	ReopenState      string  `json:"reopenState"`
	Result           string  `json:"result"`
	PrevHash         *string `json:"prevHash"`
}

type p136FileIdentity struct {
	VolumeSerial  uint32 `json:"volumeSerial"`
	FileIndexHigh uint32 `json:"fileIndexHigh"`
	FileIndexLow  uint32 `json:"fileIndexLow"`
	CreationTime  int64  `json:"creationTime"`
}

type p136FileDigest struct {
	Exists   bool             `json:"exists"`
	Size     int64            `json:"size"`
	SHA256   string           `json:"sha256"`
	Identity p136FileIdentity `json:"identity"`
}

type p136ReopenSnapshot struct {
	RequestSlot       p136FileDigest `json:"requestSlot"`
	CompletionSlot    p136FileDigest `json:"completionSlot"`
	PrebuildSet       p136FileDigest `json:"prebuildSet"`
	TargetRecord      p136FileDigest `json:"targetRecord"`
	RequestEntries    []string       `json:"requestEntries"`
	CompletionEntries []string       `json:"completionEntries"`
	TargetEntries     []string       `json:"targetEntries"`
	RootEntries       []string       `json:"rootEntries"`
}

type p136FileSnapshot struct {
	Exists               bool             `json:"exists"`
	Size                 int64            `json:"size"`
	SHA256               string           `json:"sha256"`
	Identity             p136FileIdentity `json:"identity"`
	CreationTimeUnixNano int64            `json:"creationTimeUnixNano"`
	ModTimeUnixNano      int64            `json:"modTimeUnixNano"`
}

// p136InventoryRead is one bounded inventory read inside a stable-pair
// protocol pass. The full snapshot is reduced to the fields the verifier
// reconciles so the archived read sequence stays small across 50 rounds.
type p136InventoryRead struct {
	Exists   bool             `json:"exists"`
	Size     int64            `json:"size"`
	SHA256   string           `json:"sha256"`
	Identity p136FileIdentity `json:"identity"`
}

// p136InventoryReadEntry archives the bounded stable-pair read sequence for
// one file: up to p136InventoryMaxReads reads, converged when the last two
// reads are identical. A round whose inventory never converges is recorded
// as an invalid round and is never upgraded into a durability counterexample.
type p136InventoryReadEntry struct {
	Reads     int                 `json:"reads"`
	Converged bool                `json:"converged"`
	ReadsLog  []p136InventoryRead `json:"readsLog"`
}

type p136InventoryReadsDoc struct {
	Before p136InventoryFileReads `json:"before"`
	After  p136InventoryFileReads `json:"after"`
}

type p136InventoryFileReads struct {
	RequestSlot    p136InventoryReadEntry `json:"requestSlot"`
	CompletionSlot p136InventoryReadEntry `json:"completionSlot"`
	PrebuildSet    p136InventoryReadEntry `json:"prebuildSet"`
	TargetRecord   p136InventoryReadEntry `json:"targetRecord"`
}

// p136RoundRef points at one round with a classification reason. Used for the
// visibility-anomaly and invalid-round classifications, never as a durability
// counterexample (those require mechanism evidence).
type p136RoundRef struct {
	RoundID string `json:"roundId"`
	Class   string `json:"class"`
	Stage   string `json:"stage"`
	Reason  string `json:"reason"`
}

func p136IdentityEqual(left, right p136FileIdentity) bool {
	return left.VolumeSerial == right.VolumeSerial &&
		left.FileIndexHigh == right.FileIndexHigh &&
		left.FileIndexLow == right.FileIndexLow &&
		left.CreationTime == right.CreationTime
}

func p136IdentityPresent(identity p136FileIdentity) bool {
	return identity.VolumeSerial != 0 && identity.CreationTime != 0 &&
		(identity.FileIndexHigh != 0 || identity.FileIndexLow != 0)
}

func p136SnapshotFile(path string) (p136FileSnapshot, error) {
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return p136FileSnapshot{}, nil
	}
	if err != nil {
		return p136FileSnapshot{}, err
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return p136FileSnapshot{}, err
	}
	var native syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(syscall.Handle(file.Fd()), &native); err != nil {
		return p136FileSnapshot{}, fmt.Errorf("read file identity of %s: %w", path, err)
	}
	identity := p136FileIdentity{
		VolumeSerial:  native.VolumeSerialNumber,
		FileIndexHigh: native.FileIndexHigh,
		FileIndexLow:  native.FileIndexLow,
		CreationTime:  int64(native.CreationTime.HighDateTime)<<32 | int64(native.CreationTime.LowDateTime),
	}
	if !p136IdentityPresent(identity) {
		return p136FileSnapshot{}, fmt.Errorf("file identity of %s is incomplete: %+v", path, identity)
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return p136FileSnapshot{}, err
	}
	snapshot := p136FileSnapshot{
		Exists:          true,
		Size:            info.Size(),
		SHA256:          p136DigestBytes(data),
		Identity:        identity,
		ModTimeUnixNano: info.ModTime().UnixNano(),
	}
	if windowsInfo, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		snapshot.CreationTimeUnixNano = windowsInfo.CreationTime.Nanoseconds()
	}
	return snapshot, nil
}

func p136SnapshotChanged(before, after p136FileSnapshot) bool {
	return before.Exists != after.Exists || before.Size != after.Size ||
		before.SHA256 != after.SHA256 || before.CreationTimeUnixNano != after.CreationTimeUnixNano ||
		!p136IdentityEqual(before.Identity, after.Identity)
}

func p136InventoryReadEqual(left, right p136InventoryRead) bool {
	return left.Exists == right.Exists && left.Size == right.Size &&
		left.SHA256 == right.SHA256 && p136IdentityEqual(left.Identity, right.Identity)
}

func p136InventoryReadOf(snapshot p136FileSnapshot) p136InventoryRead {
	return p136InventoryRead{
		Exists:   snapshot.Exists,
		Size:     snapshot.Size,
		SHA256:   snapshot.SHA256,
		Identity: snapshot.Identity,
	}
}

// p136SnapshotStable reads one file under the bounded stable-pair protocol:
// at most p136InventoryMaxReads reads, converging when two consecutive reads
// are identical. The full read sequence is archived so the verifier can
// replay the convergence. A file that never converges returns an error and
// the caller marks the round invalid (never a durability counterexample).
func p136SnapshotStable(path string) (p136FileSnapshot, p136InventoryReadEntry, error) {
	entry := p136InventoryReadEntry{Converged: false}
	var previous p136FileSnapshot
	jitter := os.Getenv(p136InventoryJitterEnv) == "1"
	for read := 1; read <= p136InventoryMaxReads; read++ {
		snapshot, err := p136SnapshotFile(path)
		if err != nil {
			return p136FileSnapshot{}, entry, fmt.Errorf("inventory read %d of %s: %w", read, path, err)
		}
		if jitter && read%2 == 1 {
			// Device-arm non-convergence injection: perturb the archived size
			// of every odd read so two consecutive reads can never agree
			// inside the bounded window. The bytes on disk stay untouched;
			// only the archived read log is perturbed, so the negative test
			// can exercise the failure path without a real race.
			snapshot.Size++
		}
		entry.Reads = read
		entry.ReadsLog = append(entry.ReadsLog, p136InventoryReadOf(snapshot))
		if read >= 2 && p136InventoryReadEqual(p136InventoryReadOf(previous), p136InventoryReadOf(snapshot)) {
			entry.Converged = true
			return snapshot, entry, nil
		}
		previous = snapshot
	}
	return previous, entry, fmt.Errorf("inventory of %s did not converge within %d reads", path, p136InventoryMaxReads)
}

func p136FileDigestOf(snapshot p136FileSnapshot) p136FileDigest {
	return p136FileDigest{Exists: snapshot.Exists, Size: snapshot.Size, SHA256: snapshot.SHA256, Identity: snapshot.Identity}
}

func p136DirEntriesOptional(directory string) ([]string, error) {
	entries, err := os.ReadDir(directory)
	if errors.Is(err, fs.ErrNotExist) {
		return []string{}, nil
	}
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

type p136SlotObservation struct {
	State         string
	Payload       []byte
	PayloadDigest string
	ErrorText     string
}

// p136DecodeTargetRecord decodes one launch-intent or terminal-intent record
// strictly and validates the request identity.
func p136DecodeTargetRecord(class string, wire []byte, requestID string) (string, error) {
	switch class {
	case p136ClassLaunch:
		record, err := DecodeAgentRunnerLaunchReceiptRecord(wire)
		if err != nil {
			return "", err
		}
		if record.Receipt.RequestID != requestID {
			return "", fmt.Errorf("launch receipt requestId mismatch: got %s want %s", record.Receipt.RequestID, requestID)
		}
		return record.RecordHash, nil
	case p136ClassTerminal:
		record, err := DecodeAgentRunnerTerminalIntentRecord(wire)
		if err != nil {
			return "", err
		}
		if record.Intent.RequestID != requestID {
			return "", fmt.Errorf("terminal intent requestId mismatch: got %s want %s", record.Intent.RequestID, requestID)
		}
		return record.RecordHash, nil
	}
	return "", fmt.Errorf("unknown record class %q", class)
}

// p136ObservePlainRecord classifies one plain JSONL record path against the
// exact expected payload: absent (no file), present-complete (bytes equal to the
// expected canonical JSONL payload) or corrupt. P138 M-1 uses it for the request
// prerequisite, which the plain-link L/T arm publishes without a prebuilt slot.
func p136ObservePlainRecord(path string, expectedPayload []byte) p136SlotObservation {
	wire, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return p136SlotObservation{State: p136StateAbsent, ErrorText: err.Error()}
	}
	if err != nil {
		return p136SlotObservation{State: p136StateCorrupt, ErrorText: err.Error()}
	}
	digest := p136DigestBytes(wire)
	if !bytes.Equal(wire, expectedPayload) {
		return p136SlotObservation{State: p136StateCorrupt, Payload: wire, PayloadDigest: digest, ErrorText: "plain record bytes differ from the expected canonical payload"}
	}
	return p136SlotObservation{State: p136StatePresentComplete, Payload: wire, PayloadDigest: digest}
}

// p136ObserveTarget classifies a target record path directly from disk:
// absent (no file), present-complete (exact expected bytes and a valid record
// with the expected record hash) or corrupt.
func p136ObserveTarget(path, class, requestID string, expectedPayload []byte, expectedRecordHash string) (string, string, string) {
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return p136StateAbsent, "", ""
	}
	wire, err := os.ReadFile(path)
	if err != nil {
		return p136StateCorrupt, "", fmt.Sprintf("read target record: %v", err)
	}
	if !bytes.Equal(wire, expectedPayload) {
		return p136StateCorrupt, p136DigestBytes(wire), "on-disk target record bytes differ from the expected canonical payload"
	}
	recordHash, err := p136DecodeTargetRecord(class, wire, requestID)
	if err != nil {
		return p136StateCorrupt, p136DigestBytes(wire), fmt.Sprintf("decode target record: %v", err)
	}
	if recordHash != expectedRecordHash {
		return p136StateCorrupt, p136DigestBytes(wire), fmt.Sprintf("target recordHash %s differs from expected %s", recordHash, expectedRecordHash)
	}
	return p136StatePresentComplete, p136DigestBytes(wire), ""
}

func p136RunChildHelper(t *testing.T) {
	t.Helper()
	class := strings.TrimSpace(os.Getenv(p136ClassEnv))
	stage := strings.TrimSpace(os.Getenv(p136StageEnv))
	root := strings.TrimSpace(os.Getenv(p136RootEnv))
	markerPath := strings.TrimSpace(os.Getenv(p136MarkerEnv))
	roundID := strings.TrimSpace(os.Getenv(p136RoundEnv))
	requestID := strings.TrimSpace(os.Getenv(p136RequestIDEnv))
	completionID := strings.TrimSpace(os.Getenv(p136CompletionIDEnv))
	// Negative-test injection arms: an escape stage makes the marker carry a
	// stage the parent did not plan, and a marker delay keeps the marker from
	// appearing until after the parent's stage timeout. Both exist only for
	// the session-block negative tests.
	escapeStage := strings.TrimSpace(os.Getenv(p136EscapeStageEnv))
	corruptMarker := strings.TrimSpace(os.Getenv(p136CorruptMarkerEnv)) == "1"
	markerDelayMs := 0
	if delayRaw := strings.TrimSpace(os.Getenv(p136MarkerDelayEnv)); delayRaw != "" {
		parsedDelay, parseErr := strconv.Atoi(delayRaw)
		if parseErr == nil && parsedDelay > 0 {
			markerDelayMs = parsedDelay
		}
	}
	if class != p136ClassLaunch && class != p136ClassTerminal {
		t.Fatalf("unknown %s=%q", p136ClassEnv, class)
	}
	if p136StageIndex(stage) < 0 {
		t.Fatalf("unknown %s=%q", p136StageEnv, stage)
	}
	if root == "" || markerPath == "" || roundID == "" || requestID == "" || completionID == "" {
		t.Fatal("P136 helper requires root, marker, round, requestId and completionId")
	}
	store, err := newAgentRunnerReplayStoreAt(root)
	if err != nil {
		t.Fatalf("helper construct replay store: %v", err)
	}
	store.runID = p136RunID
	if got := store.PublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("helper store durability before seam = %s, want unproven on the c6slot build", got)
	}
	if got := store.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("helper launch durability before seam = %s, want unproven", got)
	}
	if got := store.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("helper terminal durability before seam = %s, want unproven", got)
	}
	// P138 M-1 known boundary: P138 wires L and T intents into the C6 slot
	// container once a store is activated, while this P136 helper measures the
	// plain-link L/T publication path. The L/T class therefore does NOT
	// prebuild: slotsActive stays false, RecordRequest and the L/T publication
	// both take writeReplayRecordNoReplace, and the publish-stage seam keeps
	// observing the plain stage tokens. The R/C durability claim is lifted
	// through the store-instance test seam only (memory, never persisted) so the
	// persisted request prerequisite can publish without activating any slot.
	// Frozen P136 evidence is not rebuilt; P139 produces the L/T slot evidence.
	store.publicationDurability = PublishDurabilityProven
	if store.slotsActive {
		t.Fatal("helper store must stay on the ordinary record path: the plain-link L/T arm does not prebuild")
	}
	if got := store.PublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("helper store durability after R/C seam = %s, want proven", got)
	}
	// Mechanical verification (stop-1 ruling item 3): L/T stay unproven even
	// after the R/C durability seam lifts the request class.
	if got := store.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("helper launch durability after R/C seam = %s, want unproven", got)
	}
	if got := store.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("helper terminal durability after R/C seam = %s, want unproven", got)
	}
	request := p136RequestRecord(t, requestID)
	decision, err := store.RecordRequest(request)
	if err != nil || decision != AgentRunnerReplayDecisionFirstDispatch {
		t.Fatalf("helper RecordRequest decision=%s err=%v, want first-dispatch", decision, err)
	}
	// Device arm only: lift the measured record class durability so the
	// production gate lets the child reach the publication stage under test.
	// This never changes production gate semantics (store instance memory).
	if class == p136ClassLaunch {
		store.launchPublicationDurability = PublishDurabilityProven
	} else {
		store.terminalPublicationDurability = PublishDurabilityProven
	}
	var trace []string
	replayStorePublishStageHook = func(current string, path string) {
		trace = append(trace, current)
		if current != stage {
			return
		}
		if markerDelayMs > 0 {
			time.Sleep(time.Duration(markerDelayMs) * time.Millisecond)
		}
		markerStage := current
		if escapeStage != "" {
			markerStage = escapeStage
		}
		marker := p136Marker{
			Round:     roundID,
			Class:     class,
			Stage:     markerStage,
			Path:      path,
			Trace:     append([]string{}, trace...),
			Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
			Pid:       os.Getpid(),
		}
		if corruptMarker {
			// Negative-test injection: write bytes the parent's marker
			// decoder must reject, so the unconfirmed cut point has to
			// block the session.
			if err := p136WriteFileAtomic(markerPath, []byte("{corrupted-marker\n")); err != nil {
				panic(err)
			}
		} else {
			encoded, err := json.Marshal(marker)
			if err != nil {
				panic(err)
			}
			if err := p136WriteFileAtomic(markerPath, append(encoded, '\n')); err != nil {
				panic(err)
			}
		}
		// The parent kills this process while it waits here. A bare sleep keeps the
		// runtime deadlock detector quiet (A7 lesson) and bounds a missed kill.
		time.Sleep(p136HelperBlockDuration)
	}
	switch class {
	case p136ClassLaunch:
		if _, err := store.RecordLaunchReceipt(p136LaunchReceiptRecord(t, request)); err != nil {
			t.Fatalf("helper RecordLaunchReceipt: %v", err)
		}
		t.Fatalf("helper returned from RecordLaunchReceipt without stopping at stage %s", stage)
	case p136ClassTerminal:
		if _, err := store.RecordTerminalIntent(terminalIntentRecordFor(t, request, completionID)); err != nil {
			t.Fatalf("helper RecordTerminalIntent: %v", err)
		}
		t.Fatalf("helper returned from RecordTerminalIntent without stopping at stage %s", stage)
	}
}

type p136WaitOutcome struct {
	waited        bool
	exitConfirmed bool
	err           error
}

func p136ClassifyWaitOutcome(waitErr error, state *os.ProcessState) p136WaitOutcome {
	if state == nil {
		return p136WaitOutcome{waited: true, err: fmt.Errorf("wait returned without a process state: %v", waitErr)}
	}
	if !state.Exited() {
		return p136WaitOutcome{waited: true, err: fmt.Errorf("process state does not report a completed exit: %v", waitErr)}
	}
	if waitErr != nil {
		var exitErr *exec.ExitError
		if !errors.As(waitErr, &exitErr) {
			return p136WaitOutcome{waited: true, err: fmt.Errorf("wait failed: %w", waitErr)}
		}
	}
	return p136WaitOutcome{waited: true, exitConfirmed: true}
}

func p136WaitProcessConfirmed(cmd *exec.Cmd, waitCh <-chan error, timeout time.Duration) p136WaitOutcome {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case waitErr := <-waitCh:
		return p136ClassifyWaitOutcome(waitErr, cmd.ProcessState)
	case <-timer.C:
		return p136WaitOutcome{err: fmt.Errorf("timed out after %s waiting for the helper to exit", timeout)}
	}
}

func p136AppendJournal(t *testing.T, path, prev string, record p136RoundRecord) string {
	t.Helper()
	var prevField *string
	if prev != "" {
		value := prev
		prevField = &value
	}
	body := p136JournalBody{
		Schema:           "p136-journal",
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
		RecordState:      record.RecordState,
		ReopenState:      record.ReopenState,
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

func p136VerifyJournalChain(path string, expected []p136RoundRecord) (bool, string) {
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
		var body p136JournalBody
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
			body.MarkerDigest != round.MarkerDigest || body.RecordState != round.RecordState ||
			body.ReopenState != round.ReopenState || body.Result != round.RoundVerdict {
			return false, fmt.Sprintf("journal line %d disagrees with round %s", index+1, round.RoundID)
		}
		prev = stored
	}
	return true, ""
}

func p136TargetEntryPatternOK(class, requestID, name string) bool {
	prefix := "intent." + requestID + ".jsonl"
	if class == p136ClassTerminal {
		prefix = "terminal-intent." + requestID + ".jsonl"
	}
	if name == prefix {
		return true
	}
	return strings.HasPrefix(name, "."+prefix+".") && strings.HasSuffix(name, ".tmp")
}

func p136RunRound(t *testing.T, out string, entry p136PlanEntry) (record p136RoundRecord, cut p136CutEntry) {
	t.Helper()
	// Any early failure must still archive the inventory read sequence
	// collected so far: the reads that exposed the failure are the evidence
	// that most needs retention (07-r3 M4). The defer fills the document only
	// when the success path has not already done so.
	var invBefore p136InventoryFileReads
	var invAfter p136InventoryFileReads
	inventoryWritten := false
	defer func() {
		if !inventoryWritten {
			record.InventoryReads = p136InventoryReadsDoc{Before: invBefore, After: invAfter}
		}
	}()
	roundDir := filepath.Join(out, "rounds", entry.RoundID)
	root := filepath.Join(roundDir, "root")
	markerPath := filepath.Join(roundDir, "marker.json")
	requestPath := filepath.Join(root, "requests", "request."+entry.RequestID+".jsonl")
	completionPath := filepath.Join(root, "completions", "completion."+entry.RequestID+".jsonl")
	prebuildSetPath := filepath.Join(root, agentRunnerReplayPrebuildSetFileName)
	targetRelative := p136ExpectedTargetRecord(entry.Class, entry.RequestID)
	targetPath := filepath.Join(root, filepath.FromSlash(targetRelative))
	targetDir := filepath.Join(root, p136TargetDirName(entry.Class))

	request := p136RequestRecord(t, entry.RequestID)
	requestPayload, requestPayloadDigest := p136MustPayload(t, request)
	var targetRecord any
	var targetRecordHash string
	switch entry.Class {
	case p136ClassLaunch:
		receipt := p136LaunchReceiptRecord(t, request)
		targetRecord = receipt
		targetRecordHash = receipt.RecordHash
	case p136ClassTerminal:
		intent := terminalIntentRecordFor(t, request, entry.CompletionID)
		targetRecord = intent
		targetRecordHash = intent.RecordHash
	}
	targetPayload, targetPayloadDigest := p136MustPayload(t, targetRecord)

	record = p136RoundRecord{
		Schema:               "p136-round",
		V:                    1,
		RoundID:              entry.RoundID,
		Class:                entry.Class,
		Stage:                entry.Stage,
		Round:                entry.Round,
		RunID:                p136RunID,
		RequestID:            entry.RequestID,
		CompletionID:         entry.CompletionID,
		Root:                 filepath.ToSlash(filepath.Join("rounds", entry.RoundID, "root")),
		TargetRecord:         targetRelative,
		MarkerFile:           "marker.json",
		MechanismRequired:    p136IsDecisionStage(entry.Stage),
		MechanismReason:      p136MechanismReason,
		ExpectedRecordState:  p136ExpectedState(entry.Stage),
		PayloadBytes:         len(targetPayload),
		PayloadDigest:        targetPayloadDigest,
		RequestPayloadBytes:  len(requestPayload),
		RequestPayloadDigest: requestPayloadDigest,
		RequestRecordHash:    request.RecordHash,
		TargetRecordHash:     targetRecordHash,
		RoundVerdict:         p136RoundFail,
	}
	cut = p136CutEntry{
		RoundID:      entry.RoundID,
		Class:        entry.Class,
		Stage:        entry.Stage,
		Round:        entry.Round,
		TargetRecord: targetRelative,
	}
	problems := make([]string, 0, 12)
	if err := os.MkdirAll(root, 0o755); err != nil {
		record.Error = err.Error()
		return record, cut
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestP136NativeDurabilityHelper$", "-test.v")
	cmd.Env = append(os.Environ(),
		p136HelperEnv+"=1",
		p136ClassEnv+"="+entry.Class,
		p136StageEnv+"="+entry.Stage,
		p136RootEnv+"="+root,
		p136MarkerEnv+"="+markerPath,
		p136RoundEnv+"="+entry.RoundID,
		p136RequestIDEnv+"="+entry.RequestID,
		p136CompletionIDEnv+"="+entry.CompletionID,
	)
	var helperOutput bytes.Buffer
	cmd.Stdout = &helperOutput
	cmd.Stderr = &helperOutput
	if err := cmd.Start(); err != nil {
		record.Error = "start helper: " + err.Error()
		return record, cut
	}
	childPid := cmd.Process.Pid
	cut.ChildPid = childPid
	record.ChildPid = childPid
	waitCh := make(chan error, 1)
	go func() { waitCh <- cmd.Wait() }()
	// Negative tests may shrink the stage timeout so the session-block guard
	// can be exercised without waiting 90 seconds.
	stageTimeout := p136StageTimeout
	if timeoutRaw := strings.TrimSpace(os.Getenv(p136StageTimeoutEnv)); timeoutRaw != "" {
		if parsedMs, parseErr := strconv.Atoi(timeoutRaw); parseErr == nil && parsedMs > 0 {
			stageTimeout = time.Duration(parsedMs) * time.Millisecond
		}
	}
	deadline := time.Now().Add(stageTimeout)
	var markerRaw []byte
	for {
		data, readErr := os.ReadFile(markerPath)
		if readErr == nil && len(data) > 0 {
			markerRaw = data
			break
		}
		select {
		case waitErr := <-waitCh:
			record.SessionBlock = true
			record.Error = fmt.Sprintf("helper exited before stage %s: %v; output: %s", entry.Stage, waitErr, helperOutput.String())
			return record, cut
		default:
		}
		if time.Now().After(deadline) {
			record.SessionBlock = true
			timeoutAt := time.Now().UTC().Format(time.RFC3339Nano)
			record.CutAt = timeoutAt
			cut.CutAt = timeoutAt
			killErr := cmd.Process.Kill()
			outcome := p136WaitProcessConfirmed(cmd, waitCh, p136ExitTimeout)
			exitConfirmed := outcome.exitConfirmed
			record.ExitConfirmed = exitConfirmed
			cut.ExitConfirmed = exitConfirmed
			if exitConfirmed {
				exitAt := time.Now().UTC().Format(time.RFC3339Nano)
				record.ExitConfirmedAt = exitAt
				cut.ExitConfirmedAt = exitAt
			}
			errorText := fmt.Sprintf("helper did not reach stage %s within %s (exitConfirmed=%t", entry.Stage, stageTimeout, exitConfirmed)
			if killErr != nil {
				errorText += "; kill: " + killErr.Error()
			}
			if outcome.err != nil {
				errorText += "; wait: " + outcome.err.Error()
			}
			errorText += ")"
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
	outcome := p136WaitProcessConfirmed(cmd, waitCh, p136ExitTimeout)
	exitConfirmed := outcome.exitConfirmed
	record.ExitConfirmed = exitConfirmed
	cut.ExitConfirmed = exitConfirmed
	exitConfirmedAt := ""
	if exitConfirmed {
		exitConfirmedAt = time.Now().UTC().Format(time.RFC3339Nano)
		record.ExitConfirmedAt = exitConfirmedAt
		cut.ExitConfirmedAt = exitConfirmedAt
	}
	if outcome.waited {
		_ = os.WriteFile(filepath.Join(roundDir, "helper-output.txt"), helperOutput.Bytes(), 0o644)
	}
	if killErr != nil {
		record.SessionBlock = true
		record.Error = "kill helper: " + killErr.Error()
		return record, cut
	}
	if outcome.err != nil {
		record.SessionBlock = true
		record.Error = "wait helper: " + outcome.err.Error()
		return record, cut
	}
	if !exitConfirmed {
		record.SessionBlock = true
		record.Error = fmt.Sprintf("helper did not exit within %s after kill", p136ExitTimeout)
		return record, cut
	}

	var marker p136Marker
	if err := json.Unmarshal(markerRaw, &marker); err != nil {
		// An undecodable marker means the cut point could not be confirmed
		// at all: the machine-state guard must block the session.
		record.SessionBlock = true
		record.Error = fmt.Sprintf("decode marker: %v", err)
		return record, cut
	}
	markerDigest := p136DigestBytes(markerRaw)
	cut.ChildPid = childPid
	cut.MarkerDigest = markerDigest
	cut.MarkerStage = marker.Stage
	record.MarkerDigest = markerDigest
	record.MarkerStage = marker.Stage
	record.StageTrace = append([]string{}, marker.Trace...)
	record.StageTraceOk = p136StageTraceMatches(entry.Stage, marker.Trace)
	// Mechanism evidence is deliberately absent for the plain-link path: the
	// contract admits only slot flush / fsync class mechanisms.
	record.MechanismEvidence = false
	markerMatch := marker.Round == entry.RoundID && marker.Class == entry.Class &&
		marker.Stage == entry.Stage && filepath.Clean(marker.Path) == filepath.Clean(targetPath)
	cut.StageHit = markerMatch
	record.StageHit = markerMatch
	if !markerMatch {
		record.SessionBlock = true
		record.Error = fmt.Sprintf("marker mismatch: got round=%s class=%s stage=%s path=%s", marker.Round, marker.Class, marker.Stage, marker.Path)
		return record, cut
	}
	stageHitTicks, stageHitErr := time.Parse(time.RFC3339Nano, marker.Timestamp)
	cutTicks, cutErr := time.Parse(time.RFC3339Nano, cutAt)
	exitTicks, exitErr := time.Parse(time.RFC3339Nano, exitConfirmedAt)
	if stageHitErr != nil || cutErr != nil || exitErr != nil || stageHitTicks.After(cutTicks) || cutTicks.After(exitTicks) {
		record.Error = fmt.Sprintf("kill timing order invalid: stageHitAt=%s cutAt=%s exitConfirmedAt=%s", marker.Timestamp, cutAt, exitConfirmedAt)
		return record, cut
	}
	record.StageHitAt = marker.Timestamp
	cut.StageHitAt = marker.Timestamp

	// Snapshots before the reopen under the bounded stable-pair protocol:
	// constructor, prebuild verification and observation must not rewrite any
	// persisted byte or recreate an entry. The full read sequence is archived
	// in round.json (inventoryReads). A read that never converges marks the
	// round invalid; it is never upgraded into a durability counterexample.
	var err error
	var preRequestSlot, preCompletionSlot, prePrebuildSet, preTarget p136FileSnapshot
	var postRequestSlot, postCompletionSlot, postPrebuildSet, postTarget p136FileSnapshot
	preRequestSlot, invBefore.RequestSlot, err = p136SnapshotStable(requestPath)
	if err != nil {
		record.Error = "inventory request slot before reopen: " + err.Error()
		return record, cut
	}
	preCompletionSlot, invBefore.CompletionSlot, err = p136SnapshotStable(completionPath)
	if err != nil {
		record.Error = "inventory completion slot before reopen: " + err.Error()
		return record, cut
	}
	prePrebuildSet, invBefore.PrebuildSet, err = p136SnapshotStable(prebuildSetPath)
	if err != nil {
		record.Error = "inventory prebuild set before reopen: " + err.Error()
		return record, cut
	}
	preTarget, invBefore.TargetRecord, err = p136SnapshotStable(targetPath)
	if err != nil {
		record.Error = "inventory target record before reopen: " + err.Error()
		return record, cut
	}
	preRequestEntries, err := p136DirEntriesOptional(filepath.Join(root, "requests"))
	if err != nil {
		record.Error = "list requests entries: " + err.Error()
		return record, cut
	}
	preCompletionEntries, err := p136DirEntriesOptional(filepath.Join(root, "completions"))
	if err != nil {
		record.Error = "list completions entries: " + err.Error()
		return record, cut
	}
	preTargetEntries, err := p136DirEntriesOptional(targetDir)
	if err != nil {
		record.Error = "list target entries: " + err.Error()
		return record, cut
	}
	preRootEntries, err := p136DirEntriesOptional(root)
	if err != nil {
		record.Error = "list root entries: " + err.Error()
		return record, cut
	}
	record.ReopenBefore = p136ReopenSnapshot{
		RequestSlot:       p136FileDigestOf(preRequestSlot),
		CompletionSlot:    p136FileDigestOf(preCompletionSlot),
		PrebuildSet:       p136FileDigestOf(prePrebuildSet),
		TargetRecord:      p136FileDigestOf(preTarget),
		RequestEntries:    append([]string{}, preRequestEntries...),
		CompletionEntries: append([]string{}, preCompletionEntries...),
		TargetEntries:     append([]string{}, preTargetEntries...),
		RootEntries:       append([]string{}, preRootEntries...),
	}

	reopened, reopenErr := newAgentRunnerReplayStoreAt(root)
	if reopenErr != nil {
		record.Error = "reopen store: " + reopenErr.Error()
		return record, cut
	}
	reopened.runID = p136RunID
	if got := reopened.PublicationDurability(); got != PublishDurabilityUnproven {
		record.Error = fmt.Sprintf("reopened store durability before plain-path check = %s, want unproven", got)
		return record, cut
	}
	// P138 M-1 known boundary: this P136 helper measures the plain-link L/T
	// path, and P138 wires L/T into the slot container only for a prebuilt
	// store. The L/T class therefore does NOT prebuild, so the reopen performs
	// no PrebuildReplaySlots call: the reopened store must stay unactivated on
	// the ordinary record path with every durability claim unproven, and the L/T
	// reads below go through the plain record reader. Frozen P136 evidence is
	// not rebuilt; P139 produces the L/T slot evidence.
	prebuildOK := !reopened.slotsActive && reopened.PublicationDurability() == PublishDurabilityUnproven
	if reopened.slotsActive {
		problems = append(problems, "reopened store must stay on the ordinary record path (the plain-link L/T arm does not prebuild)")
	}
	record.ReopenPublicationDurability = string(reopened.PublicationDurability())
	record.ReopenLaunchDurability = string(reopened.LaunchPublicationDurability())
	record.ReopenTerminalDurability = string(reopened.TerminalPublicationDurability())
	if record.ReopenPublicationDurability != string(PublishDurabilityUnproven) {
		problems = append(problems, fmt.Sprintf("reopened request-completion durability = %s, want unproven without a prebuild", record.ReopenPublicationDurability))
	}
	if record.ReopenLaunchDurability != string(PublishDurabilityUnproven) {
		problems = append(problems, fmt.Sprintf("reopened launch durability = %s, want unproven", record.ReopenLaunchDurability))
	}
	if record.ReopenTerminalDurability != string(PublishDurabilityUnproven) {
		problems = append(problems, fmt.Sprintf("reopened terminal durability = %s, want unproven", record.ReopenTerminalDurability))
	}

	postRequestSlot, invAfter.RequestSlot, err = p136SnapshotStable(requestPath)
	if err != nil {
		record.Error = "inventory request slot after reopen: " + err.Error()
		return record, cut
	}
	postCompletionSlot, invAfter.CompletionSlot, err = p136SnapshotStable(completionPath)
	if err != nil {
		record.Error = "inventory completion slot after reopen: " + err.Error()
		return record, cut
	}
	postPrebuildSet, invAfter.PrebuildSet, err = p136SnapshotStable(prebuildSetPath)
	if err != nil {
		record.Error = "inventory prebuild set after reopen: " + err.Error()
		return record, cut
	}
	postTarget, invAfter.TargetRecord, err = p136SnapshotStable(targetPath)
	if err != nil {
		record.Error = "inventory target record after reopen: " + err.Error()
		return record, cut
	}
	if !invBefore.RequestSlot.Converged || !invBefore.CompletionSlot.Converged || !invBefore.PrebuildSet.Converged || !invBefore.TargetRecord.Converged ||
		!invAfter.RequestSlot.Converged || !invAfter.CompletionSlot.Converged || !invAfter.PrebuildSet.Converged || !invAfter.TargetRecord.Converged {
		record.Error = "bounded inventory reads did not converge into a stable pair"
		return record, cut
	}
	record.InventoryReads = p136InventoryReadsDoc{Before: invBefore, After: invAfter}
	inventoryWritten = true
	postRequestEntries, err := p136DirEntriesOptional(filepath.Join(root, "requests"))
	if err != nil {
		record.Error = "list requests entries after reopen: " + err.Error()
		return record, cut
	}
	postCompletionEntries, err := p136DirEntriesOptional(filepath.Join(root, "completions"))
	if err != nil {
		record.Error = "list completions entries after reopen: " + err.Error()
		return record, cut
	}
	postTargetEntries, err := p136DirEntriesOptional(targetDir)
	if err != nil {
		record.Error = "list target entries after reopen: " + err.Error()
		return record, cut
	}
	postRootEntries, err := p136DirEntriesOptional(root)
	if err != nil {
		record.Error = "list root entries after reopen: " + err.Error()
		return record, cut
	}
	record.ReopenAfter = p136ReopenSnapshot{
		RequestSlot:       p136FileDigestOf(postRequestSlot),
		CompletionSlot:    p136FileDigestOf(postCompletionSlot),
		PrebuildSet:       p136FileDigestOf(postPrebuildSet),
		TargetRecord:      p136FileDigestOf(postTarget),
		RequestEntries:    append([]string{}, postRequestEntries...),
		CompletionEntries: append([]string{}, postCompletionEntries...),
		TargetEntries:     append([]string{}, postTargetEntries...),
		RootEntries:       append([]string{}, postRootEntries...),
	}
	if !p136IdentityEqual(preRequestSlot.Identity, postRequestSlot.Identity) {
		problems = append(problems, fmt.Sprintf("request slot file identity changed across reopen (before=%+v after=%+v)", preRequestSlot.Identity, postRequestSlot.Identity))
	}
	if !p136IdentityEqual(preCompletionSlot.Identity, postCompletionSlot.Identity) {
		problems = append(problems, fmt.Sprintf("completion slot file identity changed across reopen (before=%+v after=%+v)", preCompletionSlot.Identity, postCompletionSlot.Identity))
	}
	if !p136IdentityEqual(prePrebuildSet.Identity, postPrebuildSet.Identity) {
		problems = append(problems, fmt.Sprintf("prebuild-set file identity changed across reopen (before=%+v after=%+v)", prePrebuildSet.Identity, postPrebuildSet.Identity))
	}
	if preRequestSlot.Exists != postRequestSlot.Exists || preRequestSlot.SHA256 != postRequestSlot.SHA256 || !p136IdentityEqual(preRequestSlot.Identity, postRequestSlot.Identity) {
		problems = append(problems, "request slot bytes changed across reopen verification")
	}
	if preCompletionSlot.Exists != postCompletionSlot.Exists || preCompletionSlot.SHA256 != postCompletionSlot.SHA256 || !p136IdentityEqual(preCompletionSlot.Identity, postCompletionSlot.Identity) {
		problems = append(problems, "completion slot bytes changed across reopen verification")
	}
	if prePrebuildSet.Exists != postPrebuildSet.Exists || prePrebuildSet.SHA256 != postPrebuildSet.SHA256 || !p136IdentityEqual(prePrebuildSet.Identity, postPrebuildSet.Identity) {
		problems = append(problems, "prebuild-set.jsonl changed across reopen verification")
	}
	if preTarget.Exists != postTarget.Exists || preTarget.SHA256 != postTarget.SHA256 || !p136IdentityEqual(preTarget.Identity, postTarget.Identity) {
		problems = append(problems, "target record changed across reopen verification")
	}
	record.Invariants = p136Invariants{
		// PrebuildReopenOk keeps its field name for the frozen round schema and
		// aggregation logic; under P138 M-1 it records the plain-path reopen
		// verification (the store stayed unactivated and unproven).
		PrebuildReopenOk:          prebuildOK,
		RequestSlotUnchanged:      !p136SnapshotChanged(preRequestSlot, postRequestSlot),
		CompletionSlotUnchanged:   !p136SnapshotChanged(preCompletionSlot, postCompletionSlot),
		PrebuildSetUnchanged:      !p136SnapshotChanged(prePrebuildSet, postPrebuildSet),
		TargetRecordUnchanged:     !p136SnapshotChanged(preTarget, postTarget),
		DirectoryEntriesUnchanged: slices.Equal(preRequestEntries, postRequestEntries) && slices.Equal(preCompletionEntries, postCompletionEntries) && slices.Equal(preTargetEntries, postTargetEntries) && slices.Equal(preRootEntries, postRootEntries),
	}

	// P138 M-1 known boundary: the L/T plain-link arm publishes R on the
	// ordinary record path, so the request prerequisite is observed as plain
	// JSONL bytes (not a 16-byte slot container); the completion path stays
	// absent because no completion is published and no completion slot is
	// prebuilt.
	requestObs := p136ObservePlainRecord(requestPath, requestPayload)
	completionObs := p136ObservePlainRecord(completionPath, nil)
	record.RequestSlotState = requestObs.State
	record.CompletionSlotState = completionObs.State
	if requestObs.State != p136StatePresentComplete {
		problems = append(problems, fmt.Sprintf("request slot state = %s, want present-complete", requestObs.State))
	} else if requestObs.PayloadDigest != requestPayloadDigest {
		problems = append(problems, "request slot payload digest disagrees with the expected request record digest")
	}
	if completionObs.State != p136StateAbsent {
		problems = append(problems, fmt.Sprintf("completion slot state = %s, want absent", completionObs.State))
	}

	// Direct target classification from disk.
	recordState, observedDigest, observeErr := p136ObserveTarget(targetPath, entry.Class, entry.RequestID, targetPayload, targetRecordHash)
	record.RecordState = recordState
	record.ObservedPayloadDigest = observedDigest
	if observeErr != "" {
		problems = append(problems, "target record observation: "+observeErr)
	}
	// Reopen store-level classification.
	reopenState := p136StateAbsent
	reopenErrText := ""
	switch entry.Class {
	case p136ClassLaunch:
		got, found, err := reopened.LaunchReceipt(entry.RequestID)
		if err != nil {
			reopenState = p136StateCorrupt
			reopenErrText = err.Error()
		} else if found {
			if got.RecordHash == targetRecordHash && got.Receipt.RequestID == entry.RequestID {
				reopenState = p136StatePresentComplete
			} else {
				reopenState = p136StateCorrupt
				reopenErrText = "reopened launch receipt differs from the expected record"
			}
		}
	case p136ClassTerminal:
		got, found, err := reopened.TerminalIntent(entry.RequestID)
		if err != nil {
			reopenState = p136StateCorrupt
			reopenErrText = err.Error()
		} else if found {
			if got.RecordHash == targetRecordHash && got.Intent.RequestID == entry.RequestID {
				reopenState = p136StatePresentComplete
			} else {
				reopenState = p136StateCorrupt
				reopenErrText = "reopened terminal intent differs from the expected record"
			}
		}
	}
	if reopenErrText != "" {
		problems = append(problems, "reopen read: "+reopenErrText)
	}
	record.ReopenState = reopenState
	record.StateInspectConsistent = recordState == reopenState
	record.Corruption = recordState == p136StateCorrupt || reopenState == p136StateCorrupt
	record.PartialReadable = recordState == p136StateCorrupt
	record.AllowedSetOk = recordState == record.ExpectedRecordState && reopenState == record.ExpectedRecordState
	payloadMatched := true
	switch recordState {
	case p136StateAbsent:
		payloadMatched = true
		if observedDigest != "" {
			problems = append(problems, "absent target record must not record an observedPayloadDigest")
		}
	case p136StatePresentComplete:
		payloadMatched = observedDigest == targetPayloadDigest
	case p136StateCorrupt:
		payloadMatched = false
	default:
		payloadMatched = false
	}
	record.PayloadMatched = payloadMatched

	if !record.StageTraceOk {
		problems = append(problems, fmt.Sprintf("stage trace %v does not carry the complete path to %s", marker.Trace, entry.Stage))
	}
	if !record.AllowedSetOk {
		problems = append(problems, fmt.Sprintf("state outside allowed set: record=%s reopen=%s (want %s)", record.RecordState, record.ReopenState, record.ExpectedRecordState))
	}
	if !record.StateInspectConsistent {
		problems = append(problems, fmt.Sprintf("State %s disagrees with record classification %s", record.ReopenState, record.RecordState))
	}
	if record.Corruption {
		problems = append(problems, "corruption detected")
	}
	if !record.PayloadMatched {
		problems = append(problems, "target record payload does not match the expected canonical record")
	}
	if !slices.Equal(preRequestEntries, []string{"request." + entry.RequestID + ".jsonl"}) {
		problems = append(problems, fmt.Sprintf("requests directory holds unexpected entries %v", preRequestEntries))
	}
	// P138 M-1 known boundary: without a prebuild the completions directory is
	// never created, so the plain-link arm expects no completion entries.
	if len(preCompletionEntries) != 0 {
		problems = append(problems, fmt.Sprintf("completions directory must hold no entries for the plain-link L/T arm, got %v", preCompletionEntries))
	}
	for _, name := range preTargetEntries {
		if !p136TargetEntryPatternOK(entry.Class, entry.RequestID, name) {
			problems = append(problems, fmt.Sprintf("%s directory holds an unexpected entry %q", p136TargetDirName(entry.Class), name))
		}
	}
	expectedRootEntries := []string{"requests", p136TargetDirName(entry.Class)}
	slices.Sort(expectedRootEntries)
	if !slices.Equal(preRootEntries, expectedRootEntries) {
		problems = append(problems, fmt.Sprintf("round root holds unexpected entries %v (want %v)", preRootEntries, expectedRootEntries))
	}
	if prePrebuildSet.Exists {
		problems = append(problems, "prebuild-set.jsonl must not exist for the plain-link L/T arm (no prebuild)")
	}
	if !record.Invariants.PrebuildReopenOk {
		problems = append(problems, "reopen plain-path verification did not succeed")
	}
	if !record.Invariants.RequestSlotUnchanged {
		problems = append(problems, "request slot changed across reopen verification")
	}
	if !record.Invariants.CompletionSlotUnchanged {
		problems = append(problems, "completion slot changed across reopen verification")
	}
	if !record.Invariants.PrebuildSetUnchanged {
		problems = append(problems, "prebuild-set.jsonl changed across reopen verification")
	}
	if !record.Invariants.TargetRecordUnchanged {
		problems = append(problems, "target record changed across reopen verification")
	}
	if !record.Invariants.DirectoryEntriesUnchanged {
		problems = append(problems, "directory entries changed across reopen verification")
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
		record.RoundVerdict = p136RoundOK
	} else {
		record.RoundVerdict = p136RoundFail
		record.Error = strings.Join(problems, "; ")
	}
	return record, cut
}

// p136RunMatrixRounds runs the planned rounds in order, writing each round's
// evidence and journal line before moving on. When a round sets sessionBlock
// (stage escape or an unconfirmed helper exit), the matrix aborts immediately:
// the failed round's evidence is retained on disk and no further helper is
// started. The returned non-empty string carries the block reason.
func p136RunMatrixRounds(t *testing.T, out string, entries []p136PlanEntry, journalPath string) ([]p136CutEntry, string) {
	t.Helper()
	cuts := make([]p136CutEntry, 0, len(entries))
	journalPrev := ""
	for _, entry := range entries {
		record, cut := p136RunRound(t, out, entry)
		p136WriteJSON(t, filepath.Join(out, "rounds", entry.RoundID, "round.json"), record)
		cuts = append(cuts, cut)
		journalPrev = p136AppendJournal(t, journalPath, journalPrev, record)
		t.Logf("P136 round %s class=%s stage=%-14s record=%-16s reopen=%-16s trace=%t mechanism=%t verdict=%s",
			record.RoundID, record.Class, record.Stage, record.RecordState, record.ReopenState, record.StageTraceOk, record.MechanismEvidence, record.RoundVerdict)
		if reason := p136SessionBlockReason(record); reason != "" {
			return cuts, "session blocked at round " + record.RoundID + ": " + reason
		}
	}
	return cuts, ""
}

func p136LoadRounds(out string, entries []p136PlanEntry) ([]p136RoundRecord, error) {
	records := make([]p136RoundRecord, 0, len(entries))
	for _, entry := range entries {
		path := filepath.Join(out, "rounds", entry.RoundID, "round.json")
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var record p136RoundRecord
		if err := json.Unmarshal(data, &record); err != nil {
			return nil, fmt.Errorf("decode %s: %w", path, err)
		}
		records = append(records, record)
	}
	return records, nil
}

func p136Aggregate(records []p136RoundRecord, premise p136PremiseDoc, journalOK bool, journalProblem string) p136VerdictDoc {
	doc := p136VerdictDoc{
		Schema:              "p136-matrix-verdict",
		V:                   1,
		Premise:             premise.PremiseText,
		ClaimScope:          p136ClaimScope(premise.RoundsPerCell, premise.RequestPayloadBytes, premise.LaunchReceiptPayloadBytes, premise.TerminalIntentPayloadBytes),
		MechanismNote:       p136MechanismNote(),
		Rounds:              len(records),
		Cells:               premise.Cells,
		RoundsPerCell:       premise.RoundsPerCell,
		JournalChainOk:      journalOK,
		Failures:            []string{},
		VisibilityAnomalies: []p136RoundRef{},
		InvalidRounds:       []p136RoundRef{},
	}
	if journalProblem != "" {
		doc.Failures = append(doc.Failures, "journal chain: "+journalProblem)
	}
	allowedSetOK := true
	decisionMechanismOK := true
	negTotal, negLost, posTotal, posSurvived := 0, 0, 0, 0
	corruption, partialReadable, counterexamples := 0, 0, 0
	prebuildOK, requestSlotOK, prebuildSetOK, dirEntriesOK, stateConsistentOK := true, true, true, true, true
	reopenLaunchDurability := string(PublishDurabilityUnproven)
	reopenTerminalDurability := string(PublishDurabilityUnproven)
	cellCounts := map[string]int{}
	for _, record := range records {
		// Round-verdict filter (07-r3 H3): a failed round is invalid by
		// construction. It is recorded as an invalid round and never
		// participates in the counterexample / visibility classification,
		// even when it carries mechanism evidence or an outside/corrupt
		// state.
		if record.RoundVerdict != p136RoundOK {
			reason := "round verdict is not ok: " + record.Error
			if record.SessionBlock {
				reason = "session block: " + record.Error
			}
			doc.Failures = append(doc.Failures, fmt.Sprintf("round %s verdict is %s: %s", record.RoundID, record.RoundVerdict, record.Error))
			doc.InvalidRounds = append(doc.InvalidRounds, p136RoundRef{
				RoundID: record.RoundID, Class: record.Class, Stage: record.Stage,
				Reason: reason,
			})
			continue
		}
		if record.SessionBlock {
			doc.Failures = append(doc.Failures, fmt.Sprintf("round %s carries a session block: %s", record.RoundID, record.Error))
			doc.InvalidRounds = append(doc.InvalidRounds, p136RoundRef{
				RoundID: record.RoundID, Class: record.Class, Stage: record.Stage,
				Reason: "session block: " + record.Error,
			})
		}
		if !record.AllowedSetOk {
			allowedSetOK = false
		}
		if p136IsDecisionStage(record.Stage) && !record.MechanismEvidence {
			decisionMechanismOK = false
		}
		if record.Corruption {
			corruption++
		}
		if record.PartialReadable {
			partialReadable++
		}
		if !record.StateInspectConsistent {
			stateConsistentOK = false
		}
		if !record.Invariants.PrebuildReopenOk {
			prebuildOK = false
		}
		if !record.Invariants.RequestSlotUnchanged {
			requestSlotOK = false
		}
		if !record.Invariants.PrebuildSetUnchanged {
			prebuildSetOK = false
		}
		if !record.Invariants.DirectoryEntriesUnchanged {
			dirEntriesOK = false
		}
		if record.ReopenLaunchDurability != string(PublishDurabilityUnproven) {
			reopenLaunchDurability = record.ReopenLaunchDurability
		}
		if record.ReopenTerminalDurability != string(PublishDurabilityUnproven) {
			reopenTerminalDurability = record.ReopenTerminalDurability
		}
		cellCounts[record.Class+"|"+record.Stage]++
		expected := p136ExpectedState(record.Stage)
		inAllowed := record.RecordState == expected && record.ReopenState == expected
		outside := !inAllowed
		// Three-way classification (stop-1 ruling D + 07-r1 H3):
		//   - a durability counterexample requires the mechanism to have
		//     actually executed and the state to still be lost/corrupt;
		//   - a visibility anomaly is an outside/corrupt state on a round
		//     without mechanism evidence (this slice is entirely such rounds);
		//   - invalid rounds are recorded separately and never become
		//     counterexamples.
		if record.StageHit && outside {
			if record.MechanismEvidence {
				counterexamples++
			} else {
				doc.VisibilityAnomalies = append(doc.VisibilityAnomalies, p136RoundRef{
					RoundID: record.RoundID, Class: record.Class, Stage: record.Stage,
					Reason: "state outside the allowed set without mechanism evidence: record=" + record.RecordState + " reopen=" + record.ReopenState + " want=" + expected,
				})
			}
		}
		if record.Corruption {
			if record.MechanismEvidence {
				counterexamples++
			} else {
				doc.VisibilityAnomalies = append(doc.VisibilityAnomalies, p136RoundRef{
					RoundID: record.RoundID, Class: record.Class, Stage: record.Stage,
					Reason: "corruption without mechanism evidence",
				})
			}
		}
		switch record.Stage {
		case replayStorePublishStageTempWritten:
			negTotal++
			if record.RecordState == p136StateAbsent && record.ReopenState == p136StateAbsent && !record.Corruption {
				negLost++
			}
		case replayStorePublishStageRecordLinked:
			posTotal++
			if record.RecordState == p136StatePresentComplete && record.ReopenState == p136StatePresentComplete && !record.Corruption {
				posSurvived++
			}
		}
	}
	completeCoverage := len(records) == premise.Cells*premise.RoundsPerCell
	negCellsComplete := true
	posCellsComplete := true
	for _, class := range []string{p136ClassLaunch, p136ClassTerminal} {
		for _, stage := range p136Stages() {
			if cellCounts[class+"|"+stage] != premise.RoundsPerCell {
				completeCoverage = false
				if stage == replayStorePublishStageTempWritten {
					negCellsComplete = false
				}
				if stage == replayStorePublishStageRecordLinked {
					posCellsComplete = false
				}
			}
		}
	}
	// The visibility observation must be complete and consistent, but it is
	// only an observation: the A7 discrimination gate is recorded as NOT
	// ESTABLISHED (ok=false) under stop-1 ruling D. Visibility never labels
	// durability.
	visibilityOK := negCellsComplete && posCellsComplete &&
		negTotal == 2*premise.RoundsPerCell && negLost == negTotal && negLost >= 1 &&
		posTotal == 2*premise.RoundsPerCell && posSurvived == posTotal
	if !visibilityOK {
		doc.Failures = append(doc.Failures, "link visibility observation is incomplete or inconsistent")
	}
	doc.DiscriminationGate = p136DiscriminationGate{
		Ok:          false,
		Established: false,
		Visibility: p136VisibilityObservation{
			NegativeControlStage:       replayStorePublishStageTempWritten,
			NegativeControlTotal:       negTotal,
			NegativeControlLost:        negLost,
			NegativeControlRequiredMin: 1,
			PositiveControlStage:       replayStorePublishStageRecordLinked,
			PositiveControlTotal:       posTotal,
			PositiveControlSurvived:    posSurvived,
			Note:                       "visibility observation only: killing at temp-written (before the record is linked) loses every round and killing at record-linked (after the record is linked) leaves the record visible every round; this contrast can only tell published from not-yet-published, never durable from merely visible, so the A7 discrimination gate is NOT established",
		},
	}
	doc.AllowedSetOk = allowedSetOK
	doc.DecisionCellsMechanismOk = decisionMechanismOK
	doc.GlobalInvariants = p136GlobalInvariants{
		Corruption:                corruption,
		PartialReadable:           partialReadable,
		PrebuildReopenOk:          prebuildOK,
		RequestSlotUnchanged:      requestSlotOK,
		PrebuildSetUnchanged:      prebuildSetOK,
		DirectoryEntriesUnchanged: dirEntriesOK,
		StateInspectConsistent:    stateConsistentOK,
		ReopenLaunchDurability:    reopenLaunchDurability,
		ReopenTerminalDurability:  reopenTerminalDurability,
	}
	doc.Counterexamples = counterexamples
	// baseOK covers every condition except the contract-recognized mechanism
	// evidence. Missing mechanism evidence is NOT a matrix failure; it is the
	// honest unresolved condition of this slice (stop-1 ruling D).
	baseOK := len(doc.Failures) == 0 && completeCoverage && allowedSetOK && visibilityOK &&
		corruption == 0 && partialReadable == 0 && prebuildOK && requestSlotOK && prebuildSetOK && dirEntriesOK &&
		stateConsistentOK && journalOK && counterexamples == 0 &&
		reopenLaunchDurability == string(PublishDurabilityUnproven) && reopenTerminalDurability == string(PublishDurabilityUnproven)
	if !baseOK && len(doc.Failures) == 0 {
		doc.Failures = append(doc.Failures, "matrix conditions are not all satisfied")
	}
	switch {
	case counterexamples > 0:
		doc.Verdict = "disproven"
	case baseOK && decisionMechanismOK:
		doc.Verdict = "proven"
	default:
		doc.Verdict = "unresolved"
	}
	return doc
}

func p136RegistryValue(name string) string {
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

func p136OSVersion() string {
	build := p136RegistryValue("CurrentBuild")
	display := p136RegistryValue("DisplayVersion")
	if build == "" {
		return "unknown"
	}
	if display == "" {
		return "Windows build " + build
	}
	return "Windows " + display + " build " + build
}

// TestP136NativeDurabilityHelper is the child half. It runs only when the
// matrix test spawns the test binary with PROOFRAIL_P136_HELPER=1.
func TestP136NativeDurabilityHelper(t *testing.T) {
	if os.Getenv(p136HelperEnv) != "1" {
		t.Skip("the P136 helper runs only when the matrix test spawns it")
	}
	p136RunChildHelper(t)
}

func TestP136NativeDurabilityMatrix(t *testing.T) {
	roundsPerCell := p136RoundsPerCell(t)
	out := strings.TrimSpace(os.Getenv(p136OutEnv))
	if out == "" {
		out = t.TempDir()
	} else {
		absolute, err := filepath.Abs(out)
		if err != nil {
			t.Fatalf("resolve %s: %v", p136OutEnv, err)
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

	cells := make([]p136PlanCell, 0, 10)
	entries := make([]p136PlanEntry, 0, roundsPerCell*10)
	index := 0
	for _, class := range []string{p136ClassLaunch, p136ClassTerminal} {
		for _, stage := range p136Stages() {
			cells = append(cells, p136PlanCell{Class: class, Stage: stage, Rounds: roundsPerCell})
			for round := 1; round <= roundsPerCell; round++ {
				index++
				roundID := fmt.Sprintf("r%03d", index)
				entries = append(entries, p136PlanEntry{
					RoundID:      roundID,
					Class:        class,
					Stage:        stage,
					Round:        round,
					RequestID:    "p136-" + strings.ToLower(roundID),
					CompletionID: "p136-c" + strings.TrimPrefix(strings.ToLower(roundID), "r"),
					Root:         filepath.ToSlash(filepath.Join("rounds", roundID, "root")),
				})
			}
		}
	}

	firstL := entries[0]
	firstT := entries[0]
	for _, entry := range entries {
		if entry.Class == p136ClassTerminal {
			firstT = entry
			break
		}
	}
	requestL := p136RequestRecord(t, firstL.RequestID)
	requestPayloadL, _ := p136MustPayload(t, requestL)
	launchPayload, _ := p136MustPayload(t, p136LaunchReceiptRecord(t, requestL))
	requestT := p136RequestRecord(t, firstT.RequestID)
	terminalPayload, _ := p136MustPayload(t, terminalIntentRecordFor(t, requestT, firstT.CompletionID))
	payloadBytes := len(requestPayloadL)
	if len(launchPayload) > payloadBytes {
		payloadBytes = len(launchPayload)
	}
	if len(terminalPayload) > payloadBytes {
		payloadBytes = len(terminalPayload)
	}
	hostname, hostErr := os.Hostname()
	if hostErr != nil {
		hostname = "unknown"
	}
	premise := p136PremiseDoc{
		Schema:                     "p136-premise",
		V:                          1,
		PremiseID:                  "P136-LT-WINDOWS-PROCESS-KILL",
		PremiseText:                p136PremiseText(roundsPerCell, len(requestPayloadL), len(launchPayload), len(terminalPayload)),
		Host:                       hostname,
		OS:                         "windows",
		GOOS:                       runtime.GOOS,
		GOARCH:                     runtime.GOARCH,
		GoVersion:                  runtime.Version(),
		OSVersion:                  p136OSVersion(),
		VolumeRoot:                 volumePremise.VolumeRoot,
		DriveType:                  volumePremise.DriveType,
		FileSystem:                 volumePremise.FileSystem,
		BuildTags:                  []string{"p136native", "c6slot"},
		Mechanism:                  "plain no-replace link path (writeReplayRecordNoReplace) for launch-intent and terminal-intent records; Windows parent-directory durability step is a no-op; no contract-recognized persistence mechanism executed",
		MechanismNote:              p136MechanismNote(),
		InjectionMethod:            "process-kill",
		InjectionDetail:            "TerminateProcess via os.Process.Kill; page cache retained; NOT power loss",
		RecordClass:                "launch-terminal",
		Cells:                      len(cells),
		RoundsPerCell:              roundsPerCell,
		Rounds:                     len(entries),
		SingleHost:                 true,
		Probes:                     0,
		RequestPayloadBytes:        len(requestPayloadL),
		LaunchReceiptPayloadBytes:  len(launchPayload),
		TerminalIntentPayloadBytes: len(terminalPayload),
		PayloadBytes:               payloadBytes,
		UncoveredRecordKinds:       []string{"launch-identity", "terminal-closure"},
		Boundary:                   "Does not cover power loss, physical hardware or firmware write-back, other platforms, other filesystems, SMB or shared volumes, elevated runs, launch-identity or terminal-closure records, or long-term guarantees; the verdict is unresolved because no contract-recognized persistence mechanism was exercised.",
	}
	p136WriteJSON(t, filepath.Join(out, "premise.json"), premise)
	plan := p136PlanDoc{
		Schema:        "p136-matrix-plan",
		V:             1,
		RoundsPerCell: roundsPerCell,
		Rounds:        len(entries),
		Cells:         cells,
		Entries:       entries,
	}
	p136WriteJSON(t, filepath.Join(out, "matrix", "plan.json"), plan)
	journalPath := filepath.Join(out, "journal.jsonl")
	cuts, sessionBlock := p136RunMatrixRounds(t, out, entries, journalPath)
	if sessionBlock != "" {
		// Stop-1 ruling item 4 + 07-r1 H1: a round whose helper could not be
		// confirmed at the target stage or could not be confirmed exited must
		// abort the whole matrix session. The failed round's evidence is
		// already written; no further helper may be started.
		t.Fatalf("P136 matrix session blocked: %s", sessionBlock)
	}
	p136WriteJSON(t, filepath.Join(out, "matrix", "cut.json"), p136CutDoc{Schema: "p136-matrix-cut", V: 1, Entries: cuts})

	diskRounds, err := p136LoadRounds(out, entries)
	if err != nil {
		t.Fatalf("reload rounds from disk: %v", err)
	}
	journalOK, journalProblem := p136VerifyJournalChain(journalPath, diskRounds)
	verdict := p136Aggregate(diskRounds, premise, journalOK, journalProblem)
	reconcileRounds := make([]p136ReconcileRound, 0, len(diskRounds))
	for _, record := range diskRounds {
		reconcileRounds = append(reconcileRounds, p136ReconcileRound{
			RoundID:           record.RoundID,
			Class:             record.Class,
			Stage:             record.Stage,
			Round:             record.Round,
			RecordState:       record.RecordState,
			ReopenState:       record.ReopenState,
			MechanismEvidence: record.MechanismEvidence,
			AllowedSetOk:      record.AllowedSetOk,
			RoundVerdict:      record.RoundVerdict,
		})
	}
	reconcile := p136ReconcileDoc{
		Schema: "p136-matrix-reconcile",
		V:      1,
		Rounds: reconcileRounds,
		Summary: p136ReconcileSummary{
			Rounds:                   len(diskRounds),
			AllowedSetOk:             verdict.AllowedSetOk,
			DecisionCellsMechanismOk: verdict.DecisionCellsMechanismOk,
			DiscriminationGateOk:     verdict.DiscriminationGate.Ok,
			Corruption:               verdict.GlobalInvariants.Corruption,
			PartialReadable:          verdict.GlobalInvariants.PartialReadable,
			PrebuildReopenOk:         verdict.GlobalInvariants.PrebuildReopenOk,
			RequestSlotUnchanged:     verdict.GlobalInvariants.RequestSlotUnchanged,
			JournalChainOk:           verdict.JournalChainOk,
		},
	}
	p136WriteJSON(t, filepath.Join(out, "matrix", "reconcile.json"), reconcile)
	// The verdict document is only written after every matrix condition has
	// been asserted: a broken matrix must fail the test before any verdict is
	// published to disk (07-r3 H3).
	if verdict.Verdict != "unresolved" {
		t.Fatalf("P136 matrix verdict = %s, want unresolved (mechanism evidence is missing by construction); failures=%v counterexamples=%d",
			verdict.Verdict, verdict.Failures, verdict.Counterexamples)
	}
	if verdict.DecisionCellsMechanismOk {
		t.Fatal("P136 decisionCellsMechanismOk must be false: the plain link path is not a contract-recognized persistence mechanism")
	}
	if verdict.DiscriminationGate.Ok || verdict.DiscriminationGate.Established {
		t.Fatalf("P136 discrimination gate must be recorded as NOT established: %+v", verdict.DiscriminationGate)
	}
	vis := verdict.DiscriminationGate.Visibility
	if vis.NegativeControlTotal != 2*roundsPerCell || vis.NegativeControlLost != vis.NegativeControlTotal ||
		vis.PositiveControlTotal != 2*roundsPerCell || vis.PositiveControlSurvived != vis.PositiveControlTotal {
		t.Fatalf("P136 visibility observation counts are wrong: %+v", vis)
	}
	if verdict.Counterexamples != 0 || len(verdict.VisibilityAnomalies) != 0 || len(verdict.InvalidRounds) != 0 {
		t.Fatalf("P136 classification must be empty (counterexamples=%d anomalies=%d invalid=%d)",
			verdict.Counterexamples, len(verdict.VisibilityAnomalies), len(verdict.InvalidRounds))
	}
	if !verdict.AllowedSetOk || !verdict.JournalChainOk ||
		verdict.GlobalInvariants.Corruption != 0 || verdict.GlobalInvariants.PartialReadable != 0 ||
		!verdict.GlobalInvariants.PrebuildReopenOk || !verdict.GlobalInvariants.RequestSlotUnchanged ||
		!verdict.GlobalInvariants.StateInspectConsistent || len(verdict.Failures) != 0 {
		t.Fatalf("P136 matrix did not satisfy the unresolved preconditions: %+v", verdict)
	}
	p136WriteJSON(t, filepath.Join(out, "matrix", "verdict.json"), verdict)
}

// p136SessionBlockReason classifies one round record for the machine-state
// guard: a stage escape (stageHit=false after a marker was produced or not
// produced) or an unconfirmed helper exit must abort the session.
func p136SessionBlockReason(record p136RoundRecord) string {
	if record.SessionBlock {
		return record.Error
	}
	if !record.StageHit {
		return "stage was not hit"
	}
	if !record.ExitConfirmed {
		return "helper exit was not confirmed"
	}
	return ""
}

func TestP136SessionBlockClassification(t *testing.T) {
	normal := p136RoundRecord{StageHit: true, ExitConfirmed: true}
	escape := p136RoundRecord{StageHit: false, ExitConfirmed: true}
	unconfirmed := p136RoundRecord{StageHit: true, ExitConfirmed: false}
	if p136SessionBlockReason(normal) != "" {
		t.Fatalf("a clean round must not block, got %q", p136SessionBlockReason(normal))
	}
	if p136SessionBlockReason(escape) == "" {
		t.Fatal("a stage escape must block the session")
	}
	if p136SessionBlockReason(unconfirmed) == "" {
		t.Fatal("an unconfirmed helper exit must block the session")
	}
	flagged := p136RoundRecord{StageHit: true, ExitConfirmed: true, SessionBlock: true, Error: "wait helper: timed out"}
	if p136SessionBlockReason(flagged) == "" {
		t.Fatal("a round carrying the sessionBlock flag must block the session")
	}
}

// TestP136AggregateFailedRoundNotCounterexample (07-r3 H3): a round whose
// roundVerdict is not ok must be filtered out of the classification even when
// it carries mechanism evidence and an outside/corrupt state. It may only
// land in invalidRounds and must never become a durability counterexample.
func TestP136AggregateFailedRoundNotCounterexample(t *testing.T) {
	failed := p136RoundRecord{
		RoundID:           "r001",
		Class:             p136ClassLaunch,
		Stage:             replayStorePublishStageRecordLinked,
		Round:             1,
		StageHit:          true,
		RecordState:       p136StateAbsent,
		ReopenState:       p136StateAbsent,
		Corruption:        true,
		MechanismEvidence: true,
		RoundVerdict:      p136RoundFail,
		Error:             "fixture: failed round with mechanism evidence",
	}
	premise := p136PremiseDoc{Cells: 10, RoundsPerCell: 1}
	verdict := p136Aggregate([]p136RoundRecord{failed}, premise, true, "")
	if verdict.Counterexamples != 0 {
		t.Fatalf("counterexamples = %d, want 0: a failed round must never become a counterexample", verdict.Counterexamples)
	}
	if len(verdict.InvalidRounds) != 1 || verdict.InvalidRounds[0].RoundID != "r001" {
		t.Fatalf("invalidRounds = %+v, want exactly the failed round r001", verdict.InvalidRounds)
	}
	if verdict.Verdict == "disproven" {
		t.Fatalf("verdict = disproven: a matrix with a failed round must stay unresolved, failures=%v", verdict.Failures)
	}
}

// TestP136NativeSessionBlockStageEscape runs one planned round whose helper
// writes a marker with the wrong stage (escape). The matrix must abort, the
// failed round evidence must stay on disk, and no second helper may start.
func TestP136NativeSessionBlockStageEscape(t *testing.T) {
	if os.Getenv(p136HelperEnv) == "1" {
		t.Skip("the escape test runs the matrix half")
	}
	t.Setenv(p136EscapeStageEnv, replayStorePublishStageParentSynced)
	t.Setenv(p136StageTimeoutEnv, "20000")
	entries := []p136PlanEntry{{
		RoundID: "r001", Class: p136ClassLaunch, Stage: replayStorePublishStageRecordLinked, Round: 1,
		RequestID: "p136-r001", CompletionID: "p136-c001", Root: "rounds/r001/root",
	}}
	out := t.TempDir()
	cuts, blocked := p136RunMatrixRounds(t, out, entries, filepath.Join(out, "journal.jsonl"))
	if blocked == "" {
		t.Fatalf("expected a session block on a stage escape; cuts=%+v", cuts)
	}
	if _, err := os.Stat(filepath.Join(out, "rounds", "r001", "round.json")); err != nil {
		t.Fatalf("failed round evidence must be retained: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "rounds", "r002")); err == nil {
		t.Fatal("no second round may be started after a session block")
	}
	// The failed round must carry the sessionBlock flag.
	data, err := os.ReadFile(filepath.Join(out, "rounds", "r001", "round.json"))
	if err != nil {
		t.Fatalf("read failed round: %v", err)
	}
	var record p136RoundRecord
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatalf("decode failed round: %v", err)
	}
	if !record.SessionBlock {
		t.Fatal("failed round must be flagged sessionBlock=true")
	}
}

// TestP136NativeSessionBlockTimeout runs one planned round whose helper delays
// its marker beyond a shrunken stage timeout. The matrix must abort after the
// timeout kill and must not start the next round.
func TestP136NativeSessionBlockTimeout(t *testing.T) {
	if os.Getenv(p136HelperEnv) == "1" {
		t.Skip("the timeout test runs the matrix half")
	}
	t.Setenv(p136StageTimeoutEnv, "3000")
	t.Setenv(p136MarkerDelayEnv, "12000")
	entries := []p136PlanEntry{{
		RoundID: "r001", Class: p136ClassTerminal, Stage: replayStorePublishStageRecordLinked, Round: 1,
		RequestID: "p136-r001", CompletionID: "p136-c001", Root: "rounds/r001/root",
	}}
	out := t.TempDir()
	cuts, blocked := p136RunMatrixRounds(t, out, entries, filepath.Join(out, "journal.jsonl"))
	if blocked == "" {
		t.Fatalf("expected a session block on the stage timeout; cuts=%+v", cuts)
	}
	if _, err := os.Stat(filepath.Join(out, "rounds", "r001", "round.json")); err != nil {
		t.Fatalf("failed round evidence must be retained: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "rounds", "r002")); err == nil {
		t.Fatal("no second round may be started after a timeout session block")
	}
}

// TestP136NativeSessionBlockCorruptMarker runs one planned round whose helper
// writes an undecodable marker. The cut point cannot be confirmed, so the
// failed round must carry the session-block flag and the matrix must abort
// without starting the next round.
func TestP136NativeSessionBlockCorruptMarker(t *testing.T) {
	if os.Getenv(p136HelperEnv) == "1" {
		t.Skip("the corrupt-marker test runs the matrix half")
	}
	t.Setenv(p136CorruptMarkerEnv, "1")
	t.Setenv(p136StageTimeoutEnv, "20000")
	entries := []p136PlanEntry{{
		RoundID: "r001", Class: p136ClassTerminal, Stage: replayStorePublishStageRecordLinked, Round: 1,
		RequestID: "p136-r001", CompletionID: "p136-c001", Root: "rounds/r001/root",
	}}
	out := t.TempDir()
	cuts, blocked := p136RunMatrixRounds(t, out, entries, filepath.Join(out, "journal.jsonl"))
	if blocked == "" {
		t.Fatalf("expected a session block on an undecodable marker; cuts=%+v", cuts)
	}
	if _, err := os.Stat(filepath.Join(out, "rounds", "r001", "round.json")); err != nil {
		t.Fatalf("failed round evidence must be retained: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "rounds", "r002")); err == nil {
		t.Fatal("no second round may be started after a corrupt-marker session block")
	}
	data, err := os.ReadFile(filepath.Join(out, "rounds", "r001", "round.json"))
	if err != nil {
		t.Fatalf("read failed round: %v", err)
	}
	var record p136RoundRecord
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatalf("decode failed round: %v", err)
	}
	if !record.SessionBlock {
		t.Fatal("failed round must be flagged sessionBlock=true")
	}
}

// TestP136NativeInventoryNonConvergeRetention runs one planned round whose
// inventory reads never converge inside the bounded window (device-arm jitter
// injection). The failed round must still archive the full read sequence
// before giving up: the reads that exposed the non-convergence are the
// evidence that must be retained (07-r3 M4).
func TestP136NativeInventoryNonConvergeRetention(t *testing.T) {
	if os.Getenv(p136HelperEnv) == "1" {
		t.Skip("the non-convergence test runs the matrix half")
	}
	t.Setenv(p136InventoryJitterEnv, "1")
	entries := []p136PlanEntry{{
		RoundID: "r001", Class: p136ClassLaunch, Stage: replayStorePublishStageRecordLinked, Round: 1,
		RequestID: "p136-r001", CompletionID: "p136-c001", Root: "rounds/r001/root",
	}}
	out := t.TempDir()
	if _, blocked := p136RunMatrixRounds(t, out, entries, filepath.Join(out, "journal.jsonl")); blocked != "" {
		t.Fatalf("inventory non-convergence must not block the session: %s", blocked)
	}
	data, err := os.ReadFile(filepath.Join(out, "rounds", "r001", "round.json"))
	if err != nil {
		t.Fatalf("read failed round: %v", err)
	}
	var record p136RoundRecord
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatalf("decode failed round: %v", err)
	}
	if record.RoundVerdict != p136RoundFail {
		t.Fatalf("round verdict = %s, want fail on a non-convergent inventory", record.RoundVerdict)
	}
	if !strings.Contains(record.Error, "did not converge") {
		t.Fatalf("round error %q must carry the non-convergence reason", record.Error)
	}
	entry := record.InventoryReads.Before.RequestSlot
	if entry.Reads != p136InventoryMaxReads {
		t.Fatalf("archived reads = %d, want %d (the full non-convergent sequence must be retained)", entry.Reads, p136InventoryMaxReads)
	}
	if entry.Converged {
		t.Fatal("archived entry must record converged=false")
	}
	if len(entry.ReadsLog) != p136InventoryMaxReads {
		t.Fatalf("archived readsLog has %d reads, want %d", len(entry.ReadsLog), p136InventoryMaxReads)
	}
}

// p136CodecItem / p136CodecResult drive the read-only production codec probe
// used by the PowerShell verifier (07-r1 H4): decode validates real archive
// records with the production decoders; build generates fixture records with
// the production constructors so positive fixtures are always decodable.
type p136CodecItem struct {
	Index        int    `json:"index"`
	Kind         string `json:"kind"`
	File         string `json:"file"`
	RequestID    string `json:"requestId,omitempty"`
	CompletionID string `json:"completionId,omitempty"`
}

type p136CodecResult struct {
	Index      int               `json:"index"`
	Ok         bool              `json:"ok"`
	Error      string            `json:"error"`
	RecordHash string            `json:"recordHash"`
	Bindings   map[string]string `json:"bindings"`
}

func p136CodecEmit(results []p136CodecResult) {
	encoded, err := json.Marshal(results)
	if err != nil {
		fmt.Println("P136-CODEC-ERROR " + err.Error())
		os.Exit(2)
	}
	fmt.Println("P136-CODEC-BEGIN")
	fmt.Println(string(encoded))
	fmt.Println("P136-CODEC-END")
}

func p136CodecDecodeOne(item p136CodecItem) p136CodecResult {
	result := p136CodecResult{Index: item.Index, Bindings: map[string]string{}}
	wire, err := os.ReadFile(item.File)
	if err != nil {
		result.Error = "read: " + err.Error()
		return result
	}
	switch item.Kind {
	case "request":
		record, decodeErr := DecodeAgentRunnerRequestRecord(wire)
		if decodeErr != nil {
			result.Error = decodeErr.Error()
			return result
		}
		result.RecordHash = record.RecordHash
		result.Bindings["requestId"] = record.Request.RequestID
		result.Bindings["runId"] = record.Request.RunID
	case "request-slot":
		// The persisted R slot is a 16-byte header plus the canonical payload;
		// the production request decoder validates the payload bytes only.
		payload, slotState, slotErr := inspectReplaySlot(item.File)
		if slotErr != nil {
			result.Error = slotErr.Error()
			return result
		}
		if slotState != replaySlotStatePublished {
			result.Error = fmt.Sprintf("request slot is not published (state %d)", slotState)
			return result
		}
		record, decodeErr := DecodeAgentRunnerRequestRecord(payload)
		if decodeErr != nil {
			result.Error = decodeErr.Error()
			return result
		}
		result.RecordHash = record.RecordHash
		result.Bindings["requestId"] = record.Request.RequestID
		result.Bindings["runId"] = record.Request.RunID
	case "receipt":
		record, decodeErr := DecodeAgentRunnerLaunchReceiptRecord(wire)
		if decodeErr != nil {
			result.Error = decodeErr.Error()
			return result
		}
		result.RecordHash = record.RecordHash
		result.Bindings["requestId"] = record.Receipt.RequestID
		result.Bindings["runId"] = record.Receipt.RunID
		result.Bindings["requestHash"] = record.Receipt.RequestHash
	case "intent":
		record, decodeErr := DecodeAgentRunnerTerminalIntentRecord(wire)
		if decodeErr != nil {
			result.Error = decodeErr.Error()
			return result
		}
		result.RecordHash = record.RecordHash
		result.Bindings["requestId"] = record.Intent.RequestID
		result.Bindings["runId"] = record.Intent.RunID
		result.Bindings["requestHash"] = record.Intent.RequestHash
	default:
		result.Error = "unknown kind " + item.Kind
		return result
	}
	result.Ok = true
	return result
}

func p136CodecBuildOne(t *testing.T, item p136CodecItem) p136CodecResult {
	result := p136CodecResult{Index: item.Index, Bindings: map[string]string{}}
	var payload []byte
	switch item.Kind {
	case "request":
		record := p136RequestRecord(t, item.RequestID)
		wire, err := evidence.EncodeCanonical(record)
		if err != nil {
			result.Error = err.Error()
			return result
		}
		payload = append(wire, '\n')
		result.RecordHash = record.RecordHash
		result.Bindings["requestId"] = record.Request.RequestID
		result.Bindings["runId"] = record.Request.RunID
	case "receipt":
		request := p136RequestRecord(t, item.RequestID)
		receipt, err := NewAgentRunnerLaunchReceiptRecord(AgentRunnerLaunchReceipt{
			LaunchID:          "launch-" + request.Request.RequestID,
			RequestID:         request.Request.RequestID,
			RequestHash:       request.RecordHash,
			RunID:             request.Request.RunID,
			TaskID:            request.Request.TaskID,
			StepID:            request.Request.StepID,
			Attempt:           request.Request.Attempt,
			AdapterID:         request.Request.AdapterID,
			ReconfirmedAt:     "2026-12-22T00:00:00Z",
			AuthorizationHash: request.Request.AuthorizationHash,
			BudgetHash:        request.Request.BudgetHash,
		})
		if err != nil {
			result.Error = err.Error()
			return result
		}
		wire, err := evidence.EncodeCanonical(receipt)
		if err != nil {
			result.Error = err.Error()
			return result
		}
		payload = append(wire, '\n')
		result.RecordHash = receipt.RecordHash
		result.Bindings["requestId"] = receipt.Receipt.RequestID
		result.Bindings["runId"] = receipt.Receipt.RunID
		result.Bindings["requestHash"] = receipt.Receipt.RequestHash
	case "intent":
		request := p136RequestRecord(t, item.RequestID)
		intent := terminalIntentRecordFor(t, request, item.CompletionID)
		wire, err := evidence.EncodeCanonical(intent)
		if err != nil {
			result.Error = err.Error()
			return result
		}
		payload = append(wire, '\n')
		result.RecordHash = intent.RecordHash
		result.Bindings["requestId"] = intent.Intent.RequestID
		result.Bindings["runId"] = intent.Intent.RunID
		result.Bindings["requestHash"] = intent.Intent.RequestHash
	default:
		result.Error = "unknown kind " + item.Kind
		return result
	}
	if err := os.MkdirAll(filepath.Dir(item.File), 0o755); err != nil {
		result.Error = err.Error()
		return result
	}
	if err := os.WriteFile(item.File, payload, 0o644); err != nil {
		result.Error = err.Error()
		return result
	}
	result.Ok = true
	return result
}

// TestP136RecordCodecProbe is the read-only production codec bridge used by
// the PowerShell verifier. PROOFRAIL_P136_CODEC=decode with
// PROOFRAIL_P136_CODEC_INPUT=<json list of {index,kind,file}> validates each
// file with the production decoder; PROOFRAIL_P136_CODEC=build with
// PROOFRAIL_P136_CODEC_BUILD=<json list of {index,kind,file,requestId,
// completionId}> writes production-constructed records. Results are emitted
// between P136-CODEC-BEGIN and P136-CODEC-END markers on stdout.
func TestP136RecordCodecProbe(t *testing.T) {
	mode := strings.TrimSpace(os.Getenv(p136CodecEnv))
	if mode != "decode" && mode != "build" {
		t.Skip("the P136 codec probe runs only with PROOFRAIL_P136_CODEC=decode|build")
	}
	listPath := strings.TrimSpace(os.Getenv(p136CodecInputEnv))
	if mode == "build" {
		listPath = strings.TrimSpace(os.Getenv(p136CodecBuildEnv))
	}
	if listPath == "" {
		t.Fatalf("%s mode requires a list file", mode)
	}
	data, err := os.ReadFile(listPath)
	if err != nil {
		t.Fatalf("read codec list: %v", err)
	}
	var items []p136CodecItem
	if err := json.Unmarshal(data, &items); err != nil {
		t.Fatalf("decode codec list: %v", err)
	}
	results := make([]p136CodecResult, 0, len(items))
	for _, item := range items {
		if mode == "decode" {
			results = append(results, p136CodecDecodeOne(item))
		} else {
			results = append(results, p136CodecBuildOne(t, item))
		}
	}
	p136CodecEmit(results)
}
