//go:build windows

package adapters

// S2 managed-identity tests of the frozen-policy write-domain observation.
//
// The subject seam (managedPolicyProbeToken) is driven here with tokens the test
// builds itself:
//
//   - B1: a restricted token derived from the operator's own primary token, so the
//     kernel answers the per-right access checks for the managed identity;
//   - A1: a real second account's batch-logon token, created only when the host
//     offers the privileges a local account needs (the test SKIPS otherwise, with
//     one of the constants below, so a report can classify the skip).
//
// Both token tests assert the same invariant: the verdict follows the SUBJECT, and
// any failure to establish the subject REFUSES instead of falling back to the
// process identity. A third test pins that refusal directly with an unusable
// subject handle.

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/larsonzh/prfrail/internal/evidence"
	"github.com/larsonzh/prfrail/internal/guard"
)

// Skip reasons are constants so a report can classify them mechanically.
const (
	skipReasonProbeTokenUnavailable      = "the restricted probe token cannot be created from the operator token"
	skipReasonProbeToolingUnavailable    = "icacls is unavailable, so the probe ACL cannot be built"
	skipReasonDedicatedAccount           = "a local probe account cannot be created on this host"
	skipReasonDedicatedBatchLogon        = "SeBatchLogonRight cannot be granted to the probe account"
	skipReasonDedicatedDomainUnavailable = "no machine-wide directory serves as the probe policy domain"
)

const (
	identityTestPolicyAllAccess         = 0x00F0FFF
	identityTestCreateRestrictedFlags   = 0x00000001 // DISABLE_MAX_PRIVILEGE
	identityTestLogonTypeBatch          = 4
	identityTestLogonProviderDefault    = 0
	identityTestTokenElevationClass     = 20
	identityTestRestrictedDenyAdminSID  = "S-1-5-32-544"
	identityTestRestrictedEveryoneSID   = "S-1-1-0"
	identityTestRestrictedUsersSID      = "S-1-5-32-545"
	identityTestRestrictedLocalSID      = "S-1-2-0"
	identityTestBuiltinAdministratorsSS = "S-1-5-32-544"
	identityTestBuiltinSystemSID        = "S-1-5-18"
	identityTestBatchLogonRight         = "SeBatchLogonRight"
	identityTestUserInfoLevel           = 1      // level 1 = USER_INFO_1
	identityTestUserPrivUser            = 1      // USER_PRIV_USER
	identityTestUserScriptFlag          = 0x0001 // UF_SCRIPT
	identityTestNERRUserNotFound        = 2221   // NERR_UserNotFound
)

var (
	identityTestAdvapi32                   = syscall.NewLazyDLL("advapi32.dll")
	procIdentityTestCreateRestricted       = identityTestAdvapi32.NewProc("CreateRestrictedToken")
	procIdentityTestGetTokenInformation    = identityTestAdvapi32.NewProc("GetTokenInformation")
	procIdentityTestLookupAccountName      = identityTestAdvapi32.NewProc("LookupAccountNameW")
	procIdentityTestLookupAccountSid       = identityTestAdvapi32.NewProc("LookupAccountSidW")
	procIdentityTestLogonUser              = identityTestAdvapi32.NewProc("LogonUserW")
	procIdentityTestLsaOpenPolicy          = identityTestAdvapi32.NewProc("LsaOpenPolicy")
	procIdentityTestLsaAddAccountRights    = identityTestAdvapi32.NewProc("LsaAddAccountRights")
	procIdentityTestLsaRemoveAccountRights = identityTestAdvapi32.NewProc("LsaRemoveAccountRights")
	procIdentityTestLsaClose               = identityTestAdvapi32.NewProc("LsaClose")

	// The account fixture binds netapi32 directly (S2 A1 fix): `net user <name> *`
	// takes the password from a piped stdin, and that read proved unreliable under
	// an elevated console, which surfaced later as win32 error 1326 at the batch
	// logon. NetUserAdd carries the password as a USER_INFO_1 field, so no
	// password ever crosses a command line or a pipe.
	identityTestNetapi32       = syscall.NewLazyDLL("netapi32.dll")
	procIdentityTestNetUserAdd = identityTestNetapi32.NewProc("NetUserAdd")
	procIdentityTestNetUserDel = identityTestNetapi32.NewProc("NetUserDel")
)

// identityTestUserInfo1 mirrors USER_INFO_1: three pointer/DWORD pairs followed by
// a DWORD and one more pointer, identical to the Windows SDK layout on amd64 under
// Go's natural field alignment.
type identityTestUserInfo1 struct {
	Name        *uint16
	Password    *uint16
	PasswordAge uint32
	Priv        uint32
	HomeDir     *uint16
	Comment     *uint16
	Flags       uint32
	ScriptPath  *uint16
}

// identityTestSIDAndAttributes mirrors SID_AND_ATTRIBUTES.
type identityTestSIDAndAttributes struct {
	Sid        *syscall.SID
	Attributes uint32
}

// identityTestLSAUnicodeString mirrors LSA_UNICODE_STRING.
type identityTestLSAUnicodeString struct {
	Length        uint16
	MaximumLength uint16
	Buffer        *uint16
}

// identityTestLSAObjectAttributes mirrors LSA_OBJECT_ATTRIBUTES.
type identityTestLSAObjectAttributes struct {
	Length                   uint32
	RootDirectory            syscall.Handle
	ObjectName               *identityTestLSAUnicodeString
	Attributes               uint32
	SecurityDescriptor       *byte
	SecurityQualityOfService *byte
}

// identityTestMustSID parses a text SID.
func identityTestMustSID(t *testing.T, text string) *syscall.SID {
	t.Helper()
	sid, err := syscall.StringToSid(text)
	if err != nil {
		t.Fatalf("parse the SID %q: %v", text, err)
	}
	return sid
}

// identityTestRestrictedToken builds the B1 subject token with EXACTLY the shape
// production deriveRestrictedToken produces (T-3): the deny-only list carries
// Administrators and the operator's own SID, and the restricting list is the
// Everyone/Users/LOCAL trio and nothing else, so the test subject cannot be weaker
// or stronger than the identity the production spawn would run under.
func identityTestRestrictedToken(t *testing.T) syscall.Token {
	t.Helper()
	return identityTestRestrictedTokenWithRestricting(t,
		identityTestRestrictedEveryoneSID,
		identityTestRestrictedUsersSID,
		identityTestRestrictedLocalSID,
	)
}

