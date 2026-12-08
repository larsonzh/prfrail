//go:build windows

package guard

// S2 managed-identity tests, Windows half.
//
// The restricted derivation and the restricted spawn need no elevation: a
// restricted copy of the caller's own primary token is created and passed to
// CreateProcessAsUserW, which does not require SeIncreaseQuotaPrivilege or
// SeAssignPrimaryTokenPrivilege for a restricted version of the calling token
// (T-1; measured on this host). The dedicated SUCCESS face needs an elevated local
// administrator to create a probe account and the LSA capability to grant it
// SeBatchLogonRight; that test SKIPS with a truthful, classified reason on a host
// that cannot produce it.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// Skip reasons are constants so a report can classify them mechanically.
const (
	skipReasonBatchLogon         = "the operator token is not an elevated local administrator (or the LSA is unavailable), so the dedicated success face cannot be produced on this host"
	skipReasonProbeAccountCreate = "a local probe account cannot be created on this host"
)

const (
	tokenElevationInformation = 20 // TokenElevation
)

var (
	identityTestAdvapi32                = syscall.NewLazyDLL("advapi32.dll")
	procIdentityTestGetTokenInformation = identityTestAdvapi32.NewProc("GetTokenInformation")
	procIdentityTestLookupAccountName   = identityTestAdvapi32.NewProc("LookupAccountNameW")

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

const (
	identityTestUserInfoLevel    = 1      // level 1 = USER_INFO_1
	identityTestUserPrivUser     = 1      // USER_PRIV_USER
	identityTestUserScriptFlag   = 0x0001 // UF_SCRIPT
	identityTestNERRUserNotFound = 2221   // NERR_UserNotFound
)

// identityTestHasElevatedAdmin reports whether the operator token is an ELEVATED
// local administrator (T-2): TokenElevation, not the presence of the
// Administrators SID, which a UAC-filtered token carries deny-only. Real
// administrator rights are what NetUserAdd and LsaAddAccountRights need.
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
	ok, _, callErr := procIdentityTestGetTokenInformation.Call(
		uintptr(token),
		uintptr(tokenElevationInformation),
		uintptr(unsafe.Pointer(&elevated)),
		unsafe.Sizeof(elevated),
		uintptr(unsafe.Pointer(&returned)),
	)
	if ok == 0 {
		t.Fatalf("read the token elevation: %v", callErr)
	}
	return elevated != 0
}

// identityTestLSAAvailable reports whether the LSA policy can be opened, which is
// the capability LsaAddAccountRights needs to grant SeBatchLogonRight.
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

// requireSpawnIdentityPrivileges is deliberately gone (T-1): a restricted version
// of the calling token does not need the two spawn privileges, so the restricted
// spawn runs on every Windows host instead of skipping.

// identityTestRandomAccount returns an account name no credential entry can name,
// so the dedicated path is guaranteed to refuse whether the entry is absent or
// pinned to another account.
func identityTestRandomAccount(t *testing.T) string {
	t.Helper()
	buffer := make([]byte, 8)
	if _, err := rand.Read(buffer); err != nil {
		t.Fatalf("generate a probe account name: %v", err)
	}
	return "pfrail_probe_" + hex.EncodeToString(buffer)
}

// identityTestOperatorSIDText renders the user SID of the operator token, which the
// restricted derivation always keeps in its deny-only list.
func identityTestOperatorSIDText(t *testing.T) string {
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
	text, err := managedTokenUserSIDText(token)
	if err != nil {
		t.Fatalf("read the operator SID: %v", err)
	}
	return text
}

