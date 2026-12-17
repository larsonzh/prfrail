//go:build windows

package adapters

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"testing"
)

// TestManagedPolicyLocalAccountValidationShapeWindows pins P127 r6 finding 3:
// the local account proof is bounded to the local SAM account domain. The LSA
// domain facts and both lookups are injected, so every refusal branch is driven
// without creating a domain account on the host.
func TestManagedPolicyLocalAccountValidationShapeWindows(t *testing.T) {
	const (
		localDomainName = "LOCALHOST"
		localDomainSID  = "S-1-5-21-1111111111-2222222222-3333333333"
		localSID        = localDomainSID + "-1001"
	)
	okLookup := func(*syscall.SID) (string, string, uint32, error) {
		return "probeuser", localDomainName, managedPolicySidTypeUser, nil
	}
	okResolve := func(string) (string, error) { return localSID, nil }

	if err := managedPolicyValidateLocalAccountSID(localSID, localDomainName, localDomainSID, okLookup, okResolve); err != nil {
		t.Fatalf("a matching local account SID must be accepted, got %v", err)
	}
	// A domain-account-shaped SID that resolves (through the fake lookup) to a
	// domain account must be refused: the account-domain prefix is not the local
	// SAM domain SID.
	domainSID := "S-1-5-21-4444444444-5555555555-6666666666-1001"
	domainLookup := func(*syscall.SID) (string, string, uint32, error) {
		return "domainuser", "CORPDOM", managedPolicySidTypeUser, nil
	}
	if err := managedPolicyValidateLocalAccountSID(domainSID, localDomainName, localDomainSID, domainLookup, okResolve); err == nil {
		t.Fatal("a resolvable domain-account-shaped SID outside the local SAM domain must be refused")
	} else if !strings.Contains(err.Error(), "local account domain") {
		t.Fatalf("the domain-SID refusal must name the local account domain, got %v", err)
	}
	groupLookup := func(*syscall.SID) (string, string, uint32, error) {
		return "probegroup", localDomainName, 2, nil // SidTypeGroup
	}
	if err := managedPolicyValidateLocalAccountSID(localSID, localDomainName, localDomainSID, groupLookup, okResolve); err == nil {
		t.Fatal("a local SID resolving to a non-user account type must be refused")
	}
	foreignDomainLookup := func(*syscall.SID) (string, string, uint32, error) {
		return "probeuser", "OTHERDOM", managedPolicySidTypeUser, nil
	}
	if err := managedPolicyValidateLocalAccountSID(localSID, localDomainName, localDomainSID, foreignDomainLookup, okResolve); err == nil {
		t.Fatal("a local-domain SID resolving to a foreign domain name must be refused")
	}
	emptyNameLookup := func(*syscall.SID) (string, string, uint32, error) {
		return " ", localDomainName, managedPolicySidTypeUser, nil
	}
	if err := managedPolicyValidateLocalAccountSID(localSID, localDomainName, localDomainSID, emptyNameLookup, okResolve); err == nil {
		t.Fatal("a SID resolving to an empty account name must be refused")
	}
	lookupErr := func(*syscall.SID) (string, string, uint32, error) {
		return "", "", 0, errors.New("no such account")
	}
	if err := managedPolicyValidateLocalAccountSID(localSID, localDomainName, localDomainSID, lookupErr, okResolve); err == nil {
		t.Fatal("a SID that fails the local lookup must be refused")
	}
	// The round-trip must resolve back to the SAME SID on the local domain.
	otherSIDResolve := func(string) (string, error) { return localDomainSID + "-1002", nil }
	if err := managedPolicyValidateLocalAccountSID(localSID, localDomainName, localDomainSID, okLookup, otherSIDResolve); err == nil {
		t.Fatal("a name round-trip resolving to another SID must be refused")
	}
	resolveErr := func(string) (string, error) { return "", errors.New("round-trip lookup failed") }
	if err := managedPolicyValidateLocalAccountSID(localSID, localDomainName, localDomainSID, okLookup, resolveErr); err == nil {
		t.Fatal("a failed name round-trip must be refused")
	}
	// The round-trip must be qualified with the local account domain name.
	var qualified string
	recordingResolve := func(account string) (string, error) {
		qualified = account
		return localSID, nil
	}
	if err := managedPolicyValidateLocalAccountSID(localSID, localDomainName, localDomainSID, okLookup, recordingResolve); err != nil {
		t.Fatalf("the qualified round-trip must be accepted, got %v", err)
	}
	wantQualified := localDomainName + `\probeuser`
	if qualified != wantQualified {
		t.Fatalf("the round-trip lookup must be qualified with the local account domain %q, got %q", wantQualified, qualified)
	}
	// A non-account SID shape refuses before any lookup.
	for _, bad := range []string{"S-1-5-32-544", "not-a-sid"} {
		lookupCalled := false
		unusedLookup := func(*syscall.SID) (string, string, uint32, error) {
			lookupCalled = true
			return "probeuser", localDomainName, managedPolicySidTypeUser, nil
		}
		if err := managedPolicyValidateLocalAccountSID(bad, localDomainName, localDomainSID, unusedLookup, okResolve); err == nil {
			t.Fatalf("the non-account SID %q must be refused", bad)
		}
		if lookupCalled {
			t.Fatalf("the non-account SID %q must be refused before any lookup", bad)
		}
	}
}

