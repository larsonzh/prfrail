//go:build linux

package console

import (
	"fmt"

	"github.com/larsonzh/prfrail/internal/adapters"
	"github.com/larsonzh/prfrail/internal/guard"
)

// agentRunnerObserveIdentityDomainPlatform keeps the Linux half fail-closed: only
// the current identity is observable, and it produces no identity digest (the
// identity domain is only produced for managed identities). The domain chain and
// the file slots are unused by this half and pinned as _ so the editor reports no
// unused parameters.
func agentRunnerObserveIdentityDomainPlatform(_ *agentRunnerPolicyDomainChain, _ []adapters.ManagedPolicyDomainBoundFile, spec guard.ProcessIdentitySpec, token uintptr) (string, error) {
	if !agentRunnerIdentitySpecIsCurrent(spec) {
		return "", fmt.Errorf("%w: the %q identity cannot be observed on the identity domain of this platform", ErrInvalidConfig, spec.Kind)
	}
	if token != 0 {
		return "", fmt.Errorf("%w: the %q identity must not carry a token handle", ErrInvalidConfig, spec.Kind)
	}
	return "", nil
}

// agentRunnerObserveIdentityAwareWriteProofPlatform refuses every non-current
// identity on Linux; the current identity keeps the existing four-slot
// observation path.
func agentRunnerObserveIdentityAwareWriteProofPlatform(chain *agentRunnerPolicyDomainChain, files []adapters.ManagedPolicyDomainBoundFile, spec guard.ProcessIdentitySpec, token uintptr) (string, error) {
	if !agentRunnerIdentitySpecIsCurrent(spec) {
		return "", fmt.Errorf("%w: the %q identity is not supported by the managed-identity observation on this platform", ErrInvalidConfig, spec.Kind)
	}
	if token != 0 {
		return "", fmt.Errorf("%w: the %q identity must not carry a token handle", ErrInvalidConfig, spec.Kind)
	}
	return adapters.VerifyManagedAgentCannotWritePolicyDomainHandles(chain.dir, chain.dirID, chain.parent, chain.parentID, files)
}