// TestDeriveManagedIdentityTokenRestrictedCustomSIDsWindows pins the two opposite
// semantics of the restricted derivation (G-1): the deny-only list is a UNION the
// spec can only add to, while the restricting list is a CLOSED SET the spec cannot
// widen beyond its default trio.
func TestDeriveManagedIdentityTokenRestrictedCustomSIDsWindows(t *testing.T) {
	// Authenticated Users belongs to NEITHER default list, so its presence in the
	// deny-only list can only come from the spec. Users is a legal restricting SID,
	// so naming it again is a no-op the derivation must accept.
	const (
		customDenySID      = "S-1-5-11"     // Authenticated Users
		legalRestrictedSID = "S-1-5-32-545" // Users (already in the default trio)
	)
	caller := identityTestOperatorSIDText(t)
	spec := &ProcessSpec{Identity: ProcessIdentitySpec{
		Kind:           IdentityRestricted,
		DenyOnlySIDs:   []string{customDenySID},
		RestrictedSIDs: []string{legalRestrictedSID},
	}}
	denyTexts, restrictedTexts, err := managedRestrictedSIDLists(spec, caller)
	if err != nil {
		t.Fatalf("resolve the restricted SID lists: %v", err)
	}
	wantDeny := []string{managedRestrictedDenyAdministrators, caller, customDenySID}
	if strings.Join(denyTexts, ",") != strings.Join(wantDeny, ",") {
		t.Fatalf("the deny-only list must be the mandatory entries plus the spec's, want %v, got %v", wantDeny, denyTexts)
	}
	// The restricting list is the default trio plus the (duplicate) legal entry; no
	// entry outside the trio may ever appear.
	allowed := map[string]bool{managedRestrictedEveryone: true, managedRestrictedUsers: true, managedRestrictedLocal: true}
	for _, text := range restrictedTexts {
		if !allowed[text] {
			t.Fatalf("the restricting list must stay inside the closed set, got %v", restrictedTexts)
		}
	}
	for _, want := range []string{managedRestrictedEveryone, managedRestrictedUsers, managedRestrictedLocal} {
		found := false
		for _, text := range restrictedTexts {
			if text == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("the restricting list must keep the mandatory %s, got %v", want, restrictedTexts)
		}
	}
	token, err := deriveManagedIdentityToken(spec)
	if err != nil {
		t.Fatalf("derive the restricted identity token with a legal subset: %v", err)
	}
	if token == 0 {
		t.Fatal("the restricted derivation returned no token")
	}
	defer func() { _ = token.Close() }()
	groups := make(map[string]uint32)
	for _, entry := range identityTestReadTokenGroups(t, token, tokenGroupsInformation) {
		groups[entry.SID] = entry.Attributes
	}
	// Administrators is mandatory and deny-only, and the spec's extra deny-only SID
	// must have reached the token.
	for _, want := range []string{managedRestrictedDenyAdministrators, customDenySID} {
		attributes, ok := groups[want]
		if !ok {
			t.Fatalf("the deny-only list must keep %s alongside the caller-supplied SIDs, got %v", want, groups)
		}
		if attributes&identityTestGroupUseForDenyOnly == 0 {
			t.Fatalf("the %s entry must be deny-only, got attributes 0x%08x", want, attributes)
		}
	}
	restricted := make(map[string]bool)
	for _, entry := range identityTestReadTokenGroups(t, token, tokenRestrictedSidsInformation) {
		restricted[entry.SID] = true
	}
	for _, want := range []string{managedRestrictedEveryone, managedRestrictedUsers, managedRestrictedLocal} {
		if !restricted[want] {
			t.Fatalf("the restricting list must carry %s, got %v", want, restricted)
		}
	}
	// T-5: Windows reports the caller's own SID (the token USER) as deny-only in
	// TokenUser, because it was named in SidsToDisable. The assertion pins that the
	// deny-only half really reached the user SID and not merely a group entry.
	user, userErr := token.GetTokenUser()
	if userErr != nil || user == nil || user.User.Sid == nil {
		t.Fatalf("read the derived token user: %v", userErr)
	}
	if user.User.Attributes&identityTestGroupUseForDenyOnly == 0 {
		t.Fatalf("the derived token user must be deny-only, got attributes 0x%08x", user.User.Attributes)
	}
}

