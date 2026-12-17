//go:build windows

package console

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsonzh/prfrail/internal/adapters"
	"github.com/larsonzh/prfrail/internal/evidence"
	"github.com/larsonzh/prfrail/internal/guard"
)

func p127ProbeRoot(t *testing.T) string {
	t.Helper()
	volume := filepath.VolumeName(os.Getenv("SystemRoot"))
	if volume == "" {
		t.Skip("no SystemRoot volume is available for the probe tree")
	}
	directory, err := os.MkdirTemp(volume+string(filepath.Separator), "pfrail-p127-probe-")
	if err != nil {
		t.Skipf("the probe root cannot be created: %v", err)
	}
	t.Cleanup(func() {
		if removeErr := os.RemoveAll(directory); removeErr != nil {
			t.Errorf("remove the probe tree: %v (residual path %q must be removed by hand)", removeErr, directory)
		}
	})
	return directory
}

func p127RunICACLS(t *testing.T, args ...string) {
	t.Helper()
	tool, err := exec.LookPath("icacls")
	if err != nil {
		t.Skipf("icacls is unavailable: %v", err)
	}
	if output, runErr := exec.Command(tool, args...).CombinedOutput(); runErr != nil {
		t.Fatalf("icacls %s failed: %v (%s)", strings.Join(args, " "), runErr, strings.TrimSpace(string(output)))
	}
}

// p127SealForManagedSubject seals one directory for the production-shaped
// restricted token: the subject keeps read access through Everyone, while the
// operator keeps full control through Authenticated Users so the fixture can
// clean up. The OWNER RIGHTS ace removes the implicit owner write grant.
func p127SealForManagedSubject(t *testing.T, path string) {
	t.Helper()
	p127RunICACLS(t, path,
		"/inheritance:r",
		"/grant:r",
		"*S-1-5-32-544:(OI)(CI)F",
		"*S-1-5-18:(OI)(CI)F",
		"*S-1-1-0:(OI)(CI)RX",
		"*S-1-5-11:(OI)(CI)F",
		"*S-1-3-4:(RC)",
	)
	t.Cleanup(func() {
		if output, err := exec.Command("icacls", path, "/reset").CombinedOutput(); err != nil {
			t.Errorf("restore the probe ACL of %q: %v (%s)", path, err, strings.TrimSpace(string(output)))
		}
	})
}

func p127RunFixture(t *testing.T, runRoot string) (*adapters.AgentRunnerReplayStore, string) {
	t.Helper()
	if err := ensureAgentRunnerEventLogMarker(runEventLogPath(runRoot)); err != nil {
		t.Fatal(err)
	}
	const runID = "run-p127"
	store, err := adapters.NewAgentRunnerReplayStoreForRun(runRoot, runID)
	if err != nil {
		t.Fatal(err)
	}
	return store, runID
}

// p127DeriveLease derives one opaque managed-identity lease for a fixture and
// returns its raw token handle for the observation calls that still take uintptr.
func p127DeriveLease(t *testing.T, spec guard.ProcessIdentitySpec) uintptr {
	t.Helper()
	lease, err := guard.DeriveManagedIdentityToken(spec)
	if err != nil {
		t.Fatalf("derive the managed identity lease: %v", err)
	}
	if lease == nil || lease.Handle() == 0 {
		t.Fatal("the managed identity lease derivation returned no handle")
	}
	t.Cleanup(func() { guard.CloseManagedIdentityToken(lease) })
	return lease.Handle()
}

func p127ReadAnchor(t *testing.T, runRoot, taskID, stepID string) (agentRunnerFrozenPolicyAnchor, string) {
	t.Helper()
	anchorPath := agentRunnerFrozenPolicyAnchorPath(runRoot, taskID, stepID, 1)
	raw, err := os.ReadFile(anchorPath)
	if err != nil {
		t.Fatalf("read the frozen policy anchor: %v", err)
	}
	var anchor agentRunnerFrozenPolicyAnchor
	if err := evidence.DecodeStrictJSON(raw, &anchor); err != nil {
		t.Fatalf("decode the frozen policy anchor: %v", err)
	}
	return anchor, anchorPath
}

func p127WriteAnchor(t *testing.T, anchorPath string, anchor agentRunnerFrozenPolicyAnchor) {
	t.Helper()
	payload, err := agentRunnerFrozenPolicyAnchorPayload(anchor)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(anchorPath, payload, 0o600); err != nil {
		t.Fatalf("rewrite the frozen policy anchor: %v", err)
	}
}

