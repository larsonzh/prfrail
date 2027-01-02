//go:build p149native && windows && c6slot

package adapters

// P149 native launch-identity / terminal-closure C6 slot durability evidence
// matrix (docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE).
//
// The rig kills a real child process (os.Process.Kill = TerminateProcess, page
// cache retained, NOT power loss) at each of the five publication stages of the
// two contract slots of P148 (launches/identity.<launchId>.jsonl and
// terminals/terminal-closure.<requestId>.jsonl) and classifies what a reopened
// store observes. Evidence is produced WITHOUT production wiring (P150 owns the
// resolver / endpoint wiring): the child builds the production four-slot
// prebuild with PrebuildReplaySlots, then creates the two contract slots through
// the production createReplaySlotWindows primitive (rig-side six-slot
// precondition) and publishes the record-level payload through the production
// writeReplaySlotNoReplace primitive. The tested surface is the slot publication
// mechanism plus the contract paths and the record-level payloads, NOT the
// production resolver gate.
//
// Environment contract (prefix PROOFRAIL_P149_):
//
//	HELPER=1     child mode (set by the matrix parent when it spawns the helper)
//	CLASS        launch-identity | terminal-closure
//	STAGE        one of the five slot publication stages
//	ROOT         replay store root (fresh per round)
//	MARKER       marker file path the child publishes at the target stage
//	ROUND        round id
//	REQUEST_ID   per-class fixed request id (same for all rounds of a class)
//	OUT          evidence output directory
//	ROUNDS       must be exactly 5

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/larsonzh/prfrail/internal/evidence"
)

const (
	p149HelperEnv    = "PROOFRAIL_P149_HELPER"
	p149ClassEnv     = "PROOFRAIL_P149_CLASS"
	p149StageEnv     = "PROOFRAIL_P149_STAGE"
	p149RootEnv      = "PROOFRAIL_P149_ROOT"
	p149MarkerEnv    = "PROOFRAIL_P149_MARKER"
	p149RoundEnv     = "PROOFRAIL_P149_ROUND"
	p149RequestIDEnv = "PROOFRAIL_P149_REQUEST_ID"
	p149OutEnv       = "PROOFRAIL_P149_OUT"
	p149RoundsEnv    = "PROOFRAIL_P149_ROUNDS"

	p149ClassLaunchIdentity  = "launch-identity"
	p149ClassTerminalClosure = "terminal-closure"

	p149RequestIDLaunchIdentity  = "request-p149-li"
	p149RequestIDTerminalClosure = "request-p149-tc"
	p149LaunchIDPrefix           = "launch-"

	p149StateAbsent            = "absent"
	p149StateDispatchedUnknown = "dispatched-unknown"
	p149StateCorruption        = "corruption"

	p149PremiseSchema   = "proofrail.p149.premise.v1"
	p149PremiseName     = "windows-local-ntfs-fixed-c6slot-process-kill-identity-closure"
	p149MarkerSchema    = "proofrail.p149.marker.v1"
	p149RoundSchema     = "proofrail.p149.round.v1"
	p149ReconcileSchema = "proofrail.p149.reconcile.v1"
	p149VerdictSchema   = "proofrail.p149.verdict.v1"

	p149PrebuildShape    = "six-slot-contract-prebuild-rig"
	p149ProductionWiring = "not-wired-evidence-only"

	p149RoundsPerCell = 5
	p149ClassRounds   = 25
	p149TotalRounds   = 50

	p149StageTimeout        = 30 * time.Second
	p149KillWaitLimit       = 30 * time.Second
	p149MarkerPollPeriod    = 25 * time.Millisecond
	p149DefaultRoundsText   = "5"
	p149HelperSelfExitLimit = 2 * time.Minute
	p149HelperSelfExitPoll  = 50 * time.Millisecond

	// p149DegradeEnv selects the isolated degraded-arm helper child.
	p149DegradeEnv = "PROOFRAIL_P149_DEGRADE"

	p149MechSlotCreate  = "slot-create-executed"
	p149MechFlush1      = "flush-1-executed"
	p149MechHeaderWrite = "header-write-executed"
	p149MechFlush2      = "flush-2-executed"
)

func p149Stages() []string {
	return []string{
		replaySlotStageCreated,
		replaySlotStageWritten,
		replaySlotStageDataSynced,
		replaySlotStageHeaderWritten,
		replaySlotStageHeaderSynced,
	}
}

func p149StageIndex(stage string) int {
	for index, candidate := range p149Stages() {
		if candidate == stage {
			return index
		}
	}
	return -1
}

func p149AllowedState(stage string) string {
	switch stage {
	case replaySlotStageCreated, replaySlotStageWritten, replaySlotStageDataSynced:
		return p149StateAbsent
	case replaySlotStageHeaderWritten, replaySlotStageHeaderSynced:
		return p149StateDispatchedUnknown
	default:
		return ""
	}
}

func p149Classes() []string {
	return []string{p149ClassLaunchIdentity, p149ClassTerminalClosure}
}

// p149RequestIDForClass is the per-class fixed request id. Every round of a
// class publishes the same record-level payload bytes; rounds differ only in
// their round id, store root and pid.
func p149RequestIDForClass(class string) string {
	switch class {
	case p149ClassLaunchIdentity:
		return p149RequestIDLaunchIdentity
	case p149ClassTerminalClosure:
		return p149RequestIDTerminalClosure
	default:
		return ""
	}
}

// p149LaunchIDForRequest derives the contract launch id from the request id:
// launch-<requestId>, which must satisfy evidence.ValidID.
func p149LaunchIDForRequest(requestID string) string {
	return p149LaunchIDPrefix + requestID
}

func p149ExpectedMechanisms(stage string) []string {
	switch stage {
	case replaySlotStageCreated, replaySlotStageWritten:
		return []string{p149MechSlotCreate}
	case replaySlotStageDataSynced:
		return []string{p149MechSlotCreate, p149MechFlush1}
	case replaySlotStageHeaderWritten:
		return []string{p149MechSlotCreate, p149MechFlush1, p149MechHeaderWrite}
	case replaySlotStageHeaderSynced:
		return []string{p149MechSlotCreate, p149MechFlush1, p149MechHeaderWrite, p149MechFlush2}
	default:
		return []string{}
	}
}

type p149PlanEntry struct {
	RoundID string `json:"roundId"`
	Class   string `json:"class"`
	Stage   string `json:"stage"`
	Index   int    `json:"index"`
}

func p149BuildPlan() []p149PlanEntry {
	plan := make([]p149PlanEntry, 0, p149TotalRounds)
	for _, class := range p149Classes() {
		for _, stage := range p149Stages() {
			for index := 1; index <= p149RoundsPerCell; index++ {
				plan = append(plan, p149PlanEntry{
					RoundID: fmt.Sprintf("%s-%s-%d", class, stage, index),
					Class:   class,
					Stage:   stage,
					Index:   index,
				})
			}
		}
	}
	return plan
}

type p149VolumePremise struct {
	Satisfied  bool   `json:"satisfied"`
	DriveType  string `json:"driveType"`
	Filesystem string `json:"filesystem"`
	Local      bool   `json:"local"`
}

type p149PremiseFile struct {
	Schema                          string            `json:"schema"`
	Platform                        string            `json:"platform"`
	Premise                         string            `json:"premise"`
	BuildTags                       []string          `json:"buildTags"`
	Volume                          p149VolumePremise `json:"volume"`
	Injection                       string            `json:"injection"`
	PowerLossCovered                bool              `json:"powerLossCovered"`
	RoundsPerCell                   int               `json:"roundsPerCell"`
	Classes                         []string          `json:"classes"`
	Stages                          []string          `json:"stages"`
	PrebuildShape                   string            `json:"prebuildShape"`
	ProductionWiring                string            `json:"productionWiring"`
	LaunchIdentityPayloadBytes      int               `json:"launchIdentityPayloadBytes"`
	LaunchIdentityPayloadSha256     string            `json:"launchIdentityPayloadSha256"`
	TerminalClosurePayloadBytes     int               `json:"terminalClosurePayloadBytes"`
	TerminalClosurePayloadSha256    string            `json:"terminalClosurePayloadSha256"`
	LaunchIdentityIntentRecordHash  string            `json:"launchIdentityIntentRecordHash"`
	TerminalClosureIntentRecordHash string            `json:"terminalClosureIntentRecordHash"`
	TerminalClosureCompletionHash   string            `json:"terminalClosureCompletionHash"`
}

type p149MarkerFile struct {
	Schema     string   `json:"schema"`
	RoundID    string   `json:"roundId"`
	Class      string   `json:"class"`
	Stage      string   `json:"stage"`
	Cut        string   `json:"cut"`
	PID        int      `json:"pid"`
	Trace      []string `json:"trace"`
	Mechanisms []string `json:"mechanisms"`
	CutAt      string   `json:"cutAt"`
}

type p149ReopenObservation struct {
	PrebuildSetConsistent        bool   `json:"prebuildSetConsistent"`
	SixSlotPrebuildComplete      bool   `json:"sixSlotPrebuildComplete"`
	PrerequisiteIntentPresent    bool   `json:"prerequisiteIntentPresent"`
	PrerequisiteIntentRecordHash string `json:"prerequisiteIntentRecordHash"`
	State                        string `json:"state"`
	Found                        bool   `json:"found"`
	DecodeOk                     bool   `json:"decodeOk"`
	Corruption                   bool   `json:"corruption"`

	// Field validity flags from the strict decode. They are not serialized:
	// orphan accounting only runs when both prerequisite fields decoded with
	// their declared JSON type (a null or wrong type is a structural error and
	// must never be counted as an orphan through a zero value).
	prerequisiteIntentPresentValid    bool
	prerequisiteIntentRecordHashValid bool
}

type p149RoundRecord struct {
	Schema           string                `json:"schema"`
	RoundID          string                `json:"roundId"`
	Class            string                `json:"class"`
	Stage            string                `json:"stage"`
	Cut              string                `json:"cut"`
	RoundIndex       int                   `json:"roundIndex"`
	RequestID        string                `json:"requestId"`
	PID              int                   `json:"pid"`
	Killed           bool                  `json:"killed"`
	ExitCode         int                   `json:"exitCode"`
	MarkerFile       string                `json:"markerFile"`
	MarkerSha256     string                `json:"markerSha256"`
	SlotFile         string                `json:"slotFile"`
	SlotSize         int                   `json:"slotSize"`
	SlotSha256       string                `json:"slotSha256"`
	HeaderMagicOk    bool                  `json:"headerMagicOk"`
	HeaderPayloadLen uint64                `json:"headerPayloadLen"`
	Reopen           p149ReopenObservation `json:"reopen"`
	RecordedAt       string                `json:"recordedAt"`
	Error            string                `json:"error,omitempty"`
	KillError        string                `json:"killError,omitempty"`
	ReapError        string                `json:"reapError,omitempty"`
}

type p149JournalLine struct {
	Seq          int    `json:"seq"`
	RoundID      string `json:"roundId"`
	Class        string `json:"class"`
	Stage        string `json:"stage"`
	PID          int    `json:"pid"`
	MarkerSha256 string `json:"markerSha256"`
	SlotSha256   string `json:"slotSha256"`
	RoundSha256  string `json:"roundSha256"`
	Prev         string `json:"prev"`
}

type p149CutEntry struct {
	RoundID      string   `json:"roundId"`
	Class        string   `json:"class"`
	Stage        string   `json:"stage"`
	Cut          string   `json:"cut"`
	PID          int      `json:"pid"`
	Trace        []string `json:"trace"`
	MarkerSha256 string   `json:"markerSha256"`
}

type p149ReconcileClass struct {
	Rounds int            `json:"rounds"`
	States map[string]int `json:"states"`
}

type p149ReconcileFile struct {
	Schema  string                        `json:"schema"`
	Total   int                           `json:"total"`
	Classes map[string]p149ReconcileClass `json:"classes"`
}

type p149VerdictClass struct {
	RoundsPlanned          int    `json:"roundsPlanned"`
	RoundsObserved         int    `json:"roundsObserved"`
	RequirementA           bool   `json:"requirementA"`
	RequirementB           bool   `json:"requirementB"`
	RequirementC           bool   `json:"requirementC"`
	NegativeControlsPassed int    `json:"negativeControlsPassed"`
	NegativeControlsTotal  int    `json:"negativeControlsTotal"`
	PositiveControlsPassed int    `json:"positiveControlsPassed"`
	PositiveControlsTotal  int    `json:"positiveControlsTotal"`
	MechanismHeaderWritten int    `json:"mechanismHeaderWritten"`
	MechanismHeaderSynced  int    `json:"mechanismHeaderSynced"`
	Verdict                string `json:"verdict"`
}

type p149GlobalChecks struct {
	TotalRounds      int  `json:"totalRounds"`
	Corruption       int  `json:"corruption"`
	Orphans          int  `json:"orphans"`
	JournalBindings  int  `json:"journalBindings"`
	PremiseSatisfied bool `json:"premiseSatisfied"`
}

type p149VerdictFile struct {
	Schema             string                      `json:"schema"`
	Premise            string                      `json:"premise"`
	Classes            map[string]p149VerdictClass `json:"classes"`
	DiscriminationGate bool                        `json:"discriminationGate"`
	GlobalChecks       p149GlobalChecks            `json:"globalChecks"`
	Verdict            string                      `json:"verdict"`
}

func p149SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func p149ZerosSHA256() string {
	return strings.Repeat("0", 64)
}

func p149WriteJSONFile(path string, value any) error {
	encoded, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, encoded, 0o644)
}

func p149WriteBytesFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// p149WriteExclusive creates one evidence file with O_CREATE|O_EXCL. It never
// truncates or replaces an existing path: the direct native entry must fail
// closed instead of overwriting on-disk evidence.
func p149WriteExclusive(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if len(data) > 0 {
		if _, err := file.Write(data); err != nil {
			_ = file.Close()
			return err
		}
	}
	return file.Close()
}

func p149CreateExclusiveEmpty(path string) error {
	return p149WriteExclusive(path, nil)
}

func p149WriteJSONFileExclusive(path string, value any) error {
	encoded, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	return p149WriteExclusive(path, encoded)
}

func p149WriteBytesFileExclusive(path string, data []byte) error {
	return p149WriteExclusive(path, data)
}

// p149WriteFileAtomic publishes a new file atomically without replacing an
// existing path: the complete bytes go to a temporary file in the same
// directory and the temporary name is then moved onto the final name with the
// production no-replace write-through primitive (MoveFileExW without
// MOVEFILE_REPLACE_EXISTING). The final name therefore appears only after the
// bytes are complete, an existing target fails with fs.ErrExist, and no
// temporary name survives the publish (the older hard-link publish could be
// interrupted by the parent kill between link and unlink).
func p149WriteFileAtomic(path string, data []byte) error {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return err
	}
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("refusing to replace existing file: %s", path)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	temp, err := os.CreateTemp(directory, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		_ = os.Remove(tempName)
		return err
	}
	if err := temp.Close(); err != nil {
		_ = os.Remove(tempName)
		return err
	}
	if err := moveReplaySlotWriteThrough(tempName, path); err != nil {
		_ = os.Remove(tempName)
		return err
	}
	return nil
}

func p149ChildEnv(values map[string]string) []string {
	env := make([]string, 0, len(os.Environ())+len(values))
	for _, entry := range os.Environ() {
		name := entry
		if index := strings.IndexByte(entry, '='); index >= 0 {
			name = entry[:index]
		}
		if strings.HasPrefix(name, "PROOFRAIL_P149_") {
			continue
		}
		env = append(env, entry)
	}
	for name, value := range values {
		env = append(env, name+"="+value)
	}
	return env
}

// p149TraceBindingOK requires an exact contiguous prefix: the trace length
// must be cutIndex+1 and trace[i] must equal stages[i] for every index up to
// the cut. Skipping a stage is never a valid prefix.
func p149TraceBindingOK(trace []string, cut string) bool {
	stages := p149Stages()
	cutIndex := p149StageIndex(cut)
	if cutIndex < 0 || len(trace) != cutIndex+1 {
		return false
	}
	for index := 0; index <= cutIndex; index++ {
		if trace[index] != stages[index] {
			return false
		}
	}
	return true
}