// TestManagedSidAndAttributesDeduplicatesWindows pins the dedupe half of the union:
// a SID that is both mandatory and caller-supplied reaches the token once, compared
// by the canonical rendering rather than by the spelling in the spec.
func TestManagedSidAndAttributesDeduplicatesWindows(t *testing.T) {
	entries, err := managedSidAndAttributes([]string{"S-1-1-0", "S-1-5-11", "S-1-1-0"}, uint32(identityTestGroupUseForDenyOnly))
	if err != nil {
		t.Fatalf("convert the SID texts: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("a duplicate SID must reach the token once, got %d entries", len(entries))
	}
}

// TestDeriveManagedIdentityTokenRestrictedInvalidSIDWindows pins the fail-closed
// half of the derivation: an unparsable text refuses in EITHER list, and a legal-
// looking SID outside the restricting closed set refuses too (G-1).
func TestDeriveManagedIdentityTokenRestrictedInvalidSIDWindows(t *testing.T) {
	for _, testCase := range []struct {
		name string
		spec ProcessIdentitySpec
		text string
	}{
		{name: "deny-only unparsable", spec: ProcessIdentitySpec{Kind: IdentityRestricted, DenyOnlySIDs: []string{"not-a-sid"}}, text: "parse the SID"},
		{name: "restricting unparsable", spec: ProcessIdentitySpec{Kind: IdentityRestricted, RestrictedSIDs: []string{"not-a-sid"}}, text: "parse the SID"},
		{name: "restricting outside the closed set", spec: ProcessIdentitySpec{Kind: IdentityRestricted, RestrictedSIDs: []string{"S-1-5-11"}}, text: "outside the closed set"},
	} {
		token, err := deriveManagedIdentityToken(&ProcessSpec{Identity: testCase.spec})
		if token != 0 {
			_ = token.Close()
			t.Fatalf("%s: an invalid SID produced a token handle %d", testCase.name, token)
		}
		if !errors.Is(err, ErrSpawnOwnership) {
			t.Fatalf("%s: an invalid SID must refuse with ErrSpawnOwnership, got %v", testCase.name, err)
		}
		if !strings.Contains(err.Error(), testCase.text) {
			t.Fatalf("%s: the refusal must name the failing check, want %q, got %v", testCase.name, testCase.text, err)
		}
	}
}

// TestDeriveManagedIdentityTokenCurrentRejectsOptionsWindows pins G-6: a "current"
// spec that carries an account or SID options is malformed and refuses instead of
// silently running as the operator with the options ignored.
func TestDeriveManagedIdentityTokenCurrentRejectsOptionsWindows(t *testing.T) {
	for _, spec := range []ProcessIdentitySpec{
		{Account: "someone"},
		{DenyOnlySIDs: []string{"S-1-5-11"}},
		{RestrictedSIDs: []string{"S-1-1-0"}},
	} {
		token, err := deriveManagedIdentityToken(&ProcessSpec{Identity: spec})
		if token != 0 {
			_ = token.Close()
			t.Fatalf("the current identity with options produced a token handle %d", token)
		}
		if !errors.Is(err, ErrSpawnOwnership) {
			t.Fatalf("a current identity with options must refuse with ErrSpawnOwnership, got %v", err)
		}
	}
}

// TestDeriveManagedIdentityTokenDedicatedRejectsQualifiedAccountWindows pins G-6:
// a dedicated account must be a local short name, so a domain-qualified name or a
// UPN refuses before any credential is read.
func TestDeriveManagedIdentityTokenDedicatedRejectsQualifiedAccountWindows(t *testing.T) {
	for _, account := range []string{`MACHINE\someone`, "someone@example.test"} {
		token, err := deriveManagedIdentityToken(&ProcessSpec{Identity: ProcessIdentitySpec{
			Kind:    IdentityDedicated,
			Account: account,
		}})
		if token != 0 {
			_ = token.Close()
			t.Fatalf("the qualified account %q produced a token handle %d", account, token)
		}
		if !errors.Is(err, ErrSpawnOwnership) {
			t.Fatalf("the qualified account %q must refuse with ErrSpawnOwnership, got %v", account, err)
		}
		if !strings.Contains(err.Error(), "local short name") {
			t.Fatalf("the refusal must name the short-name rule, got %v", err)
		}
	}
}

// TestManagedIdentitySpawnPlanKindBasedWindows pins M-6.1: the spawn branch follows
// the DECLARED kind, and a non-current kind whose derivation produced no handle is
// refused. A value-based branch would have created that child with CreateProcessW
// under the operator's token.
func TestManagedIdentitySpawnPlanKindBasedWindows(t *testing.T) {
	for _, kind := range []IdentityKind{"", IdentityCurrent} {
		usesOperator, err := managedIdentitySpawnPlan(kind, 0)
		if err != nil {
			t.Fatalf("the %q kind must accept the operator's own token, got %v", kind, err)
		}
		if !usesOperator {
			t.Fatalf("the %q kind must select the plain CreateProcessW path", kind)
		}
	}
	for _, kind := range []IdentityKind{IdentityRestricted, IdentityDedicated} {
		usesOperator, err := managedIdentitySpawnPlan(kind, 0)
		if usesOperator {
			t.Fatalf("the %q kind must never fall back to the operator's token", kind)
		}
		if !errors.Is(err, ErrSpawnOwnership) {
			t.Fatalf("the %q kind with no token must refuse with ErrSpawnOwnership, got %v", kind, err)
		}
		if !strings.Contains(err.Error(), "returned no token") {
			t.Fatalf("the refusal must name the empty derivation, got %v", err)
		}
	}
	// The plan reads the handle VALUE only and never dereferences it, so a non-zero
	// value is enough to select the derived path.
	usesOperator, err := managedIdentitySpawnPlan(IdentityRestricted, syscall.Token(1))
	if err != nil {
		t.Fatalf("a derived kind with a token must be accepted, got %v", err)
	}
	if usesOperator {
		t.Fatal("a derived kind with a token must select CreateProcessAsUserW")
	}
}

// TestDeriveManagedIdentityTokenRestrictedWindows pins the B1 derivation: a
// restricted primary token is produced from the operator token with no elevation.
func TestDeriveManagedIdentityTokenRestrictedWindows(t *testing.T) {
	token, err := deriveManagedIdentityToken(&ProcessSpec{Identity: ProcessIdentitySpec{Kind: IdentityRestricted}})
	if err != nil {
		t.Fatalf("derive the restricted identity token: %v", err)
	}
	if token == 0 {
		t.Fatal("the restricted derivation returned no token")
	}
	if err := token.Close(); err != nil {
		t.Fatalf("close the restricted identity token: %v", err)
	}
}

// TestDeriveManagedIdentityTokenRefusesUnsupportedKindsWindows pins the fail-closed
// kinds: appcontainer is enumerated but unsupported in S2, and an unknown kind is
// refused rather than treated as the operator's identity.
func TestDeriveManagedIdentityTokenRefusesUnsupportedKindsWindows(t *testing.T) {
	for _, kind := range []IdentityKind{IdentityAppContainer, IdentityKind("bogus")} {
		token, err := deriveManagedIdentityToken(&ProcessSpec{Identity: ProcessIdentitySpec{Kind: kind}})
		if token != 0 {
			t.Fatalf("kind %q produced a token handle %d", kind, token)
		}
		if !errors.Is(err, ErrSpawnOwnership) {
			t.Fatalf("kind %q must refuse with ErrSpawnOwnership, got %v", kind, err)
		}
	}
	_, err := deriveManagedIdentityToken(&ProcessSpec{Identity: ProcessIdentitySpec{Kind: IdentityAppContainer}})
	if err == nil || !strings.Contains(err.Error(), "appcontainer identity is unsupported in S2") {
		t.Fatalf("the appcontainer refusal must name the S2 limitation, got %v", err)
	}
}

// TestDeriveManagedIdentityTokenDedicatedWithoutCredentialWindows pins the A1
// refusal face: a missing or mismatched credential is ErrSpawnOwnership.
func TestDeriveManagedIdentityTokenDedicatedWithoutCredentialWindows(t *testing.T) {
	token, err := deriveManagedIdentityToken(&ProcessSpec{Identity: ProcessIdentitySpec{
		Kind:    IdentityDedicated,
		Account: identityTestRandomAccount(t),
	}})
	if token != 0 {
		t.Fatalf("a refused dedicated derivation produced a token handle %d", token)
	}
	if !errors.Is(err, ErrSpawnOwnership) {
		t.Fatalf("a refused dedicated derivation must wrap ErrSpawnOwnership, got %v", err)
	}
}

// TestStartManagedDedicatedNeverFallsBackWindows pins the hard rule: when the
// dedicated identity cannot be derived, NO process is created - the spawn does not
// silently run under the operator's token.
func TestStartManagedDedicatedNeverFallsBackWindows(t *testing.T) {
	hookRan := false
	process, err := StartManaged(context.Background(), ProcessSpec{
		Command:  identityTestCommand(),
		Args:     []string{"/c", "exit", "0"},
		Identity: ProcessIdentitySpec{Kind: IdentityDedicated, Account: identityTestRandomAccount(t)},
		OnSpawn: func(context.Context, ProcessIdentity) error {
			hookRan = true
			return nil
		},
	})
	if process != nil {
		t.Fatal("a refused identity derivation must not produce a managed process")
	}
	if !errors.Is(err, ErrSpawnOwnership) {
		t.Fatalf("the refusal must wrap ErrSpawnOwnership, got %v", err)
	}
	if hookRan {
		t.Fatal("the spawn hook must not run when the identity cannot be derived")
	}
}

// TestStartManagedCurrentIdentityZeroValueWindows pins the compatibility path: the
// zero Identity value keeps the plain CreateProcessW spawn.
func TestStartManagedCurrentIdentityZeroValueWindows(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	result, err := RunManaged(ctx, ProcessSpec{
		Command: identityTestCommand(),
		Args:    []string{"/c", "exit", "0"},
	}, 5*time.Second)
	if err != nil {
		t.Fatalf("run the zero-identity spawn: %v", err)
	}
	if !result.Started || result.ExitCode != 0 {
		t.Fatalf("the zero-identity spawn must start and exit 0, got %+v", result)
	}
}

// TestStartManagedRestrictedIdentityWindows pins the CreateProcessAsUserW success
// face on EVERY Windows host (T-1): a restricted copy of the caller's own token is
// created and passed in, which needs neither SeIncreaseQuotaPrivilege nor
// SeAssignPrimaryTokenPrivilege. The job list, the handle list, CREATE_SUSPENDED and
// the stdout wiring are exercised by the same run.
func TestStartManagedRestrictedIdentityWindows(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var stdout strings.Builder
	result, err := RunManaged(ctx, ProcessSpec{
		Command:  identityTestCommand(),
		Args:     []string{"/c", "echo", "restricted-ok"},
		Stdout:   &stdout,
		Identity: ProcessIdentitySpec{Kind: IdentityRestricted},
	}, 5*time.Second)
	if err != nil {
		t.Fatalf("run the restricted-identity spawn: %v", err)
	}
	if !result.Started || result.ExitCode != 0 {
		t.Fatalf("the restricted-identity spawn must start and exit 0, got %+v", result)
	}
	if !strings.Contains(stdout.String(), "restricted-ok") {
		t.Fatalf("the restricted-identity spawn must keep its stdout pipe, got %q", stdout.String())
	}
}

// identityTestCommand returns the command interpreter of this host.
func identityTestCommand() string {
	if comspec := os.Getenv("ComSpec"); comspec != "" {
		return comspec
	}
	return "cmd.exe"
}

// Token information classes, token types, group attributes and credential
// constants the shape assertions read. The standard library exposes none of the
// restricted SID list, so the queries are declared here.
const (
	tokenGroupsInformation          = 2
	tokenTypeInformation            = 8
	tokenRestrictedSidsInformation  = 11
	tokenTypePrimary                = 1
	identityTestGroupUseForDenyOnly = 0x00000010
	credentialTypeGeneric           = 1
	credentialPersistLocalMachine   = 2
)

var (
	procIdentityTestCredWriteW  = identityTestAdvapi32.NewProc("CredWriteW")
	procIdentityTestCredDeleteW = identityTestAdvapi32.NewProc("CredDeleteW")
)

// identityTestSIDAndAttributes mirrors SID_AND_ATTRIBUTES.
type identityTestSIDAndAttributes struct {
	Sid        *syscall.SID
	Attributes uint32
}

// identityTestTokenGroups mirrors TOKEN_GROUPS: a count followed by the array.
type identityTestTokenGroups struct {
	GroupCount uint32
	Groups     [1]identityTestSIDAndAttributes
}

// identityTestGroupEntry is one rendered group. The SID text is materialized while
// the query buffer is still alive, so the entry never points into freed memory.
type identityTestGroupEntry struct {
	SID        string
	Attributes uint32
}

// identityTestReadTokenGroups queries one TOKEN_GROUPS-shaped class and renders it.
func identityTestReadTokenGroups(t *testing.T, token syscall.Token, class uint32) []identityTestGroupEntry {
	t.Helper()
	var size uint32
	_, _, _ = procIdentityTestGetTokenInformation.Call(uintptr(token), uintptr(class), 0, 0, uintptr(unsafe.Pointer(&size)))
	if size == 0 {
		t.Fatalf("size token information class %d", class)
	}
	buffer := make([]byte, size)
	ok, _, callErr := procIdentityTestGetTokenInformation.Call(
		uintptr(token),
		uintptr(class),
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(size),
		uintptr(unsafe.Pointer(&size)),
	)
	if ok == 0 {
		t.Fatalf("read token information class %d: %v", class, callErr)
	}
	header := (*identityTestTokenGroups)(unsafe.Pointer(&buffer[0]))
	if header.GroupCount == 0 {
		return nil
	}
	entries := make([]identityTestGroupEntry, 0, header.GroupCount)
	for _, entry := range unsafe.Slice(&header.Groups[0], header.GroupCount) {
		if entry.Sid == nil {
			continue
		}
		text, err := entry.Sid.String()
		if err != nil {
			t.Fatalf("render a SID of token information class %d: %v", class, err)
		}
		entries = append(entries, identityTestGroupEntry{SID: text, Attributes: entry.Attributes})
	}
	return entries
}

// TestDeriveManagedIdentityTokenRestrictedShapeWindows pins the FORM of the derived
// token, not merely its existence: a primary token whose restricting list is the
// documented Everyone/Users/LOCAL triple and whose Administrators entry is
// deny-only. A derivation that produced an impersonation token, or that silently
// dropped the restricting list, would still spawn - so the shape has to be asserted
// directly instead of inferred from a successful spawn.
func TestDeriveManagedIdentityTokenRestrictedShapeWindows(t *testing.T) {
	token, err := deriveManagedIdentityToken(&ProcessSpec{Identity: ProcessIdentitySpec{Kind: IdentityRestricted}})
	if err != nil {
		t.Fatalf("derive the restricted identity token: %v", err)
	}
	defer func() { _ = token.Close() }()
	var tokenType uint32
	var returned uint32
	ok, _, callErr := procIdentityTestGetTokenInformation.Call(
		uintptr(token),
		uintptr(tokenTypeInformation),
		uintptr(unsafe.Pointer(&tokenType)),
		unsafe.Sizeof(tokenType),
		uintptr(unsafe.Pointer(&returned)),
	)
	if ok == 0 {
		t.Fatalf("read the derived token type: %v", callErr)
	}
	if tokenType != tokenTypePrimary {
		t.Fatalf("the derived token must be a primary token so CreateProcessAsUser accepts it, got type %d", tokenType)
	}
	restricted := make(map[string]bool)
	for _, entry := range identityTestReadTokenGroups(t, token, tokenRestrictedSidsInformation) {
		restricted[entry.SID] = true
	}
	for _, want := range []string{"S-1-1-0", "S-1-5-32-545", "S-1-2-0"} {
		if !restricted[want] {
			t.Fatalf("the restricting list must carry %s, got %v", want, restricted)
		}
	}
	foundAdministrators := false
	for _, entry := range identityTestReadTokenGroups(t, token, tokenGroupsInformation) {
		if entry.SID != "S-1-5-32-544" {
			continue
		}
		foundAdministrators = true
		if entry.Attributes&identityTestGroupUseForDenyOnly == 0 {
			t.Fatalf("the Administrators entry must be deny-only, got attributes 0x%08x", entry.Attributes)
		}
	}
	if !foundAdministrators {
		t.Fatal("the derived token lost its Administrators entry")
	}
	// T-5: the caller's own SID is the token USER and was named in SidsToDisable, so
	// Windows reports it with SE_GROUP_USE_FOR_DENY_ONLY on TokenUser.
	user, userErr := token.GetTokenUser()
	if userErr != nil || user == nil || user.User.Sid == nil {
		t.Fatalf("read the derived token user: %v", userErr)
	}
	if user.User.Attributes&identityTestGroupUseForDenyOnly == 0 {
		t.Fatalf("the derived token user must be deny-only, got attributes 0x%08x", user.User.Attributes)
	}
}

// identityTestWriteCredentialBlob stores a generic credential with EXACTLY the given
// blob bytes and deletes it again at cleanup. CredWriteW copies the buffer before it
// returns, so the caller's slice may be cleared right after this call. The secret is
// never logged and never written to a file.
func identityTestWriteCredentialBlob(t *testing.T, target, account string, blob []byte) {
	t.Helper()
	targetPointer, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		t.Fatalf("encode the probe credential target: %v", err)
	}
	accountPointer, err := syscall.UTF16PtrFromString(account)
	if err != nil {
		t.Fatalf("encode the probe credential account: %v", err)
	}
	record := credentialRecord{
		Type:               credentialTypeGeneric,
		TargetName:         targetPointer,
		CredentialBlobSize: uint32(len(blob)),
		Persist:            credentialPersistLocalMachine,
		UserName:           accountPointer,
	}
	if len(blob) > 0 {
		record.CredentialBlob = (*byte)(unsafe.Pointer(&blob[0]))
	}
	if ok, _, callErr := procIdentityTestCredWriteW.Call(uintptr(unsafe.Pointer(&record)), 0); ok == 0 {
		t.Fatalf("store the probe credential: %v", callErr)
	}
	t.Cleanup(func() {
		// T-5: a credential entry that survives the test is a machine-state leak, so
		// any failure other than "no such entry" fails the test instead of being
		// swallowed.
		if ok, _, callErr := procIdentityTestCredDeleteW.Call(uintptr(unsafe.Pointer(targetPointer)), credentialTypeGeneric, 0); ok == 0 && !errors.Is(callErr, syscall.Errno(1168)) {
			t.Errorf("delete the probe credential %q: %v", target, callErr)
		}
	})
}