// TestManagedPolicyLocalAccountDomainAndSyntheticSIDWindows exercises the live
// machine account domain (the machine SID from the local SAM, P127 r8) on the
// host: the synthetic domain account SID is not in the local SAM domain and is
// refused even though it carries the S-1-5-21- prefix; the caller's SID is
// accepted when the host account is a local account.
func TestManagedPolicyLocalAccountDomainAndSyntheticSIDWindows(t *testing.T) {
	localDomainName, localDomainSID, err := managedPolicyLocalAccountDomain()
	if err != nil {
		t.Fatalf("read the local account domain: %v", err)
	}
	if strings.TrimSpace(localDomainName) == "" || strings.TrimSpace(localDomainSID) == "" {
		t.Fatalf("the local account domain must carry a name and a SID, got %q / %q", localDomainName, localDomainSID)
	}
	if !strings.HasPrefix(strings.ToUpper(localDomainSID), "S-1-5-21-") {
		t.Fatalf("the local account domain SID %q must be a S-1-5-21 SID", localDomainSID)
	}
	synthetic := "S-1-5-21-1-2-3-1001"
	if strings.EqualFold(synthetic, localDomainSID+"-1001") {
		synthetic = "S-1-5-21-4-5-6-1001"
	}
	if err := managedPolicyRequireLocalAccountSID(synthetic); err == nil {
		t.Fatalf("the synthetic domain account SID %q must be refused", synthetic)
	} else if !strings.Contains(err.Error(), "local account domain") {
		t.Fatalf("the synthetic SID refusal must name the local account domain, got %v", err)
	}

	callerSID, err := installSourceCurrentUserSIDText()
	if err != nil {
		t.Fatalf("read the caller SID: %v", err)
	}
	callerDomainSID, err := managedPolicySIDDomainText(callerSID)
	if err != nil {
		t.Fatalf("derive the caller account domain: %v", err)
	}
	if !strings.EqualFold(callerDomainSID, localDomainSID) {
		t.Skipf("the operator %s is not a local account on this host, so the live local-account acceptance path cannot be exercised", callerSID)
	}
	if err := managedPolicyRequireLocalAccountSID(callerSID); err != nil {
		t.Fatalf("the local operator account %s must be accepted, got %v", callerSID, err)
	}
	// A SID in the local domain that names no account must be refused as well.
	absent := fmt.Sprintf("%s-4294967294", localDomainSID)
	if absent == callerSID {
		t.Fatal("the synthetic local SID collided with the caller SID")
	}
	if err := managedPolicyRequireLocalAccountSID(absent); err == nil {
		t.Fatalf("a local-domain SID naming no account (%s) must be refused", absent)
	}
}

