//go:build windows

package adapters

// F01, Windows half: the managed agent runs under this process's token, so the
// proof is "can THIS token obtain any mutation right on the policy directory".
//
// The probe is the T3 primitive family reused verbatim: one CreateFile per right
// per object (installSourceMutationAccess with the full directory table), so a
// directory that grants just one right - FILE_DELETE_CHILD alone, WRITE_DAC
// alone - is refused instead of being averaged away by a merged mask. A granted
// handle is closed immediately and nothing is written, so the probe leaves no
// footprint; only ERROR_ACCESS_DENIED counts as a denial and every other failure
// refuses.
//
// The directory is opened AS ITSELF first: a reparse point would make the name
// the kernel walks differ from the object that was judged.

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"github.com/larsonzh/prfrail/internal/evidence"
	"github.com/larsonzh/prfrail/internal/guard"
)

// managedPolicyProbeToken is the subject seam of the observation. Zero means "the
// operator's own identity", which is what every production assembly passes: the
// managed identity is still the operator's in S2 production wiring. A test may
// inject a ready-made token (a restricted one, or a dedicated logon token) to prove
// the observation follows the identity the managed agent actually runs under.
//
// A non-zero subject is IMPERSONATED for the whole per-right probe loop, so the
// access checks are answered by the kernel for that identity. If the impersonation
// cannot be established (or reverted) the proof REFUSES; it never falls back to the
// process identity, because a fallback would silently answer for the wrong subject.
// test seam; production value unchanged; documented at slice closeout
var managedPolicyProbeToken syscall.Token

// setManagedPolicyProbeTokenForTest installs the subject seam and returns the
// function that restores the previous value. It exists so a test can drive the
// observation without touching production wiring.
func setManagedPolicyProbeTokenForTest(token syscall.Token) func() {
	previous := managedPolicyProbeToken
	managedPolicyProbeToken = token
	return func() { managedPolicyProbeToken = previous }
}

// The impersonation constants of the observation half.
const (
	managedSecurityImpersonation = 2 // SecurityImpersonation
	managedTokenImpersonation    = 2 // TokenImpersonation
	// tokenImpersonationLevelInformation is the TokenImpersonationLevel class; the
	// value it yields is a SECURITY_IMPERSONATION_LEVEL (0 anonymous .. 3 delegation).
	tokenImpersonationLevelInformation = 9
)

// managedAgentPolicyDomainWriteProofSlots is the Windows half of F01 (design rev
// 3 section 1) with the fixed four-slot vector of design rev 4 section 2: one
// access check per mutation right, per PRESENT slot of the write domain (the
// policy directory, its parent, and every existing artifact/anchor file). A single
// granted right on any object refuses the whole domain, so a layout that grants
// FILE_DELETE_CHILD on the parent or WRITE_DATA on the artifact is refused instead
// of being averaged away. A granted handle is closed immediately and nothing is
// written, so the probe leaves no footprint.
//
// Each present object also contributes its identity (volume serial plus file
// index), so replacing a directory, a parent or a file changes the digest; an
// absent slot contributes the canonical empty marker and keeps the vector shape.
func managedAgentPolicyDomainWriteProofSlots(slots []managedAgentPolicyDomainSlot) (string, error) {
	return managedAgentPolicyDomainWriteProofSlotsForSubject(slots, managedPolicyProbeToken)
}

// managedAgentPolicyDomainWriteProofSlotsForIdentity is the identity-aware entry
// behind both exported forms. On Windows a subject token can be supplied; the
// shared five-argument wrapper always supplies kind "current" and no token.
func managedAgentPolicyDomainWriteProofSlotsForIdentity(slots []managedAgentPolicyDomainSlot, spec guard.ProcessIdentitySpec, token uintptr) (string, error) {
	subject, err := managedAgentPolicyDomainSubjectForIdentity(spec, syscall.Token(token))
	if err != nil {
		return "", err
	}
	return managedAgentPolicyDomainWriteProofSlotsForSubject(slots, subject)
}

// managedAgentPolicyIdentityDomainWriteProofSlotsForIdentity is the :1 identity
// observation domain entry. The digest body prefixes the canonical identity kind
// (spec.Kind + "\n") before the observed slot lines, so restricted and dedicated
// identities never compare equal even when they share a SID.
func managedAgentPolicyIdentityDomainWriteProofSlotsForIdentity(slots []managedAgentPolicyDomainSlot, spec guard.ProcessIdentitySpec, token uintptr) (string, error) {
	subject, err := managedAgentPolicyDomainSubjectForIdentity(spec, syscall.Token(token))
	if err != nil {
		return "", err
	}
	kind := spec.Kind
	if kind == "" {
		kind = guard.IdentityCurrent
	}
	return managedAgentPolicyDomainWriteProofSlotsForSubjectDomain(slots, subject, managedAgentPolicyIdentityWriteProofDomain, string(kind))
}

// VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity is the identity-aware
// HANDLE-form observation (G-5). token is the subject's primary token handle,
// supplied by the caller (the verified identity of the managed agent); 0 means this
// process's identity. spec.Kind must AGREE with the token: a current/zero kind
// carries no token, and a restricted/dedicated kind requires one, so a mismatched
// pair refuses instead of being observed as the wrong subject.
func VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(directory *evidence.BoundDir, directoryID evidence.FileID, parent *evidence.BoundDir, parentID evidence.FileID, files []ManagedPolicyDomainBoundFile, spec guard.ProcessIdentitySpec, token syscall.Handle) (string, error) {
	slots, err := managedAgentPolicyDomainHandleSlots(directory, directoryID, parent, parentID, files)
	if err != nil {
		return "", err
	}
	return managedAgentPolicyDomainWriteProofSlotsForIdentity(slots, spec, uintptr(token))
}

// VerifyManagedIdentityWriteGuardHandles is the HANDLE-form observation of the
// IDENTITY observation domain (CONTRACTS.md, domain version :1). It validates the
// managed-subject binding first (reusing managedAgentPolicyDomainSubjectForIdentity:
// kind and token must agree, restricted/dedicated token shapes are pinned, and a
// derivation failure never falls back to the operator token), then probes the
// same fixed handle slots as the four-slot domain. REFUSED still returns a
// non-empty digest for refusal evidence.
func VerifyManagedIdentityWriteGuardHandles(directory *evidence.BoundDir, directoryID evidence.FileID, parent *evidence.BoundDir, parentID evidence.FileID, files []ManagedPolicyDomainBoundFile, spec guard.ProcessIdentitySpec, token syscall.Handle) (string, error) {
	slots, err := managedAgentPolicyDomainHandleSlots(directory, directoryID, parent, parentID, files)
	if err != nil {
		return "", err
	}
	return managedAgentPolicyIdentityDomainWriteProofSlotsForIdentity(slots, spec, uintptr(token))
}

// managedAgentPolicyDomainSubjectForIdentity validates that the identity spec and
// the supplied token describe the same subject and returns the subject token to
// impersonate (0 = this process).
func managedAgentPolicyDomainSubjectForIdentity(spec guard.ProcessIdentitySpec, token syscall.Token) (syscall.Token, error) {
	switch spec.Kind {
	case "", guard.IdentityCurrent:
		if token != 0 {
			return 0, fmt.Errorf("%w: the %q identity must not carry a subject token", ErrManagedAgentPolicyWriteProof, spec.Kind)
		}
		return 0, nil
	case guard.IdentityRestricted:
		if token == 0 {
			return 0, fmt.Errorf("%w: the %q identity requires a subject token", ErrManagedAgentPolicyWriteProof, spec.Kind)
		}
		// R2-2: a non-zero handle is not by itself evidence that the managed agent
		// runs as the least-privilege identity, so the token's SHAPE is pinned.
		// R3-2: the pin covers the restricting CLOSED SET and the deny-only
		// Administrators entry, so the spec travels with the token.
		if err := managedPolicyRequireRestrictedSubject(spec, token); err != nil {
			return 0, err
		}
		return token, nil
	case guard.IdentityDedicated:
		if token == 0 {
			return 0, fmt.Errorf("%w: the %q identity requires a subject token", ErrManagedAgentPolicyWriteProof, spec.Kind)
		}
		// R2-2: a dedicated credential names one account; a token that belongs to
		// any other account is not the subject the spawn would run under.
		if err := managedPolicyRequireDedicatedSubject(spec, token); err != nil {
			return 0, err
		}
		return token, nil
	default:
		return 0, fmt.Errorf("%w: the %q identity is not supported by the observation", ErrManagedAgentPolicyWriteProof, spec.Kind)
	}
}

