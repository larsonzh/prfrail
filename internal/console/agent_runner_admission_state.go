package console

// P133 S2-BYOK-ACL-ADMISSION: the machine-level admission state record read by
// the Windows half of the C1 identity selection gate.
//
// The record is machine-level evidence that the managed-identity ACL provisioning
// discipline is in effect AND that an identity-domain (:1) observation with the
// same bound managed token proved every applicable mutation right is denied
// (CONTRACTS.md A5). It is NOT a per-run tree provisioning assertion: per-run
// re-provisioning/re-observation and the production selection enablement shape
// remain A3/later re-ruling work.
//
// This file is the platform-neutral half: the record schema and the pure,
// fail-closed validator. It carries no OS dependency; the Windows half supplies
// the fixed state path, the account-to-SID resolution chain and the current
// operator SID.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/larsonzh/prfrail/internal/evidence"
)

const (
	agentRunnerAdmissionStateSchemaVersion = 1
	// agentRunnerAdmissionStateByteBound bounds one state/proof read. The record
	// has a small fixed shape; an oversized file is a refusal, never a truncated
	// read.
	agentRunnerAdmissionStateByteBound     = 256 * 1024
	agentRunnerAdmissionStateKindDedicated = "dedicated"
	agentRunnerAdmissionStateTokenSource   = "proofrail/agent-runner"
	agentRunnerAdmissionSlotRightsProbed   = 7
	agentRunnerAdmissionSlotGrantedZero    = 0

	agentRunnerAdmissionSlotParentDirectory = "parent directory"
	agentRunnerAdmissionSlotPolicyDirectory = "policy directory"
	agentRunnerAdmissionSlotArtifact        = "artifact"
	agentRunnerAdmissionSlotAnchor          = "anchor"
	agentRunnerAdmissionSlotKindDirectory   = "dir"
	agentRunnerAdmissionSlotKindFile        = "file"
)

