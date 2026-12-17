//go:build windows

package adapters

// P120 S2-IDENTITY-EVIDENCE, Windows half: the observation may only judge the
// identity the spec names. A kind that disagrees with the supplied subject token
// refuses BEFORE any slot is observed, so a failed identity derivation can never
// fall back to the operator token.
//
// P115 already pins the same rule through the handle-form entry in
// TestManagedPolicyProofIdentityAndTokenMustAgreeWindows; this file re-pins it in
// the minimal form required by P120, directly on the identity-aware seam, so the
// invariant survives even if that heavier test is skipped for host reasons (it
// needs an openable process token).

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/larsonzh/prfrail/internal/evidence"
	"github.com/larsonzh/prfrail/internal/guard"
)

// TestManagedPolicyIdentityDomainRejectsKindTokenMismatchWindows pins fact (b):
// the BINDING stage refuses a restricted/dedicated kind without a token, a
// current kind WITH a token, and an unsupported kind, each with its specific
// wording, and produces no digest. Pinning the wording (not just the error
// family) keeps this test red when the binding check is deleted but a downstream
// subject check would still refuse on its own. Nil slots are intentional - the
// refusal happens before observation.
func TestManagedPolicyIdentityDomainRejectsKindTokenMismatchWindows(t *testing.T) {
	for _, testCase := range []struct {
		name     string
		spec     guard.ProcessIdentitySpec
		token    uintptr
		wantText string
	}{
		{name: "restricted without a token", spec: guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}, wantText: "requires a subject token"},
		{name: "dedicated without a token", spec: guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated}, wantText: "requires a subject token"},
		{name: "current with a token", spec: guard.ProcessIdentitySpec{Kind: guard.IdentityCurrent}, token: 1, wantText: "must not carry a subject token"},
		{name: "appcontainer is not supported", spec: guard.ProcessIdentitySpec{Kind: guard.IdentityAppContainer}, wantText: "is not supported by the observation"},
	} {
		digest, err := managedAgentPolicyDomainWriteProofSlotsForIdentity(nil, testCase.spec, testCase.token)
		if !errors.Is(err, ErrManagedAgentPolicyWriteProof) {
			t.Fatalf("%s must be refused with ErrManagedAgentPolicyWriteProof, got %v", testCase.name, err)
		}
		if !strings.Contains(err.Error(), testCase.wantText) {
			t.Fatalf("%s must refuse with %q at the binding stage, got %v", testCase.name, testCase.wantText, err)
		}
		if digest != "" {
			t.Fatalf("%s must not produce an observation digest, got %q", testCase.name, digest)
		}
	}
}

