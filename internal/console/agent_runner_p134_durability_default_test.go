//go:build !windows || !c6slot

package console

import (
	"errors"
	"testing"
)

// TestAgentRunnerIdentitySelectionRootAwareStaysUnprovenDefault pins that the
// default build (not windows && c6slot) never makes the root-aware prerequisite
// three true, regardless of platform or run root, so the production gate keeps
// its fail-closed default behaviour. P134 fix round 7 (MEDIUM): this file is
// compiled only when the c6slot evidence entry is absent and explicitly asserts
// unproven; it never skips based on the tested resolver result.
func TestAgentRunnerIdentitySelectionRootAwareStaysUnprovenDefault(t *testing.T) {

	spec := p127NonCurrentIdentitySpec()
	for _, platform := range []string{"windows", "linux", "darwin"} {
		prerequisites := agentRunnerIdentitySelectionPrerequisitesForRoot(platform, spec, t.TempDir())
		if prerequisites.publicationDurabilityProven {
			t.Fatalf("%s: default build must keep prerequisite three false, got %+v", platform, prerequisites)
		}
	}
	if err := agentRunnerValidateIdentitySelectionForRoot(spec, "linux", t.TempDir()); !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
		t.Fatalf("default build must keep the non-current selection refused on linux, got %v", err)
	}
}
