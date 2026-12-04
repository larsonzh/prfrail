package adapters

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/larsonzh/prfrail/internal/evidence"
)

const (
	agentRunnerLaunchReceiptDomain  = "proofrail:agent-runner-launch-receipt:1\n"
	agentRunnerLaunchIdentityDomain = "proofrail:agent-runner-process-identity:1\n"
	// agentRunnerLaunchArgvDomain separates the redacted launch argv summary from
	// the receipt and identity domains. It never changes the version of either of
	// those domains.
	agentRunnerLaunchArgvDomain = "proofrail:agent-runner-launch-argv:1\n"
	// agentRunnerLaunchArgvCountLimit bounds the recorded token and byte counts to
	// the integers a JSON number carries exactly through a float64 round trip
	// (IEEE-754 doubles are exact up to 2^53-1). A count beyond the bound could be
	// published but not read back unchanged, so it is refused instead of recorded.
	agentRunnerLaunchArgvCountLimit = 1<<53 - 1
)

// errAgentRunnerLaunchArgvNotUTF8 is the fixed, value-free refusal of a summary
// derivation over bytes that are not valid UTF-8. Canonical JSON would rewrite
// such bytes to U+FFFD, so the digest would describe a different argv than the
// one spawned; refusing keeps the recorded summary honest about the real argv.
var errAgentRunnerLaunchArgvNotUTF8 = errors.New("agent-runner launch argv summary: argv is not valid UTF-8")

// agentRunnerLaunchArgvSummaryBody is the canonical RFC 8785 body a launch argv
// summary is hashed over. It stays private to this package: the argv itself is
// never published, logged, or attached to an error.
type agentRunnerLaunchArgvSummaryBody struct {
	Executable string   `json:"executable"`
	Args       []string `json:"args"`
}

// newAgentRunnerLaunchArgvSummary derives the redacted summary recorded for a
// launch argv: the digest of the canonical {executable, args} body, the token
// count and the total byte count of the tokens. It is the single derivation
// point of this package; no caller may recompute any of the three values.
//
// Input that is not valid UTF-8 is refused before encoding: JSON canonicalization
// silently replaces undecodable bytes with U+FFFD, and a digest over the
// replacement text would not describe the argv that is actually spawned.
func newAgentRunnerLaunchArgvSummary(executable string, args []string) (digest string, tokenCount int, byteCount int, err error) {
	if !utf8.ValidString(executable) {
		return "", 0, 0, errAgentRunnerLaunchArgvNotUTF8
	}
	tokens := make([]string, len(args))
	for index, token := range args {
		if !utf8.ValidString(token) {
			return "", 0, 0, errAgentRunnerLaunchArgvNotUTF8
		}
		tokens[index] = token
	}
	canonical, err := evidence.EncodeCanonical(agentRunnerLaunchArgvSummaryBody{Executable: executable, Args: tokens})
	if err != nil {
		return "", 0, 0, fmt.Errorf("agent-runner launch argv summary: %w", err)
	}
	for _, token := range tokens {
		byteCount += len(token)
	}
	if len(tokens) > agentRunnerLaunchArgvCountLimit || byteCount > agentRunnerLaunchArgvCountLimit {
		return "", 0, 0, fmt.Errorf("agent-runner launch argv summary: argv counts exceed the exact round-trip range")
	}
	return evidence.Digest(agentRunnerLaunchArgvDomain, canonical), len(tokens), byteCount, nil
}