// identityTestRestrictedTokenWithRestricting builds the same deny-only shape as
// identityTestRestrictedToken with a caller-chosen restricting list. R3-2: the
// restricting list is part of the subject binding, so a token whose list is not the
// production trio is the counterexample that binding must refuse.
func identityTestRestrictedTokenWithRestricting(t *testing.T, restricting ...string) syscall.Token {
	t.Helper()
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		t.Fatalf("obtain the process handle: %v", err)
	}
	var base syscall.Token
	if err := syscall.OpenProcessToken(process, syscall.TOKEN_QUERY|syscall.TOKEN_DUPLICATE|syscall.TOKEN_ASSIGN_PRIMARY, &base); err != nil {
		t.Skipf("%s: open the process token: %v", skipReasonProbeTokenUnavailable, err)
	}
	defer func() { _ = base.Close() }()
	callerSID, err := installSourceCurrentUserSIDText()
	if err != nil {
		t.Fatalf("read the operator SID: %v", err)
	}
	deny := []identityTestSIDAndAttributes{
		{Sid: identityTestMustSID(t, identityTestRestrictedDenyAdminSID)},
		{Sid: identityTestMustSID(t, callerSID)},
	}
	if len(restricting) == 0 {
		t.Fatalf("the restricted probe token needs at least one restricting SID")
	}
	restrict := make([]identityTestSIDAndAttributes, 0, len(restricting))
	for _, text := range restricting {
		restrict = append(restrict, identityTestSIDAndAttributes{Sid: identityTestMustSID(t, text)})
	}
	var derived syscall.Handle
	created, _, callErr := procIdentityTestCreateRestricted.Call(
		uintptr(base),
		uintptr(identityTestCreateRestrictedFlags),
		uintptr(len(deny)),
		uintptr(unsafe.Pointer(&deny[0])),
		0,
		0,
		uintptr(len(restrict)),
		uintptr(unsafe.Pointer(&restrict[0])),
		uintptr(unsafe.Pointer(&derived)),
	)
	if created == 0 {
		t.Skipf("%s: create the restricted token: %v", skipReasonProbeTokenUnavailable, callErr)
	}
	token := syscall.Token(derived)
	t.Cleanup(func() { _ = token.Close() })
	return token
}

// identityTestRunICACLS applies one icacls command to a probe path.
func identityTestRunICACLS(t *testing.T, args ...string) {
	t.Helper()
	tool, err := exec.LookPath("icacls")
	if err != nil {
		t.Skipf("%s: %v", skipReasonProbeToolingUnavailable, err)
	}
	if output, runErr := exec.Command(tool, args...).CombinedOutput(); runErr != nil {
		t.Fatalf("icacls %s failed: %v (%s)", strings.Join(args, " "), runErr, strings.TrimSpace(string(output)))
	}
}

// identityTestBoundDomain binds the probe directory and its parent, which is what
// the handle form of the observation takes.
func identityTestBoundDomain(t *testing.T, directory string) (*evidence.BoundDir, evidence.FileID, *evidence.BoundDir, evidence.FileID) {
	t.Helper()
	policy, policyID, err := evidence.OpenBoundDirVerified(directory)
	if err != nil {
		t.Fatalf("bind the probe directory %q: %v", directory, err)
	}
	t.Cleanup(func() { _ = policy.Close() })
	parent, parentID, err := evidence.OpenBoundDirVerified(filepath.Dir(directory))
	if err != nil {
		t.Fatalf("bind the parent of the probe directory %q: %v", filepath.Dir(directory), err)
	}
	t.Cleanup(func() { _ = parent.Close() })
	return policy, policyID, parent, parentID
}

// identityTestSealDirectoryForDedicatedSubject seals one level of a probe tree so a
// DEDICATED account can read but not write it: Administrators and SYSTEM keep full
// control, Everyone keeps read, and the OPERATOR keeps full control by name (it
// owns the tree and has to be able to reset the ACL at cleanup). The account is a
// member of Everyone only, so the seal leaves it read-only.
func identityTestSealDirectoryForDedicatedSubject(t *testing.T, path, operatorSID string) {
	t.Helper()
	identityTestRunICACLS(t, path,
		"/inheritance:r",
		"/grant:r",
		"*"+identityTestBuiltinAdministratorsSS+":(OI)(CI)F",
		"*"+identityTestBuiltinSystemSID+":(OI)(CI)F",
		"*"+identityTestRestrictedEveryoneSID+":(OI)(CI)RX",
		"*"+operatorSID+":(OI)(CI)F",
	)
	// T-4: a failed reset is reported instead of being swallowed.
	t.Cleanup(func() { identityTestCleanupResetACL(t, path) })
}

// identityTestObserveAs runs the identity-aware observation as one subject. The
// whole spec is passed through (not only the kind) so a dedicated observation
// carries the account its token must belong to (R2-2).
func identityTestObserveAs(t *testing.T, spec guard.ProcessIdentitySpec, token syscall.Token, directory string, files []ManagedPolicyDomainBoundFile) (string, error) {
	t.Helper()
	policy, policyID, parent, parentID := identityTestBoundDomain(t, directory)
	return VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(policy, policyID, parent, parentID, files, spec, syscall.Handle(token))
}

// identityTestRequireMutationRefusal asserts that a refusal is the MUTATION-RIGHT
// diagnosis of the named slot and not a generic sentinel thrown from a probe. R3-3:
// the assertion is anchored on "on the <label>", the exact phrase the mutation
// diagnosis renders ("... can obtain N mutation right(s) on the policy directory
// ..."), so neither the generic sentinel nor the same-slot diagnostics of other
// steps (for example "classify the root chain of the policy directory") can match.
func identityTestRequireMutationRefusal(t *testing.T, err error, label string) {
	t.Helper()
	message := err.Error()
	diagnosis := "on the " + label
	if !strings.Contains(message, "can obtain") || !strings.Contains(message, diagnosis) {
		t.Fatalf("the refusal must be the mutation-right diagnosis for the %q slot (missing %q), got %v", label, diagnosis, err)
	}
}

// identityTestCleanupResetACL restores one sealed path's inheritance and reports a
// failure instead of swallowing it (T-4): a reset that did not happen leaves a tree
// the temporary-directory cleanup cannot remove, so the test must not pass silently.
func identityTestCleanupResetACL(t *testing.T, path string) {
	if output, err := exec.Command("icacls", path, "/reset").CombinedOutput(); err != nil {
		t.Errorf("restore the probe ACL of %q: %v (%s); the residual tree must be removed by hand", path, err, strings.TrimSpace(string(output)))
	}
}

// identityTestProbeRoot returns a temporary directory whose NAME CHAIN the
// production-shaped restricted subject can traverse. Measured constraints: a
// t.TempDir below the user profile fails because the profile grants the USER its
// access and the restricted token carries the user SID deny-only; C:\Users\Public
// grants no ACE to Everyone/Users/LOCAL; %WINDIR%\Temp grants Users create but not
// READ, so the chain walk fails there too. The volume root grants Users read and
// lets Authenticated Users create a subdirectory, so the probe tree lives directly
// under it and is removed again at cleanup.
func identityTestProbeRoot(t *testing.T) string {
	t.Helper()
	volume := filepath.VolumeName(os.Getenv("SystemRoot"))
	if volume == "" {
		t.Skip(skipReasonDedicatedDomainUnavailable)
	}
	directory, err := os.MkdirTemp(volume+string(filepath.Separator), "pfrail-policy-probe-")
	if err != nil {
		t.Skipf("%s: %v", skipReasonDedicatedDomainUnavailable, err)
	}
	// T-4: a tree that cannot be removed is reported with its residual path so the
	// leftover can be found later; it is never silently ignored.
	t.Cleanup(func() {
		if removeErr := os.RemoveAll(directory); removeErr != nil {
			t.Errorf("remove the probe tree: %v (residual path %q must be removed by hand)", removeErr, directory)
		}
	})
	return directory
}