// The token-information classes and the token type the subject binding reads, plus
// the two Win32 error numbers the typed readers interpret. The syscall package
// exposes the Windows errno universe only through its E* aliases, so the numbers
// the token API reports are declared locally.
const (
	managedPolicyTokenTypeClass           = 8  // TokenType
	managedPolicyTokenGroupsClass         = 2  // TokenGroups
	managedPolicyTokenRestrictedSidsClass = 11 // TokenRestrictedSids
	managedPolicyTokenTypePrimary         = 1  // TokenPrimary

	managedPolicyErrorInvalidParameter   syscall.Errno = 87  // ERROR_INVALID_PARAMETER
	managedPolicyErrorInsufficientBuffer syscall.Errno = 122 // ERROR_INSUFFICIENT_BUFFER

	// A4 (P127 r6 finding 3) / M2 (P127 r8): SidTypeUser is the only accepted
	// account type, and the local account proof is owned by the MACHINE SID read
	// from the local SAM (the LSA account-domain query is no longer an authority:
	// on a domain controller it reports the primary domain, not the machine SID).
	managedPolicySidTypeUser uint32 = 1 // SidTypeUser

	// The NETSETUP_JOIN_STATUS values of the machine join test (NetGetJoinInformation)
	// and the NetUserEnum constants of the local SAM read. LMJoin.h defines exactly
	// these four members: there is NO domain-controller join status (a DC reports
	// NetSetupDomainName), so the domain-controller gate is the DsRole machine-role
	// check below, never a join status.
	managedPolicyNetSetupUnknownStatus  = 0          // NetSetupUnknownStatus
	managedPolicyNetSetupUnjoined       = 1          // NetSetupUnjoined
	managedPolicyNetSetupWorkgroupName  = 2          // NetSetupWorkgroupName
	managedPolicyNetSetupDomainName     = 3          // NetSetupDomainName
	managedPolicyNetFilterNormalAccount = 0x00000002 // FILTER_NORMAL_ACCOUNT
	managedPolicyNetUserEnumLevel0      = 0          // USER_INFO_0
	managedPolicyNetMaxPreferredLength  = ^uint32(0) // MAX_PREFERRED_LENGTH

	// DSROLE_MACHINE_ROLE values (DsRole.h) read by the domain-controller gate.
	// The two DC roles are refused; any value outside the documented enum also
	// refuses (fail-closed).
	managedPolicyMachineRoleStandaloneWorkstation   = 0 // DsRole_RoleStandaloneWorkstation
	managedPolicyMachineRoleMemberWorkstation       = 1 // DsRole_RoleMemberWorkstation
	managedPolicyMachineRoleStandaloneServer        = 2 // DsRole_RoleStandaloneServer
	managedPolicyMachineRoleMemberServer            = 3 // DsRole_RoleMemberServer
	managedPolicyMachineRoleBackupDomainController  = 4 // DsRole_RoleBackupDomainController
	managedPolicyMachineRolePrimaryDomainController = 5 // DsRole_RolePrimaryDomainController
	managedPolicyDsRoleInfoLevelBasic               = 1 // DsRolePrimaryDomainInfoBasic

	managedPolicyMemCommit = 0x1000 // MEM_COMMIT
)

// The restricting closed set (G-1) a managed restricted token always carries, the
// group that M-6.2 always disables, and the attribute that marks it deny-only.
// R3-2: the binding compares the token's restricting list against this closed set
// instead of accepting "any non-empty list".
const (
	managedPolicyRestrictedEveryoneSID = "S-1-1-0"
	managedPolicyRestrictedUsersSID    = "S-1-5-32-545"
	managedPolicyRestrictedLocalSID    = "S-1-2-0"
	managedPolicyDenyOnlyGroupSID      = "S-1-5-32-544"
	managedPolicyGroupUseForDenyOnly   = 0x00000010 // SE_GROUP_USE_FOR_DENY_ONLY
)

// managedPolicySubjectTokenShape is the subset of a token's facts the subject
// validation reads. It is a pure value so the validation rules can be exercised
// without a specially shaped live token (for example a standard user's token
// that carries no Administrators group at all).
type managedPolicySubjectTokenShape struct {
	primary bool
	userSID string
	// userAttributes carries the TOKEN_USER entry's attributes. The token user
	// SID is not part of TOKEN_GROUPS, so a restricted token's deny-only marking
	// of the caller's own SID is only visible here.
	userAttributes  uint32
	restrictingSIDs []string
	// groupAttributes maps an upper-cased group SID text to its TOKEN_GROUPS
	// attributes. A group missing from the map is simply absent from the token.
	groupAttributes map[string]uint32
}

// managedPolicyReadSubjectTokenShape reads the token facts the subject binding
// validates.
func managedPolicyReadSubjectTokenShape(token syscall.Token) (managedPolicySubjectTokenShape, error) {
	primary, err := managedPolicyTokenIsPrimary(token)
	if err != nil {
		return managedPolicySubjectTokenShape{}, err
	}
	user, err := token.GetTokenUser()
	if err != nil || user == nil || user.User.Sid == nil {
		return managedPolicySubjectTokenShape{}, fmt.Errorf("read the managed identity user: %v", err)
	}
	userText, err := user.User.Sid.String()
	if err != nil {
		return managedPolicySubjectTokenShape{}, fmt.Errorf("render the managed identity user SID: %v", err)
	}
	restricting, err := managedPolicyTokenRestrictedSIDTexts(token)
	if err != nil {
		return managedPolicySubjectTokenShape{}, err
	}
	groups, err := managedPolicyTokenGroupAttributesMap(token)
	if err != nil {
		return managedPolicySubjectTokenShape{}, err
	}
	return managedPolicySubjectTokenShape{
		primary:         primary,
		userSID:         userText,
		userAttributes:  user.User.Attributes,
		restrictingSIDs: restricting,
		groupAttributes: groups,
	}, nil
}

// managedPolicyRequireRestrictedSubject pins the SHAPE of a restricted subject
// token (R2-2, tightened by R3-2, aligned with the guard derivation in P127 r5
// finding 1). Accepting any non-zero handle would let a plain operator token, or
// an account token, be observed as if it were the least-privilege identity the
// production derivation produces. The accepted shape is exactly that
// derivation's output:
//
//   - a PRIMARY token;
//   - the CALLER's own user SID (CreateRestrictedToken does not change the token
//     user), marked DENY-ONLY on the token user entry: the user SID is not a
//     TOKEN_GROUPS entry, so the deny-only loop over groups cannot see it and it
//     must never be skipped like an absent optional group;
//   - a restricting list that is exactly the closed-set expectation - the
//     Everyone/Users/LOCAL trio plus the legal subset the spec adds (G-1), never
//     "some" non-empty list, because a shorter or longer list is a different
//     subject than the one the spawn would run under;
//   - every configured deny-only SID (Administrators, the caller and the spec's
//     DenyOnlySIDs) that the token actually carries marked DENY-ONLY. The
//     Administrators group is NOT required to exist: a standard user's derived
//     token legitimately lacks it, and CreateRestrictedToken ignores a
//     SidsToDisable entry the base token does not hold.
func managedPolicyRequireRestrictedSubject(spec guard.ProcessIdentitySpec, token syscall.Token) error {
	shape, err := managedPolicyReadSubjectTokenShape(token)
	if err != nil {
		return fmt.Errorf("%w: the %q subject token: %v", ErrManagedAgentPolicyWriteProof, guard.IdentityRestricted, err)
	}
	caller, err := installSourceCurrentUserSIDText()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
	}
	return managedPolicyValidateRestrictedSubjectShape(spec, shape, caller)
}

// managedPolicyValidateRestrictedSubjectShape is the pure restricted-subject
// validation shared by the live token binding and the shape-level tests.
func managedPolicyValidateRestrictedSubjectShape(spec guard.ProcessIdentitySpec, shape managedPolicySubjectTokenShape, caller string) error {
	if !shape.primary {
		return fmt.Errorf("%w: the %q subject token is not a primary token", ErrManagedAgentPolicyWriteProof, guard.IdentityRestricted)
	}
	if !strings.EqualFold(shape.userSID, caller) {
		return fmt.Errorf("%w: the %q subject user %s is not the caller %s", ErrManagedAgentPolicyWriteProof, guard.IdentityRestricted, shape.userSID, caller)
	}
	// A4 (P127 r6 finding 2): the caller's own SID is the token USER and does not
	// appear in TOKEN_GROUPS, so the group loop below would silently skip it like
	// an absent optional group. Require its dedicated deny-only marking: a
	// restricted token derived by the guard names the user SID in SidsToDisable and
	// Windows reports it with SE_GROUP_USE_FOR_DENY_ONLY on TokenUser.
	if shape.userAttributes&managedPolicyGroupUseForDenyOnly == 0 {
		return fmt.Errorf("%w: the %q subject token user SID %s is not marked deny-only, so the least-privilege derivation's deny-only half did not run",
			ErrManagedAgentPolicyWriteProof, guard.IdentityRestricted, shape.userSID)
	}
	expected, err := managedPolicyExpectedRestrictedSIDs(spec)
	if err != nil {
		return err
	}
	if !managedPolicySameSIDSet(shape.restrictingSIDs, expected) {
		return fmt.Errorf("%w: the %q subject token carries the restricting SIDs %v instead of the expected closed set %v",
			ErrManagedAgentPolicyWriteProof, guard.IdentityRestricted, shape.restrictingSIDs, expected)
	}
	effectiveDeny, err := managedPolicyEffectiveDenyOnlySIDs(spec, caller)
	if err != nil {
		return err
	}
	for _, denySID := range effectiveDeny {
		attributes, present := shape.groupAttributes[strings.ToUpper(denySID)]
		if !present {
			// CreateRestrictedToken does not add a SidsToDisable entry the base
			// token does not carry; a standard user's token lacks Administrators.
			continue
		}
		if attributes&managedPolicyGroupUseForDenyOnly == 0 {
			return fmt.Errorf("%w: the %q subject token carries the configured deny-only SID %s as an enabled group, so the least-privilege derivation's deny-only half did not run",
				ErrManagedAgentPolicyWriteProof, guard.IdentityRestricted, denySID)
		}
	}
	return nil
}

