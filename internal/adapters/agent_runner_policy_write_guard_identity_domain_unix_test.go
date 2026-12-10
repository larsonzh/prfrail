//go:build linux

package adapters

// P120 S2-IDENTITY-EVIDENCE, Linux half: only the current identity is observable,
// so every non-current request (and any subject token) refuses instead of being
// judged as the wrong subject. The remaining platforms in
// agent_runner_policy_write_guard_other.go share only the non-current refusal
// precondition and have no observation implementation - they refuse every
// request, including current; this file pins the Linux leg on the CI.

import (
	"errors"
	"strings"
	"testing"

	"github.com/larsonzh/prfrail/internal/guard"
)

// TestManagedPolicyIdentityDomainRejectsNonCurrentIdentityUnix pins fact (c):
// dedicated, restricted and appcontainer identities are refused on the non-Windows
// halves with the ErrManagedAgentPolicyWriteProof family and produce no digest.
// Nil slots are intentional - the refusal happens before observation.
func TestManagedPolicyIdentityDomainRejectsNonCurrentIdentityUnix(t *testing.T) {
	for _, testCase := range []struct {
		name  string
		spec  guard.ProcessIdentitySpec
		token uintptr
	}{
		{name: "dedicated", spec: guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated}},
		{name: "restricted", spec: guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}},
		{name: "appcontainer", spec: guard.ProcessIdentitySpec{Kind: guard.IdentityAppContainer}},
		{name: "current with a subject token", spec: guard.ProcessIdentitySpec{Kind: guard.IdentityCurrent}, token: 1},
	} {
		digest, err := managedAgentPolicyDomainWriteProofSlotsForIdentity(nil, testCase.spec, testCase.token)
		if !errors.Is(err, ErrManagedAgentPolicyWriteProof) {
			t.Fatalf("%s must be refused with ErrManagedAgentPolicyWriteProof, got %v", testCase.name, err)
		}
		// The refusal must be the identity observation itself, not any other slot
		// refusal: deleting the identity guard while leaving the generic slot path
		// intact must turn this test red even where the generic path also refuses.
		if !strings.Contains(err.Error(), "cannot be observed on this platform") {
			t.Fatalf("%s must refuse with the platform-observation wording, got %v", testCase.name, err)
		}
		if digest != "" {
			t.Fatalf("%s must not produce an observation digest, got %q", testCase.name, digest)
		}
	}
}