// TestP127ManagedIdentityFreezeAndReverifyWindows pins the wired managed-identity
// path end to end on a non-elevated Windows host: a real restricted lease seals
// both the four-slot and identity domains into the anchor, a fresh derivation
// reverifies them, and tampering or deleting the identity field fails closed.
func TestP127ManagedIdentityFreezeAndReverifyWindows(t *testing.T) {
	spec := guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}
	token := p127DeriveLease(t, spec)

	probe := p127ProbeRoot(t)
	runRoot := filepath.Join(probe, "run")
	if err := os.MkdirAll(runRoot, 0o755); err != nil {
		t.Fatalf("create the run root: %v", err)
	}
	store, runID := p127RunFixture(t, runRoot)
	p127SealForManagedSubject(t, probe)
	p127SealForManagedSubject(t, runRoot)

	const taskID = "task-p127"
	const stepID = "step-p127"
	body := p85PolicyBody(runID+"-chain", taskID)
	if _, err := persistAgentRunnerFrozenPolicyProven(store, runRoot, runID, taskID, stepID, 1, body, "", spec, token); err != nil {
		t.Fatalf("freeze the policy under the restricted identity: %v", err)
	}
	anchor, anchorPath := p127ReadAnchor(t, runRoot, taskID, stepID)
	if !evidence.ValidHash(anchor.IdentityWriteProof) {
		t.Fatalf("a managed-identity seal must carry a valid identity write proof, got %q", anchor.IdentityWriteProof)
	}
	if anchor.IdentityWriteProof == anchor.ManagedWriteProof {
		t.Fatal("the identity-domain proof must differ from the four-slot proof")
	}
	if _, err := loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, spec, guard.DeriveManagedIdentityToken); err != nil {
		t.Fatalf("the managed policy must reverify with a fresh same-source token: %v", err)
	}

	tampered := anchor
	tampered.IdentityWriteProof = evidence.Digest("", []byte("p127-tampered-identity-proof"))
	p127WriteAnchor(t, anchorPath, tampered)
	_, err := loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, spec, guard.DeriveManagedIdentityToken)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("a tampered identity write proof must refuse the load, got %v", err)
	}
	if !strings.Contains(err.Error(), "identity-domain write proof") || !strings.Contains(err.Error(), "not the proof of the domain") {
		t.Fatalf("the refusal must name the identity-domain proof mismatch, got %v", err)
	}

	deleted := anchor
	deleted.IdentityWriteProof = ""
	p127WriteAnchor(t, anchorPath, deleted)
	_, err = loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, spec, guard.DeriveManagedIdentityToken)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("a managed run must refuse an anchor without an identity write proof, got %v", err)
	}
	if !strings.Contains(err.Error(), "carries no identity-domain write proof") {
		t.Fatalf("the refusal must name the missing identity-domain proof branch, got %v", err)
	}
}

// TestP127CurrentIdentityAnchorConservationWindows pins the state-one current
// path: the anchor payload stays byte-identical (omitempty), the four-slot proof
// keeps its value, the load reverifies through the unchanged four-slot seam, and
// the state-three shapes fail closed.
func TestP127CurrentIdentityAnchorConservationWindows(t *testing.T) {
	runRoot := t.TempDir()
	store, runID := p127RunFixture(t, runRoot)
	const taskID = "task-p127"
	const stepID = "step-p127"
	proof := assemblyManagedWriteProof
	p85StubManagedWriteProofObservation(t, proof)
	body := p85PolicyBody(runID+"-chain", taskID)
	if _, err := persistAgentRunnerFrozenPolicyProven(store, runRoot, runID, taskID, stepID, 1, body, proof, guard.ProcessIdentitySpec{}, 0); err != nil {
		t.Fatalf("freeze the current-identity policy: %v", err)
	}
	anchor, anchorPath := p127ReadAnchor(t, runRoot, taskID, stepID)
	raw, err := os.ReadFile(anchorPath)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("identityWriteProof")) {
		t.Fatalf("a current-identity anchor must omit identityWriteProof: %s", raw)
	}
	if anchor.IdentityWriteProof != "" {
		t.Fatalf("a current-identity anchor must carry no identity write proof, got %q", anchor.IdentityWriteProof)
	}
	if anchor.ManagedWriteProof != proof {
		t.Fatalf("the four-slot write proof = %q, want %q", anchor.ManagedWriteProof, proof)
	}
	canonical, err := agentRunnerFrozenPolicyAnchorPayload(anchor)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(raw, canonical) {
		t.Fatal("the current-identity anchor payload must remain canonical and unchanged")
	}
	if _, err := loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, guard.ProcessIdentitySpec{}, guard.DeriveManagedIdentityToken); err != nil {
		t.Fatalf("the state-one current anchor must reverify through the four-slot path: %v", err)
	}

	unexpected := anchor
	unexpected.IdentityWriteProof = evidence.Digest("", []byte("p127-unexpected-identity-proof"))
	p127WriteAnchor(t, anchorPath, unexpected)
	_, err = loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, guard.ProcessIdentitySpec{}, guard.DeriveManagedIdentityToken)
	if !errors.Is(err, ErrInvalidConfig) || !strings.Contains(err.Error(), "while the run identity is current") {
		t.Fatalf("a current run must refuse an anchor carrying an identity proof, got %v", err)
	}

	invalid := anchor
	invalid.IdentityWriteProof = "not-a-valid-hash"
	p127WriteAnchor(t, anchorPath, invalid)
	_, err = loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, guard.ProcessIdentitySpec{}, guard.DeriveManagedIdentityToken)
	if !errors.Is(err, ErrInvalidConfig) || !strings.Contains(err.Error(), "no valid identity-domain write proof") {
		t.Fatalf("an invalid identity proof hash must refuse shape validation, got %v", err)
	}
}