func p149StringArrayEquals(left []string, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

// p149TrimJSON strips only the declared UTF-8 BOM compatibility preamble
// before JSON decoding, mirroring the PowerShell verifier's BOM tolerance. It
// must never trim whitespace: non-JSON whitespace such as 0x0B has to reach
// evidence.Canonicalize unchanged so the strict raw JSON validation rejects
// it instead of silently accepting a trailing vertical tab.
func p149TrimJSON(raw []byte) []byte {
	return bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
}

// p149IsJSONSpace reports whether b is one of the four JSON whitespace bytes
// (RFC 8259): space, horizontal tab, line feed and carriage return.
func p149IsJSONSpace(b byte) bool {
	return b == 0x20 || b == 0x09 || b == 0x0A || b == 0x0D
}

// p149JSONSpaceCopy returns a view of raw with only JSON whitespace trimmed
// from both ends. It exists solely for root-shape checks: the original
// BOM-stripped bytes are what go to evidence.Canonicalize and json.Unmarshal,
// so a non-JSON whitespace byte is never swallowed before strict validation.
func p149JSONSpaceCopy(raw []byte) []byte {
	start := 0
	for start < len(raw) && p149IsJSONSpace(raw[start]) {
		start++
	}
	end := len(raw)
	for end > start && p149IsJSONSpace(raw[end-1]) {
		end--
	}
	return raw[start:end]
}

// p149RawJSONObject decodes a JSON document whose root must be an object and
// returns the raw member map. It rejects null, arrays, scalars and unparseable
// input so a JSON null can never masquerade as a zero-value decoded struct.
//
// Only the declared UTF-8 BOM is stripped. The remaining raw bytes go to
// evidence.Canonicalize for strict raw JSON validation (duplicate object keys,
// invalid UTF-8, invalid escapes and trailing data) before any map decode;
// the JSON-whitespace-trimmed copy is used only for the root shape check.
// encoding/json alone silently lets the last duplicate key win, so a duplicate
// metadata field could otherwise mask a tampered value.
func p149RawJSONObject(raw []byte) (map[string]json.RawMessage, bool) {
	body := p149TrimJSON(raw)
	shape := p149JSONSpaceCopy(body)
	if len(shape) < 2 || shape[0] != '{' || shape[len(shape)-1] != '}' {
		return nil, false
	}
	if _, err := evidence.Canonicalize(body); err != nil {
		return nil, false
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(body, &object); err != nil || object == nil {
		return nil, false
	}
	return object, true
}

// p149ExactKeyProblem enforces exact case-sensitive key names: every required
// key must be present and every present key must be required or optional.
// Go's encoding/json otherwise matches struct fields case-insensitively, so a
// ROUNDID key would decode into roundId instead of failing closed.
func p149ExactKeyProblem(object map[string]json.RawMessage, required, optional []string) string {
	allowed := make(map[string]struct{}, len(required)+len(optional))
	missing := make([]string, 0)
	for _, key := range required {
		allowed[key] = struct{}{}
		if _, ok := object[key]; !ok {
			missing = append(missing, key)
		}
	}
	for _, key := range optional {
		allowed[key] = struct{}{}
	}
	unexpected := make([]string, 0)
	for key := range object {
		if _, ok := allowed[key]; !ok {
			unexpected = append(unexpected, key)
		}
	}
	if len(missing) == 0 && len(unexpected) == 0 {
		return ""
	}
	sort.Strings(missing)
	sort.Strings(unexpected)
	return fmt.Sprintf("missing [%s], unexpected [%s]", strings.Join(missing, ", "), strings.Join(unexpected, ", "))
}

var (
	p149PlanEntryKeys = []string{"roundId", "class", "stage", "index"}
	p149PremiseKeys   = []string{
		"schema", "platform", "premise", "buildTags", "volume", "injection",
		"powerLossCovered", "roundsPerCell", "classes", "stages",
		"prebuildShape", "productionWiring",
		"launchIdentityPayloadBytes", "launchIdentityPayloadSha256",
		"terminalClosurePayloadBytes", "terminalClosurePayloadSha256",
		"launchIdentityIntentRecordHash", "terminalClosureIntentRecordHash",
		"terminalClosureCompletionHash",
	}
	p149VolumeKeys        = []string{"satisfied", "driveType", "filesystem", "local"}
	p149MarkerKeys        = []string{"schema", "roundId", "class", "stage", "cut", "pid", "trace", "mechanisms", "cutAt"}
	p149RoundRequiredKeys = []string{
		"schema", "roundId", "class", "stage", "cut", "roundIndex", "requestId",
		"pid", "killed", "exitCode", "markerFile", "markerSha256", "slotFile",
		"slotSize", "slotSha256", "headerMagicOk", "headerPayloadLen", "reopen",
		"recordedAt",
	}
	p149RoundOptionalKeys = []string{"error", "killError", "reapError"}
	p149ReopenKeys        = []string{
		"prebuildSetConsistent", "sixSlotPrebuildComplete",
		"prerequisiteIntentPresent", "prerequisiteIntentRecordHash",
		"state", "found", "decodeOk", "corruption",
	}
	p149JournalKeys = []string{"seq", "roundId", "class", "stage", "pid", "markerSha256", "slotSha256", "roundSha256", "prev"}
)

func p149IsLowerHex64(value string) bool {
	if len(value) != 64 {
		return false
	}
	for index := 0; index < len(value); index++ {
		char := value[index]
		if (char < '0' || char > '9') && (char < 'a' || char > 'f') {
			return false
		}
	}
	return true
}

// p149IsHashRef validates the production record-hash reference shape
// sha256:<64 lowercase hex>, the form shared by all store record digests.
func p149IsHashRef(value string) bool {
	if !strings.HasPrefix(value, "sha256:") {
		return false
	}
	return p149IsLowerHex64(value[len("sha256:"):])
}

// p149RawStrict decodes one raw JSON value into T and rejects JSON null,
// wrong JSON types and non-scalar values where a scalar is expected. The
// pointer decode distinguishes JSON null (pointer stays nil, no error) from a
// real value, so evidence fields can never silently decode to zero values.
func p149RawStrict[T any](raw json.RawMessage) (T, bool) {
	var zero T
	trimmed := p149JSONSpaceCopy(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return zero, false
	}
	var pointer *T
	if err := json.Unmarshal(trimmed, &pointer); err != nil || pointer == nil {
		return zero, false
	}
	return *pointer, true
}

// p149StrictField extracts one required evidence field with strict non-null
// JSON type validation. Problems carry a stable label so diagnostics name the
// exact field and expected type.
func p149StrictField[T any](object map[string]json.RawMessage, key, label, kind string, problems *[]string) (T, bool) {
	var zero T
	raw, ok := object[key]
	if !ok {
		*problems = append(*problems, label+" is missing")
		return zero, false
	}
	trimmed := p149JSONSpaceCopy(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*problems = append(*problems, label+" must not be JSON null; want "+kind)
		return zero, false
	}
	value, ok := p149RawStrict[T](trimmed)
	if !ok {
		*problems = append(*problems, label+" must be a JSON "+kind)
		return zero, false
	}
	return value, true
}

// p149StrictStringArrayField requires a JSON array whose items are all JSON
// strings; null, objects, scalars and null/wrong-type items are rejected.
func p149StrictStringArrayField(object map[string]json.RawMessage, key, label string, problems *[]string) ([]string, bool) {
	raw, ok := object[key]
	if !ok {
		*problems = append(*problems, label+" is missing")
		return nil, false
	}
	trimmed := p149JSONSpaceCopy(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*problems = append(*problems, label+" must not be JSON null; want array of strings")
		return nil, false
	}
	if trimmed[0] != '[' {
		*problems = append(*problems, label+" must be a JSON array of strings")
		return nil, false
	}
	var items []json.RawMessage
	if err := json.Unmarshal(trimmed, &items); err != nil || items == nil {
		*problems = append(*problems, label+" must be a JSON array of strings")
		return nil, false
	}
	values := make([]string, 0, len(items))
	for index, item := range items {
		value, ok := p149RawStrict[string](item)
		if !ok {
			*problems = append(*problems, fmt.Sprintf("%s[%d] must be a JSON string", label, index))
			return nil, false
		}
		values = append(values, value)
	}
	return values, true
}

// p149StrictObjectField requires a non-null JSON object and returns its raw
// member map so nested required keys and types can be validated.
func p149StrictObjectField(object map[string]json.RawMessage, key, label string, problems *[]string) (map[string]json.RawMessage, bool) {
	raw, ok := object[key]
	if !ok {
		*problems = append(*problems, label+" is missing")
		return nil, false
	}
	trimmed := p149JSONSpaceCopy(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*problems = append(*problems, label+" must not be JSON null; want object")
		return nil, false
	}
	child, ok := p149RawJSONObject(trimmed)
	if !ok {
		*problems = append(*problems, label+" must be a JSON object")
		return nil, false
	}
	return child, true
}

// p149DecodePremiseStrict validates every required premise and volume field
// type against the raw object before the typed value can satisfy the premise.
func p149DecodePremiseStrict(object map[string]json.RawMessage) (p149PremiseFile, []string) {
	var premise p149PremiseFile
	var problems []string
	premise.Schema, _ = p149StrictField[string](object, "schema", "schema", "string", &problems)
	premise.Platform, _ = p149StrictField[string](object, "platform", "platform", "string", &problems)
	premise.Premise, _ = p149StrictField[string](object, "premise", "premise", "string", &problems)
	premise.BuildTags, _ = p149StrictStringArrayField(object, "buildTags", "buildTags", &problems)
	volume, volumeOK := p149StrictObjectField(object, "volume", "volume", &problems)
	if volumeOK {
		if keyProblem := p149ExactKeyProblem(volume, p149VolumeKeys, nil); keyProblem != "" {
			problems = append(problems, "volume keys mismatch: "+keyProblem)
		}
		premise.Volume.Satisfied, _ = p149StrictField[bool](volume, "satisfied", "volume.satisfied", "boolean", &problems)
		premise.Volume.DriveType, _ = p149StrictField[string](volume, "driveType", "volume.driveType", "string", &problems)
		premise.Volume.Filesystem, _ = p149StrictField[string](volume, "filesystem", "volume.filesystem", "string", &problems)
		premise.Volume.Local, _ = p149StrictField[bool](volume, "local", "volume.local", "boolean", &problems)
	}
	premise.Injection, _ = p149StrictField[string](object, "injection", "injection", "string", &problems)
	premise.PowerLossCovered, _ = p149StrictField[bool](object, "powerLossCovered", "powerLossCovered", "boolean", &problems)
	premise.RoundsPerCell, _ = p149StrictField[int](object, "roundsPerCell", "roundsPerCell", "integer", &problems)
	premise.Classes, _ = p149StrictStringArrayField(object, "classes", "classes", &problems)
	premise.Stages, _ = p149StrictStringArrayField(object, "stages", "stages", &problems)
	premise.PrebuildShape, _ = p149StrictField[string](object, "prebuildShape", "prebuildShape", "string", &problems)
	premise.ProductionWiring, _ = p149StrictField[string](object, "productionWiring", "productionWiring", "string", &problems)
	premise.LaunchIdentityPayloadBytes, _ = p149StrictField[int](object, "launchIdentityPayloadBytes", "launchIdentityPayloadBytes", "integer", &problems)
	premise.LaunchIdentityPayloadSha256, _ = p149StrictField[string](object, "launchIdentityPayloadSha256", "launchIdentityPayloadSha256", "string", &problems)
	premise.TerminalClosurePayloadBytes, _ = p149StrictField[int](object, "terminalClosurePayloadBytes", "terminalClosurePayloadBytes", "integer", &problems)
	premise.TerminalClosurePayloadSha256, _ = p149StrictField[string](object, "terminalClosurePayloadSha256", "terminalClosurePayloadSha256", "string", &problems)
	premise.LaunchIdentityIntentRecordHash, _ = p149StrictField[string](object, "launchIdentityIntentRecordHash", "launchIdentityIntentRecordHash", "string", &problems)
	premise.TerminalClosureIntentRecordHash, _ = p149StrictField[string](object, "terminalClosureIntentRecordHash", "terminalClosureIntentRecordHash", "string", &problems)
	premise.TerminalClosureCompletionHash, _ = p149StrictField[string](object, "terminalClosureCompletionHash", "terminalClosureCompletionHash", "string", &problems)
	return premise, problems
}

// p149DecodeMarkerStrict validates every required marker field type.
func p149DecodeMarkerStrict(object map[string]json.RawMessage) (p149MarkerFile, []string) {
	var marker p149MarkerFile
	var problems []string
	marker.Schema, _ = p149StrictField[string](object, "schema", "schema", "string", &problems)
	marker.RoundID, _ = p149StrictField[string](object, "roundId", "roundId", "string", &problems)
	marker.Class, _ = p149StrictField[string](object, "class", "class", "string", &problems)
	marker.Stage, _ = p149StrictField[string](object, "stage", "stage", "string", &problems)
	marker.Cut, _ = p149StrictField[string](object, "cut", "cut", "string", &problems)
	marker.PID, _ = p149StrictField[int](object, "pid", "pid", "integer", &problems)
	marker.Trace, _ = p149StrictStringArrayField(object, "trace", "trace", &problems)
	marker.Mechanisms, _ = p149StrictStringArrayField(object, "mechanisms", "mechanisms", &problems)
	marker.CutAt, _ = p149StrictField[string](object, "cutAt", "cutAt", "string", &problems)
	return marker, problems
}

// p149DecodeReopenStrict validates every required reopen field type.
func p149DecodeReopenStrict(object map[string]json.RawMessage) (p149ReopenObservation, []string) {
	var reopen p149ReopenObservation
	var problems []string
	reopen.PrebuildSetConsistent, _ = p149StrictField[bool](object, "prebuildSetConsistent", "prebuildSetConsistent", "boolean", &problems)
	reopen.SixSlotPrebuildComplete, _ = p149StrictField[bool](object, "sixSlotPrebuildComplete", "sixSlotPrebuildComplete", "boolean", &problems)
	present, presentOK := p149StrictField[bool](object, "prerequisiteIntentPresent", "prerequisiteIntentPresent", "boolean", &problems)
	reopen.PrerequisiteIntentPresent = present
	reopen.prerequisiteIntentPresentValid = presentOK
	hash, hashOK := p149StrictField[string](object, "prerequisiteIntentRecordHash", "prerequisiteIntentRecordHash", "string", &problems)
	reopen.PrerequisiteIntentRecordHash = hash
	reopen.prerequisiteIntentRecordHashValid = hashOK
	reopen.State, _ = p149StrictField[string](object, "state", "state", "string", &problems)
	reopen.Found, _ = p149StrictField[bool](object, "found", "found", "boolean", &problems)
	reopen.DecodeOk, _ = p149StrictField[bool](object, "decodeOk", "decodeOk", "boolean", &problems)
	reopen.Corruption, _ = p149StrictField[bool](object, "corruption", "corruption", "boolean", &problems)
	return reopen, problems
}

// p149DecodeRoundStrict validates every required round.json field type plus the
// optional error/killError/reapError fields, which must be JSON strings when
// present (JSON null is rejected, not treated as absent).
func p149DecodeRoundStrict(object map[string]json.RawMessage) (p149RoundRecord, []string) {
	var round p149RoundRecord
	var problems []string
	round.Schema, _ = p149StrictField[string](object, "schema", "schema", "string", &problems)
	round.RoundID, _ = p149StrictField[string](object, "roundId", "roundId", "string", &problems)
	round.Class, _ = p149StrictField[string](object, "class", "class", "string", &problems)
	round.Stage, _ = p149StrictField[string](object, "stage", "stage", "string", &problems)
	round.Cut, _ = p149StrictField[string](object, "cut", "cut", "string", &problems)
	round.RoundIndex, _ = p149StrictField[int](object, "roundIndex", "roundIndex", "integer", &problems)
	round.RequestID, _ = p149StrictField[string](object, "requestId", "requestId", "string", &problems)
	round.PID, _ = p149StrictField[int](object, "pid", "pid", "integer", &problems)
	round.Killed, _ = p149StrictField[bool](object, "killed", "killed", "boolean", &problems)
	round.ExitCode, _ = p149StrictField[int](object, "exitCode", "exitCode", "integer", &problems)
	round.MarkerFile, _ = p149StrictField[string](object, "markerFile", "markerFile", "string", &problems)
	round.MarkerSha256, _ = p149StrictField[string](object, "markerSha256", "markerSha256", "string", &problems)
	round.SlotFile, _ = p149StrictField[string](object, "slotFile", "slotFile", "string", &problems)
	round.SlotSize, _ = p149StrictField[int](object, "slotSize", "slotSize", "integer", &problems)
	round.SlotSha256, _ = p149StrictField[string](object, "slotSha256", "slotSha256", "string", &problems)
	round.HeaderMagicOk, _ = p149StrictField[bool](object, "headerMagicOk", "headerMagicOk", "boolean", &problems)
	round.HeaderPayloadLen, _ = p149StrictField[uint64](object, "headerPayloadLen", "headerPayloadLen", "unsigned integer", &problems)
	reopen, reopenOK := p149StrictObjectField(object, "reopen", "reopen", &problems)
	if reopenOK {
		if keyProblem := p149ExactKeyProblem(reopen, p149ReopenKeys, nil); keyProblem != "" {
			problems = append(problems, "reopen keys mismatch: "+keyProblem)
		}
		decodedReopen, reopenProblems := p149DecodeReopenStrict(reopen)
		for _, problem := range reopenProblems {
			problems = append(problems, "reopen."+problem)
		}
		round.Reopen = decodedReopen
	}
	round.RecordedAt, _ = p149StrictField[string](object, "recordedAt", "recordedAt", "string", &problems)
	optionalFields := []struct {
		key     string
		pointer *string
	}{
		{key: "error", pointer: &round.Error},
		{key: "killError", pointer: &round.KillError},
		{key: "reapError", pointer: &round.ReapError},
	}
	for _, optional := range optionalFields {
		raw, present := object[optional.key]
		if !present {
			continue
		}
		trimmed := p149JSONSpaceCopy(raw)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			problems = append(problems, optional.key+" must be a JSON string when present")
			continue
		}
		value, ok := p149RawStrict[string](trimmed)
		if !ok {
			problems = append(problems, optional.key+" must be a JSON string when present")
			continue
		}
		*optional.pointer = value
	}
	return round, problems
}

// p149DecodeJournalStrict validates every required journal line field type.
func p149DecodeJournalStrict(object map[string]json.RawMessage) (p149JournalLine, []string) {
	var entry p149JournalLine
	var problems []string
	entry.Seq, _ = p149StrictField[int](object, "seq", "seq", "integer", &problems)
	entry.RoundID, _ = p149StrictField[string](object, "roundId", "roundId", "string", &problems)
	entry.Class, _ = p149StrictField[string](object, "class", "class", "string", &problems)
	entry.Stage, _ = p149StrictField[string](object, "stage", "stage", "string", &problems)
	entry.PID, _ = p149StrictField[int](object, "pid", "pid", "integer", &problems)
	entry.MarkerSha256, _ = p149StrictField[string](object, "markerSha256", "markerSha256", "string", &problems)
	entry.SlotSha256, _ = p149StrictField[string](object, "slotSha256", "slotSha256", "string", &problems)
	entry.RoundSha256, _ = p149StrictField[string](object, "roundSha256", "roundSha256", "string", &problems)
	entry.Prev, _ = p149StrictField[string](object, "prev", "prev", "string", &problems)
	return entry, problems
}

// p149DecodePlanEntryStrict validates every required plan entry field type.
func p149DecodePlanEntryStrict(object map[string]json.RawMessage) (p149PlanEntry, []string) {
	var entry p149PlanEntry
	var problems []string
	entry.RoundID, _ = p149StrictField[string](object, "roundId", "roundId", "string", &problems)
	entry.Class, _ = p149StrictField[string](object, "class", "class", "string", &problems)
	entry.Stage, _ = p149StrictField[string](object, "stage", "stage", "string", &problems)
	entry.Index, _ = p149StrictField[int](object, "index", "index", "integer", &problems)
	return entry, problems
}

// p149MechanismEvidenceOK derives mechanism evidence from the marker trace AND
// the explicit mechanism tokens. It never consults post-kill slot state.
func p149MechanismEvidenceOK(stage string, trace []string, mechanisms []string) bool {
	if !p149TraceBindingOK(trace, stage) {
		return false
	}
	return p149StringArrayEquals(mechanisms, p149ExpectedMechanisms(stage))
}

// p149SlotStageShapeProblem validates the exact slot.bin shape a stage must
// leave behind for the frozen class payload:
//   - slot-created: exactly the 16-byte empty header;
//   - slot-written / slot-data-synced: header payloadLen 0 plus the complete
//     uncommitted class payload tail (size > 16);
//   - slot-header-written / slot-header-synced: committed header whose
//     payloadLen, total size, bytes and SHA-256 match the class payload, or
//     (when requireCommittedHeader is false) the canonical absent shapes used
//     by attributable counterexamples (16 bytes, or 16 bytes plus the exact
//     class payload tail).
//
// The matrix pins requireCommittedHeader=true; verification accepts the
// absent shapes so a real missing-header counterexample remains classifiable.
func p149SlotStageShapeProblem(stage string, raw []byte, classPayload []byte, requireCommittedHeader bool) string {
	if len(raw) < replaySlotHeaderSize {
		return fmt.Sprintf("slot.bin is %d bytes, shorter than the 16-byte header", len(raw))
	}
	payloadLen := binary.LittleEndian.Uint64(raw[len(replaySlotMagic):replaySlotHeaderSize])
	switch stage {
	case replaySlotStageCreated:
		if len(raw) != replaySlotHeaderSize {
			return fmt.Sprintf("slot-created size = %d, want exactly %d", len(raw), replaySlotHeaderSize)
		}
		if payloadLen != 0 {
			return fmt.Sprintf("slot-created header payloadLen = %d, want 0", payloadLen)
		}
		return ""
	case replaySlotStageWritten, replaySlotStageDataSynced:
		if payloadLen != 0 {
			return fmt.Sprintf("%s header payloadLen = %d, want 0", stage, payloadLen)
		}
		if len(raw) <= replaySlotHeaderSize {
			return fmt.Sprintf("%s slot size = %d, want > %d carrying the uncommitted class payload", stage, len(raw), replaySlotHeaderSize)
		}
		tail := raw[replaySlotHeaderSize:]
		if len(tail) != len(classPayload) {
			return fmt.Sprintf("%s payload tail size = %d, want class payload bytes %d", stage, len(tail), len(classPayload))
		}
		if !bytes.Equal(tail, classPayload) || p149SHA256Hex(tail) != p149SHA256Hex(classPayload) {
			return fmt.Sprintf("%s payload tail does not match the frozen class payload", stage)
		}
		return ""
	case replaySlotStageHeaderWritten, replaySlotStageHeaderSynced:
		if payloadLen == 0 && !requireCommittedHeader {
			if len(raw) == replaySlotHeaderSize {
				return ""
			}
			if len(raw) == replaySlotHeaderSize+len(classPayload) && bytes.Equal(raw[replaySlotHeaderSize:], classPayload) {
				return ""
			}
			return fmt.Sprintf("%s absent slot shape invalid: size = %d, want %d or %d", stage, len(raw), replaySlotHeaderSize, replaySlotHeaderSize+len(classPayload))
		}
		if payloadLen != uint64(len(classPayload)) {
			return fmt.Sprintf("%s header payloadLen = %d, want class payload bytes %d", stage, payloadLen, len(classPayload))
		}
		if len(raw) != replaySlotHeaderSize+len(classPayload) {
			return fmt.Sprintf("%s slot size = %d, want %d", stage, len(raw), replaySlotHeaderSize+len(classPayload))
		}
		payload := raw[replaySlotHeaderSize:]
		if !bytes.Equal(payload, classPayload) || p149SHA256Hex(payload) != p149SHA256Hex(classPayload) {
			return fmt.Sprintf("%s payload does not match the frozen class payload", stage)
		}
		return ""
	default:
		return "unknown stage " + stage
	}
}

// p149HeaderMagicOK mirrors the PS verifier's raw slot rule: a file shorter
// than the full 16-byte header is flagged headerMagicOk=false even when its
// first bytes contain the magic prefix.
func p149HeaderMagicOK(raw []byte) bool {
	return len(raw) >= replaySlotHeaderSize && bytes.Equal(raw[:len(replaySlotMagic)], replaySlotMagic[:])
}

// p149FixtureFields are the class-specific binding fields extracted from a
// frozen payload fixture (payload/<class>.bin).
type p149FixtureFields struct {
	RecordHash       string
	LaunchID         string
	RequestID        string
	IntentRecordHash string
	CompletionHash   string
}

// p149ParseFixture extracts the class-specific fields from one frozen payload
// fixture. It is used both by the verifier's premise checks and by the slot
// classifier so the discriminator fields are pinned from the fixture bytes and
// never from round self-report.
func p149ParseFixture(class string, payload []byte) (p149FixtureFields, bool) {
	var fields p149FixtureFields
	object, ok := p149RawJSONObject(payload)
	if !ok {
		return fields, false
	}
	recordHashRaw, ok := object["recordHash"]
	if !ok {
		return fields, false
	}
	recordHash, ok := p149RawStrict[string](recordHashRaw)
	if !ok || !p149IsHashRef(recordHash) {
		return fields, false
	}
	fields.RecordHash = recordHash
	switch class {
	case p149ClassLaunchIdentity:
		identityRaw, ok := object["identity"]
		if !ok {
			return p149FixtureFields{}, false
		}
		identity, ok := p149RawJSONObject(identityRaw)
		if !ok {
			return p149FixtureFields{}, false
		}
		launchID, ok := p149FixtureString(identity, "launchId")
		if !ok {
			return p149FixtureFields{}, false
		}
		requestID, ok := p149FixtureString(identity, "requestId")
		if !ok {
			return p149FixtureFields{}, false
		}
		intentHash, ok := p149FixtureString(identity, "intentRecordHash")
		if !ok || !p149IsHashRef(intentHash) {
			return p149FixtureFields{}, false
		}
		fields.LaunchID = launchID
		fields.RequestID = requestID
		fields.IntentRecordHash = intentHash
		return fields, true
	case p149ClassTerminalClosure:
		closureRaw, ok := object["closure"]
		if !ok {
			return p149FixtureFields{}, false
		}
		closure, ok := p149RawJSONObject(closureRaw)
		if !ok {
			return p149FixtureFields{}, false
		}
		requestID, ok := p149FixtureString(closure, "requestId")
		if !ok {
			return p149FixtureFields{}, false
		}
		intentHash, ok := p149FixtureString(closure, "intentRecordHash")
		if !ok || !p149IsHashRef(intentHash) {
			return p149FixtureFields{}, false
		}
		completionHash, ok := p149FixtureString(closure, "completionHash")
		if !ok || !p149IsHashRef(completionHash) {
			return p149FixtureFields{}, false
		}
		fields.RequestID = requestID
		fields.IntentRecordHash = intentHash
		fields.CompletionHash = completionHash
		return fields, true
	default:
		return p149FixtureFields{}, false
	}
}

func p149FixtureString(object map[string]json.RawMessage, key string) (string, bool) {
	raw, ok := object[key]
	if !ok {
		return "", false
	}
	value, ok := p149RawStrict[string](raw)
	if !ok || value == "" {
		return "", false
	}
	return value, true
}

// p149ClassExpectation is the frozen per-class expectation shared by the helper
// process, the matrix parent and the independent recomputer.
type p149ClassExpectation struct {
	Class          string
	RequestID      string
	LaunchID       string
	Payload        []byte
	IntentHash     string
	CompletionHash string
}

// p149ClassPayloadFor builds one class payload through the production record
// constructors and asserts the canonical bytes equal the production wire form
// (canonical JSON plus the trailing LF) byte for byte.
func p149ClassPayloadFor(t *testing.T, class string) p149ClassExpectation {
	t.Helper()
	requestID := p149RequestIDForClass(class)
	if requestID == "" {
		t.Fatalf("unknown P149 class %q", class)
	}
	request := replayStoreRequestRecord(t, requestID)
	switch class {
	case p149ClassLaunchIdentity:
		receipt := launchReceiptRecordFor(t, request)
		identity := launchIdentityRecordFor(t, receipt)
		canonical, err := evidence.EncodeCanonical(identity)
		if err != nil {
			t.Fatalf("encode launch-identity payload: %v", err)
		}
		payload := append(append([]byte{}, canonical...), '\n')
		wire := append(launchWire(t, identity), '\n')
		if !bytes.Equal(payload, wire) {
			t.Fatal("launch-identity payload is not byte-identical to the production wire bytes")
		}
		return p149ClassExpectation{
			Class:      class,
			RequestID:  requestID,
			LaunchID:   p149LaunchIDForRequest(requestID),
			Payload:    payload,
			IntentHash: receipt.RecordHash,
		}
	case p149ClassTerminalClosure:
		intent := terminalIntentRecordFor(t, request, "completion-"+requestID)
		closure := terminalClosureRecordFor(t, intent)
		canonical, err := evidence.EncodeCanonical(closure)
		if err != nil {
			t.Fatalf("encode terminal-closure payload: %v", err)
		}
		payload := append(append([]byte{}, canonical...), '\n')
		wire := append(launchWire(t, closure), '\n')
		if !bytes.Equal(payload, wire) {
			t.Fatal("terminal-closure payload is not byte-identical to the production wire bytes")
		}
		return p149ClassExpectation{
			Class:          class,
			RequestID:      requestID,
			Payload:        payload,
			IntentHash:     intent.RecordHash,
			CompletionHash: intent.Intent.Completion.RecordHash,
		}
	}
	t.Fatalf("unknown P149 class %q", class)
	return p149ClassExpectation{}
}

// p149ClassExpectations returns both class expectations and pins that the two
// payloads differ and both exceed the 16-byte slot header.
func p149ClassExpectations(t *testing.T) map[string]p149ClassExpectation {
	t.Helper()
	expectations := make(map[string]p149ClassExpectation, 2)
	for _, class := range p149Classes() {
		expectations[class] = p149ClassPayloadFor(t, class)
	}
	launch := expectations[p149ClassLaunchIdentity]
	terminal := expectations[p149ClassTerminalClosure]
	if len(launch.Payload) <= replaySlotHeaderSize || len(terminal.Payload) <= replaySlotHeaderSize {
		t.Fatal("pin: class payloads must be larger than the 16-byte slot header")
	}
	if bytes.Equal(launch.Payload, terminal.Payload) || p149SHA256Hex(launch.Payload) == p149SHA256Hex(terminal.Payload) {
		t.Fatal("pin: launch-identity and terminal-closure class payloads must differ")
	}
	if !p149IsHashRef(launch.IntentHash) || !p149IsHashRef(terminal.IntentHash) || !p149IsHashRef(terminal.CompletionHash) {
		t.Fatal("pin: class intent/completion record hashes must be sha256:<64 hex> references")
	}
	return expectations
}

// p149ClassPayloads returns the measured payload bytes per class.
func p149ClassPayloads(t *testing.T) map[string][]byte {
	t.Helper()
	expectations := p149ClassExpectations(t)
	payloads := make(map[string][]byte, 2)
	for class, expectation := range expectations {
		payloads[class] = expectation.Payload
	}
	return payloads
}

// p149ClassifySlotBytes applies the verifier's independent raw slot rules to
// the exact on-disk bytes, in the frozen order: header magic, uint64le payload
// length, exact total length, strict JSON only for a committed slot, then the
// class-specific field binding and the frozen payload fixture bytes. Any
// failure after the absent classification is corruption (fail-closed); an
// uncommitted intermediate state (payloadLen 0, total > 16) is always absent
// and never corruption.
func p149ClassifySlotBytes(class string, raw []byte, requestID string, payloadFixture []byte, intentHash, completionHash string) (state string, headerMagicOk bool, headerPayloadLen uint64, decodeOk bool) {
	headerMagicOk = p149HeaderMagicOK(raw)
	if len(raw) >= replaySlotHeaderSize {
		headerPayloadLen = binary.LittleEndian.Uint64(raw[len(replaySlotMagic):replaySlotHeaderSize])
	}
	if len(raw) < replaySlotHeaderSize || !headerMagicOk {
		return p149StateCorruption, headerMagicOk, headerPayloadLen, false
	}
	if headerPayloadLen == 0 {
		// 16 bytes is the prebuilt empty slot; more than 16 is a payload written
		// without a header commit. Both are absent and neither is corruption.
		return p149StateAbsent, headerMagicOk, headerPayloadLen, false
	}
	if headerPayloadLen > uint64(replayStoreRecordBound) {
		return p149StateCorruption, headerMagicOk, headerPayloadLen, false
	}
	if int64(len(raw)) != int64(replaySlotHeaderSize)+int64(headerPayloadLen) {
		return p149StateCorruption, headerMagicOk, headerPayloadLen, false
	}
	payload := raw[replaySlotHeaderSize:]
	if _, err := evidence.Canonicalize(payload); err != nil {
		return p149StateCorruption, headerMagicOk, headerPayloadLen, false
	}
	fixture, fixtureOK := p149ParseFixture(class, payloadFixture)
	if !fixtureOK || len(payloadFixture) <= replaySlotHeaderSize || !bytes.Equal(payload, payloadFixture) {
		return p149StateCorruption, headerMagicOk, headerPayloadLen, false
	}
	if p149SHA256Hex(payload) != p149SHA256Hex(payloadFixture) {
		return p149StateCorruption, headerMagicOk, headerPayloadLen, false
	}
	switch class {
	case p149ClassLaunchIdentity:
		record, err := DecodeAgentRunnerLaunchIdentityRecord(payload)
		if err != nil {
			return p149StateCorruption, headerMagicOk, headerPayloadLen, false
		}
		if record.Identity.LaunchID != p149LaunchIDForRequest(requestID) ||
			record.Identity.RequestID != requestID ||
			record.Identity.IntentRecordHash != intentHash ||
			record.RecordHash != fixture.RecordHash {
			return p149StateCorruption, headerMagicOk, headerPayloadLen, false
		}
	case p149ClassTerminalClosure:
		record, err := DecodeAgentRunnerTerminalClosureRecord(payload)
		if err != nil {
			return p149StateCorruption, headerMagicOk, headerPayloadLen, false
		}
		if record.Closure.RequestID != requestID ||
			record.Closure.IntentRecordHash != intentHash ||
			record.Closure.CompletionHash != completionHash ||
			record.RecordHash != fixture.RecordHash {
			return p149StateCorruption, headerMagicOk, headerPayloadLen, false
		}
	default:
		return p149StateCorruption, headerMagicOk, headerPayloadLen, false
	}
	return p149StateDispatchedUnknown, headerMagicOk, headerPayloadLen, true
}

// p149DecodeCommittedPayload validates one published payload through the
// production record decoder and the frozen class bindings: class fields
// (launchId/requestId/recordHash or requestId/recordHash/intentRecordHash/
// completionHash) first, then the exact frozen payload bytes. A failure is
// reported for corruption classification.
func p149DecodeCommittedPayload(expect p149ClassExpectation, payload []byte) (bool, string) {
	fixture, fixtureOK := p149ParseFixture(expect.Class, expect.Payload)
	if !fixtureOK {
		return false, "frozen class payload fixture is invalid"
	}
	switch expect.Class {
	case p149ClassLaunchIdentity:
		record, err := DecodeAgentRunnerLaunchIdentityRecord(payload)
		if err != nil {
			return false, "launch identity decode: " + err.Error()
		}
		if record.Identity.LaunchID != expect.LaunchID {
			return false, fmt.Sprintf("launch identity launchId %q does not match %q", record.Identity.LaunchID, expect.LaunchID)
		}
		if record.Identity.RequestID != expect.RequestID {
			return false, fmt.Sprintf("launch identity requestId %q does not match %q", record.Identity.RequestID, expect.RequestID)
		}
		if record.Identity.IntentRecordHash != expect.IntentHash {
			return false, fmt.Sprintf("launch identity intentRecordHash %q does not match %q", record.Identity.IntentRecordHash, expect.IntentHash)
		}
		if record.RecordHash != fixture.RecordHash {
			return false, fmt.Sprintf("launch identity recordHash %q does not match the frozen fixture recordHash", record.RecordHash)
		}
		if !bytes.Equal(payload, expect.Payload) {
			return false, "launch identity payload bytes do not match the frozen class payload"
		}
		return true, ""
	case p149ClassTerminalClosure:
		record, err := DecodeAgentRunnerTerminalClosureRecord(payload)
		if err != nil {
			return false, "terminal closure decode: " + err.Error()
		}
		if record.Closure.RequestID != expect.RequestID {
			return false, fmt.Sprintf("terminal closure requestId %q does not match %q", record.Closure.RequestID, expect.RequestID)
		}
		if record.Closure.IntentRecordHash != expect.IntentHash {
			return false, fmt.Sprintf("terminal closure intentRecordHash %q does not match %q", record.Closure.IntentRecordHash, expect.IntentHash)
		}
		if record.Closure.CompletionHash != expect.CompletionHash {
			return false, fmt.Sprintf("terminal closure completionHash %q does not match %q", record.Closure.CompletionHash, expect.CompletionHash)
		}
		if record.RecordHash != fixture.RecordHash {
			return false, fmt.Sprintf("terminal closure recordHash %q does not match the frozen fixture recordHash", record.RecordHash)
		}
		if !bytes.Equal(payload, expect.Payload) {
			return false, "terminal closure payload bytes do not match the frozen class payload"
		}
		return true, ""
	default:
		return false, "unknown class " + expect.Class
	}
}

type p149PrecheckStamp struct {
	size   int64
	sha256 string
}

// p149InspectReopenedSlot reopens the store on the same root and verifies the
// six-slot prebuild precondition BEFORE classifying the target slot:
//
//   - precheck: prebuild-set.jsonl, the production four slots (R/C/L/T) and the
//     two contract slots (launch-identity and terminal-closure) must all exist
//     as regular files; their size/SHA-256 are stamped;
//   - then the production PrebuildReplaySlots runs and every stamped artifact
//     must survive unchanged (no slot and no set record is rewritten);
//   - after the call the two contract slots must classify through the
//     production inspectReplaySlot without error (empty 16-byte header or a
//     valid committed slot);
//   - the prerequisite intent record is read through the production slot read
//     path (LaunchReceipt / TerminalIntent), never through the plain readers;
//   - the target slot is classified through the production readReplaySlot and,
//     when committed, validated through the production record decoders plus
//     the frozen class bindings.
//
// A missing or invalid prebuild artifact is reported fail-closed and is never
// silently rebuilt by the production first-prebuild branch.
func p149InspectReopenedSlot(expect p149ClassExpectation, storeRoot string) (p149ReopenObservation, []byte, string) {
	observation := p149ReopenObservation{
		PrebuildSetConsistent:             false,
		SixSlotPrebuildComplete:           false,
		PrerequisiteIntentPresent:         false,
		PrerequisiteIntentRecordHash:      "",
		State:                             p149StateCorruption,
		Found:                             false,
		DecodeOk:                          false,
		Corruption:                        true,
		prerequisiteIntentPresentValid:    true,
		prerequisiteIntentRecordHashValid: true,
	}
	store, err := newAgentRunnerReplayStoreAt(storeRoot)
	if err != nil {
		return observation, []byte{}, "reopen store: " + err.Error()
	}
	identityPath, identityErr := store.launchIdentityPath(p149LaunchIDForRequest(expect.RequestID))
	if identityErr != nil {
		return observation, []byte{}, "reopen launch-identity slot path: " + identityErr.Error()
	}
	closurePath, closureErr := store.terminalClosurePath(expect.RequestID)
	if closureErr != nil {
		return observation, []byte{}, "reopen terminal-closure slot path: " + closureErr.Error()
	}
	targetPath := closurePath
	if expect.Class == p149ClassLaunchIdentity {
		targetPath = identityPath
	}
	readTargetRaw := func() []byte {
		raw, readErr := os.ReadFile(targetPath)
		if readErr != nil {
			return []byte{}
		}
		return raw
	}

	prebuildSetPath := filepath.Join(storeRoot, agentRunnerReplayPrebuildSetFileName)
	productionPaths, pathErr := replayPrebuildSlotPaths(store, expect.RequestID)
	if pathErr != nil {
		return observation, readTargetRaw(), "reopen prebuild slot paths: " + pathErr.Error()
	}
	precheckPaths := append([]string{prebuildSetPath}, productionPaths...)
	precheckPaths = append(precheckPaths, identityPath, closurePath)
	precheckStamps := make(map[string]p149PrecheckStamp, len(precheckPaths))
	for _, path := range precheckPaths {
		info, statErr := os.Lstat(path)
		if statErr != nil || !info.Mode().IsRegular() {
			return observation, readTargetRaw(), fmt.Sprintf("reopen six-slot prebuild precheck failed: missing or non-regular %s", filepath.Base(path))
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return observation, readTargetRaw(), fmt.Sprintf("reopen six-slot prebuild precheck failed: read %s: %v", filepath.Base(path), readErr)
		}
		precheckStamps[path] = p149PrecheckStamp{size: int64(len(data)), sha256: p149SHA256Hex(data)}
	}

	if err := store.PrebuildReplaySlots([]string{expect.RequestID}); err != nil {
		return observation, readTargetRaw(), "reopen prebuild-set verification failed: " + err.Error()
	}
	if !store.slotsActive {
		return observation, readTargetRaw(), "reopen prebuild-set verification did not activate the store"
	}
	for _, path := range precheckPaths {
		info, statErr := os.Lstat(path)
		if statErr != nil || !info.Mode().IsRegular() {
			return observation, readTargetRaw(), fmt.Sprintf("reopen six-slot prebuild verification lost %s", filepath.Base(path))
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return observation, readTargetRaw(), fmt.Sprintf("reopen six-slot prebuild verification read %s: %v", filepath.Base(path), readErr)
		}
		before := precheckStamps[path]
		if int64(len(data)) != before.size || p149SHA256Hex(data) != before.sha256 {
			return observation, readTargetRaw(), fmt.Sprintf("reopen six-slot prebuild verification changed %s", filepath.Base(path))
		}
	}
	observation.PrebuildSetConsistent = true

	for _, path := range []string{identityPath, closurePath} {
		if _, _, inspectErr := inspectReplaySlot(path); inspectErr != nil {
			return observation, readTargetRaw(), fmt.Sprintf("reopen six-slot prebuild verification rejected %s: %v", filepath.Base(path), inspectErr)
		}
	}
	observation.SixSlotPrebuildComplete = true

	prereqProblem := ""
	if expect.Class == p149ClassLaunchIdentity {
		receipt, found, receiptErr := store.LaunchReceipt(expect.RequestID)
		if receiptErr != nil {
			prereqProblem = "prerequisite launch receipt read: " + receiptErr.Error()
		} else if found {
			observation.PrerequisiteIntentPresent = true
			observation.PrerequisiteIntentRecordHash = receipt.RecordHash
		}
	} else {
		intent, found, intentErr := store.TerminalIntent(expect.RequestID)
		if intentErr != nil {
			prereqProblem = "prerequisite terminal intent read: " + intentErr.Error()
		} else if found {
			observation.PrerequisiteIntentPresent = true
			observation.PrerequisiteIntentRecordHash = intent.RecordHash
		}
	}

	rawBytes, rawErr := os.ReadFile(targetPath)
	if rawErr != nil {
		rawBytes = []byte{}
	}
	payload, found, readErr := readReplaySlot(targetPath)
	switch {
	case readErr != nil:
		observation.State = p149StateCorruption
		observation.Found = false
		observation.DecodeOk = false
		observation.Corruption = true
	case !found:
		observation.State = p149StateAbsent
		observation.Found = false
		observation.DecodeOk = false
		observation.Corruption = false
	default:
		observation.Found = true
		decodeOK, decodeDetail := p149DecodeCommittedPayload(expect, payload)
		if decodeOK {
			observation.State = p149StateDispatchedUnknown
			observation.DecodeOk = true
			observation.Corruption = false
		} else {
			observation.State = p149StateCorruption
			observation.DecodeOk = false
			observation.Corruption = true
			readErr = errors.New(decodeDetail)
		}
	}

	diagnostic := ""
	if rawErr != nil {
		diagnostic = "read raw slot bytes: " + rawErr.Error()
	} else if readErr != nil {
		diagnostic = "slot classification: " + readErr.Error()
	}
	if diagnostic == "" && prereqProblem != "" {
		diagnostic = prereqProblem
	}
	return observation, rawBytes, diagnostic
}

func TestP149NativeDurabilityHelper(t *testing.T) {
	if os.Getenv(p149HelperEnv) != "1" {
		t.Skip("P149 native helper runs only as a matrix child")
	}
	// Bounded self-exit guard from helper entry: a missed parent kill must not
	// leave an orphan helper in any pre-marker phase (store construction,
	// prebuild, six-slot precondition, prerequisite seeding, payload build or
	// marker write). The 2-minute bound is far above the 30-second parent
	// timeout.
	selfExitTimer := time.AfterFunc(p149HelperSelfExitLimit, func() {
		fmt.Fprintln(os.Stderr, "P149 helper self-exit bound reached")
		os.Exit(3)
	})
	defer selfExitTimer.Stop()
	class := strings.TrimSpace(os.Getenv(p149ClassEnv))
	stage := strings.TrimSpace(os.Getenv(p149StageEnv))
	root := strings.TrimSpace(os.Getenv(p149RootEnv))
	markerPath := strings.TrimSpace(os.Getenv(p149MarkerEnv))
	roundID := strings.TrimSpace(os.Getenv(p149RoundEnv))
	requestID := strings.TrimSpace(os.Getenv(p149RequestIDEnv))
	roundsRaw := strings.TrimSpace(os.Getenv(p149RoundsEnv))
	if class != p149ClassLaunchIdentity && class != p149ClassTerminalClosure {
		t.Fatalf("unknown %s=%q", p149ClassEnv, class)
	}
	if p149StageIndex(stage) < 0 {
		t.Fatalf("unknown %s=%q", p149StageEnv, stage)
	}
	if roundsRaw != p149DefaultRoundsText {
		t.Fatalf("%s=%q must be exactly %s", p149RoundsEnv, roundsRaw, p149DefaultRoundsText)
	}
	if root == "" || markerPath == "" || roundID == "" || requestID == "" {
		t.Fatal("P149 helper requires ROOT, MARKER, ROUND and REQUEST_ID")
	}
	if requestID != p149RequestIDForClass(class) {
		t.Fatalf("%s=%q does not match the fixed per-class requestId %q", p149RequestIDEnv, requestID, p149RequestIDForClass(class))
	}
	expectations := p149ClassExpectations(t)
	expect := expectations[class]

	store, err := newAgentRunnerReplayStoreAt(root)
	if err != nil {
		t.Fatalf("construct replay store: %v", err)
	}
	// Real four-slot production prebuild: R, C, L, T become durable before any
	// publish.
	if err := store.PrebuildReplaySlots([]string{requestID}); err != nil {
		t.Fatalf("prebuild replay slots: %v", err)
	}
	if !store.slotsActive {
		t.Fatal("prebuild succeeded but the store is not activated for the slot path")
	}
	if got := store.PublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("store R/C durability after prebuild = %s, want proven (volume premise must be satisfied)", got)
	}
	if got := store.LaunchIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("launch-intent durability after prebuild = %s, want proven", got)
	}
	if got := store.TerminalIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("terminal-intent durability after prebuild = %s, want proven", got)
	}
	// Identity and closure have no production evidence entry and must stay
	// unproven regardless of activation: production gate untouched.
	if got := store.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch-identity durability after prebuild = %s, want unproven", got)
	}
	if got := store.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal-closure durability after prebuild = %s, want unproven", got)
	}
	// The legacy launch/terminal aggregates are strict ANDs over intent and the
	// identity/closure classes; the latter stay unproven, so both aggregates
	// stay unproven after activation too.
	if got := store.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("legacy launch aggregate after prebuild = %s, want unproven", got)
	}
	if got := store.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("legacy terminal aggregate after prebuild = %s, want unproven", got)
	}

	// Rig-side six-slot precondition: the two contract slots are created once
	// through the production createReplaySlotWindows primitive. An existing
	// target surfaces as an error and is never replaced.
	identityPath, err := store.launchIdentityPath(p149LaunchIDForRequest(requestID))
	if err != nil {
		t.Fatalf("launch-identity slot path: %v", err)
	}
	closurePath, err := store.terminalClosurePath(requestID)
	if err != nil {
		t.Fatalf("terminal-closure slot path: %v", err)
	}
	// Mechanism tokens start with the slot creation primitive. The token is
	// appended only after createReplaySlotWindows succeeds for the TARGET slot
	// of this round (never for the non-target slot, never on failure and never
	// reconstructed from the stage trace).
	targetSlotPath := closurePath
	if class == p149ClassLaunchIdentity {
		targetSlotPath = identityPath
	}
	mechanisms := make([]string, 0, 4)
	for _, path := range []string{identityPath, closurePath} {
		if err := createReplaySlotWindows(path); err != nil {
			t.Fatalf("create contract slot %s: %v", path, err)
		}
		if path == targetSlotPath {
			mechanisms = append(mechanisms, p149MechSlotCreate)
		}
	}
	productionPaths, err := replayPrebuildSlotPaths(store, requestID)
	if err != nil {
		t.Fatalf("production prebuild slot paths: %v", err)
	}
	sixSlots := append(append([]string{}, productionPaths...), identityPath, closurePath)
	for _, path := range sixSlots {
		info, statErr := os.Lstat(path)
		if statErr != nil || !info.Mode().IsRegular() {
			t.Fatalf("six-slot prebuild check: %s is not a regular file (err=%v)", path, statErr)
		}
		_, state, inspectErr := inspectReplaySlot(path)
		if inspectErr != nil {
			t.Fatalf("six-slot prebuild check: inspect %s: %v", path, inspectErr)
		}
		if state != replaySlotStateEmpty {
			t.Fatalf("six-slot prebuild check: %s state = %v, want empty", path, state)
		}
	}

	// Seed the prerequisite records: R (RecordRequest), then the L intent slot
	// (launch-identity class) or the T intent slot (terminal-closure class).
	request := replayStoreRequestRecord(t, requestID)
	decision, err := store.RecordRequest(request)
	if err != nil || decision != AgentRunnerReplayDecisionFirstDispatch {
		t.Fatalf("seed persisted request %s: decision=%s err=%v, want first-dispatch", requestID, decision, err)
	}
	var targetPayload []byte
	var targetPath string
	switch class {
	case p149ClassLaunchIdentity:
		receipt := launchReceiptRecordFor(t, request)
		if decision, err := store.RecordLaunchReceipt(receipt); err != nil || decision != AgentRunnerLaunchDecisionFirstLaunch {
			t.Fatalf("seed launch-intent slot %s: decision=%s err=%v, want first-launch", requestID, decision, err)
		}
		if receipt.RecordHash != expect.IntentHash {
			t.Fatalf("seeded launch-intent record hash %s does not match the expectation %s", receipt.RecordHash, expect.IntentHash)
		}
		targetPayload = expect.Payload
		targetPath = identityPath
	case p149ClassTerminalClosure:
		intent := terminalIntentRecordFor(t, request, "completion-"+requestID)
		if decision, err := store.RecordTerminalIntent(intent); err != nil || decision != AgentRunnerTerminalIntentDecisionFirst {
			t.Fatalf("seed terminal-intent slot %s: decision=%s err=%v, want first-intent", requestID, decision, err)
		}
		if intent.RecordHash != expect.IntentHash {
			t.Fatalf("seeded terminal-intent record hash %s does not match the expectation %s", intent.RecordHash, expect.IntentHash)
		}
		targetPayload = expect.Payload
		targetPath = closurePath
	}

	originalHook := replayStorePublishStageHook
	originalHeaderWrite := slotHeaderWriteFn
	originalFlush := slotFlushFn
	defer func() {
		replayStorePublishStageHook = originalHook
		slotHeaderWriteFn = originalHeaderWrite
		slotFlushFn = originalFlush
	}()
	// Instrument the real header-write and flush seams. Mechanism tokens are
	// appended only AFTER the real system operation succeeds; an error returns
	// without emitting a token. mechanisms already starts with
	// slot-create-executed from the target slot creation above.
	flushCalls := 0
	slotHeaderWriteFn = func(file *os.File, payloadLen uint64) error {
		header := replaySlotHeader(payloadLen)
		if _, err := file.WriteAt(header[len(replaySlotMagic):], int64(len(replaySlotMagic))); err != nil {
			return err
		}
		mechanisms = append(mechanisms, p149MechHeaderWrite)
		return nil
	}
	slotFlushFn = func(file *os.File) error {
		if err := syscall.FlushFileBuffers(syscall.Handle(file.Fd())); err != nil {
			return err
		}
		flushCalls++
		if flushCalls == 1 {
			mechanisms = append(mechanisms, p149MechFlush1)
		} else {
			mechanisms = append(mechanisms, p149MechFlush2)
		}
		return nil
	}
	mechanismSnapshot := func() []string {
		snapshot := make([]string, len(mechanisms))
		copy(snapshot, mechanisms)
		return snapshot
	}
	var trace []string
	replayStorePublishStageHook = func(current string, path string) {
		if !strings.EqualFold(filepath.Clean(path), filepath.Clean(targetPath)) {
			return
		}
		trace = append(trace, current)
		if current != stage {
			return
		}
		// The hook fires AFTER the stage's operation completed. Write the
		// marker atomically and block until the parent kills this process
		// (TerminateProcess) while the slot lock is held and the page cache is
		// retained. The bounded self-exit guard ensures a missed kill cannot
		// leave a helper sleeping forever.
		snapshot := mechanismSnapshot()
		marker := p149MarkerFile{
			Schema:     p149MarkerSchema,
			RoundID:    roundID,
			Class:      class,
			Stage:      stage,
			Cut:        current,
			PID:        os.Getpid(),
			Trace:      append([]string(nil), trace...),
			Mechanisms: snapshot,
			CutAt:      time.Now().UTC().Format(time.RFC3339),
		}
		encoded, err := json.Marshal(marker)
		if err != nil {
			panic(err)
		}
		if err := p149WriteFileAtomic(markerPath, append(encoded, '\n')); err != nil {
			panic(err)
		}
		for {
			// A bare sleep keeps the runtime deadlock detector quiet (A7
			// lesson). The parent normally kills within 30s; the entry timer
			// above bounds an orphan helper in every pre-marker phase too.
			time.Sleep(p149HelperSelfExitPoll)
		}
	}

	if err := writeReplaySlotNoReplace(targetPath, targetPayload); err != nil {
		t.Fatalf("writeReplaySlotNoReplace returned before the target stage %s: %v", stage, err)
	}
	t.Fatalf("writeReplaySlotNoReplace returned without stopping at stage %s", stage)
}

