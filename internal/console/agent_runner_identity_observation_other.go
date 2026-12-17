//go:build !windows && !linux

package console

import (
	"fmt"

	"github.com/larsonzh/prfrail/internal/adapters"
	"github.com/larsonzh/prfrail/internal/guard"
)

// agentRunnerObserveIdentityDomainPlatform refuses every request on platforms
// without an observation implementation (CONTRACTS.md, identity observation
// domain). Every parameter is unused by this fail-closed half and pinned as _ so
// the editor reports no unused parameters.
func agentRunnerObserveIdentityDomainPlatform(_ *agentRunnerPolicyDomainChain, _ []adapters.ManagedPolicyDomainBoundFile, _ guard.ProcessIdentitySpec, _ uintptr) (string, error) {
	return "", fmt.Errorf("%w: the identity observation domain is not implemented on this platform", ErrInvalidConfig)
}

// agentRunnerObserveIdentityAwareWriteProofPlatform refuses every request on
// platforms without a managed-identity observation implementation. Every
// parameter is unused by this fail-closed half and pinned as _ so the editor
// reports no unused parameters.
func agentRunnerObserveIdentityAwareWriteProofPlatform(_ *agentRunnerPolicyDomainChain, _ []adapters.ManagedPolicyDomainBoundFile, _ guard.ProcessIdentitySpec, _ uintptr) (string, error) {
	return "", fmt.Errorf("%w: the managed-identity write observation is not implemented on this platform", ErrInvalidConfig)
}