// TestP127IdentityDomainRefusalFreezesNothingWindows pins finding F-1 (A5): when
// the identity-domain (:1) observation REFUSES because a mutation right is
// available, the freeze fails closed with an ErrInvalidConfig wrapping error and
// publishes neither the anchor nor the policy artifact. The adapter still
// produces its refusal digest for the error chain, but the refusal can never be
// adopted as admission evidence.
func TestP127IdentityDomainRefusalFreezesNothingWindows(t *testing.T) {
	spec := guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}
	token := p127DeriveLease(t, spec)

	probe := p127ProbeRoot(t)
	runRoot := filepath.Join(probe, "run")
	if err := os.MkdirAll(runRoot, 0o755); err != nil {
		t.Fatalf("create the run root: %v", err)
	}
	store, runID := p127RunFixture(t, runRoot)
	p127SealForManagedSubject(t, probe)
	p127SealForManagedSubject(t, runRoot)
	// Grant a mutation right on the domain AFTER the seal. The restricted identity
	// can now write the parent slot, so the real :1 identity observation must answer
	// REFUSED while still carrying the refusal digest.
	p127RunICACLS(t, runRoot, "/grant", "*S-1-1-0:(OI)(CI)W")

	// Substitute ONLY the :2 four-slot observation so this test isolates the
	// identity-domain (:1) refusal; the :1 observation below runs the real platform
	// probe against the granted ACL.
	fourSlotCalls := 0
	previous := agentRunnerObserveIdentityAwareWriteProof
	agentRunnerObserveIdentityAwareWriteProof = func(*agentRunnerPolicyDomainChain, []adapters.ManagedPolicyDomainBoundFile, guard.ProcessIdentitySpec, uintptr) (string, error) {
		fourSlotCalls++
		return assemblyManagedWriteProof, nil
	}
	t.Cleanup(func() { agentRunnerObserveIdentityAwareWriteProof = previous })

	const taskID = "task-p127"
	const stepID = "step-p127"
	body := p85PolicyBody(runID+"-chain", taskID)
	_, freezeErr := persistAgentRunnerFrozenPolicyProven(store, runRoot, runID, taskID, stepID, 1, body, "", spec, token)
	if freezeErr == nil {
		t.Fatal("an identity-domain refusal must fail the freeze")
	}
	if !errors.Is(freezeErr, ErrInvalidConfig) {
		t.Fatalf("the identity-domain refusal must wrap ErrInvalidConfig, got %v", freezeErr)
	}
	if fourSlotCalls == 0 {
		t.Fatal("the four-slot observation seam must run before the identity-domain observation")
	}
	for _, want := range []string{"identity-domain write guard", "mutation right"} {
		if !strings.Contains(freezeErr.Error(), want) {
			t.Fatalf("the refusal must name %q, got %v", want, freezeErr)
		}
	}
	// A3/A5 (P127 r1 finding 5): the refusal digest is preserved structurally on
	// the assembly error, not dropped into message text, while the anchor and the
	// policy artifact were not written.
	refusalDigest, digestFound := AgentRunnerIdentityRefusalDigest(freezeErr)
	if !digestFound || !evidence.ValidHash(refusalDigest) {
		t.Fatalf("the assembly error must preserve the identity-domain refusal digest, got %q (found=%v) err=%v", refusalDigest, digestFound, freezeErr)
	}
	for _, path := range []string{
		agentRunnerFrozenPolicyAnchorPath(runRoot, taskID, stepID, 1),
		agentRunnerFrozenPolicyPath(runRoot, taskID, stepID, 1),
	} {
		if _, statErr := os.Stat(path); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("a refused freeze must not publish %s (stat error = %v)", path, statErr)
		}
	}
}

// TestP127IdentityDomainReverifyRefusalPreservesDigestWindows pins the reverify
// half of finding 5 (A3/A5): the identity-domain refusal digest raised while
// re-verifying a frozen anchor is also extractable from the load error.
func TestP127IdentityDomainReverifyRefusalPreservesDigestWindows(t *testing.T) {
	spec := guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}
	token := p127DeriveLease(t, spec)

	probe := p127ProbeRoot(t)
	runRoot := filepath.Join(probe, "run")
	if err := os.MkdirAll(runRoot, 0o755); err != nil {
		t.Fatalf("create the run root: %v", err)
	}
	store, runID := p127RunFixture(t, runRoot)
	p127SealForManagedSubject(t, probe)
	p127SealForManagedSubject(t, runRoot)

	const taskID = "task-p127"
	const stepID = "step-p127"
	body := p85PolicyBody(runID+"-chain", taskID)
	if _, err := persistAgentRunnerFrozenPolicyProven(store, runRoot, runID, taskID, stepID, 1, body, "", spec, token); err != nil {
		t.Fatalf("freeze the policy under the restricted identity: %v", err)
	}
	anchor, _ := p127ReadAnchor(t, runRoot, taskID, stepID)
	// Substitute ONLY the four-slot :2 observation (returning the proof the anchor
	// recorded) so the reverify reaches the identity-domain (:1) observation
	// against the granted ACL.
	previous := agentRunnerObserveIdentityAwareWriteProof
	agentRunnerObserveIdentityAwareWriteProof = func(*agentRunnerPolicyDomainChain, []adapters.ManagedPolicyDomainBoundFile, guard.ProcessIdentitySpec, uintptr) (string, error) {
		return anchor.ManagedWriteProof, nil
	}
	t.Cleanup(func() { agentRunnerObserveIdentityAwareWriteProof = previous })
	p127RunICACLS(t, runRoot, "/grant", "*S-1-1-0:(OI)(CI)W")

	_, loadErr := loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, spec, guard.DeriveManagedIdentityToken)
	if !errors.Is(loadErr, ErrInvalidConfig) {
		t.Fatalf("an identity-domain reverify refusal must wrap ErrInvalidConfig, got %v", loadErr)
	}
	refusalDigest, digestFound := AgentRunnerIdentityRefusalDigest(loadErr)
	if !digestFound || !evidence.ValidHash(refusalDigest) {
		t.Fatalf("the reverify error must preserve the identity-domain refusal digest, got %q (found=%v) err=%v", refusalDigest, digestFound, loadErr)
	}
}