// validateAgentRunnerLaunchArgvSummary enforces the all-or-none rule of a recorded
// argv summary triple by PRESENCE, not by value: either every field is absent (a
// pre-summary record stays valid) or every field is present and consistent. A
// partially present triple is refused, because a lone digest no longer proves
// that the record intended to describe an argv at all. The message names the
// field group and the shape of the defect, never an argv token.
//
// The nil-pointer form is deliberate: a record can now distinguish "the request
// carried no argv" (all absent) from "a recorded empty argv" (digest plus
// explicit zero counts), which a plain value triple folded into one shape.
func validateAgentRunnerLaunchArgvSummary(label string, digest *string, tokenCount, byteCount *int) error {
	if digest == nil && tokenCount == nil && byteCount == nil {
		return nil
	}
	if digest == nil || tokenCount == nil || byteCount == nil {
		return fmt.Errorf("%s: incomplete argv summary", label)
	}
	if !evidence.ValidHash(*digest) {
		return fmt.Errorf("%s: invalid argv digest", label)
	}
	if *tokenCount < 0 || *byteCount < 0 {
		return fmt.Errorf("%s: negative argv counts", label)
	}
	if *tokenCount > agentRunnerLaunchArgvCountLimit || *byteCount > agentRunnerLaunchArgvCountLimit {
		return fmt.Errorf("%s: argv counts exceed the exact round-trip range", label)
	}
	if *tokenCount == 0 && *byteCount != 0 {
		return fmt.Errorf("%s: argv byte count without tokens", label)
	}
	return nil
}

// The additive argv summary keys, per record body. Only a truly absent key keeps
// its pre-summary meaning; see rejectNullArgvSummaryFields.
var (
	agentRunnerLaunchRequestArgvFields = []string{"requestArgvDigest", "requestArgvTokenCount", "requestArgvBytes"}
	agentRunnerLaunchSpawnArgvFields   = []string{"spawnArgvDigest", "spawnArgvTokenCount", "spawnArgvBytes"}
)

// rejectNullArgvSummaryFields refuses a document in which any argv summary key
// carries an explicit JSON null. A null decodes into a nil pointer exactly like
// an absent key, so without this raw-document check a writer could present the
// pre-summary shape while really claiming (and withholding) the field. The check
// runs before the strict decode and never relaxes DisallowUnknownFields: shape
// and syntax errors are left to that decoder, and only the literal null is
// refused. The refusal names the fixed field, never a value.
//
// The scan is document-wide and depth-agnostic on purpose. The record decoder
// binds a key to a field by exact match first and then by a case-insensitive
// fallback, at every object level, so {"Receipt": {"RequestArgvDigest": null}}
// decodes into the very same nil pointer as the canonical spelling. A check that
// looked up a named outer key would skip that spelling entirely - and any null
// placed under a key it did not anticipate - so every object of the whole
// document is walked instead, including array elements. The rule therefore never
// depends on where the six keys are assumed to live.
//
// A case variant that carries a value needs no branch of its own. It decodes into
// the canonical field, and the record is then judged on the canonical body the
// package re-encodes: a lone variant cannot satisfy the all-or-none triple (the
// other two keys are absent), and a record whose hash was computed over the
// as-written spelling no longer matches that canonical body. Both refusals are
// existing rules, not new ones; a variant triple that is complete and consistent
// is the canonical summary written in another case, with no value withheld.
func rejectNullArgvSummaryFields(input []byte, fields []string, sentinel error) error {
	decoder := json.NewDecoder(bytes.NewReader(input))
	decoder.UseNumber()
	var document any
	if err := decoder.Decode(&document); err != nil {
		// A malformed document is not this check's business: the strict decoder
		// that runs next reports the syntax or shape defect with its own sentinel.
		return nil
	}
	return rejectNullArgvSummaryValue(document, fields, sentinel)
}

// rejectNullArgvSummaryValue applies the null rule to every object of a decoded
// JSON document, descending through arrays and nested objects alike. Fields are
// tested in a fixed order so a document with several null keys always reports the
// same one, and the message stays limited to fixed field names.
func rejectNullArgvSummaryValue(value any, fields []string, sentinel error) error {
	switch typed := value.(type) {
	case map[string]any:
		for _, field := range fields {
			for key, nested := range typed {
				if nested == nil && strings.EqualFold(key, field) {
					return fmt.Errorf("%w: explicit null %s", sentinel, field)
				}
			}
		}
		for _, nested := range typed {
			if err := rejectNullArgvSummaryValue(nested, fields, sentinel); err != nil {
				return err
			}
		}
	case []any:
		for _, element := range typed {
			if err := rejectNullArgvSummaryValue(element, fields, sentinel); err != nil {
				return err
			}
		}
	}
	return nil
}