// TestManagedPolicyProofIdentityAndTokenMustAgreeWindows pins the G-5 consistency
// rule: a current identity may not carry a subject token, and a restricted/dedicated
// identity may not omit it, so the observation can never silently judge the wrong
// subject. The refusal happens before any slot is observed, so no digest is returned.
func TestManagedPolicyProofIdentityAndTokenMustAgreeWindows(t *testing.T) {
	directory := t.TempDir()
	policy, policyID, parent, parentID := identityTestBoundDomain(t, directory)
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		t.Fatalf("obtain the process handle: %v", err)
	}
	var token syscall.Token
	if err := syscall.OpenProcessToken(process, syscall.TOKEN_QUERY, &token); err != nil {
		t.Fatalf("open a probe token: %v", err)
	}
	t.Cleanup(func() { _ = token.Close() })
	for _, testCase := range []struct {
		name  string
		kind  guard.IdentityKind
		token syscall.Token
	}{
		{name: "current with a token", kind: guard.IdentityCurrent, token: token},
		{name: "restricted without a token", kind: guard.IdentityRestricted, token: 0},
		{name: "appcontainer", kind: guard.IdentityAppContainer, token: token},
	} {
		digest, proofErr := VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(
			policy, policyID, parent, parentID, nil,
			guard.ProcessIdentitySpec{Kind: testCase.kind}, syscall.Handle(testCase.token))
		if !errors.Is(proofErr, ErrManagedAgentPolicyWriteProof) {
			t.Fatalf("%s must be refused, got %v", testCase.name, proofErr)
		}
		if digest != "" {
			t.Fatalf("%s must not produce an observation digest, got %q", testCase.name, digest)
		}
	}
}

// TestManagedPolicyProofRefusesUnboundSubjectTokensWindows pins R2-2: the identity
// entry point BINDS the token to the identity it claims, so a non-zero handle that
// does not belong to that identity is refused before any slot is observed. A plain
// operator token is a primary token with no restricting SID, so it is not the
// least-privilege shape the restricted derivation produces; a dedicated token must
// belong to the account the spec pins.
func TestManagedPolicyProofRefusesUnboundSubjectTokensWindows(t *testing.T) {
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		t.Fatalf("obtain the process handle: %v", err)
	}
	var callerToken syscall.Token
	if err := syscall.OpenProcessToken(process, syscall.TOKEN_QUERY, &callerToken); err != nil {
		t.Fatalf("open a probe token: %v", err)
	}
	t.Cleanup(func() { _ = callerToken.Close() })
	callerSID, err := installSourceCurrentUserSIDText()
	if err != nil {
		t.Fatalf("read the operator SID: %v", err)
	}
	for _, testCase := range []struct {
		name string
		spec guard.ProcessIdentitySpec
	}{
		// The caller's own PRIMARY token carries no restricting SID, so it is not a
		// restricted subject even though its user is the caller.
		{name: "restricted with an unrestricted primary token", spec: guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}},
		// A dedicated subject must name the account its token belongs to.
		{name: "dedicated without an account", spec: guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated}},
		// A name that resolves to no local SID cannot be the subject.
		{name: "dedicated with an unresolvable account", spec: guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: "pfrail_absent_" + identityTestRandomHex(t, 5)}},
	} {
		subject, subjectErr := managedAgentPolicyDomainSubjectForIdentity(testCase.spec, callerToken)
		if subject != 0 {
			t.Fatalf("%s must be refused, got subject %d", testCase.name, subject)
		}
		if !errors.Is(subjectErr, ErrManagedAgentPolicyWriteProof) {
			t.Fatalf("%s must refuse with the policy-write sentinel, got %v", testCase.name, subjectErr)
		}
	}
	// The mismatch face: SYSTEM's SID is not the caller's, so a token that belongs to
	// the caller cannot be observed as the pinned SYSTEM account.
	if strings.EqualFold(callerSID, identityTestBuiltinSystemSID) {
		t.Skip("the test token belongs to SYSTEM, so the mismatch face cannot be produced")
	}
	if _, subjectErr := managedAgentPolicyDomainSubjectForIdentity(
		guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: "SYSTEM"}, callerToken); !errors.Is(subjectErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("a dedicated token that does not belong to the pinned account must be refused, got %v", subjectErr)
	}
	// Positive control: the production-shaped restricted token passes the binding,
	// so the refusal above is about the shape and not about this check being blind.
	if subject, okErr := managedAgentPolicyDomainSubjectForIdentity(
		guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}, identityTestRestrictedToken(t)); okErr != nil || subject == 0 {
		t.Fatalf("the production-shaped restricted token must be accepted by the binding, got subject %d, err %v", subject, okErr)
	}
	// R3-2: the restricting LIST is part of the binding. A token whose list is not
	// the expected closed set is a DIFFERENT subject, so it is refused even though it
	// is primary, its user is the caller, and its list is non-empty.
	if subject, listErr := managedAgentPolicyDomainSubjectForIdentity(
		guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted},
		identityTestRestrictedTokenWithRestricting(t, identityTestRestrictedEveryoneSID)); subject != 0 || !errors.Is(listErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("a restricted token whose restricting list is not the closed-set trio must be refused, got subject %d, err %v", subject, listErr)
	}
	// R3-2: a legal spec subset adds nothing the trio does not already carry, so the
	// production-shaped token still binds (and the spec's spelling is canonicalised).
	if subject, subsetErr := managedAgentPolicyDomainSubjectForIdentity(
		guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted, RestrictedSIDs: []string{"s-1-1-0"}},
		identityTestRestrictedToken(t)); subsetErr != nil || subject == 0 {
		t.Fatalf("a legal restricting subset must still bind the production-shaped token, got subject %d, err %v", subject, subsetErr)
	}
	// R3-2: a spec SID outside the closed set is not a legal subset, because the
	// restricting list is an allow list.
	if _, specErr := managedAgentPolicyDomainSubjectForIdentity(
		guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted, RestrictedSIDs: []string{identityTestAuthenticatedUsersSID}},
		identityTestRestrictedToken(t)); !errors.Is(specErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("a restricting SID outside the closed set must be refused, got %v", specErr)
	}
	// R3-2 (dedicated): the credential's own logon token carries NO restricting list,
	// so a restricted token derived from the SAME account is refused on that ground
	// alone. This is the only face producible without a real second account, and it
	// pins that "same account" is not sufficient for the dedicated binding.
	callerAccount := identityTestCurrentAccountName(t)
	if subject, dedicatedErr := managedAgentPolicyDomainSubjectForIdentity(
		guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: callerAccount},
		identityTestRestrictedToken(t)); subject != 0 || !errors.Is(dedicatedErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("a dedicated subject token that carries restricting SIDs must be refused, got subject %d, err %v", subject, dedicatedErr)
	}
}