// TestP127ReverifyFourSlotRefusalCarriesIdentityDigestWindows pins P127 r5
// finding 5 on the real platform path (no observation seam substitution): when
// the :2 four-slot observation refuses because a mutation right exists, the
// reverify refusal still carries the structured :1 identity-domain refusal
// digest.
func TestP127ReverifyFourSlotRefusalCarriesIdentityDigestWindows(t *testing.T) {
	spec := guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}
	token := p127DeriveLease(t, spec)

	probe := p127ProbeRoot(t)
	runRoot := filepath.Join(probe, "run")
	if err := os.MkdirAll(runRoot, 0o755); err != nil {
		t.Fatalf("create the run root: %v", err)
	}
	store, runID := p127RunFixture(t, runRoot)
	p127SealForManagedSubject(t, probe)
	p127SealForManagedSubject(t, runRoot)

	const taskID = "task-p127"
	const stepID = "step-p127"
	body := p85PolicyBody(runID+"-chain", taskID)
	if _, err := persistAgentRunnerFrozenPolicyProven(store, runRoot, runID, taskID, stepID, 1, body, "", spec, token); err != nil {
		t.Fatalf("freeze the policy under the restricted identity: %v", err)
	}
	// Grant a mutation right on the parent AFTER the seal. Both the real :2
	// four-slot observation and the :1 identity-domain observation refuse.
	p127RunICACLS(t, runRoot, "/grant", "*S-1-1-0:(OI)(CI)W")

	_, loadErr := loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, spec, guard.DeriveManagedIdentityToken)
	if !errors.Is(loadErr, ErrInvalidConfig) {
		t.Fatalf("a writable domain must refuse the reverify with ErrInvalidConfig, got %v", loadErr)
	}
	if !strings.Contains(loadErr.Error(), "current frozen policy domain") {
		t.Fatalf("the refusal must come from the :2 current-domain observation, got %v", loadErr)
	}
	refusalDigest, digestFound := AgentRunnerIdentityRefusalDigest(loadErr)
	if !digestFound || !evidence.ValidHash(refusalDigest) {
		t.Fatalf("the real :2 permission refusal must still carry the :1 refusal digest, got %q (found=%v) err=%v", refusalDigest, digestFound, loadErr)
	}
}

// TestP127StrippedIdentityProofCrossIdentityReentryRefusesWindows pins finding 2
// (A2) of the P127 r1 review. The four-slot digest cannot prove an anchor was
// never wired (restricted and current can share the same user SID), so state one
// is allowed ONLY when the anchor's independent, persisted identity-wiring
// declaration positively says "current":
//
//   - a managed anchor whose identityWriteProof was stripped and which is
//     re-entered as a current run must fail closed;
//   - the same anchor re-entered as managed must refuse the missing proof;
//   - a legacy anchor with no declaration is unconfirmable and fails closed.
func TestP127StrippedIdentityProofCrossIdentityReentryRefusesWindows(t *testing.T) {
	spec := guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}
	token := p127DeriveLease(t, spec)

	probe := p127ProbeRoot(t)
	runRoot := filepath.Join(probe, "run")
	if err := os.MkdirAll(runRoot, 0o755); err != nil {
		t.Fatalf("create the run root: %v", err)
	}
	store, runID := p127RunFixture(t, runRoot)
	p127SealForManagedSubject(t, probe)
	p127SealForManagedSubject(t, runRoot)

	const taskID = "task-p127"
	const stepID = "step-p127"
	body := p85PolicyBody(runID+"-chain", taskID)
	if _, err := persistAgentRunnerFrozenPolicyProven(store, runRoot, runID, taskID, stepID, 1, body, "", spec, token); err != nil {
		t.Fatalf("freeze the policy under the restricted identity: %v", err)
	}
	anchor, anchorPath := p127ReadAnchor(t, runRoot, taskID, stepID)
	if anchor.IdentityWiring != string(guard.IdentityRestricted) {
		t.Fatalf("a managed anchor must declare its identity wiring, got %q", anchor.IdentityWiring)
	}
	if !evidence.ValidHash(anchor.IdentityWriteProof) {
		t.Fatalf("a managed-identity seal must carry a valid identity write proof, got %q", anchor.IdentityWriteProof)
	}

	// Same four-slot digest, identity proof stripped. The confirmation only
	// covers an anchor with NO IdentityWiring and only the exact anchor bytes it
	// names, so a digest naming the ORIGINAL (unstripped) anchor cannot confirm
	// the stripped one.
	originalAnchorRaw, readErr := os.ReadFile(anchorPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	originalDigest := AgentRunnerFrozenPolicyAnchorDigest(originalAnchorRaw)
	stripped := anchor
	stripped.IdentityWriteProof = ""
	p127WriteAnchor(t, anchorPath, stripped)
	_, err := loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, guard.ProcessIdentitySpec{}, guard.DeriveManagedIdentityToken)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("a managed anchor stripped of its identity proof must not pass as a current state-one anchor, got %v", err)
	}
	if !strings.Contains(err.Error(), "identity wiring") || !strings.Contains(err.Error(), "while the run identity is") || !strings.Contains(err.Error(), `"current"`) {
		t.Fatalf("the refusal must name the mismatched identity wiring against current, got %v", err)
	}
	if _, confirmedErr := loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, guard.ProcessIdentitySpec{}, guard.DeriveManagedIdentityToken, originalDigest); !errors.Is(confirmedErr, ErrInvalidConfig) {
		t.Fatalf("the legacy confirmation must not re-admit a managed declaration stripped of its proof, got %v", confirmedErr)
	}
	_, err = loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, spec, guard.DeriveManagedIdentityToken)
	if !errors.Is(err, ErrInvalidConfig) || !strings.Contains(err.Error(), "carries no identity-domain write proof") {
		t.Fatalf("the managed re-entry must refuse the stripped identity proof, got %v", err)
	}

	// Legacy anchor: no declaration at all is unconfirmable -> fail closed (state
	// three), because the run identity here is managed (the confirmation covers
	// only current state one).
	legacy := anchor
	legacy.IdentityWiring = ""
	legacy.IdentityWriteProof = ""
	p127WriteAnchor(t, anchorPath, legacy)
	_, err = loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, guard.ProcessIdentitySpec{}, guard.DeriveManagedIdentityToken)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("a legacy anchor with no identity-wiring declaration must fail closed, got %v", err)
	}
	if !strings.Contains(err.Error(), "declares no identity wiring") {
		t.Fatalf("the refusal must name the missing identity-wiring declaration, got %v", err)
	}
	// Re-confirm the managed legacy shape refuses even with the exact anchor
	// digest (the confirmation covers only the current state-one path, never a
	// managed run).
	legacyRaw, legacyReadErr := os.ReadFile(anchorPath)
	if legacyReadErr != nil {
		t.Fatal(legacyReadErr)
	}
	_, managedLegacyErr := loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, spec, guard.DeriveManagedIdentityToken, AgentRunnerFrozenPolicyAnchorDigest(legacyRaw))
	if !errors.Is(managedLegacyErr, ErrInvalidConfig) || !strings.Contains(managedLegacyErr.Error(), "declares no identity wiring") {
		t.Fatalf("a managed run must still refuse a legacy anchor without a proof even with the flag, got %v", managedLegacyErr)
	}
}