// p149RoundResult is the in-memory record of one round; the verdict builder
// recomputes from disk artifacts, so these fields are diagnostics and pins.
type p149RoundResult struct {
	Plan      p149PlanEntry
	RequestID string
	Round     p149RoundRecord
	Marker    p149MarkerFile
	SlotBytes []byte
	Error     string
	Aborted   bool
}

func p149FinalizeRound(roundDir, journalPath string, entry p149PlanEntry, requestID string, pid int, killed bool, exitCode int, cut string, reopen p149ReopenObservation, slotBytes []byte, errText, killErr, reapErr string, seq int, lastJournal []byte) (p149RoundResult, error) {
	if cut == "" {
		cut = entry.Stage
	}
	if slotBytes == nil {
		slotBytes = []byte{}
	}
	slotPath := filepath.Join(roundDir, "slot.bin")
	if err := p149WriteExclusive(slotPath, slotBytes); err != nil {
		return p149RoundResult{Plan: entry, RequestID: requestID}, err
	}
	diskSlot, err := os.ReadFile(slotPath)
	if err != nil {
		return p149RoundResult{Plan: entry, RequestID: requestID}, err
	}
	markerPath := filepath.Join(roundDir, "marker.json")
	markerHash := ""
	if diskMarker, markerErr := os.ReadFile(markerPath); markerErr == nil {
		markerHash = p149SHA256Hex(diskMarker)
	}
	headerMagicOk := p149HeaderMagicOK(diskSlot)
	var headerPayloadLen uint64
	if len(diskSlot) >= replaySlotHeaderSize {
		headerPayloadLen = binary.LittleEndian.Uint64(diskSlot[len(replaySlotMagic):replaySlotHeaderSize])
	}
	record := p149RoundRecord{
		Schema:           p149RoundSchema,
		RoundID:          entry.RoundID,
		Class:            entry.Class,
		Stage:            entry.Stage,
		Cut:              cut,
		RoundIndex:       entry.Index,
		RequestID:        requestID,
		PID:              pid,
		Killed:           killed,
		ExitCode:         exitCode,
		MarkerFile:       "marker.json",
		MarkerSha256:     markerHash,
		SlotFile:         "slot.bin",
		SlotSize:         len(diskSlot),
		SlotSha256:       p149SHA256Hex(diskSlot),
		HeaderMagicOk:    headerMagicOk,
		HeaderPayloadLen: headerPayloadLen,
		Reopen:           reopen,
		RecordedAt:       time.Now().UTC().Format(time.RFC3339),
		Error:            errText,
		KillError:        killErr,
		ReapError:        reapErr,
	}
	encoded, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return p149RoundResult{Plan: entry, RequestID: requestID}, err
	}
	encoded = append(encoded, '\n')
	roundPath := filepath.Join(roundDir, "round.json")
	if err := p149WriteExclusive(roundPath, encoded); err != nil {
		return p149RoundResult{Plan: entry, RequestID: requestID}, err
	}
	diskRound, err := os.ReadFile(roundPath)
	if err != nil {
		return p149RoundResult{Plan: entry, RequestID: requestID}, err
	}
	prev := p149ZerosSHA256()
	if len(lastJournal) > 0 {
		prev = p149SHA256Hex(lastJournal)
	}
	line := p149JournalLine{
		Seq:          seq,
		RoundID:      entry.RoundID,
		Class:        entry.Class,
		Stage:        entry.Stage,
		PID:          pid,
		MarkerSha256: markerHash,
		SlotSha256:   p149SHA256Hex(diskSlot),
		RoundSha256:  p149SHA256Hex(diskRound),
		Prev:         prev,
	}
	lineBytes, err := json.Marshal(line)
	if err != nil {
		return p149RoundResult{Plan: entry, RequestID: requestID}, err
	}
	// The journal file is created exclusively by the caller before any round
	// runs; rounds only append and never truncate or recreate it.
	journal, err := os.OpenFile(journalPath, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return p149RoundResult{Plan: entry, RequestID: requestID}, err
	}
	if _, err := journal.Write(append(lineBytes, '\n')); err != nil {
		_ = journal.Close()
		return p149RoundResult{Plan: entry, RequestID: requestID}, err
	}
	if err := journal.Close(); err != nil {
		return p149RoundResult{Plan: entry, RequestID: requestID}, err
	}
	return p149RoundResult{Plan: entry, RequestID: requestID, Round: record, SlotBytes: diskSlot, Error: errText}, nil
}

func p149RawSlotForPath(class, storeRoot, requestID string) []byte {
	store, err := newAgentRunnerReplayStoreAt(storeRoot)
	if err != nil {
		return []byte{}
	}
	var path string
	if class == p149ClassLaunchIdentity {
		path, err = store.launchIdentityPath(p149LaunchIDForRequest(requestID))
	} else {
		path, err = store.terminalClosurePath(requestID)
	}
	if err != nil {
		return []byte{}
	}
	raw, readErr := os.ReadFile(path)
	if readErr != nil {
		return []byte{}
	}
	return raw
}

// p149ErrorReopenObservation is the fail-closed reopen observation recorded for
// a round whose helper did not reach a valid marker. The state stays inside
// the closed set (corruption), and every structural flag is false.
func p149ErrorReopenObservation() p149ReopenObservation {
	return p149ReopenObservation{
		PrebuildSetConsistent:             false,
		SixSlotPrebuildComplete:           false,
		PrerequisiteIntentPresent:         false,
		PrerequisiteIntentRecordHash:      "",
		State:                             p149StateCorruption,
		Found:                             false,
		DecodeOk:                          false,
		Corruption:                        true,
		prerequisiteIntentPresentValid:    true,
		prerequisiteIntentRecordHashValid: true,
	}
}

func p149RunRound(out string, expect p149ClassExpectation, entry p149PlanEntry, seq int, lastJournal []byte) (p149RoundResult, string) {
	requestID := expect.RequestID
	journalPath := filepath.Join(out, "journal.jsonl")
	roundsDir := filepath.Join(out, "rounds")
	if err := os.MkdirAll(roundsDir, 0o755); err != nil {
		message := fmt.Sprintf("round %s: create rounds directory: %v", entry.RoundID, err)
		return p149RoundResult{Plan: entry, RequestID: requestID, Error: message}, message
	}
	roundDir := filepath.Join(roundsDir, entry.RoundID)
	if err := os.Mkdir(roundDir, 0o755); err != nil {
		if errors.Is(err, fs.ErrExist) {
			message := fmt.Sprintf("round %s: round directory already exists", entry.RoundID)
			return p149RoundResult{Plan: entry, RequestID: requestID, Error: message}, message
		}
		message := fmt.Sprintf("round %s: create round directory: %v", entry.RoundID, err)
		return p149RoundResult{Plan: entry, RequestID: requestID, Error: message}, message
	}
	storeRoot := filepath.Join(roundDir, "store")
	if err := os.MkdirAll(storeRoot, 0o755); err != nil {
		message := fmt.Sprintf("round %s: create store root: %v", entry.RoundID, err)
		return p149RoundResult{Plan: entry, RequestID: requestID, Error: message}, message
	}
	markerPath := filepath.Join(roundDir, "marker.json")

	cmd := exec.Command(os.Args[0], "-test.run=^TestP149NativeDurabilityHelper$", "-test.v")
	cmd.Env = p149ChildEnv(map[string]string{
		p149HelperEnv:    "1",
		p149ClassEnv:     entry.Class,
		p149StageEnv:     entry.Stage,
		p149RootEnv:      storeRoot,
		p149MarkerEnv:    markerPath,
		p149RoundEnv:     entry.RoundID,
		p149RequestIDEnv: requestID,
		p149OutEnv:       out,
		p149RoundsEnv:    p149DefaultRoundsText,
	})
	var diagnostics bytes.Buffer
	cmd.Stdout = &diagnostics
	cmd.Stderr = &diagnostics
	if err := cmd.Start(); err != nil {
		message := fmt.Sprintf("round %s: start helper: %v", entry.RoundID, err)
		return p149RoundResult{Plan: entry, RequestID: requestID, Error: message}, message
	}
	pid := cmd.Process.Pid
	waitCh := make(chan error, 1)
	go func() { waitCh <- cmd.Wait() }()

	var (
		markerBytes []byte
		markerFound bool
		childExited bool
		timedOut    bool
		waitErr     error
		reaped      bool
	)
	deadline := time.Now().Add(p149StageTimeout)
	for {
		if data, err := os.ReadFile(markerPath); err == nil {
			markerBytes = data
			markerFound = true
			break
		}
		if childExited {
			break
		}
		if time.Now().After(deadline) {
			timedOut = true
			break
		}
		select {
		case werr := <-waitCh:
			reaped = true
			waitErr = werr
			childExited = true
			if data, err := os.ReadFile(markerPath); err == nil {
				markerBytes = data
				markerFound = true
			}
		case <-time.After(p149MarkerPollPeriod):
		}
	}

	type p149ReapResult struct {
		killed   bool
		exitCode int
		reaped   bool
		killErr  string
		waitErr  string
		reapErr  string
	}
	killAndReap := func() p149ReapResult {
		outcome := p149ReapResult{exitCode: -1}
		// Only a parent Kill() that succeeds on a still-running child counts as
		// an injected kill. A child that already exited, a Kill error, or
		// os.ErrProcessDone is a natural self-exit: killed stays false and the
		// round is invalid, never a successful injection.
		if reaped || childExited {
			outcome.killErr = "helper process was not alive at kill time"
		} else if cmd.Process == nil {
			outcome.killErr = "helper process handle unavailable"
		} else if killErr := cmd.Process.Kill(); killErr == nil {
			outcome.killed = true
		} else if errors.Is(killErr, os.ErrProcessDone) {
			outcome.killErr = "helper process was not alive at kill time: " + killErr.Error()
		} else {
			outcome.killErr = killErr.Error()
		}
		if !reaped {
			select {
			case werr := <-waitCh:
				reaped = true
				waitErr = werr
				childExited = true
			case <-time.After(p149KillWaitLimit):
				// One bounded best-effort retry before giving up; the helper
				// also carries its own self-exit guard.
				if cmd.Process != nil {
					if retryErr := cmd.Process.Kill(); retryErr != nil && outcome.killErr == "" && !errors.Is(retryErr, os.ErrProcessDone) {
						outcome.killErr = retryErr.Error()
					}
				}
				outcome.reapErr = fmt.Sprintf("timed out after %s waiting for helper exit", p149KillWaitLimit)
			}
		}
		outcome.reaped = reaped
		if reaped && cmd.ProcessState != nil {
			outcome.exitCode = cmd.ProcessState.ExitCode()
		}
		if reaped && waitErr != nil {
			outcome.waitErr = waitErr.Error()
		}
		return outcome
	}

	if !markerFound {
		outcome := killAndReap()
		reason := ""
		switch {
		case outcome.reapErr != "":
			reason = outcome.reapErr
		case timedOut:
			reason = fmt.Sprintf("timed out after %s waiting for marker", p149StageTimeout)
		case childExited:
			reason = fmt.Sprintf("helper exited before writing marker: %v", waitErr)
		default:
			reason = "marker was not observed"
		}
		if outcome.killErr != "" && outcome.reapErr == "" {
			reason += "; kill error: " + outcome.killErr
		}
		// Never read the shared diagnostics buffer until cmd.Wait completed.
		if outcome.reaped {
			if trimmed := strings.TrimSpace(diagnostics.String()); trimmed != "" {
				if len(trimmed) > 2000 {
					trimmed = trimmed[len(trimmed)-2000:]
				}
				reason += "; child output: " + trimmed
			}
		} else {
			reason += "; child diagnostics unavailable (reap did not complete)"
		}
		reopen := p149ErrorReopenObservation()
		slotBytes := p149RawSlotForPath(entry.Class, storeRoot, requestID)
		result, err := p149FinalizeRound(roundDir, journalPath, entry, requestID, pid, outcome.killed, outcome.exitCode, entry.Stage, reopen, slotBytes, reason, outcome.killErr, outcome.reapErr, seq, lastJournal)
		if err != nil {
			aborted := !outcome.reaped
			return p149RoundResult{Plan: entry, RequestID: requestID, Error: reason, Aborted: aborted}, fmt.Sprintf("round %s: %s; finalize: %v", entry.RoundID, reason, err)
		}
		result.Aborted = !outcome.reaped
		return result, fmt.Sprintf("round %s: %s", entry.RoundID, reason)
	}

	var marker p149MarkerFile
	markerValid := true
	markerProblem := ""
	if markerObject, markerObjectOK := p149RawJSONObject(markerBytes); !markerObjectOK {
		markerValid = false
		markerProblem = "marker.json is not a JSON object"
	} else if keyProblem := p149ExactKeyProblem(markerObject, p149MarkerKeys, nil); keyProblem != "" {
		markerValid = false
		markerProblem = "marker keys mismatch: " + keyProblem
	} else {
		decodedMarker, fieldProblems := p149DecodeMarkerStrict(markerObject)
		if len(fieldProblems) != 0 {
			markerValid = false
			markerProblem = "marker field/type validation failed: " + strings.Join(fieldProblems, "; ")
		} else {
			marker = decodedMarker
			if marker.Schema != p149MarkerSchema {
				markerValid = false
				markerProblem = "marker schema mismatch: " + marker.Schema
			} else if marker.RoundID != entry.RoundID || marker.Class != entry.Class || marker.Stage != entry.Stage || marker.Cut != entry.Stage {
				markerValid = false
				markerProblem = fmt.Sprintf("marker binding mismatch: round=%s class=%s stage=%s cut=%s", marker.RoundID, marker.Class, marker.Stage, marker.Cut)
			} else if marker.PID != pid {
				markerValid = false
				markerProblem = fmt.Sprintf("marker pid %d does not match helper pid %d", marker.PID, pid)
			} else if !p149TraceBindingOK(marker.Trace, marker.Cut) {
				markerValid = false
				markerProblem = fmt.Sprintf("marker trace %v is not a valid prefix ending at %s", marker.Trace, marker.Cut)
			} else if !p149StringArrayEquals(marker.Mechanisms, p149ExpectedMechanisms(entry.Stage)) {
				markerValid = false
				markerProblem = fmt.Sprintf("marker mechanisms %v do not match expected %v", marker.Mechanisms, p149ExpectedMechanisms(entry.Stage))
			}
		}
	}

	outcome := killAndReap()
	if !outcome.reaped {
		reason := outcome.reapErr
		if reason == "" {
			reason = fmt.Sprintf("timed out after %s waiting for helper exit", p149KillWaitLimit)
		}
		if outcome.killErr != "" {
			reason += "; kill error: " + outcome.killErr
		}
		reason += "; child diagnostics unavailable (reap did not complete)"
		reopen := p149ErrorReopenObservation()
		slotBytes := p149RawSlotForPath(entry.Class, storeRoot, requestID)
		result, err := p149FinalizeRound(roundDir, journalPath, entry, requestID, pid, outcome.killed, outcome.exitCode, entry.Stage, reopen, slotBytes, reason, outcome.killErr, outcome.reapErr, seq, lastJournal)
		if err != nil {
			return p149RoundResult{Plan: entry, RequestID: requestID, Error: reason, Aborted: true}, fmt.Sprintf("round %s: %s; finalize: %v", entry.RoundID, reason, err)
		}
		result.Aborted = true
		return result, fmt.Sprintf("round %s: %s", entry.RoundID, reason)
	}
	cut := entry.Stage
	if markerValid {
		cut = marker.Cut
	}
	if !markerValid || !outcome.killed {
		reason := markerProblem
		if !outcome.killed {
			if outcome.killErr != "" {
				if reason != "" {
					reason += "; "
				}
				reason += "helper kill failed: " + outcome.killErr
			} else if reason == "" {
				reason = "helper process was not alive at kill time"
			}
		}
		reopen := p149ErrorReopenObservation()
		slotBytes := p149RawSlotForPath(entry.Class, storeRoot, requestID)
		result, err := p149FinalizeRound(roundDir, journalPath, entry, requestID, pid, outcome.killed, outcome.exitCode, cut, reopen, slotBytes, reason, outcome.killErr, outcome.reapErr, seq, lastJournal)
		if err != nil {
			return p149RoundResult{Plan: entry, RequestID: requestID, Error: reason}, fmt.Sprintf("round %s: %s; finalize: %v", entry.RoundID, reason, err)
		}
		return result, fmt.Sprintf("round %s: %s", entry.RoundID, reason)
	}

	reopen, slotBytes, inspectProblem := p149InspectReopenedSlot(expect, storeRoot)
	result, err := p149FinalizeRound(roundDir, journalPath, entry, requestID, pid, outcome.killed, outcome.exitCode, cut, reopen, slotBytes, inspectProblem, outcome.killErr, outcome.reapErr, seq, lastJournal)
	if err != nil {
		return p149RoundResult{Plan: entry, RequestID: requestID, Error: inspectProblem}, fmt.Sprintf("round %s: finalize: %v", entry.RoundID, err)
	}
	if inspectProblem != "" {
		return result, fmt.Sprintf("round %s: %s", entry.RoundID, inspectProblem)
	}
	if reopen.State == p149StateCorruption || !reopen.PrebuildSetConsistent || !reopen.SixSlotPrebuildComplete {
		return result, fmt.Sprintf("round %s: reopen classified %s (prebuildSetConsistent=%t sixSlotPrebuildComplete=%t)", entry.RoundID, reopen.State, reopen.PrebuildSetConsistent, reopen.SixSlotPrebuildComplete)
	}
	return result, ""
}

func p149OutputDir(t *testing.T) string {
	t.Helper()
	if raw := strings.TrimSpace(os.Getenv(p149OutEnv)); raw != "" {
		out, err := filepath.Abs(raw)
		if err != nil {
			t.Fatalf("resolve %s: %v", p149OutEnv, err)
		}
		return out
	}
	workingDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}
	current := workingDir
	for depth := 0; depth < 6; depth++ {
		if info, statErr := os.Stat(filepath.Join(current, "go.mod")); statErr == nil && !info.IsDir() {
			return filepath.Join(current, "tmp", "P149-S2-IDENTITY-CLOSURE-EVIDENCE", "native-out")
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}
	t.Fatalf("cannot locate the repository root from %s; set %s", workingDir, p149OutEnv)
	return ""
}

// p149PrepareOutputDir validates the direct native entry output directory
// before any evidence is written:
//   - every already-existing component of the path (out and its ancestors) is
//     checked for symlinks and reparse points (junctions, mounted folders);
//   - an existing out must be a plain directory with ZERO entries: any existing
//     entry (premise.json, payload, journal.jsonl, rounds, matrix, run.log, ...)
//     is refused without touching it;
//   - a missing out is created.
func p149PrepareOutputDir(out string) error {
	if strings.TrimSpace(out) == "" {
		return errors.New("P149 output directory is empty")
	}
	absolute, err := filepath.Abs(out)
	if err != nil {
		return fmt.Errorf("resolve P149 output directory: %w", err)
	}
	out = filepath.Clean(absolute)
	if err := rejectUnsafeReplayPathComponents(out); err != nil {
		return fmt.Errorf("P149 output directory path is unsafe: %w", err)
	}
	info, err := os.Lstat(out)
	switch {
	case err == nil:
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return fmt.Errorf("P149 output path is not a plain directory: %s", out)
		}
		entries, readErr := os.ReadDir(out)
		if readErr != nil {
			return fmt.Errorf("read P149 output directory: %w", readErr)
		}
		if len(entries) != 0 {
			return fmt.Errorf("P149 output directory must be new or empty; %s holds %d existing entries", out, len(entries))
		}
		return nil
	case errors.Is(err, fs.ErrNotExist):
		if err := os.MkdirAll(out, 0o755); err != nil {
			return fmt.Errorf("create P149 output directory: %w", err)
		}
		if err := rejectUnsafeReplayPathComponents(out); err != nil {
			return fmt.Errorf("P149 output directory became unsafe: %w", err)
		}
		return nil
	default:
		return fmt.Errorf("stat P149 output directory: %w", err)
	}
}

type p149ObservedRound struct {
	Plan                   p149PlanEntry
	RequestID              string
	Observed               bool
	State                  string
	RawState               string
	HeaderPayloadLen       uint64
	DecodeOk               bool
	Orphan                 bool
	Corruption             bool
	PrebuildConsistent     bool
	SixSlotComplete        bool
	PrerequisitePresent    bool
	PrerequisiteRecordHash string
	BindingOK              bool
	Trace                  []string
	TraceValid             bool
	Mechanisms             []string
	MechanismsOK           bool
	MarkerSha256           string
	PID                    int
	Cut                    string
	ReopenState            string
}