var (
	// ErrInvalidAgentRunnerLaunchReceipt reports an invalid launch-intent receipt.
	ErrInvalidAgentRunnerLaunchReceipt = errors.New("invalid AgentRunner launch receipt")
	// ErrInvalidAgentRunnerLaunchIdentity reports an invalid process-identity record.
	ErrInvalidAgentRunnerLaunchIdentity = errors.New("invalid AgentRunner launch identity")
	// ErrAgentRunnerLaunchReceiptConflict reports a launch slot already owned by
	// a different launch-intent record.
	ErrAgentRunnerLaunchReceiptConflict = errors.New("AgentRunner launch receipt conflict")
	// ErrAgentRunnerLaunchIdentityConflict reports an identity slot already owned
	// by a different process-identity record.
	ErrAgentRunnerLaunchIdentityConflict = errors.New("AgentRunner launch identity conflict")
)

// AgentRunnerLaunchReceipt is the launch-intent body published before spawning.
// It is store-local metadata: never on the wire and never part of any R/C
// recordHash.
type AgentRunnerLaunchReceipt struct {
	Kind              string `json:"kind"`
	LaunchID          string `json:"launchId"`
	RequestID         string `json:"requestId"`
	RequestHash       string `json:"requestHash"`
	RunID             string `json:"runId"`
	TaskID            string `json:"taskId"`
	StepID            string `json:"stepId"`
	Attempt           int    `json:"attempt"`
	AdapterID         string `json:"adapterId"`
	ReconfirmedAt     string `json:"reconfirmedAt"`
	AuthorizationHash string `json:"authorizationHash"`
	BudgetHash        string `json:"budgetHash"`
	// Request argv summary (additive): the redacted argv the request asked for.
	// The three fields are pointers so presence is explicit: all nil means the
	// request carried no argv (records written before the summary existed stay
	// valid and serialize byte-identically), while a present triple records either
	// a populated argv or an explicitly empty one (digest plus zero counts).
	RequestArgvDigest     *string `json:"requestArgvDigest,omitempty"`
	RequestArgvTokenCount *int    `json:"requestArgvTokenCount,omitempty"`
	RequestArgvBytes      *int    `json:"requestArgvBytes,omitempty"`
}

// AgentRunnerLaunchReceiptRecord wraps the launch-intent body with its local digest.
type AgentRunnerLaunchReceiptRecord struct {
	SchemaVersion string                   `json:"schemaVersion"`
	Receipt       AgentRunnerLaunchReceipt `json:"receipt"`
	RecordHash    string                   `json:"recordHash"`
}

// AgentRunnerLaunchIdentity is the process-identity body published after a spawn.
// It is store-local metadata: never on the wire and never part of any R/C recordHash.
type AgentRunnerLaunchIdentity struct {
	Kind             string `json:"kind"`
	LaunchID         string `json:"launchId"`
	RequestID        string `json:"requestId"`
	IntentRecordHash string `json:"intentRecordHash"`
	ProcessID        string `json:"processId"`
	StartedAt        string `json:"startedAt"`
	// Spawn argv summary (additive): the redacted argv actually spawned. The same
	// presence rule as the request summary applies: all nil means no summary was
	// recorded (pre-summary records stay valid and serialize byte-identically),
	// and a present triple must be complete and consistent.
	SpawnArgvDigest     *string `json:"spawnArgvDigest,omitempty"`
	SpawnArgvTokenCount *int    `json:"spawnArgvTokenCount,omitempty"`
	SpawnArgvBytes      *int    `json:"spawnArgvBytes,omitempty"`
}

// AgentRunnerLaunchIdentityRecord wraps the identity body with its local digest.
type AgentRunnerLaunchIdentityRecord struct {
	SchemaVersion string                    `json:"schemaVersion"`
	Identity      AgentRunnerLaunchIdentity `json:"identity"`
	RecordHash    string                    `json:"recordHash"`
}