// TestManagedIdentityWriteGuardHandlesIdentityDomainWindows pins the :1 identity
// observation domain: a sealed domain accepts with a valid digest, the :1 digest
// is never equal to the :2 four-slot digest on the same domain, a re-run is byte
// identical, a mutation-right refusal still carries a non-empty digest, and a
// kind/token mismatch refuses at the binding stage without a digest.
func TestManagedIdentityWriteGuardHandlesIdentityDomainWindows(t *testing.T) {
	root := identityTestProbeRoot(t)
	base := filepath.Join(root, "domain")
	directory := filepath.Join(base, "policy")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatalf("create the probe policy directory: %v", err)
	}
	identityTestSealDirectoryForManagedSubject(t, directory)
	identityTestSealDirectoryForManagedSubject(t, base)
	identityTestSealDirectoryForManagedSubject(t, root)

	spec := guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}
	lease, err := guard.DeriveManagedIdentityToken(spec)
	if err != nil {
		t.Fatalf("derive the restricted identity lease: %v", err)
	}
	if lease == nil || lease.Handle() == 0 {
		t.Fatal("the restricted derivation returned no lease handle")
	}
	t.Cleanup(func() { guard.CloseManagedIdentityToken(lease) })
	token := syscall.Handle(lease.Handle())
	policy, policyID, parent, parentID := identityTestBoundDomain(t, directory)

	identityDigest, identityErr := VerifyManagedIdentityWriteGuardHandles(policy, policyID, parent, parentID, nil, spec, token)
	if identityErr != nil {
		t.Fatalf("a sealed domain must be accepted by the identity observation domain, got %v", identityErr)
	}
	if !evidence.ValidHash(identityDigest) {
		t.Fatalf("an accepted identity-domain observation must carry a hash digest, got %q", identityDigest)
	}
	fourSlotDigest, fourSlotErr := VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(policy, policyID, parent, parentID, nil, spec, token)
	if fourSlotErr != nil {
		t.Fatalf("the four-slot observation of the same domain must accept, got %v", fourSlotErr)
	}
	if !evidence.ValidHash(fourSlotDigest) {
		t.Fatalf("the four-slot observation must carry a hash digest, got %q", fourSlotDigest)
	}
	if identityDigest == fourSlotDigest {
		t.Fatal("the :1 identity-domain digest must never equal the :2 four-slot digest")
	}
	againDigest, againErr := VerifyManagedIdentityWriteGuardHandles(policy, policyID, parent, parentID, nil, spec, token)
	if againErr != nil {
		t.Fatalf("re-running the identity-domain observation failed: %v", againErr)
	}
	if againDigest != identityDigest {
		t.Fatalf("the identity-domain observation must be byte-identical on a re-run: %q != %q", againDigest, identityDigest)
	}

	if mismatchDigest, mismatchErr := VerifyManagedIdentityWriteGuardHandles(policy, policyID, parent, parentID, nil, guard.ProcessIdentitySpec{Kind: guard.IdentityCurrent}, token); !errors.Is(mismatchErr, ErrManagedAgentPolicyWriteProof) || mismatchDigest != "" {
		t.Fatalf("current identity with a token must refuse at binding, got digest=%q err=%v", mismatchDigest, mismatchErr)
	}
	if mismatchDigest, mismatchErr := VerifyManagedIdentityWriteGuardHandles(policy, policyID, parent, parentID, nil, spec, 0); !errors.Is(mismatchErr, ErrManagedAgentPolicyWriteProof) || mismatchDigest != "" {
		t.Fatalf("restricted identity without a token must refuse at binding, got digest=%q err=%v", mismatchDigest, mismatchErr)
	}

	identityTestRunICACLS(t, directory, "/grant", "*"+identityTestRestrictedEveryoneSID+":(OI)(CI)W")
	refusedDigest, refusedErr := VerifyManagedIdentityWriteGuardHandles(policy, policyID, parent, parentID, nil, spec, token)
	if !errors.Is(refusedErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("a policy-directory write grant must refuse the identity observation, got %v", refusedErr)
	}
	if refusedDigest == "" {
		t.Fatal("a refused identity-domain observation must still carry a non-empty digest")
	}
	if !evidence.ValidHash(refusedDigest) {
		t.Fatalf("a refused identity-domain digest must still be a hash, got %q", refusedDigest)
	}
	if refusedDigest == identityDigest {
		t.Fatal("a refused observation must differ from the accepted digest")
	}
	identityTestRequireMutationRefusal(t, refusedErr, "policy directory")
}

// TestManagedIdentityWriteProofDigestPinsDomainsAndKindPrefix pins the :2 digest
// byte identity and the :1 kind prefix at the pure digest helper.
func TestManagedIdentityWriteProofDigestPinsDomainsAndKindPrefix(t *testing.T) {
	lines := []string{"slot-a", "slot-b"}
	fourSlot := managedAgentPolicyDomainWriteProofDigest(managedAgentPolicyWriteProofDomain, "", lines)
	wantFourSlot := evidence.Digest(managedAgentPolicyWriteProofDomain, []byte("slot-a\nslot-b"))
	if fourSlot != wantFourSlot {
		t.Fatalf("the :2 digest body changed: got %q want %q", fourSlot, wantFourSlot)
	}
	restricted := managedAgentPolicyDomainWriteProofDigest(managedAgentPolicyIdentityWriteProofDomain, string(guard.IdentityRestricted), lines)
	wantRestricted := evidence.Digest(managedAgentPolicyIdentityWriteProofDomain, []byte("restricted\nslot-a\nslot-b"))
	if restricted != wantRestricted {
		t.Fatalf("the :1 digest body = %q, want %q", restricted, wantRestricted)
	}
	dedicated := managedAgentPolicyDomainWriteProofDigest(managedAgentPolicyIdentityWriteProofDomain, string(guard.IdentityDedicated), lines)
	if restricted == dedicated {
		t.Fatal("the :1 digest must pin the identity kind prefix")
	}
	if restricted == fourSlot {
		t.Fatal("the :1 and :2 digests must never compare equal")
	}
}