func p149ParseJournal(path string) ([]p149JournalLine, [][]byte, []string) {
	var problems []string
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, []string{"journal.jsonl read: " + err.Error()}
	}
	lines := make([][]byte, 0)
	start := 0
	for index := 0; index < len(raw); index++ {
		if raw[index] == '\n' {
			line := append([]byte(nil), raw[start:index]...)
			lines = append(lines, line)
			start = index + 1
		}
	}
	if start != len(raw) {
		problems = append(problems, "journal.jsonl does not end with a newline")
		lines = append(lines, append([]byte(nil), raw[start:]...))
	}
	if len(lines) != p149TotalRounds {
		problems = append(problems, fmt.Sprintf("journal.jsonl lines = %d, want %d", len(lines), p149TotalRounds))
	}
	entries := make([]p149JournalLine, 0, len(lines))
	prev := p149ZerosSHA256()
	for index, line := range lines {
		lineObject, lineObjectOK := p149RawJSONObject(line)
		if !lineObjectOK {
			problems = append(problems, fmt.Sprintf("journal line %d is not a valid JSON object", index+1))
			entries = append(entries, p149JournalLine{})
			prev = p149SHA256Hex(line)
			continue
		}
		if keyProblem := p149ExactKeyProblem(lineObject, p149JournalKeys, nil); keyProblem != "" {
			problems = append(problems, fmt.Sprintf("journal line %d keys mismatch: %s", index+1, keyProblem))
		}
		entry, fieldProblems := p149DecodeJournalStrict(lineObject)
		if len(fieldProblems) != 0 {
			problems = append(problems, fmt.Sprintf("journal line %d field/type validation failed: %s", index+1, strings.Join(fieldProblems, "; ")))
			entries = append(entries, p149JournalLine{})
			prev = p149SHA256Hex(line)
			continue
		}
		if entry.Seq != index+1 {
			problems = append(problems, fmt.Sprintf("journal line %d seq = %d", index+1, entry.Seq))
		}
		if entry.Prev != prev {
			problems = append(problems, fmt.Sprintf("journal line %d prev hash chain break", index+1))
		}
		if entry.RoundID == "" || entry.Class == "" || entry.Stage == "" {
			problems = append(problems, fmt.Sprintf("journal line %d roundId/class/stage must be non-empty", index+1))
		}
		if entry.PID <= 0 {
			problems = append(problems, fmt.Sprintf("journal line %d pid must be positive", index+1))
		}
		if !p149IsLowerHex64(entry.MarkerSha256) || !p149IsLowerHex64(entry.SlotSha256) || !p149IsLowerHex64(entry.RoundSha256) {
			problems = append(problems, fmt.Sprintf("journal line %d hashes must be 64-char lowercase hex", index+1))
		}
		prev = p149SHA256Hex(line)
		entries = append(entries, entry)
	}
	return entries, lines, problems
}

// p149AttributableCounterexample reports whether a round is an attributable
// counterexample: its stage is slot-header-written or slot-header-synced, the
// marker trace AND mechanism tokens confirm the mechanism executed for that
// stage, and the independently computed slot state is absent. Computed
// corruption is global fail-closed and is never a disproven counterexample.
func p149AttributableCounterexample(stage string, trace []string, mechanisms []string, markerOK bool, rawState string) bool {
	if !markerOK || rawState != p149StateAbsent {
		return false
	}
	switch stage {
	case replaySlotStageHeaderWritten, replaySlotStageHeaderSynced:
		return p149MechanismEvidenceOK(stage, trace, mechanisms)
	default:
		return false
	}
}

// p149ClassVerdict applies the per-class verdict precedence: structurally
// valid attributable counterexamples win over A/B/C; proven additionally
// requires structural validity, so a broken journal chain or any structural
// defect can never produce proven.
func p149ClassVerdict(structurallyValid bool, counterexamples int, requirementA, requirementB, requirementC bool) string {
	if structurallyValid && counterexamples > 0 {
		return "disproven"
	}
	if structurallyValid && requirementA && requirementB && requirementC {
		return "proven"
	}
	return "unresolved"
}

// p149TopVerdict applies the top-level three-state rule: any structurally
// valid class with an attributable counterexample yields disproven; otherwise
// both classes structurally valid and proven under a true discrimination gate
// with clean global checks yield proven; otherwise unresolved.
func p149TopVerdict(classVerdicts map[string]string, classStructurallyValid map[string]bool, classCounterexamples map[string]int, gate bool, global p149GlobalChecks) string {
	// Any global/raw corruption is fail-closed and overrides an attributable
	// counterexample: the evidence cannot support either proven or disproven.
	if global.Corruption > 0 {
		return "unresolved"
	}
	for _, class := range p149Classes() {
		if classStructurallyValid[class] && classCounterexamples[class] > 0 {
			return "disproven"
		}
	}
	if gate &&
		classStructurallyValid[p149ClassLaunchIdentity] &&
		classStructurallyValid[p149ClassTerminalClosure] &&
		classVerdicts[p149ClassLaunchIdentity] == "proven" &&
		classVerdicts[p149ClassTerminalClosure] == "proven" &&
		global.TotalRounds == p149TotalRounds &&
		global.Corruption == 0 &&
		global.Orphans == 0 &&
		global.JournalBindings == p149TotalRounds &&
		global.PremiseSatisfied {
		return "proven"
	}
	return "unresolved"
}

// p149ValidateDiskPlan reads the actual on-disk matrix/plan.json and requires
// it to be a JSON array of objects equal to the deterministic expected plan
// (50 entries, exact roundId/class/stage/index in order). Any missing,
// malformed or mismatched plan is a structural failure.
func p149ValidateDiskPlan(out string) []string {
	raw, err := os.ReadFile(filepath.Join(out, "matrix", "plan.json"))
	if err != nil {
		return []string{"matrix/plan.json read: " + err.Error()}
	}
	body := p149TrimJSON(raw)
	shape := p149JSONSpaceCopy(body)
	if len(shape) < 2 || shape[0] != '[' || shape[len(shape)-1] != ']' {
		return []string{"matrix/plan.json root must be a JSON array"}
	}
	inner := p149JSONSpaceCopy(shape[1 : len(shape)-1])
	if len(inner) > 0 && inner[0] != '{' {
		return []string{"matrix/plan.json root must be a JSON array of objects"}
	}
	var rawEntries []json.RawMessage
	if err := json.Unmarshal(body, &rawEntries); err != nil {
		return []string{"matrix/plan.json decode: " + err.Error()}
	}
	expected := p149BuildPlan()
	if len(rawEntries) != len(expected) {
		return []string{fmt.Sprintf("matrix/plan.json entries = %d, want %d", len(rawEntries), len(expected))}
	}
	entries := make([]p149PlanEntry, len(rawEntries))
	for index, rawEntry := range rawEntries {
		object, ok := p149RawJSONObject(rawEntry)
		if !ok {
			return []string{fmt.Sprintf("matrix/plan.json entry %d must be a JSON object", index)}
		}
		if keyProblem := p149ExactKeyProblem(object, p149PlanEntryKeys, nil); keyProblem != "" {
			return []string{fmt.Sprintf("matrix/plan.json entry %d keys mismatch: %s", index, keyProblem)}
		}
		entry, fieldProblems := p149DecodePlanEntryStrict(object)
		if len(fieldProblems) != 0 {
			return []string{fmt.Sprintf("matrix/plan.json entry %d field/type validation failed: %s", index, strings.Join(fieldProblems, "; "))}
		}
		entries[index] = entry
	}
	for index := range expected {
		if entries[index] != expected[index] {
			return []string{fmt.Sprintf("matrix/plan.json entry %d = %+v, want %+v", index, entries[index], expected[index])}
		}
	}
	return nil
}

func p149RecomputeVerdict(out string, classPayloads map[string][]byte) (p149VerdictFile, p149ReconcileFile, []p149CutEntry, []p149ObservedRound, int, []string) {
	var problems []string
	plan := p149BuildPlan()

	// Frozen payload fixtures on disk (payload/<class>.bin): these are the
	// independent recomputation fixtures. Each fixture is parsed for its
	// class-specific bindings and cross-checked against the premise freeze
	// fields and (when supplied) the in-memory measured payloads.
	diskPayloads := make(map[string][]byte, 2)
	fixtureFields := make(map[string]p149FixtureFields, 2)
	payloadFixtureOK := true
	for _, class := range p149Classes() {
		raw, err := os.ReadFile(filepath.Join(out, "payload", class+".bin"))
		if err != nil {
			problems = append(problems, fmt.Sprintf("payload/%s.bin read: %v", class, err))
			payloadFixtureOK = false
			if provided, ok := classPayloads[class]; ok && len(provided) > 0 {
				diskPayloads[class] = provided
			} else {
				diskPayloads[class] = []byte{}
			}
			continue
		}
		diskPayloads[class] = raw
		if provided, ok := classPayloads[class]; ok && !bytes.Equal(raw, provided) {
			problems = append(problems, fmt.Sprintf("payload/%s.bin bytes do not match the measured class payload", class))
			payloadFixtureOK = false
		}
		fields, ok := p149ParseFixture(class, raw)
		if !ok {
			problems = append(problems, fmt.Sprintf("payload/%s.bin is not a valid class payload fixture", class))
			payloadFixtureOK = false
			continue
		}
		fixtureFields[class] = fields
	}
	launchPayload := diskPayloads[p149ClassLaunchIdentity]
	terminalPayload := diskPayloads[p149ClassTerminalClosure]
	payloadsDiffer := len(launchPayload) > replaySlotHeaderSize &&
		len(terminalPayload) > replaySlotHeaderSize &&
		!bytes.Equal(launchPayload, terminalPayload) &&
		p149SHA256Hex(launchPayload) != p149SHA256Hex(terminalPayload)

	premiseSatisfied := false
	var premise p149PremiseFile
	premiseParsed := false
	if raw, err := os.ReadFile(filepath.Join(out, "premise.json")); err == nil {
		if premiseObject, objectOK := p149RawJSONObject(raw); objectOK {
			premiseKeyProblem := p149ExactKeyProblem(premiseObject, p149PremiseKeys, nil)
			if premiseKeyProblem != "" {
				problems = append(problems, "premise.json keys mismatch: "+premiseKeyProblem)
			}
			decodedPremise, fieldProblems := p149DecodePremiseStrict(premiseObject)
			for _, fieldProblem := range fieldProblems {
				problems = append(problems, "premise.json field/type validation failed: "+fieldProblem)
			}
			if premiseKeyProblem == "" && len(fieldProblems) == 0 {
				premise = decodedPremise
				premiseParsed = true
			}
		} else {
			// Only the BOM is stripped: Canonicalize receives the remaining
			// raw bytes unchanged, so trailing non-JSON whitespace (0x0B) is
			// reported as a strict JSON failure rather than swallowed.
			body := p149TrimJSON(raw)
			if _, strictErr := evidence.Canonicalize(body); strictErr != nil {
				problems = append(problems, "premise.json is not strict JSON: "+strictErr.Error())
			} else {
				problems = append(problems, "premise.json root must be a JSON object")
			}
		}
	} else {
		problems = append(problems, "premise.json read: "+err.Error())
	}
	launchFields := fixtureFields[p149ClassLaunchIdentity]
	terminalFields := fixtureFields[p149ClassTerminalClosure]
	if premiseParsed {
		premiseSatisfied = payloadFixtureOK &&
			payloadsDiffer &&
			premise.Schema == p149PremiseSchema &&
			premise.Platform == "windows" &&
			premise.Premise == p149PremiseName &&
			premise.Injection == "process-kill" &&
			!premise.PowerLossCovered &&
			premise.RoundsPerCell == p149RoundsPerCell &&
			premise.PrebuildShape == p149PrebuildShape &&
			premise.ProductionWiring == p149ProductionWiring &&
			premise.LaunchIdentityPayloadBytes > replaySlotHeaderSize &&
			premise.TerminalClosurePayloadBytes > replaySlotHeaderSize &&
			premise.LaunchIdentityPayloadBytes == len(launchPayload) &&
			premise.TerminalClosurePayloadBytes == len(terminalPayload) &&
			premise.LaunchIdentityPayloadSha256 == p149SHA256Hex(launchPayload) &&
			premise.TerminalClosurePayloadSha256 == p149SHA256Hex(terminalPayload) &&
			p149IsHashRef(premise.LaunchIdentityIntentRecordHash) &&
			p149IsHashRef(premise.TerminalClosureIntentRecordHash) &&
			p149IsHashRef(premise.TerminalClosureCompletionHash) &&
			premise.LaunchIdentityIntentRecordHash == launchFields.IntentRecordHash &&
			premise.TerminalClosureIntentRecordHash == terminalFields.IntentRecordHash &&
			premise.TerminalClosureCompletionHash == terminalFields.CompletionHash &&
			launchFields.LaunchID == p149LaunchIDForRequest(p149RequestIDForClass(p149ClassLaunchIdentity)) &&
			launchFields.RequestID == p149RequestIDForClass(p149ClassLaunchIdentity) &&
			terminalFields.RequestID == p149RequestIDForClass(p149ClassTerminalClosure) &&
			p149StringArrayEquals(premise.BuildTags, []string{"p149native", "c6slot"}) &&
			p149StringArrayEquals(premise.Classes, p149Classes()) &&
			p149StringArrayEquals(premise.Stages, p149Stages()) &&
			premise.Volume.Satisfied &&
			premise.Volume.DriveType == "fixed" &&
			strings.EqualFold(premise.Volume.Filesystem, "NTFS") &&
			premise.Volume.Local
	}
	if !premiseSatisfied {
		problems = append(problems, "premise.json failed the pinned premise checks")
	}
	planFileProblems := p149ValidateDiskPlan(out)
	planFileOK := len(planFileProblems) == 0
	problems = append(problems, planFileProblems...)

	journalEntries, _, journalProblems := p149ParseJournal(filepath.Join(out, "journal.jsonl"))
	problems = append(problems, journalProblems...)
	journalStructureOK := len(journalProblems) == 0
	journalByRound := make(map[string]p149JournalLine, len(journalEntries))
	journalPos := make(map[string]int, len(journalEntries))
	for index, entry := range journalEntries {
		if entry.RoundID == "" {
			continue
		}
		if _, exists := journalByRound[entry.RoundID]; exists {
			problems = append(problems, "journal duplicate roundId "+entry.RoundID)
			journalStructureOK = false
			continue
		}
		journalByRound[entry.RoundID] = entry
		journalPos[entry.RoundID] = index + 1
	}

	// rounds/ closed-set inventory, matching the PS verifier.
	expectedRoundIDs := make(map[string]struct{}, len(plan))
	for _, entry := range plan {
		expectedRoundIDs[entry.RoundID] = struct{}{}
	}
	roundInventoryOK := true
	roundEntries, roundDirErr := os.ReadDir(filepath.Join(out, "rounds"))
	if roundDirErr != nil {
		problems = append(problems, "rounds directory read: "+roundDirErr.Error())
		roundInventoryOK = false
	} else {
		roundDirCount := 0
		for _, roundEntry := range roundEntries {
			roundDirCount++
			if !roundEntry.IsDir() {
				problems = append(problems, "rounds contains a non-directory entry: "+roundEntry.Name())
				roundInventoryOK = false
				continue
			}
			if _, expected := expectedRoundIDs[roundEntry.Name()]; !expected {
				problems = append(problems, "rounds contains an extra entry: "+roundEntry.Name())
				roundInventoryOK = false
			}
		}
		if roundDirCount != p149TotalRounds {
			problems = append(problems, fmt.Sprintf("rounds directory must contain exactly %d entries, got %d", p149TotalRounds, roundDirCount))
			roundInventoryOK = false
		}
	}

	type classAccum struct {
		planned           int
		observed          int
		validAll          bool
		structOK          bool
		corruption        int
		orphans           int
		counterexamples   int
		journalBindings   int
		negPassed         int
		negTotal          int
		posPassed         int
		posTotal          int
		mechHeaderWritten int
		mechHeaderSynced  int
	}
	acc := map[string]*classAccum{
		p149ClassLaunchIdentity:  {validAll: true, structOK: true},
		p149ClassTerminalClosure: {validAll: true, structOK: true},
	}
	reconcileStates := map[string]map[string]int{
		p149ClassLaunchIdentity:  {p149StateAbsent: 0, p149StateDispatchedUnknown: 0, p149StateCorruption: 0},
		p149ClassTerminalClosure: {p149StateAbsent: 0, p149StateDispatchedUnknown: 0, p149StateCorruption: 0},
	}
	reconcileRounds := map[string]int{p149ClassLaunchIdentity: 0, p149ClassTerminalClosure: 0}
	observedCells := map[string]map[string]int{
		p149ClassLaunchIdentity:  {},
		p149ClassTerminalClosure: {},
	}
	observations := make([]p149ObservedRound, 0, len(plan))
	cutEntries := make([]p149CutEntry, 0, len(plan))
	totalObserved, totalCorruption, totalOrphans, totalJournalBindings := 0, 0, 0, 0

	for planIndex, entry := range plan {
		requestID := p149RequestIDForClass(entry.Class)
		payloadFixture := diskPayloads[entry.Class]
		expectedIntentHash := ""
		expectedCompletionHash := ""
		if entry.Class == p149ClassLaunchIdentity {
			expectedIntentHash = launchFields.IntentRecordHash
		} else {
			expectedIntentHash = terminalFields.IntentRecordHash
			expectedCompletionHash = terminalFields.CompletionHash
		}
		roundDir := filepath.Join(out, "rounds", entry.RoundID)
		observation := p149ObservedRound{Plan: entry, RequestID: requestID, RawState: p149StateCorruption}
		classAcc := acc[entry.Class]
		classAcc.planned++

		roundBytes, roundReadErr := os.ReadFile(filepath.Join(roundDir, "round.json"))
		var roundMap map[string]json.RawMessage
		roundObjectOK := false
		if roundReadErr == nil {
			roundMap, roundObjectOK = p149RawJSONObject(roundBytes)
		}
		slotBytes, slotReadErr := os.ReadFile(filepath.Join(roundDir, "slot.bin"))
		slotExists := slotReadErr == nil
		rawState, _, headerLen, decodeOK := p149ClassifySlotBytes(entry.Class, slotBytes, requestID, payloadFixture, expectedIntentHash, expectedCompletionHash)
		slotClassified := roundObjectOK || slotExists
		if !slotClassified {
			rawState = p149StateCorruption
		}
		if !roundObjectOK {
			// A missing, null, array or scalar round.json is not observed.
			// Raw slot bytes are still classified independently whenever they
			// exist, so malformed metadata can never hide slot corruption.
			problems = append(problems, fmt.Sprintf("round %s: round.json missing or invalid", entry.RoundID))
			if slotClassified {
				if slotReadErr != nil {
					problems = append(problems, fmt.Sprintf("round %s: slot.bin read: %v", entry.RoundID, slotReadErr))
				}
				observation.RawState = rawState
				observation.HeaderPayloadLen = headerLen
				observation.DecodeOk = decodeOK
				observation.Orphan = false
				observation.Corruption = rawState == p149StateCorruption
				if rawState == p149StateCorruption {
					classAcc.corruption++
					totalCorruption++
					problems = append(problems, fmt.Sprintf("round %s: slot corruption classified fail-closed", entry.RoundID))
				}
			}
			observation.State = p149StateCorruption
			observations = append(observations, observation)
			classAcc.validAll = false
			classAcc.structOK = false
			continue
		}

		roundKeyProblem := p149ExactKeyProblem(roundMap, p149RoundRequiredKeys, p149RoundOptionalKeys)
		round, roundFieldProblems := p149DecodeRoundStrict(roundMap)
		if roundKeyProblem != "" {
			problems = append(problems, fmt.Sprintf("round %s: round.json keys mismatch: %s", entry.RoundID, roundKeyProblem))
		}
		if len(roundFieldProblems) != 0 {
			problems = append(problems, fmt.Sprintf("round %s: round.json field/type validation failed: %s", entry.RoundID, strings.Join(roundFieldProblems, "; ")))
		}
		roundFieldsOK := roundKeyProblem == "" && len(roundFieldProblems) == 0
		if !roundFieldsOK {
			// A wrong field type or key name is a structural failure, but the
			// object round stays observed and its slot bytes stay classified.
			classAcc.validAll = false
			classAcc.structOK = false
		}

		markerBytes, markerReadErr := os.ReadFile(filepath.Join(roundDir, "marker.json"))
		var marker p149MarkerFile
		markerOK := false
		if markerReadErr == nil {
			if markerMap, markerObjectOK := p149RawJSONObject(markerBytes); markerObjectOK {
				markerKeyProblem := p149ExactKeyProblem(markerMap, p149MarkerKeys, nil)
				if markerKeyProblem != "" {
					problems = append(problems, fmt.Sprintf("round %s: marker.json keys mismatch: %s", entry.RoundID, markerKeyProblem))
				}
				decodedMarker, markerFieldProblems := p149DecodeMarkerStrict(markerMap)
				if len(markerFieldProblems) != 0 {
					problems = append(problems, fmt.Sprintf("round %s: marker.json field/type validation failed: %s", entry.RoundID, strings.Join(markerFieldProblems, "; ")))
				}
				marker = decodedMarker
				markerOK = markerKeyProblem == "" && len(markerFieldProblems) == 0
			}
		}
		if slotClassified && slotReadErr != nil {
			problems = append(problems, fmt.Sprintf("round %s: slot.bin read: %v", entry.RoundID, slotReadErr))
		}

		rawCorruption := slotClassified && rawState == p149StateCorruption
		observation.RawState = rawState
		observation.HeaderPayloadLen = headerLen
		observation.DecodeOk = decodeOK
		observation.Observed = true
		observation.PID = round.PID
		observation.Cut = round.Cut
		observation.ReopenState = round.Reopen.State
		observation.PrebuildConsistent = round.Reopen.PrebuildSetConsistent
		observation.SixSlotComplete = round.Reopen.SixSlotPrebuildComplete
		observation.PrerequisitePresent = round.Reopen.PrerequisiteIntentPresent
		observation.PrerequisiteRecordHash = round.Reopen.PrerequisiteIntentRecordHash
		observation.Corruption = rawCorruption || round.Reopen.Corruption
		observation.State = rawState
		observation.MarkerSha256 = p149SHA256Hex(markerBytes)
		if markerOK {
			observation.Trace = marker.Trace
			observation.TraceValid = p149TraceBindingOK(marker.Trace, marker.Cut)
			observation.Mechanisms = marker.Mechanisms
			observation.MechanismsOK = p149StringArrayEquals(marker.Mechanisms, p149ExpectedMechanisms(entry.Stage))
		}
		classAcc.observed++
		totalObserved++
		reconcileRounds[entry.Class]++
		observedCells[entry.Class][entry.Stage]++
		stateKey := observation.State
		if _, exists := reconcileStates[entry.Class][stateKey]; !exists {
			stateKey = p149StateCorruption
		}
		reconcileStates[entry.Class][stateKey]++

		// Orphan: the target slot is committed and decoded cleanly, but its
		// bound prerequisite intent record is missing or its recorded hash
		// does not match the fixed fixture intent hash. Decode/binding failures
		// were already classified as corruption and are never orphans.
		orphan := rawState == p149StateDispatchedUnknown &&
			decodeOK &&
			round.Reopen.prerequisiteIntentPresentValid &&
			round.Reopen.prerequisiteIntentRecordHashValid &&
			(!round.Reopen.PrerequisiteIntentPresent ||
				round.Reopen.PrerequisiteIntentRecordHash != expectedIntentHash)
		observation.Orphan = orphan
		if orphan {
			classAcc.orphans++
			totalOrphans++
			problems = append(problems, fmt.Sprintf("round %s: orphan (committed slot prerequisite intent binding is missing or mismatched)", entry.RoundID))
		}
		// Corruption count is the raw slot classification only; a reopen flag
		// mismatch is a structural binding failure (PS parity).
		if rawCorruption {
			classAcc.corruption++
			totalCorruption++
			problems = append(problems, fmt.Sprintf("round %s: slot corruption classified fail-closed", entry.RoundID))
		}

		bindingOK := true
		check := func(ok bool, message string) {
			if !ok {
				bindingOK = false
				problems = append(problems, fmt.Sprintf("round %s: %s", entry.RoundID, message))
			}
		}
		check(round.Schema == p149RoundSchema, "round schema mismatch")
		check(round.RoundID == entry.RoundID && round.Class == entry.Class && round.Stage == entry.Stage && round.RoundIndex == entry.Index, "round plan binding mismatch")
		check(round.RequestID == requestID, "round requestId mismatch")
		check(round.Cut == entry.Stage, "round cut mismatch")
		check(round.PID > 0, "round pid must be positive")
		check(round.Killed, "round killed must be true")
		check(round.ExitCode != 0, "round exitCode must be non-zero after kill")
		check(round.Error == "", "round error must be empty")
		check(round.KillError == "", "round killError must be empty")
		check(round.ReapError == "", "round reapError must be empty")
		check(round.MarkerFile == "marker.json" && round.SlotFile == "slot.bin", "round artifact file names mismatch")
		check(round.MarkerSha256 == observation.MarkerSha256, "round markerSha256 mismatch")
		check(round.SlotSize == len(slotBytes) && round.SlotSha256 == p149SHA256Hex(slotBytes), "round slot size/sha256 mismatch")
		check(round.HeaderMagicOk == p149HeaderMagicOK(slotBytes), "round headerMagicOk mismatch")
		check(round.HeaderPayloadLen == headerLen, "round headerPayloadLen mismatch")
		check(round.Reopen.State == rawState, "round reopen state differs from raw classification")
		check(round.Reopen.Corruption == rawCorruption, "round reopen corruption differs from raw classification")
		check(round.Reopen.PrebuildSetConsistent, "round reopen prebuildSetConsistent is false")
		check(round.Reopen.SixSlotPrebuildComplete, "round reopen sixSlotPrebuildComplete is false")
		check(round.Reopen.PrerequisiteIntentPresent, "round reopen prerequisiteIntentPresent is false")
		check(round.Reopen.PrerequisiteIntentRecordHash == expectedIntentHash, "round reopen prerequisiteIntentRecordHash does not match the fixed intent record hash")
		if rawState == p149StateAbsent {
			check(!round.Reopen.Found && !round.Reopen.DecodeOk, "absent round must record found=false decodeOk=false")
		}
		if rawState == p149StateDispatchedUnknown {
			check(round.Reopen.Found && round.Reopen.DecodeOk, "dispatched-unknown round must record found=true decodeOk=true")
		}
		shapeProblem := p149SlotStageShapeProblem(entry.Stage, slotBytes, payloadFixture, false)
		check(shapeProblem == "", "slot payload shape: "+shapeProblem)
		check(markerOK, "marker.json missing or invalid")
		if markerOK {
			check(marker.Schema == p149MarkerSchema, "marker schema mismatch")
			check(marker.RoundID == entry.RoundID && marker.Class == entry.Class && marker.Stage == entry.Stage && marker.Cut == entry.Stage, "marker plan binding mismatch")
			check(marker.PID == round.PID, "marker pid does not match round pid")
			check(marker.CutAt != "", "marker cutAt is empty")
			check(observation.TraceValid, "marker trace is not a valid prefix ending at cut")
			check(observation.MechanismsOK, "marker mechanisms do not match the expected stage mechanism tokens")
		}
		journalEntry, hasJournal := journalByRound[entry.RoundID]
		check(hasJournal, "journal entry missing")
		journalOK := false
		if hasJournal {
			journalOK = journalEntry.Class == entry.Class &&
				journalEntry.Stage == entry.Stage &&
				journalEntry.PID == round.PID &&
				journalPos[entry.RoundID] == planIndex+1 &&
				journalEntry.MarkerSha256 == observation.MarkerSha256 &&
				journalEntry.SlotSha256 == p149SHA256Hex(slotBytes) &&
				journalEntry.RoundSha256 == p149SHA256Hex(roundBytes)
			check(journalOK, "journal binding/hash mismatch")
		}
		observation.BindingOK = bindingOK
		if !bindingOK {
			classAcc.validAll = false
			classAcc.structOK = false
		}
		if journalOK {
			classAcc.journalBindings++
			totalJournalBindings++
		}
		if rawState != p149AllowedState(entry.Stage) {
			classAcc.validAll = false
			problems = append(problems, fmt.Sprintf("round %s: observed state %s outside allowed set %s", entry.RoundID, rawState, p149AllowedState(entry.Stage)))
		}

		switch {
		case entry.Stage == replaySlotStageWritten || entry.Stage == replaySlotStageDataSynced:
			classAcc.negTotal++
			if rawState == p149StateAbsent {
				classAcc.negPassed++
			}
		case entry.Stage == replaySlotStageHeaderSynced:
			classAcc.posTotal++
			if rawState == p149StateDispatchedUnknown {
				classAcc.posPassed++
			}
		}
		if markerOK {
			if entry.Stage == replaySlotStageHeaderWritten &&
				p149MechanismEvidenceOK(entry.Stage, marker.Trace, marker.Mechanisms) {
				classAcc.mechHeaderWritten++
			}
			if entry.Stage == replaySlotStageHeaderSynced &&
				p149MechanismEvidenceOK(entry.Stage, marker.Trace, marker.Mechanisms) {
				classAcc.mechHeaderSynced++
			}
		}
		if p149AttributableCounterexample(entry.Stage, marker.Trace, marker.Mechanisms, markerOK, rawState) {
			classAcc.counterexamples++
		}
		cutTrace := make([]string, 0, len(observation.Trace))
		cutTrace = append(cutTrace, observation.Trace...)
		cutEntries = append(cutEntries, p149CutEntry{
			RoundID:      entry.RoundID,
			Class:        entry.Class,
			Stage:        entry.Stage,
			Cut:          observation.Cut,
			PID:          observation.PID,
			Trace:        cutTrace,
			MarkerSha256: observation.MarkerSha256,
		})
		observations = append(observations, observation)
	}

	planCells := map[string]map[string]int{
		p149ClassLaunchIdentity:  {},
		p149ClassTerminalClosure: {},
	}
	planClassCounts := map[string]int{}
	for _, planEntry := range plan {
		planClassCounts[planEntry.Class]++
		planCells[planEntry.Class][planEntry.Stage]++
	}
	planStructureOK := len(plan) == p149TotalRounds
	for _, class := range p149Classes() {
		if planClassCounts[class] != p149ClassRounds {
			planStructureOK = false
		}
		for _, stage := range p149Stages() {
			if planCells[class][stage] != p149RoundsPerCell {
				planStructureOK = false
			}
		}
	}
	globalStructureOK := planStructureOK &&
		planFileOK &&
		premiseSatisfied &&
		journalStructureOK &&
		roundInventoryOK &&
		totalCorruption == 0

	classStructurallyValid := make(map[string]bool, 2)
	classCounterexamples := make(map[string]int, 2)
	verdictClasses := make(map[string]p149VerdictClass, 2)
	for _, class := range p149Classes() {
		classAcc := acc[class]
		requirementA := classAcc.planned == p149ClassRounds &&
			classAcc.observed == p149ClassRounds &&
			classAcc.validAll &&
			classAcc.corruption == 0 &&
			classAcc.orphans == 0 &&
			classAcc.journalBindings == p149ClassRounds
		requirementB := classAcc.negTotal == 10 && classAcc.negPassed == 10 &&
			classAcc.posTotal == 5 && classAcc.posPassed == 5
		requirementC := classAcc.mechHeaderWritten == 5 && classAcc.mechHeaderSynced == 5
		classCellsOK := true
		for _, stage := range p149Stages() {
			if observedCells[class][stage] != p149RoundsPerCell {
				classCellsOK = false
			}
		}
		structurallyValid := globalStructureOK &&
			classAcc.structOK &&
			classAcc.planned == p149ClassRounds &&
			classAcc.observed == p149ClassRounds &&
			classCellsOK &&
			classAcc.corruption == 0 &&
			classAcc.orphans == 0 &&
			classAcc.journalBindings == p149ClassRounds
		classStructurallyValid[class] = structurallyValid
		classCounterexamples[class] = classAcc.counterexamples
		classVerdict := p149ClassVerdict(structurallyValid, classAcc.counterexamples, requirementA, requirementB, requirementC)
		verdictClasses[class] = p149VerdictClass{
			RoundsPlanned:          classAcc.planned,
			RoundsObserved:         classAcc.observed,
			RequirementA:           requirementA,
			RequirementB:           requirementB,
			RequirementC:           requirementC,
			NegativeControlsPassed: classAcc.negPassed,
			NegativeControlsTotal:  classAcc.negTotal,
			PositiveControlsPassed: classAcc.posPassed,
			PositiveControlsTotal:  classAcc.posTotal,
			MechanismHeaderWritten: classAcc.mechHeaderWritten,
			MechanismHeaderSynced:  classAcc.mechHeaderSynced,
			Verdict:                classVerdict,
		}
	}
	gate := verdictClasses[p149ClassLaunchIdentity].RequirementB && verdictClasses[p149ClassTerminalClosure].RequirementB
	global := p149GlobalChecks{
		TotalRounds:      totalObserved,
		Corruption:       totalCorruption,
		Orphans:          totalOrphans,
		JournalBindings:  totalJournalBindings,
		PremiseSatisfied: premiseSatisfied,
	}
	classVerdicts := make(map[string]string, 2)
	for _, class := range p149Classes() {
		classVerdicts[class] = verdictClasses[class].Verdict
	}
	topVerdict := p149TopVerdict(classVerdicts, classStructurallyValid, classCounterexamples, gate, global)
	verdict := p149VerdictFile{
		Schema:             p149VerdictSchema,
		Premise:            p149PremiseName,
		Classes:            verdictClasses,
		DiscriminationGate: gate,
		GlobalChecks:       global,
		Verdict:            topVerdict,
	}
	reconcile := p149ReconcileFile{
		Schema:  p149ReconcileSchema,
		Total:   totalObserved,
		Classes: map[string]p149ReconcileClass{},
	}
	for _, class := range p149Classes() {
		reconcile.Classes[class] = p149ReconcileClass{
			Rounds: reconcileRounds[class],
			States: reconcileStates[class],
		}
	}
	return verdict, reconcile, cutEntries, observations, len(journalEntries), problems
}