// identityTestCurrentAccountName resolves the operator's own account NAME from its
// user SID, so a dedicated spec can pin an account whose SID a restricted token
// really carries: that is the "same account, but restricted" face R3-2 refuses.
func identityTestCurrentAccountName(t *testing.T) string {
	t.Helper()
	sidText, err := installSourceCurrentUserSIDText()
	if err != nil {
		t.Fatalf("read the operator SID: %v", err)
	}
	sid := identityTestMustSID(t, sidText)
	var nameSize, domainSize, use uint32
	_, _, _ = procIdentityTestLookupAccountSid.Call(
		0,
		uintptr(unsafe.Pointer(sid)),
		0,
		uintptr(unsafe.Pointer(&nameSize)),
		0,
		uintptr(unsafe.Pointer(&domainSize)),
		uintptr(unsafe.Pointer(&use)),
	)
	if nameSize == 0 {
		t.Skipf("%s: the operator account name cannot be sized", skipReasonProbeTokenUnavailable)
	}
	nameBuffer := make([]uint16, nameSize+1)
	domainBuffer := make([]uint16, domainSize+1)
	ok, _, callErr := procIdentityTestLookupAccountSid.Call(
		0,
		uintptr(unsafe.Pointer(sid)),
		uintptr(unsafe.Pointer(&nameBuffer[0])),
		uintptr(unsafe.Pointer(&nameSize)),
		uintptr(unsafe.Pointer(&domainBuffer[0])),
		uintptr(unsafe.Pointer(&domainSize)),
		uintptr(unsafe.Pointer(&use)),
	)
	if ok == 0 {
		t.Skipf("%s: lookup the operator account name: %v", skipReasonProbeTokenUnavailable, callErr)
	}
	return syscall.UTF16ToString(nameBuffer[:nameSize])
}

// TestManagedPolicyProofRefusedForRestrictedSubjectWindows is the B1 conservation
// counterexample (T-3): the domain is first sealed on three levels and verified to
// ACCEPT, then ONE write right is granted to the policy-directory slot for a SID the
// restricted subject carries. The proof must refuse, and the refusal must name the
// policy-directory slot.
func TestManagedPolicyProofRefusedForRestrictedSubjectWindows(t *testing.T) {
	root := identityTestProbeRoot(t)
	base := filepath.Join(root, "domain")
	directory := filepath.Join(base, "policy")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatalf("create the probe policy directory: %v", err)
	}
	identityTestSealDirectoryForManagedSubject(t, directory)
	identityTestSealDirectoryForManagedSubject(t, base)
	identityTestSealDirectoryForManagedSubject(t, root)
	subject := identityTestRestrictedToken(t)
	// Control: the sealed domain must ACCEPT before the grant is introduced.
	if digest, controlErr := identityTestObserveAs(t, guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}, subject, directory, nil); controlErr != nil {
		t.Fatalf("the sealed domain must be accepted for the restricted subject, got %v", controlErr)
	} else if !evidence.ValidHash(digest) {
		t.Fatalf("an accepted observation must carry a hash digest, got %q", digest)
	}
	// ONE write right on the POLICY DIRECTORY slot. Everyone is a restricting SID of
	// the production-shaped token, so the subject can reach this grant.
	identityTestRunICACLS(t, directory, "/grant", "*"+identityTestRestrictedEveryoneSID+":(OI)(CI)W")
	digest, err := identityTestObserveAs(t, guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}, subject, directory, nil)
	if !errors.Is(err, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("a policy-directory write grant must be refused for the restricted subject, got %v", err)
	}
	if digest == "" {
		t.Fatal("a refusal must still carry the observation digest")
	}
	identityTestRequireMutationRefusal(t, err, "policy directory")
}

// TestManagedPolicyProofRefusedForDedicatedSubjectWindows is the A1 conservation
// counterexample (T-3): a REAL second identity holding a single write grant on the
// sealed policy directory is refused, which also proves the trustee is taken from
// the subject token. The parent is the test's own sealed tree, never a machine-wide
// directory that already grants Users a write ACE.
func TestManagedPolicyProofRefusedForDedicatedSubjectWindows(t *testing.T) {
	if !identityTestHasElevatedAdmin(t) {
		t.Skipf("%s: the operator token is not an elevated local administrator", skipReasonDedicatedAccount)
	}
	if !identityTestLSAAvailable(t) {
		t.Skipf("%s: the LSA policy cannot be opened", skipReasonDedicatedBatchLogon)
	}
	account := "pfrail_t_" + identityTestRandomHex(t, 5)
	password := identityTestRandomPassword(t)
	identityTestCreateLocalAccount(t, account, password)
	accountSID := identityTestAccountSIDText(t, account)
	identityTestGrantBatchLogon(t, accountSID)
	operatorSID, err := installSourceCurrentUserSIDText()
	if err != nil {
		t.Fatalf("read the operator SID: %v", err)
	}
	root := identityTestProbeRoot(t)
	base := filepath.Join(root, "domain")
	directory := filepath.Join(base, "policy")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatalf("create the probe policy directory: %v", err)
	}
	identityTestSealDirectoryForDedicatedSubject(t, directory, operatorSID)
	identityTestSealDirectoryForDedicatedSubject(t, base, operatorSID)
	identityTestSealDirectoryForDedicatedSubject(t, root, operatorSID)
	subject := identityTestBatchLogonToken(t, account, password)
	t.Cleanup(func() { _ = subject.Close() })
	// Control: read-only access for the dedicated identity must ACCEPT.
	if digest, controlErr := identityTestObserveAs(t, guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: account}, subject, directory, nil); controlErr != nil {
		t.Fatalf("the read-only sealed domain must be accepted for the dedicated subject, got %v", controlErr)
	} else if !evidence.ValidHash(digest) {
		t.Fatalf("an accepted observation must carry a hash digest, got %q", digest)
	}
	// ONE write right for the account on the POLICY DIRECTORY slot.
	identityTestRunICACLS(t, directory, "/grant", "*"+accountSID+":(OI)(CI)W")
	digest, proofErr := identityTestObserveAs(t, guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: account}, subject, directory, nil)
	if !errors.Is(proofErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("a policy-directory write grant must be refused for the dedicated subject, got %v", proofErr)
	}
	if digest == "" {
		t.Fatal("a refusal must still carry the observation digest")
	}
	identityTestRequireMutationRefusal(t, proofErr, "policy directory")
}

// identityTestRandomHex returns a random lowercase hex string of n bytes.
func identityTestRandomHex(t *testing.T, n int) string {
	t.Helper()
	buffer := make([]byte, n)
	if _, err := rand.Read(buffer); err != nil {
		t.Fatalf("generate random probe material: %v", err)
	}
	return hex.EncodeToString(buffer)
}

// identityTestRandomPassword returns a password that satisfies the default
// complexity policy. It is never logged and never written to a file.
func identityTestRandomPassword(t *testing.T) string {
	t.Helper()
	return "Prf" + identityTestRandomHex(t, 8) + "!9"
}