// TestP127LegacyCurrentAnchorRequiresExplicitConfirmationWindows pins CONTRACTS.md
// state one (P127 r2 finding 2, A2) on a legacy anchor frozen before the
// identity-wiring field existed: absent declaration + current identity + no
// confirmation stays fail-closed; the explicit confirmation enters the four-slot
// reverification; the flag does not cover declared anchors or non-current runs.
func TestP127LegacyCurrentAnchorRequiresExplicitConfirmationWindows(t *testing.T) {
	runRoot := t.TempDir()
	store, runID := p127RunFixture(t, runRoot)
	const taskID = "task-p127"
	const stepID = "step-p127"
	proof := assemblyManagedWriteProof
	p85StubManagedWriteProofObservation(t, proof)
	body := p85PolicyBody(runID+"-chain", taskID)
	if _, err := persistAgentRunnerFrozenPolicyProven(store, runRoot, runID, taskID, stepID, 1, body, proof, guard.ProcessIdentitySpec{}, 0); err != nil {
		t.Fatalf("freeze the current-identity policy: %v", err)
	}
	anchor, anchorPath := p127ReadAnchor(t, runRoot, taskID, stepID)

	// Legacy shape: neither declaration nor proof (pre-wiring anchor).
	legacy := anchor
	legacy.IdentityWiring = ""
	legacy.IdentityWriteProof = ""
	p127WriteAnchor(t, anchorPath, legacy)
	legacyRaw, readErr := os.ReadFile(anchorPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	legacyDigest := AgentRunnerFrozenPolicyAnchorDigest(legacyRaw)

	_, err := loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, guard.ProcessIdentitySpec{}, guard.DeriveManagedIdentityToken)
	if !errors.Is(err, ErrInvalidConfig) || !strings.Contains(err.Error(), "declares no identity wiring") {
		t.Fatalf("a legacy anchor without the explicit confirmation must fail closed as state three, got %v", err)
	}
	// A digest that names a DIFFERENT anchor (domain-separated hash of other
	// bytes) must not confirm the legacy anchor.
	otherDigest := AgentRunnerFrozenPolicyAnchorDigest([]byte(`{"runId":"run-other"}` + "\n"))
	if _, err := loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, guard.ProcessIdentitySpec{}, guard.DeriveManagedIdentityToken, otherDigest); !errors.Is(err, ErrInvalidConfig) || !strings.Contains(err.Error(), "confirmation is absent") {
		t.Fatalf("a digest naming a different anchor must not confirm the legacy anchor, got %v", err)
	}
	if _, err := loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, guard.ProcessIdentitySpec{}, guard.DeriveManagedIdentityToken, legacyDigest); err != nil {
		t.Fatalf("a legacy current anchor with its exact anchor-digest confirmation must reverify through the four-slot path, got %v", err)
	}

	// A declared anchor is not covered by the confirmation: state-two mistakes
	// still fail even when its own digest is confirmed.
	mismatch := anchor
	mismatch.IdentityWiring = string(guard.IdentityRestricted)
	p127WriteAnchor(t, anchorPath, mismatch)
	mismatchRaw, mismatchReadErr := os.ReadFile(anchorPath)
	if mismatchReadErr != nil {
		t.Fatal(mismatchReadErr)
	}
	if _, err := loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, guard.ProcessIdentitySpec{}, guard.DeriveManagedIdentityToken, AgentRunnerFrozenPolicyAnchorDigest(mismatchRaw)); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("a legacy confirmation must never cover a declared anchor with mismatched wiring, got %v", err)
	}

	// A legacy anchor with a proof is inconsistent and refuses regardless of the
	// confirmation naming its exact bytes.
	inconsistent := anchor
	inconsistent.IdentityWiring = ""
	inconsistent.IdentityWriteProof = evidence.Digest("", []byte("p127-legacy-with-proof"))
	p127WriteAnchor(t, anchorPath, inconsistent)
	inconsistentRaw, inconsistentReadErr := os.ReadFile(anchorPath)
	if inconsistentReadErr != nil {
		t.Fatal(inconsistentReadErr)
	}
	if _, err := loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, guard.ProcessIdentitySpec{}, guard.DeriveManagedIdentityToken, AgentRunnerFrozenPolicyAnchorDigest(inconsistentRaw)); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("a no-wiring anchor carrying an identity proof must refuse even with the confirmation, got %v", err)
	}
}

