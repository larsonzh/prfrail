//go:build windows && !c6slot

package console

import (
	"errors"
	"strings"
	"testing"

	"github.com/larsonzh/prfrail/internal/guard"
)

// TestAgentRunnerIdentitySelectionRootAwareDefaultWindowsStaysFailClosed pins
// that the default Windows build (!c6slot) keeps the root-aware production gate
// fail-closed: prerequisite two can be true with a valid admission state, but
// prerequisite three stays false and the gate refuses with the identifiable
// sentinel naming prerequisite three. P134 fix round 7 (MEDIUM): this file is
// compiled only for windows && !c6slot and explicitly asserts unproven; it never
// skips based on the tested resolver result.
func TestAgentRunnerIdentitySelectionRootAwareDefaultWindowsStaysFailClosed(t *testing.T) {

	statePath := p133WriteAdmissionStateFixture(t, p133ValidAdmissionState())
	accounts := map[string]string{p133TestSubjectAcct: p133TestSubjectSID}
	p133InstallAdmissionStateSeams(t, statePath, p133TestOperatorSID, accounts)
	spec := guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: p133TestSubjectAcct}

	root := t.TempDir()
	prerequisites := agentRunnerIdentitySelectionPrerequisitesForRoot("windows", spec, root)
	if !prerequisites.identityAwareObservationWired || !prerequisites.managedProvisioningAdmission {
		t.Fatalf("prerequisites one and two must hold with a valid admission state, got %+v", prerequisites)
	}
	if prerequisites.publicationDurabilityProven {
		t.Fatalf("default Windows build must keep prerequisite three false, got %+v", prerequisites)
	}
	err := agentRunnerValidateIdentitySelectionForRoot(spec, "windows", root)
	if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
		t.Fatalf("default Windows build must keep the non-current selection refused, got %v", err)
	}
	if !strings.Contains(err.Error(), "(platform x premise) publication durability not proven") {
		t.Fatalf("the refusal must name prerequisite three, got %v", err)
	}
}