// identityTestCreateLocalAccount creates the probe account through NetUserAdd and
// deletes it again at cleanup. The password is a USER_INFO_1 field, so it never
// crosses a command line or a pipe, and the UTF-16 copy is cleared as soon as the
// call returned. T-2: a local account name is limited to 20 characters, so a longer
// probe name is refused here instead of failing the account creation.
func identityTestCreateLocalAccount(t *testing.T, account, password string) {
	t.Helper()
	if len(account) > 20 {
		t.Fatalf("the probe account name %q exceeds the 20-character local account limit", account)
	}
	namePointer, err := syscall.UTF16PtrFromString(account)
	if err != nil {
		t.Fatalf("encode the probe account name: %v", err)
	}
	passwordUnits, err := syscall.UTF16FromString(password)
	if err != nil {
		t.Fatalf("encode the probe account password: %v", err)
	}
	defer clear(passwordUnits)
	info := identityTestUserInfo1{
		Name:     namePointer,
		Password: &passwordUnits[0],
		Priv:     identityTestUserPrivUser,
		Flags:    identityTestUserScriptFlag,
	}
	var parameter uint32
	status, _, _ := procIdentityTestNetUserAdd.Call(
		0,
		identityTestUserInfoLevel,
		uintptr(unsafe.Pointer(&info)),
		uintptr(unsafe.Pointer(&parameter)),
	)
	if status != 0 {
		// The status and the parameter index never carry the secret.
		t.Skipf("%s: NetUserAdd returned %d (parameter %d)", skipReasonDedicatedAccount, status, parameter)
	}
	t.Cleanup(func() {
		status, _, _ := procIdentityTestNetUserDel.Call(0, uintptr(unsafe.Pointer(namePointer)))
		if status != 0 && status != identityTestNERRUserNotFound {
			t.Errorf("delete the probe account %q: NetUserDel returned %d", account, status)
		}
	})
}

// identityTestAccountSIDText resolves the SID of one local account.
func identityTestAccountSIDText(t *testing.T, account string) string {
	t.Helper()
	namePtr, err := syscall.UTF16PtrFromString(account)
	if err != nil {
		t.Fatalf("encode the probe account name: %v", err)
	}
	var sidSize, domainSize uint32
	_, _, _ = procIdentityTestLookupAccountName.Call(
		0,
		uintptr(unsafe.Pointer(namePtr)),
		0,
		uintptr(unsafe.Pointer(&sidSize)),
		0,
		uintptr(unsafe.Pointer(&domainSize)),
		0,
	)
	if sidSize == 0 {
		t.Skipf("%s: the probe account SID cannot be sized", skipReasonDedicatedAccount)
	}
	sidBuffer := make([]byte, sidSize)
	domainBuffer := make([]uint16, domainSize+1)
	var use uint32
	ok, _, callErr := procIdentityTestLookupAccountName.Call(
		0,
		uintptr(unsafe.Pointer(namePtr)),
		uintptr(unsafe.Pointer(&sidBuffer[0])),
		uintptr(unsafe.Pointer(&sidSize)),
		uintptr(unsafe.Pointer(&domainBuffer[0])),
		uintptr(unsafe.Pointer(&domainSize)),
		uintptr(unsafe.Pointer(&use)),
	)
	if ok == 0 {
		t.Skipf("%s: lookup the probe account SID: %v", skipReasonDedicatedAccount, callErr)
	}
	text, err := (*syscall.SID)(unsafe.Pointer(&sidBuffer[0])).String()
	if err != nil {
		t.Fatalf("render the probe account SID: %v", err)
	}
	return text
}

// identityTestGrantBatchLogon grants SeBatchLogonRight to the probe account and
// registers its removal (T-4). t.Cleanup is LIFO, so the removal runs before the
// account deletion the caller registered earlier.
func identityTestGrantBatchLogon(t *testing.T, sidText string) {
	t.Helper()
	attributes := identityTestLSAObjectAttributes{Length: uint32(unsafe.Sizeof(identityTestLSAObjectAttributes{}))}
	var policy syscall.Handle
	if status, _, _ := procIdentityTestLsaOpenPolicy.Call(0, uintptr(unsafe.Pointer(&attributes)), uintptr(identityTestPolicyAllAccess), uintptr(unsafe.Pointer(&policy))); status != 0 {
		t.Skipf("%s: LsaOpenPolicy returned 0x%x", skipReasonDedicatedBatchLogon, status)
	}
	sid := identityTestMustSID(t, sidText)
	right, err := syscall.UTF16FromString(identityTestBatchLogonRight)
	if err != nil {
		t.Fatalf("encode the batch logon right: %v", err)
	}
	entry := identityTestLSAUnicodeString{
		Length:        uint16((len(right) - 1) * 2),
		MaximumLength: uint16(len(right) * 2),
		Buffer:        &right[0],
	}
	if status, _, _ := procIdentityTestLsaAddAccountRights.Call(uintptr(policy), uintptr(unsafe.Pointer(sid)), uintptr(unsafe.Pointer(&entry)), 1); status != 0 {
		procIdentityTestLsaClose.Call(uintptr(policy))
		t.Skipf("%s: LsaAddAccountRights returned 0x%x", skipReasonDedicatedBatchLogon, status)
	}
	procIdentityTestLsaClose.Call(uintptr(policy))
	t.Cleanup(func() {
		var removalPolicy syscall.Handle
		if status, _, _ := procIdentityTestLsaOpenPolicy.Call(0, uintptr(unsafe.Pointer(&attributes)), uintptr(identityTestPolicyAllAccess), uintptr(unsafe.Pointer(&removalPolicy))); status != 0 {
			t.Errorf("open the LSA policy to remove %s: 0x%x", identityTestBatchLogonRight, status)
			return
		}
		defer procIdentityTestLsaClose.Call(uintptr(removalPolicy))
		removalRight, encodeErr := syscall.UTF16FromString(identityTestBatchLogonRight)
		if encodeErr != nil {
			t.Errorf("encode %s for removal: %v", identityTestBatchLogonRight, encodeErr)
			return
		}
		removalEntry := identityTestLSAUnicodeString{
			Length:        uint16((len(removalRight) - 1) * 2),
			MaximumLength: uint16(len(removalRight) * 2),
			Buffer:        &removalRight[0],
		}
		if status, _, _ := procIdentityTestLsaRemoveAccountRights.Call(uintptr(removalPolicy), uintptr(unsafe.Pointer(sid)), 0, uintptr(unsafe.Pointer(&removalEntry)), 1); status != 0 {
			t.Errorf("remove %s from the probe account: 0x%x", identityTestBatchLogonRight, status)
		}
	})
}

// identityTestHasElevatedAdmin reports whether the operator token is an ELEVATED
// local administrator (T-3): TokenElevation, not the Administrators SID, which a
// UAC-filtered token carries deny-only. Real administrator rights are what
// NetUserAdd and LsaAddAccountRights need.
func identityTestHasElevatedAdmin(t *testing.T) bool {
	t.Helper()
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		t.Fatalf("obtain the process handle: %v", err)
	}
	var token syscall.Token
	if err := syscall.OpenProcessToken(process, syscall.TOKEN_QUERY, &token); err != nil {
		t.Fatalf("open the process token: %v", err)
	}
	defer func() { _ = token.Close() }()
	var elevated uint32
	var returned uint32
	if ok, _, callErr := procIdentityTestGetTokenInformation.Call(uintptr(token), uintptr(identityTestTokenElevationClass), uintptr(unsafe.Pointer(&elevated)), unsafe.Sizeof(elevated), uintptr(unsafe.Pointer(&returned))); ok == 0 {
		t.Fatalf("read the token elevation: %v", callErr)
	}
	return elevated != 0
}