// identityTestWriteProbeCredential stores a generic credential for the current
// operator and deletes it again at cleanup. The entry names an account that does
// not exist and carries a random password, which is exactly the face being pinned:
// the credential READ succeeds and the LOGON fails. The secret is never logged and
// never written to a file.
func identityTestWriteProbeCredential(t *testing.T, target, account, password string) {
	t.Helper()
	secret, err := syscall.UTF16FromString(password)
	if err != nil {
		t.Fatalf("encode the probe credential secret: %v", err)
	}
	// The terminator is dropped: the derivation copies the blob and appends its own.
	defer clear(secret)
	identityTestWriteCredentialBlob(t, target, account, unsafe.Slice((*byte)(unsafe.Pointer(&secret[0])), (len(secret)-1)*2))
}

// TestDeriveManagedIdentityTokenDedicatedLogonFailureWindows pins the branch a
// MISSING credential can never reach: the stored credential reads fine, and the
// logon fails because the account it names does not exist. The derivation must
// refuse with ErrSpawnOwnership and must not fall back to the operator's token.
func TestDeriveManagedIdentityTokenDedicatedLogonFailureWindows(t *testing.T) {
	target := "proofrail/probe-" + identityTestRandomAccount(t)
	account := identityTestRandomAccount(t)
	password := "Prf" + identityTestRandomAccount(t) + "!9"
	identityTestWriteProbeCredential(t, target, account, password)
	previous := managedCredentialTarget
	managedCredentialTarget = target
	t.Cleanup(func() { managedCredentialTarget = previous })
	token, err := deriveManagedIdentityToken(&ProcessSpec{Identity: ProcessIdentitySpec{Kind: IdentityDedicated}})
	if token != 0 {
		_ = token.Close()
		t.Fatalf("a refused dedicated derivation produced a token handle %d", token)
	}
	if !errors.Is(err, ErrSpawnOwnership) {
		t.Fatalf("a failed logon must wrap ErrSpawnOwnership, got %v", err)
	}
	if !strings.Contains(err.Error(), "log on the dedicated account") {
		t.Fatalf("the refusal must come from the logon step (the credential read succeeded), got %v", err)
	}
}

