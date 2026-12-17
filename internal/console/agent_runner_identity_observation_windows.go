//go:build windows

package console

import (
	"syscall"

	"github.com/larsonzh/prfrail/internal/adapters"
	"github.com/larsonzh/prfrail/internal/guard"
)

// agentRunnerObserveIdentityDomainPlatform calls the Windows identity-domain (:1)
// observation with the exact bound handles and the supplied identity subject.
func agentRunnerObserveIdentityDomainPlatform(chain *agentRunnerPolicyDomainChain, files []adapters.ManagedPolicyDomainBoundFile, spec guard.ProcessIdentitySpec, token uintptr) (string, error) {
	return adapters.VerifyManagedIdentityWriteGuardHandles(chain.dir, chain.dirID, chain.parent, chain.parentID, files, spec, syscall.Handle(token))
}

// agentRunnerObserveIdentityAwareWriteProofPlatform calls the Windows
// identity-aware four-slot (:2) observation for the managed subject.
func agentRunnerObserveIdentityAwareWriteProofPlatform(chain *agentRunnerPolicyDomainChain, files []adapters.ManagedPolicyDomainBoundFile, spec guard.ProcessIdentitySpec, token uintptr) (string, error) {
	return adapters.VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(chain.dir, chain.dirID, chain.parent, chain.parentID, files, spec, syscall.Handle(token))
}