// TestManagedPolicyJoinStatusCarriesLocalSAMWindows pins the machine-SID ownership
// boundary against the REAL NETSETUP_JOIN_STATUS enum (P127 r9). LMJoin.h defines
// exactly four members - UnknownStatus=0, Unjoined=1, WorkgroupName=2,
// DomainName=3 - and no domain-controller status: a DC reports NetSetupDomainName
// and is refused by the DsRole machine-role gate instead. A domain member
// (workstation or member server) keeps a local SAM, so NetSetupDomainName is
// accepted here; the unknown status and every value outside the enum refuse
// (fail-closed).
func TestManagedPolicyJoinStatusCarriesLocalSAMWindows(t *testing.T) {
	for _, status := range []uint32{
		managedPolicyNetSetupUnjoined,
		managedPolicyNetSetupWorkgroupName,
		managedPolicyNetSetupDomainName,
	} {
		if !managedPolicyJoinStatusCarriesLocalSAM(status) {
			t.Fatalf("the join status %d must admit the local SAM account proof", status)
		}
	}
	for _, status := range []uint32{
		managedPolicyNetSetupUnknownStatus,
		4, // outside NETSETUP_JOIN_STATUS (0..3)
		5,
		0xFFFFFFFF,
	} {
		if managedPolicyJoinStatusCarriesLocalSAM(status) {
			t.Fatalf("the join status %d must refuse the local SAM account proof (fail-closed)", status)
		}
	}
}

// TestManagedPolicyMachineRoleCarriesLocalSAMWindows pins the documented
// DSROLE_MACHINE_ROLE domain (DsRole.h): only the four non-DC roles leave a local
// SAM whose account domain SID is the machine SID; both domain-controller roles
// (Backup DC=4, Primary DC=5) and every value outside the enum refuse
// (fail-closed).
func TestManagedPolicyMachineRoleCarriesLocalSAMWindows(t *testing.T) {
	for _, role := range []uint32{
		managedPolicyMachineRoleStandaloneWorkstation,
		managedPolicyMachineRoleMemberWorkstation,
		managedPolicyMachineRoleStandaloneServer,
		managedPolicyMachineRoleMemberServer,
	} {
		if !managedPolicyMachineRoleCarriesLocalSAM(role) {
			t.Fatalf("the machine role %d (non-DC) must admit the local SAM account proof", role)
		}
	}
	for _, role := range []uint32{
		managedPolicyMachineRoleBackupDomainController,
		managedPolicyMachineRolePrimaryDomainController,
		6, // outside DSROLE_MACHINE_ROLE (0..5)
		42,
		0xFFFFFFFF,
	} {
		if managedPolicyMachineRoleCarriesLocalSAM(role) {
			t.Fatalf("the machine role %d must refuse the local SAM account proof (fail-closed)", role)
		}
	}
}