func p149SlotHeaderBytes(payloadLen uint64, payload []byte) []byte {
	header := replaySlotHeader(payloadLen)
	raw := make([]byte, 0, replaySlotHeaderSize+len(payload))
	raw = append(raw, header[:]...)
	raw = append(raw, payload...)
	return raw
}

func p149FlipFirstHexChar(value string) string {
	if value == "" {
		return "0"
	}
	first := "0"
	if strings.HasPrefix(value, "0") {
		first = "1"
	}
	return first + value[1:]
}

// p149BuildStateFixture builds a clean synthetic 50-round matrix fixture for
// the verdict state rules. It writes the premise, payload fixtures, plan, the
// per-round marker/round/slot artifacts, the journal hash chain, the
// reconcile file and the stored verdict through the same helpers the real
// matrix uses.
func p149BuildStateFixture(t *testing.T, out string, payloads map[string][]byte) {
	t.Helper()
	plan := p149BuildPlan()
	stages := p149Stages()
	launchPayload := payloads[p149ClassLaunchIdentity]
	terminalPayload := payloads[p149ClassTerminalClosure]
	launchFields, launchOK := p149ParseFixture(p149ClassLaunchIdentity, launchPayload)
	if !launchOK {
		t.Fatalf("fixture launch-identity payload is invalid")
	}
	terminalFields, terminalOK := p149ParseFixture(p149ClassTerminalClosure, terminalPayload)
	if !terminalOK {
		t.Fatalf("fixture terminal-closure payload is invalid")
	}
	premise := p149PremiseFile{
		Schema:                          p149PremiseSchema,
		Platform:                        "windows",
		Premise:                         p149PremiseName,
		BuildTags:                       []string{"p149native", "c6slot"},
		Volume:                          p149VolumePremise{Satisfied: true, DriveType: "fixed", Filesystem: "NTFS", Local: true},
		Injection:                       "process-kill",
		PowerLossCovered:                false,
		RoundsPerCell:                   p149RoundsPerCell,
		Classes:                         p149Classes(),
		Stages:                          stages,
		PrebuildShape:                   p149PrebuildShape,
		ProductionWiring:                p149ProductionWiring,
		LaunchIdentityPayloadBytes:      len(launchPayload),
		LaunchIdentityPayloadSha256:     p149SHA256Hex(launchPayload),
		TerminalClosurePayloadBytes:     len(terminalPayload),
		TerminalClosurePayloadSha256:    p149SHA256Hex(terminalPayload),
		LaunchIdentityIntentRecordHash:  launchFields.IntentRecordHash,
		TerminalClosureIntentRecordHash: terminalFields.IntentRecordHash,
		TerminalClosureCompletionHash:   terminalFields.CompletionHash,
	}
	if err := p149WriteJSONFile(filepath.Join(out, "premise.json"), premise); err != nil {
		t.Fatalf("write fixture premise: %v", err)
	}
	if err := p149WriteBytesFile(filepath.Join(out, "payload", p149ClassLaunchIdentity+".bin"), launchPayload); err != nil {
		t.Fatalf("write fixture launch payload: %v", err)
	}
	if err := p149WriteBytesFile(filepath.Join(out, "payload", p149ClassTerminalClosure+".bin"), terminalPayload); err != nil {
		t.Fatalf("write fixture terminal payload: %v", err)
	}
	if err := p149WriteJSONFile(filepath.Join(out, "matrix", "plan.json"), plan); err != nil {
		t.Fatalf("write fixture plan: %v", err)
	}
	journalPath := filepath.Join(out, "journal.jsonl")
	if err := p149CreateExclusiveEmpty(journalPath); err != nil {
		t.Fatalf("create fixture journal: %v", err)
	}
	var lastJournal []byte
	for seq, entry := range plan {
		roundDir := filepath.Join(out, "rounds", entry.RoundID)
		if err := os.MkdirAll(roundDir, 0o755); err != nil {
			t.Fatalf("create fixture round directory: %v", err)
		}
		requestID := p149RequestIDForClass(entry.Class)
		payload := payloads[entry.Class]
		intentHash := launchFields.IntentRecordHash
		if entry.Class == p149ClassTerminalClosure {
			intentHash = terminalFields.IntentRecordHash
		}
		stageIndex := p149StageIndex(entry.Stage)
		trace := make([]string, stageIndex+1)
		copy(trace, stages[:stageIndex+1])
		mechanisms := append([]string{}, p149ExpectedMechanisms(entry.Stage)...)
		pid := 1000 + seq + 1
		marker := p149MarkerFile{
			Schema:     p149MarkerSchema,
			RoundID:    entry.RoundID,
			Class:      entry.Class,
			Stage:      entry.Stage,
			Cut:        entry.Stage,
			PID:        pid,
			Trace:      trace,
			Mechanisms: mechanisms,
			CutAt:      "2026-12-25T00:00:00Z",
		}
		markerBytes, err := json.Marshal(marker)
		if err != nil {
			t.Fatalf("marshal fixture marker: %v", err)
		}
		markerBytes = append(markerBytes, '\n')
		if err := os.WriteFile(filepath.Join(roundDir, "marker.json"), markerBytes, 0o644); err != nil {
			t.Fatalf("write fixture marker: %v", err)
		}
		var slotBytes []byte
		reopen := p149ReopenObservation{
			PrebuildSetConsistent:             true,
			SixSlotPrebuildComplete:           true,
			PrerequisiteIntentPresent:         true,
			PrerequisiteIntentRecordHash:      intentHash,
			State:                             p149StateAbsent,
			prerequisiteIntentPresentValid:    true,
			prerequisiteIntentRecordHashValid: true,
		}
		switch entry.Stage {
		case replaySlotStageCreated:
			slotBytes = p149SlotHeaderBytes(0, nil)
		case replaySlotStageWritten, replaySlotStageDataSynced:
			slotBytes = p149SlotHeaderBytes(0, payload)
		default:
			slotBytes = p149SlotHeaderBytes(uint64(len(payload)), payload)
			reopen.State = p149StateDispatchedUnknown
			reopen.Found = true
			reopen.DecodeOk = true
		}
		if _, err := p149FinalizeRound(roundDir, journalPath, entry, requestID, pid, true, 1, entry.Stage, reopen, slotBytes, "", "", "", seq+1, lastJournal); err != nil {
			t.Fatalf("finalize fixture round %s: %v", entry.RoundID, err)
		}
		line, err := p149LastJournalLine(journalPath)
		if err != nil {
			t.Fatalf("read fixture journal line: %v", err)
		}
		lastJournal = line
	}
	verdict, reconcile, cutEntries, _, _, problems := p149RecomputeVerdict(out, payloads)
	if len(problems) != 0 {
		t.Fatalf("clean fixture problems: %v", problems)
	}
	if err := p149WriteJSONFile(filepath.Join(out, "matrix", "cut.json"), cutEntries); err != nil {
		t.Fatalf("write fixture cut: %v", err)
	}
	if err := p149WriteJSONFile(filepath.Join(out, "matrix", "reconcile.json"), reconcile); err != nil {
		t.Fatalf("write fixture reconcile: %v", err)
	}
	if err := p149WriteJSONFile(filepath.Join(out, "matrix", "verdict.json"), verdict); err != nil {
		t.Fatalf("write fixture verdict: %v", err)
	}
}

// p149DecodeRoundEvidenceStrict validates exact keys and required field types
// before returning the decoded round record; it returns a diagnostic string on
// failure instead of calling t.Fatal so pins can report per-round errors.
func p149DecodeRoundEvidenceStrict(raw []byte) (p149RoundRecord, string) {
	object, ok := p149RawJSONObject(raw)
	if !ok {
		return p149RoundRecord{}, "round.json is not a JSON object"
	}
	if keyProblem := p149ExactKeyProblem(object, p149RoundRequiredKeys, p149RoundOptionalKeys); keyProblem != "" {
		return p149RoundRecord{}, "round.json keys mismatch: " + keyProblem
	}
	round, fieldProblems := p149DecodeRoundStrict(object)
	if len(fieldProblems) != 0 {
		return p149RoundRecord{}, "round.json field/type validation failed: " + strings.Join(fieldProblems, "; ")
	}
	return round, ""
}

// p149ReadRoundRecordStrict decodes a round.json fixture only after exact
// key-set validation and strict required-field type validation.
func p149ReadRoundRecordStrict(t *testing.T, raw []byte, label string) p149RoundRecord {
	t.Helper()
	round, problem := p149DecodeRoundEvidenceStrict(raw)
	if problem != "" {
		t.Fatalf("%s: %s", label, problem)
	}
	return round
}

// p149ReadPlanEntriesStrict decodes a plan.json fixture only after exact
// per-entry key-set validation and strict field type validation.
func p149ReadPlanEntriesStrict(t *testing.T, raw []byte) []p149PlanEntry {
	t.Helper()
	body := p149TrimJSON(raw)
	var rawEntries []json.RawMessage
	if err := json.Unmarshal(body, &rawEntries); err != nil {
		t.Fatalf("decode plan: %v", err)
	}
	entries := make([]p149PlanEntry, len(rawEntries))
	for index, rawEntry := range rawEntries {
		object, ok := p149RawJSONObject(rawEntry)
		if !ok {
			t.Fatalf("plan entry %d is not a JSON object", index)
		}
		if keyProblem := p149ExactKeyProblem(object, p149PlanEntryKeys, nil); keyProblem != "" {
			t.Fatalf("plan entry %d keys mismatch: %s", index, keyProblem)
		}
		entry, fieldProblems := p149DecodePlanEntryStrict(object)
		if len(fieldProblems) != 0 {
			t.Fatalf("plan entry %d field/type validation failed: %s", index, strings.Join(fieldProblems, "; "))
		}
		entries[index] = entry
	}
	return entries
}

// p149ReadJournalLineStrict decodes one journal line only after exact key-set
// validation and strict field type validation.
func p149ReadJournalLineStrict(t *testing.T, raw []byte) p149JournalLine {
	t.Helper()
	object, ok := p149RawJSONObject(raw)
	if !ok {
		t.Fatalf("journal line is not a JSON object")
	}
	if keyProblem := p149ExactKeyProblem(object, p149JournalKeys, nil); keyProblem != "" {
		t.Fatalf("journal line keys mismatch: %s", keyProblem)
	}
	entry, fieldProblems := p149DecodeJournalStrict(object)
	if len(fieldProblems) != 0 {
		t.Fatalf("journal line field/type validation failed: %s", strings.Join(fieldProblems, "; "))
	}
	return entry
}

func p149RewriteStateSlot(t *testing.T, out, roundID string, slotBytes []byte, mutate func(*p149RoundRecord)) {
	t.Helper()
	roundDir := filepath.Join(out, "rounds", roundID)
	if err := os.WriteFile(filepath.Join(roundDir, "slot.bin"), slotBytes, 0o644); err != nil {
		t.Fatalf("write fixture slot %s: %v", roundID, err)
	}
	roundPath := filepath.Join(roundDir, "round.json")
	raw, err := os.ReadFile(roundPath)
	if err != nil {
		t.Fatalf("read fixture round %s: %v", roundID, err)
	}
	round := p149ReadRoundRecordStrict(t, raw, "fixture round "+roundID)
	round.SlotSize = len(slotBytes)
	round.SlotSha256 = p149SHA256Hex(slotBytes)
	round.HeaderMagicOk = p149HeaderMagicOK(slotBytes)
	round.HeaderPayloadLen = 0
	if len(slotBytes) >= replaySlotHeaderSize {
		round.HeaderPayloadLen = binary.LittleEndian.Uint64(slotBytes[len(replaySlotMagic):replaySlotHeaderSize])
	}
	if mutate != nil {
		mutate(&round)
	}
	if err := p149WriteJSONFile(roundPath, round); err != nil {
		t.Fatalf("write fixture round %s: %v", roundID, err)
	}
}

// p149ResyncStateJournal rewrites journal.jsonl from the current round/marker/
// slot bytes in deterministic plan order, recomputing the prev hash chain.
// The round decode is lenient about pid: a type-error fixture keeps the numeric
// value in the journal (matching the PS Sync-P149Journal cast) while the
// round.json field itself carries the wrong type.
func p149ResyncStateJournal(t *testing.T, out string) {
	t.Helper()
	plan := p149BuildPlan()
	journalPath := filepath.Join(out, "journal.jsonl")
	lines := make([][]byte, 0, len(plan))
	prev := p149ZerosSHA256()
	for seq, entry := range plan {
		roundDir := filepath.Join(out, "rounds", entry.RoundID)
		roundBytes, err := os.ReadFile(filepath.Join(roundDir, "round.json"))
		if err != nil {
			t.Fatalf("resync read round %s: %v", entry.RoundID, err)
		}
		markerBytes, err := os.ReadFile(filepath.Join(roundDir, "marker.json"))
		if err != nil {
			t.Fatalf("resync read marker %s: %v", entry.RoundID, err)
		}
		slotBytes, err := os.ReadFile(filepath.Join(roundDir, "slot.bin"))
		if err != nil {
			t.Fatalf("resync read slot %s: %v", entry.RoundID, err)
		}
		roundObject, roundObjectOK := p149RawJSONObject(roundBytes)
		if !roundObjectOK {
			t.Fatalf("resync round %s is not a JSON object", entry.RoundID)
		}
		if keyProblem := p149ExactKeyProblem(roundObject, p149RoundRequiredKeys, p149RoundOptionalKeys); keyProblem != "" {
			t.Fatalf("resync round %s keys mismatch: %s", entry.RoundID, keyProblem)
		}
		roundIDValue, roundIDOK := p149RawStrict[string](roundObject["roundId"])
		classValue, classOK := p149RawStrict[string](roundObject["class"])
		stageValue, stageOK := p149RawStrict[string](roundObject["stage"])
		if !roundIDOK || !classOK || !stageOK {
			t.Fatalf("resync round %s has non-string roundId/class/stage", entry.RoundID)
		}
		pid := 0
		if pidValue, pidOK := p149RawStrict[int](roundObject["pid"]); pidOK {
			pid = pidValue
		} else if pidText, textOK := p149RawStrict[string](roundObject["pid"]); textOK {
			if parsed, parseErr := strconv.Atoi(pidText); parseErr == nil {
				pid = parsed
			}
		}
		line := p149JournalLine{
			Seq:          seq + 1,
			RoundID:      roundIDValue,
			Class:        classValue,
			Stage:        stageValue,
			PID:          pid,
			MarkerSha256: p149SHA256Hex(markerBytes),
			SlotSha256:   p149SHA256Hex(slotBytes),
			RoundSha256:  p149SHA256Hex(roundBytes),
			Prev:         prev,
		}
		lineBytes, err := json.Marshal(line)
		if err != nil {
			t.Fatalf("resync marshal line: %v", err)
		}
		lines = append(lines, lineBytes)
		prev = p149SHA256Hex(lineBytes)
	}
	var content []byte
	for _, line := range lines {
		content = append(content, line...)
		content = append(content, '\n')
	}
	if err := os.WriteFile(journalPath, content, 0o644); err != nil {
		t.Fatalf("resync write journal: %v", err)
	}
}

// p149RewriteRoundFieldAsString rewrites an integer round.json field as its
// numeric string value (type error fixture) without touching other fields.
func p149RewriteRoundFieldAsString(t *testing.T, out, roundID, field string) {
	t.Helper()
	path := filepath.Join(out, "rounds", roundID, "round.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read round %s: %v", roundID, err)
	}
	object, ok := p149RawJSONObject(raw)
	if !ok {
		t.Fatalf("round %s is not a JSON object", roundID)
	}
	if keyProblem := p149ExactKeyProblem(object, p149RoundRequiredKeys, p149RoundOptionalKeys); keyProblem != "" {
		t.Fatalf("round %s keys mismatch: %s", roundID, keyProblem)
	}
	rawValue, ok := object[field]
	if !ok {
		t.Fatalf("round %s has no %s field", roundID, field)
	}
	var number int
	if err := json.Unmarshal(rawValue, &number); err != nil {
		t.Fatalf("round %s field %s is not an integer: %v", roundID, field, err)
	}
	quoted, err := json.Marshal(strconv.Itoa(number))
	if err != nil {
		t.Fatalf("quote %s: %v", field, err)
	}
	object[field] = quoted
	encoded, err := json.MarshalIndent(object, "", "  ")
	if err != nil {
		t.Fatalf("marshal round %s: %v", roundID, err)
	}
	if err := os.WriteFile(path, append(encoded, '\n'), 0o644); err != nil {
		t.Fatalf("write round %s: %v", roundID, err)
	}
}

// p149RewriteRoundFieldRaw replaces one round.json field with the supplied raw
// JSON token (e.g. null, a number or a string) without touching other fields.
func p149RewriteRoundFieldRaw(t *testing.T, out, roundID, field, rawJSON string) {
	t.Helper()
	path := filepath.Join(out, "rounds", roundID, "round.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read round %s: %v", roundID, err)
	}
	object, ok := p149RawJSONObject(raw)
	if !ok {
		t.Fatalf("round %s is not a JSON object", roundID)
	}
	if keyProblem := p149ExactKeyProblem(object, p149RoundRequiredKeys, p149RoundOptionalKeys); keyProblem != "" {
		t.Fatalf("round %s keys mismatch: %s", roundID, keyProblem)
	}
	if _, exists := object[field]; !exists {
		optional := field == "error" || field == "killError" || field == "reapError"
		if !optional {
			t.Fatalf("round %s has no %s field", roundID, field)
		}
	}
	if !json.Valid([]byte(rawJSON)) {
		t.Fatalf("raw value for %s is not valid JSON: %s", field, rawJSON)
	}
	object[field] = json.RawMessage(rawJSON)
	encoded, err := json.MarshalIndent(object, "", "  ")
	if err != nil {
		t.Fatalf("marshal round %s: %v", roundID, err)
	}
	if err := os.WriteFile(path, append(encoded, '\n'), 0o644); err != nil {
		t.Fatalf("write round %s: %v", roundID, err)
	}
}

// p149RewriteRoundReopenFieldRaw replaces one round.json reopen field with the
// supplied raw JSON token after exact-key validation.
func p149RewriteRoundReopenFieldRaw(t *testing.T, out, roundID, field, rawJSON string) {
	t.Helper()
	path := filepath.Join(out, "rounds", roundID, "round.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read round %s: %v", roundID, err)
	}
	object, ok := p149RawJSONObject(raw)
	if !ok {
		t.Fatalf("round %s is not a JSON object", roundID)
	}
	if keyProblem := p149ExactKeyProblem(object, p149RoundRequiredKeys, p149RoundOptionalKeys); keyProblem != "" {
		t.Fatalf("round %s keys mismatch: %s", roundID, keyProblem)
	}
	reopenRaw, exists := object["reopen"]
	if !exists {
		t.Fatalf("round %s has no reopen field", roundID)
	}
	reopenObject, reopenOK := p149RawJSONObject(reopenRaw)
	if !reopenOK {
		t.Fatalf("round %s reopen is not a JSON object", roundID)
	}
	if keyProblem := p149ExactKeyProblem(reopenObject, p149ReopenKeys, nil); keyProblem != "" {
		t.Fatalf("round %s reopen keys mismatch: %s", roundID, keyProblem)
	}
	if _, exists := reopenObject[field]; !exists {
		t.Fatalf("round %s reopen has no %s field", roundID, field)
	}
	if !json.Valid([]byte(rawJSON)) {
		t.Fatalf("raw value for reopen.%s is not valid JSON: %s", field, rawJSON)
	}
	reopenObject[field] = json.RawMessage(rawJSON)
	encodedReopen, err := json.Marshal(reopenObject)
	if err != nil {
		t.Fatalf("marshal round %s reopen: %v", roundID, err)
	}
	object["reopen"] = encodedReopen
	encoded, err := json.MarshalIndent(object, "", "  ")
	if err != nil {
		t.Fatalf("marshal round %s: %v", roundID, err)
	}
	if err := os.WriteFile(path, append(encoded, '\n'), 0o644); err != nil {
		t.Fatalf("write round %s: %v", roundID, err)
	}
}

// p149RewriteMarkerFieldRaw replaces one marker.json field with the supplied
// raw JSON token after exact-key validation.
func p149RewriteMarkerFieldRaw(t *testing.T, out, roundID, field, rawJSON string) {
	t.Helper()
	path := filepath.Join(out, "rounds", roundID, "marker.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read marker %s: %v", roundID, err)
	}
	object, ok := p149RawJSONObject(raw)
	if !ok {
		t.Fatalf("marker %s is not a JSON object", roundID)
	}
	if keyProblem := p149ExactKeyProblem(object, p149MarkerKeys, nil); keyProblem != "" {
		t.Fatalf("marker %s keys mismatch: %s", roundID, keyProblem)
	}
	if _, exists := object[field]; !exists {
		t.Fatalf("marker %s has no %s field", roundID, field)
	}
	if !json.Valid([]byte(rawJSON)) {
		t.Fatalf("raw value for marker.%s is not valid JSON: %s", field, rawJSON)
	}
	object[field] = json.RawMessage(rawJSON)
	encoded, err := json.Marshal(object)
	if err != nil {
		t.Fatalf("marshal marker %s: %v", roundID, err)
	}
	if err := os.WriteFile(path, append(encoded, '\n'), 0o644); err != nil {
		t.Fatalf("write marker %s: %v", roundID, err)
	}
}

// p149ResyncRoundMarkerHashRaw updates round.json markerSha256 from the
// current marker.json bytes without decoding the round into a typed struct.
func p149ResyncRoundMarkerHashRaw(t *testing.T, out, roundID string) {
	t.Helper()
	roundDir := filepath.Join(out, "rounds", roundID)
	markerBytes, err := os.ReadFile(filepath.Join(roundDir, "marker.json"))
	if err != nil {
		t.Fatalf("read marker %s: %v", roundID, err)
	}
	roundPath := filepath.Join(roundDir, "round.json")
	raw, err := os.ReadFile(roundPath)
	if err != nil {
		t.Fatalf("read round %s: %v", roundID, err)
	}
	object, ok := p149RawJSONObject(raw)
	if !ok {
		t.Fatalf("round %s is not a JSON object", roundID)
	}
	if keyProblem := p149ExactKeyProblem(object, p149RoundRequiredKeys, p149RoundOptionalKeys); keyProblem != "" {
		t.Fatalf("round %s keys mismatch: %s", roundID, keyProblem)
	}
	encodedHash, err := json.Marshal(p149SHA256Hex(markerBytes))
	if err != nil {
		t.Fatalf("marshal marker hash: %v", err)
	}
	object["markerSha256"] = encodedHash
	encoded, err := json.MarshalIndent(object, "", "  ")
	if err != nil {
		t.Fatalf("marshal round %s: %v", roundID, err)
	}
	if err := os.WriteFile(roundPath, append(encoded, '\n'), 0o644); err != nil {
		t.Fatalf("write round %s: %v", roundID, err)
	}
}

// p149RewritePremiseFieldRaw replaces one premise.json field with the supplied
// raw JSON token after exact-key validation.
func p149RewritePremiseFieldRaw(t *testing.T, out, field, rawJSON string) {
	t.Helper()
	path := filepath.Join(out, "premise.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read premise: %v", err)
	}
	object, ok := p149RawJSONObject(raw)
	if !ok {
		t.Fatalf("premise is not a JSON object")
	}
	if keyProblem := p149ExactKeyProblem(object, p149PremiseKeys, nil); keyProblem != "" {
		t.Fatalf("premise keys mismatch: %s", keyProblem)
	}
	if _, exists := object[field]; !exists {
		t.Fatalf("premise has no %s field", field)
	}
	if !json.Valid([]byte(rawJSON)) {
		t.Fatalf("raw value for premise.%s is not valid JSON: %s", field, rawJSON)
	}
	object[field] = json.RawMessage(rawJSON)
	encoded, err := json.MarshalIndent(object, "", "  ")
	if err != nil {
		t.Fatalf("marshal premise: %v", err)
	}
	if err := os.WriteFile(path, append(encoded, '\n'), 0o644); err != nil {
		t.Fatalf("write premise: %v", err)
	}
}

// p149RenamePlanEntryKey renames one plan entry key while preserving its value.
func p149RenamePlanEntryKey(t *testing.T, out string, index int, oldKey, newKey string) {
	t.Helper()
	path := filepath.Join(out, "matrix", "plan.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read plan: %v", err)
	}
	var entries []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &entries); err != nil {
		t.Fatalf("decode plan: %v", err)
	}
	if index < 0 || index >= len(entries) {
		t.Fatalf("plan index %d out of range", index)
	}
	for entryIndex, entry := range entries {
		if keyProblem := p149ExactKeyProblem(entry, p149PlanEntryKeys, nil); keyProblem != "" {
			t.Fatalf("plan entry %d keys mismatch: %s", entryIndex, keyProblem)
		}
	}
	value, ok := entries[index][oldKey]
	if !ok {
		t.Fatalf("plan entry %d has no %s key", index, oldKey)
	}
	delete(entries[index], oldKey)
	entries[index][newKey] = value
	encoded, err := json.Marshal(entries)
	if err != nil {
		t.Fatalf("marshal plan: %v", err)
	}
	if err := os.WriteFile(path, append(encoded, '\n'), 0o644); err != nil {
		t.Fatalf("write plan: %v", err)
	}
}

