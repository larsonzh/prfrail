//go:build !windows

package console

import "github.com/larsonzh/prfrail/internal/guard"

// agentRunnerAdmissionStateAuthorizes is the fail-closed non-Windows half: the
// admission state file is a Windows machine artifact, so no other platform reads
// or accepts it and the answer is structurally false.
func agentRunnerAdmissionStateAuthorizes(_ guard.ProcessIdentitySpec) bool {
	return false
}