// TestDeriveManagedIdentityTokenWipesCredentialBlobWindows pins G-3 mechanically
// (R2-4): the credential blob is zeroed BEFORE CredFree releases it. The derivation
// is driven down a path that reads a REAL credential and fails at the logon, so the
// deferred wipe runs; the capture seam observes the buffer after the clear, and the
// captured copy must be all zero at the original length.
func TestDeriveManagedIdentityTokenWipesCredentialBlobWindows(t *testing.T) {
	target := "proofrail/probe-" + identityTestRandomAccount(t)
	account := identityTestRandomAccount(t)
	password := "Prf" + identityTestRandomAccount(t) + "!9"
	identityTestWriteProbeCredential(t, target, account, password)
	previousTarget := managedCredentialTarget
	managedCredentialTarget = target
	t.Cleanup(func() { managedCredentialTarget = previousTarget })
	var captured []byte
	previousHook := managedCredentialWipeHook
	managedCredentialWipeHook = func(blob []byte) {
		captured = append([]byte(nil), blob...)
	}
	// Reset the seam to its production value (nil) after the test.
	t.Cleanup(func() { managedCredentialWipeHook = previousHook })

	if token, err := deriveManagedIdentityToken(&ProcessSpec{Identity: ProcessIdentitySpec{Kind: IdentityDedicated}}); token != 0 || err == nil {
		if token != 0 {
			_ = token.Close()
		}
		t.Fatalf("the probe credential must fail the logon, got token %d, err %v", token, err)
	}
	units, err := syscall.UTF16FromString(password)
	if err != nil {
		t.Fatalf("encode the probe password: %v", err)
	}
	wantLength := (len(units) - 1) * 2 // the blob has no terminator
	if len(captured) != wantLength {
		t.Fatalf("the wipe hook must observe the whole %d-byte blob, got %d bytes", wantLength, len(captured))
	}
	for index, value := range captured {
		if value != 0 {
			t.Fatalf("the credential blob must be fully zeroed before CredFree, byte %d is 0x%02x", index, value)
		}
	}
}

