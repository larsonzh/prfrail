//go:build windows

package adapters

// P115 M-6.4: the two impersonation failure faces of the managed policy
// observation, driven through the unexported seams rather than through a token the
// kernel would have to refuse. Both faces must REFUSE with no digest: an observation
// that could not be taken as the managed identity, or that cannot be closed, is not
// evidence about the managed identity.

import (
	"errors"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
)

// identityTestObserveThroughGlobalSeam runs the observation with the package-level
// subject seam. These two tests are the only place the seam is used: they inject a
// failing impersonation/revert step, which no caller-facing entry point exposes.
func identityTestObserveThroughGlobalSeam(t *testing.T, directory string) (string, error) {
	t.Helper()
	policy, policyID, parent, parentID := identityTestBoundDomain(t, directory)
	slots, err := managedAgentPolicyDomainHandleSlots(policy, policyID, parent, parentID, nil)
	if err != nil {
		t.Fatalf("build the probe slots: %v", err)
	}
	return managedAgentPolicyDomainWriteProofSlots(slots)
}

// TestManagedPolicyProofRefusesWhenImpersonationFailsWindows pins the first seam:
// when installing the impersonation fails, the proof refuses BEFORE any observation
// and produces no digest. The probe domain is operator-owned, so a fallback to the
// process identity would have produced a refusal WITH a digest; the empty digest plus
// the impersonation text is what tells the two apart.
func TestManagedPolicyProofRefusesWhenImpersonationFailsWindows(t *testing.T) {
	previousImpersonate := managedPolicyImpersonateFn
	managedPolicyImpersonateFn = func(syscall.Token) error { return syscall.ERROR_ACCESS_DENIED }
	t.Cleanup(func() { managedPolicyImpersonateFn = previousImpersonate })

	restore := setManagedPolicyProbeTokenForTest(identityTestRestrictedToken(t))
	t.Cleanup(restore)

	digest, proofErr := identityTestObserveThroughGlobalSeam(t, identityTestProbeRoot(t))
	if !errors.Is(proofErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("a failed impersonation must refuse the proof, got %v", proofErr)
	}
	if digest != "" {
		t.Fatalf("a refusal taken before any observation must carry no digest, got %q", digest)
	}
	if !strings.Contains(proofErr.Error(), "impersonate the managed identity") {
		t.Fatalf("the refusal must come from the impersonation step, got %v", proofErr)
	}
}

// TestManagedPolicyProofRefusesWhenImpersonationLevelDowngradedWindows pins G-7: a
// kernel-side downgrade of the impersonation level is refused before any probe runs,
// because the observation would otherwise answer for a weaker subject than the one
// it records.
func TestManagedPolicyProofRefusesWhenImpersonationLevelDowngradedWindows(t *testing.T) {
	previousImpersonate := managedPolicyImpersonateFn
	previousLevel := managedPolicyImpersonationLevelFn
	managedPolicyImpersonateFn = func(syscall.Token) error { return nil }
	managedPolicyImpersonationLevelFn = func() error { return errors.New("SecurityIdentification") }
	t.Cleanup(func() {
		managedPolicyImpersonateFn = previousImpersonate
		managedPolicyImpersonationLevelFn = previousLevel
	})

	restore := setManagedPolicyProbeTokenForTest(identityTestRestrictedToken(t))
	t.Cleanup(restore)

	digest, proofErr := identityTestObserveThroughGlobalSeam(t, identityTestProbeRoot(t))
	if !errors.Is(proofErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("a downgraded impersonation level must refuse the proof, got %v", proofErr)
	}
	if digest != "" {
		t.Fatalf("a refusal taken before any observation must carry no digest, got %q", digest)
	}
	if !strings.Contains(proofErr.Error(), "impersonate the managed identity") {
		t.Fatalf("the refusal must come from the impersonation step, got %v", proofErr)
	}
}

// TestManagedPolicyProofRefusesWhenRevertFailsWindows pins the second seam: the
// revert is explicit so that its failure surfaces as a refusal even when the probes
// themselves ran. The observation runs on a dedicated OS thread (G-2) which is
// deliberately NOT unlocked after a failed revert: the runtime terminates that
// polluted thread instead of returning it to the pool. What the caller receives is
// REFUSED with no digest, exactly like every other unprovable observation.
//
// R2-3 pins the unlock discipline mechanically instead of by reading the source: the
// revert is called (observed through a counting seam) and the unlock is NEVER called,
// so a regression that unlocks a still-impersonating thread fails here.
//
// R3-4 (G-2): the counters are read only AFTER the result has been received, and
// R3-1 makes that safe by construction - the send is the last step of the
// observation goroutine, so every cleanup decision (including the seam hook) has
// happened-before the receive. The revert seam also asserts, at the moment it runs,
// that no result has been published yet, which turns the ordering itself into a
// tested property instead of an assumption.
func TestManagedPolicyProofRefusesWhenRevertFailsWindows(t *testing.T) {
	previousImpersonate := managedPolicyImpersonateFn
	previousLevel := managedPolicyImpersonationLevelFn
	previousRevert := managedPolicyRevertToSelfFn
	previousUnlock := managedPolicyUnlockThreadFn
	managedPolicyImpersonateFn = func(syscall.Token) error { return nil }
	// The faked impersonation installs no thread token, so the real level check
	// cannot pass; the fault this test injects is the revert, not the level.
	managedPolicyImpersonationLevelFn = func() error { return nil }
	var published atomic.Bool
	var revertCalls atomic.Int32
	managedPolicyRevertToSelfFn = func() error {
		// R3-1: the cleanup decision must precede every publication of the result.
		if published.Load() {
			t.Errorf("the revert seam ran after the result had been published")
		}
		revertCalls.Add(1)
		return syscall.ERROR_ACCESS_DENIED
	}
	var unlockCalls atomic.Int32
	managedPolicyUnlockThreadFn = func() { unlockCalls.Add(1) }
	t.Cleanup(func() {
		managedPolicyImpersonateFn = previousImpersonate
		managedPolicyImpersonationLevelFn = previousLevel
		managedPolicyRevertToSelfFn = previousRevert
		managedPolicyUnlockThreadFn = previousUnlock
	})

	restore := setManagedPolicyProbeTokenForTest(identityTestRestrictedToken(t))
	t.Cleanup(restore)

	digest, proofErr := identityTestObserveThroughGlobalSeam(t, identityTestProbeRoot(t))
	// R3-4: from here on the observation goroutine has finished (R3-1 sends last), so
	// the seam counters below are final and can be asserted without a race.
	published.Store(true)
	if !errors.Is(proofErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("a failed revert must refuse the proof, got %v", proofErr)
	}
	if digest != "" {
		t.Fatalf("a refusal produced by the revert must carry no digest, got %q", digest)
	}
	if !strings.Contains(proofErr.Error(), "revert the managed identity impersonation") {
		t.Fatalf("the refusal must come from the revert step, got %v", proofErr)
	}
	if revertCalls.Load() == 0 {
		t.Fatal("the revert seam must be called on the observation thread")
	}
	if unlockCalls.Load() != 0 {
		t.Fatalf("a failed revert must leave the OS thread locked, got %d unlock call(s)", unlockCalls.Load())
	}
}