// managedPolicyRequireDedicatedSubject pins the SHAPE of a dedicated subject token
// (R2-2, tightened by R3-2, aligned with the guard derivation in P127 r5 finding
// 1): the token must be a PRIMARY token with NO restricting list and the user SID
// of the dedicated account. When the spec names the account, the name must resolve
// to a local SID and match the token user. When the spec leaves Account empty (the
// normal case: deriveManagedIdentityToken resolves the account from the stored
// credential), the token user must be a LOCAL account distinct from the current
// operator's user SID. A token that merely exists is refused, because an
// observation taken as the wrong subject is evidence about the wrong subject; a
// restricted token derived from the same account is refused too, because it is
// not the credential's logon token.
func managedPolicyRequireDedicatedSubject(spec guard.ProcessIdentitySpec, token syscall.Token) error {
	shape, err := managedPolicyReadSubjectTokenShape(token)
	if err != nil {
		return fmt.Errorf("%w: the %q subject token: %v", ErrManagedAgentPolicyWriteProof, guard.IdentityDedicated, err)
	}
	caller, err := installSourceCurrentUserSIDText()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
	}
	return managedPolicyValidateDedicatedSubjectShape(spec, shape, caller, managedPolicyRequireLocalAccountSID)
}

// managedPolicyValidateDedicatedSubjectShape is the pure dedicated-subject
// validation shared by the live token binding and the shape-level tests. The
// local-account check is injected so a test can drive the account-resolution
// branch without creating a local account on the host.
func managedPolicyValidateDedicatedSubjectShape(spec guard.ProcessIdentitySpec, shape managedPolicySubjectTokenShape, caller string, localAccountCheck func(string) error) error {
	if !shape.primary {
		return fmt.Errorf("%w: the %q subject token is not a primary token", ErrManagedAgentPolicyWriteProof, guard.IdentityDedicated)
	}
	if len(shape.restrictingSIDs) > 0 {
		return fmt.Errorf("%w: the %q subject token carries the restricting SIDs %v, so it is not the dedicated account's own logon token",
			ErrManagedAgentPolicyWriteProof, guard.IdentityDedicated, shape.restrictingSIDs)
	}
	account := strings.TrimSpace(spec.Account)
	if account == "" {
		if strings.EqualFold(shape.userSID, caller) {
			return fmt.Errorf("%w: the %q subject user %s is the current operator, not a distinct dedicated local account", ErrManagedAgentPolicyWriteProof, guard.IdentityDedicated, shape.userSID)
		}
		if localAccountCheck == nil {
			return fmt.Errorf("%w: the %q subject user %s cannot be proven a local account", ErrManagedAgentPolicyWriteProof, guard.IdentityDedicated, shape.userSID)
		}
		if err := localAccountCheck(shape.userSID); err != nil {
			return fmt.Errorf("%w: the %q subject user %s is not a local account: %v", ErrManagedAgentPolicyWriteProof, guard.IdentityDedicated, shape.userSID, err)
		}
		return nil
	}
	expected, err := managedPolicyAccountSIDText(account)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
	}
	if !strings.EqualFold(shape.userSID, expected) {
		return fmt.Errorf("%w: the %q subject user %s is not the pinned account %q (%s)", ErrManagedAgentPolicyWriteProof, guard.IdentityDedicated, shape.userSID, account, expected)
	}
	return nil
}

// managedPolicyEffectiveDenyOnlySIDs renders the canonical deny-only set the
// restricted derivation is configured with: Administrators, the caller and the
// spec's DenyOnlySIDs (M-6.2 union). Only entries the token actually carries are
// required to be deny-only at validation time, so a standard user's token without
// the Administrators group is not refused.
func managedPolicyEffectiveDenyOnlySIDs(spec guard.ProcessIdentitySpec, caller string) ([]string, error) {
	texts := append([]string{managedPolicyDenyOnlyGroupSID, caller}, spec.DenyOnlySIDs...)
	result := make([]string, 0, len(texts))
	seen := make(map[string]bool, len(texts))
	for _, text := range texts {
		canonical, err := managedPolicyCanonicalSIDText(text)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
		}
		key := strings.ToUpper(canonical)
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, canonical)
	}
	return result, nil
}

// managedPolicyRequireLocalAccountSID proves one user SID names a LOCAL account
// (A4, P127 r6 finding 3). An "S-1-5-21-" prefix alone does not prove locality:
// AD domain accounts share the prefix, and LookupAccountSidW/LookupAccountNameW
// with a NULL system name only START the lookup at the local machine without
// bounding the result to the local SAM. The proof therefore is:
//
//   - the SID's account-domain prefix equals the local SAM domain SID (the
//     machine SID, refused outright on a domain controller);
//   - the SID resolves on the local machine to account type SidTypeUser and to
//     the local account domain name;
//   - the domain-qualified account name resolves back to the same SID.
func managedPolicyRequireLocalAccountSID(sidText string) error {
	localDomainName, localDomainSID, err := managedPolicyLocalAccountDomain()
	if err != nil {
		return fmt.Errorf("read the local account domain: %v", err)
	}
	return managedPolicyValidateLocalAccountSID(sidText, localDomainName, localDomainSID, managedPolicyLookupAccountSID, managedPolicyAccountSIDText)
}