func TestP149VerdictStateRules(t *testing.T) {
	// Strict raw JSON validation (M-4): duplicate keys, invalid UTF-8 and
	// trailing data must all be rejected before a map decode can let the last
	// duplicate value win. Nested objects are covered too.
	rawJSONCases := []struct {
		name string
		raw  []byte
		want bool
	}{
		{"valid object", []byte(`{"a":1,"b":{"c":true}}`), true},
		{"valid object trailing newline", []byte("{\"a\":1}\n"), true},
		{"valid object trailing json whitespace", []byte("{\"a\":1} \t\r\n"), true},
		{"valid object with bom", append([]byte{0xEF, 0xBB, 0xBF}, []byte("{\"a\":1}\n")...), true},
		{"duplicate top-level key", []byte(`{"a":1,"a":2}`), false},
		{"duplicate nested key", []byte(`{"outer":{"powerLossCovered":true,"powerLossCovered":false}}`), false},
		{"invalid utf8", []byte{0x7b, 0x22, 0x61, 0x22, 0x3a, 0x22, 0xff, 0x22, 0x7d}, false},
		{"trailing data", []byte(`{"a":1} trailing`), false},
		{"trailing object", []byte(`{"a":1}{"b":2}`), false},
		{"trailing vertical tab", []byte("{\"a\":1}\x0b"), false},
		{"leading vertical tab", []byte("\x0b{\"a\":1}"), false},
		{"trailing json whitespace then vertical tab", []byte("{\"a\":1}\n\x0b"), false},
	}
	for _, tc := range rawJSONCases {
		if _, ok := p149RawJSONObject(tc.raw); ok != tc.want {
			t.Errorf("p149RawJSONObject(%s) = %t, want %t", tc.name, ok, tc.want)
		}
	}

	stages := p149Stages()
	prefixWritten := stages[:4]
	prefixSynced := stages[:5]
	mechFor := func(stage string) []string {
		return p149ExpectedMechanisms(stage)
	}

	traceCases := []struct {
		name  string
		trace []string
		cut   string
		want  bool
	}{
		{"exact created", []string{replaySlotStageCreated}, replaySlotStageCreated, true},
		{"exact header-written", prefixWritten, replaySlotStageHeaderWritten, true},
		{"exact header-synced", prefixSynced, replaySlotStageHeaderSynced, true},
		{"skipped data-synced", []string{replaySlotStageCreated, replaySlotStageWritten, replaySlotStageHeaderWritten}, replaySlotStageHeaderWritten, false},
		{"missing written", []string{replaySlotStageCreated, replaySlotStageDataSynced}, replaySlotStageDataSynced, false},
		{"extra token after cut", []string{replaySlotStageCreated, replaySlotStageWritten}, replaySlotStageCreated, false},
		{"wrong order", []string{replaySlotStageWritten, replaySlotStageCreated}, replaySlotStageCreated, false},
	}
	for _, tc := range traceCases {
		if got := p149TraceBindingOK(tc.trace, tc.cut); got != tc.want {
			t.Errorf("p149TraceBindingOK(%s) = %t, want %t", tc.name, got, tc.want)
		}
	}

	counterexampleCases := []struct {
		name       string
		stage      string
		trace      []string
		mechanisms []string
		markerOK   bool
		state      string
		want       bool
	}{
		{"header-written absent complete trace", replaySlotStageHeaderWritten, prefixWritten, mechFor(replaySlotStageHeaderWritten), true, p149StateAbsent, true},
		{"header-synced absent complete trace", replaySlotStageHeaderSynced, prefixSynced, mechFor(replaySlotStageHeaderSynced), true, p149StateAbsent, true},
		{"header-synced dispatched not counterexample", replaySlotStageHeaderSynced, prefixSynced, mechFor(replaySlotStageHeaderSynced), true, p149StateDispatchedUnknown, false},
		{"header-synced corruption fail-closed", replaySlotStageHeaderSynced, prefixSynced, mechFor(replaySlotStageHeaderSynced), true, p149StateCorruption, false},
		{"header-synced shortened trace", replaySlotStageHeaderSynced, prefixWritten, mechFor(replaySlotStageHeaderSynced), true, p149StateAbsent, false},
		{"header-written missing data-synced trace", replaySlotStageHeaderWritten, []string{replaySlotStageCreated, replaySlotStageWritten, replaySlotStageHeaderWritten}, mechFor(replaySlotStageHeaderWritten), true, p149StateAbsent, false},
		{"non header stage absent", replaySlotStageDataSynced, stages[:3], mechFor(replaySlotStageDataSynced), true, p149StateAbsent, false},
		{"marker missing", replaySlotStageHeaderSynced, prefixSynced, mechFor(replaySlotStageHeaderSynced), false, p149StateAbsent, false},
		{"header-synced missing flush-2 mechanism", replaySlotStageHeaderSynced, prefixSynced, []string{p149MechSlotCreate, p149MechFlush1, p149MechHeaderWrite}, true, p149StateAbsent, false},
		{"header-synced missing slot-create mechanism", replaySlotStageHeaderSynced, prefixSynced, []string{p149MechFlush1, p149MechHeaderWrite, p149MechFlush2}, true, p149StateAbsent, false},
	}
	for _, tc := range counterexampleCases {
		if got := p149AttributableCounterexample(tc.stage, tc.trace, tc.mechanisms, tc.markerOK, tc.state); got != tc.want {
			t.Errorf("p149AttributableCounterexample(%s) = %t, want %t", tc.name, got, tc.want)
		}
	}

	classCases := []struct {
		name              string
		structurallyValid bool
		counterexamples   int
		requirementA      bool
		requirementB      bool
		requirementC      bool
		want              string
	}{
		{"counterexample wins over A/B/C", true, 1, false, false, false, "disproven"},
		{"counterexample on invalid structure", false, 1, false, false, false, "unresolved"},
		{"counterexample cannot mask proven flags", true, 1, true, true, true, "disproven"},
		{"all requirements proven", true, 0, true, true, true, "proven"},
		{"missing requirement unresolves", true, 0, true, true, false, "unresolved"},
		{"invalid structure cannot be proven", false, 0, true, true, true, "unresolved"},
	}
	for _, tc := range classCases {
		got := p149ClassVerdict(tc.structurallyValid, tc.counterexamples, tc.requirementA, tc.requirementB, tc.requirementC)
		if got != tc.want {
			t.Errorf("p149ClassVerdict(%s) = %s, want %s", tc.name, got, tc.want)
		}
	}

	cleanGlobal := p149GlobalChecks{TotalRounds: p149TotalRounds, JournalBindings: p149TotalRounds, PremiseSatisfied: true}
	bothValid := map[string]bool{p149ClassLaunchIdentity: true, p149ClassTerminalClosure: true}
	disprovenVerdicts := map[string]string{p149ClassLaunchIdentity: "disproven", p149ClassTerminalClosure: "proven"}
	provenVerdicts := map[string]string{p149ClassLaunchIdentity: "proven", p149ClassTerminalClosure: "proven"}
	if got := p149TopVerdict(disprovenVerdicts, bothValid, map[string]int{p149ClassLaunchIdentity: 1}, true, cleanGlobal); got != "disproven" {
		t.Errorf("p149TopVerdict(structurally valid counterexample) = %s, want disproven", got)
	}
	if got := p149TopVerdict(disprovenVerdicts, map[string]bool{p149ClassLaunchIdentity: false, p149ClassTerminalClosure: true}, map[string]int{p149ClassLaunchIdentity: 1}, true, cleanGlobal); got != "unresolved" {
		t.Errorf("p149TopVerdict(structurally invalid counterexample) = %s, want unresolved", got)
	}
	if got := p149TopVerdict(provenVerdicts, bothValid, map[string]int{}, true, cleanGlobal); got != "proven" {
		t.Errorf("p149TopVerdict(both proven) = %s, want proven", got)
	}
	if got := p149TopVerdict(provenVerdicts, map[string]bool{p149ClassLaunchIdentity: false, p149ClassTerminalClosure: true}, map[string]int{}, true, cleanGlobal); got != "unresolved" {
		t.Errorf("p149TopVerdict(structurally invalid proven) = %s, want unresolved", got)
	}
	if got := p149TopVerdict(provenVerdicts, bothValid, map[string]int{}, false, cleanGlobal); got != "unresolved" {
		t.Errorf("p149TopVerdict(gate false) = %s, want unresolved", got)
	}
	dirtyGlobal := cleanGlobal
	dirtyGlobal.Corruption = 1
	if got := p149TopVerdict(provenVerdicts, bothValid, map[string]int{}, true, dirtyGlobal); got != "unresolved" {
		t.Errorf("p149TopVerdict(corruption) = %s, want unresolved", got)
	}
	if got := p149TopVerdict(disprovenVerdicts, bothValid, map[string]int{p149ClassLaunchIdentity: 1}, true, dirtyGlobal); got != "unresolved" {
		t.Errorf("p149TopVerdict(corruption overrides counterexample) = %s, want unresolved", got)
	}

	// Fixture-backed state tests: every case starts from a clean proven matrix
	// and mutates one structural or evidence property.
	payloads := p149ClassPayloads(t)
	if bytes.Equal(payloads[p149ClassLaunchIdentity], payloads[p149ClassTerminalClosure]) {
		t.Fatal("launch-identity and terminal-closure class payloads must differ")
	}
	newFixture := func(t *testing.T, name string) string {
		t.Helper()
		dir := filepath.Join(t.TempDir(), name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("create fixture dir: %v", err)
		}
		p149BuildStateFixture(t, dir, payloads)
		return dir
	}

	baseDir := newFixture(t, "base")
	baseVerdict, baseReconcile, _, _, baseJournalLines, baseProblems := p149RecomputeVerdict(baseDir, payloads)
	if len(baseProblems) != 0 {
		t.Fatalf("clean fixture problems: %v", baseProblems)
	}
	if baseVerdict.Verdict != "proven" || baseReconcile.Total != p149TotalRounds || baseJournalLines != p149TotalRounds {
		t.Fatalf("clean fixture verdict=%s total=%d journal=%d, want proven/50/50", baseVerdict.Verdict, baseReconcile.Total, baseJournalLines)
	}
	for _, class := range p149Classes() {
		vc := baseVerdict.Classes[class]
		if vc.RoundsPlanned != p149ClassRounds || vc.RoundsObserved != p149ClassRounds || !vc.RequirementA || !vc.RequirementB || !vc.RequirementC ||
			vc.NegativeControlsPassed != 10 || vc.NegativeControlsTotal != 10 || vc.PositiveControlsPassed != 5 || vc.PositiveControlsTotal != 5 ||
			vc.MechanismHeaderWritten != 5 || vc.MechanismHeaderSynced != 5 || vc.Verdict != "proven" {
			t.Fatalf("clean fixture class %s = %+v, want full proven counts", class, vc)
		}
		states := baseReconcile.Classes[class].States
		if baseReconcile.Classes[class].Rounds != p149ClassRounds || states[p149StateAbsent] != 15 || states[p149StateDispatchedUnknown] != 10 || states[p149StateCorruption] != 0 {
			t.Fatalf("clean fixture reconcile %s = %+v", class, baseReconcile.Classes[class])
		}
	}
	if !baseVerdict.GlobalChecks.PremiseSatisfied || !baseVerdict.DiscriminationGate || baseVerdict.GlobalChecks.Corruption != 0 || baseVerdict.GlobalChecks.Orphans != 0 {
		t.Fatalf("clean fixture global checks = %+v gate=%t", baseVerdict.GlobalChecks, baseVerdict.DiscriminationGate)
	}

	// R2-2: the actual on-disk matrix/plan.json is part of the structural
	// gate. Missing or mismatched plans can never produce proven.
	dir := newFixture(t, "missing-plan")
	if err := os.Remove(filepath.Join(dir, "matrix", "plan.json")); err != nil {
		t.Fatalf("remove fixture plan: %v", err)
	}
	verdict, _, _, _, _, _ := p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("missing plan verdict = %s (%s/%s), want unresolved/unresolved/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}

	dir = newFixture(t, "wrong-plan")
	planPath := filepath.Join(dir, "matrix", "plan.json")
	planRaw, err := os.ReadFile(planPath)
	if err != nil {
		t.Fatalf("read fixture plan: %v", err)
	}
	diskPlan := p149ReadPlanEntriesStrict(t, planRaw)
	diskPlan[0].RoundID = "launch-identity-slot-created-99"
	if err := p149WriteJSONFile(planPath, diskPlan); err != nil {
		t.Fatalf("write wrong plan: %v", err)
	}
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("wrong plan verdict = %s (%s/%s), want unresolved/unresolved/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}

	// A JSON null round.json is not observed and is structurally invalid; it
	// must not be counted in the totals.
	var reconcile p149ReconcileFile
	dir = newFixture(t, "null-round")
	if err := os.WriteFile(filepath.Join(dir, "rounds", "terminal-closure-slot-created-1", "round.json"), []byte("null\n"), 0o644); err != nil {
		t.Fatalf("write null round.json: %v", err)
	}
	verdict, reconcile, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "proven" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("null round verdict = %s (%s/%s), want unresolved/proven/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}
	if verdict.GlobalChecks.TotalRounds != 49 || verdict.GlobalChecks.JournalBindings != 49 || reconcile.Total != 49 {
		t.Errorf("null round totals = %d/%d reconcile=%d, want 49/49/49", verdict.GlobalChecks.TotalRounds, verdict.GlobalChecks.JournalBindings, reconcile.Total)
	}
	if reconcile.Classes[p149ClassLaunchIdentity].Rounds != 25 || reconcile.Classes[p149ClassTerminalClosure].Rounds != 24 {
		t.Errorf("null round reconcile rounds = li:%d tc:%d, want 25/24", reconcile.Classes[p149ClassLaunchIdentity].Rounds, reconcile.Classes[p149ClassTerminalClosure].Rounds)
	}

	// Plan keys are matched exactly and case-sensitively. Renaming roundId to
	// ROUNDID (same value) must fail the structural plan gate.
	dir = newFixture(t, "plan-key-case-mismatch")
	p149RenamePlanEntryKey(t, dir, 0, "roundId", "ROUNDID")
	verdict, _, _, _, _, keyProblems := p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("plan key case mismatch verdict = %s (%s/%s), want unresolved/unresolved/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}
	foundPlanKeyProblem := false
	for _, problem := range keyProblems {
		if strings.Contains(problem, "matrix/plan.json entry 0 keys mismatch: missing [roundId], unexpected [ROUNDID]") {
			foundPlanKeyProblem = true
		}
	}
	if !foundPlanKeyProblem {
		t.Errorf("plan key case mismatch problems = %v, want explicit key mismatch diagnostic", keyProblems)
	}

	// A round whose root is a JSON object is still observed even when one
	// field has the wrong type; the type error is structural, not a skip.
	dir = newFixture(t, "round-field-type-error")
	p149RewriteRoundFieldAsString(t, dir, "terminal-closure-slot-created-1", "pid")
	p149ResyncStateJournal(t, dir)
	verdict, reconcile, _, _, _, typeProblems := p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "proven" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("round field type error verdict = %s (%s/%s), want unresolved/proven/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}
	if verdict.GlobalChecks.TotalRounds != 50 || verdict.Classes[p149ClassTerminalClosure].RoundsObserved != 25 || reconcile.Total != 50 || reconcile.Classes[p149ClassTerminalClosure].Rounds != 25 {
		t.Errorf("round field type error observed counts = total:%d tc:%d reconcile:%d/%d, want 50/25/50/25", verdict.GlobalChecks.TotalRounds, verdict.Classes[p149ClassTerminalClosure].RoundsObserved, reconcile.Total, reconcile.Classes[p149ClassTerminalClosure].Rounds)
	}
	if verdict.GlobalChecks.Corruption != 0 {
		t.Errorf("round field type error corruption = %d, want 0", verdict.GlobalChecks.Corruption)
	}
	foundTypeProblem := false
	for _, problem := range typeProblems {
		if strings.Contains(problem, "round terminal-closure-slot-created-1: round.json field/type validation failed") {
			foundTypeProblem = true
		}
	}
	if !foundTypeProblem {
		t.Errorf("round field type error problems = %v, want explicit field/type diagnostic", typeProblems)
	}

	// Parity: terminal-closure pid type error plus a valid launch-identity
	// attributable counterexample keeps both classes observed (50 total) and
	// yields disproven.
	dir = newFixture(t, "round-field-type-error-plus-li-counterexample")
	p149RewriteStateSlot(t, dir, "launch-identity-slot-header-synced-1", p149SlotHeaderBytes(0, nil), func(round *p149RoundRecord) {
		round.Reopen.State = p149StateAbsent
		round.Reopen.Found = false
		round.Reopen.DecodeOk = false
		round.Reopen.Corruption = false
	})
	p149RewriteRoundFieldAsString(t, dir, "terminal-closure-slot-created-1", "pid")
	p149ResyncStateJournal(t, dir)
	verdict, reconcile, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "disproven" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "disproven" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("round field type error + li counterexample verdict = %s (%s/%s), want disproven/disproven/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}
	if verdict.GlobalChecks.TotalRounds != 50 || verdict.GlobalChecks.Corruption != 0 || reconcile.Total != 50 {
		t.Errorf("round field type error + li counterexample counts = total:%d corruption:%d reconcile:%d, want 50/0/50", verdict.GlobalChecks.TotalRounds, verdict.GlobalChecks.Corruption, reconcile.Total)
	}

	// Fail-closed: terminal-closure pid type error plus a corrupt slot.bin is
	// unresolved with corruption counted, and raw corruption overrides the
	// launch-identity attributable counterexample.
	dir = newFixture(t, "round-field-type-error-plus-slot-corruption")
	p149RewriteStateSlot(t, dir, "launch-identity-slot-header-synced-1", p149SlotHeaderBytes(0, nil), func(round *p149RoundRecord) {
		round.Reopen.State = p149StateAbsent
		round.Reopen.Found = false
		round.Reopen.DecodeOk = false
		round.Reopen.Corruption = false
	})
	corruptBaseSlot, corruptReadErr := os.ReadFile(filepath.Join(dir, "rounds", "terminal-closure-slot-created-1", "slot.bin"))
	if corruptReadErr != nil {
		t.Fatalf("read type-error corruption fixture slot: %v", corruptReadErr)
	}
	corruptSlot := append([]byte{}, corruptBaseSlot...)
	corruptSlot[0] = 0x58
	p149RewriteStateSlot(t, dir, "terminal-closure-slot-created-1", corruptSlot, func(round *p149RoundRecord) {
		round.Reopen.State = p149StateCorruption
		round.Reopen.Found = false
		round.Reopen.DecodeOk = false
		round.Reopen.Corruption = true
	})
	p149RewriteRoundFieldAsString(t, dir, "terminal-closure-slot-created-1", "pid")
	p149ResyncStateJournal(t, dir)
	verdict, reconcile, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("round field type error + slot corruption verdict = %s (%s/%s), want unresolved/unresolved/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}
	if verdict.GlobalChecks.Corruption != 1 || verdict.GlobalChecks.TotalRounds != 50 || reconcile.Total != 50 {
		t.Errorf("round field type error + slot corruption counts = corruption:%d total:%d reconcile:%d, want 1/50/50", verdict.GlobalChecks.Corruption, verdict.GlobalChecks.TotalRounds, reconcile.Total)
	}

	// Required evidence field types are validated strictly on both Go and PS.
	// JSON null must never decode to a zero value that satisfies an expected
	// value.
	r41Cases := []struct {
		name        string
		mutate      func(t *testing.T, dir string)
		wantProblem string
		premiseOnly bool
	}{
		{
			name: "round-headerpayloadlen-null",
			mutate: func(t *testing.T, dir string) {
				p149RewriteRoundFieldRaw(t, dir, "terminal-closure-slot-created-1", "headerPayloadLen", "null")
				p149ResyncStateJournal(t, dir)
			},
			wantProblem: "headerPayloadLen must not be JSON null",
		},
		{
			name: "round-recordedat-nonstring",
			mutate: func(t *testing.T, dir string) {
				p149RewriteRoundFieldRaw(t, dir, "terminal-closure-slot-created-1", "recordedAt", "1700000000")
				p149ResyncStateJournal(t, dir)
			},
			wantProblem: "recordedAt must be a JSON string",
		},
		{
			name: "round-recordedat-null",
			mutate: func(t *testing.T, dir string) {
				p149RewriteRoundFieldRaw(t, dir, "terminal-closure-slot-created-1", "recordedAt", "null")
				p149ResyncStateJournal(t, dir)
			},
			wantProblem: "recordedAt must not be JSON null",
		},
		{
			name: "round-slotsize-string",
			mutate: func(t *testing.T, dir string) {
				p149RewriteRoundFieldRaw(t, dir, "terminal-closure-slot-created-1", "slotSize", "\"16\"")
				p149ResyncStateJournal(t, dir)
			},
			wantProblem: "slotSize must be a JSON integer",
		},
		{
			name: "round-error-null",
			mutate: func(t *testing.T, dir string) {
				p149RewriteRoundFieldRaw(t, dir, "terminal-closure-slot-created-1", "error", "null")
				p149ResyncStateJournal(t, dir)
			},
			wantProblem: "error must be a JSON string when present",
		},
		{
			name: "round-reopen-found-null",
			mutate: func(t *testing.T, dir string) {
				p149RewriteRoundReopenFieldRaw(t, dir, "terminal-closure-slot-created-1", "found", "null")
				p149ResyncStateJournal(t, dir)
			},
			wantProblem: "reopen.found must not be JSON null",
		},
		{
			name: "round-reopen-sixslot-null",
			mutate: func(t *testing.T, dir string) {
				p149RewriteRoundReopenFieldRaw(t, dir, "terminal-closure-slot-created-1", "sixSlotPrebuildComplete", "null")
				p149ResyncStateJournal(t, dir)
			},
			wantProblem: "reopen.sixSlotPrebuildComplete must not be JSON null",
		},
		{
			name: "round-reopen-prerequisite-present-null",
			mutate: func(t *testing.T, dir string) {
				p149RewriteRoundReopenFieldRaw(t, dir, "terminal-closure-slot-created-1", "prerequisiteIntentPresent", "null")
				p149ResyncStateJournal(t, dir)
			},
			wantProblem: "reopen.prerequisiteIntentPresent must not be JSON null",
		},
		{
			name: "round-reopen-prerequisite-hash-null",
			mutate: func(t *testing.T, dir string) {
				p149RewriteRoundReopenFieldRaw(t, dir, "terminal-closure-slot-created-1", "prerequisiteIntentRecordHash", "null")
				p149ResyncStateJournal(t, dir)
			},
			wantProblem: "reopen.prerequisiteIntentRecordHash must not be JSON null",
		},
		{
			name: "marker-cutat-number",
			mutate: func(t *testing.T, dir string) {
				p149RewriteMarkerFieldRaw(t, dir, "terminal-closure-slot-created-1", "cutAt", "1700000000")
				p149ResyncRoundMarkerHashRaw(t, dir, "terminal-closure-slot-created-1")
				p149ResyncStateJournal(t, dir)
			},
			wantProblem: "marker.json field/type validation failed",
		},
		{
			name: "premise-powerloss-null",
			mutate: func(t *testing.T, dir string) {
				p149RewritePremiseFieldRaw(t, dir, "powerLossCovered", "null")
			},
			wantProblem: "premise.json field/type validation failed: powerLossCovered must not be JSON null",
			premiseOnly: true,
		},
		{
			name: "premise-prebuildshape-nonstring",
			mutate: func(t *testing.T, dir string) {
				p149RewritePremiseFieldRaw(t, dir, "prebuildShape", "1700000000")
			},
			wantProblem: "premise.json field/type validation failed: prebuildShape must be a JSON string",
			premiseOnly: true,
		},
	}
	for _, tc := range r41Cases {
		dir = newFixture(t, tc.name)
		tc.mutate(t, dir)
		verdict, reconcile, _, _, _, fieldProblems := p149RecomputeVerdict(dir, payloads)
		if tc.premiseOnly {
			if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
				t.Errorf("%s verdict = %s (%s/%s), want unresolved/unresolved/unresolved", tc.name, verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
			}
			if verdict.GlobalChecks.PremiseSatisfied {
				t.Errorf("%s premiseSatisfied = true, want false", tc.name)
			}
		} else {
			if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "proven" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
				t.Errorf("%s verdict = %s (%s/%s), want unresolved/proven/unresolved", tc.name, verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
			}
			if verdict.GlobalChecks.TotalRounds != p149TotalRounds || reconcile.Total != p149TotalRounds {
				t.Errorf("%s totals = %d/%d, want %d/%d", tc.name, verdict.GlobalChecks.TotalRounds, reconcile.Total, p149TotalRounds, p149TotalRounds)
			}
			if verdict.GlobalChecks.Corruption != 0 {
				t.Errorf("%s corruption = %d, want 0", tc.name, verdict.GlobalChecks.Corruption)
			}
		}
		found := false
		for _, problem := range fieldProblems {
			if strings.Contains(problem, tc.wantProblem) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s problems = %v, want %q", tc.name, fieldProblems, tc.wantProblem)
		}
	}

	// A natural self-exit (killed=false) with an error diagnostic is
	// structurally invalid and can never be counted as a valid injection.
	dir = newFixture(t, "not-killed")
	notKilledSlot, err := os.ReadFile(filepath.Join(dir, "rounds", "terminal-closure-slot-created-1", "slot.bin"))
	if err != nil {
		t.Fatalf("read not-killed fixture slot: %v", err)
	}
	p149RewriteStateSlot(t, dir, "terminal-closure-slot-created-1", notKilledSlot, func(round *p149RoundRecord) {
		round.Killed = false
		round.ExitCode = 3
		round.Error = "helper self-exit bound reached"
	})
	p149ResyncStateJournal(t, dir)
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "proven" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("not-killed round verdict = %s (%s/%s), want unresolved/proven/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}

	// Broken journal prev hash chain: structural failure must never be proven.
	dir = newFixture(t, "journal-chain-break")
	journalPath := filepath.Join(dir, "journal.jsonl")
	journalRaw, err := os.ReadFile(journalPath)
	if err != nil {
		t.Fatalf("read fixture journal: %v", err)
	}
	journalLines := bytes.Split(bytes.TrimRight(journalRaw, "\n"), []byte("\n"))
	brokenLine := p149ReadJournalLineStrict(t, journalLines[20])
	brokenLine.Prev = p149FlipFirstHexChar(brokenLine.Prev)
	brokenBytes, err := json.Marshal(brokenLine)
	if err != nil {
		t.Fatalf("marshal broken journal line: %v", err)
	}
	journalLines[20] = brokenBytes
	if err := os.WriteFile(journalPath, append(bytes.Join(journalLines, []byte("\n")), '\n'), 0o644); err != nil {
		t.Fatalf("write broken journal: %v", err)
	}
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("broken journal chain verdict = %s (%s/%s), want unresolved/unresolved/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}

	// Missing round.json: the missing class loses its observed round; the clean
	// class stays proven; the top verdict is unresolved.
	dir = newFixture(t, "missing-round")
	if err := os.Remove(filepath.Join(dir, "rounds", "terminal-closure-slot-created-1", "round.json")); err != nil {
		t.Fatalf("remove fixture round.json: %v", err)
	}
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "proven" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("missing round.json verdict = %s (%s/%s), want unresolved/proven/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}
	if verdict.GlobalChecks.TotalRounds != 49 || verdict.GlobalChecks.JournalBindings != 49 {
		t.Errorf("missing round.json total/journal = %d/%d, want 49/49", verdict.GlobalChecks.TotalRounds, verdict.GlobalChecks.JournalBindings)
	}

	// Extra round directory: inventory is a closed set.
	dir = newFixture(t, "extra-round")
	if err := os.MkdirAll(filepath.Join(dir, "rounds", "extra-round-1"), 0o755); err != nil {
		t.Fatalf("create extra round dir: %v", err)
	}
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("extra round dir verdict = %s (%s/%s), want unresolved/unresolved/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}

	// Corruption: raw slot classification fails closed and increments
	// corruption; it is never an attributable counterexample.
	dir = newFixture(t, "corruption")
	slotRaw, err := os.ReadFile(filepath.Join(dir, "rounds", "terminal-closure-slot-data-synced-1", "slot.bin"))
	if err != nil {
		t.Fatalf("read fixture corruption slot: %v", err)
	}
	badSlot := append([]byte{}, slotRaw...)
	badSlot[0] = 0x58
	p149RewriteStateSlot(t, dir, "terminal-closure-slot-data-synced-1", badSlot, func(round *p149RoundRecord) {
		round.Reopen.State = p149StateCorruption
		round.Reopen.Found = false
		round.Reopen.DecodeOk = false
		round.Reopen.Corruption = true
	})
	p149ResyncStateJournal(t, dir)
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.GlobalChecks.Corruption != 1 {
		t.Errorf("corruption verdict = %s corruption=%d, want unresolved/1", verdict.Verdict, verdict.GlobalChecks.Corruption)
	}
	if verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("corruption class verdicts = %s/%s, want unresolved/unresolved", verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}

	// Disproven attributable counterexample: header-synced trace+mechanisms
	// complete, but the slot stayed absent (16-byte empty shape).
	dir = newFixture(t, "counterexample")
	p149RewriteStateSlot(t, dir, "launch-identity-slot-header-synced-1", p149SlotHeaderBytes(0, nil), func(round *p149RoundRecord) {
		round.Reopen.State = p149StateAbsent
		round.Reopen.Found = false
		round.Reopen.DecodeOk = false
		round.Reopen.Corruption = false
	})
	p149ResyncStateJournal(t, dir)
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "disproven" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "disproven" || verdict.Classes[p149ClassTerminalClosure].Verdict != "proven" || verdict.DiscriminationGate {
		t.Errorf("counterexample verdict = %s (%s/%s gate=%t), want disproven/disproven/proven gate=false", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict, verdict.DiscriminationGate)
	}

	// Gate failure: a negative-control stage observed committed (outside the
	// allowed absent set) breaks the discrimination gate.
	dir = newFixture(t, "gate-failure")
	payload := payloads[p149ClassTerminalClosure]
	p149RewriteStateSlot(t, dir, "terminal-closure-slot-written-1", p149SlotHeaderBytes(uint64(len(payload)), payload), func(round *p149RoundRecord) {
		round.Reopen.State = p149StateDispatchedUnknown
		round.Reopen.Found = true
		round.Reopen.DecodeOk = true
		round.Reopen.Corruption = false
	})
	p149ResyncStateJournal(t, dir)
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.DiscriminationGate || verdict.Classes[p149ClassLaunchIdentity].Verdict != "proven" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("gate failure verdict = %s (gate=%t %s/%s), want unresolved/gate=false/proven/unresolved", verdict.Verdict, verdict.DiscriminationGate, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}

	// A missing terminal-closure round plus a launch-identity counterexample is
	// disproven (the missing round is structural for only that class).
	dir = newFixture(t, "missing-tc-round-with-li-counterexample")
	p149RewriteStateSlot(t, dir, "launch-identity-slot-header-synced-1", p149SlotHeaderBytes(0, nil), func(round *p149RoundRecord) {
		round.Reopen.State = p149StateAbsent
		round.Reopen.Found = false
		round.Reopen.DecodeOk = false
		round.Reopen.Corruption = false
	})
	p149ResyncStateJournal(t, dir)
	if err := os.Remove(filepath.Join(dir, "rounds", "terminal-closure-slot-created-1", "round.json")); err != nil {
		t.Fatalf("remove fixture tc round.json: %v", err)
	}
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "disproven" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "disproven" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("missing tc round + li counterexample verdict = %s (%s/%s), want disproven/disproven/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}

	// A null terminal-closure round plus a structurally valid launch-identity
	// counterexample is disproven; totals match the skipped-round accounting.
	dir = newFixture(t, "null-tc-round-with-li-counterexample")
	p149RewriteStateSlot(t, dir, "launch-identity-slot-header-synced-1", p149SlotHeaderBytes(0, nil), func(round *p149RoundRecord) {
		round.Reopen.State = p149StateAbsent
		round.Reopen.Found = false
		round.Reopen.DecodeOk = false
		round.Reopen.Corruption = false
	})
	p149ResyncStateJournal(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "rounds", "terminal-closure-slot-created-1", "round.json"), []byte("null\n"), 0o644); err != nil {
		t.Fatalf("write null tc round.json: %v", err)
	}
	verdict, reconcile, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "disproven" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "disproven" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("null tc round + li counterexample verdict = %s (%s/%s), want disproven/disproven/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}
	if verdict.GlobalChecks.TotalRounds != 49 || verdict.GlobalChecks.JournalBindings != 49 || reconcile.Total != 49 {
		t.Errorf("null tc round + li counterexample totals = %d/%d reconcile=%d, want 49/49/49", verdict.GlobalChecks.TotalRounds, verdict.GlobalChecks.JournalBindings, reconcile.Total)
	}

	// Structural failure (wrong on-disk plan) blocks disproven even when a
	// counterexample is present.
	dir = newFixture(t, "wrong-plan-with-li-counterexample")
	p149RewriteStateSlot(t, dir, "launch-identity-slot-header-synced-1", p149SlotHeaderBytes(0, nil), func(round *p149RoundRecord) {
		round.Reopen.State = p149StateAbsent
		round.Reopen.Found = false
		round.Reopen.DecodeOk = false
		round.Reopen.Corruption = false
	})
	p149ResyncStateJournal(t, dir)
	planPath = filepath.Join(dir, "matrix", "plan.json")
	planRaw, err = os.ReadFile(planPath)
	if err != nil {
		t.Fatalf("read wrong-plan counterexample plan: %v", err)
	}
	diskPlan = p149ReadPlanEntriesStrict(t, planRaw)
	diskPlan[0].RoundID = "launch-identity-slot-created-99"
	if err := p149WriteJSONFile(planPath, diskPlan); err != nil {
		t.Fatalf("write wrong-plan counterexample plan: %v", err)
	}
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("wrong plan + li counterexample verdict = %s (%s/%s), want unresolved/unresolved/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}

	// ------------------------------------------------------------------
	// P149-specific premise, fixture, binding and orphan rules.
	// ------------------------------------------------------------------

	// Premise tamper: powerLossCovered=true never satisfies the premise.
	dir = newFixture(t, "premise-powerloss-true")
	p149RewritePremiseFieldRaw(t, dir, "powerLossCovered", "true")
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.GlobalChecks.PremiseSatisfied || verdict.GlobalChecks.Corruption != 0 ||
		verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("premise powerLossCovered=true verdict = %s premise=%t corruption=%d, want unresolved/false/0", verdict.Verdict, verdict.GlobalChecks.PremiseSatisfied, verdict.GlobalChecks.Corruption)
	}

	// Strict raw JSON (M-4): a duplicate powerLossCovered key with the
	// violating value first and the satisfying value last must fail closed;
	// a last-value-wins parser would mask the tampering.
	dir = newFixture(t, "premise-duplicate-powerloss-key")
	premisePath := filepath.Join(dir, "premise.json")
	premiseRaw, readPremiseErr := os.ReadFile(premisePath)
	if readPremiseErr != nil {
		t.Fatalf("read duplicate premise fixture: %v", readPremiseErr)
	}
	doubled := bytes.Replace(premiseRaw, []byte(`"powerLossCovered": false`), []byte("\"powerLossCovered\": true,\n  \"powerLossCovered\": false"), 1)
	if bytes.Equal(doubled, premiseRaw) {
		t.Fatal("duplicate premise fixture replacement did not match")
	}
	if err := os.WriteFile(premisePath, doubled, 0o644); err != nil {
		t.Fatalf("write duplicate premise fixture: %v", err)
	}
	verdict, _, _, _, _, duplicateProblems := p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.GlobalChecks.PremiseSatisfied {
		t.Errorf("duplicate premise key verdict = %s premise=%t, want unresolved/false", verdict.Verdict, verdict.GlobalChecks.PremiseSatisfied)
	}
	foundDuplicateProblem := false
	for _, problem := range duplicateProblems {
		if strings.Contains(problem, "premise.json is not strict JSON") && strings.Contains(strings.ToLower(problem), "duplicate") {
			foundDuplicateProblem = true
		}
	}
	if !foundDuplicateProblem {
		t.Errorf("duplicate premise key problems = %v, want strict JSON duplicate key diagnostic", duplicateProblems)
	}

	// Strict raw JSON on metadata: a duplicate round.json key (violating value
	// first, satisfying value last) must fail the round instead of letting the
	// last value win.
	dir = newFixture(t, "round-duplicate-key")
	duplicateRoundPath := filepath.Join(dir, "rounds", "launch-identity-slot-created-1", "round.json")
	duplicateRoundRaw, duplicateRoundErr := os.ReadFile(duplicateRoundPath)
	if duplicateRoundErr != nil {
		t.Fatalf("read duplicate round fixture: %v", duplicateRoundErr)
	}
	duplicateRoundText := bytes.Replace(duplicateRoundRaw, []byte(`"killed": true`), []byte("\"killed\": false,\n  \"killed\": true"), 1)
	if bytes.Equal(duplicateRoundText, duplicateRoundRaw) {
		t.Fatal("duplicate round fixture replacement did not match")
	}
	if err := os.WriteFile(duplicateRoundPath, duplicateRoundText, 0o644); err != nil {
		t.Fatalf("write duplicate round fixture: %v", err)
	}
	verdict, _, _, _, _, duplicateRoundProblems := p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "proven" {
		t.Errorf("duplicate round key verdict = %s (%s/%s), want unresolved/unresolved/proven", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}
	foundDuplicateRound := false
	for _, problem := range duplicateRoundProblems {
		if strings.Contains(problem, "round launch-identity-slot-created-1: round.json missing or invalid") {
			foundDuplicateRound = true
		}
	}
	if !foundDuplicateRound {
		t.Errorf("duplicate round key problems = %v, want round.json invalid diagnostic", duplicateRoundProblems)
	}

	// Strict raw JSON (fix4 Medium): trailing non-JSON whitespace (0x0B) must
	// be rejected exactly like other strict JSON violations. Only the declared
	// UTF-8 BOM may be stripped; evidence.Canonicalize must see the 0x0B byte.
	dir = newFixture(t, "premise-trailing-vertical-tab")
	vtPremisePath := filepath.Join(dir, "premise.json")
	vtPremiseRaw, vtPremiseErr := os.ReadFile(vtPremisePath)
	if vtPremiseErr != nil {
		t.Fatalf("read vertical-tab premise fixture: %v", vtPremiseErr)
	}
	vtPremiseBytes := append(append([]byte{}, vtPremiseRaw...), 0x0B)
	if err := os.WriteFile(vtPremisePath, vtPremiseBytes, 0o644); err != nil {
		t.Fatalf("write vertical-tab premise fixture: %v", err)
	}
	verdict, _, _, _, _, vtPremiseProblems := p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.GlobalChecks.PremiseSatisfied {
		t.Errorf("trailing vertical tab premise verdict = %s premise=%t, want unresolved/false", verdict.Verdict, verdict.GlobalChecks.PremiseSatisfied)
	}
	foundVerticalTabProblem := false
	for _, problem := range vtPremiseProblems {
		if strings.Contains(problem, "premise.json is not strict JSON") {
			foundVerticalTabProblem = true
		}
	}
	if !foundVerticalTabProblem {
		t.Errorf("trailing vertical tab premise problems = %v, want strict JSON diagnostic", vtPremiseProblems)
	}
	if verdict.GlobalChecks.Corruption != 0 {
		t.Errorf("trailing vertical tab premise corruption = %d, want 0", verdict.GlobalChecks.Corruption)
	}

	// The same non-JSON trailing whitespace on round.json must fail strict raw
	// JSON validation: the round is rejected like any other invalid round.
	dir = newFixture(t, "round-trailing-vertical-tab")
	vtRoundPath := filepath.Join(dir, "rounds", "launch-identity-slot-created-1", "round.json")
	vtRoundRaw, vtRoundErr := os.ReadFile(vtRoundPath)
	if vtRoundErr != nil {
		t.Fatalf("read vertical-tab round fixture: %v", vtRoundErr)
	}
	vtRoundBytes := append(append([]byte{}, vtRoundRaw...), 0x0B)
	if err := os.WriteFile(vtRoundPath, vtRoundBytes, 0o644); err != nil {
		t.Fatalf("write vertical-tab round fixture: %v", err)
	}
	verdict, _, _, _, _, vtRoundProblems := p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "proven" {
		t.Errorf("trailing vertical tab round verdict = %s (%s/%s), want unresolved/unresolved/proven", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}
	foundVerticalTabRound := false
	for _, problem := range vtRoundProblems {
		if strings.Contains(problem, "round launch-identity-slot-created-1: round.json missing or invalid") {
			foundVerticalTabRound = true
		}
	}
	if !foundVerticalTabRound {
		t.Errorf("trailing vertical tab round problems = %v, want round.json invalid diagnostic", vtRoundProblems)
	}
	if verdict.GlobalChecks.Corruption != 0 {
		t.Errorf("trailing vertical tab round corruption = %d, want 0", verdict.GlobalChecks.Corruption)
	}

	// Premise tamper: prebuildShape / productionWiring pins.
	for _, tc := range []struct {
		name  string
		field string
		value string
	}{
		{"premise-prebuildshape-tamper", "prebuildShape", `"six-slot-contract-prebuild-rig-x"`},
		{"premise-productionwiring-tamper", "productionWiring", `"wired"`},
		{"premise-payload-bytes-tamper", "launchIdentityPayloadBytes", strconv.Itoa(len(payloads[p149ClassLaunchIdentity]) + 1)},
		{"premise-payload-sha-tamper", "launchIdentityPayloadSha256", `"` + p149FlipFirstHexChar(p149SHA256Hex(payloads[p149ClassLaunchIdentity])) + `"`},
		{"premise-intent-hash-tamper", "launchIdentityIntentRecordHash", `"sha256:` + strings.Repeat("9", 64) + `"`},
		{"premise-completion-hash-tamper", "terminalClosureCompletionHash", `"sha256:` + strings.Repeat("8", 64) + `"`},
	} {
		dir = newFixture(t, tc.name)
		p149RewritePremiseFieldRaw(t, dir, tc.field, tc.value)
		verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
		if verdict.Verdict != "unresolved" || verdict.GlobalChecks.PremiseSatisfied {
			t.Errorf("%s verdict = %s premise=%t, want unresolved/false", tc.name, verdict.Verdict, verdict.GlobalChecks.PremiseSatisfied)
		}
		if verdict.GlobalChecks.Corruption != 0 {
			t.Errorf("%s corruption = %d, want 0 (premise tamper is not slot corruption)", tc.name, verdict.GlobalChecks.Corruption)
		}
	}

	// Payload fixture tamper: rewriting the on-disk fixture breaks the premise
	// freeze and fails committed slots closed.
	dir = newFixture(t, "payload-fixture-tamper")
	fixturePath := filepath.Join(dir, "payload", p149ClassTerminalClosure+".bin")
	tamperedPayload := append([]byte{}, payloads[p149ClassTerminalClosure]...)
	tamperedPayload = bytes.Replace(tamperedPayload, []byte("agent-runner-terminal-closure"), []byte("agent-runner-terminal-closurX"), 1)
	if bytes.Equal(tamperedPayload, payloads[p149ClassTerminalClosure]) {
		t.Fatal("fixture tamper did not change the payload bytes")
	}
	if err := os.WriteFile(fixturePath, tamperedPayload, 0o644); err != nil {
		t.Fatalf("write tampered payload fixture: %v", err)
	}
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.GlobalChecks.PremiseSatisfied || verdict.GlobalChecks.Corruption == 0 {
		t.Errorf("payload fixture tamper verdict = %s premise=%t corruption=%d, want unresolved/false/>0", verdict.Verdict, verdict.GlobalChecks.PremiseSatisfied, verdict.GlobalChecks.Corruption)
	}

	// launchId binding mismatch: a committed launch-identity slot whose record
	// carries a different launchId is corruption (fail-closed).
	dir = newFixture(t, "launchid-binding-mismatch")
	liRequest := replayStoreRequestRecord(t, p149RequestIDLaunchIdentity)
	liReceipt := launchReceiptRecordFor(t, liRequest)
	wrongLaunchID, err := NewAgentRunnerLaunchIdentityRecord(AgentRunnerLaunchIdentity{
		LaunchID:         "launch-request-p149-other",
		RequestID:        liReceipt.Receipt.RequestID,
		IntentRecordHash: liReceipt.RecordHash,
		ProcessID:        "process-stub-one",
		StartedAt:        "2026-09-11T08:05:01Z",
	})
	if err != nil {
		t.Fatalf("build wrong launchId identity: %v", err)
	}
	wrongLaunchIDPayload := append(append([]byte{}, launchWire(t, wrongLaunchID)...), '\n')
	p149RewriteStateSlot(t, dir, "launch-identity-slot-header-synced-1", p149SlotHeaderBytes(uint64(len(wrongLaunchIDPayload)), wrongLaunchIDPayload), func(round *p149RoundRecord) {
		round.Reopen.State = p149StateCorruption
		round.Reopen.Found = false
		round.Reopen.DecodeOk = false
		round.Reopen.Corruption = true
	})
	p149ResyncStateJournal(t, dir)
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.GlobalChecks.Corruption != 1 || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("launchId binding mismatch verdict = %s corruption=%d (%s/%s), want unresolved/1/unresolved/unresolved", verdict.Verdict, verdict.GlobalChecks.Corruption, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}

	// requestId binding mismatch on a committed terminal-closure slot is
	// corruption (fail-closed).
	dir = newFixture(t, "requestid-binding-mismatch")
	tcRequest := replayStoreRequestRecord(t, p149RequestIDTerminalClosure)
	tcIntent := terminalIntentRecordFor(t, tcRequest, "completion-"+p149RequestIDTerminalClosure)
	wrongRequestClosure, err := NewAgentRunnerTerminalClosureRecord(AgentRunnerTerminalClosure{
		RequestID:                "request-p149-other",
		IntentRecordHash:         tcIntent.RecordHash,
		CompletionHash:           tcIntent.Intent.Completion.RecordHash,
		SettlementEntryID:        tcIntent.Intent.SettlementEntryID,
		SettlementIdempotencyKey: tcIntent.Intent.SettlementIdempotencyKey,
		ClosedAt:                 tcIntent.Intent.DecidedAt,
	})
	if err != nil {
		t.Fatalf("build wrong requestId closure: %v", err)
	}
	wrongRequestPayload := append(append([]byte{}, launchWire(t, wrongRequestClosure)...), '\n')
	p149RewriteStateSlot(t, dir, "terminal-closure-slot-header-synced-1", p149SlotHeaderBytes(uint64(len(wrongRequestPayload)), wrongRequestPayload), func(round *p149RoundRecord) {
		round.Reopen.State = p149StateCorruption
		round.Reopen.Found = false
		round.Reopen.DecodeOk = false
		round.Reopen.Corruption = true
	})
	p149ResyncStateJournal(t, dir)
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.GlobalChecks.Corruption != 1 || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("requestId binding mismatch verdict = %s corruption=%d (%s/%s), want unresolved/1/unresolved/unresolved", verdict.Verdict, verdict.GlobalChecks.Corruption, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}

	// sixSlotPrebuildComplete=false is a structural failure (never proven).
	dir = newFixture(t, "sixslot-prebuild-false")
	p149RewriteRoundReopenFieldRaw(t, dir, "launch-identity-slot-created-1", "sixSlotPrebuildComplete", "false")
	p149ResyncStateJournal(t, dir)
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "proven" || verdict.GlobalChecks.Corruption != 0 || verdict.GlobalChecks.Orphans != 0 {
		t.Errorf("sixSlotPrebuildComplete=false verdict = %s (%s/%s corruption=%d orphans=%d), want unresolved/unresolved/proven/0/0", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict, verdict.GlobalChecks.Corruption, verdict.GlobalChecks.Orphans)
	}

	// prebuildSetConsistent=false is a structural failure (never proven).
	dir = newFixture(t, "prebuildset-consistent-false")
	p149RewriteRoundReopenFieldRaw(t, dir, "terminal-closure-slot-header-synced-1", "prebuildSetConsistent", "false")
	p149ResyncStateJournal(t, dir)
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "proven" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" || verdict.GlobalChecks.Corruption != 0 || verdict.GlobalChecks.Orphans != 0 {
		t.Errorf("prebuildSetConsistent=false verdict = %s (%s/%s corruption=%d orphans=%d), want unresolved/proven/unresolved/0/0", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict, verdict.GlobalChecks.Corruption, verdict.GlobalChecks.Orphans)
	}

	// Orphan: a committed slot whose reported prerequisite intent record is
	// missing (prerequisiteIntentPresent=false) is an orphan, not corruption.
	dir = newFixture(t, "orphan-prerequisite-present-false")
	p149RewriteRoundReopenFieldRaw(t, dir, "launch-identity-slot-header-synced-1", "prerequisiteIntentPresent", "false")
	p149ResyncStateJournal(t, dir)
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.GlobalChecks.Orphans != 1 || verdict.GlobalChecks.Corruption != 0 || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "proven" {
		t.Errorf("orphan prerequisiteIntentPresent=false verdict = %s orphans=%d corruption=%d (%s/%s), want unresolved/1/0/unresolved/proven", verdict.Verdict, verdict.GlobalChecks.Orphans, verdict.GlobalChecks.Corruption, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}

	// Orphan: a committed slot whose reported prerequisite record hash does not
	// match the fixed intent hash is an orphan, not corruption.
	dir = newFixture(t, "orphan-prerequisite-hash-mismatch")
	p149RewriteRoundReopenFieldRaw(t, dir, "terminal-closure-slot-header-written-1", "prerequisiteIntentRecordHash", `"sha256:`+strings.Repeat("7", 64)+`"`)
	p149ResyncStateJournal(t, dir)
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.GlobalChecks.Orphans != 1 || verdict.GlobalChecks.Corruption != 0 || verdict.Classes[p149ClassLaunchIdentity].Verdict != "proven" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("orphan prerequisiteIntentRecordHash mismatch verdict = %s orphans=%d corruption=%d (%s/%s), want unresolved/1/0/proven/unresolved", verdict.Verdict, verdict.GlobalChecks.Orphans, verdict.GlobalChecks.Corruption, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}

	// M-3: a JSON null prerequisiteIntentPresent on a committed round is a
	// structural field error, NOT an orphan: the zero-value decode must not
	// count as prerequisiteIntentPresent=false.
	dir = newFixture(t, "orphan-null-not-counted")
	p149RewriteRoundReopenFieldRaw(t, dir, "launch-identity-slot-header-synced-1", "prerequisiteIntentPresent", "null")
	p149ResyncStateJournal(t, dir)
	verdict, _, _, _, _, nullOrphanProblems := p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "proven" {
		t.Errorf("null prerequisite verdict = %s (%s/%s), want unresolved/unresolved/proven", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}
	if verdict.GlobalChecks.Orphans != 0 || verdict.GlobalChecks.Corruption != 0 {
		t.Errorf("null prerequisite orphans/corruption = %d/%d, want 0/0", verdict.GlobalChecks.Orphans, verdict.GlobalChecks.Corruption)
	}
	foundNullFieldProblem := false
	for _, problem := range nullOrphanProblems {
		if strings.Contains(problem, "reopen.prerequisiteIntentPresent must not be JSON null") {
			foundNullFieldProblem = true
		}
		if strings.Contains(strings.ToLower(problem), "orphan") {
			t.Errorf("null prerequisite must not be counted as orphan, problem = %s", problem)
		}
	}
	if !foundNullFieldProblem {
		t.Errorf("null prerequisite problems = %v, want prerequisiteIntentPresent null diagnostic", nullOrphanProblems)
	}

	// M-3 mixed negative: a real orphan in one class must invalidate only that
	// class; an attributable counterexample in the other structurally valid
	// class must still surface as top-level disproven (not unresolved).
	dir = newFixture(t, "orphan-plus-other-class-counterexample")
	p149RewriteStateSlot(t, dir, "launch-identity-slot-header-synced-1", p149SlotHeaderBytes(0, nil), func(round *p149RoundRecord) {
		round.Reopen.State = p149StateAbsent
		round.Reopen.Found = false
		round.Reopen.DecodeOk = false
		round.Reopen.Corruption = false
	})
	p149RewriteRoundReopenFieldRaw(t, dir, "terminal-closure-slot-header-written-1", "prerequisiteIntentPresent", "false")
	p149ResyncStateJournal(t, dir)
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "disproven" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "disproven" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("orphan + other-class counterexample verdict = %s (%s/%s), want disproven/disproven/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}
	if verdict.GlobalChecks.Orphans != 1 || verdict.GlobalChecks.Corruption != 0 {
		t.Errorf("orphan + other-class counterexample orphans/corruption = %d/%d, want 1/0", verdict.GlobalChecks.Orphans, verdict.GlobalChecks.Corruption)
	}

	// Trace tamper: a trace that stops before the cut stage is a structural
	// failure.
	dir = newFixture(t, "trace-missing-stage")
	p149RewriteMarkerFieldRaw(t, dir, "terminal-closure-slot-data-synced-1", "trace", `["slot-created","slot-written"]`)
	p149ResyncRoundMarkerHashRaw(t, dir, "terminal-closure-slot-data-synced-1")
	p149ResyncStateJournal(t, dir)
	verdict, _, _, _, _, traceProblems := p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "proven" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" {
		t.Errorf("trace tamper verdict = %s (%s/%s), want unresolved/proven/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict)
	}
	foundTraceProblem := false
	for _, problem := range traceProblems {
		if strings.Contains(problem, "marker trace is not a valid prefix ending at cut") {
			foundTraceProblem = true
		}
	}
	if !foundTraceProblem {
		t.Errorf("trace tamper problems = %v, want trace prefix diagnostic", traceProblems)
	}

	// Mechanism tamper (missing token) fails mechanism evidence and the
	// structural binding.
	dir = newFixture(t, "mechanism-missing-token")
	p149RewriteMarkerFieldRaw(t, dir, "launch-identity-slot-header-synced-1", "mechanisms", `["slot-create-executed","flush-1-executed","header-write-executed"]`)
	p149ResyncRoundMarkerHashRaw(t, dir, "launch-identity-slot-header-synced-1")
	p149ResyncStateJournal(t, dir)
	verdict, _, _, _, _, mechProblems := p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].Verdict != "proven" || verdict.Classes[p149ClassLaunchIdentity].MechanismHeaderSynced != 4 {
		t.Errorf("mechanism missing token verdict = %s (%s/%s mechSynced=%d), want unresolved/unresolved/proven/4", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict, verdict.Classes[p149ClassLaunchIdentity].MechanismHeaderSynced)
	}
	foundMechProblem := false
	for _, problem := range mechProblems {
		if strings.Contains(problem, "marker mechanisms do not match the expected stage mechanism tokens") {
			foundMechProblem = true
		}
	}
	if !foundMechProblem {
		t.Errorf("mechanism missing token problems = %v, want mechanism token diagnostic", mechProblems)
	}

	// Mechanism tamper (out of order) is rejected the same way.
	dir = newFixture(t, "mechanism-token-order")
	p149RewriteMarkerFieldRaw(t, dir, "terminal-closure-slot-header-written-1", "mechanisms", `["slot-create-executed","header-write-executed","flush-1-executed"]`)
	p149ResyncRoundMarkerHashRaw(t, dir, "terminal-closure-slot-header-written-1")
	p149ResyncStateJournal(t, dir)
	verdict, _, _, _, _, _ = p149RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "proven" || verdict.Classes[p149ClassTerminalClosure].Verdict != "unresolved" || verdict.Classes[p149ClassTerminalClosure].MechanismHeaderWritten != 4 {
		t.Errorf("mechanism token order verdict = %s (%s/%s mechWritten=%d), want unresolved/proven/unresolved/4", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict, verdict.Classes[p149ClassTerminalClosure].Verdict, verdict.Classes[p149ClassTerminalClosure].MechanismHeaderWritten)
	}
}

// p149DegradeResult is the JSON result the isolated degraded-arm helper writes
// to its MARKER path before exiting normally.
type p149DegradeResult struct {
	Schema           string   `json:"schema"`
	Class            string   `json:"class"`
	Stage            string   `json:"stage"`
	RequestID        string   `json:"requestId"`
	PID              int      `json:"pid"`
	Trace            []string `json:"trace"`
	Mechanisms       []string `json:"mechanisms"`
	FlushCalls       int      `json:"flushCalls"`
	Error            string   `json:"error"`
	SlotPath         string   `json:"slotPath"`
	SlotSize         int      `json:"slotSize"`
	HeaderPayloadLen uint64   `json:"headerPayloadLen"`
}

// TestP149MechanismDegradeHelper is the isolated helper child of
// TestP149MechanismDegradeFlushNotExecuted. It prebuilds the production four
// slots, creates the target slot through the production creation primitive
// (recording slot-create-executed only after success), installs a slotFlushFn
// whose second call returns an error, and publishes the class payload through
// writeReplaySlotNoReplace. It records trace, mechanism tokens, flush count and
// error to the MARKER file and exits normally; the parent asserts on the result.
func TestP149MechanismDegradeHelper(t *testing.T) {
	if os.Getenv(p149DegradeEnv) != "flush2" {
		t.Skip("P149 degrade helper runs only as the degraded child of TestP149MechanismDegradeFlushNotExecuted")
	}
	selfExitTimer := time.AfterFunc(p149HelperSelfExitLimit, func() {
		fmt.Fprintln(os.Stderr, "P149 degrade helper self-exit bound reached")
		os.Exit(3)
	})
	defer selfExitTimer.Stop()
	class := strings.TrimSpace(os.Getenv(p149ClassEnv))
	stage := strings.TrimSpace(os.Getenv(p149StageEnv))
	root := strings.TrimSpace(os.Getenv(p149RootEnv))
	resultPath := strings.TrimSpace(os.Getenv(p149MarkerEnv))
	requestID := strings.TrimSpace(os.Getenv(p149RequestIDEnv))
	outDir := strings.TrimSpace(os.Getenv(p149OutEnv))
	roundsRaw := strings.TrimSpace(os.Getenv(p149RoundsEnv))
	if class != p149ClassLaunchIdentity && class != p149ClassTerminalClosure {
		t.Fatalf("unknown %s=%q", p149ClassEnv, class)
	}
	if p149StageIndex(stage) < 0 {
		t.Fatalf("unknown %s=%q", p149StageEnv, stage)
	}
	if roundsRaw != p149DefaultRoundsText {
		t.Fatalf("%s=%q must be exactly %s", p149RoundsEnv, roundsRaw, p149DefaultRoundsText)
	}
	if root == "" || resultPath == "" || outDir == "" || requestID == "" {
		t.Fatal("P149 degrade helper requires ROOT, MARKER, OUT and REQUEST_ID")
	}
	if requestID != p149RequestIDForClass(class) {
		t.Fatalf("%s=%q does not match the fixed per-class requestId %q", p149RequestIDEnv, requestID, p149RequestIDForClass(class))
	}
	expect := p149ClassPayloadFor(t, class)
	store, err := newAgentRunnerReplayStoreAt(root)
	if err != nil {
		t.Fatalf("construct replay store: %v", err)
	}
	if err := store.PrebuildReplaySlots([]string{requestID}); err != nil {
		t.Fatalf("prebuild replay slots: %v", err)
	}
	if !store.slotsActive {
		t.Fatal("prebuild succeeded but the store is not activated for the slot path")
	}
	identityPath, err := store.launchIdentityPath(p149LaunchIDForRequest(requestID))
	if err != nil {
		t.Fatalf("launch-identity slot path: %v", err)
	}
	closurePath, err := store.terminalClosurePath(requestID)
	if err != nil {
		t.Fatalf("terminal-closure slot path: %v", err)
	}
	targetPath := closurePath
	if class == p149ClassLaunchIdentity {
		targetPath = identityPath
	}
	mechanisms := make([]string, 0, 4)
	if err := createReplaySlotWindows(targetPath); err != nil {
		t.Fatalf("create degraded target slot %s: %v", targetPath, err)
	}
	mechanisms = append(mechanisms, p149MechSlotCreate)

	originalHook := replayStorePublishStageHook
	originalHeaderWrite := slotHeaderWriteFn
	originalFlush := slotFlushFn
	defer func() {
		replayStorePublishStageHook = originalHook
		slotHeaderWriteFn = originalHeaderWrite
		slotFlushFn = originalFlush
	}()
	var trace []string
	replayStorePublishStageHook = func(current string, path string) {
		if !strings.EqualFold(filepath.Clean(path), filepath.Clean(targetPath)) {
			return
		}
		trace = append(trace, current)
	}
	slotHeaderWriteFn = func(file *os.File, payloadLen uint64) error {
		header := replaySlotHeader(payloadLen)
		if _, err := file.WriteAt(header[len(replaySlotMagic):], int64(len(replaySlotMagic))); err != nil {
			return err
		}
		mechanisms = append(mechanisms, p149MechHeaderWrite)
		return nil
	}
	flushCalls := 0
	slotFlushFn = func(file *os.File) error {
		flushCalls++
		if flushCalls == 1 {
			if err := syscall.FlushFileBuffers(syscall.Handle(file.Fd())); err != nil {
				return err
			}
			mechanisms = append(mechanisms, p149MechFlush1)
			return nil
		}
		// Degraded arm: the second flush fails and reports an error without
		// emitting any mechanism token.
		return errors.New("p149 degraded flush #2 failure")
	}
	writeErr := writeReplaySlotNoReplace(targetPath, expect.Payload)
	raw, readErr := os.ReadFile(targetPath)
	if readErr != nil {
		t.Fatalf("read degraded target slot: %v", readErr)
	}
	var headerPayloadLen uint64
	if len(raw) >= replaySlotHeaderSize {
		headerPayloadLen = binary.LittleEndian.Uint64(raw[len(replaySlotMagic):replaySlotHeaderSize])
	}
	result := p149DegradeResult{
		Schema:           "proofrail.p149.degrade.v1",
		Class:            class,
		Stage:            stage,
		RequestID:        requestID,
		PID:              os.Getpid(),
		Trace:            append([]string(nil), trace...),
		Mechanisms:       append([]string(nil), mechanisms...),
		FlushCalls:       flushCalls,
		SlotPath:         targetPath,
		SlotSize:         len(raw),
		HeaderPayloadLen: headerPayloadLen,
	}
	if writeErr != nil {
		result.Error = writeErr.Error()
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal degrade result: %v", err)
	}
	if err := p149WriteFileAtomic(resultPath, append(encoded, '\n')); err != nil {
		t.Fatalf("write degrade result: %v", err)
	}
}

// TestP149MechanismDegradeFlushNotExecuted spawns the isolated degraded-arm
// helper and proves that a publication whose second flush fails cannot report
// the header-synced stage and cannot emit the flush-2-executed token: the stage
// trace stops at slot-header-written, the mechanism tokens are
// [slot-create-executed, flush-1-executed, header-write-executed] (no flush-2),
// and a recompute fixture carrying this missing-token evidence stays unresolved.
// No production code changes; no power loss.
func TestP149MechanismDegradeFlushNotExecuted(t *testing.T) {
	base := t.TempDir()
	storeRoot := filepath.Join(base, "store")
	outDir := filepath.Join(base, "out")
	resultPath := filepath.Join(base, "degrade-result.json")
	if err := os.MkdirAll(storeRoot, 0o755); err != nil {
		t.Fatalf("create degrade store root: %v", err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("create degrade out directory: %v", err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestP149MechanismDegradeHelper$", "-test.v")
	cmd.Env = p149ChildEnv(map[string]string{
		p149DegradeEnv:   "flush2",
		p149ClassEnv:     p149ClassLaunchIdentity,
		p149StageEnv:     replaySlotStageHeaderWritten,
		p149RootEnv:      storeRoot,
		p149MarkerEnv:    resultPath,
		p149OutEnv:       outDir,
		p149RequestIDEnv: p149RequestIDLaunchIdentity,
		p149RoundsEnv:    p149DefaultRoundsText,
	})
	var diagnostics bytes.Buffer
	cmd.Stdout = &diagnostics
	cmd.Stderr = &diagnostics
	if err := cmd.Start(); err != nil {
		t.Fatalf("start degrade helper: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var waitErr error
	select {
	case waitErr = <-done:
	case <-time.After(60 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		t.Fatalf("degrade helper timed out after 60s; output: %s", diagnostics.String())
	}
	if waitErr != nil {
		t.Fatalf("degrade helper failed: %v; output: %s", waitErr, diagnostics.String())
	}
	resultRaw, err := os.ReadFile(resultPath)
	if err != nil {
		t.Fatalf("read degrade helper result: %v; output: %s", err, diagnostics.String())
	}
	var result p149DegradeResult
	if err := json.Unmarshal(resultRaw, &result); err != nil {
		t.Fatalf("decode degrade helper result: %v", err)
	}
	if result.Class != p149ClassLaunchIdentity || result.Stage != replaySlotStageHeaderWritten || result.RequestID != p149RequestIDLaunchIdentity {
		t.Fatalf("degrade helper result binding = %s/%s/%s, want launch-identity/slot-header-written/request-p149-li", result.Class, result.Stage, result.RequestID)
	}
	expect := p149ClassPayloadFor(t, p149ClassLaunchIdentity)
	expectedMechanisms := []string{p149MechSlotCreate, p149MechFlush1, p149MechHeaderWrite}
	if !p149StringArrayEquals(result.Mechanisms, expectedMechanisms) {
		t.Fatalf("degraded mechanisms = %v, want %v (missing flush-2-executed)", result.Mechanisms, expectedMechanisms)
	}
	for _, token := range result.Mechanisms {
		if token == p149MechFlush2 {
			t.Fatalf("degraded mechanisms %v unexpectedly contain %s", result.Mechanisms, p149MechFlush2)
		}
	}
	if result.FlushCalls != 2 {
		t.Fatalf("degrade helper flush calls = %d, want 2", result.FlushCalls)
	}
	if result.Error == "" {
		t.Fatal("degraded flush #2 failure did not fail writeReplaySlotNoReplace")
	}
	if !p149TraceBindingOK(result.Trace, replaySlotStageHeaderWritten) {
		t.Fatalf("degraded stage trace %v does not end at slot-header-written", result.Trace)
	}
	for _, stage := range result.Trace {
		if stage == replaySlotStageHeaderSynced || stage == replaySlotStageUnlocked {
			t.Fatalf("degraded stage trace %v reported %s after the failed second flush", result.Trace, stage)
		}
	}
	if !p149MechanismEvidenceOK(replaySlotStageHeaderWritten, result.Trace, result.Mechanisms) {
		t.Fatalf("degraded mechanisms %v do not match the header-written tokens %v", result.Mechanisms, p149ExpectedMechanisms(replaySlotStageHeaderWritten))
	}
	if p149MechanismEvidenceOK(replaySlotStageHeaderSynced, result.Trace, result.Mechanisms) {
		t.Fatalf("degraded mechanisms %v unexpectedly accepted as header-synced mechanism evidence", result.Mechanisms)
	}
	requirementC := p149MechanismEvidenceOK(replaySlotStageHeaderWritten, result.Trace, result.Mechanisms) &&
		p149MechanismEvidenceOK(replaySlotStageHeaderSynced, result.Trace, result.Mechanisms)
	if requirementC {
		t.Fatal("degraded mechanism tokens must not satisfy requirement C")
	}
	if got := p149ClassVerdict(true, 0, true, true, requirementC); got != "unresolved" {
		t.Fatalf("class verdict with mechanism C false = %s, want unresolved", got)
	}
	raw, readErr := os.ReadFile(result.SlotPath)
	if readErr != nil {
		t.Fatalf("read degraded slot %s: %v", result.SlotPath, readErr)
	}
	if len(raw) != replaySlotHeaderSize+len(expect.Payload) {
		t.Fatalf("degraded slot is %d bytes, want %d", len(raw), replaySlotHeaderSize+len(expect.Payload))
	}
	if got := binary.LittleEndian.Uint64(raw[len(replaySlotMagic):replaySlotHeaderSize]); got != uint64(len(expect.Payload)) {
		t.Fatalf("degraded slot header payloadLen = %d, want %d (header written but not synced)", got, len(expect.Payload))
	}

	// Inject the missing-token evidence into a clean recompute fixture: the
	// evidence recomputation must reject the round and stay unresolved.
	payloads := p149ClassPayloads(t)
	fixtureDir := filepath.Join(t.TempDir(), "degrade-injection")
	if err := os.MkdirAll(fixtureDir, 0o755); err != nil {
		t.Fatalf("create degrade injection fixture dir: %v", err)
	}
	p149BuildStateFixture(t, fixtureDir, payloads)
	mechanismsJSON, err := json.Marshal(result.Mechanisms)
	if err != nil {
		t.Fatalf("marshal degraded mechanisms: %v", err)
	}
	p149RewriteMarkerFieldRaw(t, fixtureDir, "launch-identity-slot-header-synced-1", "mechanisms", string(mechanismsJSON))
	p149ResyncRoundMarkerHashRaw(t, fixtureDir, "launch-identity-slot-header-synced-1")
	p149ResyncStateJournal(t, fixtureDir)
	verdict, _, _, _, _, problems := p149RecomputeVerdict(fixtureDir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p149ClassLaunchIdentity].Verdict != "unresolved" {
		t.Errorf("degraded evidence injection verdict = %s (%s), want unresolved/unresolved", verdict.Verdict, verdict.Classes[p149ClassLaunchIdentity].Verdict)
	}
	if verdict.Classes[p149ClassLaunchIdentity].MechanismHeaderSynced != 4 {
		t.Errorf("degraded evidence injection mechanismHeaderSynced = %d, want 4", verdict.Classes[p149ClassLaunchIdentity].MechanismHeaderSynced)
	}
	foundMechanismProblem := false
	for _, problem := range problems {
		if strings.Contains(problem, "marker mechanisms do not match the expected stage mechanism tokens") {
			foundMechanismProblem = true
		}
	}
	if !foundMechanismProblem {
		t.Errorf("degraded evidence injection problems = %v, want mechanism token diagnostic", problems)
	}
}

// TestP149ReopenPrecheckRejectsMissingPrebuild pins the fail-closed reopen
// precheck: a missing prebuild-set.jsonl, production slot or contract slot is
// reported as an inconsistent reopen and is never silently rebuilt.
func TestP149ReopenPrecheckRejectsMissingPrebuild(t *testing.T) {
	expect := p149ClassPayloadFor(t, p149ClassLaunchIdentity)
	for _, missing := range []string{"prebuild-set", "production-slot", "identity-slot", "closure-slot"} {
		t.Run(missing, func(t *testing.T) {
			root := t.TempDir()
			store, err := newAgentRunnerReplayStoreAt(root)
			if err != nil {
				t.Fatalf("construct replay store: %v", err)
			}
			if err := store.PrebuildReplaySlots([]string{expect.RequestID}); err != nil {
				t.Fatalf("prebuild replay slots: %v", err)
			}
			identityPath, err := store.launchIdentityPath(expect.LaunchID)
			if err != nil {
				t.Fatalf("identity slot path: %v", err)
			}
			closurePath, err := store.terminalClosurePath(expect.RequestID)
			if err != nil {
				t.Fatalf("closure slot path: %v", err)
			}
			if err := createReplaySlotWindows(identityPath); err != nil {
				t.Fatalf("create identity slot: %v", err)
			}
			if err := createReplaySlotWindows(closurePath); err != nil {
				t.Fatalf("create closure slot: %v", err)
			}
			productionPaths, err := replayPrebuildSlotPaths(store, expect.RequestID)
			if err != nil {
				t.Fatalf("prebuild slot paths: %v", err)
			}
			var missingPath string
			switch missing {
			case "prebuild-set":
				missingPath = filepath.Join(root, agentRunnerReplayPrebuildSetFileName)
			case "production-slot":
				missingPath = productionPaths[2]
			case "identity-slot":
				missingPath = identityPath
			case "closure-slot":
				missingPath = closurePath
			}
			if err := os.Remove(missingPath); err != nil {
				t.Fatalf("remove %s: %v", missingPath, err)
			}
			observation, _, diagnostic := p149InspectReopenedSlot(expect, root)
			if observation.PrebuildSetConsistent && observation.SixSlotPrebuildComplete {
				t.Fatalf("precheck accepted missing %s as consistent", missing)
			}
			if !observation.Corruption || observation.State != p149StateCorruption {
				t.Fatalf("observation = %+v, want corruption", observation)
			}
			if diagnostic == "" {
				t.Fatal("missing prebuild diagnostic is empty")
			}
			if _, statErr := os.Stat(missingPath); statErr == nil {
				t.Fatalf("precheck silently healed missing %s at %s", missing, missingPath)
			}
		})
	}
}

// TestP149DirectEntryRejectsUnsafeOutput pins the direct native entry output
// guards (M-2): a non-empty output directory (including one holding only
// matrix/run.log or a payload file) and any reparse point (junction) in the
// output path or its ancestors are rejected before any write, and every
// existing byte is left untouched.
func TestP149DirectEntryRejectsUnsafeOutput(t *testing.T) {
	t.Run("non-empty-output-untouched", func(t *testing.T) {
		base := t.TempDir()
		payloadDir := filepath.Join(base, "payload")
		if err := os.MkdirAll(payloadDir, 0o755); err != nil {
			t.Fatalf("create payload fixture dir: %v", err)
		}
		keepPath := filepath.Join(payloadDir, "keep.bin")
		original := []byte("keep-original-payload-bytes")
		if err := os.WriteFile(keepPath, original, 0o644); err != nil {
			t.Fatalf("write keep fixture: %v", err)
		}
		beforeSum := p149SHA256Hex(original)
		err := p149PrepareOutputDir(base)
		if err == nil {
			t.Fatal("p149PrepareOutputDir accepted a non-empty output directory")
		}
		if !strings.Contains(err.Error(), "new or empty") {
			t.Fatalf("non-empty error = %v, want new or empty diagnostic", err)
		}
		after, readErr := os.ReadFile(keepPath)
		if readErr != nil {
			t.Fatalf("read preserved file: %v", readErr)
		}
		if !bytes.Equal(after, original) || p149SHA256Hex(after) != beforeSum {
			t.Fatalf("existing output file bytes changed; before sha=%s after sha=%s", beforeSum, p149SHA256Hex(after))
		}
		entries, readDirErr := os.ReadDir(base)
		if readDirErr != nil {
			t.Fatalf("read non-empty output dir: %v", readDirErr)
		}
		if len(entries) != 1 || entries[0].Name() != "payload" {
			t.Fatalf("non-empty output directory was modified: entries=%d first=%s", len(entries), entries[0].Name())
		}
		if _, statErr := os.Lstat(filepath.Join(base, "premise.json")); !errors.Is(statErr, fs.ErrNotExist) {
			t.Fatalf("rejected output directory gained premise.json (err=%v)", statErr)
		}
	})

	t.Run("existing-run-log-rejected", func(t *testing.T) {
		base := t.TempDir()
		matrixDir := filepath.Join(base, "matrix")
		if err := os.MkdirAll(matrixDir, 0o755); err != nil {
			t.Fatalf("create matrix dir: %v", err)
		}
		runLog := filepath.Join(matrixDir, "run.log")
		original := []byte("existing run log\n")
		if err := os.WriteFile(runLog, original, 0o644); err != nil {
			t.Fatalf("write run.log fixture: %v", err)
		}
		if err := p149PrepareOutputDir(base); err == nil {
			t.Fatal("p149PrepareOutputDir accepted a directory holding matrix/run.log")
		}
		after, readErr := os.ReadFile(runLog)
		if readErr != nil {
			t.Fatalf("read run.log after rejection: %v", readErr)
		}
		if !bytes.Equal(after, original) {
			t.Fatalf("run.log changed after rejection: %q", string(after))
		}
	})

	t.Run("junction-reparse-rejected", func(t *testing.T) {
		base := t.TempDir()
		target := filepath.Join(base, "target")
		if err := os.MkdirAll(target, 0o755); err != nil {
			t.Fatalf("create junction target: %v", err)
		}
		sentinel := filepath.Join(target, "keep.txt")
		if err := os.WriteFile(sentinel, []byte("target-keep-bytes"), 0o644); err != nil {
			t.Fatalf("write junction target sentinel: %v", err)
		}
		link := filepath.Join(base, "link")
		output, err := exec.Command("cmd", "/C", "mklink", "/J", link, target).CombinedOutput()
		if err != nil {
			t.Fatalf("create NTFS junction: %v: %s", err, strings.TrimSpace(string(output)))
		}
		defer func() { _ = exec.Command("cmd", "/C", "rmdir", link).Run() }()
		if err := p149PrepareOutputDir(link); err == nil {
			t.Fatal("p149PrepareOutputDir accepted a junction as the output directory")
		} else if !strings.Contains(strings.ToLower(err.Error()), "reparse") && !strings.Contains(strings.ToLower(err.Error()), "symlink") {
			t.Fatalf("junction error = %v, want reparse/symlink diagnostic", err)
		}
		child := filepath.Join(link, "child-out")
		if err := p149PrepareOutputDir(child); err == nil {
			t.Fatal("p149PrepareOutputDir accepted an output path nested under a junction")
		} else if !strings.Contains(strings.ToLower(err.Error()), "reparse") && !strings.Contains(strings.ToLower(err.Error()), "symlink") {
			t.Fatalf("nested junction error = %v, want reparse/symlink diagnostic", err)
		}
		targetEntries, readErr := os.ReadDir(target)
		if readErr != nil {
			t.Fatalf("read junction target: %v", readErr)
		}
		if len(targetEntries) != 1 || targetEntries[0].Name() != "keep.txt" {
			t.Fatalf("junction target modified: entries=%d", len(targetEntries))
		}
		if _, statErr := os.Lstat(filepath.Join(target, "child-out")); !errors.Is(statErr, fs.ErrNotExist) {
			t.Fatalf("child output was created through the junction (err=%v)", statErr)
		}
		if after, readErr := os.ReadFile(sentinel); readErr != nil || string(after) != "target-keep-bytes" {
			t.Fatalf("junction target sentinel changed: %q err=%v", string(after), readErr)
		}
	})

	t.Run("new-and-empty-accepted", func(t *testing.T) {
		base := t.TempDir()
		empty := filepath.Join(base, "empty")
		if err := os.MkdirAll(empty, 0o755); err != nil {
			t.Fatalf("create empty output dir: %v", err)
		}
		if err := p149PrepareOutputDir(empty); err != nil {
			t.Fatalf("p149PrepareOutputDir rejected an empty directory: %v", err)
		}
		fresh := filepath.Join(base, "fresh", "child")
		if err := p149PrepareOutputDir(fresh); err != nil {
			t.Fatalf("p149PrepareOutputDir rejected a new path: %v", err)
		}
		info, statErr := os.Lstat(fresh)
		if statErr != nil || !info.IsDir() {
			t.Fatalf("new output directory missing after prepare: %v", statErr)
		}
	})
}

func TestP149NativeDurabilityMatrix(t *testing.T) {
	if os.Getenv(p149HelperEnv) == "1" {
		t.Skip("P149 matrix parent skips inside the helper child")
	}
	if roundsRaw := strings.TrimSpace(os.Getenv(p149RoundsEnv)); roundsRaw != "" && roundsRaw != p149DefaultRoundsText {
		t.Fatalf("%s=%q: P149 pins rounds per cell at exactly %s", p149RoundsEnv, roundsRaw, p149DefaultRoundsText)
	}
	out := p149OutputDir(t)
	if err := p149PrepareOutputDir(out); err != nil {
		t.Fatalf("P149 output directory rejected: %v", err)
	}

	volume, err := probeP134VolumePremise(out)
	if err != nil {
		t.Fatalf("probe volume premise for %s: %v", out, err)
	}
	if !p134VolumePremiseSatisfied(volume) {
		t.Fatalf("volume premise not satisfied for %s: driveType=%s filesystem=%s (need local fixed NTFS)", out, volume.DriveType, volume.FileSystem)
	}
	expectations := p149ClassExpectations(t)
	launch := expectations[p149ClassLaunchIdentity]
	terminal := expectations[p149ClassTerminalClosure]
	classPayloads := map[string][]byte{
		p149ClassLaunchIdentity:  launch.Payload,
		p149ClassTerminalClosure: terminal.Payload,
	}
	premise := p149PremiseFile{
		Schema:    p149PremiseSchema,
		Platform:  "windows",
		Premise:   p149PremiseName,
		BuildTags: []string{"p149native", "c6slot"},
		Volume: p149VolumePremise{
			Satisfied:  true,
			DriveType:  "fixed",
			Filesystem: "NTFS",
			Local:      true,
		},
		Injection:                       "process-kill",
		PowerLossCovered:                false,
		RoundsPerCell:                   p149RoundsPerCell,
		Classes:                         p149Classes(),
		Stages:                          p149Stages(),
		PrebuildShape:                   p149PrebuildShape,
		ProductionWiring:                p149ProductionWiring,
		LaunchIdentityPayloadBytes:      len(launch.Payload),
		LaunchIdentityPayloadSha256:     p149SHA256Hex(launch.Payload),
		TerminalClosurePayloadBytes:     len(terminal.Payload),
		TerminalClosurePayloadSha256:    p149SHA256Hex(terminal.Payload),
		LaunchIdentityIntentRecordHash:  launch.IntentHash,
		TerminalClosureIntentRecordHash: terminal.IntentHash,
		TerminalClosureCompletionHash:   terminal.CompletionHash,
	}
	if err := p149WriteJSONFileExclusive(filepath.Join(out, "premise.json"), premise); err != nil {
		t.Fatalf("write premise.json: %v", err)
	}
	if err := p149WriteBytesFileExclusive(filepath.Join(out, "payload", p149ClassLaunchIdentity+".bin"), launch.Payload); err != nil {
		t.Fatalf("write payload/launch-identity.bin: %v", err)
	}
	if err := p149WriteBytesFileExclusive(filepath.Join(out, "payload", p149ClassTerminalClosure+".bin"), terminal.Payload); err != nil {
		t.Fatalf("write payload/terminal-closure.bin: %v", err)
	}

	plan := p149BuildPlan()
	if len(plan) != p149TotalRounds {
		t.Fatalf("P149 plan has %d entries, want %d", len(plan), p149TotalRounds)
	}
	if err := p149WriteJSONFileExclusive(filepath.Join(out, "matrix", "plan.json"), plan); err != nil {
		t.Fatalf("write matrix/plan.json: %v", err)
	}
	if err := p149CreateExclusiveEmpty(filepath.Join(out, "journal.jsonl")); err != nil {
		t.Fatalf("create journal.jsonl: %v", err)
	}

	var lastJournal []byte
	var failures []string
	for index, entry := range plan {
		expect := expectations[entry.Class]
		result, failure := p149RunRound(out, expect, entry, index+1, lastJournal)
		if lineBytes, err := p149LastJournalLine(filepath.Join(out, "journal.jsonl")); err == nil {
			lastJournal = lineBytes
		}
		if failure != "" {
			failures = append(failures, failure)
		}
		if result.Aborted {
			failures = append(failures, fmt.Sprintf("round %s: helper could not be reaped; aborting the remaining %d rounds", entry.RoundID, len(plan)-index-1))
			break
		}
	}

	verdict, reconcile, cutEntries, observations, journalLines, problems := p149RecomputeVerdict(out, classPayloads)
	if err := p149WriteJSONFileExclusive(filepath.Join(out, "matrix", "cut.json"), cutEntries); err != nil {
		t.Fatalf("write matrix/cut.json: %v", err)
	}
	if err := p149WriteJSONFileExclusive(filepath.Join(out, "matrix", "reconcile.json"), reconcile); err != nil {
		t.Fatalf("write matrix/reconcile.json: %v", err)
	}
	if err := p149WriteJSONFileExclusive(filepath.Join(out, "matrix", "verdict.json"), verdict); err != nil {
		t.Fatalf("write matrix/verdict.json: %v", err)
	}

	if len(failures) > 0 {
		t.Errorf("P149 round failures:\n%s", strings.Join(failures, "\n"))
	}
	if len(problems) > 0 {
		t.Errorf("P149 verdict recompute problems:\n%s", strings.Join(problems, "\n"))
	}

	// In-test pin assertions.
	if len(plan) != p149TotalRounds {
		t.Errorf("pin: plan length = %d, want %d", len(plan), p149TotalRounds)
	}
	if journalLines != p149TotalRounds {
		t.Errorf("pin: journal lines = %d, want %d", journalLines, p149TotalRounds)
	}
	if verdict.GlobalChecks.TotalRounds != p149TotalRounds {
		t.Errorf("pin: totalRounds = %d, want %d", verdict.GlobalChecks.TotalRounds, p149TotalRounds)
	}
	if verdict.GlobalChecks.Corruption != 0 {
		t.Errorf("pin: corruption = %d, want 0", verdict.GlobalChecks.Corruption)
	}
	if verdict.GlobalChecks.Orphans != 0 {
		t.Errorf("pin: orphans = %d, want 0", verdict.GlobalChecks.Orphans)
	}
	if verdict.GlobalChecks.JournalBindings != p149TotalRounds {
		t.Errorf("pin: journalBindings = %d, want %d", verdict.GlobalChecks.JournalBindings, p149TotalRounds)
	}
	if !verdict.GlobalChecks.PremiseSatisfied {
		t.Error("pin: premiseSatisfied = false, want true")
	}
	if !verdict.DiscriminationGate {
		t.Error("pin: discriminationGate = false, want true")
	}
	if verdict.Verdict != "proven" {
		t.Errorf("pin: verdict = %s, want proven", verdict.Verdict)
	}
	cellCounts := map[string]map[string]int{}
	classCounts := map[string]int{}
	for _, class := range p149Classes() {
		cellCounts[class] = map[string]int{}
		classCounts[class] = 0
		verdictClass := verdict.Classes[class]
		if verdictClass.RoundsPlanned != p149ClassRounds || verdictClass.RoundsObserved != p149ClassRounds {
			t.Errorf("pin: class %s rounds planned/observed = %d/%d, want %d", class, verdictClass.RoundsPlanned, verdictClass.RoundsObserved, p149ClassRounds)
		}
		if !verdictClass.RequirementA || !verdictClass.RequirementB || !verdictClass.RequirementC {
			t.Errorf("pin: class %s requirements A/B/C = %t/%t/%t, want true", class, verdictClass.RequirementA, verdictClass.RequirementB, verdictClass.RequirementC)
		}
		if verdictClass.NegativeControlsPassed != 10 || verdictClass.NegativeControlsTotal != 10 || verdictClass.PositiveControlsPassed != 5 || verdictClass.PositiveControlsTotal != 5 {
			t.Errorf("pin: class %s controls neg=%d/%d pos=%d/%d, want 10/10 and 5/5", class, verdictClass.NegativeControlsPassed, verdictClass.NegativeControlsTotal, verdictClass.PositiveControlsPassed, verdictClass.PositiveControlsTotal)
		}
		if verdictClass.MechanismHeaderWritten != p149RoundsPerCell || verdictClass.MechanismHeaderSynced != p149RoundsPerCell {
			t.Errorf("pin: class %s mechanism header-written/synced = %d/%d, want %d", class, verdictClass.MechanismHeaderWritten, verdictClass.MechanismHeaderSynced, p149RoundsPerCell)
		}
		states := reconcile.Classes[class].States
		if reconcile.Classes[class].Rounds != p149ClassRounds || states[p149StateAbsent] != 15 || states[p149StateDispatchedUnknown] != 10 || states[p149StateCorruption] != 0 {
			t.Errorf("pin: class %s reconcile = %+v, want rounds 25 states absent=15 dispatched-unknown=10 corruption=0", class, reconcile.Classes[class])
		}
	}
	for _, observation := range observations {
		classCounts[observation.Plan.Class]++
		if !observation.Observed {
			t.Errorf("pin: round %s was not observed", observation.Plan.RoundID)
			continue
		}
		cellCounts[observation.Plan.Class][observation.Plan.Stage]++
		if observation.RawState != p149AllowedState(observation.Plan.Stage) {
			t.Errorf("pin: round %s raw state = %s, want %s", observation.Plan.RoundID, observation.RawState, p149AllowedState(observation.Plan.Stage))
		}
		if !observation.PrebuildConsistent {
			t.Errorf("pin: round %s prebuildSetConsistent = false, want true", observation.Plan.RoundID)
		}
		if !observation.SixSlotComplete {
			t.Errorf("pin: round %s sixSlotPrebuildComplete = false, want true", observation.Plan.RoundID)
		}
		if !observation.PrerequisitePresent {
			t.Errorf("pin: round %s prerequisiteIntentPresent = false, want true", observation.Plan.RoundID)
		}
		expectedIntentHash := launch.IntentHash
		if observation.Plan.Class == p149ClassTerminalClosure {
			expectedIntentHash = terminal.IntentHash
		}
		if observation.PrerequisiteRecordHash != expectedIntentHash {
			t.Errorf("pin: round %s prerequisiteIntentRecordHash = %s, want %s", observation.Plan.RoundID, observation.PrerequisiteRecordHash, expectedIntentHash)
		}
		if observation.Corruption || observation.Orphan {
			t.Errorf("pin: round %s classified corruption=%t orphan=%t, want both false", observation.Plan.RoundID, observation.Corruption, observation.Orphan)
		}
	}
	for _, class := range p149Classes() {
		if classCounts[class] != p149ClassRounds {
			t.Errorf("pin: class %s observed %d rounds, want %d", class, classCounts[class], p149ClassRounds)
		}
		for _, stage := range p149Stages() {
			if cellCounts[class][stage] != p149RoundsPerCell {
				t.Errorf("pin: cell %s/%s observed %d rounds, want %d", class, stage, cellCounts[class][stage], p149RoundsPerCell)
			}
		}
	}

	// Payload freeze pins: the premise holds the computed class payload
	// bytes/digests and the fixed intent/completion record hashes.
	if premise.LaunchIdentityPayloadBytes != len(launch.Payload) ||
		premise.TerminalClosurePayloadBytes != len(terminal.Payload) ||
		premise.LaunchIdentityPayloadSha256 != p149SHA256Hex(launch.Payload) ||
		premise.TerminalClosurePayloadSha256 != p149SHA256Hex(terminal.Payload) ||
		premise.LaunchIdentityIntentRecordHash != launch.IntentHash ||
		premise.TerminalClosureIntentRecordHash != terminal.IntentHash ||
		premise.TerminalClosureCompletionHash != terminal.CompletionHash {
		t.Errorf("pin: premise payload/hash fields do not match the computed class payloads")
	}
	diskLaunchPayload, err := os.ReadFile(filepath.Join(out, "payload", p149ClassLaunchIdentity+".bin"))
	if err != nil || !bytes.Equal(diskLaunchPayload, launch.Payload) {
		t.Errorf("pin: payload/launch-identity.bin does not match the measured payload bytes (err=%v)", err)
	}
	diskTerminalPayload, err := os.ReadFile(filepath.Join(out, "payload", p149ClassTerminalClosure+".bin"))
	if err != nil || !bytes.Equal(diskTerminalPayload, terminal.Payload) {
		t.Errorf("pin: payload/terminal-closure.bin does not match the measured payload bytes (err=%v)", err)
	}
	for _, entry := range plan {
		requestID := p149RequestIDForClass(entry.Class)
		roundDir := filepath.Join(out, "rounds", entry.RoundID)
		roundBytes, roundReadErr := os.ReadFile(filepath.Join(roundDir, "round.json"))
		if roundReadErr != nil {
			t.Errorf("pin: round %s read round.json: %v", entry.RoundID, roundReadErr)
		} else {
			round, decodeProblem := p149DecodeRoundEvidenceStrict(roundBytes)
			if decodeProblem != "" {
				t.Errorf("pin: round %s %s", entry.RoundID, decodeProblem)
			} else {
				if round.RequestID != requestID {
					t.Errorf("pin: round %s requestId = %s, want fixed per-class %s", entry.RoundID, round.RequestID, requestID)
				}
				if !round.Reopen.PrebuildSetConsistent || !round.Reopen.SixSlotPrebuildComplete || !round.Reopen.PrerequisiteIntentPresent {
					t.Errorf("pin: round %s reopen prebuild/prerequisite flags = %+v, want all true", entry.RoundID, round.Reopen)
				}
			}
		}
		slotBytes, slotReadErr := os.ReadFile(filepath.Join(roundDir, "slot.bin"))
		if slotReadErr != nil {
			t.Errorf("pin: round %s read slot.bin: %v", entry.RoundID, slotReadErr)
			continue
		}
		if problem := p149SlotStageShapeProblem(entry.Stage, slotBytes, classPayloads[entry.Class], true); problem != "" {
			t.Errorf("pin: round %s slot payload shape: %s", entry.RoundID, problem)
		}
	}

	// Pin that the reopened store holds the prebuild set plus all six slots
	// (production four-slot prebuild + the two contract slots) for every round.
	for _, entry := range plan {
		requestID := p149RequestIDForClass(entry.Class)
		launchID := p149LaunchIDForRequest(requestID)
		storeRoot := filepath.Join(out, "rounds", entry.RoundID, "store")
		required := []string{
			filepath.Join(storeRoot, "prebuild-set.jsonl"),
			filepath.Join(storeRoot, "requests", "request."+requestID+".jsonl"),
			filepath.Join(storeRoot, "completions", "completion."+requestID+".jsonl"),
			filepath.Join(storeRoot, "launches", "intent."+requestID+".jsonl"),
			filepath.Join(storeRoot, "terminals", "terminal-intent."+requestID+".jsonl"),
			filepath.Join(storeRoot, "launches", "identity."+launchID+".jsonl"),
			filepath.Join(storeRoot, "terminals", "terminal-closure."+requestID+".jsonl"),
		}
		for _, path := range required {
			info, statErr := os.Stat(path)
			if statErr != nil || !info.Mode().IsRegular() {
				t.Errorf("pin: round %s missing reopened prebuild artifact %s (err=%v)", entry.RoundID, path, statErr)
			}
		}
	}
}

func p149LastJournalLine(path string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimRight(raw, "\n")
	if len(trimmed) == 0 {
		return nil, errors.New("journal is empty")
	}
	index := bytes.LastIndexByte(trimmed, '\n')
	if index < 0 {
		return append([]byte(nil), trimmed...), nil
	}
	return append([]byte(nil), trimmed[index+1:]...), nil
}