var (
	agentRunnerAdmissionStateUserSIDPattern = regexp.MustCompile(`^S-1-5-21-[0-9]+-[0-9]+-[0-9]+-[0-9]+$`)
	// agentRunnerAdmissionStateTakenAtUtcPattern is the explicit closed set of
	// the serialized RFC3339 timestamp shape: uppercase Z, an offset of
	// ±(00..13):00..59, or ±14:00, and at most seven fractional digits.
	// Offsets beyond ±14:00 (for example +14:01 or +15:00) are refused by the
	// closed set before time.Parse(time.RFC3339Nano) validates the calendar and
	// clock ranges.
	agentRunnerAdmissionStateTakenAtUtcPattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,7})?(Z|[+-](0[0-9]|1[0-3]):[0-5][0-9]|[+-]14:00)$`)
)

// agentRunnerAdmissionStateReservedDeviceNames is the Windows reserved device
// name set (case-insensitive, extension ignored): CON, PRN, AUX, NUL, COM1..9
// and LPT1..9.
var agentRunnerAdmissionStateReservedDeviceNames = map[string]struct{}{
	"CON": {}, "PRN": {}, "AUX": {}, "NUL": {},
	"COM1": {}, "COM2": {}, "COM3": {}, "COM4": {}, "COM5": {},
	"COM6": {}, "COM7": {}, "COM8": {}, "COM9": {},
	"LPT1": {}, "LPT2": {}, "LPT3": {}, "LPT4": {}, "LPT5": {},
	"LPT6": {}, "LPT7": {}, "LPT8": {}, "LPT9": {},
}

// agentRunnerAdmissionState is the strict schema of the machine-level admission
// state file. Pointer booleans/ints distinguish a missing field from a present
// zero value, so a missing required field is a refusal instead of a default.
type agentRunnerAdmissionState struct {
	SchemaVersion        int                              `json:"schemaVersion"`
	TakenAtUtc           string                           `json:"takenAtUtc"`
	SubjectAccount       string                           `json:"subjectAccount"`
	SubjectSid           string                           `json:"subjectSid"`
	Kind                 string                           `json:"kind"`
	RunRoot              string                           `json:"runRoot"`
	IdentityDomainDigest string                           `json:"identityDomainDigest"`
	FourSlotDomainDigest string                           `json:"fourSlotDomainDigest"`
	SlotResults          []agentRunnerAdmissionSlotResult `json:"slotResults"`
	TokenBinding         agentRunnerAdmissionTokenBinding `json:"tokenBinding"`
	Refusal              *bool                            `json:"refusal"`
}

// agentRunnerAdmissionSlotResult is one of the fixed four observed slots.
type agentRunnerAdmissionSlotResult struct {
	Role         string `json:"role"`
	Path         string `json:"path"`
	Kind         string `json:"kind"`
	RightsProbed *int   `json:"rightsProbed"`
	Granted      *int   `json:"granted"`
}

// agentRunnerAdmissionTokenBinding records the same-source token binding of the
// observation that produced the admission proof.
type agentRunnerAdmissionTokenBinding struct {
	Source             string `json:"source"`
	AccountMatchesSpec *bool  `json:"accountMatchesSpec"`
	Elevated           *bool  `json:"elevated"`
}

// agentRunnerAdmissionStateValidation carries the non-schema inputs the pure
// validator needs. The Windows half fills them from the live machine; tests fill
// them with deterministic fakes.
type agentRunnerAdmissionStateValidation struct {
	selectedAccount        string
	currentOperatorSID     string
	resolveAccountSID      func(account string) (string, error)
	requireLocalAccountSID func(sidText string) error
}

// agentRunnerAdmissionStateValidate decodes and strictly validates one admission
// state record. Every missing, malformed, mismatched or forbidden field is an
// error (the Windows half turns any error into false). Error text never carries
// the record content, a path or an account name; the local-account proof wraps
// its own refusal reason, which includes the subject SID it judged.
func agentRunnerAdmissionStateValidate(raw []byte, deps agentRunnerAdmissionStateValidation) error {
	if len(raw) == 0 {
		return errors.New("admission state: empty record")
	}
	if len(raw) > agentRunnerAdmissionStateByteBound {
		return errors.New("admission state: record exceeds the byte bound")
	}
	if !utf8.Valid(raw) {
		return errors.New("admission state: record is not valid UTF-8")
	}
	state, err := agentRunnerAdmissionStateDecode(raw)
	if err != nil {
		return err
	}
	return agentRunnerAdmissionStateCheck(state, deps)
}

// agentRunnerAdmissionStateDecode is the strict single-object decoder: duplicate
// object members at any nesting depth, unknown fields and trailing content after
// the first JSON object are refused.
func agentRunnerAdmissionStateDecode(raw []byte) (agentRunnerAdmissionState, error) {
	var state agentRunnerAdmissionState
	if err := agentRunnerAdmissionStateRejectDuplicateKeys(raw); err != nil {
		return state, err
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&state); err != nil {
		return state, errors.New("admission state: record is not a strict JSON object")
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return state, errors.New("admission state: trailing content after the JSON object")
	}
	return state, nil
}

// agentRunnerAdmissionStateFoldKey maps one JSON member name to the canonical
// representative of its simple-fold equivalence class: every rune is replaced
// by the smallest code point in its unicode.SimpleFold orbit. This is the same
// equivalence Go's encoding/json uses to fold field names; strings.ToLower is
// not sufficient because it leaves U+017F LATIN SMALL LETTER LONG S distinct
// from "s".
func agentRunnerAdmissionStateFoldKey(key string) string {
	folded := make([]rune, 0, utf8.RuneCountInString(key))
	for _, r := range key {
		smallest := r
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			if next < smallest {
				smallest = next
			}
		}
		folded = append(folded, smallest)
	}
	return string(folded)
}

// Strict schema contexts of the admission state JSON. The member sets are the
// exact, case-sensitive key closed sets for each schema context; a key outside
// its context set is refused even when encoding/json would match a struct field
// by folding (for example "KIND", "Refusal", U+017F "ſubjectSid" or U+212A
// "Kind").
var (
	agentRunnerAdmissionStateTopKeys = map[string]struct{}{
		"schemaVersion":        {},
		"takenAtUtc":           {},
		"subjectAccount":       {},
		"subjectSid":           {},
		"kind":                 {},
		"runRoot":              {},
		"identityDomainDigest": {},
		"fourSlotDomainDigest": {},
		"slotResults":          {},
		"tokenBinding":         {},
		"refusal":              {},
	}
	agentRunnerAdmissionStateTokenBindingKeys = map[string]struct{}{
		"source":             {},
		"accountMatchesSpec": {},
		"elevated":           {},
	}
	agentRunnerAdmissionSlotKeys = map[string]struct{}{
		"role":         {},
		"path":         {},
		"kind":         {},
		"rightsProbed": {},
		"granted":      {},
	}
)

type agentRunnerAdmissionStateObjectContext int

const (
	agentRunnerAdmissionStateContextTop agentRunnerAdmissionStateObjectContext = iota
	agentRunnerAdmissionStateContextTokenBinding
	agentRunnerAdmissionStateContextSlot
)

type agentRunnerAdmissionStateValueKind int

const (
	agentRunnerAdmissionStateValueScalar agentRunnerAdmissionStateValueKind = iota
	agentRunnerAdmissionStateValueTokenBinding
	agentRunnerAdmissionStateValueSlotResults
)

func agentRunnerAdmissionStateAllowedKeys(context agentRunnerAdmissionStateObjectContext) map[string]struct{} {
	switch context {
	case agentRunnerAdmissionStateContextTop:
		return agentRunnerAdmissionStateTopKeys
	case agentRunnerAdmissionStateContextTokenBinding:
		return agentRunnerAdmissionStateTokenBindingKeys
	case agentRunnerAdmissionStateContextSlot:
		return agentRunnerAdmissionSlotKeys
	}
	return nil
}

// agentRunnerAdmissionStateRejectDuplicateKeys scans the raw JSON value and
// refuses any object that repeats a member name at any nesting depth, including
// case and Unicode simple-fold variants of the same member name (for example
// "s", "S" and U+017F LATIN SMALL LETTER LONG S share one fold class): Go's
// encoding/json matches struct fields with the same simple folding and keeps
// the last duplicate value silently, so a strict decoder must reject duplicate
// keys explicitly instead of relying on last-wins. In the same scan every key
// must also be a verbatim member of its schema context closed set and every
// value container must be the schema's own container (the top-level object, the
// tokenBinding object and the slotResults array of slot objects). The scan also
// refuses anything other than exactly one top-level JSON object.
func agentRunnerAdmissionStateRejectDuplicateKeys(raw []byte) error {
	type scanFrame struct {
		isObject     bool
		context      agentRunnerAdmissionStateObjectContext
		expectKey    bool
		pendingValue agentRunnerAdmissionStateValueKind
		keys         map[string]struct{}
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	frames := make([]*scanFrame, 0, 8)
	topLevelValues := 0
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return errors.New("admission state: record is not a strict JSON object")
		}
		if delim, ok := token.(json.Delim); ok {
			switch delim {
			case '{':
				frame := &scanFrame{isObject: true, expectKey: true, keys: make(map[string]struct{})}
				if len(frames) == 0 {
					topLevelValues++
					if topLevelValues > 1 {
						return errors.New("admission state: trailing content after the JSON object")
					}
					frame.context = agentRunnerAdmissionStateContextTop
				} else {
					parent := frames[len(frames)-1]
					if parent.isObject {
						if parent.expectKey || parent.pendingValue != agentRunnerAdmissionStateValueTokenBinding {
							return errors.New("admission state: record is not a strict JSON object")
						}
						frame.context = agentRunnerAdmissionStateContextTokenBinding
					} else {
						// slotResults is an array of slot objects.
						frame.context = agentRunnerAdmissionStateContextSlot
					}
				}
				frames = append(frames, frame)
				continue
			case '[':
				if len(frames) == 0 {
					topLevelValues++
					if topLevelValues > 1 {
						return errors.New("admission state: trailing content after the JSON object")
					}
					return errors.New("admission state: record is not a strict JSON object")
				}
				parent := frames[len(frames)-1]
				if !parent.isObject || parent.expectKey || parent.pendingValue != agentRunnerAdmissionStateValueSlotResults {
					return errors.New("admission state: record is not a strict JSON object")
				}
				frames = append(frames, &scanFrame{})
				continue
			case '}', ']':
				if len(frames) == 0 {
					return errors.New("admission state: record is not a strict JSON object")
				}
				top := frames[len(frames)-1]
				if (delim == '}' && !top.isObject) || (delim == ']' && top.isObject) {
					return errors.New("admission state: record is not a strict JSON object")
				}
				frames = frames[:len(frames)-1]
				if len(frames) > 0 && frames[len(frames)-1].isObject {
					frames[len(frames)-1].expectKey = true
				}
				continue
			}
		}
		if len(frames) == 0 {
			topLevelValues++
			if topLevelValues > 1 {
				return errors.New("admission state: trailing content after the JSON object")
			}
			return errors.New("admission state: record is not a strict JSON object")
		}
		top := frames[len(frames)-1]
		if top.isObject && top.expectKey {
			key, ok := token.(string)
			if !ok {
				return errors.New("admission state: record is not a strict JSON object")
			}
			normalizedKey := agentRunnerAdmissionStateFoldKey(key)
			if _, seen := top.keys[normalizedKey]; seen {
				return errors.New("admission state: duplicate object member")
			}
			top.keys[normalizedKey] = struct{}{}
			if _, allowed := agentRunnerAdmissionStateAllowedKeys(top.context)[key]; !allowed {
				return errors.New("admission state: object member is not part of the strict schema")
			}
			top.pendingValue = agentRunnerAdmissionStateValueScalar
			if top.context == agentRunnerAdmissionStateContextTop {
				switch key {
				case "tokenBinding":
					top.pendingValue = agentRunnerAdmissionStateValueTokenBinding
				case "slotResults":
					top.pendingValue = agentRunnerAdmissionStateValueSlotResults
				}
			}
			top.expectKey = false
			continue
		}
		if top.isObject {
			if top.pendingValue != agentRunnerAdmissionStateValueScalar {
				return errors.New("admission state: record is not a strict JSON object")
			}
			top.expectKey = true
			continue
		}
		// A slotResults array element must be an object.
		return errors.New("admission state: record is not a strict JSON object")
	}
	if len(frames) != 0 || topLevelValues != 1 {
		return errors.New("admission state: record is not a strict JSON object")
	}
	return nil
}

// agentRunnerAdmissionStateCheck is the pure semantic half of the validator.
func agentRunnerAdmissionStateCheck(state agentRunnerAdmissionState, deps agentRunnerAdmissionStateValidation) error {
	if state.SchemaVersion != agentRunnerAdmissionStateSchemaVersion {
		return errors.New("admission state: unsupported schema version")
	}
	if strings.TrimSpace(state.TakenAtUtc) == "" {
		return errors.New("admission state: takenAtUtc is required")
	}
	if !agentRunnerAdmissionStateTakenAtUtcPattern.MatchString(state.TakenAtUtc) {
		return errors.New("admission state: takenAtUtc is not RFC3339")
	}
	if _, err := time.Parse(time.RFC3339Nano, state.TakenAtUtc); err != nil {
		return errors.New("admission state: takenAtUtc is not a valid RFC3339 time")
	}
	if state.Kind != agentRunnerAdmissionStateKindDedicated {
		return errors.New("admission state: kind must be dedicated")
	}
	if strings.TrimSpace(state.RunRoot) == "" {
		return errors.New("admission state: runRoot is required")
	}
	if deps.resolveAccountSID == nil {
		return errors.New("admission state: no account resolver is available")
	}
	operatorSID := strings.TrimSpace(deps.currentOperatorSID)
	if operatorSID == "" {
		return errors.New("admission state: the current operator SID is unavailable")
	}
	subjectSID := state.SubjectSid
	upperSubjectSID := strings.ToUpper(subjectSID)
	if !agentRunnerAdmissionStateUserSIDPattern.MatchString(upperSubjectSID) {
		return errors.New("admission state: subjectSid is not a user account SID")
	}
	switch upperSubjectSID {
	case "S-1-1-0", "S-1-5-18", "S-1-5-32-544":
		return errors.New("admission state: subjectSid names a built-in principal")
	}
	if strings.EqualFold(subjectSID, operatorSID) {
		return errors.New("admission state: subjectSid names the current operator")
	}
	// P133 r1 ⑥ Medium: the subject SID must be proven a LOCAL SAM account SID,
	// not merely an S-1-5-21-shaped SID that could belong to an AD domain account.
	// The proof is injected so the Windows half supplies the P127 local-account
	// verifier and the pure tests supply a deterministic stub. A missing proof is
	// fail-closed and the refusal keeps the underlying reason.
	if deps.requireLocalAccountSID == nil {
		return errors.New("admission state: no local account proof is available")
	}
	if err := deps.requireLocalAccountSID(subjectSID); err != nil {
		return fmt.Errorf("admission state: subjectSid is not a local account SID: %v", err)
	}
	subjectAccount := strings.TrimSpace(state.SubjectAccount)
	if subjectAccount == "" {
		return errors.New("admission state: subjectAccount is required")
	}
	resolvedSubject, err := deps.resolveAccountSID(subjectAccount)
	if err != nil || strings.TrimSpace(resolvedSubject) == "" {
		return errors.New("admission state: subjectAccount cannot be resolved")
	}
	if !strings.EqualFold(resolvedSubject, subjectSID) {
		return errors.New("admission state: subjectAccount does not resolve to subjectSid")
	}
	selectedAccount := strings.TrimSpace(deps.selectedAccount)
	if selectedAccount == "" {
		return errors.New("admission state: the selected account is empty")
	}
	resolvedSelected, err := deps.resolveAccountSID(selectedAccount)
	if err != nil || strings.TrimSpace(resolvedSelected) == "" {
		return errors.New("admission state: the selected account cannot be resolved")
	}
	if !strings.EqualFold(resolvedSelected, subjectSID) {
		return errors.New("admission state: the selected account does not match subjectSid")
	}
	if !evidence.ValidHash(state.IdentityDomainDigest) || !evidence.ValidHash(state.FourSlotDomainDigest) {
		return errors.New("admission state: both domain digests must be valid hashes")
	}
	if strings.EqualFold(state.IdentityDomainDigest, state.FourSlotDomainDigest) {
		return errors.New("admission state: the identity-domain and four-slot digests must differ")
	}
	if err := agentRunnerAdmissionStateCheckSlots(state.RunRoot, state.SlotResults); err != nil {
		return err
	}
	if state.TokenBinding.Source != agentRunnerAdmissionStateTokenSource {
		return errors.New("admission state: tokenBinding.source is invalid")
	}
	if state.TokenBinding.AccountMatchesSpec == nil || !*state.TokenBinding.AccountMatchesSpec {
		return errors.New("admission state: tokenBinding.accountMatchesSpec must be true")
	}
	if state.TokenBinding.Elevated == nil || !*state.TokenBinding.Elevated {
		return errors.New("admission state: tokenBinding.elevated must be true")
	}
	if state.Refusal == nil || *state.Refusal {
		return errors.New("admission state: refusal must be explicitly false")
	}
	return nil
}

func agentRunnerAdmissionStateIsASCIILetter(value byte) bool {
	return (value >= 'a' && value <= 'z') || (value >= 'A' && value <= 'Z')
}

// agentRunnerAdmissionStateFoldASCIIPath maps only the ASCII letters a-z to
// A-Z and leaves every other rune unchanged. Proof path relations are compared
// with this fold on both ends (Go and Set-P133AdmissionState.ps1): unlike
// strings.EqualFold / OrdinalIgnoreCase it never folds non-ASCII case variants
// such as U+00C4/U+00E4, and unlike simple-fold it never folds U+017F to "S".
func agentRunnerAdmissionStateFoldASCIIPath(s string) string {
	var builder strings.Builder
	builder.Grow(len(s))
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			r = r - ('a' - 'A')
		}
		builder.WriteRune(r)
	}
	return builder.String()
}

// agentRunnerAdmissionStateValidPathSegment is the explicit Windows path
// segment rule shared with Set-P133AdmissionState.ps1: control characters
// (< 0x20, including NUL), the reserved characters < > " | ? * and ':' are
// refused, empty segments and "."/".." are refused, a segment ending in a
// space or '.' is refused, and reserved device names (CON, PRN, AUX, NUL,
// COM1..9, LPT1..9; case-insensitive, extension ignored) are refused.
func agentRunnerAdmissionStateValidPathSegment(segment string) bool {
	if segment == "" || segment == "." || segment == ".." {
		return false
	}
	for index := 0; index < len(segment); index++ {
		value := segment[index]
		if value < 0x20 {
			return false
		}
		switch value {
		case '<', '>', '"', '|', '?', '*', ':':
			return false
		}
	}
	last := segment[len(segment)-1]
	if last == ' ' || last == '.' {
		return false
	}
	base := segment
	if dot := strings.IndexByte(segment, '.'); dot >= 0 {
		base = segment[:dot]
	}
	base = strings.TrimRight(base, " .")
	if _, reserved := agentRunnerAdmissionStateReservedDeviceNames[strings.ToUpper(base)]; reserved {
		return false
	}
	return true
}

// agentRunnerAdmissionStateNormalizeWindowsPath validates a canonical Windows
// absolute path (drive "X:\..." or UNC "\\server\share\...") without touching
// the filesystem, so the admission proof's structural relation check is
// platform-neutral. Forward slashes are treated as separators, trailing
// separators are trimmed (a drive root keeps its separator) and the drive letter
// is upper-cased for the comparison form. Empty paths, NUL characters, relative
// paths, empty segments and "."/".." segments are refused.
func agentRunnerAdmissionStateNormalizeWindowsPath(path string) (string, bool) {
	if path == "" || strings.IndexByte(path, 0) >= 0 {
		return "", false
	}
	text := strings.ReplaceAll(path, "/", `\`)
	var prefix, remainder string
	switch {
	case len(text) >= 3 && text[1] == ':' && text[2] == '\\' && agentRunnerAdmissionStateIsASCIILetter(text[0]):
		prefix = strings.ToUpper(text[:1]) + `:\`
		remainder = text[3:]
	case strings.HasPrefix(text, `\\`):
		body := text[2:]
		serverEnd := strings.IndexByte(body, '\\')
		if serverEnd <= 0 {
			return "", false
		}
		server := body[:serverEnd]
		afterServer := body[serverEnd+1:]
		shareEnd := strings.IndexByte(afterServer, '\\')
		var share string
		if shareEnd < 0 {
			share = afterServer
			remainder = ""
		} else {
			share = afterServer[:shareEnd]
			remainder = afterServer[shareEnd+1:]
		}
		if !agentRunnerAdmissionStateValidPathSegment(server) || !agentRunnerAdmissionStateValidPathSegment(share) {
			return "", false
		}
		prefix = `\\` + server + `\` + share
	default:
		return "", false
	}
	if strings.HasPrefix(remainder, `\`) {
		return "", false
	}
	if strings.HasSuffix(remainder, `\`) {
		remainder = strings.TrimSuffix(remainder, `\`)
		if strings.HasSuffix(remainder, `\`) {
			return "", false
		}
	}
	if remainder == "" {
		return prefix, true
	}
	for _, segment := range strings.Split(remainder, `\`) {
		if !agentRunnerAdmissionStateValidPathSegment(segment) {
			return "", false
		}
	}
	return prefix + `\` + remainder, true
}

// agentRunnerAdmissionStateWindowsParentDir returns the normalized parent of a
// normalized Windows absolute path. A drive root and a UNC share root have no
// parent and report false.
func agentRunnerAdmissionStateWindowsParentDir(normalized string) (string, bool) {
	if len(normalized) == 0 {
		return "", false
	}
	if strings.HasPrefix(normalized, `\\`) {
		body := normalized[2:]
		serverEnd := strings.IndexByte(body, '\\')
		if serverEnd <= 0 {
			return "", false
		}
		afterServer := body[serverEnd+1:]
		if strings.IndexByte(afterServer, '\\') < 0 {
			return "", false
		}
		last := strings.LastIndexByte(normalized, '\\')
		if last < 0 {
			return "", false
		}
		return normalized[:last], true
	}
	if len(normalized) == 3 && normalized[1] == ':' && normalized[2] == '\\' {
		return "", false
	}
	last := strings.LastIndexByte(normalized, '\\')
	if last < 2 {
		return "", false
	}
	if last == 2 {
		return normalized[:3], true
	}
	return normalized[:last], true
}

// agentRunnerAdmissionStateCheckSlots validates the fixed four-slot vector and
// its structural path relation to runRoot: parent equals runRoot, policy is a
// direct child of runRoot, artifact and anchor are distinct direct children of
// policy. The paths need not exist; only the path shape and relation are judged.
func agentRunnerAdmissionStateCheckSlots(runRoot string, slots []agentRunnerAdmissionSlotResult) error {
	if len(slots) != 4 {
		return errors.New("admission state: slotResults must carry exactly four slots")
	}
	normalizedRunRoot, ok := agentRunnerAdmissionStateNormalizeWindowsPath(runRoot)
	if !ok {
		return errors.New("admission state: runRoot is not a canonical Windows absolute path")
	}
	expectations := []struct {
		role string
		kind string
	}{
		{agentRunnerAdmissionSlotParentDirectory, agentRunnerAdmissionSlotKindDirectory},
		{agentRunnerAdmissionSlotPolicyDirectory, agentRunnerAdmissionSlotKindDirectory},
		{agentRunnerAdmissionSlotArtifact, agentRunnerAdmissionSlotKindFile},
		{agentRunnerAdmissionSlotAnchor, agentRunnerAdmissionSlotKindFile},
	}
	seen := make([]bool, len(expectations))
	normalizedPaths := make([]string, len(expectations))
	for _, slot := range slots {
		found := -1
		for index, expectation := range expectations {
			if slot.Role == expectation.role {
				found = index
				break
			}
		}
		if found < 0 {
			return errors.New("admission state: slotResults carries an unknown slot role")
		}
		if seen[found] {
			return errors.New("admission state: slotResults repeats a slot role")
		}
		seen[found] = true
		if slot.Kind != expectations[found].kind {
			return errors.New("admission state: slotResults carries a slot kind that disagrees with its role")
		}
		if strings.TrimSpace(slot.Path) == "" {
			return errors.New("admission state: slotResults carries an empty slot path")
		}
		normalizedPath, ok := agentRunnerAdmissionStateNormalizeWindowsPath(slot.Path)
		if !ok {
			return errors.New("admission state: slotResults carries a slot path that is not a canonical Windows absolute path")
		}
		normalizedPaths[found] = normalizedPath
		if slot.RightsProbed == nil || *slot.RightsProbed != agentRunnerAdmissionSlotRightsProbed {
			return errors.New("admission state: slotResults rightsProbed must be 7")
		}
		if slot.Granted == nil || *slot.Granted != agentRunnerAdmissionSlotGrantedZero {
			return errors.New("admission state: slotResults granted must be 0")
		}
	}
	if agentRunnerAdmissionStateFoldASCIIPath(normalizedPaths[0]) != agentRunnerAdmissionStateFoldASCIIPath(normalizedRunRoot) {
		return errors.New("admission state: the parent directory slot path must equal runRoot")
	}
	policyParent, ok := agentRunnerAdmissionStateWindowsParentDir(normalizedPaths[1])
	if !ok || agentRunnerAdmissionStateFoldASCIIPath(policyParent) != agentRunnerAdmissionStateFoldASCIIPath(normalizedRunRoot) {
		return errors.New("admission state: the policy directory slot path must be a direct child of runRoot")
	}
	artifactParent, ok := agentRunnerAdmissionStateWindowsParentDir(normalizedPaths[2])
	if !ok || agentRunnerAdmissionStateFoldASCIIPath(artifactParent) != agentRunnerAdmissionStateFoldASCIIPath(normalizedPaths[1]) {
		return errors.New("admission state: the artifact slot path must be a direct child of the policy directory")
	}
	anchorParent, ok := agentRunnerAdmissionStateWindowsParentDir(normalizedPaths[3])
	if !ok || agentRunnerAdmissionStateFoldASCIIPath(anchorParent) != agentRunnerAdmissionStateFoldASCIIPath(normalizedPaths[1]) {
		return errors.New("admission state: the anchor slot path must be a direct child of the policy directory")
	}
	if agentRunnerAdmissionStateFoldASCIIPath(normalizedPaths[2]) == agentRunnerAdmissionStateFoldASCIIPath(normalizedPaths[3]) {
		return errors.New("admission state: the artifact and anchor slot paths must differ")
	}
	return nil
}