// TestDeriveManagedIdentityTokenDedicatedAccountPinMismatchWindows pins the PIN
// branch: the stored credential reads and carries a usable secret, but it names an
// account other than the pinned one, so the derivation refuses BEFORE any logon.
func TestDeriveManagedIdentityTokenDedicatedAccountPinMismatchWindows(t *testing.T) {
	target := "proofrail/probe-" + identityTestRandomAccount(t)
	stored := identityTestRandomAccount(t)
	identityTestWriteProbeCredential(t, target, stored, "Prf"+identityTestRandomAccount(t)+"!9")
	previous := managedCredentialTarget
	managedCredentialTarget = target
	t.Cleanup(func() { managedCredentialTarget = previous })
	token, err := deriveManagedIdentityToken(&ProcessSpec{Identity: ProcessIdentitySpec{
		Kind:    IdentityDedicated,
		Account: identityTestRandomAccount(t),
	}})
	if token != 0 {
		_ = token.Close()
		t.Fatalf("a pin mismatch produced a token handle %d", token)
	}
	if !errors.Is(err, ErrSpawnOwnership) {
		t.Fatalf("a pin mismatch must wrap ErrSpawnOwnership, got %v", err)
	}
	if !strings.Contains(err.Error(), "names a different account") {
		t.Fatalf("the refusal must come from the pin check (the credential read succeeded), got %v", err)
	}
	if strings.Contains(err.Error(), "log on the dedicated account") {
		t.Fatalf("the pin check must run before the logon, got %v", err)
	}
}

