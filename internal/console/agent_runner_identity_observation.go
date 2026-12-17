package console

import (
	"errors"
	"fmt"

	"github.com/larsonzh/prfrail/internal/adapters"
	"github.com/larsonzh/prfrail/internal/evidence"
	"github.com/larsonzh/prfrail/internal/guard"
)

// AgentRunnerIdentityRefusalError preserves the refusal digest an identity-domain
// observation produced alongside its refusal (P127 r1 finding 5, A3/A5). The
// refusal digest is refusal EVIDENCE only: it is never adoptable as admission
// evidence, but it must stay extractable from the assembly error chain instead of
// being flattened into a message string. Cause already wraps ErrInvalidConfig, so
// errors.Is keeps working through Unwrap.
type AgentRunnerIdentityRefusalError struct {
	Digest string
	Cause  error
}

// Error reports the refusal cause and, when present, the refusal digest.
func (e *AgentRunnerIdentityRefusalError) Error() string {
	if e == nil {
		return ""
	}
	if e.Digest == "" {
		return fmt.Sprintf("%v", e.Cause)
	}
	return fmt.Sprintf("%v (refusal digest %s)", e.Cause, e.Digest)
}

// Unwrap returns the refusal cause so errors.Is/As reach the underlying chain.
func (e *AgentRunnerIdentityRefusalError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// AgentRunnerIdentityRefusalDigest extracts the refusal digest carried by an
// identity-domain observation error chain. The bool reports whether a digest was
// present; an absent digest is never synthesized.
func AgentRunnerIdentityRefusalDigest(err error) (string, bool) {
	var refusal *AgentRunnerIdentityRefusalError
	if !errors.As(err, &refusal) || refusal.Digest == "" {
		return "", false
	}
	return refusal.Digest, true
}

// observeIdentityDomain forwards the identity observation domain (:1) to the
// platform half. The platform half decides which identities are observable:
// Windows observes the managed subject through the identity-domain adapters
// entry; Linux only observes current and produces no identity digest; every other
// platform refuses all requests (CONTRACTS.md, identity observation domain).
//
// A failed observation is a configuration refusal on every caller (creation,
// reuse and reload), so it wraps ErrInvalidConfig exactly like observeDomain.
// The adapter's refusal digest (a non-empty proof returned with the error) is
// preserved structurally via AgentRunnerIdentityRefusalError, not only through the
// message text.
func (chain *agentRunnerPolicyDomainChain) observeIdentityDomain(files []adapters.ManagedPolicyDomainBoundFile, spec guard.ProcessIdentitySpec, token uintptr) (string, error) {
	proof, err := agentRunnerObserveIdentityDomainPlatform(chain, files, spec, token)
	if err != nil {
		cause := fmt.Errorf("%w: the identity-domain write guard of the frozen policy domain %s cannot be proven unwritable by the managed identity: %v", ErrInvalidConfig, chain.directory, err)
		if proof != "" {
			return proof, &AgentRunnerIdentityRefusalError{Digest: proof, Cause: cause}
		}
		return proof, cause
	}
	return proof, nil
}

// agentRunnerObserveIdentityAwareWriteProof is the managed-subject (four-slot :2)
// observation seam. It is a package variable so an in-package test can substitute
// a stub; production always calls the platform half and never reads it from
// configuration.
// test seam; production value unchanged; documented at slice closeout
var agentRunnerObserveIdentityAwareWriteProof = func(chain *agentRunnerPolicyDomainChain, files []adapters.ManagedPolicyDomainBoundFile, spec guard.ProcessIdentitySpec, token uintptr) (string, error) {
	return agentRunnerObserveIdentityAwareWriteProofPlatform(chain, files, spec, token)
}

// agentRunnerIdentityRefusalForDomain runs the read-only :1 identity-domain
// observation when a :2 managed-subject observation refused (P127 r5 finding 5).
// The :1 observation is refusal EVIDENCE only: when it also refuses it carries a
// refusal digest, which is preserved structurally on the returned error so a
// permission refusal that the :2 observation caught first still yields a :1
// digest. When the :1 observation does not refuse (or the run identity is
// current) the original cause is returned unchanged.
func agentRunnerIdentityRefusalForDomain(chain *agentRunnerPolicyDomainChain, files []adapters.ManagedPolicyDomainBoundFile, spec guard.ProcessIdentitySpec, token uintptr, cause error) error {
	if cause == nil || agentRunnerIdentitySpecIsCurrent(spec) {
		return cause
	}
	_, identityErr := chain.observeIdentityDomain(files, spec, token)
	if identityErr == nil {
		return cause
	}
	digest, ok := AgentRunnerIdentityRefusalDigest(identityErr)
	if !ok || !evidence.ValidHash(digest) {
		return cause
	}
	return &AgentRunnerIdentityRefusalError{
		Digest: digest,
		Cause:  fmt.Errorf("%w (identity-domain observation also refused: %v)", cause, identityErr),
	}
}