// TestP127LegacyAnchorConfirmationBoundToAssemblyEntryWindows pins P127 r5
// finding 3 at the assembly entry (ExecuteAgentRunnerRun): an unconfirmed legacy
// anchor is refused; a confirmation digest naming a different (pre-strip) anchor
// cannot cover a stripped anchor with the same four-slot digest; a confirmation
// naming the exact legacy anchor bytes passes the read-only freeze/reuse reverify
// without migrating or rewriting the anchor or the artifact.
func TestP127LegacyAnchorConfirmationBoundToAssemblyEntryWindows(t *testing.T) {
	fixture := newAssemblyFixture(t, assemblyKnobs{})
	runRoot := fixture.runRoot
	if err := ensureAgentRunnerEventLogMarker(runEventLogPath(runRoot)); err != nil {
		t.Fatal(err)
	}
	store, err := adapters.NewAgentRunnerReplayStoreForRun(runRoot, assemblyRunID)
	if err != nil {
		t.Fatal(err)
	}
	body := *fixture.options.PolicySnapshot
	if _, err := persistAgentRunnerFrozenPolicyProven(store, runRoot, assemblyRunID, assemblyTaskID, assemblyStepID, 1, body, fixture.options.managedWriteProof, guard.ProcessIdentitySpec{}, 0); err != nil {
		t.Fatalf("seed the frozen policy: %v", err)
	}
	anchor, anchorPath := p127ReadAnchor(t, runRoot, assemblyTaskID, assemblyStepID)
	seedAnchorRaw, err := os.ReadFile(anchorPath)
	if err != nil {
		t.Fatal(err)
	}
	seedAnchorDigest := AgentRunnerFrozenPolicyAnchorDigest(seedAnchorRaw)
	artifactPath := agentRunnerFrozenPolicyPath(runRoot, assemblyTaskID, assemblyStepID, 1)
	artifactRaw, err := os.ReadFile(artifactPath)
	if err != nil {
		t.Fatal(err)
	}

	// Strip the wiring declaration: same four-slot digest, no wiring, no proof.
	legacy := anchor
	legacy.IdentityWiring = ""
	legacy.IdentityWriteProof = ""
	p127WriteAnchor(t, anchorPath, legacy)
	legacyRaw, err := os.ReadFile(anchorPath)
	if err != nil {
		t.Fatal(err)
	}
	legacyDigest := AgentRunnerFrozenPolicyAnchorDigest(legacyRaw)
	if legacyDigest == seedAnchorDigest {
		t.Fatal("the stripped anchor bytes must differ from the pre-strip anchor bytes")
	}

	// 1. Unconfirmed: refused at the assembly entry freeze/reuse, before dispatch.
	fixture.options.ProbePermit = newTestProbePermit(t)
	fixture.options.ConfirmLegacyIdentityNotWiredAnchors = nil
	_, unconfirmedErr := ExecuteAgentRunnerRun(context.Background(), fixture.options)
	if !errors.Is(unconfirmedErr, ErrInvalidConfig) || !strings.Contains(unconfirmedErr.Error(), "declares no identity wiring") {
		t.Fatalf("an unconfirmed legacy anchor must fail closed at the assembly entry, got %v", unconfirmedErr)
	}
	if after, readErr := os.ReadFile(anchorPath); readErr != nil || !bytes.Equal(after, legacyRaw) {
		t.Fatalf("an unconfirmed assembly must not rewrite the legacy anchor (read err = %v)", readErr)
	}

	// 2. A digest naming a DIFFERENT anchor (the pre-strip bytes) must not confirm
	// the stripped anchor, even though it carries the same four-slot digest.
	fixture.options.ProbePermit = newTestProbePermit(t)
	fixture.options.ConfirmLegacyIdentityNotWiredAnchors = []string{seedAnchorDigest}
	_, differentErr := ExecuteAgentRunnerRun(context.Background(), fixture.options)
	if !errors.Is(differentErr, ErrInvalidConfig) || !strings.Contains(differentErr.Error(), "declares no identity wiring") {
		t.Fatalf("a confirmation naming a different anchor must not cover the stripped legacy anchor, got %v", differentErr)
	}
	if after, readErr := os.ReadFile(anchorPath); readErr != nil || !bytes.Equal(after, legacyRaw) {
		t.Fatalf("a refused different-anchor confirmation must not rewrite the legacy anchor (read err = %v)", readErr)
	}

	// 3. Confirmed by the exact legacy anchor digest: the read-only reverify
	// passes, then the Windows assembly stops at the dispatch durability gate.
	fixture.options.ProbePermit = newTestProbePermit(t)
	fixture.options.ConfirmLegacyIdentityNotWiredAnchors = []string{legacyDigest}
	_, confirmedErr := ExecuteAgentRunnerRun(context.Background(), fixture.options)
	if confirmedErr == nil {
		t.Fatal("the Windows unproven-durability assembly must stop after the read-only legacy reverify")
	}
	if strings.Contains(confirmedErr.Error(), "declares no identity wiring") || strings.Contains(confirmedErr.Error(), "confirmation is absent") {
		t.Fatalf("a confirmed legacy anchor must not be refused as unconfirmable, got %v", confirmedErr)
	}
	if !errors.Is(confirmedErr, adapters.ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("after the read-only legacy reverify the Windows assembly must stop at the unproven dispatch durability gate, got %v", confirmedErr)
	}
	if after, readErr := os.ReadFile(anchorPath); readErr != nil || !bytes.Equal(after, legacyRaw) {
		t.Fatalf("a confirmed legacy anchor must remain byte-identical (read err = %v)", readErr)
	}
	if after, readErr := os.ReadFile(artifactPath); readErr != nil || !bytes.Equal(after, artifactRaw) {
		t.Fatalf("a confirmed legacy artifact must remain byte-identical (read err = %v)", readErr)
	}
}