// identityTestLSAAvailable reports whether the LSA policy can be opened.
func identityTestLSAAvailable(t *testing.T) bool {
	t.Helper()
	attributes := identityTestLSAObjectAttributes{Length: uint32(unsafe.Sizeof(identityTestLSAObjectAttributes{}))}
	var policy syscall.Handle
	status, _, _ := procIdentityTestLsaOpenPolicy.Call(0, uintptr(unsafe.Pointer(&attributes)), uintptr(identityTestPolicyAllAccess), uintptr(unsafe.Pointer(&policy)))
	if status != 0 {
		return false
	}
	procIdentityTestLsaClose.Call(uintptr(policy))
	return true
}

// identityTestBatchLogonToken logs the probe account on with a batch logon.
func identityTestBatchLogonToken(t *testing.T, account, password string) syscall.Token {
	t.Helper()
	accountPtr, err := syscall.UTF16PtrFromString(account)
	if err != nil {
		t.Fatalf("encode the probe account name: %v", err)
	}
	domainPtr, err := syscall.UTF16PtrFromString(".")
	if err != nil {
		t.Fatalf("encode the logon domain: %v", err)
	}
	passwordUnits, err := syscall.UTF16FromString(password)
	if err != nil {
		t.Fatalf("encode the probe password: %v", err)
	}
	// The test's own copy is cleared as soon as the logon returned; it is never
	// logged and never written to a file.
	defer clear(passwordUnits)
	var token syscall.Handle
	ok, _, callErr := procIdentityTestLogonUser.Call(
		uintptr(unsafe.Pointer(accountPtr)),
		uintptr(unsafe.Pointer(domainPtr)),
		uintptr(unsafe.Pointer(&passwordUnits[0])),
		uintptr(identityTestLogonTypeBatch),
		uintptr(identityTestLogonProviderDefault),
		uintptr(unsafe.Pointer(&token)),
	)
	if ok == 0 {
		// The account exists and its password is known, so a refused logon is a real
		// fixture defect (for example win32 error 1326) and must fail instead of
		// being masked as an environment skip.
		t.Fatalf("logon failed for the probe account after a successful batch-logon grant: %v", callErr)
	}
	return syscall.Token(token)
}

// TestManagedPolicyProofRefusesWhenSubjectCannotBeImpersonatedWindows pins the
// no-fallback rule: a subject that cannot be used for impersonation refuses the
// proof and produces no observation at all. The domain used here is operator-owned,
// so a fallback to the process identity would have produced a refusal WITH a digest;
// the empty digest is what tells the two apart.
//
// R2-2 moved the refusal EARLIER for this handle: a closed handle cannot even be
// bound to the restricted identity (the token type cannot be read), which is strictly
// stronger than "cannot be impersonated". The sentinel + empty digest are unchanged.
func TestManagedPolicyProofRefusesWhenSubjectCannotBeImpersonatedWindows(t *testing.T) {
	directory := t.TempDir()
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		t.Fatalf("obtain the process handle: %v", err)
	}
	var closed syscall.Token
	if err := syscall.OpenProcessToken(process, syscall.TOKEN_QUERY, &closed); err != nil {
		t.Fatalf("open a probe token: %v", err)
	}
	// Closing the handle makes every later use fail: the seam now names a subject
	// that cannot be impersonated.
	if err := closed.Close(); err != nil {
		t.Fatalf("close the probe token: %v", err)
	}
	policy, policyID, parent, parentID := identityTestBoundDomain(t, directory)
	digest, proofErr := VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(policy, policyID, parent, parentID, nil, guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}, syscall.Handle(closed))
	if !errors.Is(proofErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("an unusable subject must refuse the proof, got %v", proofErr)
	}
	if digest != "" {
		t.Fatalf("a refusal taken before any observation must carry no digest, got %q", digest)
	}
	if !strings.Contains(proofErr.Error(), "subject token") {
		t.Fatalf("the refusal must come from the subject-token binding, got %v", proofErr)
	}
}

// TestManagedPolicyProofRefusesWhenSubjectDuplicationIsDeniedWindows drives the
// DUPLICATION branch: the subject is the production-shaped restricted token, reopened
// through a TOKEN_QUERY-only handle, so it passes the R2-2 shape binding and yields
// its trustee while DuplicateTokenEx - which needs TOKEN_DUPLICATE - is refused by
// the kernel.
//
// The domain is operator-owned, so a fallback to the process identity would have
// produced a refusal WITH a digest; the empty digest and the impersonation error are
// what tell "refused before any observation ran" from "observed the wrong subject".
func TestManagedPolicyProofRefusesWhenSubjectDuplicationIsDeniedWindows(t *testing.T) {
	directory := t.TempDir()
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		t.Fatalf("obtain the process handle: %v", err)
	}
	// The shape-valid restricted token stays alive in `source`; `queryOnly` is a
	// second handle to the SAME token that grants TOKEN_QUERY alone.
	source := identityTestRestrictedToken(t)
	var queryOnly syscall.Handle
	if err := syscall.DuplicateHandle(process, syscall.Handle(source), process, &queryOnly, syscall.TOKEN_QUERY, false, 0); err != nil {
		t.Fatalf("reopen the restricted subject token with TOKEN_QUERY only: %v", err)
	}
	t.Cleanup(func() { _ = syscall.CloseHandle(queryOnly) })
	// The trustee read is what the closed-handle variant already failed at; proving it
	// succeeds here is what pins the test to the duplication step.
	if user, userErr := syscall.Token(queryOnly).GetTokenUser(); userErr != nil || user == nil {
		t.Fatalf("the query-only probe token must still yield its trustee: %v", userErr)
	}
	policy, policyID, parent, parentID := identityTestBoundDomain(t, directory)
	digest, proofErr := VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(policy, policyID, parent, parentID, nil, guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}, queryOnly)
	if !errors.Is(proofErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("a subject that cannot be duplicated must refuse the proof, got %v", proofErr)
	}
	if digest != "" {
		t.Fatalf("a refusal taken before any observation must carry no digest, got %q", digest)
	}
	if !strings.Contains(proofErr.Error(), "duplicate the managed identity token for impersonation") {
		t.Fatalf("the refusal must come from the duplication step, got %v", proofErr)
	}
}

