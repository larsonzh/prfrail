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

// managedPolicyRequireRestrictedSubject pins the SHAPE of a restricted subject
// token (R2-2, tightened by R3-2). Accepting any non-zero handle would let a plain
// operator token, or an account token, be observed as if it were the
// least-privilege identity the production derivation produces. The accepted shape
// is exactly that derivation's output:
//
//   - a PRIMARY token;
//   - the CALLER's own user SID (CreateRestrictedToken does not change the token
//     user);
//   - a restricting list that is exactly the closed-set expectation - the
//     Everyone/Users/LOCAL trio plus the legal subset the spec adds (G-1), never
//     "some" non-empty list, because a shorter or longer list is a different
//     subject than the one the spawn would run under;
//   - the Administrators group present as DENY-ONLY (M-6.2), which is what proves
//     the derivation's deny-only half actually ran.
func managedPolicyRequireRestrictedSubject(spec guard.ProcessIdentitySpec, token syscall.Token) error {
	primary, err := managedPolicyTokenIsPrimary(token)
	if err != nil {
		return fmt.Errorf("%w: the %q subject token: %v", ErrManagedAgentPolicyWriteProof, guard.IdentityRestricted, err)
	}
	if !primary {
		return fmt.Errorf("%w: the %q subject token is not a primary token", ErrManagedAgentPolicyWriteProof, guard.IdentityRestricted)
	}
	subject, err := subjectTokenUserSIDText(token)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
	}
	caller, err := installSourceCurrentUserSIDText()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
	}
	if !strings.EqualFold(subject, caller) {
		return fmt.Errorf("%w: the %q subject user %s is not the caller %s", ErrManagedAgentPolicyWriteProof, guard.IdentityRestricted, subject, caller)
	}
	expected, err := managedPolicyExpectedRestrictedSIDs(spec)
	if err != nil {
		return err
	}
	actual, err := managedPolicyTokenRestrictedSIDTexts(token)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
	}
	if !managedPolicySameSIDSet(actual, expected) {
		return fmt.Errorf("%w: the %q subject token carries the restricting SIDs %v instead of the expected closed set %v",
			ErrManagedAgentPolicyWriteProof, guard.IdentityRestricted, actual, expected)
	}
	denyOnly, err := managedPolicyTokenGroupIsDenyOnly(token, managedPolicyDenyOnlyGroupSID)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
	}
	if !denyOnly {
		return fmt.Errorf("%w: the %q subject token does not carry %s as a deny-only group, so the least-privilege derivation's deny-only half did not run",
			ErrManagedAgentPolicyWriteProof, guard.IdentityRestricted, managedPolicyDenyOnlyGroupSID)
	}
	return nil
}

// managedPolicyRequireDedicatedSubject pins the SHAPE of a dedicated subject token
// (R2-2, tightened by R3-2): the spec must name the account, the name must resolve
// to a local SID, and the token must be that account's OWN logon token - a PRIMARY
// token with NO restricting list and the pinned account's user SID. A token that
// merely exists is refused, because an observation taken as the wrong subject is
// evidence about the wrong subject; a restricted token derived from the same
// account is refused too, because it is not the credential's logon token.
func managedPolicyRequireDedicatedSubject(spec guard.ProcessIdentitySpec, token syscall.Token) error {
	account := strings.TrimSpace(spec.Account)
	if account == "" {
		return fmt.Errorf("%w: the %q identity must name the account its subject token belongs to", ErrManagedAgentPolicyWriteProof, guard.IdentityDedicated)
	}
	primary, err := managedPolicyTokenIsPrimary(token)
	if err != nil {
		return fmt.Errorf("%w: the %q subject token: %v", ErrManagedAgentPolicyWriteProof, guard.IdentityDedicated, err)
	}
	if !primary {
		return fmt.Errorf("%w: the %q subject token is not a primary token", ErrManagedAgentPolicyWriteProof, guard.IdentityDedicated)
	}
	restricted, err := managedPolicyTokenRestrictedSIDTexts(token)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
	}
	if len(restricted) > 0 {
		return fmt.Errorf("%w: the %q subject token carries the restricting SIDs %v, so it is not the pinned account's own logon token",
			ErrManagedAgentPolicyWriteProof, guard.IdentityDedicated, restricted)
	}
	expected, err := managedPolicyAccountSIDText(account)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
	}
	subject, err := subjectTokenUserSIDText(token)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
	}
	if !strings.EqualFold(subject, expected) {
		return fmt.Errorf("%w: the %q subject user %s is not the pinned account %q (%s)", ErrManagedAgentPolicyWriteProof, guard.IdentityDedicated, subject, account, expected)
	}
	return nil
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

