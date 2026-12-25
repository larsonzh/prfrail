//go:build p139native && windows && c6slot

package adapters

// P139 native L/T C6 slot durability evidence matrix
// (docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE).
//
// The rig kills a real child process (os.Process.Kill = TerminateProcess, page
// cache retained, NOT power loss) at each of the five publication stages of the
// prebuilt L/T slot container and classifies what a reopened store observes.
// Stop-1 ruling H-1-A: production evidence stays single-class (R/C only), so
// the child lifts the target record-class durability through the same
// store-instance test seam precedent as c6LTProvenStore / the P136 native test.
// The tested surface is the slot publication mechanism, NOT the production
// resolver gate.
//
// Environment contract (prefix PROOFRAIL_P139_):
//
//	HELPER=1     child mode (set by the matrix parent when it spawns the helper)
//	CLASS        L | T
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
	p139HelperEnv    = "PROOFRAIL_P139_HELPER"
	p139ClassEnv     = "PROOFRAIL_P139_CLASS"
	p139StageEnv     = "PROOFRAIL_P139_STAGE"
	p139RootEnv      = "PROOFRAIL_P139_ROOT"
	p139MarkerEnv    = "PROOFRAIL_P139_MARKER"
	p139RoundEnv     = "PROOFRAIL_P139_ROUND"
	p139RequestIDEnv = "PROOFRAIL_P139_REQUEST_ID"
	p139OutEnv       = "PROOFRAIL_P139_OUT"
	p139RoundsEnv    = "PROOFRAIL_P139_ROUNDS"

	p139ClassLaunch   = "L"
	p139ClassTerminal = "T"

	p139StateAbsent            = "absent"
	p139StateDispatchedUnknown = "dispatched-unknown"
	p139StateCorruption        = "corruption"
	p139StateVoid              = "void"

	p139PremiseSchema = "proofrail.p139.premise.v1"
	p139PremiseName   = "windows-local-ntfs-fixed-c6slot-process-kill"
	p139MarkerSchema  = "proofrail.p139.marker.v1"
	p139RoundSchema   = "proofrail.p139.round.v1"
	p139ReconcileSch  = "proofrail.p139.reconcile.v1"
	p139VerdictSchema = "proofrail.p139.verdict.v1"

	p139RoundsPerCell = 5
	p139ClassRounds   = 25
	p139TotalRounds   = 50

	p139StageTimeout        = 30 * time.Second
	p139KillWaitLimit       = 30 * time.Second
	p139MarkerPollPeriod    = 25 * time.Millisecond
	p139DefaultRoundsText   = "5"
	p139HelperSelfExitLimit = 2 * time.Minute
	p139HelperSelfExitPoll  = 50 * time.Millisecond

	p139MechFlush1      = "flush-1-executed"
	p139MechHeaderWrite = "header-write-executed"
	p139MechFlush2      = "flush-2-executed"
)

func p139Stages() []string {
	return []string{
		replaySlotStageCreated,
		replaySlotStageWritten,
		replaySlotStageDataSynced,
		replaySlotStageHeaderWritten,
		replaySlotStageHeaderSynced,
	}
}

func p139StageIndex(stage string) int {
	for index, candidate := range p139Stages() {
		if candidate == stage {
			return index
		}
	}
	return -1
}

func p139AllowedState(stage string) string {
	switch stage {
	case replaySlotStageCreated, replaySlotStageWritten, replaySlotStageDataSynced:
		return p139StateAbsent
	case replaySlotStageHeaderWritten, replaySlotStageHeaderSynced:
		return p139StateDispatchedUnknown
	default:
		return ""
	}
}

func p139Classes() []string {
	return []string{p139ClassLaunch, p139ClassTerminal}
}

// p139RequestIDForClass is the per-class fixed request id. Every round of a
// class publishes the same record-level payload bytes; rounds differ only in
// their round id, store root and pid.
func p139RequestIDForClass(class string) string {
	return "request-p139-" + strings.ToLower(class)
}

func p139ExpectedMechanisms(stage string) []string {
	switch stage {
	case replaySlotStageDataSynced:
		return []string{p139MechFlush1}
	case replaySlotStageHeaderWritten:
		return []string{p139MechFlush1, p139MechHeaderWrite}
	case replaySlotStageHeaderSynced:
		return []string{p139MechFlush1, p139MechHeaderWrite, p139MechFlush2}
	default:
		return []string{}
	}
}

type p139PlanEntry struct {
	RoundID string `json:"roundId"`
	Class   string `json:"class"`
	Stage   string `json:"stage"`
	Index   int    `json:"index"`
}