// TestManagedPolicyLocalAccountDomainDomainControllerGateWindows pins the M2
// domain-controller gate end to end through the pure seams (P127 r9): both DC
// roles, every unknown role and a failed role read refuse the local-account proof,
// and - the residual the finding calls out - the refusal happens BEFORE the SAM
// enumeration, because on a DC the local SAM is the AD database and enumerating
// it would return the domain SID as the "machine SID". A domain-member
// workstation is still admitted through the local-SAM path.
func TestManagedPolicyLocalAccountDomainDomainControllerGateWindows(t *testing.T) {
	restoreRole := managedPolicyMachineRoleFn
	restoreJoin := managedPolicyNetJoinStatusFn
	restoreSAM := managedPolicyMachineSIDFromLocalSAMFn
	defer func() {
		managedPolicyMachineRoleFn = restoreRole
		managedPolicyNetJoinStatusFn = restoreJoin
		managedPolicyMachineSIDFromLocalSAMFn = restoreSAM
	}()

	refusingSAM := func(samRead *bool) func() (string, error) {
		return func() (string, error) {
			*samRead = true
			return "", errors.New("the SAM enumeration must not run after the gate refused")
		}
	}

	for _, role := range []uint32{
		managedPolicyMachineRoleBackupDomainController,
		managedPolicyMachineRolePrimaryDomainController,
		6, // outside DSROLE_MACHINE_ROLE (0..5)
		0xFFFFFFFF,
	} {
		samRead := false
		managedPolicyMachineRoleFn = func() (uint32, error) { return role, nil }
		managedPolicyNetJoinStatusFn = func() (uint32, error) { return managedPolicyNetSetupDomainName, nil }
		managedPolicyMachineSIDFromLocalSAMFn = refusingSAM(&samRead)
		_, _, err := managedPolicyLocalAccountDomain()
		if err == nil {
			t.Fatalf("the machine role %d must refuse the local SAM proof (fail-closed)", role)
		}
		if !strings.Contains(err.Error(), "role") {
			t.Fatalf("the machine role %d refusal must name the role, got %v", role, err)
		}
		if samRead {
			t.Fatalf("the machine role %d refusal must happen before the SAM enumeration", role)
		}
	}

	samRead := false
	managedPolicyMachineRoleFn = func() (uint32, error) { return 0, errors.New("role query failed") }
	managedPolicyNetJoinStatusFn = func() (uint32, error) { return managedPolicyNetSetupDomainName, nil }
	managedPolicyMachineSIDFromLocalSAMFn = refusingSAM(&samRead)
	if _, _, err := managedPolicyLocalAccountDomain(); err == nil {
		t.Fatal("a failed machine role read must refuse the local SAM proof")
	}
	if samRead {
		t.Fatal("a failed machine role read must refuse before the SAM enumeration")
	}

	samRead = false
	managedPolicyMachineRoleFn = func() (uint32, error) { return managedPolicyMachineRoleMemberWorkstation, nil }
	managedPolicyNetJoinStatusFn = func() (uint32, error) { return managedPolicyNetSetupDomainName, nil }
	managedPolicyMachineSIDFromLocalSAMFn = func() (string, error) {
		samRead = true
		return "S-1-5-21-11-22-33", nil
	}
	name, sid, err := managedPolicyLocalAccountDomain()
	if err != nil {
		t.Fatalf("a domain-member workstation must admit the local SAM proof, got %v", err)
	}
	if !samRead {
		t.Fatal("the admitted machine role must reach the SAM enumeration")
	}
	if strings.TrimSpace(name) == "" || sid != "S-1-5-21-11-22-33" {
		t.Fatalf("the local account domain must be the machine name and the SAM-derived SID, got %q / %q", name, sid)
	}

	samRead = false
	managedPolicyNetJoinStatusFn = func() (uint32, error) { return 7, nil } // outside NETSETUP_JOIN_STATUS (0..3)
	managedPolicyMachineSIDFromLocalSAMFn = refusingSAM(&samRead)
	if _, _, err := managedPolicyLocalAccountDomain(); err == nil {
		t.Fatal("a join status outside NETSETUP_JOIN_STATUS must refuse")
	}
	if samRead {
		t.Fatal("the join-status refusal must happen before the SAM enumeration")
	}
}

// TestManagedPolicyUTF16ZTextBoundedReadWindows pins the bounded UTF-16 read
// (P127 r9 Low): the pure read stops at the first terminator inside the
// allocation bound and refuses a buffer with no terminator instead of reading
// past it, and the live VirtualQuery-bound read decodes a plain Go buffer (an
// independent check of the MEMORY_BASIC_INFORMATION layout on this host).
func TestManagedPolicyUTF16ZTextBoundedReadWindows(t *testing.T) {
	terminated := make([]uint16, 8)
	copy(terminated, []uint16{'o', 'k', 0, 'x', 'y'})
	text, err := managedPolicyUTF16ZTextFromBuffer(terminated)
	if err != nil {
		t.Fatalf("a terminated buffer must decode, got %v", err)
	}
	if text != "ok" {
		t.Fatalf("the bounded read must stop at the terminator, got %q", text)
	}
	if text, err := managedPolicyUTF16ZTextFromBuffer([]uint16{'e', 'd', 0}); err != nil || text != "ed" {
		t.Fatalf("a terminator on the last unit must decode, got %q / %v", text, err)
	}
	for _, unterminated := range [][]uint16{{}, {'a', 'b'}} {
		if _, err := managedPolicyUTF16ZTextFromBuffer(unterminated); err == nil {
			t.Fatalf("a %d-unit buffer with no terminator must refuse instead of reading past the bound", len(unterminated))
		}
	}

	live := []uint16{'l', 'i', 'v', 'e', 'n', 'a', 'm', 'e', 0, 'j', 'u', 'n', 'k'}
	liveText, err := managedPolicyUTF16ZText(&live[0])
	if err != nil {
		t.Fatalf("the VirtualQuery-bounded read must decode a live buffer, got %v", err)
	}
	if liveText != "livename" {
		t.Fatalf("the live bounded read must stop at the terminator, got %q", liveText)
	}
	if _, err := managedPolicyUTF16ZText(nil); err == nil {
		t.Fatal("a nil string pointer must refuse")
	}
}