// managedPolicyTokenGroupIsDenyOnly reports whether one named group appears in the
// token's group list with SE_GROUP_USE_FOR_DENY_ONLY. A group that is absent is
// reported as "not deny-only", so the caller refuses: an absent Administrators entry
// means the derivation's deny-only half did not produce this token.
func managedPolicyTokenGroupIsDenyOnly(token syscall.Token, sidText string) (bool, error) {
	attributes, found, err := managedPolicyTokenGroupAttributes(token, sidText)
	if err != nil {
		return false, err
	}
	if !found {
		return false, nil
	}
	return attributes&managedPolicyGroupUseForDenyOnly != 0, nil
}

// managedPolicyTokenGroupAttributes returns the attributes of one named group in
// the token's group list. A read failure is reported, never folded into "absent".
func managedPolicyTokenGroupAttributes(token syscall.Token, sidText string) (uint32, bool, error) {
	var size uint32
	ok, _, callErr := procGetTokenInformation.Call(
		uintptr(token),
		uintptr(managedPolicyTokenGroupsClass),
		0,
		0,
		uintptr(unsafe.Pointer(&size)),
	)
	if ok == 0 && size < 4 {
		return 0, false, fmt.Errorf("size the token group list: %v", callErr)
	}
	if size < 4 {
		return 0, false, nil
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
		return 0, false, fmt.Errorf("read the token group list: %v", callErr)
	}
	header := (*managedPolicyTokenGroups)(unsafe.Pointer(&buffer[0]))
	offset := int(unsafe.Offsetof(managedPolicyTokenGroups{}.Groups))
	entrySize := int(unsafe.Sizeof(managedPolicySIDAndAttributes{}))
	if entrySize <= 0 || int(header.GroupCount) > (len(buffer)-offset)/entrySize {
		return 0, false, fmt.Errorf("read the token group list: the reported count %d does not fit the %d-byte buffer", header.GroupCount, len(buffer))
	}
	for _, entry := range unsafe.Slice(&header.Groups[0], int(header.GroupCount)) {
		if entry.Sid == nil {
			continue
		}
		text, err := entry.Sid.String()
		if err != nil {
			continue
		}
		if strings.EqualFold(text, sidText) {
			return entry.Attributes, true, nil
		}
	}
	return 0, false, nil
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
	if subject == 0 {
		trustee, err := installSourceCurrentUserSIDText()
		if err != nil {
			return "", fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, err)
		}
		return managedAgentPolicyDomainWriteProofBody(slots, trustee)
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
			digest, proofErr := managedAgentPolicyDomainWriteProofBody(slots, trustee)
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

// managedAgentPolicyDomainWriteProofBody runs the per-right probes under whatever
// identity the calling thread currently carries and renders the observed vector.
func managedAgentPolicyDomainWriteProofBody(slots []managedAgentPolicyDomainSlot, sidText string) (string, error) {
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
	digest := evidence.Digest(managedAgentPolicyWriteProofDomain, []byte(strings.Join(observed, "\n")))
	if len(failures) > 0 {
		return digest, fmt.Errorf("%w: %v", ErrManagedAgentPolicyWriteProof, errors.Join(failures...))
	}
	return digest, nil
}

// managedPolicyObservationAdvapi32 holds the impersonation primitives. They are
// only ever used to OBSERVE as the managed identity; nothing is spawned with them.
var (
	managedPolicyObservationAdvapi32 = syscall.NewLazyDLL("advapi32.dll")
	managedPolicyObservationKernel32 = syscall.NewLazyDLL("kernel32.dll")
	procDuplicateTokenEx             = managedPolicyObservationAdvapi32.NewProc("DuplicateTokenEx")
	procImpersonateLoggedOnUser      = managedPolicyObservationAdvapi32.NewProc("ImpersonateLoggedOnUser")
	procRevertToSelf                 = managedPolicyObservationAdvapi32.NewProc("RevertToSelf")
	procOpenThreadToken              = managedPolicyObservationAdvapi32.NewProc("OpenThreadToken")
	procGetTokenInformation          = managedPolicyObservationAdvapi32.NewProc("GetTokenInformation")
	procGetCurrentThread             = managedPolicyObservationKernel32.NewProc("GetCurrentThread")
	// R2-2: the dedicated subject's account name is resolved to a SID by the same
	// lookup the token's user SID is compared against.
	procManagedPolicyLookupAccountNameW = managedPolicyObservationAdvapi32.NewProc("LookupAccountNameW")
)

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