// NewAgentRunnerLaunchReceiptRecord builds a validated launch-intent record.
func NewAgentRunnerLaunchReceiptRecord(receipt AgentRunnerLaunchReceipt) (AgentRunnerLaunchReceiptRecord, error) {
	if receipt.Kind == "" {
		receipt.Kind = "agent-runner-launch-receipt"
	}
	if err := validateAgentRunnerLaunchReceipt(receipt); err != nil {
		return AgentRunnerLaunchReceiptRecord{}, err
	}
	hash, err := digestMessage(agentRunnerLaunchReceiptDomain, receipt)
	if err != nil {
		return AgentRunnerLaunchReceiptRecord{}, err
	}
	return AgentRunnerLaunchReceiptRecord{SchemaVersion: evidence.SchemaVersion, Receipt: receipt, RecordHash: hash}, nil
}

// DecodeAgentRunnerLaunchReceiptRecord strictly decodes and validates a record.
func DecodeAgentRunnerLaunchReceiptRecord(input []byte) (AgentRunnerLaunchReceiptRecord, error) {
	if err := rejectNullArgvSummaryFields(input, agentRunnerLaunchRequestArgvFields, ErrInvalidAgentRunnerLaunchReceipt); err != nil {
		return AgentRunnerLaunchReceiptRecord{}, err
	}
	var record AgentRunnerLaunchReceiptRecord
	if err := evidence.DecodeStrictJSON(input, &record); err != nil {
		return AgentRunnerLaunchReceiptRecord{}, err
	}
	if err := ValidateAgentRunnerLaunchReceiptRecord(record); err != nil {
		return AgentRunnerLaunchReceiptRecord{}, err
	}
	return record, nil
}

// ValidateAgentRunnerLaunchReceiptRecord validates schema, hashes and body.
func ValidateAgentRunnerLaunchReceiptRecord(record AgentRunnerLaunchReceiptRecord) error {
	if record.SchemaVersion != evidence.SchemaVersion || !evidence.ValidHash(record.RecordHash) {
		return fmt.Errorf("%w: schema version or record hash", ErrInvalidAgentRunnerLaunchReceipt)
	}
	if err := validateAgentRunnerLaunchReceipt(record.Receipt); err != nil {
		return err
	}
	expected, err := digestMessage(agentRunnerLaunchReceiptDomain, record.Receipt)
	if err != nil || expected != record.RecordHash {
		return fmt.Errorf("%w: recordHash mismatch", ErrInvalidAgentRunnerLaunchReceipt)
	}
	return nil
}

func validateAgentRunnerLaunchReceipt(receipt AgentRunnerLaunchReceipt) error {
	if receipt.Kind != "agent-runner-launch-receipt" {
		return fmt.Errorf("%w: invalid kind", ErrInvalidAgentRunnerLaunchReceipt)
	}
	if !evidence.ValidID(receipt.LaunchID) || !evidence.ValidID(receipt.RequestID) ||
		!evidence.ValidID(receipt.RunID) || !evidence.ValidID(receipt.TaskID) ||
		!evidence.ValidID(receipt.StepID) || !evidence.ValidID(receipt.AdapterID) {
		return fmt.Errorf("%w: invalid identity binding", ErrInvalidAgentRunnerLaunchReceipt)
	}
	if !evidence.ValidHash(receipt.RequestHash) || !evidence.ValidHash(receipt.AuthorizationHash) || !evidence.ValidHash(receipt.BudgetHash) {
		return fmt.Errorf("%w: invalid digest binding", ErrInvalidAgentRunnerLaunchReceipt)
	}
	if receipt.Attempt < 1 {
		return fmt.Errorf("%w: invalid attempt", ErrInvalidAgentRunnerLaunchReceipt)
	}
	if _, err := time.Parse(time.RFC3339, receipt.ReconfirmedAt); err != nil {
		return fmt.Errorf("%w: invalid reconfirmedAt", ErrInvalidAgentRunnerLaunchReceipt)
	}
	if err := validateAgentRunnerLaunchArgvSummary("requestArgv", receipt.RequestArgvDigest, receipt.RequestArgvTokenCount, receipt.RequestArgvBytes); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidAgentRunnerLaunchReceipt, err)
	}
	return nil
}

