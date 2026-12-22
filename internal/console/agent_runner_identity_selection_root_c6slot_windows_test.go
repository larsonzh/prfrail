//go:build windows && c6slot

package console

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/larsonzh/prfrail/internal/guard"
)

// TestAgentRunnerIdentitySelectionRootAwarePrerequisitesC6SlotWindows pins the
// root-aware prerequisite three on the windows && c6slot evidence build: the
// resolver reports proven, and the target volume of a real existing directory on
// the current local fixed NTFS volume verifies side-effect-free; an empty,
// relative or missing-volume root stays false (fail-closed).
func TestAgentRunnerIdentitySelectionRootAwarePrerequisitesC6SlotWindows(t *testing.T) {
	isolateAgentRunnerAdmissionStateForTest(t)
	spec := p127NonCurrentIdentitySpec()

	root := t.TempDir()
	prerequisites := agentRunnerIdentitySelectionPrerequisitesForRoot("windows", spec, root)
	if !prerequisites.identityAwareObservationWired {
		t.Fatalf("Windows prerequisite one must be true, got %+v", prerequisites)
	}
	if !prerequisites.publicationDurabilityProven {
		t.Fatalf("prerequisite three must be true for an existing directory on the current fixed NTFS volume, got %+v", prerequisites)
	}

	invalidRoots := []string{"", "relative-root"}
	for _, letter := range []string{"Z:", "Y:", "X:", "W:", "V:"} {
		candidate := letter + `\`
		if _, err := os.Stat(candidate); err != nil {
			invalidRoots = append(invalidRoots, candidate+`p134-missing-root`)
			break
		}
	}
	for _, invalidRoot := range invalidRoots {
		got := agentRunnerIdentitySelectionPrerequisitesForRoot("windows", spec, invalidRoot)
		if got.publicationDurabilityProven {
			t.Fatalf("prerequisite three must be false for invalid root %q, got %+v", invalidRoot, got)
		}
	}
}

// TestAgentRunnerIdentitySelectionRootAwareGateVolumeMismatchC6SlotWindows is
// the counterexample for "prerequisite two true but the target volume does not
// satisfy premise P": with a valid admission state prerequisite two is true, but
// an invalid run root keeps prerequisite three false, so the C1 gate refuses a
// non-current selection and names prerequisite three only. A real existing
// directory on the current fixed NTFS volume is the positive control.
func TestAgentRunnerIdentitySelectionRootAwareGateVolumeMismatchC6SlotWindows(t *testing.T) {
	statePath := p133WriteAdmissionStateFixture(t, p133ValidAdmissionState())
	accounts := map[string]string{p133TestSubjectAcct: p133TestSubjectSID}
	p133InstallAdmissionStateSeams(t, statePath, p133TestOperatorSID, accounts)
	spec := guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: p133TestSubjectAcct}

	goodRoot := t.TempDir()
	prerequisites := agentRunnerIdentitySelectionPrerequisitesForRoot("windows", spec, goodRoot)
	if !prerequisites.identityAwareObservationWired || !prerequisites.managedProvisioningAdmission || !prerequisites.publicationDurabilityProven {
		t.Fatalf("all three root-aware prerequisites must hold on the current fixed NTFS volume, got %+v", prerequisites)
	}
	if err := agentRunnerValidateIdentitySelectionForRoot(spec, "windows", goodRoot); err != nil {
		t.Fatalf("the C1 gate must open with all three root-aware prerequisites true, got %v", err)
	}

	invalidRoots := []string{"", "relative-root"}
	for _, letter := range []string{"Z:", "Y:", "X:", "W:", "V:"} {
		candidate := letter + `\`
		if _, err := os.Stat(candidate); err != nil {
			invalidRoots = append(invalidRoots, candidate+`p134-missing-root`)
			break
		}
	}
	for _, invalidRoot := range invalidRoots {
		got := agentRunnerIdentitySelectionPrerequisitesForRoot("windows", spec, invalidRoot)
		if !got.identityAwareObservationWired || !got.managedProvisioningAdmission {
			t.Fatalf("prerequisites one and two must stay true for invalid root %q, got %+v", invalidRoot, got)
		}
		if got.publicationDurabilityProven {
			t.Fatalf("prerequisite three must be false for invalid root %q, got %+v", invalidRoot, got)
		}
		err := agentRunnerValidateIdentitySelectionForRoot(spec, "windows", invalidRoot)
		if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
			t.Fatalf("invalid root %q must keep the non-current selection refused, got %v", invalidRoot, err)
		}
		message := err.Error()
		if !strings.Contains(message, "(platform x premise) publication durability not proven") {
			t.Fatalf("the refusal for invalid root %q must name prerequisite three, got %v", invalidRoot, err)
		}
		if strings.Contains(message, "managed-identity ACL provisioning admission not proven") {
			t.Fatalf("the refusal for invalid root %q must not name prerequisite two, got %v", invalidRoot, err)
		}
		if !strings.Contains(message, "no run state was created") {
			t.Fatalf("the refusal for invalid root %q must keep the no-run-state sentence, got %v", invalidRoot, err)
		}
	}
}