// TestDeriveManagedIdentityTokenDedicatedUnusableSecretWindows pins the SECRET
// branch: the stored credential names the pinned account but its blob is not a
// UTF-16 string, so the derivation refuses instead of logging on with a mangled
// password. The odd byte count is stored verbatim by CredWriteW, which is what makes
// the branch reachable without an empty blob (the same predicate also covers a zero
// size).
func TestDeriveManagedIdentityTokenDedicatedUnusableSecretWindows(t *testing.T) {
	target := "proofrail/probe-" + identityTestRandomAccount(t)
	account := identityTestRandomAccount(t)
	identityTestWriteCredentialBlob(t, target, account, []byte{'A', 0x00, 'B'})
	previous := managedCredentialTarget
	managedCredentialTarget = target
	t.Cleanup(func() { managedCredentialTarget = previous })
	token, err := deriveManagedIdentityToken(&ProcessSpec{Identity: ProcessIdentitySpec{
		Kind:    IdentityDedicated,
		Account: account,
	}})
	if token != 0 {
		_ = token.Close()
		t.Fatalf("an unusable secret produced a token handle %d", token)
	}
	if !errors.Is(err, ErrSpawnOwnership) {
		t.Fatalf("an unusable secret must wrap ErrSpawnOwnership, got %v", err)
	}
	if !strings.Contains(err.Error(), "no usable secret") {
		t.Fatalf("the refusal must come from the secret check, got %v", err)
	}
}

// TestManagedCredentialPasswordWindows pins the decoding rules G-3 introduced: the
// blob is read as little-endian UTF-16 units (never through a *uint16 cast), an odd
// byte count refuses, and an embedded NUL refuses because LogonUserW would use a
// PREFIX of the stored secret.
func TestManagedCredentialPasswordWindows(t *testing.T) {
	password, err := managedCredentialPassword([]byte{'P', 0, 'w', 0, '!', 0})
	if err != nil {
		t.Fatalf("decode a valid blob: %v", err)
	}
	if got := syscall.UTF16ToString(password); got != "Pw!" {
		t.Fatalf("decode a valid blob: want %q, got %q", "Pw!", got)
	}
	for _, blob := range [][]byte{
		{'A'},
		{'P', 0, 0, 0, 'w', 0},
	} {
		if _, err := managedCredentialPassword(blob); !errors.Is(err, ErrSpawnOwnership) || !strings.Contains(err.Error(), "no usable secret") {
			t.Fatalf("the blob %v must refuse with a no-usable-secret error, got %v", blob, err)
		}
	}
}

// identityTestProbeSuffix returns a short random suffix that keeps a probe account
// name inside the 20-unit SAM account name limit.
func identityTestProbeSuffix(t *testing.T) string {
	t.Helper()
	buffer := make([]byte, 5)
	if _, err := rand.Read(buffer); err != nil {
		t.Fatalf("generate a probe suffix: %v", err)
	}
	return hex.EncodeToString(buffer)
}

// identityTestRandomPassword returns a password that satisfies the default
// complexity policy. It lives in memory only, is never logged and is never written
// to a file.
func identityTestRandomPassword(t *testing.T) string {
	t.Helper()
	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		t.Fatalf("generate a probe password: %v", err)
	}
	return "Prf" + hex.EncodeToString(buffer) + "!9"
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
		t.Skipf("%s: NetUserAdd returned %d (parameter %d)", skipReasonProbeAccountCreate, status, parameter)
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
		t.Fatalf("the probe account SID cannot be sized")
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
		t.Fatalf("lookup the probe account SID: %v", callErr)
	}
	text, err := (*syscall.SID)(unsafe.Pointer(&sidBuffer[0])).String()
	if err != nil {
		t.Fatalf("render the probe account SID: %v", err)
	}
	return text
}

