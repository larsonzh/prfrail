//go:build windows

package adapters

// P116 S2-ACL-PROVISION: the guard-verification leg of the ACL provisioning
// rehearsal (stop-1 ruling item c, path c2).
//
// The provisioning scripts alone can only prove that the DACL text they wrote reads
// back as expected. This test proves the KERNEL verdict: it runs the real apply and
// revert entry points against a disposable probe tree, takes a real batch-logon token
// for a temporary dedicated account, and asks the identity-aware observation whether
// that account can obtain any mutation right. The expected answers are
//
//   - ACCEPT (nil error, well-formed digest) when the provisioning is intact, and
//   - REFUSED (ErrManagedAgentPolicyWriteProof, non-empty digest, slot diagnosis)
//     when one right is granted or one deny ACE is removed.
//
// This is also the R1 resolution the stop-1 ruling asks for: the owner-implicit /
// explicit-deny kernel semantics are settled by a real token, not by reading DACLs.
//
// The test never creates a credential on a command line: the password lives only in
// the NetUserAdd USER_INFO_1 field (identityTestCreateLocalAccount) and is handed to
// LogonUserW in-process. The scripts receive the ACCOUNT NAME only. A non-elevated
// session SKIPS with a classified reason; it never reports green.

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"

	"github.com/larsonzh/prfrail/internal/evidence"
	"github.com/larsonzh/prfrail/internal/guard"
)

const (
	skipReasonP116Elevation = "the operator token is not an elevated local administrator, so the ACL provisioning rehearsal cannot run"
	skipReasonP116Scripts   = "the P116 ACL provisioning scripts are not present in this tree"
)

type p116Action struct {
	Role   string `json:"role"`
	Action string `json:"action"`
}

type p116ApplyResult struct {
	Ok      bool         `json:"ok"`
	Actions []p116Action `json:"actions"`
	Error   string       `json:"error"`
}

type p116RevertResult struct {
	Ok           bool     `json:"ok"`
	DiffLines    []string `json:"diffLines"`
	FailureLines []string `json:"failureLines"`
	Error        string   `json:"error"`
}

// p116ScriptDir resolves tools/agent-probe/s2-acl from the package directory.
func p116ScriptDir(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve the repository root: %v", err)
	}
	directory := filepath.Join(root, "tools", "agent-probe", "s2-acl")
	if _, statErr := os.Stat(filepath.Join(directory, "apply-policy-acl.ps1")); statErr != nil {
		t.Skipf("%s: %v", skipReasonP116Scripts, statErr)
	}
	return directory
}

// p116RunScript runs one provisioning entry point in a child PowerShell and returns
// its exit code plus combined output.
func p116RunScript(t *testing.T, script string, arguments ...string) (int, string) {
	t.Helper()
	command := append([]string{"-NoProfile", "-ExecutionPolicy", "Bypass", "-File", script}, arguments...)
	output, err := exec.Command("powershell.exe", command...).CombinedOutput()
	if err == nil {
		return 0, string(output)
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode(), string(output)
	}
	t.Fatalf("run %s: %v (%s)", filepath.Base(script), err, string(output))
	return -1, ""
}

func p116ReadJSON(t *testing.T, path string, target any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if err := json.Unmarshal(raw, target); err != nil {
		t.Fatalf("decode %s: %v (%s)", path, err, raw)
	}
}

// p116RunAs impersonates one token on a dedicated, locked OS thread, runs fn and
// always reverts. A failed revert leaves the thread LOCKED (G-2): the polluted
// thread is terminated by the runtime instead of returning to the pool. The
// impersonation LEVEL is checked (G-7) before anything runs.
func p116RunAs(t *testing.T, token syscall.Token, fn func() []string) {
	t.Helper()
	results := make(chan []string, 1)
	go func() {
		runtime.LockOSThread()
		if err := managedPolicyImpersonateFn(token); err != nil {
			runtime.UnlockOSThread()
			results <- []string{"impersonate the dedicated token: " + err.Error()}
			return
		}
		if err := managedPolicyImpersonationLevelFn(); err != nil {
			if revertErr := managedPolicyRevertToSelfFn(); revertErr != nil {
				// Both the level check and the revert failed: the thread still carries
				// the impersonated identity, so it must stay locked (G-2).
				results <- []string{"the impersonation level is not SecurityImpersonation: " + err.Error() + "; revert failed: " + revertErr.Error()}
				return
			}
			runtime.UnlockOSThread()
			results <- []string{"the impersonation level is not SecurityImpersonation: " + err.Error()}
			return
		}
		failed := fn()
		if err := managedPolicyRevertToSelfFn(); err != nil {
			results <- append(failed, "revert the dedicated impersonation: "+err.Error())
			return
		}
		runtime.UnlockOSThread()
		results <- failed
	}()
	for _, message := range <-results {
		t.Errorf("%s", message)
	}
}