func p139BuildPlan() []p139PlanEntry {
	plan := make([]p139PlanEntry, 0, p139TotalRounds)
	for _, class := range p139Classes() {
		for _, stage := range p139Stages() {
			for index := 1; index <= p139RoundsPerCell; index++ {
				plan = append(plan, p139PlanEntry{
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

type p139VolumePremise struct {
	Satisfied  bool   `json:"satisfied"`
	DriveType  string `json:"driveType"`
	Filesystem string `json:"filesystem"`
	Local      bool   `json:"local"`
}

type p139PremiseFile struct {
	Schema                      string            `json:"schema"`
	Platform                    string            `json:"platform"`
	Premise                     string            `json:"premise"`
	BuildTags                   []string          `json:"buildTags"`
	Volume                      p139VolumePremise `json:"volume"`
	Injection                   string            `json:"injection"`
	PowerLossCovered            bool              `json:"powerLossCovered"`
	RoundsPerCell               int               `json:"roundsPerCell"`
	Classes                     []string          `json:"classes"`
	Stages                      []string          `json:"stages"`
	LaunchIntentPayloadBytes    int               `json:"launchIntentPayloadBytes"`
	TerminalIntentPayloadBytes  int               `json:"terminalIntentPayloadBytes"`
	LaunchIntentPayloadSha256   string            `json:"launchIntentPayloadSha256"`
	TerminalIntentPayloadSha256 string            `json:"terminalIntentPayloadSha256"`
}

type p139MarkerFile struct {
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

type p139ReopenObservation struct {
	PrebuildSetConsistent bool   `json:"prebuildSetConsistent"`
	State                 string `json:"state"`
	Found                 bool   `json:"found"`
	DecodeOk              bool   `json:"decodeOk"`
	Corruption            bool   `json:"corruption"`
}

type p139RoundRecord struct {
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
	Reopen           p139ReopenObservation `json:"reopen"`
	RecordedAt       string                `json:"recordedAt"`
	Error            string                `json:"error,omitempty"`
	KillError        string                `json:"killError,omitempty"`
	ReapError        string                `json:"reapError,omitempty"`
}

type p139JournalLine struct {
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

type p139CutEntry struct {
	RoundID      string   `json:"roundId"`
	Class        string   `json:"class"`
	Stage        string   `json:"stage"`
	Cut          string   `json:"cut"`
	PID          int      `json:"pid"`
	Trace        []string `json:"trace"`
	MarkerSha256 string   `json:"markerSha256"`
}

type p139ReconcileClass struct {
	Rounds int            `json:"rounds"`
	States map[string]int `json:"states"`
}

type p139ReconcileFile struct {
	Schema  string                        `json:"schema"`
	Total   int                           `json:"total"`
	Classes map[string]p139ReconcileClass `json:"classes"`
}

type p139VerdictClass struct {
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

type p139GlobalChecks struct {
	TotalRounds      int  `json:"totalRounds"`
	Corruption       int  `json:"corruption"`
	Orphans          int  `json:"orphans"`
	JournalBindings  int  `json:"journalBindings"`
	PremiseSatisfied bool `json:"premiseSatisfied"`
}

type p139VerdictFile struct {
	Schema             string                      `json:"schema"`
	Premise            string                      `json:"premise"`
	Classes            map[string]p139VerdictClass `json:"classes"`
	DiscriminationGate bool                        `json:"discriminationGate"`
	GlobalChecks       p139GlobalChecks            `json:"globalChecks"`
	Verdict            string                      `json:"verdict"`
}

func p139SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func p139ZerosSHA256() string {
	return strings.Repeat("0", 64)
}

func p139WriteJSONFile(path string, value any) error {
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

func p139WriteFileAtomic(path string, data []byte) error {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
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
	if err := os.Rename(tempName, path); err != nil {
		_ = os.Remove(tempName)
		return err
	}
	return nil
}

func p139ChildEnv(values map[string]string) []string {
	env := make([]string, 0, len(os.Environ())+len(values))
	for _, entry := range os.Environ() {
		name := entry
		if index := strings.IndexByte(entry, '='); index >= 0 {
			name = entry[:index]
		}
		if strings.HasPrefix(name, "PROOFRAIL_P139_") {
			continue
		}
		env = append(env, entry)
	}
	for name, value := range values {
		env = append(env, name+"="+value)
	}
	return env
}

// p139TraceBindingOK requires an exact contiguous prefix: the trace length
// must be cutIndex+1 and trace[i] must equal stages[i] for every index up to
// the cut. Skipping a stage is never a valid prefix.
func p139TraceBindingOK(trace []string, cut string) bool {
	stages := p139Stages()
	cutIndex := p139StageIndex(cut)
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

func p139StringArrayEquals(left []string, right []string) bool {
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

// p139TrimJSON strips a UTF-8 BOM and surrounding whitespace before JSON
// decoding, mirroring the PowerShell verifier's BOM tolerance.
func p139TrimJSON(raw []byte) []byte {
	return bytes.TrimSpace(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF}))
}

// p139RawJSONObject decodes a JSON document whose root must be an object and
// returns the raw member map. It rejects null, arrays, scalars and unparseable
// input so a JSON null can never masquerade as a zero-value decoded struct.
func p139RawJSONObject(raw []byte) (map[string]json.RawMessage, bool) {
	trimmed := p139TrimJSON(raw)
	if len(trimmed) < 2 || trimmed[0] != '{' || trimmed[len(trimmed)-1] != '}' {
		return nil, false
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &object); err != nil || object == nil {
		return nil, false
	}
	return object, true
}

// p139ExactKeyProblem enforces exact case-sensitive key names: every required
// key must be present and every present key must be required or optional.
// Go's encoding/json otherwise matches struct fields case-insensitively, so a
// ROUNDID key would decode into roundId instead of failing closed.
func p139ExactKeyProblem(object map[string]json.RawMessage, required, optional []string) string {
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
	p139PlanEntryKeys = []string{"roundId", "class", "stage", "index"}
	p139PremiseKeys   = []string{
		"schema", "platform", "premise", "buildTags", "volume", "injection",
		"powerLossCovered", "roundsPerCell", "classes", "stages",
		"launchIntentPayloadBytes", "terminalIntentPayloadBytes",
		"launchIntentPayloadSha256", "terminalIntentPayloadSha256",
	}
	p139VolumeKeys        = []string{"satisfied", "driveType", "filesystem", "local"}
	p139MarkerKeys        = []string{"schema", "roundId", "class", "stage", "cut", "pid", "trace", "mechanisms", "cutAt"}
	p139RoundRequiredKeys = []string{
		"schema", "roundId", "class", "stage", "cut", "roundIndex", "requestId",
		"pid", "killed", "exitCode", "markerFile", "markerSha256", "slotFile",
		"slotSize", "slotSha256", "headerMagicOk", "headerPayloadLen", "reopen",
		"recordedAt",
	}
	p139RoundOptionalKeys = []string{"error", "killError", "reapError"}
	p139ReopenKeys        = []string{"prebuildSetConsistent", "state", "found", "decodeOk", "corruption"}
	p139JournalKeys       = []string{"seq", "roundId", "class", "stage", "pid", "markerSha256", "slotSha256", "roundSha256", "prev"}
)

func p139IsLowerHex64(value string) bool {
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

// p139RawStrict decodes one raw JSON value into T and rejects JSON null,
// wrong JSON types and non-scalar values where a scalar is expected. The
// pointer decode distinguishes JSON null (pointer stays nil, no error) from a
// real value, so evidence fields can never silently decode to zero values.
func p139RawStrict[T any](raw json.RawMessage) (T, bool) {
	var zero T
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return zero, false
	}
	var pointer *T
	if err := json.Unmarshal(trimmed, &pointer); err != nil || pointer == nil {
		return zero, false
	}
	return *pointer, true
}

// p139StrictField extracts one required evidence field with strict non-null
// JSON type validation. Problems carry a stable label so diagnostics name the
// exact field and expected type.
func p139StrictField[T any](object map[string]json.RawMessage, key, label, kind string, problems *[]string) (T, bool) {
	var zero T
	raw, ok := object[key]
	if !ok {
		*problems = append(*problems, label+" is missing")
		return zero, false
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*problems = append(*problems, label+" must not be JSON null; want "+kind)
		return zero, false
	}
	value, ok := p139RawStrict[T](trimmed)
	if !ok {
		*problems = append(*problems, label+" must be a JSON "+kind)
		return zero, false
	}
	return value, true
}

// p139StrictStringArrayField requires a JSON array whose items are all JSON
// strings; null, objects, scalars and null/wrong-type items are rejected.
func p139StrictStringArrayField(object map[string]json.RawMessage, key, label string, problems *[]string) ([]string, bool) {
	raw, ok := object[key]
	if !ok {
		*problems = append(*problems, label+" is missing")
		return nil, false
	}
	trimmed := bytes.TrimSpace(raw)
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
		value, ok := p139RawStrict[string](item)
		if !ok {
			*problems = append(*problems, fmt.Sprintf("%s[%d] must be a JSON string", label, index))
			return nil, false
		}
		values = append(values, value)
	}
	return values, true
}

// p139StrictObjectField requires a non-null JSON object and returns its raw
// member map so nested required keys and types can be validated.
func p139StrictObjectField(object map[string]json.RawMessage, key, label string, problems *[]string) (map[string]json.RawMessage, bool) {
	raw, ok := object[key]
	if !ok {
		*problems = append(*problems, label+" is missing")
		return nil, false
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*problems = append(*problems, label+" must not be JSON null; want object")
		return nil, false
	}
	child, ok := p139RawJSONObject(trimmed)
	if !ok {
		*problems = append(*problems, label+" must be a JSON object")
		return nil, false
	}
	return child, true
}

// p139DecodePremiseStrict validates every required premise and volume field
// type against the raw object before the typed value can satisfy the premise.
func p139DecodePremiseStrict(object map[string]json.RawMessage) (p139PremiseFile, []string) {
	var premise p139PremiseFile
	var problems []string
	premise.Schema, _ = p139StrictField[string](object, "schema", "schema", "string", &problems)
	premise.Platform, _ = p139StrictField[string](object, "platform", "platform", "string", &problems)
	premise.Premise, _ = p139StrictField[string](object, "premise", "premise", "string", &problems)
	premise.BuildTags, _ = p139StrictStringArrayField(object, "buildTags", "buildTags", &problems)
	volume, volumeOK := p139StrictObjectField(object, "volume", "volume", &problems)
	if volumeOK {
		if keyProblem := p139ExactKeyProblem(volume, p139VolumeKeys, nil); keyProblem != "" {
			problems = append(problems, "volume keys mismatch: "+keyProblem)
		}
		premise.Volume.Satisfied, _ = p139StrictField[bool](volume, "satisfied", "volume.satisfied", "boolean", &problems)
		premise.Volume.DriveType, _ = p139StrictField[string](volume, "driveType", "volume.driveType", "string", &problems)
		premise.Volume.Filesystem, _ = p139StrictField[string](volume, "filesystem", "volume.filesystem", "string", &problems)
		premise.Volume.Local, _ = p139StrictField[bool](volume, "local", "volume.local", "boolean", &problems)
	}
	premise.Injection, _ = p139StrictField[string](object, "injection", "injection", "string", &problems)
	premise.PowerLossCovered, _ = p139StrictField[bool](object, "powerLossCovered", "powerLossCovered", "boolean", &problems)
	premise.RoundsPerCell, _ = p139StrictField[int](object, "roundsPerCell", "roundsPerCell", "integer", &problems)
	premise.Classes, _ = p139StrictStringArrayField(object, "classes", "classes", &problems)
	premise.Stages, _ = p139StrictStringArrayField(object, "stages", "stages", &problems)
	premise.LaunchIntentPayloadBytes, _ = p139StrictField[int](object, "launchIntentPayloadBytes", "launchIntentPayloadBytes", "integer", &problems)
	premise.TerminalIntentPayloadBytes, _ = p139StrictField[int](object, "terminalIntentPayloadBytes", "terminalIntentPayloadBytes", "integer", &problems)
	premise.LaunchIntentPayloadSha256, _ = p139StrictField[string](object, "launchIntentPayloadSha256", "launchIntentPayloadSha256", "string", &problems)
	premise.TerminalIntentPayloadSha256, _ = p139StrictField[string](object, "terminalIntentPayloadSha256", "terminalIntentPayloadSha256", "string", &problems)
	return premise, problems
}

// p139DecodeMarkerStrict validates every required marker field type.
func p139DecodeMarkerStrict(object map[string]json.RawMessage) (p139MarkerFile, []string) {
	var marker p139MarkerFile
	var problems []string
	marker.Schema, _ = p139StrictField[string](object, "schema", "schema", "string", &problems)
	marker.RoundID, _ = p139StrictField[string](object, "roundId", "roundId", "string", &problems)
	marker.Class, _ = p139StrictField[string](object, "class", "class", "string", &problems)
	marker.Stage, _ = p139StrictField[string](object, "stage", "stage", "string", &problems)
	marker.Cut, _ = p139StrictField[string](object, "cut", "cut", "string", &problems)
	marker.PID, _ = p139StrictField[int](object, "pid", "pid", "integer", &problems)
	marker.Trace, _ = p139StrictStringArrayField(object, "trace", "trace", &problems)
	marker.Mechanisms, _ = p139StrictStringArrayField(object, "mechanisms", "mechanisms", &problems)
	marker.CutAt, _ = p139StrictField[string](object, "cutAt", "cutAt", "string", &problems)
	return marker, problems
}

// p139DecodeReopenStrict validates every required reopen field type.
func p139DecodeReopenStrict(object map[string]json.RawMessage) (p139ReopenObservation, []string) {
	var reopen p139ReopenObservation
	var problems []string
	reopen.PrebuildSetConsistent, _ = p139StrictField[bool](object, "prebuildSetConsistent", "prebuildSetConsistent", "boolean", &problems)
	reopen.State, _ = p139StrictField[string](object, "state", "state", "string", &problems)
	reopen.Found, _ = p139StrictField[bool](object, "found", "found", "boolean", &problems)
	reopen.DecodeOk, _ = p139StrictField[bool](object, "decodeOk", "decodeOk", "boolean", &problems)
	reopen.Corruption, _ = p139StrictField[bool](object, "corruption", "corruption", "boolean", &problems)
	return reopen, problems
}

// p139DecodeRoundStrict validates every required round.json field type plus the
// optional error/killError/reapError fields, which must be JSON strings when
// present (JSON null is rejected, not treated as absent).
func p139DecodeRoundStrict(object map[string]json.RawMessage) (p139RoundRecord, []string) {
	var round p139RoundRecord
	var problems []string
	round.Schema, _ = p139StrictField[string](object, "schema", "schema", "string", &problems)
	round.RoundID, _ = p139StrictField[string](object, "roundId", "roundId", "string", &problems)
	round.Class, _ = p139StrictField[string](object, "class", "class", "string", &problems)
	round.Stage, _ = p139StrictField[string](object, "stage", "stage", "string", &problems)
	round.Cut, _ = p139StrictField[string](object, "cut", "cut", "string", &problems)
	round.RoundIndex, _ = p139StrictField[int](object, "roundIndex", "roundIndex", "integer", &problems)
	round.RequestID, _ = p139StrictField[string](object, "requestId", "requestId", "string", &problems)
	round.PID, _ = p139StrictField[int](object, "pid", "pid", "integer", &problems)
	round.Killed, _ = p139StrictField[bool](object, "killed", "killed", "boolean", &problems)
	round.ExitCode, _ = p139StrictField[int](object, "exitCode", "exitCode", "integer", &problems)
	round.MarkerFile, _ = p139StrictField[string](object, "markerFile", "markerFile", "string", &problems)
	round.MarkerSha256, _ = p139StrictField[string](object, "markerSha256", "markerSha256", "string", &problems)
	round.SlotFile, _ = p139StrictField[string](object, "slotFile", "slotFile", "string", &problems)
	round.SlotSize, _ = p139StrictField[int](object, "slotSize", "slotSize", "integer", &problems)
	round.SlotSha256, _ = p139StrictField[string](object, "slotSha256", "slotSha256", "string", &problems)
	round.HeaderMagicOk, _ = p139StrictField[bool](object, "headerMagicOk", "headerMagicOk", "boolean", &problems)
	round.HeaderPayloadLen, _ = p139StrictField[uint64](object, "headerPayloadLen", "headerPayloadLen", "unsigned integer", &problems)
	reopen, reopenOK := p139StrictObjectField(object, "reopen", "reopen", &problems)
	if reopenOK {
		if keyProblem := p139ExactKeyProblem(reopen, p139ReopenKeys, nil); keyProblem != "" {
			problems = append(problems, "reopen keys mismatch: "+keyProblem)
		}
		decodedReopen, reopenProblems := p139DecodeReopenStrict(reopen)
		for _, problem := range reopenProblems {
			problems = append(problems, "reopen."+problem)
		}
		round.Reopen = decodedReopen
	}
	round.RecordedAt, _ = p139StrictField[string](object, "recordedAt", "recordedAt", "string", &problems)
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
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			problems = append(problems, optional.key+" must be a JSON string when present")
			continue
		}
		value, ok := p139RawStrict[string](trimmed)
		if !ok {
			problems = append(problems, optional.key+" must be a JSON string when present")
			continue
		}
		*optional.pointer = value
	}
	return round, problems
}

// p139DecodeJournalStrict validates every required journal line field type.
func p139DecodeJournalStrict(object map[string]json.RawMessage) (p139JournalLine, []string) {
	var entry p139JournalLine
	var problems []string
	entry.Seq, _ = p139StrictField[int](object, "seq", "seq", "integer", &problems)
	entry.RoundID, _ = p139StrictField[string](object, "roundId", "roundId", "string", &problems)
	entry.Class, _ = p139StrictField[string](object, "class", "class", "string", &problems)
	entry.Stage, _ = p139StrictField[string](object, "stage", "stage", "string", &problems)
	entry.PID, _ = p139StrictField[int](object, "pid", "pid", "integer", &problems)
	entry.MarkerSha256, _ = p139StrictField[string](object, "markerSha256", "markerSha256", "string", &problems)
	entry.SlotSha256, _ = p139StrictField[string](object, "slotSha256", "slotSha256", "string", &problems)
	entry.RoundSha256, _ = p139StrictField[string](object, "roundSha256", "roundSha256", "string", &problems)
	entry.Prev, _ = p139StrictField[string](object, "prev", "prev", "string", &problems)
	return entry, problems
}

// p139DecodePlanEntryStrict validates every required plan entry field type.
func p139DecodePlanEntryStrict(object map[string]json.RawMessage) (p139PlanEntry, []string) {
	var entry p139PlanEntry
	var problems []string
	entry.RoundID, _ = p139StrictField[string](object, "roundId", "roundId", "string", &problems)
	entry.Class, _ = p139StrictField[string](object, "class", "class", "string", &problems)
	entry.Stage, _ = p139StrictField[string](object, "stage", "stage", "string", &problems)
	entry.Index, _ = p139StrictField[int](object, "index", "index", "integer", &problems)
	return entry, problems
}

// p139MechanismEvidenceOK derives mechanism evidence from the marker trace AND
// the explicit mechanism tokens. It never consults post-kill slot state.
func p139MechanismEvidenceOK(stage string, trace []string, mechanisms []string) bool {
	if !p139TraceBindingOK(trace, stage) {
		return false
	}
	return p139StringArrayEquals(mechanisms, p139ExpectedMechanisms(stage))
}

// p139SlotStageShapeProblem validates the exact slot.bin shape a stage must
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
func p139SlotStageShapeProblem(stage string, raw []byte, classPayload []byte, requireCommittedHeader bool) string {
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
		if !bytes.Equal(tail, classPayload) || p139SHA256Hex(tail) != p139SHA256Hex(classPayload) {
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
		if !bytes.Equal(payload, classPayload) || p139SHA256Hex(payload) != p139SHA256Hex(classPayload) {
			return fmt.Sprintf("%s payload does not match the frozen class payload", stage)
		}
		return ""
	default:
		return "unknown stage " + stage
	}
}

// p139HeaderMagicOK mirrors the PS verifier's raw slot rule: a file shorter
// than the full 16-byte header is flagged headerMagicOk=false even when its
// first bytes contain the magic prefix.
func p139HeaderMagicOK(raw []byte) bool {
	return len(raw) >= replaySlotHeaderSize && bytes.Equal(raw[:len(replaySlotMagic)], replaySlotMagic[:])
}

// p139ClassifySlotBytes applies the PS verifier's independent raw slot rules
// to the exact on-disk bytes: header magic, uint64le payload length, exact
// total length, strict JSON object and the class-specific requestId binding.
func p139ClassifySlotBytes(class string, raw []byte, requestID string) (state string, headerMagicOk bool, headerPayloadLen uint64, decodeOk bool) {
	headerMagicOk = p139HeaderMagicOK(raw)
	if len(raw) >= replaySlotHeaderSize {
		headerPayloadLen = binary.LittleEndian.Uint64(raw[len(replaySlotMagic):replaySlotHeaderSize])
	}
	if len(raw) < replaySlotHeaderSize || !headerMagicOk {
		return p139StateCorruption, headerMagicOk, headerPayloadLen, false
	}
	if headerPayloadLen == 0 {
		// 16 bytes is the prebuilt empty slot; more than 16 is a payload written
		// without a header commit. Both are absent and neither is corruption.
		return p139StateAbsent, headerMagicOk, headerPayloadLen, false
	}
	if headerPayloadLen > uint64(replayStoreRecordBound) {
		return p139StateCorruption, headerMagicOk, headerPayloadLen, false
	}
	if int64(len(raw)) != int64(replaySlotHeaderSize)+int64(headerPayloadLen) {
		return p139StateCorruption, headerMagicOk, headerPayloadLen, false
	}
	payload := raw[replaySlotHeaderSize:]
	if _, err := evidence.Canonicalize(payload); err != nil {
		return p139StateCorruption, headerMagicOk, headerPayloadLen, false
	}
	payloadObject, payloadObjectOK := p139RawJSONObject(payload)
	if !payloadObjectOK {
		return p139StateCorruption, headerMagicOk, headerPayloadLen, false
	}
	containerKey := "receipt"
	if class == p139ClassTerminal {
		containerKey = "intent"
	}
	containerRaw, ok := payloadObject[containerKey]
	if !ok {
		return p139StateCorruption, headerMagicOk, headerPayloadLen, false
	}
	containerObject, ok := p139RawJSONObject(containerRaw)
	if !ok {
		return p139StateCorruption, headerMagicOk, headerPayloadLen, false
	}
	requestRaw, ok := containerObject["requestId"]
	if !ok {
		return p139StateCorruption, headerMagicOk, headerPayloadLen, false
	}
	bound, boundOK := p139RawStrict[string](requestRaw)
	if !boundOK || bound == "" || bound != requestID {
		return p139StateCorruption, headerMagicOk, headerPayloadLen, false
	}
	return p139StateDispatchedUnknown, headerMagicOk, headerPayloadLen, true
}

func p139DecodeSlotPayload(class, path, requestID string) (bool, string) {
	if class == p139ClassLaunch {
		_, ok, err := loadLaunchIntentSlot(path, requestID)
		if err != nil {
			return false, err.Error()
		}
		if !ok {
			return false, "launch intent slot did not decode"
		}
		return true, ""
	}
	_, ok, err := loadTerminalIntentSlot(path, requestID)
	if err != nil {
		return false, err.Error()
	}
	if !ok {
		return false, "terminal intent slot did not decode"
	}
	return true, ""
}

type p139PrecheckStamp struct {
	size   int64
	sha256 string
}

// p139InspectReopenedSlot reopens the store on the same root, verifies the
// prebuild set (all four slots), and classifies the target L/T slot through the
// production reader. It returns the reopen observation, the exact raw slot
// bytes (empty when unreadable) and a diagnostic when reopen or decode fails.
//
// P139 F-5: the prebuild-set and all four slots are verified BEFORE calling
// PrebuildReplaySlots. A missing artifact is reported as an inconsistent
// reopen, never healed by the production first-prebuild branch; when all four
// are present the post-call re-verification pins that they survived unchanged.
func p139InspectReopenedSlot(class, storeRoot, requestID string) (p139ReopenObservation, []byte, string) {
	observation := p139ReopenObservation{
		PrebuildSetConsistent: false,
		State:                 p139StateCorruption,
		Found:                 false,
		DecodeOk:              false,
		Corruption:            true,
	}
	store, err := newAgentRunnerReplayStoreAt(storeRoot)
	if err != nil {
		return observation, []byte{}, "reopen store: " + err.Error()
	}
	var targetPath string
	if class == p139ClassLaunch {
		targetPath, err = store.launchReceiptPath(requestID)
	} else {
		targetPath, err = store.terminalIntentPath(requestID)
	}
	if err != nil {
		return observation, []byte{}, "target slot path: " + err.Error()
	}
	readTargetRaw := func() []byte {
		raw, readErr := os.ReadFile(targetPath)
		if readErr != nil {
			return []byte{}
		}
		return raw
	}

	prebuildSetPath := filepath.Join(storeRoot, agentRunnerReplayPrebuildSetFileName)
	slotPaths, pathErr := replayPrebuildSlotPaths(store, requestID)
	if pathErr != nil {
		return observation, readTargetRaw(), "reopen prebuild slot paths: " + pathErr.Error()
	}
	precheckPaths := append([]string{prebuildSetPath}, slotPaths...)
	precheckStamps := make(map[string]p139PrecheckStamp, len(precheckPaths))
	precheckProblem := ""
	for _, path := range precheckPaths {
		info, statErr := os.Lstat(path)
		if statErr != nil || !info.Mode().IsRegular() {
			precheckProblem = fmt.Sprintf("reopen prebuild-set precheck failed: missing or non-regular %s", filepath.Base(path))
			break
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			precheckProblem = fmt.Sprintf("reopen prebuild-set precheck failed: read %s: %v", filepath.Base(path), readErr)
			break
		}
		precheckStamps[path] = p139PrecheckStamp{size: int64(len(data)), sha256: p139SHA256Hex(data)}
	}
	if precheckProblem != "" {
		return observation, readTargetRaw(), precheckProblem
	}

	if err := store.PrebuildReplaySlots([]string{requestID}); err != nil {
		return observation, readTargetRaw(), "reopen prebuild-set verification failed: " + err.Error()
	}
	if !store.slotsActive {
		return observation, readTargetRaw(), "reopen prebuild-set verification did not activate the store"
	}
	for _, path := range precheckPaths {
		info, statErr := os.Lstat(path)
		if statErr != nil || !info.Mode().IsRegular() {
			return observation, readTargetRaw(), fmt.Sprintf("reopen prebuild-set verification lost %s", filepath.Base(path))
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return observation, readTargetRaw(), fmt.Sprintf("reopen prebuild-set verification read %s: %v", filepath.Base(path), readErr)
		}
		before := precheckStamps[path]
		if int64(len(data)) != before.size || p139SHA256Hex(data) != before.sha256 {
			return observation, readTargetRaw(), fmt.Sprintf("reopen prebuild-set verification changed %s", filepath.Base(path))
		}
	}
	observation.PrebuildSetConsistent = true

	rawBytes, rawErr := os.ReadFile(targetPath)
	if rawErr != nil {
		rawBytes = []byte{}
	}
	_, found, readErr := readReplaySlot(targetPath)
	switch {
	case readErr != nil:
		observation.State = p139StateCorruption
		observation.Found = false
		observation.DecodeOk = false
		observation.Corruption = true
	case !found:
		observation.State = p139StateAbsent
		observation.Found = false
		observation.DecodeOk = false
		observation.Corruption = false
	default:
		observation.Found = true
		decodeOK, decodeErr := p139DecodeSlotPayload(class, targetPath, requestID)
		if decodeOK {
			observation.State = p139StateDispatchedUnknown
			observation.DecodeOk = true
			observation.Corruption = false
		} else {
			observation.State = p139StateCorruption
			observation.DecodeOk = false
			observation.Corruption = true
		}
		if decodeErr != "" {
			readErr = errors.New(decodeErr)
		}
	}

	diagnostic := ""
	if rawErr != nil {
		diagnostic = "read raw slot bytes: " + rawErr.Error()
	} else if readErr != nil {
		diagnostic = "slot classification: " + readErr.Error()
	}
	return observation, rawBytes, diagnostic
}

func TestP139NativeDurabilityHelper(t *testing.T) {
	if os.Getenv(p139HelperEnv) != "1" {
		t.Skip("P139 native helper runs only as a matrix child")
	}
	// Bounded self-exit guard from helper entry: a missed parent kill must not
	// leave an orphan helper in any pre-marker phase (store construction,
	// prebuild, publish or marker write). The 2-minute bound is far above the
	// 30-second parent timeout.
	selfExitTimer := time.AfterFunc(p139HelperSelfExitLimit, func() {
		fmt.Fprintln(os.Stderr, "P139 helper self-exit bound reached")
		os.Exit(3)
	})
	defer selfExitTimer.Stop()
	class := strings.TrimSpace(os.Getenv(p139ClassEnv))
	stage := strings.TrimSpace(os.Getenv(p139StageEnv))
	root := strings.TrimSpace(os.Getenv(p139RootEnv))
	markerPath := strings.TrimSpace(os.Getenv(p139MarkerEnv))
	roundID := strings.TrimSpace(os.Getenv(p139RoundEnv))
	requestID := strings.TrimSpace(os.Getenv(p139RequestIDEnv))
	roundsRaw := strings.TrimSpace(os.Getenv(p139RoundsEnv))
	if class != p139ClassLaunch && class != p139ClassTerminal {
		t.Fatalf("unknown %s=%q", p139ClassEnv, class)
	}
	if p139StageIndex(stage) < 0 {
		t.Fatalf("unknown %s=%q", p139StageEnv, stage)
	}
	if roundsRaw != p139DefaultRoundsText {
		t.Fatalf("%s=%q must be exactly %s", p139RoundsEnv, roundsRaw, p139DefaultRoundsText)
	}
	if root == "" || markerPath == "" || roundID == "" || requestID == "" {
		t.Fatal("P139 helper requires ROOT, MARKER, ROUND and REQUEST_ID")
	}

	store, err := newAgentRunnerReplayStoreAt(root)
	if err != nil {
		t.Fatalf("construct replay store: %v", err)
	}
	// Real prebuild: four slots (R, C, L, T) become durable before any publish.
	if err := store.PrebuildReplaySlots([]string{requestID}); err != nil {
		t.Fatalf("prebuild replay slots: %v", err)
	}
	if !store.slotsActive {
		t.Fatal("prebuild succeeded but the store is not activated for the slot path")
	}
	if got := store.PublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("store R/C durability after prebuild = %s, want proven (volume premise must be satisfied)", got)
	}
	if got := store.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch durability before the test seam = %s, want unproven", got)
	}
	if got := store.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal durability before the test seam = %s, want unproven", got)
	}

	// Test-only seam precedent (c6LTProvenStore / P136 native test): the
	// tested surface is the L/T slot publication mechanism, NOT the production
	// resolver gate. Production stays unproven under H-1-A; this store-instance
	// lift lives in process memory only and is never persisted.
	if class == p139ClassLaunch {
		store.launchPublicationDurability = PublishDurabilityProven
	} else {
		store.terminalPublicationDurability = PublishDurabilityProven
	}

	request := replayStoreRequestRecord(t, requestID)
	decision, err := store.RecordRequest(request)
	if err != nil || decision != AgentRunnerReplayDecisionFirstDispatch {
		t.Fatalf("seed persisted request %s: decision=%s err=%v, want first-dispatch", requestID, decision, err)
	}

	var targetPath string
	if class == p139ClassLaunch {
		targetPath, err = store.launchReceiptPath(requestID)
	} else {
		targetPath, err = store.terminalIntentPath(requestID)
	}
	if err != nil {
		t.Fatalf("target slot path: %v", err)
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
	// without emitting a token.
	mechanisms := make([]string, 0, 3)
	flushCalls := 0
	slotHeaderWriteFn = func(file *os.File, payloadLen uint64) error {
		header := replaySlotHeader(payloadLen)
		if _, err := file.WriteAt(header[len(replaySlotMagic):], int64(len(replaySlotMagic))); err != nil {
			return err
		}
		mechanisms = append(mechanisms, p139MechHeaderWrite)
		return nil
	}
	slotFlushFn = func(file *os.File) error {
		if err := syscall.FlushFileBuffers(syscall.Handle(file.Fd())); err != nil {
			return err
		}
		flushCalls++
		if flushCalls == 1 {
			mechanisms = append(mechanisms, p139MechFlush1)
		} else {
			mechanisms = append(mechanisms, p139MechFlush2)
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
		marker := p139MarkerFile{
			Schema:     p139MarkerSchema,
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
		if err := p139WriteFileAtomic(markerPath, append(encoded, '\n')); err != nil {
			panic(err)
		}
		for {
			// A bare sleep keeps the runtime deadlock detector quiet (A7
			// lesson). The parent normally kills within 30s; the entry timer
			// above bounds an orphan helper in every pre-marker phase too.
			time.Sleep(p139HelperSelfExitPoll)
		}
	}

	if class == p139ClassLaunch {
		receipt := launchReceiptRecordFor(t, request)
		if _, err := store.RecordLaunchReceipt(receipt); err != nil {
			t.Fatalf("RecordLaunchReceipt returned before the target stage %s: %v", stage, err)
		}
		t.Fatalf("RecordLaunchReceipt returned without stopping at stage %s", stage)
	}
	intent := terminalIntentRecordFor(t, request, "completion-"+requestID)
	if _, err := store.RecordTerminalIntent(intent); err != nil {
		t.Fatalf("RecordTerminalIntent returned before the target stage %s: %v", stage, err)
	}
	t.Fatalf("RecordTerminalIntent returned without stopping at stage %s", stage)
}

// p139RoundResult is the in-memory record of one round; the verdict builder
// recomputes from disk artifacts, so these fields are diagnostics and pins.
type p139RoundResult struct {
	Plan      p139PlanEntry
	RequestID string
	Round     p139RoundRecord
	Marker    p139MarkerFile
	SlotBytes []byte
	Error     string
	Aborted   bool
}

func p139FinalizeRound(roundDir, journalPath string, entry p139PlanEntry, requestID string, pid int, killed bool, exitCode int, cut string, reopen p139ReopenObservation, slotBytes []byte, errText, killErr, reapErr string, seq int, lastJournal []byte) (p139RoundResult, error) {
	if cut == "" {
		cut = entry.Stage
	}
	if slotBytes == nil {
		slotBytes = []byte{}
	}
	slotPath := filepath.Join(roundDir, "slot.bin")
	if err := os.WriteFile(slotPath, slotBytes, 0o644); err != nil {
		return p139RoundResult{Plan: entry, RequestID: requestID}, err
	}
	diskSlot, err := os.ReadFile(slotPath)
	if err != nil {
		return p139RoundResult{Plan: entry, RequestID: requestID}, err
	}
	markerPath := filepath.Join(roundDir, "marker.json")
	markerHash := ""
	if diskMarker, markerErr := os.ReadFile(markerPath); markerErr == nil {
		markerHash = p139SHA256Hex(diskMarker)
	}
	headerMagicOk := p139HeaderMagicOK(diskSlot)
	var headerPayloadLen uint64
	if len(diskSlot) >= replaySlotHeaderSize {
		headerPayloadLen = binary.LittleEndian.Uint64(diskSlot[len(replaySlotMagic):replaySlotHeaderSize])
	}
	record := p139RoundRecord{
		Schema:           p139RoundSchema,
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
		SlotSha256:       p139SHA256Hex(diskSlot),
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
		return p139RoundResult{Plan: entry, RequestID: requestID}, err
	}
	encoded = append(encoded, '\n')
	roundPath := filepath.Join(roundDir, "round.json")
	if err := os.WriteFile(roundPath, encoded, 0o644); err != nil {
		return p139RoundResult{Plan: entry, RequestID: requestID}, err
	}
	diskRound, err := os.ReadFile(roundPath)
	if err != nil {
		return p139RoundResult{Plan: entry, RequestID: requestID}, err
	}
	prev := p139ZerosSHA256()
	if len(lastJournal) > 0 {
		prev = p139SHA256Hex(lastJournal)
	}
	line := p139JournalLine{
		Seq:          seq,
		RoundID:      entry.RoundID,
		Class:        entry.Class,
		Stage:        entry.Stage,
		PID:          pid,
		MarkerSha256: markerHash,
		SlotSha256:   p139SHA256Hex(diskSlot),
		RoundSha256:  p139SHA256Hex(diskRound),
		Prev:         prev,
	}
	lineBytes, err := json.Marshal(line)
	if err != nil {
		return p139RoundResult{Plan: entry, RequestID: requestID}, err
	}
	journal, err := os.OpenFile(journalPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return p139RoundResult{Plan: entry, RequestID: requestID}, err
	}
	if _, err := journal.Write(append(lineBytes, '\n')); err != nil {
		_ = journal.Close()
		return p139RoundResult{Plan: entry, RequestID: requestID}, err
	}
	if err := journal.Close(); err != nil {
		return p139RoundResult{Plan: entry, RequestID: requestID}, err
	}
	return p139RoundResult{Plan: entry, RequestID: requestID, Round: record, SlotBytes: diskSlot, Error: errText}, nil
}

func p139RawSlotForPath(class, storeRoot, requestID string) []byte {
	store, err := newAgentRunnerReplayStoreAt(storeRoot)
	if err != nil {
		return []byte{}
	}
	var path string
	if class == p139ClassLaunch {
		path, err = store.launchReceiptPath(requestID)
	} else {
		path, err = store.terminalIntentPath(requestID)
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

func p139RunRound(out string, entry p139PlanEntry, requestID string, seq int, lastJournal []byte) (p139RoundResult, string) {
	journalPath := filepath.Join(out, "journal.jsonl")
	roundDir := filepath.Join(out, "rounds", entry.RoundID)
	if _, err := os.Stat(roundDir); err == nil {
		message := fmt.Sprintf("round %s: round directory already exists", entry.RoundID)
		return p139RoundResult{Plan: entry, RequestID: requestID, Error: message}, message
	}
	if err := os.MkdirAll(roundDir, 0o755); err != nil {
		message := fmt.Sprintf("round %s: create round directory: %v", entry.RoundID, err)
		return p139RoundResult{Plan: entry, RequestID: requestID, Error: message}, message
	}
	storeRoot := filepath.Join(roundDir, "store")
	if err := os.MkdirAll(storeRoot, 0o755); err != nil {
		message := fmt.Sprintf("round %s: create store root: %v", entry.RoundID, err)
		return p139RoundResult{Plan: entry, RequestID: requestID, Error: message}, message
	}
	markerPath := filepath.Join(roundDir, "marker.json")

	cmd := exec.Command(os.Args[0], "-test.run=^TestP139NativeDurabilityHelper$", "-test.v")
	cmd.Env = p139ChildEnv(map[string]string{
		p139HelperEnv:    "1",
		p139ClassEnv:     entry.Class,
		p139StageEnv:     entry.Stage,
		p139RootEnv:      storeRoot,
		p139MarkerEnv:    markerPath,
		p139RoundEnv:     entry.RoundID,
		p139RequestIDEnv: requestID,
		p139OutEnv:       out,
		p139RoundsEnv:    p139DefaultRoundsText,
	})
	var diagnostics bytes.Buffer
	cmd.Stdout = &diagnostics
	cmd.Stderr = &diagnostics
	if err := cmd.Start(); err != nil {
		message := fmt.Sprintf("round %s: start helper: %v", entry.RoundID, err)
		return p139RoundResult{Plan: entry, RequestID: requestID, Error: message}, message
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
	deadline := time.Now().Add(p139StageTimeout)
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
		case <-time.After(p139MarkerPollPeriod):
		}
	}

	type p139ReapResult struct {
		killed   bool
		exitCode int
		reaped   bool
		killErr  string
		waitErr  string
		reapErr  string
	}
	killAndReap := func() p139ReapResult {
		outcome := p139ReapResult{exitCode: -1}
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
			case <-time.After(p139KillWaitLimit):
				// One bounded best-effort retry before giving up; the helper
				// also carries its own self-exit guard.
				if cmd.Process != nil {
					if retryErr := cmd.Process.Kill(); retryErr != nil && outcome.killErr == "" && !errors.Is(retryErr, os.ErrProcessDone) {
						outcome.killErr = retryErr.Error()
					}
				}
				outcome.reapErr = fmt.Sprintf("timed out after %s waiting for helper exit", p139KillWaitLimit)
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
			reason = fmt.Sprintf("timed out after %s waiting for marker", p139StageTimeout)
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
		reopen := p139ReopenObservation{PrebuildSetConsistent: false, State: p139StateVoid, Found: false, DecodeOk: false, Corruption: false}
		slotBytes := p139RawSlotForPath(entry.Class, storeRoot, requestID)
		result, err := p139FinalizeRound(roundDir, journalPath, entry, requestID, pid, outcome.killed, outcome.exitCode, entry.Stage, reopen, slotBytes, reason, outcome.killErr, outcome.reapErr, seq, lastJournal)
		if err != nil {
			aborted := !outcome.reaped
			return p139RoundResult{Plan: entry, RequestID: requestID, Error: reason, Aborted: aborted}, fmt.Sprintf("round %s: %s; finalize: %v", entry.RoundID, reason, err)
		}
		result.Aborted = !outcome.reaped
		return result, fmt.Sprintf("round %s: %s", entry.RoundID, reason)
	}

	var marker p139MarkerFile
	markerValid := true
	markerProblem := ""
	if markerObject, markerObjectOK := p139RawJSONObject(markerBytes); !markerObjectOK {
		markerValid = false
		markerProblem = "marker.json is not a JSON object"
	} else if keyProblem := p139ExactKeyProblem(markerObject, p139MarkerKeys, nil); keyProblem != "" {
		markerValid = false
		markerProblem = "marker keys mismatch: " + keyProblem
	} else {
		decodedMarker, fieldProblems := p139DecodeMarkerStrict(markerObject)
		if len(fieldProblems) != 0 {
			markerValid = false
			markerProblem = "marker field/type validation failed: " + strings.Join(fieldProblems, "; ")
		} else {
			marker = decodedMarker
			if marker.Schema != p139MarkerSchema {
				markerValid = false
				markerProblem = "marker schema mismatch: " + marker.Schema
			} else if marker.RoundID != entry.RoundID || marker.Class != entry.Class || marker.Stage != entry.Stage || marker.Cut != entry.Stage {
				markerValid = false
				markerProblem = fmt.Sprintf("marker binding mismatch: round=%s class=%s stage=%s cut=%s", marker.RoundID, marker.Class, marker.Stage, marker.Cut)
			} else if marker.PID != pid {
				markerValid = false
				markerProblem = fmt.Sprintf("marker pid %d does not match helper pid %d", marker.PID, pid)
			} else if !p139TraceBindingOK(marker.Trace, marker.Cut) {
				markerValid = false
				markerProblem = fmt.Sprintf("marker trace %v is not a valid prefix ending at %s", marker.Trace, marker.Cut)
			} else if !p139StringArrayEquals(marker.Mechanisms, p139ExpectedMechanisms(entry.Stage)) {
				markerValid = false
				markerProblem = fmt.Sprintf("marker mechanisms %v do not match expected %v", marker.Mechanisms, p139ExpectedMechanisms(entry.Stage))
			}
		}
	}

	outcome := killAndReap()
	if !outcome.reaped {
		reason := outcome.reapErr
		if reason == "" {
			reason = fmt.Sprintf("timed out after %s waiting for helper exit", p139KillWaitLimit)
		}
		if outcome.killErr != "" {
			reason += "; kill error: " + outcome.killErr
		}
		reason += "; child diagnostics unavailable (reap did not complete)"
		reopen := p139ReopenObservation{PrebuildSetConsistent: false, State: p139StateVoid, Found: false, DecodeOk: false, Corruption: false}
		slotBytes := p139RawSlotForPath(entry.Class, storeRoot, requestID)
		result, err := p139FinalizeRound(roundDir, journalPath, entry, requestID, pid, outcome.killed, outcome.exitCode, entry.Stage, reopen, slotBytes, reason, outcome.killErr, outcome.reapErr, seq, lastJournal)
		if err != nil {
			return p139RoundResult{Plan: entry, RequestID: requestID, Error: reason, Aborted: true}, fmt.Sprintf("round %s: %s; finalize: %v", entry.RoundID, reason, err)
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
		reopen := p139ReopenObservation{PrebuildSetConsistent: false, State: p139StateVoid, Found: false, DecodeOk: false, Corruption: false}
		slotBytes := p139RawSlotForPath(entry.Class, storeRoot, requestID)
		result, err := p139FinalizeRound(roundDir, journalPath, entry, requestID, pid, outcome.killed, outcome.exitCode, cut, reopen, slotBytes, reason, outcome.killErr, outcome.reapErr, seq, lastJournal)
		if err != nil {
			return p139RoundResult{Plan: entry, RequestID: requestID, Error: reason}, fmt.Sprintf("round %s: %s; finalize: %v", entry.RoundID, reason, err)
		}
		return result, fmt.Sprintf("round %s: %s", entry.RoundID, reason)
	}

	reopen, slotBytes, inspectProblem := p139InspectReopenedSlot(entry.Class, storeRoot, requestID)
	result, err := p139FinalizeRound(roundDir, journalPath, entry, requestID, pid, outcome.killed, outcome.exitCode, cut, reopen, slotBytes, inspectProblem, outcome.killErr, outcome.reapErr, seq, lastJournal)
	if err != nil {
		return p139RoundResult{Plan: entry, RequestID: requestID, Error: inspectProblem}, fmt.Sprintf("round %s: finalize: %v", entry.RoundID, err)
	}
	if inspectProblem != "" {
		return result, fmt.Sprintf("round %s: %s", entry.RoundID, inspectProblem)
	}
	if reopen.State == p139StateCorruption || !reopen.PrebuildSetConsistent {
		return result, fmt.Sprintf("round %s: reopen classified %s (prebuildSetConsistent=%t)", entry.RoundID, reopen.State, reopen.PrebuildSetConsistent)
	}
	return result, ""
}

func p139OutputDir(t *testing.T) string {
	t.Helper()
	if raw := strings.TrimSpace(os.Getenv(p139OutEnv)); raw != "" {
		out, err := filepath.Abs(raw)
		if err != nil {
			t.Fatalf("resolve %s: %v", p139OutEnv, err)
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
			return filepath.Join(current, "tmp", "P139-S2-LT-DURABILITY-SLOT-EVIDENCE", "native-out")
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}
	t.Fatalf("cannot locate the repository root from %s; set %s", workingDir, p139OutEnv)
	return ""
}

type p139ObservedRound struct {
	Plan               p139PlanEntry
	RequestID          string
	Observed           bool
	State              string
	RawState           string
	HeaderPayloadLen   uint64
	DecodeOk           bool
	Orphan             bool
	Corruption         bool
	PrebuildConsistent bool
	BindingOK          bool
	Trace              []string
	TraceValid         bool
	Mechanisms         []string
	MechanismsOK       bool
	MarkerSha256       string
	PID                int
	Cut                string
	ReopenState        string
}

func p139ParseJournal(path string) ([]p139JournalLine, [][]byte, []string) {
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
	if len(lines) != p139TotalRounds {
		problems = append(problems, fmt.Sprintf("journal.jsonl lines = %d, want %d", len(lines), p139TotalRounds))
	}
	entries := make([]p139JournalLine, 0, len(lines))
	prev := p139ZerosSHA256()
	for index, line := range lines {
		lineObject, lineObjectOK := p139RawJSONObject(line)
		if !lineObjectOK {
			problems = append(problems, fmt.Sprintf("journal line %d is not a valid JSON object", index+1))
			entries = append(entries, p139JournalLine{})
			prev = p139SHA256Hex(line)
			continue
		}
		if keyProblem := p139ExactKeyProblem(lineObject, p139JournalKeys, nil); keyProblem != "" {
			problems = append(problems, fmt.Sprintf("journal line %d keys mismatch: %s", index+1, keyProblem))
		}
		entry, fieldProblems := p139DecodeJournalStrict(lineObject)
		if len(fieldProblems) != 0 {
			problems = append(problems, fmt.Sprintf("journal line %d field/type validation failed: %s", index+1, strings.Join(fieldProblems, "; ")))
			entries = append(entries, p139JournalLine{})
			prev = p139SHA256Hex(line)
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
		if !p139IsLowerHex64(entry.MarkerSha256) || !p139IsLowerHex64(entry.SlotSha256) || !p139IsLowerHex64(entry.RoundSha256) {
			problems = append(problems, fmt.Sprintf("journal line %d hashes must be 64-char lowercase hex", index+1))
		}
		prev = p139SHA256Hex(line)
		entries = append(entries, entry)
	}
	return entries, lines, problems
}

// p139AttributableCounterexample reports whether a round is an attributable
// counterexample: its stage is slot-header-written or slot-header-synced, the
// marker trace AND mechanism tokens confirm the mechanism executed for that
// stage, and the independently computed slot state is absent. Computed
// corruption is global fail-closed and is never a disproven counterexample.
func p139AttributableCounterexample(stage string, trace []string, mechanisms []string, markerOK bool, rawState string) bool {
	if !markerOK || rawState != p139StateAbsent {
		return false
	}
	switch stage {
	case replaySlotStageHeaderWritten, replaySlotStageHeaderSynced:
		return p139MechanismEvidenceOK(stage, trace, mechanisms)
	default:
		return false
	}
}

// p139ClassVerdict applies the per-class verdict precedence: structurally
// valid attributable counterexamples win over A/B/C; proven additionally
// requires structural validity, so a broken journal chain or any structural
// defect can never produce proven.
func p139ClassVerdict(structurallyValid bool, counterexamples int, requirementA, requirementB, requirementC bool) string {
	if structurallyValid && counterexamples > 0 {
		return "disproven"
	}
	if structurallyValid && requirementA && requirementB && requirementC {
		return "proven"
	}
	return "unresolved"
}

// p139TopVerdict applies the top-level three-state rule: any structurally
// valid class with an attributable counterexample yields disproven; otherwise
// both classes structurally valid and proven under a true discrimination gate
// with clean global checks yield proven; otherwise unresolved.
func p139TopVerdict(classVerdicts map[string]string, classStructurallyValid map[string]bool, classCounterexamples map[string]int, gate bool, global p139GlobalChecks) string {
	// Any global/raw corruption is fail-closed and overrides a attributable
	// counterexample: the evidence cannot support either proven or disproven.
	if global.Corruption > 0 {
		return "unresolved"
	}
	for _, class := range p139Classes() {
		if classStructurallyValid[class] && classCounterexamples[class] > 0 {
			return "disproven"
		}
	}
	if gate &&
		classStructurallyValid[p139ClassLaunch] &&
		classStructurallyValid[p139ClassTerminal] &&
		classVerdicts[p139ClassLaunch] == "proven" &&
		classVerdicts[p139ClassTerminal] == "proven" &&
		global.TotalRounds == p139TotalRounds &&
		global.Corruption == 0 &&
		global.Orphans == 0 &&
		global.JournalBindings == p139TotalRounds &&
		global.PremiseSatisfied {
		return "proven"
	}
	return "unresolved"
}

// p139ValidateDiskPlan reads the actual on-disk matrix/plan.json and requires
// it to be a JSON array of objects equal to the deterministic expected plan
// (50 entries, exact roundId/class/stage/index in order). Any missing,
// malformed or mismatched plan is a structural failure.
func p139ValidateDiskPlan(out string) []string {
	raw, err := os.ReadFile(filepath.Join(out, "matrix", "plan.json"))
	if err != nil {
		return []string{"matrix/plan.json read: " + err.Error()}
	}
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF}))
	if len(trimmed) < 2 || trimmed[0] != '[' || trimmed[len(trimmed)-1] != ']' {
		return []string{"matrix/plan.json root must be a JSON array"}
	}
	inner := bytes.TrimSpace(trimmed[1 : len(trimmed)-1])
	if len(inner) > 0 && inner[0] != '{' {
		return []string{"matrix/plan.json root must be a JSON array of objects"}
	}
	var rawEntries []json.RawMessage
	if err := json.Unmarshal(trimmed, &rawEntries); err != nil {
		return []string{"matrix/plan.json decode: " + err.Error()}
	}
	expected := p139BuildPlan()
	if len(rawEntries) != len(expected) {
		return []string{fmt.Sprintf("matrix/plan.json entries = %d, want %d", len(rawEntries), len(expected))}
	}
	entries := make([]p139PlanEntry, len(rawEntries))
	for index, rawEntry := range rawEntries {
		object, ok := p139RawJSONObject(rawEntry)
		if !ok {
			return []string{fmt.Sprintf("matrix/plan.json entry %d must be a JSON object", index)}
		}
		if keyProblem := p139ExactKeyProblem(object, p139PlanEntryKeys, nil); keyProblem != "" {
			return []string{fmt.Sprintf("matrix/plan.json entry %d keys mismatch: %s", index, keyProblem)}
		}
		entry, fieldProblems := p139DecodePlanEntryStrict(object)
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

func p139RecomputeVerdict(out string, classPayloads map[string][]byte) (p139VerdictFile, p139ReconcileFile, []p139CutEntry, []p139ObservedRound, int, []string) {
	var problems []string
	plan := p139BuildPlan()
	launchPayload := classPayloads[p139ClassLaunch]
	terminalPayload := classPayloads[p139ClassTerminal]
	classPayloadsDiffer := len(launchPayload) > replaySlotHeaderSize &&
		len(terminalPayload) > replaySlotHeaderSize &&
		!bytes.Equal(launchPayload, terminalPayload) &&
		p139SHA256Hex(launchPayload) != p139SHA256Hex(terminalPayload)
	premiseSatisfied := false
	if raw, err := os.ReadFile(filepath.Join(out, "premise.json")); err == nil {
		if premiseObject, objectOK := p139RawJSONObject(raw); objectOK {
			premiseKeyProblem := p139ExactKeyProblem(premiseObject, p139PremiseKeys, nil)
			if premiseKeyProblem != "" {
				problems = append(problems, "premise.json keys mismatch: "+premiseKeyProblem)
			}
			premise, fieldProblems := p139DecodePremiseStrict(premiseObject)
			for _, fieldProblem := range fieldProblems {
				problems = append(problems, "premise.json field/type validation failed: "+fieldProblem)
			}
			if premiseKeyProblem == "" && len(fieldProblems) == 0 {
				premiseSatisfied = classPayloadsDiffer &&
					premise.Schema == p139PremiseSchema &&
					premise.Platform == "windows" &&
					premise.Premise == p139PremiseName &&
					premise.Injection == "process-kill" &&
					!premise.PowerLossCovered &&
					premise.RoundsPerCell == p139RoundsPerCell &&
					premise.LaunchIntentPayloadBytes == len(launchPayload) &&
					premise.TerminalIntentPayloadBytes == len(terminalPayload) &&
					premise.LaunchIntentPayloadSha256 == p139SHA256Hex(launchPayload) &&
					premise.TerminalIntentPayloadSha256 == p139SHA256Hex(terminalPayload) &&
					p139StringArrayEquals(premise.BuildTags, []string{"p139native", "c6slot"}) &&
					p139StringArrayEquals(premise.Classes, p139Classes()) &&
					p139StringArrayEquals(premise.Stages, p139Stages()) &&
					premise.Volume.Satisfied &&
					premise.Volume.DriveType == "fixed" &&
					strings.EqualFold(premise.Volume.Filesystem, "NTFS") &&
					premise.Volume.Local
			}
		} else {
			problems = append(problems, "premise.json root must be a JSON object")
		}
	} else {
		problems = append(problems, "premise.json read: "+err.Error())
	}
	if !premiseSatisfied {
		problems = append(problems, "premise.json failed the pinned premise checks")
	}
	planFileProblems := p139ValidateDiskPlan(out)
	planFileOK := len(planFileProblems) == 0
	problems = append(problems, planFileProblems...)

	journalEntries, _, journalProblems := p139ParseJournal(filepath.Join(out, "journal.jsonl"))
	problems = append(problems, journalProblems...)
	journalStructureOK := len(journalProblems) == 0
	journalByRound := make(map[string]p139JournalLine, len(journalEntries))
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
		if roundDirCount != p139TotalRounds {
			problems = append(problems, fmt.Sprintf("rounds directory must contain exactly %d entries, got %d", p139TotalRounds, roundDirCount))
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
		p139ClassLaunch:   {validAll: true, structOK: true},
		p139ClassTerminal: {validAll: true, structOK: true},
	}
	reconcileStates := map[string]map[string]int{
		p139ClassLaunch:   {p139StateAbsent: 0, p139StateDispatchedUnknown: 0, p139StateCorruption: 0, p139StateVoid: 0},
		p139ClassTerminal: {p139StateAbsent: 0, p139StateDispatchedUnknown: 0, p139StateCorruption: 0, p139StateVoid: 0},
	}
	reconcileRounds := map[string]int{p139ClassLaunch: 0, p139ClassTerminal: 0}
	observedCells := map[string]map[string]int{
		p139ClassLaunch:   {},
		p139ClassTerminal: {},
	}
	observations := make([]p139ObservedRound, 0, len(plan))
	cutEntries := make([]p139CutEntry, 0, len(plan))
	totalObserved, totalCorruption, totalOrphans, totalJournalBindings := 0, 0, 0, 0

	for planIndex, entry := range plan {
		requestID := p139RequestIDForClass(entry.Class)
		classPayload := classPayloads[entry.Class]
		roundDir := filepath.Join(out, "rounds", entry.RoundID)
		observation := p139ObservedRound{Plan: entry, RequestID: requestID, RawState: p139StateCorruption}
		classAcc := acc[entry.Class]
		classAcc.planned++

		roundBytes, roundReadErr := os.ReadFile(filepath.Join(roundDir, "round.json"))
		var roundMap map[string]json.RawMessage
		roundObjectOK := false
		if roundReadErr == nil {
			roundMap, roundObjectOK = p139RawJSONObject(roundBytes)
		}
		slotBytes, slotReadErr := os.ReadFile(filepath.Join(roundDir, "slot.bin"))
		slotExists := slotReadErr == nil
		rawState, _, headerLen, decodeOK := p139ClassifySlotBytes(entry.Class, slotBytes, requestID)
		slotClassified := roundObjectOK || slotExists
		if !slotClassified {
			rawState = p139StateCorruption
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
				observation.Orphan = headerLen > 0 && !decodeOK
				observation.Corruption = rawState == p139StateCorruption
				if rawState == p139StateCorruption {
					classAcc.corruption++
					totalCorruption++
					problems = append(problems, fmt.Sprintf("round %s: slot corruption classified fail-closed", entry.RoundID))
				}
			}
			observation.State = p139StateCorruption
			observations = append(observations, observation)
			classAcc.validAll = false
			classAcc.structOK = false
			continue
		}

		roundKeyProblem := p139ExactKeyProblem(roundMap, p139RoundRequiredKeys, p139RoundOptionalKeys)
		round, roundFieldProblems := p139DecodeRoundStrict(roundMap)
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
		var marker p139MarkerFile
		markerOK := false
		if markerReadErr == nil {
			if markerMap, markerObjectOK := p139RawJSONObject(markerBytes); markerObjectOK {
				markerKeyProblem := p139ExactKeyProblem(markerMap, p139MarkerKeys, nil)
				if markerKeyProblem != "" {
					problems = append(problems, fmt.Sprintf("round %s: marker.json keys mismatch: %s", entry.RoundID, markerKeyProblem))
				}
				decodedMarker, markerFieldProblems := p139DecodeMarkerStrict(markerMap)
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

		rawCorruption := slotClassified && rawState == p139StateCorruption
		observation.RawState = rawState
		observation.HeaderPayloadLen = headerLen
		observation.DecodeOk = decodeOK
		observation.Orphan = headerLen > 0 && !decodeOK
		observation.Observed = true
		observation.PID = round.PID
		observation.Cut = round.Cut
		observation.ReopenState = round.Reopen.State
		observation.PrebuildConsistent = round.Reopen.PrebuildSetConsistent
		observation.Corruption = rawCorruption || round.Reopen.Corruption
		if round.Reopen.State == p139StateVoid {
			observation.State = p139StateVoid
		} else {
			observation.State = rawState
		}
		observation.MarkerSha256 = p139SHA256Hex(markerBytes)
		if markerOK {
			observation.Trace = marker.Trace
			observation.TraceValid = p139TraceBindingOK(marker.Trace, marker.Cut)
			observation.Mechanisms = marker.Mechanisms
			observation.MechanismsOK = p139StringArrayEquals(marker.Mechanisms, p139ExpectedMechanisms(entry.Stage))
		}
		classAcc.observed++
		totalObserved++
		reconcileRounds[entry.Class]++
		observedCells[entry.Class][entry.Stage]++
		stateKey := observation.State
		if _, exists := reconcileStates[entry.Class][stateKey]; !exists {
			stateKey = p139StateCorruption
		}
		reconcileStates[entry.Class][stateKey]++
		if observation.Orphan {
			classAcc.orphans++
			totalOrphans++
			problems = append(problems, fmt.Sprintf("round %s: orphan (payloadLen>0 but payload did not decode)", entry.RoundID))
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
		check(round.Schema == p139RoundSchema, "round schema mismatch")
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
		check(round.SlotSize == len(slotBytes) && round.SlotSha256 == p139SHA256Hex(slotBytes), "round slot size/sha256 mismatch")
		check(round.HeaderMagicOk == p139HeaderMagicOK(slotBytes), "round headerMagicOk mismatch")
		check(round.HeaderPayloadLen == headerLen, "round headerPayloadLen mismatch")
		check(round.Reopen.State == rawState, "round reopen state differs from raw classification")
		check(round.Reopen.Corruption == rawCorruption, "round reopen corruption differs from raw classification")
		check(round.Reopen.PrebuildSetConsistent, "round reopen prebuild-set consistency is false")
		if rawState == p139StateAbsent {
			check(!round.Reopen.Found && !round.Reopen.DecodeOk, "absent round must record found=false decodeOk=false")
		}
		if rawState == p139StateDispatchedUnknown {
			check(round.Reopen.Found && round.Reopen.DecodeOk, "dispatched-unknown round must record found=true decodeOk=true")
		}
		shapeProblem := p139SlotStageShapeProblem(entry.Stage, slotBytes, classPayload, false)
		check(shapeProblem == "", "slot payload shape: "+shapeProblem)
		check(markerOK, "marker.json missing or invalid")
		if markerOK {
			check(marker.Schema == p139MarkerSchema, "marker schema mismatch")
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
				journalEntry.SlotSha256 == p139SHA256Hex(slotBytes) &&
				journalEntry.RoundSha256 == p139SHA256Hex(roundBytes)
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
		if rawState != p139AllowedState(entry.Stage) {
			classAcc.validAll = false
			problems = append(problems, fmt.Sprintf("round %s: observed state %s outside allowed set %s", entry.RoundID, rawState, p139AllowedState(entry.Stage)))
		}

		switch {
		case entry.Stage == replaySlotStageWritten || entry.Stage == replaySlotStageDataSynced:
			classAcc.negTotal++
			if rawState == p139StateAbsent {
				classAcc.negPassed++
			}
		case entry.Stage == replaySlotStageHeaderSynced:
			classAcc.posTotal++
			if rawState == p139StateDispatchedUnknown {
				classAcc.posPassed++
			}
		}
		if markerOK {
			if entry.Stage == replaySlotStageHeaderWritten &&
				p139MechanismEvidenceOK(entry.Stage, marker.Trace, marker.Mechanisms) {
				classAcc.mechHeaderWritten++
			}
			if entry.Stage == replaySlotStageHeaderSynced &&
				p139MechanismEvidenceOK(entry.Stage, marker.Trace, marker.Mechanisms) {
				classAcc.mechHeaderSynced++
			}
		}
		if p139AttributableCounterexample(entry.Stage, marker.Trace, marker.Mechanisms, markerOK, rawState) {
			classAcc.counterexamples++
		}
		cutTrace := make([]string, 0, len(observation.Trace))
		cutTrace = append(cutTrace, observation.Trace...)
		cutEntries = append(cutEntries, p139CutEntry{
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
		p139ClassLaunch:   {},
		p139ClassTerminal: {},
	}
	planClassCounts := map[string]int{}
	for _, planEntry := range plan {
		planClassCounts[planEntry.Class]++
		planCells[planEntry.Class][planEntry.Stage]++
	}
	planStructureOK := len(plan) == p139TotalRounds
	for _, class := range p139Classes() {
		if planClassCounts[class] != p139ClassRounds {
			planStructureOK = false
		}
		for _, stage := range p139Stages() {
			if planCells[class][stage] != p139RoundsPerCell {
				planStructureOK = false
			}
		}
	}
	globalStructureOK := planStructureOK &&
		planFileOK &&
		premiseSatisfied &&
		journalStructureOK &&
		roundInventoryOK &&
		totalCorruption == 0 &&
		totalOrphans == 0

	classStructurallyValid := make(map[string]bool, 2)
	classCounterexamples := make(map[string]int, 2)
	verdictClasses := make(map[string]p139VerdictClass, 2)
	for _, class := range p139Classes() {
		classAcc := acc[class]
		requirementA := classAcc.planned == p139ClassRounds &&
			classAcc.observed == p139ClassRounds &&
			classAcc.validAll &&
			classAcc.corruption == 0 &&
			classAcc.orphans == 0 &&
			classAcc.journalBindings == p139ClassRounds
		requirementB := classAcc.negTotal == 10 && classAcc.negPassed == 10 &&
			classAcc.posTotal == 5 && classAcc.posPassed == 5
		requirementC := classAcc.mechHeaderWritten == 5 && classAcc.mechHeaderSynced == 5
		classCellsOK := true
		for _, stage := range p139Stages() {
			if observedCells[class][stage] != p139RoundsPerCell {
				classCellsOK = false
			}
		}
		structurallyValid := globalStructureOK &&
			classAcc.structOK &&
			classAcc.planned == p139ClassRounds &&
			classAcc.observed == p139ClassRounds &&
			classCellsOK &&
			classAcc.corruption == 0 &&
			classAcc.orphans == 0 &&
			classAcc.journalBindings == p139ClassRounds
		classStructurallyValid[class] = structurallyValid
		classCounterexamples[class] = classAcc.counterexamples
		classVerdict := p139ClassVerdict(structurallyValid, classAcc.counterexamples, requirementA, requirementB, requirementC)
		verdictClasses[class] = p139VerdictClass{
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
	gate := verdictClasses[p139ClassLaunch].RequirementB && verdictClasses[p139ClassTerminal].RequirementB
	global := p139GlobalChecks{
		TotalRounds:      totalObserved,
		Corruption:       totalCorruption,
		Orphans:          totalOrphans,
		JournalBindings:  totalJournalBindings,
		PremiseSatisfied: premiseSatisfied,
	}
	classVerdicts := make(map[string]string, 2)
	for _, class := range p139Classes() {
		classVerdicts[class] = verdictClasses[class].Verdict
	}
	topVerdict := p139TopVerdict(classVerdicts, classStructurallyValid, classCounterexamples, gate, global)
	verdict := p139VerdictFile{
		Schema:             p139VerdictSchema,
		Premise:            p139PremiseName,
		Classes:            verdictClasses,
		DiscriminationGate: gate,
		GlobalChecks:       global,
		Verdict:            topVerdict,
	}
	reconcile := p139ReconcileFile{
		Schema:  p139ReconcileSch,
		Total:   totalObserved,
		Classes: map[string]p139ReconcileClass{},
	}
	for _, class := range p139Classes() {
		reconcile.Classes[class] = p139ReconcileClass{
			Rounds: reconcileRounds[class],
			States: reconcileStates[class],
		}
	}
	return verdict, reconcile, cutEntries, observations, len(journalEntries), problems
}

func p139SlotHeaderBytes(payloadLen uint64, payload []byte) []byte {
	header := replaySlotHeader(payloadLen)
	raw := make([]byte, 0, replaySlotHeaderSize+len(payload))
	raw = append(raw, header[:]...)
	raw = append(raw, payload...)
	return raw
}

func p139FlipFirstHexChar(value string) string {
	if value == "" {
		return "0"
	}
	first := "0"
	if strings.HasPrefix(value, "0") {
		first = "1"
	}
	return first + value[1:]
}

// p139ClassPayloads computes the exact per-class slot payload bytes through the
// real request/receipt/intent helpers and canonical encoding. Every round of a
// class publishes these bytes; L and T differ.
func p139ClassPayloads(t *testing.T) map[string][]byte {
	t.Helper()
	payloads := make(map[string][]byte, 2)
	for _, class := range p139Classes() {
		requestID := p139RequestIDForClass(class)
		request := replayStoreRequestRecord(t, requestID)
		var record any
		if class == p139ClassLaunch {
			record = launchReceiptRecordFor(t, request)
		} else {
			record = terminalIntentRecordFor(t, request, "completion-"+requestID)
		}
		canonical, err := evidence.EncodeCanonical(record)
		if err != nil {
			t.Fatalf("encode %s class payload: %v", class, err)
		}
		payloads[class] = append(canonical, '\n')
	}
	return payloads
}

func p139BuildStateFixture(t *testing.T, out string, payloads map[string][]byte) {
	t.Helper()
	plan := p139BuildPlan()
	stages := p139Stages()
	premise := p139PremiseFile{
		Schema:                      p139PremiseSchema,
		Platform:                    "windows",
		Premise:                     p139PremiseName,
		BuildTags:                   []string{"p139native", "c6slot"},
		Volume:                      p139VolumePremise{Satisfied: true, DriveType: "fixed", Filesystem: "NTFS", Local: true},
		Injection:                   "process-kill",
		PowerLossCovered:            false,
		RoundsPerCell:               p139RoundsPerCell,
		Classes:                     p139Classes(),
		Stages:                      stages,
		LaunchIntentPayloadBytes:    len(payloads[p139ClassLaunch]),
		TerminalIntentPayloadBytes:  len(payloads[p139ClassTerminal]),
		LaunchIntentPayloadSha256:   p139SHA256Hex(payloads[p139ClassLaunch]),
		TerminalIntentPayloadSha256: p139SHA256Hex(payloads[p139ClassTerminal]),
	}
	if err := p139WriteJSONFile(filepath.Join(out, "premise.json"), premise); err != nil {
		t.Fatalf("write fixture premise: %v", err)
	}
	if err := p139WriteJSONFile(filepath.Join(out, "matrix", "plan.json"), plan); err != nil {
		t.Fatalf("write fixture plan: %v", err)
	}
	journalPath := filepath.Join(out, "journal.jsonl")
	var lastJournal []byte
	for seq, entry := range plan {
		roundDir := filepath.Join(out, "rounds", entry.RoundID)
		if err := os.MkdirAll(roundDir, 0o755); err != nil {
			t.Fatalf("create fixture round directory: %v", err)
		}
		requestID := p139RequestIDForClass(entry.Class)
		payload := payloads[entry.Class]
		stageIndex := p139StageIndex(entry.Stage)
		trace := make([]string, stageIndex+1)
		copy(trace, stages[:stageIndex+1])
		mechanisms := append([]string{}, p139ExpectedMechanisms(entry.Stage)...)
		pid := 1000 + seq + 1
		marker := p139MarkerFile{
			Schema:     p139MarkerSchema,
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
		reopen := p139ReopenObservation{PrebuildSetConsistent: true, State: p139StateAbsent}
		switch entry.Stage {
		case replaySlotStageCreated:
			slotBytes = p139SlotHeaderBytes(0, nil)
		case replaySlotStageWritten, replaySlotStageDataSynced:
			slotBytes = p139SlotHeaderBytes(0, payload)
		default:
			slotBytes = p139SlotHeaderBytes(uint64(len(payload)), payload)
			reopen.State = p139StateDispatchedUnknown
			reopen.Found = true
			reopen.DecodeOk = true
		}
		if _, err := p139FinalizeRound(roundDir, journalPath, entry, requestID, pid, true, 1, entry.Stage, reopen, slotBytes, "", "", "", seq+1, lastJournal); err != nil {
			t.Fatalf("finalize fixture round %s: %v", entry.RoundID, err)
		}
		line, err := p139LastJournalLine(journalPath)
		if err != nil {
			t.Fatalf("read fixture journal line: %v", err)
		}
		lastJournal = line
	}
}

// p139DecodeRoundEvidenceStrict validates exact keys and required field types
// before returning the decoded round record; it returns a diagnostic string on
// failure instead of calling t.Fatal so pins can report per-round errors.
func p139DecodeRoundEvidenceStrict(raw []byte) (p139RoundRecord, string) {
	object, ok := p139RawJSONObject(raw)
	if !ok {
		return p139RoundRecord{}, "round.json is not a JSON object"
	}
	if keyProblem := p139ExactKeyProblem(object, p139RoundRequiredKeys, p139RoundOptionalKeys); keyProblem != "" {
		return p139RoundRecord{}, "round.json keys mismatch: " + keyProblem
	}
	round, fieldProblems := p139DecodeRoundStrict(object)
	if len(fieldProblems) != 0 {
		return p139RoundRecord{}, "round.json field/type validation failed: " + strings.Join(fieldProblems, "; ")
	}
	return round, ""
}

// p139ReadRoundRecordStrict decodes a round.json fixture only after exact
// key-set validation and strict required-field type validation.
func p139ReadRoundRecordStrict(t *testing.T, raw []byte, label string) p139RoundRecord {
	t.Helper()
	round, problem := p139DecodeRoundEvidenceStrict(raw)
	if problem != "" {
		t.Fatalf("%s: %s", label, problem)
	}
	return round
}

// p139ReadPlanEntriesStrict decodes a plan.json fixture only after exact
// per-entry key-set validation and strict field type validation.
func p139ReadPlanEntriesStrict(t *testing.T, raw []byte) []p139PlanEntry {
	t.Helper()
	trimmed := p139TrimJSON(raw)
	var rawEntries []json.RawMessage
	if err := json.Unmarshal(trimmed, &rawEntries); err != nil {
		t.Fatalf("decode plan: %v", err)
	}
	entries := make([]p139PlanEntry, len(rawEntries))
	for index, rawEntry := range rawEntries {
		object, ok := p139RawJSONObject(rawEntry)
		if !ok {
			t.Fatalf("plan entry %d is not a JSON object", index)
		}
		if keyProblem := p139ExactKeyProblem(object, p139PlanEntryKeys, nil); keyProblem != "" {
			t.Fatalf("plan entry %d keys mismatch: %s", index, keyProblem)
		}
		entry, fieldProblems := p139DecodePlanEntryStrict(object)
		if len(fieldProblems) != 0 {
			t.Fatalf("plan entry %d field/type validation failed: %s", index, strings.Join(fieldProblems, "; "))
		}
		entries[index] = entry
	}
	return entries
}

// p139ReadJournalLineStrict decodes one journal line only after exact key-set
// validation and strict field type validation.
func p139ReadJournalLineStrict(t *testing.T, raw []byte) p139JournalLine {
	t.Helper()
	object, ok := p139RawJSONObject(raw)
	if !ok {
		t.Fatalf("journal line is not a JSON object")
	}
	if keyProblem := p139ExactKeyProblem(object, p139JournalKeys, nil); keyProblem != "" {
		t.Fatalf("journal line keys mismatch: %s", keyProblem)
	}
	entry, fieldProblems := p139DecodeJournalStrict(object)
	if len(fieldProblems) != 0 {
		t.Fatalf("journal line field/type validation failed: %s", strings.Join(fieldProblems, "; "))
	}
	return entry
}

func p139RewriteStateSlot(t *testing.T, out, roundID string, slotBytes []byte, mutate func(*p139RoundRecord)) {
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
	round := p139ReadRoundRecordStrict(t, raw, "fixture round "+roundID)
	round.SlotSize = len(slotBytes)
	round.SlotSha256 = p139SHA256Hex(slotBytes)
	round.HeaderMagicOk = p139HeaderMagicOK(slotBytes)
	round.HeaderPayloadLen = 0
	if len(slotBytes) >= replaySlotHeaderSize {
		round.HeaderPayloadLen = binary.LittleEndian.Uint64(slotBytes[len(replaySlotMagic):replaySlotHeaderSize])
	}
	if mutate != nil {
		mutate(&round)
	}
	if err := p139WriteJSONFile(roundPath, round); err != nil {
		t.Fatalf("write fixture round %s: %v", roundID, err)
	}
}

// p139ResyncStateJournal rewrites journal.jsonl from the current round/marker/
// slot bytes in deterministic plan order, recomputing the prev hash chain.
// The round decode is lenient about pid: a type-error fixture keeps the numeric
// value in the journal (matching the PS Sync-P139Journal cast) while the
// round.json field itself carries the wrong type.
func p139ResyncStateJournal(t *testing.T, out string) {
	t.Helper()
	plan := p139BuildPlan()
	journalPath := filepath.Join(out, "journal.jsonl")
	lines := make([][]byte, 0, len(plan))
	prev := p139ZerosSHA256()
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
		roundObject, roundObjectOK := p139RawJSONObject(roundBytes)
		if !roundObjectOK {
			t.Fatalf("resync round %s is not a JSON object", entry.RoundID)
		}
		if keyProblem := p139ExactKeyProblem(roundObject, p139RoundRequiredKeys, p139RoundOptionalKeys); keyProblem != "" {
			t.Fatalf("resync round %s keys mismatch: %s", entry.RoundID, keyProblem)
		}
		roundIDValue, roundIDOK := p139RawStrict[string](roundObject["roundId"])
		classValue, classOK := p139RawStrict[string](roundObject["class"])
		stageValue, stageOK := p139RawStrict[string](roundObject["stage"])
		if !roundIDOK || !classOK || !stageOK {
			t.Fatalf("resync round %s has non-string roundId/class/stage", entry.RoundID)
		}
		pid := 0
		if pidValue, pidOK := p139RawStrict[int](roundObject["pid"]); pidOK {
			pid = pidValue
		} else if pidText, textOK := p139RawStrict[string](roundObject["pid"]); textOK {
			if parsed, parseErr := strconv.Atoi(pidText); parseErr == nil {
				pid = parsed
			}
		}
		line := p139JournalLine{
			Seq:          seq + 1,
			RoundID:      roundIDValue,
			Class:        classValue,
			Stage:        stageValue,
			PID:          pid,
			MarkerSha256: p139SHA256Hex(markerBytes),
			SlotSha256:   p139SHA256Hex(slotBytes),
			RoundSha256:  p139SHA256Hex(roundBytes),
			Prev:         prev,
		}
		lineBytes, err := json.Marshal(line)
		if err != nil {
			t.Fatalf("resync marshal line: %v", err)
		}
		lines = append(lines, lineBytes)
		prev = p139SHA256Hex(lineBytes)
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

// p139RewriteRoundFieldAsString rewrites an integer round.json field as its
// numeric string value (type error fixture) without touching other fields.
func p139RewriteRoundFieldAsString(t *testing.T, out, roundID, field string) {
	t.Helper()
	path := filepath.Join(out, "rounds", roundID, "round.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read round %s: %v", roundID, err)
	}
	object, ok := p139RawJSONObject(raw)
	if !ok {
		t.Fatalf("round %s is not a JSON object", roundID)
	}
	if keyProblem := p139ExactKeyProblem(object, p139RoundRequiredKeys, p139RoundOptionalKeys); keyProblem != "" {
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

// p139RewriteRoundFieldRaw replaces one round.json field with the supplied raw
// JSON token (e.g. null, a number or a string) without touching other fields.
func p139RewriteRoundFieldRaw(t *testing.T, out, roundID, field, rawJSON string) {
	t.Helper()
	path := filepath.Join(out, "rounds", roundID, "round.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read round %s: %v", roundID, err)
	}
	object, ok := p139RawJSONObject(raw)
	if !ok {
		t.Fatalf("round %s is not a JSON object", roundID)
	}
	if keyProblem := p139ExactKeyProblem(object, p139RoundRequiredKeys, p139RoundOptionalKeys); keyProblem != "" {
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

// p139RewriteRoundReopenFieldRaw replaces one round.json reopen field with the
// supplied raw JSON token after exact-key validation.
func p139RewriteRoundReopenFieldRaw(t *testing.T, out, roundID, field, rawJSON string) {
	t.Helper()
	path := filepath.Join(out, "rounds", roundID, "round.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read round %s: %v", roundID, err)
	}
	object, ok := p139RawJSONObject(raw)
	if !ok {
		t.Fatalf("round %s is not a JSON object", roundID)
	}
	if keyProblem := p139ExactKeyProblem(object, p139RoundRequiredKeys, p139RoundOptionalKeys); keyProblem != "" {
		t.Fatalf("round %s keys mismatch: %s", roundID, keyProblem)
	}
	reopenRaw, exists := object["reopen"]
	if !exists {
		t.Fatalf("round %s has no reopen field", roundID)
	}
	reopenObject, reopenOK := p139RawJSONObject(reopenRaw)
	if !reopenOK {
		t.Fatalf("round %s reopen is not a JSON object", roundID)
	}
	if keyProblem := p139ExactKeyProblem(reopenObject, p139ReopenKeys, nil); keyProblem != "" {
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

// p139RewriteMarkerFieldRaw replaces one marker.json field with the supplied
// raw JSON token after exact-key validation.
func p139RewriteMarkerFieldRaw(t *testing.T, out, roundID, field, rawJSON string) {
	t.Helper()
	path := filepath.Join(out, "rounds", roundID, "marker.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read marker %s: %v", roundID, err)
	}
	object, ok := p139RawJSONObject(raw)
	if !ok {
		t.Fatalf("marker %s is not a JSON object", roundID)
	}
	if keyProblem := p139ExactKeyProblem(object, p139MarkerKeys, nil); keyProblem != "" {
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

// p139ResyncRoundMarkerHashRaw updates round.json markerSha256 from the
// current marker.json bytes without decoding the round into a typed struct.
func p139ResyncRoundMarkerHashRaw(t *testing.T, out, roundID string) {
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
	object, ok := p139RawJSONObject(raw)
	if !ok {
		t.Fatalf("round %s is not a JSON object", roundID)
	}
	if keyProblem := p139ExactKeyProblem(object, p139RoundRequiredKeys, p139RoundOptionalKeys); keyProblem != "" {
		t.Fatalf("round %s keys mismatch: %s", roundID, keyProblem)
	}
	encodedHash, err := json.Marshal(p139SHA256Hex(markerBytes))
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

// p139RewritePremiseFieldRaw replaces one premise.json field with the supplied
// raw JSON token after exact-key validation.
func p139RewritePremiseFieldRaw(t *testing.T, out, field, rawJSON string) {
	t.Helper()
	path := filepath.Join(out, "premise.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read premise: %v", err)
	}
	object, ok := p139RawJSONObject(raw)
	if !ok {
		t.Fatalf("premise is not a JSON object")
	}
	if keyProblem := p139ExactKeyProblem(object, p139PremiseKeys, nil); keyProblem != "" {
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

// p139RenamePlanEntryKey renames one plan entry key while preserving its value.
func p139RenamePlanEntryKey(t *testing.T, out string, index int, oldKey, newKey string) {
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
		if keyProblem := p139ExactKeyProblem(entry, p139PlanEntryKeys, nil); keyProblem != "" {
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

func TestP139VerdictStateRules(t *testing.T) {
	stages := p139Stages()
	prefixWritten := stages[:4]
	prefixSynced := stages[:5]
	mechFor := func(stage string) []string {
		return p139ExpectedMechanisms(stage)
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
		if got := p139TraceBindingOK(tc.trace, tc.cut); got != tc.want {
			t.Errorf("p139TraceBindingOK(%s) = %t, want %t", tc.name, got, tc.want)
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
		{"header-written absent complete trace", replaySlotStageHeaderWritten, prefixWritten, mechFor(replaySlotStageHeaderWritten), true, p139StateAbsent, true},
		{"header-synced absent complete trace", replaySlotStageHeaderSynced, prefixSynced, mechFor(replaySlotStageHeaderSynced), true, p139StateAbsent, true},
		{"header-synced dispatched not counterexample", replaySlotStageHeaderSynced, prefixSynced, mechFor(replaySlotStageHeaderSynced), true, p139StateDispatchedUnknown, false},
		{"header-synced corruption fail-closed", replaySlotStageHeaderSynced, prefixSynced, mechFor(replaySlotStageHeaderSynced), true, p139StateCorruption, false},
		{"header-synced shortened trace", replaySlotStageHeaderSynced, prefixWritten, mechFor(replaySlotStageHeaderSynced), true, p139StateAbsent, false},
		{"header-written missing data-synced trace", replaySlotStageHeaderWritten, []string{replaySlotStageCreated, replaySlotStageWritten, replaySlotStageHeaderWritten}, mechFor(replaySlotStageHeaderWritten), true, p139StateAbsent, false},
		{"non header stage absent", replaySlotStageDataSynced, stages[:3], mechFor(replaySlotStageDataSynced), true, p139StateAbsent, false},
		{"marker missing", replaySlotStageHeaderSynced, prefixSynced, mechFor(replaySlotStageHeaderSynced), false, p139StateAbsent, false},
		{"header-synced missing flush-2 mechanism", replaySlotStageHeaderSynced, prefixSynced, []string{p139MechFlush1, p139MechHeaderWrite}, true, p139StateAbsent, false},
	}
	for _, tc := range counterexampleCases {
		if got := p139AttributableCounterexample(tc.stage, tc.trace, tc.mechanisms, tc.markerOK, tc.state); got != tc.want {
			t.Errorf("p139AttributableCounterexample(%s) = %t, want %t", tc.name, got, tc.want)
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
		got := p139ClassVerdict(tc.structurallyValid, tc.counterexamples, tc.requirementA, tc.requirementB, tc.requirementC)
		if got != tc.want {
			t.Errorf("p139ClassVerdict(%s) = %s, want %s", tc.name, got, tc.want)
		}
	}

	cleanGlobal := p139GlobalChecks{TotalRounds: p139TotalRounds, JournalBindings: p139TotalRounds, PremiseSatisfied: true}
	bothValid := map[string]bool{p139ClassLaunch: true, p139ClassTerminal: true}
	disprovenVerdicts := map[string]string{p139ClassLaunch: "disproven", p139ClassTerminal: "proven"}
	provenVerdicts := map[string]string{p139ClassLaunch: "proven", p139ClassTerminal: "proven"}
	if got := p139TopVerdict(disprovenVerdicts, bothValid, map[string]int{p139ClassLaunch: 1}, true, cleanGlobal); got != "disproven" {
		t.Errorf("p139TopVerdict(structurally valid counterexample) = %s, want disproven", got)
	}
	if got := p139TopVerdict(disprovenVerdicts, map[string]bool{p139ClassLaunch: false, p139ClassTerminal: true}, map[string]int{p139ClassLaunch: 1}, true, cleanGlobal); got != "unresolved" {
		t.Errorf("p139TopVerdict(structurally invalid counterexample) = %s, want unresolved", got)
	}
	if got := p139TopVerdict(provenVerdicts, bothValid, map[string]int{}, true, cleanGlobal); got != "proven" {
		t.Errorf("p139TopVerdict(both proven) = %s, want proven", got)
	}
	if got := p139TopVerdict(provenVerdicts, map[string]bool{p139ClassLaunch: false, p139ClassTerminal: true}, map[string]int{}, true, cleanGlobal); got != "unresolved" {
		t.Errorf("p139TopVerdict(structurally invalid proven) = %s, want unresolved", got)
	}
	if got := p139TopVerdict(provenVerdicts, bothValid, map[string]int{}, false, cleanGlobal); got != "unresolved" {
		t.Errorf("p139TopVerdict(gate false) = %s, want unresolved", got)
	}
	dirtyGlobal := cleanGlobal
	dirtyGlobal.Corruption = 1
	if got := p139TopVerdict(provenVerdicts, bothValid, map[string]int{}, true, dirtyGlobal); got != "unresolved" {
		t.Errorf("p139TopVerdict(corruption) = %s, want unresolved", got)
	}
	if got := p139TopVerdict(disprovenVerdicts, bothValid, map[string]int{p139ClassLaunch: 1}, true, dirtyGlobal); got != "unresolved" {
		t.Errorf("p139TopVerdict(corruption overrides counterexample) = %s, want unresolved", got)
	}

	// Fixture-backed state tests: every case starts from a clean proven matrix
	// and mutates one structural or evidence property.
	payloads := p139ClassPayloads(t)
	if bytes.Equal(payloads[p139ClassLaunch], payloads[p139ClassTerminal]) {
		t.Fatal("L and T class payloads must differ")
	}
	newFixture := func(t *testing.T, name string) string {
		t.Helper()
		dir := filepath.Join(t.TempDir(), name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("create fixture dir: %v", err)
		}
		p139BuildStateFixture(t, dir, payloads)
		return dir
	}

	baseDir := newFixture(t, "base")
	baseVerdict, baseReconcile, _, _, baseJournalLines, baseProblems := p139RecomputeVerdict(baseDir, payloads)
	if len(baseProblems) != 0 {
		t.Fatalf("clean fixture problems: %v", baseProblems)
	}
	if baseVerdict.Verdict != "proven" || baseReconcile.Total != p139TotalRounds || baseJournalLines != p139TotalRounds {
		t.Fatalf("clean fixture verdict=%s total=%d journal=%d, want proven/50/50", baseVerdict.Verdict, baseReconcile.Total, baseJournalLines)
	}

	// R2-2: the actual on-disk matrix/plan.json is part of the structural
	// gate. Missing or mismatched plans can never produce proven.
	dir := newFixture(t, "missing-plan")
	if err := os.Remove(filepath.Join(dir, "matrix", "plan.json")); err != nil {
		t.Fatalf("remove fixture plan: %v", err)
	}
	verdict, _, _, _, _, _ := p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p139ClassLaunch].Verdict != "unresolved" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
		t.Errorf("missing plan verdict = %s (%s/%s), want unresolved/unresolved/unresolved", verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
	}

	dir = newFixture(t, "wrong-plan")
	planPath := filepath.Join(dir, "matrix", "plan.json")
	planRaw, err := os.ReadFile(planPath)
	if err != nil {
		t.Fatalf("read fixture plan: %v", err)
	}
	diskPlan := p139ReadPlanEntriesStrict(t, planRaw)
	diskPlan[0].RoundID = "L-slot-created-99"
	if err := p139WriteJSONFile(planPath, diskPlan); err != nil {
		t.Fatalf("write wrong plan: %v", err)
	}
	verdict, _, _, _, _, _ = p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p139ClassLaunch].Verdict != "unresolved" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
		t.Errorf("wrong plan verdict = %s (%s/%s), want unresolved/unresolved/unresolved", verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
	}

	// R2-2: a JSON null round.json is not observed and is structurally
	// invalid on both Go and PS; it must not be counted in the totals.
	var reconcile p139ReconcileFile
	dir = newFixture(t, "null-round")
	if err := os.WriteFile(filepath.Join(dir, "rounds", "T-slot-created-1", "round.json"), []byte("null\n"), 0o644); err != nil {
		t.Fatalf("write null round.json: %v", err)
	}
	verdict, reconcile, _, _, _, _ = p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p139ClassLaunch].Verdict != "proven" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
		t.Errorf("null round verdict = %s (%s/%s), want unresolved/proven/unresolved", verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
	}
	if verdict.GlobalChecks.TotalRounds != 49 || verdict.GlobalChecks.JournalBindings != 49 || reconcile.Total != 49 {
		t.Errorf("null round totals = %d/%d reconcile=%d, want 49/49/49", verdict.GlobalChecks.TotalRounds, verdict.GlobalChecks.JournalBindings, reconcile.Total)
	}
	if reconcile.Classes[p139ClassLaunch].Rounds != 25 || reconcile.Classes[p139ClassTerminal].Rounds != 24 {
		t.Errorf("null round reconcile rounds = L:%d T:%d, want 25/24", reconcile.Classes[p139ClassLaunch].Rounds, reconcile.Classes[p139ClassTerminal].Rounds)
	}

	// R3-1: plan keys are matched exactly and case-sensitively. Renaming
	// roundId to ROUNDID (same value) must fail the structural plan gate.
	dir = newFixture(t, "plan-key-case-mismatch")
	p139RenamePlanEntryKey(t, dir, 0, "roundId", "ROUNDID")
	verdict, _, _, _, _, keyProblems := p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p139ClassLaunch].Verdict != "unresolved" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
		t.Errorf("plan key case mismatch verdict = %s (%s/%s), want unresolved/unresolved/unresolved", verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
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

	// R3-2: a round whose root is a JSON object is still observed even when
	// one field has the wrong type; the type error is structural, not a skip.
	dir = newFixture(t, "round-field-type-error")
	p139RewriteRoundFieldAsString(t, dir, "T-slot-created-1", "pid")
	p139ResyncStateJournal(t, dir)
	verdict, reconcile, _, _, _, typeProblems := p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p139ClassLaunch].Verdict != "proven" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
		t.Errorf("round field type error verdict = %s (%s/%s), want unresolved/proven/unresolved", verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
	}
	if verdict.GlobalChecks.TotalRounds != 50 || verdict.Classes[p139ClassTerminal].RoundsObserved != 25 || reconcile.Total != 50 || reconcile.Classes[p139ClassTerminal].Rounds != 25 {
		t.Errorf("round field type error observed counts = total:%d T:%d reconcile:%d/%d, want 50/25/50/25", verdict.GlobalChecks.TotalRounds, verdict.Classes[p139ClassTerminal].RoundsObserved, reconcile.Total, reconcile.Classes[p139ClassTerminal].Rounds)
	}
	if verdict.GlobalChecks.Corruption != 0 {
		t.Errorf("round field type error corruption = %d, want 0", verdict.GlobalChecks.Corruption)
	}
	foundTypeProblem := false
	for _, problem := range typeProblems {
		if strings.Contains(problem, "round T-slot-created-1: round.json field/type validation failed") {
			foundTypeProblem = true
		}
	}
	if !foundTypeProblem {
		t.Errorf("round field type error problems = %v, want explicit field/type diagnostic", typeProblems)
	}

	// R3-2 parity: T pid type error plus a valid L attributable counterexample
	// keeps both classes observed (50 total) and yields disproven in Go and PS.
	dir = newFixture(t, "round-field-type-error-plus-l-counterexample")
	p139RewriteStateSlot(t, dir, "L-slot-header-synced-1", p139SlotHeaderBytes(0, nil), func(round *p139RoundRecord) {
		round.Reopen = p139ReopenObservation{PrebuildSetConsistent: true, State: p139StateAbsent, Found: false, DecodeOk: false, Corruption: false}
	})
	p139RewriteRoundFieldAsString(t, dir, "T-slot-created-1", "pid")
	p139ResyncStateJournal(t, dir)
	verdict, reconcile, _, _, _, _ = p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "disproven" || verdict.Classes[p139ClassLaunch].Verdict != "disproven" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
		t.Errorf("round field type error + L counterexample verdict = %s (%s/%s), want disproven/disproven/unresolved", verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
	}
	if verdict.GlobalChecks.TotalRounds != 50 || verdict.GlobalChecks.Corruption != 0 || reconcile.Total != 50 {
		t.Errorf("round field type error + L counterexample counts = total:%d corruption:%d reconcile:%d, want 50/0/50", verdict.GlobalChecks.TotalRounds, verdict.GlobalChecks.Corruption, reconcile.Total)
	}

	// R3-2 fail-closed: T pid type error plus a corrupt T slot.bin is
	// unresolved with corruption counted, and raw corruption overrides the L
	// attributable counterexample.
	dir = newFixture(t, "round-field-type-error-plus-slot-corruption")
	p139RewriteStateSlot(t, dir, "L-slot-header-synced-1", p139SlotHeaderBytes(0, nil), func(round *p139RoundRecord) {
		round.Reopen = p139ReopenObservation{PrebuildSetConsistent: true, State: p139StateAbsent, Found: false, DecodeOk: false, Corruption: false}
	})
	corruptBaseSlot, corruptReadErr := os.ReadFile(filepath.Join(dir, "rounds", "T-slot-created-1", "slot.bin"))
	if corruptReadErr != nil {
		t.Fatalf("read type-error corruption fixture slot: %v", corruptReadErr)
	}
	corruptSlot := append([]byte{}, corruptBaseSlot...)
	corruptSlot[0] = 0x58
	p139RewriteStateSlot(t, dir, "T-slot-created-1", corruptSlot, func(round *p139RoundRecord) {
		round.Reopen = p139ReopenObservation{PrebuildSetConsistent: true, State: p139StateCorruption, Found: false, DecodeOk: false, Corruption: true}
	})
	p139RewriteRoundFieldAsString(t, dir, "T-slot-created-1", "pid")
	p139ResyncStateJournal(t, dir)
	verdict, reconcile, _, _, _, _ = p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p139ClassLaunch].Verdict != "unresolved" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
		t.Errorf("round field type error + slot corruption verdict = %s (%s/%s), want unresolved/unresolved/unresolved", verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
	}
	if verdict.GlobalChecks.Corruption != 1 || verdict.GlobalChecks.TotalRounds != 50 || reconcile.Total != 50 {
		t.Errorf("round field type error + slot corruption counts = corruption:%d total:%d reconcile:%d, want 1/50/50", verdict.GlobalChecks.Corruption, verdict.GlobalChecks.TotalRounds, reconcile.Total)
	}

	// R4-1: required evidence field types are validated strictly on both Go
	// and PS. JSON null must never decode to a zero value that satisfies an
	// expected value (e.g. headerPayloadLen null vs a T-slot-created 0 header).
	r41Cases := []struct {
		name        string
		mutate      func(t *testing.T, dir string)
		wantProblem string
		premiseOnly bool
	}{
		{
			name: "round-headerpayloadlen-null",
			mutate: func(t *testing.T, dir string) {
				p139RewriteRoundFieldRaw(t, dir, "T-slot-created-1", "headerPayloadLen", "null")
				p139ResyncStateJournal(t, dir)
			},
			wantProblem: "headerPayloadLen must not be JSON null",
		},
		{
			name: "round-recordedat-nonstring",
			mutate: func(t *testing.T, dir string) {
				p139RewriteRoundFieldRaw(t, dir, "T-slot-created-1", "recordedAt", "1700000000")
				p139ResyncStateJournal(t, dir)
			},
			wantProblem: "recordedAt must be a JSON string",
		},
		{
			name: "round-recordedat-null",
			mutate: func(t *testing.T, dir string) {
				p139RewriteRoundFieldRaw(t, dir, "T-slot-created-1", "recordedAt", "null")
				p139ResyncStateJournal(t, dir)
			},
			wantProblem: "recordedAt must not be JSON null",
		},
		{
			name: "round-slotsize-string",
			mutate: func(t *testing.T, dir string) {
				p139RewriteRoundFieldRaw(t, dir, "T-slot-created-1", "slotSize", "\"16\"")
				p139ResyncStateJournal(t, dir)
			},
			wantProblem: "slotSize must be a JSON integer",
		},
		{
			name: "round-error-null",
			mutate: func(t *testing.T, dir string) {
				p139RewriteRoundFieldRaw(t, dir, "T-slot-created-1", "error", "null")
				p139ResyncStateJournal(t, dir)
			},
			wantProblem: "error must be a JSON string when present",
		},
		{
			name: "round-reopen-found-null",
			mutate: func(t *testing.T, dir string) {
				p139RewriteRoundReopenFieldRaw(t, dir, "T-slot-created-1", "found", "null")
				p139ResyncStateJournal(t, dir)
			},
			wantProblem: "reopen.found must not be JSON null",
		},
		{
			name: "marker-cutat-number",
			mutate: func(t *testing.T, dir string) {
				p139RewriteMarkerFieldRaw(t, dir, "T-slot-created-1", "cutAt", "1700000000")
				p139ResyncRoundMarkerHashRaw(t, dir, "T-slot-created-1")
				p139ResyncStateJournal(t, dir)
			},
			wantProblem: "marker.json field/type validation failed",
		},
		{
			name: "premise-powerloss-null",
			mutate: func(t *testing.T, dir string) {
				p139RewritePremiseFieldRaw(t, dir, "powerLossCovered", "null")
			},
			wantProblem: "premise.json field/type validation failed: powerLossCovered must not be JSON null",
			premiseOnly: true,
		},
	}
	for _, tc := range r41Cases {
		dir = newFixture(t, tc.name)
		tc.mutate(t, dir)
		verdict, reconcile, _, _, _, fieldProblems := p139RecomputeVerdict(dir, payloads)
		if tc.premiseOnly {
			if verdict.Verdict != "unresolved" || verdict.Classes[p139ClassLaunch].Verdict != "unresolved" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
				t.Errorf("%s verdict = %s (%s/%s), want unresolved/unresolved/unresolved", tc.name, verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
			}
			if verdict.GlobalChecks.PremiseSatisfied {
				t.Errorf("%s premiseSatisfied = true, want false", tc.name)
			}
		} else {
			if verdict.Verdict != "unresolved" || verdict.Classes[p139ClassLaunch].Verdict != "proven" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
				t.Errorf("%s verdict = %s (%s/%s), want unresolved/proven/unresolved", tc.name, verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
			}
			if verdict.GlobalChecks.TotalRounds != p139TotalRounds || reconcile.Total != p139TotalRounds {
				t.Errorf("%s totals = %d/%d, want %d/%d", tc.name, verdict.GlobalChecks.TotalRounds, reconcile.Total, p139TotalRounds, p139TotalRounds)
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

	// R2-3: a natural self-exit (killed=false) with an error diagnostic is
	// structurally invalid and can never be counted as a valid injection.
	dir = newFixture(t, "not-killed")
	notKilledSlot, err := os.ReadFile(filepath.Join(dir, "rounds", "T-slot-created-1", "slot.bin"))
	if err != nil {
		t.Fatalf("read not-killed fixture slot: %v", err)
	}
	p139RewriteStateSlot(t, dir, "T-slot-created-1", notKilledSlot, func(round *p139RoundRecord) {
		round.Killed = false
		round.ExitCode = 3
		round.Error = "helper self-exit bound reached"
	})
	p139ResyncStateJournal(t, dir)
	verdict, _, _, _, _, _ = p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p139ClassLaunch].Verdict != "proven" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
		t.Errorf("not-killed round verdict = %s (%s/%s), want unresolved/proven/unresolved", verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
	}

	// Broken journal prev hash chain: structural failure must never be proven.
	dir = newFixture(t, "journal-chain-break")
	journalPath := filepath.Join(dir, "journal.jsonl")
	journalRaw, err := os.ReadFile(journalPath)
	if err != nil {
		t.Fatalf("read fixture journal: %v", err)
	}
	journalLines := bytes.Split(bytes.TrimRight(journalRaw, "\n"), []byte("\n"))
	brokenLine := p139ReadJournalLineStrict(t, journalLines[20])
	brokenLine.Prev = p139FlipFirstHexChar(brokenLine.Prev)
	brokenBytes, err := json.Marshal(brokenLine)
	if err != nil {
		t.Fatalf("marshal broken journal line: %v", err)
	}
	journalLines[20] = brokenBytes
	if err := os.WriteFile(journalPath, append(bytes.Join(journalLines, []byte("\n")), '\n'), 0o644); err != nil {
		t.Fatalf("write broken journal: %v", err)
	}
	verdict, _, _, _, _, _ = p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p139ClassLaunch].Verdict != "unresolved" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
		t.Errorf("broken journal chain verdict = %s (%s/%s), want unresolved/unresolved/unresolved", verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
	}

	// Missing round.json: the missing class loses its observed round; the clean
	// class stays proven; the top verdict is unresolved.
	dir = newFixture(t, "missing-round")
	if err := os.Remove(filepath.Join(dir, "rounds", "T-slot-created-1", "round.json")); err != nil {
		t.Fatalf("remove fixture round.json: %v", err)
	}
	verdict, _, _, _, _, _ = p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p139ClassLaunch].Verdict != "proven" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
		t.Errorf("missing round.json verdict = %s (%s/%s), want unresolved/proven/unresolved", verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
	}
	if verdict.GlobalChecks.TotalRounds != 49 || verdict.GlobalChecks.JournalBindings != 49 {
		t.Errorf("missing round.json total/journal = %d/%d, want 49/49", verdict.GlobalChecks.TotalRounds, verdict.GlobalChecks.JournalBindings)
	}

	// Extra round directory: inventory is a closed set.
	dir = newFixture(t, "extra-round")
	if err := os.MkdirAll(filepath.Join(dir, "rounds", "extra-round-1"), 0o755); err != nil {
		t.Fatalf("create extra round dir: %v", err)
	}
	verdict, _, _, _, _, _ = p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p139ClassLaunch].Verdict != "unresolved" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
		t.Errorf("extra round dir verdict = %s (%s/%s), want unresolved/unresolved/unresolved", verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
	}

	// Corruption: raw slot classification fails closed and increments corruption.
	dir = newFixture(t, "corruption")
	slotRaw, err := os.ReadFile(filepath.Join(dir, "rounds", "T-slot-data-synced-1", "slot.bin"))
	if err != nil {
		t.Fatalf("read fixture corruption slot: %v", err)
	}
	badSlot := append([]byte{}, slotRaw...)
	badSlot[0] = 0x58
	p139RewriteStateSlot(t, dir, "T-slot-data-synced-1", badSlot, func(round *p139RoundRecord) {
		round.Reopen = p139ReopenObservation{PrebuildSetConsistent: true, State: p139StateCorruption, Found: false, DecodeOk: false, Corruption: true}
	})
	p139ResyncStateJournal(t, dir)
	verdict, _, _, _, _, _ = p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.GlobalChecks.Corruption != 1 {
		t.Errorf("corruption verdict = %s corruption=%d, want unresolved/1", verdict.Verdict, verdict.GlobalChecks.Corruption)
	}
	if verdict.Classes[p139ClassLaunch].Verdict != "unresolved" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
		t.Errorf("corruption class verdicts = %s/%s, want unresolved/unresolved", verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
	}

	// Disproven attributable counterexample: header-synced trace+mechanisms
	// complete, but the slot stayed absent (16-byte empty shape).
	dir = newFixture(t, "counterexample")
	p139RewriteStateSlot(t, dir, "L-slot-header-synced-1", p139SlotHeaderBytes(0, nil), func(round *p139RoundRecord) {
		round.Reopen = p139ReopenObservation{PrebuildSetConsistent: true, State: p139StateAbsent, Found: false, DecodeOk: false, Corruption: false}
	})
	p139ResyncStateJournal(t, dir)
	verdict, _, _, _, _, _ = p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "disproven" || verdict.Classes[p139ClassLaunch].Verdict != "disproven" || verdict.Classes[p139ClassTerminal].Verdict != "proven" || verdict.DiscriminationGate {
		t.Errorf("counterexample verdict = %s (%s/%s gate=%t), want disproven/disproven/proven gate=false", verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict, verdict.DiscriminationGate)
	}

	// Gate failure: a negative-control stage observed committed (outside the
	// allowed absent set) breaks the discrimination gate.
	dir = newFixture(t, "gate-failure")
	payload := payloads[p139ClassTerminal]
	p139RewriteStateSlot(t, dir, "T-slot-written-1", p139SlotHeaderBytes(uint64(len(payload)), payload), func(round *p139RoundRecord) {
		round.Reopen = p139ReopenObservation{PrebuildSetConsistent: true, State: p139StateDispatchedUnknown, Found: true, DecodeOk: true, Corruption: false}
	})
	p139ResyncStateJournal(t, dir)
	verdict, _, _, _, _, _ = p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.DiscriminationGate || verdict.Classes[p139ClassLaunch].Verdict != "proven" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
		t.Errorf("gate failure verdict = %s (gate=%t %s/%s), want unresolved/gate=false/proven/unresolved", verdict.Verdict, verdict.DiscriminationGate, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
	}

	// N-5 parity: a missing T round plus an L counterexample is disproven in
	// both Go and PS (the missing round is structural for T, not corruption).
	dir = newFixture(t, "missing-t-round-with-l-counterexample")
	p139RewriteStateSlot(t, dir, "L-slot-header-synced-1", p139SlotHeaderBytes(0, nil), func(round *p139RoundRecord) {
		round.Reopen = p139ReopenObservation{PrebuildSetConsistent: true, State: p139StateAbsent, Found: false, DecodeOk: false, Corruption: false}
	})
	p139ResyncStateJournal(t, dir)
	if err := os.Remove(filepath.Join(dir, "rounds", "T-slot-created-1", "round.json")); err != nil {
		t.Fatalf("remove fixture T round.json: %v", err)
	}
	verdict, _, _, _, _, _ = p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "disproven" || verdict.Classes[p139ClassLaunch].Verdict != "disproven" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
		t.Errorf("missing T round + L counterexample verdict = %s (%s/%s), want disproven/disproven/unresolved", verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
	}

	// R2-2 parity: a null T round plus a structurally valid L counterexample
	// is disproven in both Go and PS (the counterexample class stays valid;
	// the bad round invalidates only T). Totals match the PS recomputation.
	dir = newFixture(t, "null-t-round-with-l-counterexample")
	p139RewriteStateSlot(t, dir, "L-slot-header-synced-1", p139SlotHeaderBytes(0, nil), func(round *p139RoundRecord) {
		round.Reopen = p139ReopenObservation{PrebuildSetConsistent: true, State: p139StateAbsent, Found: false, DecodeOk: false, Corruption: false}
	})
	p139ResyncStateJournal(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "rounds", "T-slot-created-1", "round.json"), []byte("null\n"), 0o644); err != nil {
		t.Fatalf("write null T round.json: %v", err)
	}
	verdict, reconcile, _, _, _, _ = p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "disproven" || verdict.Classes[p139ClassLaunch].Verdict != "disproven" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
		t.Errorf("null T round + L counterexample verdict = %s (%s/%s), want disproven/disproven/unresolved", verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
	}
	if verdict.GlobalChecks.TotalRounds != 49 || verdict.GlobalChecks.JournalBindings != 49 || reconcile.Total != 49 {
		t.Errorf("null T round + L counterexample totals = %d/%d reconcile=%d, want 49/49/49", verdict.GlobalChecks.TotalRounds, verdict.GlobalChecks.JournalBindings, reconcile.Total)
	}

	// Structural failure (wrong on-disk plan) blocks disproven even when an L
	// counterexample is present.
	dir = newFixture(t, "wrong-plan-with-l-counterexample")
	p139RewriteStateSlot(t, dir, "L-slot-header-synced-1", p139SlotHeaderBytes(0, nil), func(round *p139RoundRecord) {
		round.Reopen = p139ReopenObservation{PrebuildSetConsistent: true, State: p139StateAbsent, Found: false, DecodeOk: false, Corruption: false}
	})
	p139ResyncStateJournal(t, dir)
	planPath = filepath.Join(dir, "matrix", "plan.json")
	planRaw, err = os.ReadFile(planPath)
	if err != nil {
		t.Fatalf("read wrong-plan counterexample plan: %v", err)
	}
	diskPlan = p139ReadPlanEntriesStrict(t, planRaw)
	diskPlan[0].RoundID = "L-slot-created-99"
	if err := p139WriteJSONFile(planPath, diskPlan); err != nil {
		t.Fatalf("write wrong-plan counterexample plan: %v", err)
	}
	verdict, _, _, _, _, _ = p139RecomputeVerdict(dir, payloads)
	if verdict.Verdict != "unresolved" || verdict.Classes[p139ClassLaunch].Verdict != "unresolved" || verdict.Classes[p139ClassTerminal].Verdict != "unresolved" {
		t.Errorf("wrong plan + L counterexample verdict = %s (%s/%s), want unresolved/unresolved/unresolved", verdict.Verdict, verdict.Classes[p139ClassLaunch].Verdict, verdict.Classes[p139ClassTerminal].Verdict)
	}
}

// TestP139MechanismDegradeFlushNotExecuted proves that a publication which
// "returns success" without actually executing the flush is not accepted as
// mechanism evidence: the stage trace reaches slot-header-synced, but the
// mechanism tokens lack flush-2-executed, so the C requirement is false and the
// class verdict cannot be proven. No production code changes; no power loss.
func TestP139MechanismDegradeFlushNotExecuted(t *testing.T) {
	requestID := p139RequestIDForClass(p139ClassLaunch)
	root := t.TempDir()
	store, err := newAgentRunnerReplayStoreAt(root)
	if err != nil {
		t.Fatalf("construct replay store: %v", err)
	}
	if err := store.PrebuildReplaySlots([]string{requestID}); err != nil {
		t.Fatalf("prebuild replay slots: %v", err)
	}
	if !store.slotsActive {
		t.Fatal("prebuild succeeded but the store is not activated")
	}
	store.launchPublicationDurability = PublishDurabilityProven
	request := replayStoreRequestRecord(t, requestID)
	if decision, err := store.RecordRequest(request); err != nil || decision != AgentRunnerReplayDecisionFirstDispatch {
		t.Fatalf("seed persisted request: decision=%s err=%v", decision, err)
	}
	receipt := launchReceiptRecordFor(t, request)
	targetPath, err := store.launchReceiptPath(requestID)
	if err != nil {
		t.Fatalf("launch slot path: %v", err)
	}

	originalHook := replayStorePublishStageHook
	originalHeaderWrite := slotHeaderWriteFn
	originalFlush := slotFlushFn
	defer func() {
		replayStorePublishStageHook = originalHook
		slotHeaderWriteFn = originalHeaderWrite
		slotFlushFn = originalFlush
	}()

	var trace []string
	var cutTrace []string
	replayStorePublishStageHook = func(current string, path string) {
		if !strings.EqualFold(filepath.Clean(path), filepath.Clean(targetPath)) {
			return
		}
		trace = append(trace, current)
		if current == replaySlotStageHeaderSynced {
			cutTrace = append([]string{}, trace...)
		}
	}
	mechanisms := make([]string, 0, 3)
	slotHeaderWriteFn = func(file *os.File, payloadLen uint64) error {
		header := replaySlotHeader(payloadLen)
		if _, err := file.WriteAt(header[len(replaySlotMagic):], int64(len(replaySlotMagic))); err != nil {
			return err
		}
		mechanisms = append(mechanisms, p139MechHeaderWrite)
		return nil
	}
	flushCalls := 0
	slotFlushFn = func(file *os.File) error {
		flushCalls++
		// Degraded arm: report success without calling FlushFileBuffers and
		// without emitting any mechanism token.
		return nil
	}
	decision, err := store.RecordLaunchReceipt(receipt)
	if err != nil || decision != AgentRunnerLaunchDecisionFirstLaunch {
		t.Fatalf("degraded publication = decision:%s err:%v, want first-launch success", decision, err)
	}
	if flushCalls != 2 {
		t.Fatalf("degraded flush calls = %d, want 2 no-op calls", flushCalls)
	}
	if !p139TraceBindingOK(cutTrace, replaySlotStageHeaderSynced) {
		t.Fatalf("stage trace %v does not reach slot-header-synced", cutTrace)
	}
	if p139StringArrayEquals(mechanisms, p139ExpectedMechanisms(replaySlotStageHeaderSynced)) {
		t.Fatalf("degraded mechanisms %v unexpectedly equal expected tokens", mechanisms)
	}
	if p139MechanismEvidenceOK(replaySlotStageHeaderSynced, cutTrace, mechanisms) {
		t.Fatalf("degraded mechanisms %v unexpectedly accepted as mechanism evidence", mechanisms)
	}
	for _, token := range mechanisms {
		if token == p139MechFlush2 {
			t.Fatalf("degraded mechanisms %v unexpectedly contain %s", mechanisms, p139MechFlush2)
		}
	}
	// Requirement C derives from trace + mechanism tokens only: with the no-op
	// flush the full per-class C requirement is false and the class verdict is
	// unresolved, never proven.
	requirementC := p139MechanismEvidenceOK(replaySlotStageHeaderWritten, cutTrace[:4], mechanisms) &&
		p139MechanismEvidenceOK(replaySlotStageHeaderSynced, cutTrace, mechanisms)
	if requirementC {
		t.Fatal("degraded mechanism tokens must not satisfy requirement C")
	}
	if got := p139ClassVerdict(true, 0, true, true, requirementC); got != "unresolved" {
		t.Fatalf("class verdict with mechanism C false = %s, want unresolved", got)
	}
	// The slot header is committed on disk even though the flush never ran:
	// "returned success" is not "actually flushed".
	raw, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatalf("read committed slot: %v", err)
	}
	if len(raw) < replaySlotHeaderSize {
		t.Fatalf("committed slot is %d bytes, shorter than header", len(raw))
	}
	if got := binary.LittleEndian.Uint64(raw[len(replaySlotMagic):replaySlotHeaderSize]); got == 0 {
		t.Fatal("degraded arm did not commit the slot header")
	}
}

// TestP139ReopenPrecheckRejectsMissingPrebuild pins F-5: a missing
// prebuild-set.jsonl or one of the four slots is reported as an inconsistent
// reopen and is never silently rebuilt by PrebuildReplaySlots.
func TestP139ReopenPrecheckRejectsMissingPrebuild(t *testing.T) {
	for _, missing := range []string{"prebuild-set", "slot"} {
		t.Run(missing, func(t *testing.T) {
			requestID := p139RequestIDForClass(p139ClassLaunch)
			root := t.TempDir()
			store, err := newAgentRunnerReplayStoreAt(root)
			if err != nil {
				t.Fatalf("construct replay store: %v", err)
			}
			if err := store.PrebuildReplaySlots([]string{requestID}); err != nil {
				t.Fatalf("prebuild replay slots: %v", err)
			}
			slotPaths, err := replayPrebuildSlotPaths(store, requestID)
			if err != nil {
				t.Fatalf("prebuild slot paths: %v", err)
			}
			var missingPath string
			if missing == "prebuild-set" {
				missingPath = filepath.Join(root, agentRunnerReplayPrebuildSetFileName)
			} else {
				missingPath = slotPaths[2]
			}
			if err := os.Remove(missingPath); err != nil {
				t.Fatalf("remove %s: %v", missingPath, err)
			}
			observation, _, diagnostic := p139InspectReopenedSlot(p139ClassLaunch, root, requestID)
			if observation.PrebuildSetConsistent {
				t.Fatalf("precheck accepted missing %s as consistent", missing)
			}
			if !observation.Corruption || observation.State != p139StateCorruption {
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

func TestP139NativeDurabilityMatrix(t *testing.T) {
	if os.Getenv(p139HelperEnv) == "1" {
		t.Skip("P139 matrix parent skips inside the helper child")
	}
	if roundsRaw := strings.TrimSpace(os.Getenv(p139RoundsEnv)); roundsRaw != "" && roundsRaw != p139DefaultRoundsText {
		t.Fatalf("%s=%q: P139 pins rounds per cell at exactly %s", p139RoundsEnv, roundsRaw, p139DefaultRoundsText)
	}
	out := p139OutputDir(t)
	if info, err := os.Stat(out); err == nil {
		if !info.IsDir() {
			t.Fatalf("P139 output path is not a directory: %s", out)
		}
		for _, stale := range []string{"premise.json", "journal.jsonl"} {
			if _, statErr := os.Stat(filepath.Join(out, stale)); statErr == nil {
				t.Fatalf("P139 output directory holds stale %s; use a new or empty directory: %s", stale, out)
			}
		}
		if entries, readErr := os.ReadDir(filepath.Join(out, "rounds")); readErr == nil && len(entries) > 0 {
			t.Fatalf("P139 output directory holds stale rounds; use a new or empty directory: %s", out)
		}
		if entries, readErr := os.ReadDir(filepath.Join(out, "matrix")); readErr == nil {
			for _, entry := range entries {
				if entry.Name() != "run.log" {
					t.Fatalf("P139 output directory holds stale matrix artifact %s; use a new or empty directory: %s", entry.Name(), out)
				}
			}
		}
	} else if errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(out, 0o755); err != nil {
			t.Fatalf("create P139 output directory: %v", err)
		}
	} else {
		t.Fatalf("stat P139 output directory: %v", err)
	}

	volume, err := probeP134VolumePremise(out)
	if err != nil {
		t.Fatalf("probe volume premise for %s: %v", out, err)
	}
	if !p134VolumePremiseSatisfied(volume) {
		t.Fatalf("volume premise not satisfied for %s: driveType=%s filesystem=%s (need local fixed NTFS)", out, volume.DriveType, volume.FileSystem)
	}
	classPayloads := p139ClassPayloads(t)
	if len(classPayloads[p139ClassLaunch]) <= replaySlotHeaderSize || len(classPayloads[p139ClassTerminal]) <= replaySlotHeaderSize {
		t.Fatal("pin: class payloads must be larger than the 16-byte slot header")
	}
	if bytes.Equal(classPayloads[p139ClassLaunch], classPayloads[p139ClassTerminal]) {
		t.Fatal("pin: launch and terminal class payloads must differ")
	}
	premise := p139PremiseFile{
		Schema:    p139PremiseSchema,
		Platform:  "windows",
		Premise:   p139PremiseName,
		BuildTags: []string{"p139native", "c6slot"},
		Volume: p139VolumePremise{
			Satisfied:  true,
			DriveType:  "fixed",
			Filesystem: "NTFS",
			Local:      true,
		},
		Injection:                   "process-kill",
		PowerLossCovered:            false,
		RoundsPerCell:               p139RoundsPerCell,
		Classes:                     p139Classes(),
		Stages:                      p139Stages(),
		LaunchIntentPayloadBytes:    len(classPayloads[p139ClassLaunch]),
		TerminalIntentPayloadBytes:  len(classPayloads[p139ClassTerminal]),
		LaunchIntentPayloadSha256:   p139SHA256Hex(classPayloads[p139ClassLaunch]),
		TerminalIntentPayloadSha256: p139SHA256Hex(classPayloads[p139ClassTerminal]),
	}
	if err := p139WriteJSONFile(filepath.Join(out, "premise.json"), premise); err != nil {
		t.Fatalf("write premise.json: %v", err)
	}

	plan := p139BuildPlan()
	if len(plan) != p139TotalRounds {
		t.Fatalf("P139 plan has %d entries, want %d", len(plan), p139TotalRounds)
	}
	if err := p139WriteJSONFile(filepath.Join(out, "matrix", "plan.json"), plan); err != nil {
		t.Fatalf("write matrix/plan.json: %v", err)
	}

	var lastJournal []byte
	var failures []string
	for index, entry := range plan {
		requestID := p139RequestIDForClass(entry.Class)
		result, failure := p139RunRound(out, entry, requestID, index+1, lastJournal)
		if lineBytes, err := p139LastJournalLine(filepath.Join(out, "journal.jsonl")); err == nil {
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

	verdict, reconcile, cutEntries, observations, journalLines, problems := p139RecomputeVerdict(out, classPayloads)
	if err := p139WriteJSONFile(filepath.Join(out, "matrix", "cut.json"), cutEntries); err != nil {
		t.Fatalf("write matrix/cut.json: %v", err)
	}
	if err := p139WriteJSONFile(filepath.Join(out, "matrix", "reconcile.json"), reconcile); err != nil {
		t.Fatalf("write matrix/reconcile.json: %v", err)
	}
	if err := p139WriteJSONFile(filepath.Join(out, "matrix", "verdict.json"), verdict); err != nil {
		t.Fatalf("write matrix/verdict.json: %v", err)
	}

	if len(failures) > 0 {
		t.Errorf("P139 round failures:\n%s", strings.Join(failures, "\n"))
	}
	if len(problems) > 0 {
		t.Errorf("P139 verdict recompute problems:\n%s", strings.Join(problems, "\n"))
	}

	// In-test pin assertions.
	if len(plan) != p139TotalRounds {
		t.Errorf("pin: plan length = %d, want %d", len(plan), p139TotalRounds)
	}
	if journalLines != p139TotalRounds {
		t.Errorf("pin: journal lines = %d, want %d", journalLines, p139TotalRounds)
	}
	if verdict.GlobalChecks.TotalRounds != p139TotalRounds {
		t.Errorf("pin: totalRounds = %d, want %d", verdict.GlobalChecks.TotalRounds, p139TotalRounds)
	}
	if verdict.GlobalChecks.Corruption != 0 {
		t.Errorf("pin: corruption = %d, want 0", verdict.GlobalChecks.Corruption)
	}
	if verdict.GlobalChecks.Orphans != 0 {
		t.Errorf("pin: orphans = %d, want 0", verdict.GlobalChecks.Orphans)
	}
	if verdict.GlobalChecks.JournalBindings != p139TotalRounds {
		t.Errorf("pin: journalBindings = %d, want %d", verdict.GlobalChecks.JournalBindings, p139TotalRounds)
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
	for _, class := range p139Classes() {
		cellCounts[class] = map[string]int{}
		classCounts[class] = 0
		verdictClass := verdict.Classes[class]
		if verdictClass.RoundsPlanned != p139ClassRounds || verdictClass.RoundsObserved != p139ClassRounds {
			t.Errorf("pin: class %s rounds planned/observed = %d/%d, want %d", class, verdictClass.RoundsPlanned, verdictClass.RoundsObserved, p139ClassRounds)
		}
		if !verdictClass.RequirementA || !verdictClass.RequirementB || !verdictClass.RequirementC {
			t.Errorf("pin: class %s requirements A/B/C = %t/%t/%t, want true", class, verdictClass.RequirementA, verdictClass.RequirementB, verdictClass.RequirementC)
		}
		if verdictClass.MechanismHeaderWritten != p139RoundsPerCell || verdictClass.MechanismHeaderSynced != p139RoundsPerCell {
			t.Errorf("pin: class %s mechanism header-written/synced = %d/%d, want %d", class, verdictClass.MechanismHeaderWritten, verdictClass.MechanismHeaderSynced, p139RoundsPerCell)
		}
	}
	for _, observation := range observations {
		classCounts[observation.Plan.Class]++
		if !observation.Observed {
			t.Errorf("pin: round %s was not observed", observation.Plan.RoundID)
			continue
		}
		cellCounts[observation.Plan.Class][observation.Plan.Stage]++
		if observation.RawState != p139AllowedState(observation.Plan.Stage) {
			t.Errorf("pin: round %s raw state = %s, want %s", observation.Plan.RoundID, observation.RawState, p139AllowedState(observation.Plan.Stage))
		}
		if !observation.PrebuildConsistent {
			t.Errorf("pin: round %s prebuild-set consistency = false, want true", observation.Plan.RoundID)
		}
		if observation.Corruption {
			t.Errorf("pin: round %s classified corruption", observation.Plan.RoundID)
		}
	}
	for _, class := range p139Classes() {
		if classCounts[class] != p139ClassRounds {
			t.Errorf("pin: class %s observed %d rounds, want %d", class, classCounts[class], p139ClassRounds)
		}
		for _, stage := range p139Stages() {
			if cellCounts[class][stage] != p139RoundsPerCell {
				t.Errorf("pin: cell %s/%s observed %d rounds, want %d", class, stage, cellCounts[class][stage], p139RoundsPerCell)
			}
		}
	}

	// F-1 payload freeze pins: the premise holds the computed class payload
	// bytes/digests, every round's requestId is the per-class fixed id, and
	// every round's slot.bin carries the exact class payload shape.
	if premise.LaunchIntentPayloadBytes != len(classPayloads[p139ClassLaunch]) ||
		premise.TerminalIntentPayloadBytes != len(classPayloads[p139ClassTerminal]) ||
		premise.LaunchIntentPayloadSha256 != p139SHA256Hex(classPayloads[p139ClassLaunch]) ||
		premise.TerminalIntentPayloadSha256 != p139SHA256Hex(classPayloads[p139ClassTerminal]) {
		t.Errorf("pin: premise payload fields do not match the computed class payloads")
	}
	for _, entry := range plan {
		requestID := p139RequestIDForClass(entry.Class)
		roundDir := filepath.Join(out, "rounds", entry.RoundID)
		roundBytes, roundReadErr := os.ReadFile(filepath.Join(roundDir, "round.json"))
		if roundReadErr != nil {
			t.Errorf("pin: round %s read round.json: %v", entry.RoundID, roundReadErr)
		} else {
			round, decodeProblem := p139DecodeRoundEvidenceStrict(roundBytes)
			if decodeProblem != "" {
				t.Errorf("pin: round %s %s", entry.RoundID, decodeProblem)
			} else if round.RequestID != requestID {
				t.Errorf("pin: round %s requestId = %s, want fixed per-class %s", entry.RoundID, round.RequestID, requestID)
			}
		}
		slotBytes, slotReadErr := os.ReadFile(filepath.Join(roundDir, "slot.bin"))
		if slotReadErr != nil {
			t.Errorf("pin: round %s read slot.bin: %v", entry.RoundID, slotReadErr)
			continue
		}
		if problem := p139SlotStageShapeProblem(entry.Stage, slotBytes, classPayloads[entry.Class], true); problem != "" {
			t.Errorf("pin: round %s slot payload shape: %s", entry.RoundID, problem)
		}
	}

	// Pin that the reopened prebuild-set contains all four slots for every
	// round and that neither L nor T slot is missing or corrupt.
	for _, entry := range plan {
		requestID := p139RequestIDForClass(entry.Class)
		storeRoot := filepath.Join(out, "rounds", entry.RoundID, "store")
		required := []string{
			filepath.Join(storeRoot, "prebuild-set.jsonl"),
			filepath.Join(storeRoot, "requests", "request."+requestID+".jsonl"),
			filepath.Join(storeRoot, "completions", "completion."+requestID+".jsonl"),
			filepath.Join(storeRoot, "launches", "intent."+requestID+".jsonl"),
			filepath.Join(storeRoot, "terminals", "terminal-intent."+requestID+".jsonl"),
		}
		for _, path := range required {
			info, statErr := os.Stat(path)
			if statErr != nil || !info.Mode().IsRegular() {
				t.Errorf("pin: round %s missing reopened prebuild artifact %s (err=%v)", entry.RoundID, path, statErr)
			}
		}
	}
}

func p139LastJournalLine(path string) ([]byte, error) {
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