// The LSA primitives the batch-logon grant needs. SeBatchLogonRight is an ACCOUNT
// right stored in the LSA database, not a token privilege, so LookupPrivilegeValueW
// can never resolve it (it fails with 1313) - the previous gate was therefore dead
// code (T-2).
const identityTestPolicyAllAccess = 0x00F0FFF

const identityTestBatchLogonRight = "SeBatchLogonRight"

var (
	procIdentityTestLsaOpenPolicy          = identityTestAdvapi32.NewProc("LsaOpenPolicy")
	procIdentityTestLsaAddAccountRights    = identityTestAdvapi32.NewProc("LsaAddAccountRights")
	procIdentityTestLsaRemoveAccountRights = identityTestAdvapi32.NewProc("LsaRemoveAccountRights")
	procIdentityTestLsaClose               = identityTestAdvapi32.NewProc("LsaClose")
)

// identityTestLSAObjectAttributes mirrors LSA_OBJECT_ATTRIBUTES.
type identityTestLSAObjectAttributes struct {
	Length                   uint32
	RootDirectory            syscall.Handle
	ObjectName               *identityTestLSAUnicodeString
	Attributes               uint32
	SecurityDescriptor       *byte
	SecurityQualityOfService *byte
}

// identityTestLSAUnicodeString mirrors LSA_UNICODE_STRING.
type identityTestLSAUnicodeString struct {
	Length        uint16
	MaximumLength uint16
	Buffer        *uint16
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

// identityTestGrantBatchLogon grants SeBatchLogonRight to the probe account and
// registers its removal (T-4). t.Cleanup is LIFO, so the removal runs before the
// account deletion that identityTestCreateLocalAccount registered earlier.
func identityTestGrantBatchLogon(t *testing.T, sidText string) {
	t.Helper()
	attributes := identityTestLSAObjectAttributes{Length: uint32(unsafe.Sizeof(identityTestLSAObjectAttributes{}))}
	var policy syscall.Handle
	if status, _, _ := procIdentityTestLsaOpenPolicy.Call(0, uintptr(unsafe.Pointer(&attributes)), uintptr(identityTestPolicyAllAccess), uintptr(unsafe.Pointer(&policy))); status != 0 {
		t.Skipf("%s: LsaOpenPolicy returned 0x%x", skipReasonBatchLogon, status)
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
		t.Skipf("%s: LsaAddAccountRights returned 0x%x", skipReasonBatchLogon, status)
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

// TestDeriveManagedIdentityTokenDedicatedSuccessWindows pins the dedicated SUCCESS
// face: a real credential entry for a real local account yields a non-zero primary
// token whose user SID is that account. It needs REAL administrator rights (to
// create the account) and the LSA capability (to grant SeBatchLogonRight), so a
// host without them SKIPS with a classified reason instead of asserting a success it
// cannot produce.
func TestDeriveManagedIdentityTokenDedicatedSuccessWindows(t *testing.T) {
	if !identityTestHasElevatedAdmin(t) {
		t.Skipf("%s", skipReasonBatchLogon)
	}
	if !identityTestLSAAvailable(t) {
		t.Skipf("%s: the LSA policy cannot be opened", skipReasonBatchLogon)
	}
	account := "pfrail_t_" + identityTestProbeSuffix(t)
	password := identityTestRandomPassword(t)
	// Machine-state cleanup order (T-4): t.Cleanup is LIFO, so registrations are the
	// REVERSE of the contract execution order
	// (LsaRemoveAccountRights -> NetUserDel -> CredDeleteW). The credential entry is
	// therefore written - and its deletion registered - FIRST, the account deletion
	// second and the LSA right removal LAST, so the credential outlives the account it
	// names instead of disappearing before it.
	target := "proofrail/probe-" + identityTestRandomAccount(t)
	previous := managedCredentialTarget
	managedCredentialTarget = target
	// The seam reset is registered before all machine-state deletions, so it runs
	// outermost and never between them.
	t.Cleanup(func() { managedCredentialTarget = previous })
	identityTestWriteProbeCredential(t, target, account, password)
	identityTestCreateLocalAccount(t, account, password)
	accountSID := identityTestAccountSIDText(t, account)
	identityTestGrantBatchLogon(t, accountSID)
	token, err := deriveManagedIdentityToken(&ProcessSpec{Identity: ProcessIdentitySpec{
		Kind:    IdentityDedicated,
		Account: account,
	}})
	if err != nil {
		t.Fatalf("derive the dedicated identity token from a stored credential: %v", err)
	}
	if token == 0 {
		t.Fatal("the dedicated derivation returned no token")
	}
	defer func() { _ = token.Close() }()
	derivedSID, err := managedTokenUserSIDText(token)
	if err != nil {
		t.Fatalf("read the derived token user: %v", err)
	}
	if derivedSID != accountSID {
		t.Fatalf("the derived token must belong to the dedicated account %s, got %s", accountSID, derivedSID)
	}
}