// TestManagedPolicyProofRefusesWhenSubjectIsNotATokenWindows covers a handle that
// does not address a token at all. R2-2 refuses it at the subject binding (the token
// type cannot be read), which is the earliest point at which the handle can be
// rejected; the proof still produces no observation and no fallback.
func TestManagedPolicyProofRefusesWhenSubjectIsNotATokenWindows(t *testing.T) {
	directory := t.TempDir()
	nullPointer, err := syscall.UTF16PtrFromString("NUL")
	if err != nil {
		t.Fatalf("encode the device path: %v", err)
	}
	handle, err := syscall.CreateFile(nullPointer, syscall.GENERIC_READ,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatalf("open the device handle: %v", err)
	}
	subject := syscall.Token(handle)
	t.Cleanup(func() { _ = syscall.CloseHandle(handle) })
	if _, userErr := subject.GetTokenUser(); userErr == nil {
		t.Fatal("a device handle must not answer as a token, so the branch cannot be pinned")
	}
	policy, policyID, parent, parentID := identityTestBoundDomain(t, directory)
	digest, proofErr := VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(policy, policyID, parent, parentID, nil, guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}, syscall.Handle(subject))
	if !errors.Is(proofErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("a subject handle that is not a token must refuse the proof, got %v", proofErr)
	}
	if digest != "" {
		t.Fatalf("a refusal taken before any observation must carry no digest, got %q", digest)
	}
	if !strings.Contains(proofErr.Error(), "subject token") {
		t.Fatalf("the refusal must come from the subject-token binding, got %v", proofErr)
	}
}

// The ownership/DACL primitives of the managed-subject positive case.
const (
	// identityTestOwnerRightsSID is the OWNER RIGHTS well-known SID (Windows 7 and
	// later). When the DACL carries an ace for it, the implicit READ_CONTROL and
	// WRITE_DAC the kernel grants the owner are REPLACED by that ace.
	identityTestOwnerRightsSID = "S-1-3-4"
	// identityTestAuthenticatedUsersSID is the group every interactive operator
	// belongs to and that a restricted token does NOT carry in its restricting list,
	// which is what makes the positive case discriminate: a right granted here is
	// reachable by the process identity and NOT by the managed subject, so an
	// observation that judged the process instead of the subject would refuse.
	identityTestAuthenticatedUsersSID = "S-1-5-11"
)

// identityTestSealDirectoryForManagedSubject removes inheritance and leaves the
// directory readable by Everyone, fully controllable by Authenticated Users, and
// - through an OWNER RIGHTS ace - readable but not writable by its owner.
//
// Read is required for a computable observation at all: the proof fingerprints the
// DACL and walks the name chain AS THE SUBJECT, so a directory the subject cannot
// read is refused for lack of traversal rather than for a mutation right. Everyone
// is a restricting SID, so the subject keeps exactly that read access.
//
// The OTHER grants are deliberately not reachable by the subject. Authenticated
// Users is not a restricting SID of the derived token, so the restricted check
// denies every right it carries, while the operator (and therefore a fallback to
// the process identity) keeps full control. The OWNER RIGHTS ace does the same for
// the implicit owner grant: without it the kernel would hand the owner - the
// operator, whose SID is also the subject's token user - WRITE_DAC, and the one
// right that decides the verdict would come from the owner rule instead of the
// managed identity's restricting list. (Handing the owner to another SID is not
// available here: measured on this host, icacls /setowner *S-1-5-32-544 fails with
// win32 error 1307 on an unelevated token, because that SID is deny-only and
// SeRestorePrivilege is absent.)
func identityTestSealDirectoryForManagedSubject(t *testing.T, path string) {
	t.Helper()
	identityTestRunICACLS(t, path,
		"/inheritance:r",
		"/grant:r",
		"*"+identityTestBuiltinAdministratorsSS+":(OI)(CI)F",
		"*"+identityTestBuiltinSystemSID+":(OI)(CI)F",
		"*"+identityTestRestrictedEveryoneSID+":(OI)(CI)RX",
		"*"+identityTestAuthenticatedUsersSID+":(OI)(CI)F",
		"*"+identityTestOwnerRightsSID+":(RC)",
	)
	// Authenticated Users keeps full control, so the operator can reset the ACL by
	// path once the observation has run; the reset is restored before t.TempDir's own
	// cleanup runs (LIFO), which keeps the temporary tree removable. T-4: a failed
	// reset is reported instead of being swallowed.
	t.Cleanup(func() { identityTestCleanupResetACL(t, path) })
}

