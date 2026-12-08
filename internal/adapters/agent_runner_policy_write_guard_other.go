//go:build !windows && !linux

package adapters

// F01, remaining platforms: there is no reviewed mutation-rights primitive here,
// so the layout is unprovable. An unprovable layout is a refusal - the assembly
// must never dispatch on "probably fine".

import (
	"fmt"

	"github.com/larsonzh/prfrail/internal/guard"
)

// managedAgentPolicyDomainWriteProofSlots is the fail-closed half for every
// platform without a reviewed mutation-rights primitive (P85 F01, design rev 3
// section 1; shape per design rev 4 section 2).
func managedAgentPolicyDomainWriteProofSlots(slots []managedAgentPolicyDomainSlot) (string, error) {
	return "", fmt.Errorf("%w: no managed-identity write proof exists on this platform, so the policy domain of %d observed slot(s) cannot be proven closed", ErrManagedAgentPolicyWriteProof, len(slots))
}

// managedAgentPolicyDomainWriteProofSlotsForIdentity keeps the shared entry point
// closed: no alternate identity can be observed here, so any non-current request
// refuses exactly like the platform itself does.
func managedAgentPolicyDomainWriteProofSlotsForIdentity(slots []managedAgentPolicyDomainSlot, spec guard.ProcessIdentitySpec, token uintptr) (string, error) {
	if token != 0 || (spec.Kind != "" && spec.Kind != guard.IdentityCurrent) {
		return "", fmt.Errorf("%w: the %q identity cannot be observed on this platform", ErrManagedAgentPolicyWriteProof, spec.Kind)
	}
	return managedAgentPolicyDomainWriteProofSlots(slots)
}
