//go:build windows

package adapters

// P133 S2-BYOK-ACL-ADMISSION: minimal exported wrapper around the P127 A4 local
// account proof so the console admission-state validator can prove a subject SID
// names a local SAM account without re-implementing the machine-SID and domain
// checks. The original implementation (managedPolicyRequireLocalAccountSID in
// agent_runner_policy_write_guard_windows.go) is reused verbatim and unchanged.
//
// RequireLocalManagedAgentAccountSID proves sidText names a LOCAL account: the
// SID's account-domain prefix equals the local SAM domain SID (refused outright
// on a domain controller), the SID resolves on the local machine to a
// SidTypeUser account in the local account domain, and the domain-qualified
// account name resolves back to the same SID. An AD domain account sharing the
// S-1-5-21 prefix or an unresolvable synthetic SID is refused.
func RequireLocalManagedAgentAccountSID(sidText string) error {
	return managedPolicyRequireLocalAccountSID(sidText)
}
