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
	"strings"
	"testing"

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