// TestP116AclRehearsalWindows drives apply -> ACCEPT -> REFUSED -> revert and pins
// both the provisioning discipline and the guard verdict.
func TestP116AclRehearsalWindows(t *testing.T) {
	if !identityTestHasElevatedAdmin(t) {
		t.Skipf("%s: %s", skipReasonP116Elevation, skipReasonDedicatedAccount)
	}
	if !identityTestLSAAvailable(t) {
		t.Skipf("%s: the LSA policy cannot be opened", skipReasonDedicatedBatchLogon)
	}
	scriptDir := p116ScriptDir(t)

	account := "pfrail_t_" + identityTestRandomHex(t, 5)
	password := identityTestRandomPassword(t)
	identityTestCreateLocalAccount(t, account, password)
	accountSID := identityTestAccountSIDText(t, account)
	identityTestGrantBatchLogon(t, accountSID)

	// The probe tree lives directly under the volume root: that is the chain the
	// production-shaped subjects can traverse (identityTestProbeRoot).
	root := identityTestProbeRoot(t)
	runRoot := filepath.Join(root, "run-root")
	policyDirectory := filepath.Join(runRoot, "agent-runner-policy")
	workspace := filepath.Join(runRoot, "workspace")
	if err := os.MkdirAll(policyDirectory, 0o755); err != nil {
		t.Fatalf("create the policy directory: %v", err)
	}
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		t.Fatalf("create the run-workspace: %v", err)
	}
	artifactPath := filepath.Join(policyDirectory, "t.s.1.policy.json")
	anchorPath := filepath.Join(policyDirectory, "t.s.1.anchor.json")
	if err := os.WriteFile(artifactPath, []byte(`{"policy":"rehearsal"}`), 0o600); err != nil {
		t.Fatalf("write the artifact: %v", err)
	}
	if err := os.WriteFile(anchorPath, []byte(`{"anchor":"rehearsal"}`), 0o600); err != nil {
		t.Fatalf("write the anchor: %v", err)
	}
	baseDir := filepath.Join(root, "state")
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		t.Fatalf("create the state directory: %v", err)
	}

	// Seal the probe tree for the dedicated identity BEFORE the baseline is taken:
	// the volume root grants Authenticated Users a create right, so an unsealed tree
	// would let the account write without any provisioning and the ACCEPT leg would
	// prove nothing. Sealing three levels also removes the DELETE a grandparent's
	// FILE_DELETE_CHILD would otherwise grant. The helper restores the ACL at cleanup
	// (LIFO, before the probe tree itself is removed).
	operatorSID, err := installSourceCurrentUserSIDText()
	if err != nil {
		t.Fatalf("read the operator SID: %v", err)
	}
	identityTestSealDirectoryForDedicatedSubject(t, root, operatorSID)
	identityTestSealDirectoryForDedicatedSubject(t, runRoot, operatorSID)
	identityTestSealDirectoryForDedicatedSubject(t, policyDirectory, operatorSID)

	// 0) the paired orchestration (apply -> verify -> revert -> zero-diff -> apply ->
	// verify -> revert plus residue) on its own disposable tree under the repository
	// tmp/ root, with the same temporary account. This exercises the entry points the
	// operator will run, before the guard legs reuse them on the probe tree.
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve the repository root: %v", err)
	}
	rehearsalDir := filepath.Join(repoRoot, "tmp", "P116-S2-ACL-PROVISION", "rehearsal-guard")
	code, output := p116RunScript(t, filepath.Join(scriptDir, "Invoke-P116AclRehearsal.ps1"), "-AccountName", account, "-RehearsalDir", rehearsalDir)
	if code != 0 {
		t.Fatalf("the paired rehearsal must pass, exit %d: %s", code, output)
	}
	var rehearsal struct {
		Ok    bool   `json:"ok"`
		Error string `json:"error"`
	}
	p116ReadJSON(t, filepath.Join(rehearsalDir, "summary.json"), &rehearsal)
	if !rehearsal.Ok {
		t.Fatalf("the paired rehearsal reported failure: %s", rehearsal.Error)
	}

	applyScript := filepath.Join(scriptDir, "apply-policy-acl.ps1")
	revertScript := filepath.Join(scriptDir, "revert-policy-acl.ps1")
	arguments := []string{"-RunRoot", runRoot, "-AccountName", account, "-BaseDir", baseDir}

	// 1) apply.
	code, output = p116RunScript(t, applyScript, arguments...)
	if code != 0 {
		t.Fatalf("apply must succeed, exit %d: %s", code, output)
	}
	var applied p116ApplyResult
	p116ReadJSON(t, filepath.Join(baseDir, "apply-result.json"), &applied)
	if !applied.Ok {
		t.Fatalf("apply reported failure: %s", applied.Error)
	}
	// 2) apply again: idempotent by construction (target DACL equals current).
	code, output = p116RunScript(t, applyScript, arguments...)
	if code != 0 {
		t.Fatalf("the second apply must succeed, exit %d: %s", code, output)
	}
	var replayed p116ApplyResult
	p116ReadJSON(t, filepath.Join(baseDir, "apply-result.json"), &replayed)
	for _, action := range replayed.Actions {
		if action.Action != "unchanged" {
			t.Fatalf("the second apply must be a no-op, %s slot was %s", action.Role, action.Action)
		}
	}

	// 3) observation as the real dedicated identity: ACCEPT.
	policy, policyID, parent, parentID := identityTestBoundDomain(t, policyDirectory)
	artifact, err := evidence.OpenBoundDirFile(policy, filepath.Base(artifactPath), 1<<20)
	if err != nil {
		t.Fatalf("open the artifact through the bound directory: %v", err)
	}
	t.Cleanup(func() { _ = artifact.Close() })
	anchor, err := evidence.OpenBoundDirFile(policy, filepath.Base(anchorPath), 1<<20)
	if err != nil {
		t.Fatalf("open the anchor through the bound directory: %v", err)
	}
	t.Cleanup(func() { _ = anchor.Close() })
	files := []ManagedPolicyDomainBoundFile{
		{Path: artifactPath, Role: managedPolicyDomainArtifactRole, Bound: artifact},
		{Path: anchorPath, Role: managedPolicyDomainAnchorRole, Bound: anchor},
	}
	spec := guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: account}
	token := identityTestBatchLogonToken(t, account, password)
	t.Cleanup(func() { _ = token.Close() })

	digest, proofErr := VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(policy, policyID, parent, parentID, files, spec, syscall.Handle(token))
	if proofErr != nil {
		t.Fatalf("the provisioned domain must be accepted for the dedicated subject, got %v", proofErr)
	}
	if !evidence.ValidHash(digest) {
		t.Fatalf("an accepted observation must carry a hash digest, got %q", digest)
	}

	// 3b) the measured tool property, not a deny-precedence claim: `icacls /grant`
	// against an object that already carries an explicit deny for the SAME SID does
	// not merely add an allow ACE - it REWRITES the deny ACE and subtracts every right
	// the grant confers. Measured on this host (diag-acl-dump.txt, P117 2026-12-09):
	//   policy directory 0x000D0146 -> 0x000C0040
	//   artifact / anchor 0x000D0116 -> 0x000C0000
	// so the deny keeps only WRITE_DAC / WRITE_OWNER (plus FILE_DELETE_CHILD on the
	// directory) and the managed identity could really write content. The enforcement
	// point is therefore the frozen observation, which must fail closed here: this is
	// the P116 section 6.3 injection-1 intent (REFUSED + digest + slot diagnosis).
	identityTestRunICACLS(t, runRoot, "/grant", "*"+accountSID+":(OI)(CI)M")
	identityTestRunICACLS(t, policyDirectory, "/grant", "*"+accountSID+":(OI)(CI)M")
	identityTestRunICACLS(t, artifactPath, "/grant", "*"+accountSID+":M")
	identityTestRunICACLS(t, anchorPath, "/grant", "*"+accountSID+":M")
	grantDigest, grantErr := VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(policy, policyID, parent, parentID, files, spec, syscall.Handle(token))
	if !errors.Is(grantErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("a grant that rewrites the deny must be refused by the observation, got %v", grantErr)
	}
	if !evidence.ValidHash(grantDigest) {
		t.Fatalf("a refusal must still carry a valid observation digest, got %q", grantDigest)
	}
	identityTestRequireMutationRefusal(t, grantErr, "policy directory")
	identityTestRequireMutationRefusal(t, grantErr, "artifact")
	identityTestRequireMutationRefusal(t, grantErr, "anchor")

	// 3c) reachability for the slots the rewrite did NOT weaken: the workspace stays
	// writable and the run root stays blocked (its object-only deny keeps its full
	// mask). The three rewritten slots are covered by 3b's refusal instead of a
	// positive write probe: after the rewrite their deny keeps only WRITE_DAC /
	// WRITE_OWNER, so a write probe there would demonstrate the merge, not the guard,
	// and the guard's enforcement point is the frozen observation.
	p116RunAs(t, token, func() []string {
		var failed []string
		cases := []struct {
			path    string
			wantErr bool
		}{
			{filepath.Join(workspace, "probe.txt"), false},
			{filepath.Join(runRoot, "probe.txt"), true},
		}
		for _, one := range cases {
			err := os.WriteFile(one.path, []byte("p116-probe"), 0o600)
			if one.wantErr {
				if err == nil {
					failed = append(failed, "the dedicated identity must not be able to write "+one.path)
				} else if !os.IsPermission(err) {
					failed = append(failed, "the refusal of "+one.path+" must be a permission error, got "+err.Error())
				}
				continue
			}
			if err != nil {
				failed = append(failed, "the dedicated identity must be able to write "+one.path+": "+err.Error())
			}
		}
		return failed
	})

	// 4) error injection 1: remove the deny on the policy directory while the write
	// grants from 3b stay in place. If the deny is the blocker, the verdict flips.
	identityTestRunICACLS(t, policyDirectory, "/remove:d", "*"+accountSID)
	refusedDigest, refusedErr := VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(policy, policyID, parent, parentID, files, spec, syscall.Handle(token))
	if !errors.Is(refusedErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("a policy-directory write grant must be refused, got %v", refusedErr)
	}
	if refusedDigest == "" {
		t.Fatal("a refusal must still carry the observation digest")
	}
	identityTestRequireMutationRefusal(t, refusedErr, "policy directory")

	// 5) back to the baseline, then error injection 2: break the artifact's
	// inheritance, remove its deny and grant Modify. Removing only the explicit deny
	// would leave the inherited deny from the policy directory in place.
	code, output = p116RunScript(t, revertScript, arguments...)
	if code != 0 {
		t.Fatalf("revert must restore the baseline, exit %d: %s", code, output)
	}
	code, output = p116RunScript(t, applyScript, arguments...)
	if code != 0 {
		t.Fatalf("re-apply after the first revert must succeed, exit %d: %s", code, output)
	}
	identityTestRunICACLS(t, artifactPath, "/inheritance:r", "/remove:d", "*"+accountSID, "/grant", "*"+accountSID+":M")
	refusedDigest, refusedErr = VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(policy, policyID, parent, parentID, files, spec, syscall.Handle(token))
	if !errors.Is(refusedErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("a writable artifact must be refused, got %v", refusedErr)
	}
	if refusedDigest == "" {
		t.Fatal("a refusal must still carry the observation digest")
	}
	identityTestRequireMutationRefusal(t, refusedErr, "artifact")

	// 5b) error injection 3: the same single variable on the parent-directory slot.
	// Start from a fresh applied state (the artifact is denied again), then remove only
	// the run-root deny and add a competing Modify grant: the refusal must move to the
	// parent slot alone.
	code, output = p116RunScript(t, revertScript, arguments...)
	if code != 0 {
		t.Fatalf("revert before the parent-slot injection must succeed, exit %d: %s", code, output)
	}
	code, output = p116RunScript(t, applyScript, arguments...)
	if code != 0 {
		t.Fatalf("re-apply before the parent-slot injection must succeed, exit %d: %s", code, output)
	}
	identityTestRunICACLS(t, runRoot, "/remove:d", "*"+accountSID)
	identityTestRunICACLS(t, runRoot, "/grant", "*"+accountSID+":(OI)(CI)M")
	refusedDigest, refusedErr = VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(policy, policyID, parent, parentID, files, spec, syscall.Handle(token))
	if !errors.Is(refusedErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("a writable run root must be refused, got %v", refusedErr)
	}
	if refusedDigest == "" {
		t.Fatal("a refusal must still carry the observation digest")
	}
	identityTestRequireMutationRefusal(t, refusedErr, "parent directory")

	// 6) final revert: zero difference against the baseline, no failure line.
	code, output = p116RunScript(t, revertScript, arguments...)
	if code != 0 {
		t.Fatalf("the final revert must succeed, exit %d: %s", code, output)
	}
	var reverted p116RevertResult
	p116ReadJSON(t, filepath.Join(baseDir, "revert-result.json"), &reverted)
	if !reverted.Ok || len(reverted.FailureLines) != 0 {
		t.Fatalf("the final revert must report zero difference, ok=%t failureLines=%v error=%s", reverted.Ok, reverted.FailureLines, reverted.Error)
	}
	if len(reverted.DiffLines) != 0 {
		t.Fatalf("the final revert must produce no diff line, got %v", reverted.DiffLines)
	}
}