// TestP127ManagedIdentityReuseConvergenceWindows pins finding F-2.1 in the
// managed (non-current) reuse branch: a second freeze over an existing managed
// anchor converges only while the freshly observed identity-domain digest equals
// the one recorded, and an anchor whose identity proof differs or is missing is
// refused fail-closed and never silently rewritten.
func TestP127ManagedIdentityReuseConvergenceWindows(t *testing.T) {
	spec := guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}
	token := p127DeriveLease(t, spec)

	probe := p127ProbeRoot(t)
	runRoot := filepath.Join(probe, "run")
	if err := os.MkdirAll(runRoot, 0o755); err != nil {
		t.Fatalf("create the run root: %v", err)
	}
	store, runID := p127RunFixture(t, runRoot)
	p127SealForManagedSubject(t, probe)
	p127SealForManagedSubject(t, runRoot)

	const taskID = "task-p127"
	const stepID = "step-p127"
	body := p85PolicyBody(runID+"-chain", taskID)
	first, err := persistAgentRunnerFrozenPolicyProven(store, runRoot, runID, taskID, stepID, 1, body, "", spec, token)
	if err != nil {
		t.Fatalf("freeze the managed policy: %v", err)
	}
	anchor, anchorPath := p127ReadAnchor(t, runRoot, taskID, stepID)
	if !evidence.ValidHash(anchor.IdentityWriteProof) {
		t.Fatalf("a managed-identity seal must carry a valid identity write proof, got %q", anchor.IdentityWriteProof)
	}
	anchorRaw, err := os.ReadFile(anchorPath)
	if err != nil {
		t.Fatal(err)
	}
	artifactPath := agentRunnerFrozenPolicyPath(runRoot, taskID, stepID, 1)
	artifactRaw, err := os.ReadFile(artifactPath)
	if err != nil {
		t.Fatal(err)
	}

	// Same identity: the reuse branch converges and leaves both files untouched.
	reused, err := persistAgentRunnerFrozenPolicyProven(store, runRoot, runID, taskID, stepID, 1, body, "", spec, token)
	if err != nil {
		t.Fatalf("a managed reuse with a matching identity digest must converge: %v", err)
	}
	if reused.PolicyHash != first.PolicyHash {
		t.Fatalf("the converged policy hash = %q, want %q", reused.PolicyHash, first.PolicyHash)
	}
	if after, readErr := os.ReadFile(anchorPath); readErr != nil || !bytes.Equal(after, anchorRaw) {
		t.Fatalf("a convergent reuse must not rewrite the anchor (read err = %v)", readErr)
	}
	if after, readErr := os.ReadFile(artifactPath); readErr != nil || !bytes.Equal(after, artifactRaw) {
		t.Fatalf("a convergent reuse must not rewrite the artifact (read err = %v)", readErr)
	}

	// Differing identity digest on disk: fail-closed, never silently rewritten.
	divergent := anchor
	divergent.IdentityWriteProof = evidence.Digest("", []byte("p127-divergent-identity-proof"))
	p127WriteAnchor(t, anchorPath, divergent)
	divergentRaw, err := os.ReadFile(anchorPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = persistAgentRunnerFrozenPolicyProven(store, runRoot, runID, taskID, stepID, 1, body, "", spec, token)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("a differing identity digest on disk must refuse the reuse, got %v", err)
	}
	if !strings.Contains(err.Error(), "an assembly anchor is never rewritten") {
		t.Fatalf("the refusal must be the anchor byte comparison, got %v", err)
	}
	if after, readErr := os.ReadFile(anchorPath); readErr != nil || !bytes.Equal(after, divergentRaw) {
		t.Fatalf("a refused reuse must not rewrite the divergent anchor (read err = %v)", readErr)
	}
	if after, readErr := os.ReadFile(artifactPath); readErr != nil || !bytes.Equal(after, artifactRaw) {
		t.Fatalf("a refused reuse must not rewrite the artifact (read err = %v)", readErr)
	}

	// Missing identity digest on disk: fail-closed, never silently rewritten.
	missing := anchor
	missing.IdentityWriteProof = ""
	p127WriteAnchor(t, anchorPath, missing)
	missingRaw, err := os.ReadFile(anchorPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = persistAgentRunnerFrozenPolicyProven(store, runRoot, runID, taskID, stepID, 1, body, "", spec, token)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("a missing identity digest on disk must refuse the reuse, got %v", err)
	}
	if !strings.Contains(err.Error(), "carries no identity-domain write proof") {
		t.Fatalf("the refusal must name the missing identity-domain proof, got %v", err)
	}
	if after, readErr := os.ReadFile(anchorPath); readErr != nil || !bytes.Equal(after, missingRaw) {
		t.Fatalf("a refused reuse must not rewrite the anchor with a missing identity proof (read err = %v)", readErr)
	}
}

