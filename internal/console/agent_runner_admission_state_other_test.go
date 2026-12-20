//go:build !windows

package console

import (
	"testing"

	"github.com/larsonzh/prfrail/internal/guard"
)

// isolateAgentRunnerAdmissionStateForTest is the non-Windows no-op half: the
// non-Windows admission state half never reads a file, so there is nothing to
// isolate.
func isolateAgentRunnerAdmissionStateForTest(t *testing.T) {
	t.Helper()
}

// TestAgentRunnerAdmissionStateNonWindowsIsFailClosed pins that the non-Windows
// half is structurally false for every platform string.
func TestAgentRunnerAdmissionStateNonWindowsIsFailClosed(t *testing.T) {
	spec := guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: p133TestSubjectAcct}
	if agentRunnerAdmissionStateAuthorizes(spec) {
		t.Fatal("the non-Windows admission state half must be structurally false")
	}
	for _, platform := range []string{"windows", "linux", "darwin", "freebsd"} {
		if agentRunnerManagedProvisioningAdmissionInEffect(platform, spec) {
			t.Fatalf("%s must never report admission in effect on a non-Windows build", platform)
		}
	}
}