// TestManagedPolicySubjectValidationStandardUserAndEmptyDedicatedAccountWindows
// pins P127 r5 finding 1: the observation-side subject binding aligns with the
// guard derivation. A restricted token legitimately lacks the Administrators
// group for a standard user, and a dedicated token whose account was resolved from
// the credential (empty spec.Account) is accepted when its user SID is a distinct
// local account; mismatches still refuse.
func TestManagedPolicySubjectValidationStandardUserAndEmptyDedicatedAccountWindows(t *testing.T) {
	caller, err := installSourceCurrentUserSIDText()
	if err != nil {
		t.Fatalf("read the operator SID: %v", err)
	}
	standardGroups := map[string]uint32{
		strings.ToUpper(identityTestAuthenticatedUsersSID): 0x00000004, // SE_GROUP_ENABLED
	}
	standard := managedPolicySubjectTokenShape{
		primary:         true,
		userSID:         caller,
		userAttributes:  managedPolicyGroupUseForDenyOnly,
		restrictingSIDs: []string{identityTestRestrictedEveryoneSID, identityTestRestrictedUsersSID, identityTestRestrictedLocalSID},
		groupAttributes: standardGroups,
	}
	restrictedSpec := guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}
	if err := managedPolicyValidateRestrictedSubjectShape(restrictedSpec, standard, caller); err != nil {
		t.Fatalf("a standard-user-shaped restricted token without Administrators must be accepted, got %v", err)
	}
	// A4 (P127 r6 finding 2): the token user SID is not a TOKEN_GROUPS entry, so an
	// absent optional group must stay skippable while the user SID's own deny-only
	// marking is mandatory.
	userEnabled := standard
	userEnabled.userAttributes = 0
	if err := managedPolicyValidateRestrictedSubjectShape(restrictedSpec, userEnabled, caller); err == nil {
		t.Fatal("a restricted token whose user SID is not marked deny-only must be refused")
	}
	// The caller's own SID, when the token carries it as a group, must be deny-only.
	callerAsGroup := standard
	callerAsGroup.groupAttributes = map[string]uint32{
		strings.ToUpper(caller): 0x00000004,
	}
	if err := managedPolicyValidateRestrictedSubjectShape(restrictedSpec, callerAsGroup, caller); err == nil {
		t.Fatal("a restricted token carrying the caller SID as an enabled group must be refused")
	}
	// Administrators present as an enabled group is refused; deny-only is accepted.
	adminEnabled := standard
	adminEnabled.groupAttributes = map[string]uint32{strings.ToUpper(identityTestRestrictedDenyAdminSID): 0x00000004}
	if err := managedPolicyValidateRestrictedSubjectShape(restrictedSpec, adminEnabled, caller); err == nil {
		t.Fatal("a restricted token carrying Administrators as an enabled group must be refused")
	}
	adminDenied := standard
	adminDenied.groupAttributes = map[string]uint32{strings.ToUpper(identityTestRestrictedDenyAdminSID): managedPolicyGroupUseForDenyOnly}
	if err := managedPolicyValidateRestrictedSubjectShape(restrictedSpec, adminDenied, caller); err != nil {
		t.Fatalf("a restricted token carrying Administrators as deny-only must be accepted, got %v", err)
	}
	// A configured deny-only SID that the token carries must be deny-only.
	denySpec := guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted, DenyOnlySIDs: []string{identityTestAuthenticatedUsersSID}}
	if err := managedPolicyValidateRestrictedSubjectShape(denySpec, standard, caller); err == nil {
		t.Fatal("a restricted token whose configured deny-only SID is enabled must be refused")
	}
	denyShape := standard
	denyShape.groupAttributes = map[string]uint32{strings.ToUpper(identityTestAuthenticatedUsersSID): managedPolicyGroupUseForDenyOnly}
	if err := managedPolicyValidateRestrictedSubjectShape(denySpec, denyShape, caller); err != nil {
		t.Fatalf("a restricted token whose configured deny-only SID is deny-only must be accepted, got %v", err)
	}
	// A restricting list outside the expected closed set is still refused.
	wrongList := standard
	wrongList.restrictingSIDs = []string{identityTestRestrictedEveryoneSID}
	if err := managedPolicyValidateRestrictedSubjectShape(restrictedSpec, wrongList, caller); err == nil {
		t.Fatal("a restricted token with a different restricting set must be refused")
	}

	localSID := "S-1-5-21-1111111111-2222222222-3333333333-1001"
	if strings.EqualFold(localSID, caller) {
		localSID = "S-1-5-21-1111111111-2222222222-3333333333-1002"
	}
	localChecker := func(sid string) error {
		if strings.EqualFold(sid, localSID) {
			return nil
		}
		return errors.New("not a local account")
	}
	dedicatedSpec := guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated}
	dedicated := managedPolicySubjectTokenShape{primary: true, userSID: localSID, groupAttributes: map[string]uint32{}}
	if err := managedPolicyValidateDedicatedSubjectShape(dedicatedSpec, dedicated, caller, localChecker); err != nil {
		t.Fatalf("a dedicated token with empty Account and a distinct local account SID must be accepted, got %v", err)
	}
	operatorDedicated := dedicated
	operatorDedicated.userSID = caller
	if err := managedPolicyValidateDedicatedSubjectShape(dedicatedSpec, operatorDedicated, caller, localChecker); err == nil {
		t.Fatal("a dedicated token whose user is the current operator must be refused")
	}
	restrictedDedicated := dedicated
	restrictedDedicated.restrictingSIDs = []string{identityTestRestrictedEveryoneSID}
	if err := managedPolicyValidateDedicatedSubjectShape(dedicatedSpec, restrictedDedicated, caller, localChecker); err == nil {
		t.Fatal("a dedicated token carrying restricting SIDs must be refused")
	}
	nonLocal := func(string) error { return errors.New("not a local account") }
	if err := managedPolicyValidateDedicatedSubjectShape(dedicatedSpec, dedicated, caller, nonLocal); err == nil {
		t.Fatal("a dedicated token whose user is not a local account must be refused")
	}
	pinnedMismatch := managedPolicyValidateDedicatedSubjectShape(
		guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: "pfrail_absent_" + identityTestRandomHex(t, 4)},
		dedicated, caller, localChecker)
	if pinnedMismatch == nil {
		t.Fatal("a dedicated token that does not match the pinned account must be refused")
	}

	// Live-token control: the production-shaped restricted token still binds.
	liveRestricted := identityTestRestrictedToken(t)
	if err := managedPolicyRequireRestrictedSubject(restrictedSpec, liveRestricted); err != nil {
		t.Fatalf("the production-shaped restricted live token must be accepted, got %v", err)
	}
}

// TestManagedPolicySubjectValidationDedicatedEmptyAccountLiveTokenWindows pins the
// live-token half when the host permits a local probe account: a batch-logon token
// of a distinct local account is accepted with an empty spec.Account. The test
// SKIPS when the host cannot create a local account or grant batch logon.
func TestManagedPolicySubjectValidationDedicatedEmptyAccountLiveTokenWindows(t *testing.T) {
	if !identityTestHasElevatedAdmin(t) {
		t.Skipf("%s: the operator token is not an elevated local administrator", skipReasonDedicatedAccount)
	}
	if !identityTestLSAAvailable(t) {
		t.Skipf("%s: the LSA policy cannot be opened", skipReasonDedicatedBatchLogon)
	}
	account := "pfrail_e_" + identityTestRandomHex(t, 5)
	password := identityTestRandomPassword(t)
	identityTestCreateLocalAccount(t, account, password)
	accountSID := identityTestAccountSIDText(t, account)
	identityTestGrantBatchLogon(t, accountSID)
	token := identityTestBatchLogonToken(t, account, password)
	t.Cleanup(func() { _ = token.Close() })
	if err := managedPolicyRequireDedicatedSubject(guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated}, token); err != nil {
		t.Fatalf("a distinct local account's batch-logon token must be accepted with empty Account, got %v", err)
	}
	if err := managedPolicyRequireDedicatedSubject(guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: account}, token); err != nil {
		t.Fatalf("the same token must match its pinned account, got %v", err)
	}
	if err := managedPolicyRequireDedicatedSubject(guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: account + "_x"}, token); err == nil {
		t.Fatal("a pinned account mismatch must be refused")
	}
}

// TestManagedPolicyProofAcceptedForRestrictedSubjectWithoutMutationRightsWindows is
// the POSITIVE case the refusal-only suite was missing: the subject is a restricted
// (managed) identity that can only READ the policy directory and its parent, so the
// proof must ACCEPT and produce a well-formed digest.
//
// The tree has THREE levels on purpose. DELETE on a directory is also granted when
// the directory CONTAINING it grants FILE_DELETE_CHILD, so a probe pair whose
// grandparent still granted the operator full control reported a granted DELETE on
// the parent slot (measured: exactly right 0x00010000 was the single granted right).
// Sealing the temporary root as well removes that path, and keeps the verdict
// turning on the two judged objects.
//
// The last block pins that the verdict follows the SUBJECT: judged as the process
// identity - which keeps full control on both directories - the same observation
// refuses.
func TestManagedPolicyProofAcceptedForRestrictedSubjectWithoutMutationRightsWindows(t *testing.T) {
	root := identityTestProbeRoot(t)
	base := filepath.Join(root, "domain")
	directory := filepath.Join(base, "policy")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatalf("create the probe policy directory: %v", err)
	}
	identityTestSealDirectoryForManagedSubject(t, directory)
	identityTestSealDirectoryForManagedSubject(t, base)
	identityTestSealDirectoryForManagedSubject(t, root)
	policy, policyID, parent, parentID := identityTestBoundDomain(t, directory)
	digest, proofErr := identityTestObserveAs(t, guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}, identityTestRestrictedToken(t), directory, nil)
	if proofErr != nil {
		t.Fatalf("a domain the managed subject can only read must be accepted, got %v", proofErr)
	}
	if !evidence.ValidHash(digest) {
		t.Fatalf("an accepted observation must carry a hash digest, got %q", digest)
	}
	if _, processErr := VerifyManagedAgentCannotWritePolicyDomainHandles(policy, policyID, parent, parentID, nil); !errors.Is(processErr, ErrManagedAgentPolicyWriteProof) {
		t.Fatalf("the same domain judged as the process identity must be refused, got %v", processErr)
	}
}