// p127ReorderedAnchorJSON re-encodes one decoded anchor with the same values in a
// different key order, so the document stays strict-decodable but is no longer
// the canonical payload.
func p127ReorderedAnchorJSON(t *testing.T, raw []byte) []byte {
	t.Helper()
	var anchor agentRunnerFrozenPolicyAnchor
	if err := evidence.DecodeStrictJSON(raw, &anchor); err != nil {
		t.Fatalf("decode the frozen policy anchor: %v", err)
	}
	reordered := struct {
		ManagedWriteProof      string `json:"managedWriteProof"`
		ManagedWriteProofShape string `json:"managedWriteProofShape"`
		ArtifactFileDigest     string `json:"artifactFileDigest"`
		PolicyHash             string `json:"policyHash"`
		Attempt                int    `json:"attempt"`
		StepID                 string `json:"stepId"`
		TaskID                 string `json:"taskId"`
		RunID                  string `json:"runId"`
		IdentityWriteProof     string `json:"identityWriteProof,omitempty"`
		IdentityWiring         string `json:"identityWiring,omitempty"`
	}{
		ManagedWriteProof:      anchor.ManagedWriteProof,
		ManagedWriteProofShape: anchor.ManagedWriteProofShape,
		ArtifactFileDigest:     anchor.ArtifactFileDigest,
		PolicyHash:             anchor.PolicyHash,
		Attempt:                anchor.Attempt,
		StepID:                 anchor.StepID,
		TaskID:                 anchor.TaskID,
		RunID:                  anchor.RunID,
		IdentityWriteProof:     anchor.IdentityWriteProof,
		IdentityWiring:         anchor.IdentityWiring,
	}
	encoded, err := json.Marshal(reordered)
	if err != nil {
		t.Fatal(err)
	}
	return append(encoded, '\n')
}

// TestP127AnchorCanonicalFormEnforcedWindows pins R2-2: the load path requires the
// raw anchor bytes to equal the canonical payload. An explicit empty
// identityWriteProof field or reordered keys decode to the same structure but are
// refused fail-closed, while the canonical anchor still loads.
func TestP127AnchorCanonicalFormEnforcedWindows(t *testing.T) {
	runRoot := t.TempDir()
	store, runID := p127RunFixture(t, runRoot)
	const taskID = "task-p127"
	const stepID = "step-p127"
	proof := assemblyManagedWriteProof
	p85StubManagedWriteProofObservation(t, proof)
	body := p85PolicyBody(runID+"-chain", taskID)
	if _, err := persistAgentRunnerFrozenPolicyProven(store, runRoot, runID, taskID, stepID, 1, body, proof, guard.ProcessIdentitySpec{}, 0); err != nil {
		t.Fatalf("freeze the current-identity policy: %v", err)
	}
	_, anchorPath := p127ReadAnchor(t, runRoot, taskID, stepID)
	canonical, err := os.ReadFile(anchorPath)
	if err != nil {
		t.Fatal(err)
	}
	trimmed := bytes.TrimSuffix(canonical, []byte("\n"))
	if !bytes.HasSuffix(trimmed, []byte("}")) {
		t.Fatalf("the canonical anchor must end with a JSON object: %s", canonical)
	}

	explicitEmpty := append(append([]byte(nil), trimmed[:len(trimmed)-1]...), []byte(`,"identityWriteProof":""}`+"\n")...)
	if err := os.WriteFile(anchorPath, explicitEmpty, 0o600); err != nil {
		t.Fatal(err)
	}
	_, loadErr := loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, guard.ProcessIdentitySpec{}, guard.DeriveManagedIdentityToken)
	if !errors.Is(loadErr, ErrInvalidConfig) {
		t.Fatalf("an explicit empty identityWriteProof anchor must wrap ErrInvalidConfig, got %v", loadErr)
	}
	if !strings.Contains(loadErr.Error(), "canonical form") {
		t.Fatalf("the refusal must name the non-canonical anchor, got %v", loadErr)
	}

	reordered := p127ReorderedAnchorJSON(t, canonical)
	if err := os.WriteFile(anchorPath, reordered, 0o600); err != nil {
		t.Fatal(err)
	}
	_, loadErr = loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, guard.ProcessIdentitySpec{}, guard.DeriveManagedIdentityToken)
	if !errors.Is(loadErr, ErrInvalidConfig) || !strings.Contains(loadErr.Error(), "canonical form") {
		t.Fatalf("a reordered anchor must be refused as non-canonical, got %v", loadErr)
	}

	if err := os.WriteFile(anchorPath, canonical, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, loadErr := loadAgentRunnerFrozenPolicy(store, runRoot, runID, taskID, stepID, 1, guard.ProcessIdentitySpec{}, guard.DeriveManagedIdentityToken); loadErr != nil {
		t.Fatalf("the canonical anchor must still load, got %v", loadErr)
	}
}