// managedPolicyValidateLocalAccountSID is the pure validation half of the local
// account proof. The local domain facts and the two lookups are parameters so a
// shape-level test can drive every refusal branch without creating a domain
// account on the host.
func managedPolicyValidateLocalAccountSID(sidText, localDomainName, localDomainSID string, lookup func(*syscall.SID) (string, string, uint32, error), resolve func(string) (string, error)) error {
	canonical, err := managedPolicyCanonicalSIDText(sidText)
	if err != nil {
		return fmt.Errorf("parse the SID %q: %v", sidText, err)
	}
	if !strings.HasPrefix(strings.ToUpper(canonical), "S-1-5-21-") {
		return fmt.Errorf("the SID %q is not a local account SID", canonical)
	}
	domainSID, err := managedPolicySIDDomainText(canonical)
	if err != nil {
		return err
	}
	if !strings.EqualFold(domainSID, localDomainSID) {
		return fmt.Errorf("the SID %q is not in the local account domain %s (%s)", canonical, localDomainName, localDomainSID)
	}
	sid, err := syscall.StringToSid(canonical)
	if err != nil {
		return fmt.Errorf("parse the SID %q: %v", canonical, err)
	}
	name, domain, use, err := lookup(sid)
	if err != nil {
		return fmt.Errorf("resolve the account of SID %q: %v", canonical, err)
	}
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("the SID %q resolves to an empty account name", canonical)
	}
	if use != managedPolicySidTypeUser {
		return fmt.Errorf("the SID %q resolves to account type %d, not a local user account", canonical, use)
	}
	if !strings.EqualFold(domain, localDomainName) {
		return fmt.Errorf("the SID %q resolves to domain %q, not the local account domain %q", canonical, domain, localDomainName)
	}
	resolved, err := resolve(localDomainName + `\` + name)
	if err != nil {
		return fmt.Errorf("the SID %q is not resolvable as a local account: %v", canonical, err)
	}
	resolvedCanonical, err := managedPolicyCanonicalSIDText(resolved)
	if err != nil {
		return fmt.Errorf("the SID %q is not resolvable as a local account: %v", canonical, err)
	}
	if !strings.EqualFold(resolvedCanonical, canonical) {
		return fmt.Errorf("the SID %q resolves to local account %q with SID %s", canonical, name, resolvedCanonical)
	}
	return nil
}

// managedPolicySIDDomainText renders the account-domain prefix of an account SID:
// S-1-5-21-a-b-c-<rid> names the domain S-1-5-21-a-b-c. The prefix must itself
// parse as a SID, so a malformed tail cannot compare equal to a local domain.
func managedPolicySIDDomainText(sidText string) (string, error) {
	canonical, err := managedPolicyCanonicalSIDText(sidText)
	if err != nil {
		return "", fmt.Errorf("parse the SID %q: %v", sidText, err)
	}
	index := strings.LastIndex(canonical, "-")
	if index <= 0 {
		return "", fmt.Errorf("the SID %q carries no relative identifier", canonical)
	}
	prefix := canonical[:index]
	if _, err := syscall.StringToSid(prefix); err != nil {
		return "", fmt.Errorf("the SID %q carries no account domain prefix: %v", canonical, err)
	}
	return prefix, nil
}

// managedPolicyLookupAccountSID resolves one SID to its account name, domain and
// account type with LookupAccountSidW(NULL, sid). The NULL system name only
// starts the lookup at the local machine; the caller bounds the result to the
// local SAM (domain SID, domain name and SidTypeUser).
func managedPolicyLookupAccountSID(sid *syscall.SID) (string, string, uint32, error) {
	var nameSize, domainSize, use uint32
	_, _, _ = procManagedPolicyLookupAccountSidW.Call(
		0,
		uintptr(unsafe.Pointer(sid)),
		0,
		uintptr(unsafe.Pointer(&nameSize)),
		0,
		uintptr(unsafe.Pointer(&domainSize)),
		uintptr(unsafe.Pointer(&use)),
	)
	if nameSize == 0 {
		return "", "", 0, fmt.Errorf("the SID names no local account")
	}
	nameBuffer := make([]uint16, nameSize+1)
	domainBuffer := make([]uint16, domainSize+1)
	ok, _, callErr := procManagedPolicyLookupAccountSidW.Call(
		0,
		uintptr(unsafe.Pointer(sid)),
		uintptr(unsafe.Pointer(&nameBuffer[0])),
		uintptr(unsafe.Pointer(&nameSize)),
		uintptr(unsafe.Pointer(&domainBuffer[0])),
		uintptr(unsafe.Pointer(&domainSize)),
		uintptr(unsafe.Pointer(&use)),
	)
	if ok == 0 {
		return "", "", 0, callErr
	}
	return syscall.UTF16ToString(nameBuffer[:nameSize]), syscall.UTF16ToString(domainBuffer[:domainSize]), use, nil
}

// managedPolicyLocalAccountDomain returns the local machine's account domain name
// and SID (M2, P127 r8): the machine SID ownership test replaces the
// PolicyAccountDomainInformation semantics, which MS-LSAD bounds to the PRIMARY
// domain on a domain controller - there a same-domain AD account would satisfy a
// local-account proof. The machine SID is read from the local SAM itself:
//
//   - DsRoleGetPrimaryDomainInformation(NULL, DsRolePrimaryDomainInfoBasic)
//     proves the machine is NOT a domain controller (P127 r9): a DC's "local" SAM
//     database IS the AD domain database, so enumerating it would return the
//     DOMAIN SID as the machine SID and a same-domain AD account would pass the
//     local-account proof again. The role gate therefore runs FIRST, before the
//     join status and before any SAM enumeration, and both DC roles (backup and
//     primary) and every value outside the documented enum refuse fail-closed;
//   - NetGetJoinInformation proves the machine still HAS a local SAM database: an
//     unknown join status and every value outside the documented
//     NETSETUP_JOIN_STATUS enum (LMJoin.h: 0..3 only, a DC reports
//     NetSetupDomainName) refuse. NetSetupDomainName itself is accepted because a
//     domain-joined workstation/member server keeps a local SAM and the DC refusal
//     is owned by the role gate above, not by the join status;
//   - NetUserEnum(NULL, level 0, FILTER_NORMAL_ACCOUNT) reads the local account
//     database directly (a NULL server is the local machine), and the first
//     account is resolved with LookupAccountNameW(NULL, name) - the account-domain
//     prefix of that SID is by construction the machine SID;
//   - GetComputerNameW supplies the account domain NAME: the local SAM names its
//     account domain after the NetBIOS computer name.
//
// All four APIs are documented and non-elevated, and every failure - an API
// error, a domain-controller or unknown machine role, an unknown join status, an
// empty account database, or a SID outside the S-1-5-21 account shape - refuses
// instead of falling back to a domain answer.
func managedPolicyLocalAccountDomain() (string, string, error) {
	role, err := managedPolicyMachineRoleFn()
	if err != nil {
		return "", "", err
	}
	if !managedPolicyMachineRoleCarriesLocalSAM(role) {
		return "", "", fmt.Errorf("the machine role %d is not a workstation or member server with a local SAM account domain (a domain controller's SAM IS the AD domain), so a local account cannot be proven on this host", role)
	}
	joinStatus, err := managedPolicyNetJoinStatusFn()
	if err != nil {
		return "", "", err
	}
	if !managedPolicyJoinStatusCarriesLocalSAM(joinStatus) {
		return "", "", fmt.Errorf("the machine join status %d carries no local SAM account domain, so a local account cannot be proven on this host", joinStatus)
	}
	machineSID, err := managedPolicyMachineSIDFromLocalSAMFn()
	if err != nil {
		return "", "", err
	}
	name, err := managedPolicyLocalMachineName()
	if err != nil {
		return "", "", err
	}
	return name, machineSID, nil
}

// test seam; production value unchanged; documented at slice closeout
var managedPolicyMachineRoleFn = managedPolicyMachineRole

// test seam; production value unchanged; documented at slice closeout
var managedPolicyNetJoinStatusFn = managedPolicyNetJoinStatus

// test seam; production value unchanged; documented at slice closeout
var managedPolicyMachineSIDFromLocalSAMFn = managedPolicyMachineSIDFromLocalSAM

// managedPolicyJoinStatusCarriesLocalSAM reports whether one NETSETUP_JOIN_STATUS
// leaves a local SAM database whose account domain SID is the machine SID. LMJoin.h
// defines exactly four members (UnknownStatus=0, Unjoined=1, WorkgroupName=2,
// DomainName=3): the unknown status refuses fail-closed, and so does every value
// outside the enum. NetSetupDomainName is a domain MEMBER (workstation or member
// server), which keeps a local SAM - the domain-controller case is refused by
// managedPolicyMachineRoleCarriesLocalSAM before any SAM read, because a DC also
// reports NetSetupDomainName and join status alone cannot see the difference.
func managedPolicyJoinStatusCarriesLocalSAM(joinStatus uint32) bool {
	return joinStatus == managedPolicyNetSetupUnjoined ||
		joinStatus == managedPolicyNetSetupWorkgroupName ||
		joinStatus == managedPolicyNetSetupDomainName
}

// managedPolicyMachineRoleCarriesLocalSAM reports whether one DSROLE_MACHINE_ROLE
// leaves a local SAM database whose account domain SID is the machine SID. Only
// the four non-domain-controller roles do: the machine is a standalone or member
// workstation/server. Both domain-controller roles refuse - on a DC the local
// account database IS the AD domain, so the "machine SID" would be the domain SID
// - and every value outside the documented enum refuses as well (fail-closed).
func managedPolicyMachineRoleCarriesLocalSAM(role uint32) bool {
	switch role {
	case managedPolicyMachineRoleStandaloneWorkstation,
		managedPolicyMachineRoleMemberWorkstation,
		managedPolicyMachineRoleStandaloneServer,
		managedPolicyMachineRoleMemberServer:
		return true
	default:
		return false
	}
}

// managedPolicyMachineRole reads DSROLE_PRIMARY_DOMAIN_INFO_BASIC.MachineRole with
// DsRoleGetPrimaryDomainInformation(NULL, DsRolePrimaryDomainInfoBasic, &buffer),
// a documented and non-elevated netapi32 API. Every failure - a non-zero DWORD
// status or a nil buffer - returns an error instead of guessing a role, and the
// buffer is released with DsRoleFreeMemory.
func managedPolicyMachineRole() (uint32, error) {
	var info *managedPolicyDsRolePrimaryDomainInfoBasic
	status, _, _ := procManagedPolicyDsRoleGetPrimaryDomainInformation.Call(
		0,
		uintptr(managedPolicyDsRoleInfoLevelBasic),
		uintptr(unsafe.Pointer(&info)),
	)
	if info != nil {
		defer procManagedPolicyDsRoleFreeMemory.Call(uintptr(unsafe.Pointer(info)))
	}
	if status != 0 {
		return 0, fmt.Errorf("read the machine role: error %d", uint32(status))
	}
	if info == nil {
		return 0, fmt.Errorf("read the machine role: the API returned no information buffer")
	}
	return uint32(info.MachineRole), nil
}

// managedPolicyNetJoinStatus reads the local machine's NETSETUP_JOIN_STATUS with
// NetGetJoinInformation(NULL), which is documented and non-elevated.
func managedPolicyNetJoinStatus() (uint32, error) {
	var nameBuffer *uint16
	var joinStatus uint32
	status, _, _ := procManagedPolicyNetGetJoinInformation.Call(0, uintptr(unsafe.Pointer(&nameBuffer)), uintptr(unsafe.Pointer(&joinStatus)))
	if nameBuffer != nil {
		procManagedPolicyNetApiBufferFree.Call(uintptr(unsafe.Pointer(nameBuffer)))
	}
	if status != 0 {
		return 0, fmt.Errorf("read the machine join status: NET_API_STATUS %d", uint32(status))
	}
	return joinStatus, nil
}

// managedPolicyMachineSIDFromLocalSAM reads the machine SID from the local
// account database: the account-domain prefix of the first normal local account.
// NetUserEnum with a NULL server name reads the LOCAL machine's SAM only (a domain
// controller never reaches this function - the machine-role gate refuses it
// first), and the account is resolved by SID from its stored name, so a renamed
// built-in account cannot break the proof.
func managedPolicyMachineSIDFromLocalSAM() (string, error) {
	var buffer unsafe.Pointer
	var entriesRead, totalEntries uint32
	status, _, _ := procManagedPolicyNetUserEnum.Call(
		0,
		uintptr(managedPolicyNetUserEnumLevel0),
		uintptr(managedPolicyNetFilterNormalAccount),
		uintptr(unsafe.Pointer(&buffer)),
		uintptr(managedPolicyNetMaxPreferredLength),
		uintptr(unsafe.Pointer(&entriesRead)),
		uintptr(unsafe.Pointer(&totalEntries)),
		0,
	)
	if buffer != nil {
		defer func() { procManagedPolicyNetApiBufferFree.Call(uintptr(buffer)) }()
	}
	if status != 0 {
		return "", fmt.Errorf("enumerate the local account database: NET_API_STATUS %d", uint32(status))
	}
	if entriesRead == 0 {
		return "", fmt.Errorf("the local account database carries no user account, so no machine SID can be derived")
	}
	first := unsafe.Slice((*managedPolicyUserInfo0)(buffer), int(entriesRead))[0]
	if first.Name == nil {
		return "", fmt.Errorf("the first local user account carries no name")
	}
	accountName, err := managedPolicyUTF16ZText(first.Name)
	if err != nil {
		return "", fmt.Errorf("read the first local user account name: %v", err)
	}
	accountSID, err := managedPolicyAccountSIDText(accountName)
	if err != nil {
		return "", fmt.Errorf("resolve the first local user account: %v", err)
	}
	machineSID, err := managedPolicySIDDomainText(accountSID)
	if err != nil {
		return "", fmt.Errorf("derive the machine SID from the first local user SID %q: %v", accountSID, err)
	}
	if !strings.HasPrefix(strings.ToUpper(machineSID), "S-1-5-21-") {
		return "", fmt.Errorf("the machine SID %q is not an account-domain SID", machineSID)
	}
	return machineSID, nil
}

// managedPolicyUTF16ZText renders a NUL-terminated UTF-16 string at ptr without
// reading past the memory region that holds it (P127 r9 Low). NetUserEnum returns
// the account names inside the single network-management buffer it allocates,
// whose size the caller does not know, so the readable bound comes from
// VirtualQuery: the span is the rest of the REGION that contains ptr, never a
// guessed fixed maximum length. A string with no terminator within that span
// refuses instead of walking past the allocation.
func managedPolicyUTF16ZText(ptr *uint16) (string, error) {
	if ptr == nil {
		return "", fmt.Errorf("the string pointer is nil")
	}
	units, err := managedPolicyUTF16ZBoundedLength(uintptr(unsafe.Pointer(ptr)))
	if err != nil {
		return "", err
	}
	return managedPolicyUTF16ZTextFromBuffer(unsafe.Slice(ptr, units))
}

// managedPolicyUTF16ZTextFromBuffer is the pure bounded read: it scans buffer up
// to the first NUL and returns the text before it, or an error when buffer
// carries no terminator. The slice bounds ARE the allocation bound, so the scan
// can never cross them.
func managedPolicyUTF16ZTextFromBuffer(buffer []uint16) (string, error) {
	for index, unit := range buffer {
		if unit == 0 {
			return syscall.UTF16ToString(buffer[:index]), nil
		}
	}
	return "", fmt.Errorf("the string has no terminator inside the %d-unit allocation bound", len(buffer))
}

// managedPolicyUTF16ZBoundedLength returns how many UTF-16 units may be read
// starting at address before the end of the committed memory region that contains
// it. VirtualQuery is documented and non-elevated; a query failure, an
// uncommitted region, or an address outside the reported region refuses instead
// of falling back to a fixed length.
func managedPolicyUTF16ZBoundedLength(address uintptr) (int, error) {
	var info managedPolicyMemoryBasicInformation
	size, _, callErr := procManagedPolicyVirtualQuery.Call(
		address,
		uintptr(unsafe.Pointer(&info)),
		unsafe.Sizeof(info),
	)
	if size == 0 {
		return 0, fmt.Errorf("query the memory region of %#x: %v", address, callErr)
	}
	if info.State != managedPolicyMemCommit {
		return 0, fmt.Errorf("the address %#x lies in a memory region with state %#x, not MEM_COMMIT", address, info.State)
	}
	end := info.BaseAddress + info.RegionSize
	if address < info.BaseAddress || address >= end {
		return 0, fmt.Errorf("the address %#x lies outside the reported memory region [%#x, %#x)", address, info.BaseAddress, end)
	}
	units := int((end - address) / 2)
	if units <= 0 {
		return 0, fmt.Errorf("the address %#x has no room for one UTF-16 unit inside the memory region", address)
	}
	return units, nil
}

// managedPolicyLocalMachineName reads the NetBIOS computer name with
// GetComputerNameW. The local SAM names its account domain after it, so this name
// is the value the LookupAccountSidW domain and the qualified-name round trip are
// compared against.
func managedPolicyLocalMachineName() (string, error) {
	size := uint32(0)
	procManagedPolicyGetComputerNameW.Call(0, uintptr(unsafe.Pointer(&size)))
	if size == 0 {
		return "", fmt.Errorf("read the local machine name: the name is empty")
	}
	buffer := make([]uint16, size+1)
	ok, _, callErr := procManagedPolicyGetComputerNameW.Call(uintptr(unsafe.Pointer(&buffer[0])), uintptr(unsafe.Pointer(&size)))
	if ok == 0 {
		return "", fmt.Errorf("read the local machine name: %v", callErr)
	}
	name := syscall.UTF16ToString(buffer[:size])
	if strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("read the local machine name: the name is empty")
	}
	return name, nil
}

// managedPolicyTokenIsPrimary reports whether the token is a primary token.
func managedPolicyTokenIsPrimary(token syscall.Token) (bool, error) {
	var tokenType uint32
	var returned uint32
	if ok, _, callErr := procGetTokenInformation.Call(uintptr(token), uintptr(managedPolicyTokenTypeClass), uintptr(unsafe.Pointer(&tokenType)), unsafe.Sizeof(tokenType), uintptr(unsafe.Pointer(&returned))); ok == 0 {
		return false, fmt.Errorf("read the token type: %v", callErr)
	}
	return tokenType == managedPolicyTokenTypePrimary, nil
}

// managedPolicySIDAndAttributes mirrors SID_AND_ATTRIBUTES. The syscall package
// exposes no typed reader for TOKEN_RESTRICTED_SIDS, so the layout it needs is
// declared locally.
type managedPolicySIDAndAttributes struct {
	Sid        *syscall.SID
	Attributes uint32
}

// managedPolicyTokenRestrictedSIDs mirrors TOKEN_RESTRICTED_SIDS with its embedded
// array (Go aligns the array to the pointer width exactly like the Win32 struct).
type managedPolicyTokenRestrictedSIDs struct {
	RestrictedSidCount uint32
	RestrictedSids     [1]managedPolicySIDAndAttributes
}

// managedPolicyTokenRestrictedSIDTexts renders the canonical texts of the
// restricting SIDs the token carries. A token without a restricting list answers an
// empty slice: TokenRestrictedSids is not applicable to it (GetTokenInformation
// reports ERROR_INVALID_PARAMETER), which is the "no restricting SIDs" face and not
// a read failure. Any other failure is REPORTED, so the caller refuses instead of
// assuming a shape - a swallowed read failure would let the dedicated binding accept
// a token whose restricting list it never saw.
func managedPolicyTokenRestrictedSIDTexts(token syscall.Token) ([]string, error) {
	var size uint32
	ok, _, callErr := procGetTokenInformation.Call(
		uintptr(token),
		uintptr(managedPolicyTokenRestrictedSidsClass),
		0,
		0,
		uintptr(unsafe.Pointer(&size)),
	)
	if ok == 0 && errors.Is(callErr, managedPolicyErrorInvalidParameter) {
		return nil, nil
	}
	// The sizing call fills `size`; a genuinely empty answer is size 0.
	if size < 4 {
		if ok == 0 && !errors.Is(callErr, managedPolicyErrorInsufficientBuffer) {
			return nil, fmt.Errorf("size the token restricting SID list: %v", callErr)
		}
		return nil, nil
	}
	buffer := make([]byte, size)
	var returned uint32
	ok, _, callErr = procGetTokenInformation.Call(
		uintptr(token),
		uintptr(managedPolicyTokenRestrictedSidsClass),
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(size),
		uintptr(unsafe.Pointer(&returned)),
	)
	if ok == 0 {
		if errors.Is(callErr, managedPolicyErrorInvalidParameter) {
			return nil, nil
		}
		return nil, fmt.Errorf("read the token restricting SID list: %v", callErr)
	}
	header := (*managedPolicyTokenRestrictedSIDs)(unsafe.Pointer(&buffer[0]))
	offset := int(unsafe.Offsetof(managedPolicyTokenRestrictedSIDs{}.RestrictedSids))
	entrySize := int(unsafe.Sizeof(managedPolicySIDAndAttributes{}))
	if entrySize <= 0 || int(header.RestrictedSidCount) > (len(buffer)-offset)/entrySize {
		return nil, fmt.Errorf("read the token restricting SID list: the reported count %d does not fit the %d-byte buffer", header.RestrictedSidCount, len(buffer))
	}
	entries := unsafe.Slice(&header.RestrictedSids[0], int(header.RestrictedSidCount))
	texts := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.Sid == nil {
			return nil, fmt.Errorf("read the token restricting SID list: an entry carries no SID")
		}
		text, err := entry.Sid.String()
		if err != nil {
			return nil, fmt.Errorf("render a restricting SID: %v", err)
		}
		texts = append(texts, text)
	}
	return texts, nil
}

// managedPolicyExpectedRestrictedSIDs renders the restricting closed set the token
// must carry: the mandatory Everyone/Users/LOCAL trio, plus the legal subset the
// spec adds (G-1). A spec SID outside the trio refuses, because the restricting list
// is an ALLOW list and an outside entry would widen the derived token.
func managedPolicyExpectedRestrictedSIDs(spec guard.ProcessIdentitySpec) ([]string, error) {
	expected := []string{
		managedPolicyRestrictedEveryoneSID,
		managedPolicyRestrictedUsersSID,
		managedPolicyRestrictedLocalSID,
	}
	allowed := make(map[string]bool, len(expected))
	for index, text := range expected {
		canonical, err := managedPolicyCanonicalSIDText(text)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
		}
		expected[index] = canonical
		allowed[strings.ToUpper(canonical)] = true
	}
	for _, text := range spec.RestrictedSIDs {
		canonical, err := managedPolicyCanonicalSIDText(text)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
		}
		if !allowed[strings.ToUpper(canonical)] {
			return nil, fmt.Errorf("%w: the restricting SID %q is outside the closed set (Everyone, Users, LOCAL), so it cannot be part of the expected shape", ErrManagedAgentPolicyWriteProof, text)
		}
		expected = append(expected, canonical)
	}
	return expected, nil
}

// managedPolicyCanonicalSIDText parses and re-renders one SID text so comparisons
// use the canonical form rather than the caller's spelling.
func managedPolicyCanonicalSIDText(text string) (string, error) {
	sid, err := syscall.StringToSid(text)
	if err != nil {
		return "", fmt.Errorf("parse the SID %q: %v", text, err)
	}
	canonical, err := sid.String()
	if err != nil {
		return "", fmt.Errorf("render the SID %q: %v", text, err)
	}
	return canonical, nil
}

// managedPolicySameSIDSet reports whether two SID text lists name the same set,
// ignoring order, spelling and duplicate entries.
func managedPolicySameSIDSet(left, right []string) bool {
	leftSet := managedPolicySIDSet(left)
	rightSet := managedPolicySIDSet(right)
	if len(leftSet) != len(rightSet) {
		return false
	}
	for text := range leftSet {
		if !rightSet[text] {
			return false
		}
	}
	return true
}

// managedPolicySIDSet folds SID texts into a case-insensitive set.
func managedPolicySIDSet(texts []string) map[string]bool {
	set := make(map[string]bool, len(texts))
	for _, text := range texts {
		set[strings.ToUpper(text)] = true
	}
	return set
}

// managedPolicyTokenGroups mirrors TOKEN_GROUPS with its embedded array (Go aligns
// the array to the pointer width exactly like the Win32 struct). The syscall
// package offers no reader for the group ATTRIBUTES, so the layout is declared
// locally and read through the same class the typed readers use.
type managedPolicyTokenGroups struct {
	GroupCount uint32
	Groups     [1]managedPolicySIDAndAttributes
}

// managedPolicyTokenGroupAttributesMap returns the attributes of every group in
// the token's group list keyed by upper-cased SID text. A read failure is
// reported, never folded into "absent".
func managedPolicyTokenGroupAttributesMap(token syscall.Token) (map[string]uint32, error) {
	var size uint32
	ok, _, callErr := procGetTokenInformation.Call(
		uintptr(token),
		uintptr(managedPolicyTokenGroupsClass),
		0,
		0,
		uintptr(unsafe.Pointer(&size)),
	)
	if ok == 0 && size < 4 {
		return nil, fmt.Errorf("size the token group list: %v", callErr)
	}
	attributes := make(map[string]uint32)
	if size < 4 {
		return attributes, nil
	}
	buffer := make([]byte, size)
	var returned uint32
	ok, _, callErr = procGetTokenInformation.Call(
		uintptr(token),
		uintptr(managedPolicyTokenGroupsClass),
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(size),
		uintptr(unsafe.Pointer(&returned)),
	)
	if ok == 0 {
		return nil, fmt.Errorf("read the token group list: %v", callErr)
	}
	header := (*managedPolicyTokenGroups)(unsafe.Pointer(&buffer[0]))
	offset := int(unsafe.Offsetof(managedPolicyTokenGroups{}.Groups))
	entrySize := int(unsafe.Sizeof(managedPolicySIDAndAttributes{}))
	if entrySize <= 0 || int(header.GroupCount) > (len(buffer)-offset)/entrySize {
		return nil, fmt.Errorf("read the token group list: the reported count %d does not fit the %d-byte buffer", header.GroupCount, len(buffer))
	}
	for _, entry := range unsafe.Slice(&header.Groups[0], int(header.GroupCount)) {
		if entry.Sid == nil {
			continue
		}
		text, err := entry.Sid.String()
		if err != nil {
			continue
		}
		attributes[strings.ToUpper(text)] = entry.Attributes
	}
	return attributes, nil
}

// managedPolicyAccountSIDText resolves one LOCAL account name to its SID text with
// LookupAccountNameW(NULL, account). The NULL system name is the local machine,
// which matches the dedicated derivation's "." logon domain: the credential names a
// local account, so the subject is compared against the local account's SID.
func managedPolicyAccountSIDText(account string) (string, error) {
	name, err := syscall.UTF16PtrFromString(account)
	if err != nil {
		return "", fmt.Errorf("encode the account name %q: %v", account, err)
	}
	var sidSize, domainSize, use uint32
	// The first call only sizes the buffers; ERROR_INSUFFICIENT_BUFFER is expected.
	_, _, callErr := procManagedPolicyLookupAccountNameW.Call(
		0,
		uintptr(unsafe.Pointer(name)),
		0,
		uintptr(unsafe.Pointer(&sidSize)),
		0,
		uintptr(unsafe.Pointer(&domainSize)),
		uintptr(unsafe.Pointer(&use)),
	)
	if sidSize == 0 {
		return "", fmt.Errorf("resolve the account %q: %v", account, callErr)
	}
	sidBuffer := make([]byte, sidSize)
	domainBuffer := make([]uint16, domainSize+1)
	ok, _, callErr := procManagedPolicyLookupAccountNameW.Call(
		0,
		uintptr(unsafe.Pointer(name)),
		uintptr(unsafe.Pointer(&sidBuffer[0])),
		uintptr(unsafe.Pointer(&sidSize)),
		uintptr(unsafe.Pointer(&domainBuffer[0])),
		uintptr(unsafe.Pointer(&domainSize)),
		uintptr(unsafe.Pointer(&use)),
	)
	if ok == 0 {
		return "", fmt.Errorf("resolve the account %q: %v", account, callErr)
	}
	text, err := (*syscall.SID)(unsafe.Pointer(&sidBuffer[0])).String()
	if err != nil {
		return "", fmt.Errorf("render the SID of the account %q: %v", account, err)
	}
	return text, nil
}

// managedAgentPolicyDomainWriteProofSlotsForSubject is the subject-aware form: the
// slots are judged as `subject` when it is a live token, and as this process when it
// is zero.
func managedAgentPolicyDomainWriteProofSlotsForSubject(slots []managedAgentPolicyDomainSlot, subject syscall.Token) (string, error) {
	return managedAgentPolicyDomainWriteProofSlotsForSubjectDomain(slots, subject, managedAgentPolicyWriteProofDomain, "")
}

// managedAgentPolicyDomainWriteProofSlotsForSubjectDomain is the domain-aware
// subject form: the :2 four-slot domain passes an empty kind prefix (byte-identical
// to the historical digest), while the :1 identity domain passes the canonical
// identity kind as a body prefix.
func managedAgentPolicyDomainWriteProofSlotsForSubjectDomain(slots []managedAgentPolicyDomainSlot, subject syscall.Token, domain, kindPrefix string) (string, error) {
	if subject == 0 {
		trustee, err := installSourceCurrentUserSIDText()
		if err != nil {
			return "", fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
		}
		return managedAgentPolicyDomainWriteProofBodyForDomain(slots, trustee, domain, kindPrefix)
	}
	// The trustee recorded in the evidence is the SUBJECT's user SID, never the
	// process token's: OpenProcessToken would answer for the process even while a
	// thread impersonates.
	trustee, err := subjectTokenUserSIDText(subject)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
	}
	impersonation, err := duplicateImpersonationToken(subject)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
	}
	defer func() { _ = impersonation.Close() }()
	// G-2: impersonation is thread-scoped, so the WHOLE observation runs on one
	// dedicated OS thread. It is deliberately not the caller's goroutine: a thread
	// that still carries the managed identity after a failed revert must never be
	// handed back to the scheduler, and letting a locked goroutine exit is the only
	// way to guarantee the runtime terminates that thread instead of reusing it.
	type proofResult struct {
		digest string
		err    error
	}
	done := make(chan proofResult, 1)
	go func() {
		runtime.LockOSThread()
		impersonating := false
		reverted := true
		// R3-1: the cleanup decision runs BEFORE the result is published. The whole
		// observation lives in this function so its deferred steps - the unlock
		// decision and the seam hook behind it - have all completed by the time the
		// value is handed to the channel. Sending first would let a caller (or a test
		// restoring the seams) see a result while the dedicated thread's cleanup was
		// still in flight, which is both a race and a blind spot for the G-2 rule.
		result := func() proofResult {
			defer func() {
				// G-2: unlock ONLY when the thread carries no managed identity - either the
				// impersonation never happened, or it was reverted. A failed revert leaves
				// the thread dirty; returning without the unlock lets the runtime terminate
				// it, so no unrelated goroutine can inherit the managed identity.
				if impersonating && !reverted {
					return
				}
				// R2-3: the unlock goes through a seam so a test can prove the polluted
				// thread is never unlocked. Production calls runtime.UnlockOSThread
				// exactly as before.
				managedPolicyUnlockThreadFn()
			}()
			if impersonateErr := managedPolicyImpersonateFn(impersonation); impersonateErr != nil {
				return proofResult{err: fmt.Errorf("%w: impersonate the managed identity: %v", ErrManagedAgentPolicyWriteProof, impersonateErr)}
			}
			impersonating = true
			reverted = false
			// G-7: a kernel-side downgrade of the impersonation level would answer the
			// access checks for a weaker subject than the one recorded, so it refuses.
			if levelErr := managedPolicyImpersonationLevelFn(); levelErr != nil {
				if revertErr := managedPolicyRevertToSelfFn(); revertErr != nil {
					return proofResult{err: fmt.Errorf("%w: impersonate the managed identity: %v (the downgraded thread could not be reverted: %v)", ErrManagedAgentPolicyWriteProof, levelErr, revertErr)}
				}
				reverted = true
				return proofResult{err: fmt.Errorf("%w: impersonate the managed identity: %v", ErrManagedAgentPolicyWriteProof, levelErr)}
			}
			digest, proofErr := managedAgentPolicyDomainWriteProofBodyForDomain(slots, trustee, domain, kindPrefix)
			// The revert is explicit, not deferred, so its failure surfaces as a refusal:
			// an observation taken under an identity that cannot be reverted is not
			// evidence about anything the caller can rely on.
			if revertErr := managedPolicyRevertToSelfFn(); revertErr != nil {
				return proofResult{err: fmt.Errorf("%w: revert the managed identity impersonation: %v", ErrManagedAgentPolicyWriteProof, revertErr)}
			}
			reverted = true
			return proofResult{digest: digest, err: proofErr}
		}()
		done <- result
	}()
	result := <-done
	return result.digest, result.err
}

// managedAgentPolicyDomainWriteProofBodyForDomain is the domain-parameterized form:
// the :2 four-slot call sites pass an empty body prefix (byte-identical digest),
// while the :1 identity domain passes kind + "\n" before the slot lines.
func managedAgentPolicyDomainWriteProofBodyForDomain(slots []managedAgentPolicyDomainSlot, sidText, domain, kindPrefix string) (string, error) {
	observed := make([]string, 0, len(slots))
	var failures []error
	for _, slot := range slots {
		if !slot.present {
			observed = append(observed, managedAgentPolicyDomainEmptySlot)
			continue
		}
		line, granted, objectErr := managedAgentPolicyDomainSlotObservation(slot, sidText)
		if line == "" {
			// P85 R7: an observation that could not render a line keeps its POSITION in
			// the vector and records the canonical empty marker, so a refusal digest still
			// carries the fixed four-slot shape instead of silently becoming shorter.
			line = managedAgentPolicyDomainEmptySlot
		}
		observed = append(observed, line)
		if objectErr != nil {
			failures = append(failures, objectErr)
			continue
		}
		if granted > 0 {
			failures = append(failures, fmt.Errorf("%w: the managed identity can obtain %d mutation right(s) on the %s %q",
				ErrManagedAgentPolicyWriteProof, granted, slot.label, slot.path))
		}
	}
	digest := managedAgentPolicyDomainWriteProofDigest(domain, kindPrefix, observed)
	if len(failures) > 0 {
		return digest, fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, errors.Join(failures...))
	}
	return digest, nil
}

// managedAgentPolicyDomainWriteProofDigest renders one observation vector under
// the given domain and optional body prefix. The four-slot path passes an empty
// prefix and therefore hashes the joined slot lines exactly as before.
func managedAgentPolicyDomainWriteProofDigest(domain, kindPrefix string, observed []string) string {
	body := strings.Join(observed, "\n")
	if kindPrefix != "" {
		body = kindPrefix + "\n" + body
	}
	return evidence.Digest(domain, []byte(body))
}

// managedPolicyObservationAdvapi32 holds the impersonation primitives. They are
// only ever used to OBSERVE as the managed identity; nothing is spawned with them.
var (
	managedPolicyObservationAdvapi32 = syscall.NewLazyDLL("advapi32.dll")
	managedPolicyObservationKernel32 = syscall.NewLazyDLL("kernel32.dll")
	managedPolicyObservationNetapi32 = syscall.NewLazyDLL("netapi32.dll")
	procDuplicateTokenEx             = managedPolicyObservationAdvapi32.NewProc("DuplicateTokenEx")
	procImpersonateLoggedOnUser      = managedPolicyObservationAdvapi32.NewProc("ImpersonateLoggedOnUser")
	procRevertToSelf                 = managedPolicyObservationAdvapi32.NewProc("RevertToSelf")
	procOpenThreadToken              = managedPolicyObservationAdvapi32.NewProc("OpenThreadToken")
	procGetTokenInformation          = managedPolicyObservationAdvapi32.NewProc("GetTokenInformation")
	procGetCurrentThread             = managedPolicyObservationKernel32.NewProc("GetCurrentThread")
	// R2-2: the dedicated subject's account name is resolved to a SID by the same
	// lookup the token's user SID is compared against.
	procManagedPolicyLookupAccountNameW = managedPolicyObservationAdvapi32.NewProc("LookupAccountNameW")
	// P127 r5 finding 1: when the spec leaves Account empty the observation side
	// proves the dedicated token's user SID names a local account.
	procManagedPolicyLookupAccountSidW = managedPolicyObservationAdvapi32.NewProc("LookupAccountSidW")
	// M2 (P127 r8): the local account proof is owned by the MACHINE SID, read from
	// the local SAM through netapi32 and the NetBIOS computer name through
	// kernel32; the LSA account-domain query is no longer an authority for it.
	procManagedPolicyNetGetJoinInformation = managedPolicyObservationNetapi32.NewProc("NetGetJoinInformation")
	procManagedPolicyNetUserEnum           = managedPolicyObservationNetapi32.NewProc("NetUserEnum")
	procManagedPolicyNetApiBufferFree      = managedPolicyObservationNetapi32.NewProc("NetApiBufferFree")
	procManagedPolicyGetComputerNameW      = managedPolicyObservationKernel32.NewProc("GetComputerNameW")
	// P127 r9: NetGetJoinInformation has no domain-controller status (LMJoin.h),
	// so the DC gate reads DSROLE_PRIMARY_DOMAIN_INFO_BASIC.MachineRole from the
	// documented netapi32 role API; the UTF-16 name bound comes from VirtualQuery.
	procManagedPolicyDsRoleGetPrimaryDomainInformation = managedPolicyObservationNetapi32.NewProc("DsRoleGetPrimaryDomainInformation")
	procManagedPolicyDsRoleFreeMemory                  = managedPolicyObservationNetapi32.NewProc("DsRoleFreeMemory")
	procManagedPolicyVirtualQuery                      = managedPolicyObservationKernel32.NewProc("VirtualQuery")
)

// managedPolicyUserInfo0 mirrors USER_INFO_0 (NetUserEnum level 0): the only
// field the machine SID derivation reads is the account name.
type managedPolicyUserInfo0 struct {
	Name *uint16
}

// managedPolicyDsRolePrimaryDomainInfoBasic mirrors
// DSROLE_PRIMARY_DOMAIN_INFO_BASIC (DsRole.h). Go's natural alignment matches
// the SDK layout on both 32-bit and 64-bit Windows: MachineRole (enum, 4 bytes)
// at 0, Flags (ULONG) at 4, DomainNameFlat/DomainNameDns/DomainForestName at
// 8/16/24 (x64) or 8/12/16 (x86), and DomainGuid (GUID, 16 bytes, 4-byte
// alignment) at 32 (x64) or 20 (x86).
type managedPolicyDsRolePrimaryDomainInfoBasic struct {
	MachineRole      int32
	Flags            uint32
	DomainNameFlat   *uint16
	DomainNameDns    *uint16
	DomainForestName *uint16
	DomainGuid       syscall.GUID
}

// managedPolicyMemoryBasicInformation mirrors MEMORY_BASIC_INFORMATION (winnt.h).
// Winnt.h declares WORD PartitionId on _WIN64 only, where the compiler's padding
// before SIZE_T already places RegionSize at offset 24; Go's natural alignment
// puts RegionSize at the same offset on 64-bit and matches the 32-bit layout
// (no PartitionId there) as well.
type managedPolicyMemoryBasicInformation struct {
	BaseAddress       uintptr
	AllocationBase    uintptr
	AllocationProtect uint32
	RegionSize        uintptr
	State             uint32
	Protect           uint32
	Type              uint32
}

// managedPolicyVerifyThreadImpersonationLevel checks the token the kernel actually
// installed on this thread (G-7). DuplicateTokenEx already asks for
// SecurityImpersonation, but the kernel is free to install a weaker level, and an
// observation answered at Identification level cannot read the object at all - so a
// downgrade is refused instead of being reported as a domain verdict.
func managedPolicyVerifyThreadImpersonationLevel() error {
	thread, _, _ := procGetCurrentThread.Call()
	if thread == 0 {
		return fmt.Errorf("obtain the current thread handle")
	}
	var token syscall.Token
	if ok, _, callErr := procOpenThreadToken.Call(uintptr(thread), uintptr(syscall.TOKEN_QUERY), 1, uintptr(unsafe.Pointer(&token))); ok == 0 {
		return fmt.Errorf("open the thread token: %v", callErr)
	}
	defer func() { _ = token.Close() }()
	var level uint32
	var returned uint32
	if ok, _, callErr := procGetTokenInformation.Call(uintptr(token), uintptr(tokenImpersonationLevelInformation), uintptr(unsafe.Pointer(&level)), unsafe.Sizeof(level), uintptr(unsafe.Pointer(&returned))); ok == 0 {
		return fmt.Errorf("read the thread impersonation level: %v", callErr)
	}
	if level < managedSecurityImpersonation {
		return fmt.Errorf("the thread impersonation level %d is below SecurityImpersonation", level)
	}
	return nil
}

// managedPolicyImpersonationLevelFn is the level-check seam. Production keeps the
// real kernel check; a test that fakes a successful impersonation stubs it so the
// fault-injection faces stay about the step they name.
// test seam; production value unchanged; documented at slice closeout
var managedPolicyImpersonationLevelFn = managedPolicyVerifyThreadImpersonationLevel

// managedPolicyImpersonateFn installs one impersonation token on the calling
// thread. It is a variable so a test can drive the two failure faces of the
// observation - impersonation and revert - without needing a token the kernel
// refuses.
// test seam; production value unchanged; documented at slice closeout
var managedPolicyImpersonateFn = func(token syscall.Token) error {
	if ok, _, callErr := procImpersonateLoggedOnUser.Call(uintptr(token)); ok == 0 {
		return callErr
	}
	return nil
}

// managedPolicyRevertToSelfFn ends the thread impersonation installed by
// managedPolicyImpersonateFn.
// test seam; production value unchanged; documented at slice closeout
var managedPolicyRevertToSelfFn = func() error {
	if ok, _, callErr := procRevertToSelf.Call(); ok == 0 {
		return callErr
	}
	return nil
}

// managedPolicyUnlockThreadFn is the G-2 unlock of the dedicated OS thread. It is a
// variable so a test can prove the unlock is skipped after a failed revert: the
// thread must be terminated by the runtime, never returned to the pool.
// test seam; production value unchanged; documented at slice closeout
var managedPolicyUnlockThreadFn = func() { runtime.UnlockOSThread() }

// subjectTokenUserSIDText renders the user SID of the subject token.
func subjectTokenUserSIDText(token syscall.Token) (string, error) {
	user, err := token.GetTokenUser()
	if err != nil || user == nil || user.User.Sid == nil {
		return "", fmt.Errorf("read the managed identity user: %v", err)
	}
	text, err := user.User.Sid.String()
	if err != nil {
		return "", fmt.Errorf("render the managed identity user SID: %v", err)
	}
	return text, nil
}

// duplicateImpersonationToken turns the subject into an impersonation token that
// can be handed to ImpersonateLoggedOnUser. DuplicateTokenEx is mandatory, not a
// convenience: it is the call that CONVERTS the subject - primary or already
// impersonation - into an impersonation-level token (TokenImpersonation at
// SecurityImpersonation) that ImpersonateLoggedOnUser accepts; passing a primary
// token straight in would fail. The handle needs TOKEN_IMPERSONATE as well:
// ImpersonateLoggedOnUser installs the token on the thread, which is an
// impersonation operation on that handle.
func duplicateImpersonationToken(subject syscall.Token) (syscall.Token, error) {
	var impersonation syscall.Handle
	ok, _, callErr := procDuplicateTokenEx.Call(
		uintptr(subject),
		uintptr(syscall.TOKEN_QUERY|syscall.TOKEN_DUPLICATE|syscall.TOKEN_IMPERSONATE),
		0,
		uintptr(managedSecurityImpersonation),
		uintptr(managedTokenImpersonation),
		uintptr(unsafe.Pointer(&impersonation)),
	)
	if ok == 0 {
		return 0, fmt.Errorf("duplicate the managed identity token for impersonation: %v", callErr)
	}
	return syscall.Token(impersonation), nil
}

// managedAgentPolicyDomainSlotObservation judges one present slot and renders its
// observation line (which is returned even when the verdict refuses).
//
// P85 design rev 4, sections 1 and 3:
//   - a handle-form slot takes its identity from the handle, and the path must
//     still address that same object before AND after the probes (the identity
//     sandwich), so a name that moved off the handle refuses;
//   - the name CHAIN is classified with the same root-chain walk the verified
//     binding uses, so a reparse point anywhere in the chain refuses instead of
//     being followed by the kernel.
//
// P85 R7 (review r6 finding): every BY-NAME read of this observation - the
// per-right access checks and the DACL digest (GetNamedSecurityInfoW) - sits
// between the two chain classifications and the two identity comparisons, so the
// DACL that enters the digest describes the object the handle addresses.
func managedAgentPolicyDomainSlotObservation(slot managedAgentPolicyDomainSlot, sidText string) (string, int, error) {
	handleIdentity := ""
	if slot.dir != nil {
		identity, err := slot.dir.FileID()
		if err != nil {
			return "", 0, fmt.Errorf("%w: identify the %s handle %q: %v", ErrManagedAgentPolicyWriteProof, slot.label, slot.path, err)
		}
		handleIdentity = string(identity)
	} else if slot.file != nil {
		identity, err := slot.file.FileID()
		if err != nil {
			return "", 0, fmt.Errorf("%w: identify the %s handle %q: %v", ErrManagedAgentPolicyWriteProof, slot.label, slot.path, err)
		}
		handleIdentity = identity
	}
	if err := evidence.ClassifyRootChainNoReparse(slot.path, slot.isDir); err != nil {
		return "", 0, fmt.Errorf("%w: classify the root chain of the %s %q: %v", ErrManagedAgentPolicyWriteProof, slot.label, slot.path, err)
	}
	before, err := evidence.FileIDAt(slot.path)
	if err != nil {
		return "", 0, fmt.Errorf("%w: identify the %s %q: %v", ErrManagedAgentPolicyWriteProof, slot.label, slot.path, err)
	}
	if handleIdentity != "" && string(before) != handleIdentity {
		return "", 0, fmt.Errorf("%w: the %s %q no longer names the object its handle addresses (%s != %s)",
			ErrManagedAgentPolicyWriteProof, slot.label, slot.path, before, handleIdentity)
	}
	rights := installSourceFileMutationRights
	if slot.isDir {
		rights = installSourceDirectoryMutationRights
	}
	granted, denied, err := installSourceMutationAccess(slot.path, slot.isDir, rights)
	if err != nil {
		return "", 0, fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
	}
	// P85 R7 (review r6 finding): the DACL digest is a BY-NAME read
	// (GetNamedSecurityInfoW), so it belongs INSIDE the sandwich. Taking it after the
	// closing comparison would describe a name that nothing re-checked afterwards.
	descriptor, err := installSourceDescriptorDigest(slot.path)
	if err != nil {
		return "", 0, fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
	}
	// The closing half of the sandwich runs after every by-name read: the root chain
	// must still be reparse-free and the name must still address the object it started
	// on, so the recorded DACL describes the object that was judged.
	if err := evidence.ClassifyRootChainNoReparse(slot.path, slot.isDir); err != nil {
		return "", 0, fmt.Errorf("%w: re-classify the root chain of the %s %q after its access probes: %v", ErrManagedAgentPolicyWriteProof, slot.label, slot.path, err)
	}
	after, err := evidence.FileIDAt(slot.path)
	if err != nil {
		return "", 0, fmt.Errorf("%w: re-identify the %s %q: %v", ErrManagedAgentPolicyWriteProof, slot.label, slot.path, err)
	}
	if after != before {
		return "", 0, fmt.Errorf("%w: the %s %q changed identity during its access probes (%s != %s)",
			ErrManagedAgentPolicyWriteProof, slot.label, slot.path, after, before)
	}
	identity := handleIdentity
	if identity == "" {
		identity = string(before)
	}
	line := strings.ToLower(slot.path) + "\n" +
		"id:" + identity + "\n" +
		"granted:" + installSourceRightsText(granted) + "\n" +
		"denied:" + installSourceRightsText(denied) + "\n" +
		"dacl:" + descriptor + "\n" +
		"trustee:" + sidText
	return line, len(granted), nil
}