// TestManagedPolicyLocalAccountMachineSIDOwnershipWindows pins the M2 machine SID
// ownership test end to end: the live machine SID (read from the local SAM, never
// from the LSA account-domain query) is the authority. A domain-controller-shaped
// account - a SID whose account-domain prefix equals a synthetic PRIMARY domain
// SID different from the machine SID, resolving like a domain user - is refused
// even though PolicyAccountDomainInformation would have reported that primary
// domain; a local-account-shaped SID in the machine SID domain is accepted; and a
// SID no lookup can resolve is refused.
func TestManagedPolicyLocalAccountMachineSIDOwnershipWindows(t *testing.T) {
	localDomainName, machineSID, err := managedPolicyLocalAccountDomain()
	if err != nil {
		t.Fatalf("read the local machine account domain: %v", err)
	}
	if !strings.HasPrefix(strings.ToUpper(machineSID), "S-1-5-21-") {
		t.Fatalf("the machine SID %q must be a S-1-5-21 account domain SID", machineSID)
	}

	// Domain-controller-shaped boundary: a SID in a synthetic primary domain that
	// is NOT the machine SID, resolving as a domain user on the local lookup.
	primaryDomainSID := "S-1-5-21-7777777777-8888888888-9999999999"
	if strings.EqualFold(primaryDomainSID, machineSID) {
		t.Fatalf("the synthetic primary domain collided with the machine SID %q", machineSID)
	}
	domainAccount := primaryDomainSID + "-1111"
	domainLookup := func(*syscall.SID) (string, string, uint32, error) {
		return "domainuser", "CORPDOM", managedPolicySidTypeUser, nil
	}
	domainResolve := func(string) (string, error) { return domainAccount, nil }
	if err := managedPolicyValidateLocalAccountSID(domainAccount, localDomainName, machineSID, domainLookup, domainResolve); err == nil {
		t.Fatal("a same-primary-domain account SID outside the machine SID domain must be refused")
	} else if !strings.Contains(err.Error(), "local account domain") {
		t.Fatalf("the domain-account refusal must name the local account domain, got %v", err)
	}

	// Local account shape in the machine SID domain: accepted.
	localAccount := machineSID + "-1001"
	okLookup := func(*syscall.SID) (string, string, uint32, error) {
		return "probeuser", localDomainName, managedPolicySidTypeUser, nil
	}
	okResolve := func(string) (string, error) { return localAccount, nil }
	if err := managedPolicyValidateLocalAccountSID(localAccount, localDomainName, machineSID, okLookup, okResolve); err != nil {
		t.Fatalf("a local account in the machine SID domain must be accepted, got %v", err)
	}

	// Unresolvable SID: refused.
	unresolvableLookup := func(*syscall.SID) (string, string, uint32, error) {
		return "", "", 0, errors.New("no such account")
	}
	if err := managedPolicyValidateLocalAccountSID(localAccount, localDomainName, machineSID, unresolvableLookup, okResolve); err == nil {
		t.Fatal("a SID that cannot be resolved must be refused")
	}
}