// NewAgentRunnerLaunchIdentityRecord builds a validated process-identity record.
func NewAgentRunnerLaunchIdentityRecord(identity AgentRunnerLaunchIdentity) (AgentRunnerLaunchIdentityRecord, error) {
	if identity.Kind == "" {
		identity.Kind = "agent-runner-process-identity"
	}
	if err := validateAgentRunnerLaunchIdentity(identity); err != nil {
		return AgentRunnerLaunchIdentityRecord{}, err
	}
	hash, err := digestMessage(agentRunnerLaunchIdentityDomain, identity)
	if err != nil {
		return AgentRunnerLaunchIdentityRecord{}, err
	}
	return AgentRunnerLaunchIdentityRecord{SchemaVersion: evidence.SchemaVersion, Identity: identity, RecordHash: hash}, nil
}

// DecodeAgentRunnerLaunchIdentityRecord strictly decodes and validates a record.
func DecodeAgentRunnerLaunchIdentityRecord(input []byte) (AgentRunnerLaunchIdentityRecord, error) {
	if err := rejectNullArgvSummaryFields(input, agentRunnerLaunchSpawnArgvFields, ErrInvalidAgentRunnerLaunchIdentity); err != nil {
		return AgentRunnerLaunchIdentityRecord{}, err
	}
	var record AgentRunnerLaunchIdentityRecord
	if err := evidence.DecodeStrictJSON(input, &record); err != nil {
		return AgentRunnerLaunchIdentityRecord{}, err
	}
	if err := ValidateAgentRunnerLaunchIdentityRecord(record); err != nil {
		return AgentRunnerLaunchIdentityRecord{}, err
	}
	return record, nil
}

// ValidateAgentRunnerLaunchIdentityRecord validates schema, hashes and body.
func ValidateAgentRunnerLaunchIdentityRecord(record AgentRunnerLaunchIdentityRecord) error {
	if record.SchemaVersion != evidence.SchemaVersion || !evidence.ValidHash(record.RecordHash) {
		return fmt.Errorf("%w: schema version or record hash", ErrInvalidAgentRunnerLaunchIdentity)
	}
	if err := validateAgentRunnerLaunchIdentity(record.Identity); err != nil {
		return err
	}
	expected, err := digestMessage(agentRunnerLaunchIdentityDomain, record.Identity)
	if err != nil || expected != record.RecordHash {
		return fmt.Errorf("%w: recordHash mismatch", ErrInvalidAgentRunnerLaunchIdentity)
	}
	return nil
}

func validateAgentRunnerLaunchIdentity(identity AgentRunnerLaunchIdentity) error {
	if identity.Kind != "agent-runner-process-identity" {
		return fmt.Errorf("%w: invalid kind", ErrInvalidAgentRunnerLaunchIdentity)
	}
	if !evidence.ValidID(identity.LaunchID) || !evidence.ValidID(identity.RequestID) {
		return fmt.Errorf("%w: invalid identity binding", ErrInvalidAgentRunnerLaunchIdentity)
	}
	if !evidence.ValidHash(identity.IntentRecordHash) {
		return fmt.Errorf("%w: invalid intent digest", ErrInvalidAgentRunnerLaunchIdentity)
	}
	if strings.TrimSpace(identity.ProcessID) == "" {
		return fmt.Errorf("%w: empty process identity", ErrInvalidAgentRunnerLaunchIdentity)
	}
	if _, err := time.Parse(time.RFC3339, identity.StartedAt); err != nil {
		return fmt.Errorf("%w: invalid startedAt", ErrInvalidAgentRunnerLaunchIdentity)
	}
	if err := validateAgentRunnerLaunchArgvSummary("spawnArgv", identity.SpawnArgvDigest, identity.SpawnArgvTokenCount, identity.SpawnArgvBytes); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidAgentRunnerLaunchIdentity, err)
	}
	return nil
}
