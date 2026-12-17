package console

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/larsonzh/prfrail/internal/evidence"
)

// TestP127PublishRefusalCarriesIdentityRefusalDigest pins P127 r2 finding 4
// (A3/A5): a publish refusal raised from an identity-domain observation error
// must keep the structured (:1) refusal digest extractable from the refusal
// decision (the receipt ErrorEvidence), instead of only flattening it into the
// hashed reason text.
func TestP127PublishRefusalCarriesIdentityRefusalDigest(t *testing.T) {
	refusalDigest := evidence.Digest("proofrail:agent-runner-policy-write-guard-identity:1\n", []byte("p127-refusal-probe"))
	refusal := &AgentRunnerIdentityRefusalError{
		Digest: refusalDigest,
		Cause:  fmt.Errorf("%w: the identity-domain write guard refused", ErrInvalidConfig),
	}
	extracted, ok := AgentRunnerIdentityRefusalDigest(refusal)
	if !ok || extracted != refusalDigest {
		t.Fatalf("the test refusal must expose its digest, got %q found=%v", extracted, ok)
	}

	runtime := &agentRunnerRuntime{clock: func() time.Time { return time.Unix(1700000000, 0).UTC() }}
	decision := runtime.blockedPromotionForError(refusal)
	if decision.Outcome != "failed" {
		t.Fatalf("an identity-domain publish refusal must fail closed, got %+v", decision)
	}
	if decision.AcceptedSnapshotHash != "" || len(decision.LeaseEvidence) != 0 {
		t.Fatalf("a failed promotion must carry no accepted snapshot and no lease evidence, got %+v", decision)
	}
	found := false
	for _, item := range decision.ErrorEvidence {
		if item == refusalDigest {
			found = true
		}
		if !evidence.ValidHash(item) {
			t.Fatalf("every publish refusal evidence entry must be a valid hash, got %q", item)
		}
	}
	if !found {
		t.Fatalf("the publish refusal receipt must carry the structured identity refusal digest %q in ErrorEvidence %v", refusalDigest, decision.ErrorEvidence)
	}

	// A plain error without a structured refusal digest still fails closed with
	// its blocked-domain evidence and never synthesizes a digest.
	plain := runtime.blockedPromotionForError(errors.New("no structured refusal"))
	if plain.Outcome != "failed" || len(plain.ErrorEvidence) != 1 || !evidence.ValidHash(plain.ErrorEvidence[0]) {
		t.Fatalf("a plain publish refusal must keep the single blocked-domain evidence entry, got %+v", plain)
	}
}
