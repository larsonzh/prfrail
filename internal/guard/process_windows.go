//go:build windows

package guard

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// The Windows ownership anchor is the Job object. It is created before the child
// exists and handed to CreateProcess through PROC_THREAD_ATTRIBUTE_JOB_LIST, so
// the child is inside the job at the instant it is created - before any code of
// the host runs again. With CREATE_SUSPENDED the child cannot execute a single
// instruction before guard resumes it, which is what makes "ownership before
// execution" a structural property instead of a timing assumption
// (docs/validation/evidence/P41-T027B-SPAWN-OWNERSHIP/01-arch-design/review.md
// section 2 Q2). EXTENDED_STARTUPINFO_PRESENT is what makes the attribute list apply;
// without it CreateProcess silently ignores lpAttributeList.
const (
	jobObjectExtendedLimitInformation = 9
	jobObjectLimitKillOnJobClose      = 0x00002000
	processQueryLimitedInformation    = 0x1000
	createSuspended                   = 0x00000004
	createUnicodeEnvironment          = 0x00000400
	createExtendedStartupInfoPresent  = 0x00080000
	startfUseStdHandles               = 0x00000100
	procThreadAttributeJobList        = 0x0002000D
	procThreadAttributeHandleList     = 0x00020002
	handleFlagInherit                 = 0x00000001
	errorInvalidParameter             = syscall.Errno(87)
)

// S2 managed-identity constants: a batch logon (no interactive session) and a
// generic Credential Manager entry are the two shapes the launcher supports.
const (
	logon32LogonBatch      = 4
	logon32ProviderDefault = 0
	credTypeGeneric        = 1
	disableMaxPrivilege    = 0x00000001
	// managedRestrictedDenyAdministrators is the deny-only SID every restricted
	// token carries: the derived token must not act as an administrator.
	managedRestrictedDenyAdministrators = "S-1-5-32-544"
	// managedRestrictedEveryone, managedRestrictedUsers and managedRestrictedLocal
	// are the default restricting SIDs: the derived process may reach exactly what
	// Everyone, Users and LOCAL may reach.
	managedRestrictedEveryone = "S-1-1-0"
	managedRestrictedUsers    = "S-1-5-32-545"
	managedRestrictedLocal    = "S-1-2-0"
)

// managedCredentialTarget names the Credential Manager entry that carries the
// dedicated logon credential. It is a variable rather than a constant for one
// reason only: a test can point the derivation at a probe entry it created and
// deletes again, so the logon-failure face is exercised without touching the
// operator's real credential. Production never writes it and always reads the
// single entry named here.
// test seam; production value unchanged; documented at slice closeout
var managedCredentialTarget = "proofrail/agent-runner"

// managedCredentialWipeHook observes the credential buffer AFTER it has been
// zeroed and BEFORE CredFree releases it (R2-4). Production keeps it nil; a test
// installs a capture so the wiped bytes are mechanically provable instead of
// merely asserted by reading the source.
// test seam; production nil; documented at slice closeout
var managedCredentialWipeHook func(blob []byte)

var (
	kernel32                      = syscall.NewLazyDLL("kernel32.dll")
	advapi32                      = syscall.NewLazyDLL("advapi32.dll")
	procCreateJobObjectW          = kernel32.NewProc("CreateJobObjectW")
	procSetInformationJobObject   = kernel32.NewProc("SetInformationJobObject")
	procTerminateJobObject        = kernel32.NewProc("TerminateJobObject")
	procOpenProcess               = kernel32.NewProc("OpenProcess")
	procGetProcessTimes           = kernel32.NewProc("GetProcessTimes")
	procGetExitCodeProcess        = kernel32.NewProc("GetExitCodeProcess")
	procIsProcessInJob            = kernel32.NewProc("IsProcessInJob")
	procInitializeProcThreadAttrs = kernel32.NewProc("InitializeProcThreadAttributeList")
	procUpdateProcThreadAttribute = kernel32.NewProc("UpdateProcThreadAttribute")
	procDeleteProcThreadAttrs     = kernel32.NewProc("DeleteProcThreadAttributeList")
	procCreateProcessW            = kernel32.NewProc("CreateProcessW")
	// CreateProcessAsUserW takes the derived identity token as its first argument
	// and is otherwise identical to CreateProcessW; the Job list attribute, the
	// suspended flag and the environment/handle discipline are unchanged. G-8: the
	// function is exported by advapi32.dll, so it is bound there instead of relying
	// on the kernel32 forwarder.
	procCreateProcessAsUserW = advapi32.NewProc("CreateProcessAsUserW")
	ntdll                    = syscall.NewLazyDLL("ntdll.dll")
	procNtResumeProcess      = ntdll.NewProc("NtResumeProcess")

	// The managed-identity derivation primitives (S2). LogonUserW produces a batch
	// logon primary token from a Credential Manager secret; CreateRestrictedToken
	// produces a least-privilege primary token; CredReadW/CredFree own the stored
	// credential. The observation half (DuplicateTokenEx/ImpersonateLoggedOnUser/
	// RevertToSelf) is not declared here: it lives in the adapters package, which
	// owns the impersonated policy probe, so this package never impersonates.
	procLogonUserW            = advapi32.NewProc("LogonUserW")
	procCreateRestrictedToken = advapi32.NewProc("CreateRestrictedToken")
	procCredReadW             = advapi32.NewProc("CredReadW")
	procCredFree              = advapi32.NewProc("CredFree")

	// The borrowed-lease binding validation (S2/A4). A borrowed handle is checked
	// against the declared identity binding before it can reach CreateProcessAsUserW,
	// so the token's shape is read through the same token primitives the derivation
	// uses (token type, restricting SID list, token groups, local account SID).
	procGetTokenInformation = advapi32.NewProc("GetTokenInformation")
	procLookupAccountNameW  = advapi32.NewProc("LookupAccountNameW")
)

// Token information classes and constants the borrowed-lease binding validation
// reads; the standard library exposes none of the restricted-SID-list surface.
const (
	managedTokenTypeClass           = 8  // TokenType
	managedTokenRestrictedSidsClass = 11 // TokenRestrictedSids
	managedTokenTypePrimary         = 1
	managedErrorInvalidParameter    = syscall.Errno(87)
	managedErrorInsufficientBuffer  = syscall.Errno(122)
)

// sidAndAttributes mirrors SID_AND_ATTRIBUTES for CreateRestrictedToken.
type sidAndAttributes struct {
	Sid        *syscall.SID
	Attributes uint32
}

// credentialRecord mirrors CREDENTIAL for CredReadW. The layout matches the
// Windows SDK definition on amd64, where Go's field alignment is identical.
type credentialRecord struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        syscall.Filetime
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

type basicLimitInformation struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}

type ioCounters struct {
	ReadOperationCount  uint64
	WriteOperationCount uint64
	OtherOperationCount uint64
	ReadTransferCount   uint64
	WriteTransferCount  uint64
	OtherTransferCount  uint64
}

type extendedLimitInformation struct {
	BasicLimitInformation basicLimitInformation
	IoInfo                ioCounters
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

// startupInfoEX is STARTUPINFOEXW: the plain STARTUPINFO followed by the
// attribute list pointer. syscall.StartupInfo has exactly the layout of the C
// struct (104 bytes on amd64, 112 for the extended form).
type startupInfoEX struct {
	StartupInfo   syscall.StartupInfo
	AttributeList uintptr
}

type processInformation struct {
	Process   syscall.Handle
	Thread    syscall.Handle
	ProcessID uint32
	ThreadID  uint32
}

// platformProcess owns the Job object handle. Several goroutines may stop and close
// concurrently (a Run racing two Terminate calls), so every handle use is
// serialised and close is idempotent.
type platformProcess struct {
	mu  sync.Mutex
	job syscall.Handle
	// process is the handle of the spawned process, captured only so resume can
	// reach it; the process handle itself is closed with the platform handle.
	process syscall.Handle
	// releases counts real Job handle releases. close only ever closes a live
	// handle, so the count stops at 1; a same-package test uses closeCount to pin
	// that the handle is released exactly once.
	releases int
	// envClearHook is an unexported test seam (F7): it observes the widened
	// environment block after the deferred clear ran, on both the success and the
	// failure path. Production code never sets it.
	envClearHook func(block []uint16)
}

func (process *platformProcess) jobHandle() (syscall.Handle, bool) {
	process.mu.Lock()
	defer process.mu.Unlock()
	return process.job, process.job != 0
}

func (process *platformProcess) processHandle() (syscall.Handle, bool) {
	process.mu.Lock()
	defer process.mu.Unlock()
	return process.process, process.process != 0
}

// preparePlatformProcess builds the ownership anchor: the Job object the child is
// created in. The creation attributes themselves are built per spawn, because they
// also carry the exact list of handles the child inherits.
func preparePlatformProcess() (*platformProcess, error) {
	handle, _, callErr := procCreateJobObjectW.Call(0, 0)
	if handle == 0 {
		return nil, callErr
	}
	job := syscall.Handle(handle)
	info := extendedLimitInformation{}
	info.BasicLimitInformation.LimitFlags = jobObjectLimitKillOnJobClose
	ok, _, callErr := procSetInformationJobObject.Call(handle, jobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info))
	if ok == 0 {
		syscall.CloseHandle(job)
		return nil, callErr
	}
	return &platformProcess{job: job}, nil
}

// buildCreationAttributes builds the STARTUPINFOEX attribute list of one spawn:
//
//   - PROC_THREAD_ATTRIBUTE_JOB_LIST makes the child a member of the managed job at
//     the instant it is created;
//   - PROC_THREAD_ATTRIBUTE_HANDLE_LIST restricts inheritance to exactly the three
//     standard handles of this spawn. Without it bInheritHandles would hand the
//     child every inheritable handle in the host - including the pipe ends of a
//     spawn running concurrently in another goroutine - and a child that keeps a
//     stranger's pipe open would keep that spawn's reader from ever seeing
//     end-of-file. os/exec makes the same guarantee the same way.
func buildCreationAttributes(job syscall.Handle, inherited []syscall.Handle) (uintptr, []byte, error) {
	const attributeCount = 2
	var size uintptr
	_, _, _ = procInitializeProcThreadAttrs.Call(0, attributeCount, 0, uintptr(unsafe.Pointer(&size)))
	if size == 0 {
		return 0, nil, errors.New("initialize the process thread attribute list: no size")
	}
	buffer := make([]byte, size)
	list := uintptr(unsafe.Pointer(&buffer[0]))
	if ok, _, callErr := procInitializeProcThreadAttrs.Call(list, attributeCount, 0, uintptr(unsafe.Pointer(&size))); ok == 0 {
		return 0, nil, fmt.Errorf("initialize the process thread attribute list: %w", callErr)
	}
	jobValue := uintptr(job)
	if ok, _, callErr := procUpdateProcThreadAttribute.Call(
		list,
		0,
		procThreadAttributeJobList,
		uintptr(unsafe.Pointer(&jobValue)),
		unsafe.Sizeof(jobValue),
		0,
		0,
	); ok == 0 {
		procDeleteProcThreadAttrs.Call(list)
		return 0, nil, fmt.Errorf("attach the job list attribute: %w", callErr)
	}
	handleList := make([]syscall.Handle, len(inherited))
	copy(handleList, inherited)
	if len(handleList) > 0 {
		if ok, _, callErr := procUpdateProcThreadAttribute.Call(
			list,
			0,
			procThreadAttributeHandleList,
			uintptr(unsafe.Pointer(&handleList[0])),
			uintptr(len(handleList))*unsafe.Sizeof(handleList[0]),
			0,
			0,
		); ok == 0 {
			procDeleteProcThreadAttrs.Call(list)
			return 0, nil, fmt.Errorf("attach the handle list attribute: %w", callErr)
		}
	}
	return list, buffer, nil
}

// deriveManagedIdentityTokenForLease derives the run-level managed identity LEASE
// through the same derivation the spawn uses and returns an opaque lease carrying
// the derivation-source binding (kind / account / effective SID sets) beside the
// primary token handle. Every failure keeps the ErrSpawnOwnership wrap and never
// falls back to the operator's token.
func deriveManagedIdentityTokenForLease(identity ProcessIdentitySpec) (*ManagedIdentityLease, error) {
	switch identity.Kind {
	case "", IdentityCurrent:
		spec := identity
		if err := managedCurrentIdentityOptionsRefused(&spec); err != nil {
			return nil, err
		}
		return nil, nil
	case IdentityRestricted:
		token, deny, restricted, err := managedDeriveRestrictedIdentity(identity)
		if err != nil {
			return nil, err
		}
		return &ManagedIdentityLease{
			state:          &managedIdentityLeaseState{handle: uintptr(token)},
			kind:           IdentityRestricted,
			denyOnlySIDs:   deny,
			restrictedSIDs: restricted,
			derived:        true,
		}, nil
	case IdentityDedicated:
		token, account, err := managedDeriveDedicatedIdentity(identity)
		if err != nil {
			return nil, err
		}
		return &ManagedIdentityLease{
			state:   &managedIdentityLeaseState{handle: uintptr(token)},
			kind:    IdentityDedicated,
			account: account,
			derived: true,
		}, nil
	case IdentityAppContainer:
		return nil, fmt.Errorf("%w: appcontainer identity is unsupported in S2", ErrSpawnOwnership)
	default:
		return nil, fmt.Errorf("%w: unknown managed identity kind %q", ErrSpawnOwnership, identity.Kind)
	}
}

// closeManagedIdentityLease closes one derived lease handle and invalidates every
// copy sharing its state; nil and an already closed lease are no-ops.
func closeManagedIdentityLease(lease *ManagedIdentityLease) {
	handle := takeManagedIdentityLeaseHandle(lease)
	if handle == 0 {
		return
	}
	_ = syscall.Token(handle).Close()
}

// deriveManagedIdentityToken turns the identity description of one spawn into a
// primary token, or into 0 meaning "the operator's own identity". Every failure is
// wrapped in ErrSpawnOwnership and NONE of them falls back to the operator's token:
// a managed process the caller asked to run as another identity must never silently
// run as the operator.
func deriveManagedIdentityToken(spec *ProcessSpec) (syscall.Token, error) {
	switch spec.Identity.Kind {
	case "", IdentityCurrent:
		// G-6: the operator identity carries no identity options. A spec that names
		// an account or a SID list while asking for the operator's own token is
		// malformed and is refused instead of silently running as the operator with
		// the options ignored.
		if err := managedCurrentIdentityOptionsRefused(&spec.Identity); err != nil {
			return 0, err
		}
		return 0, nil
	case IdentityRestricted:
		return deriveRestrictedToken(spec)
	case IdentityDedicated:
		return deriveDedicatedToken(spec)
	case IdentityAppContainer:
		return 0, fmt.Errorf("%w: appcontainer identity is unsupported in S2", ErrSpawnOwnership)
	default:
		return 0, fmt.Errorf("%w: unknown managed identity kind %q", ErrSpawnOwnership, spec.Identity.Kind)
	}
}

// deriveRestrictedToken builds a least-privilege primary token from the operator's
// own token. CreateRestrictedToken derives a token of the SAME type as its input,
// so the process primary token yields a primary token that CreateProcessAsUser can
// use directly.
//
// M-6.2 (fail-closed union, deny-only half): a caller-supplied deny-only SID ADDS
// to the mandatory ones and can never remove them. The deny-only list ALWAYS
// carries Administrators and the operator's own SID, and every entry there NARROWS
// the rights of the derived token.
//
// G-1 (closed set, restricting half): the restricting SIDs are the ALLOW list of
// Windows' second access check, so adding one WIDENS what the derived process may
// reach. A spec may therefore only name SIDs from the default trio (Everyone,
// Users, LOCAL); the trio is always present and any other SID refuses the
// derivation instead of weakening the least-privilege token.
func deriveRestrictedToken(spec *ProcessSpec) (syscall.Token, error) {
	token, _, _, err := managedDeriveRestrictedIdentity(spec.Identity)
	return token, err
}

// managedDeriveRestrictedIdentity is the shared restricted derivation. It returns
// the primary token AND the canonical effective deny-only / restricting SID sets
// the token was derived with, so the run-level lease can carry the derivation
// source binding without re-inspecting the token later.
func managedDeriveRestrictedIdentity(identity ProcessIdentitySpec) (syscall.Token, []string, []string, error) {
	spec := &ProcessSpec{Identity: identity}
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		return 0, nil, nil, fmt.Errorf("%w: obtain the process handle: %v", ErrSpawnOwnership, err)
	}
	var base syscall.Token
	if err := syscall.OpenProcessToken(process, syscall.TOKEN_QUERY|syscall.TOKEN_DUPLICATE|syscall.TOKEN_ASSIGN_PRIMARY, &base); err != nil {
		return 0, nil, nil, fmt.Errorf("%w: open the operator token: %v", ErrSpawnOwnership, err)
	}
	defer func() { _ = base.Close() }()
	// The operator's own SID is deny-only as well, so an ACE that grants the
	// operator directly cannot re-grant the derived process that access.
	caller, callerErr := managedTokenUserSIDText(base)
	if callerErr != nil {
		return 0, nil, nil, callerErr
	}
	denyTexts, restrictedTexts, err := managedRestrictedSIDLists(spec, caller)
	if err != nil {
		return 0, nil, nil, err
	}
	denyLease, err := managedCanonicalSIDTexts(denyTexts)
	if err != nil {
		return 0, nil, nil, err
	}
	restrictedLease, err := managedCanonicalSIDTexts(restrictedTexts)
	if err != nil {
		return 0, nil, nil, err
	}
	// G-8: CreateRestrictedToken marks every SidsToDisable entry deny-only itself,
	// so the SID_AND_ATTRIBUTES attributes of that array are zero.
	deny, err := managedSidAndAttributes(denyTexts, 0)
	if err != nil {
		return 0, nil, nil, err
	}
	restrict, err := managedSidAndAttributes(restrictedTexts, 0)
	if err != nil {
		return 0, nil, nil, err
	}
	var derived syscall.Handle
	created, _, callErr := procCreateRestrictedToken.Call(
		uintptr(base),
		uintptr(disableMaxPrivilege),
		uintptr(len(deny)),
		uintptr(unsafe.Pointer(&deny[0])),
		0,
		0,
		uintptr(len(restrict)),
		uintptr(unsafe.Pointer(&restrict[0])),
		uintptr(unsafe.Pointer(&derived)),
	)
	// The SID arrays only have to stay alive across the call.
	runtime.KeepAlive(deny)
	runtime.KeepAlive(restrict)
	if created == 0 {
		return 0, nil, nil, fmt.Errorf("%w: create the restricted identity token: %v", ErrSpawnOwnership, callErr)
	}
	return syscall.Token(derived), denyLease, restrictedLease, nil
}

// managedCanonicalSIDTexts renders the canonical form of each SID text, dropping
// duplicates by canonical rendering while preserving the caller's order. The lease
// and the borrowed binding both compare canonical sets, so spelling and repetition
// never change a verdict.
func managedCanonicalSIDTexts(texts []string) ([]string, error) {
	result := make([]string, 0, len(texts))
	seen := make(map[string]bool, len(texts))
	for _, text := range texts {
		canonical, err := managedCanonicalSIDText(text)
		if err != nil {
			return nil, err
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

// managedRestrictedSIDLists resolves the two SID text lists CreateRestrictedToken
// is called with.
//
// The deny-only list keeps the M-6.2 UNION semantics: the mandatory entries come
// FIRST and the spec can only add further deny-only SIDs, each of which narrows the
// derived token.
//
// The restricting list is a CLOSED SET (G-1): its entries are the allow list of the
// second access check, so a caller-supplied SID would WEAKEN the restriction. A
// spec may name only SIDs already in the default trio; anything else refuses. The
// trio is always present, and duplicates are dropped later by canonical rendering.
func managedRestrictedSIDLists(spec *ProcessSpec, caller string) (deny []string, restricted []string, err error) {
	deny = append([]string{managedRestrictedDenyAdministrators, caller}, spec.Identity.DenyOnlySIDs...)
	restricted = []string{managedRestrictedEveryone, managedRestrictedUsers, managedRestrictedLocal}
	allowed := make(map[string]bool, len(restricted))
	for _, text := range restricted {
		canonical, canonicalErr := managedCanonicalSIDText(text)
		if canonicalErr != nil {
			return nil, nil, canonicalErr
		}
		allowed[canonical] = true
	}
	for _, text := range spec.Identity.RestrictedSIDs {
		canonical, canonicalErr := managedCanonicalSIDText(text)
		if canonicalErr != nil {
			return nil, nil, canonicalErr
		}
		if !allowed[canonical] {
			return nil, nil, fmt.Errorf("%w: the restricting SID %q is outside the closed set (Everyone, Users, LOCAL); a restricting SID is an allow-list entry, so adding one would widen the derived token", ErrSpawnOwnership, text)
		}
		restricted = append(restricted, canonical)
	}
	return deny, restricted, nil
}

// managedCanonicalSIDText parses and re-renders one SID text so comparisons use
// the canonical form rather than the caller's spelling.
func managedCanonicalSIDText(text string) (string, error) {
	sid, err := syscall.StringToSid(text)
	if err != nil {
		return "", fmt.Errorf("%w: parse the SID %q: %v", ErrSpawnOwnership, text, err)
	}
	canonical, err := sid.String()
	if err != nil {
		return "", fmt.Errorf("%w: render the SID %q: %v", ErrSpawnOwnership, text, err)
	}
	return canonical, nil
}

// deriveDedicatedToken reads the operator's stored credential and logs the account
// on with a batch logon, which yields a primary token. The secret never leaves this
// function: the copied UTF-16 password is zeroed on every exit path and the
// credential buffer is released by CredFree.
func deriveDedicatedToken(spec *ProcessSpec) (syscall.Token, error) {
	token, _, err := managedDeriveDedicatedIdentity(spec.Identity)
	return token, err
}

// managedDeriveDedicatedIdentity is the shared dedicated derivation. It returns
// the primary token AND the resolved credential account so the run-level lease can
// carry the account binding that proves the derivation source.
func managedDeriveDedicatedIdentity(identity ProcessIdentitySpec) (syscall.Token, string, error) {
	// G-6: a dedicated credential names a LOCAL account by its short name. A name
	// carrying a domain separator or a UPN suffix asks for another authority, which
	// this slice does not support, so it is refused instead of being reinterpreted.
	pinned := strings.TrimSpace(identity.Account)
	if strings.ContainsAny(pinned, `\@`) {
		return 0, "", fmt.Errorf("%w: the dedicated account %q must be a local short name", ErrSpawnOwnership, pinned)
	}
	target, err := syscall.UTF16PtrFromString(managedCredentialTarget)
	if err != nil {
		return 0, "", fmt.Errorf("%w: encode the credential target: %v", ErrSpawnOwnership, err)
	}
	var record *credentialRecord
	read, _, callErr := procCredReadW.Call(
		uintptr(unsafe.Pointer(target)),
		uintptr(credTypeGeneric),
		0,
		uintptr(unsafe.Pointer(&record)),
	)
	if read == 0 || record == nil {
		return 0, "", fmt.Errorf("%w: read the dedicated logon credential: %v", ErrSpawnOwnership, callErr)
	}
	// G-3: CredFree releases the buffer but does not clear it, and the blob is the
	// password itself. The buffer is zeroed byte by byte BEFORE it is released, so
	// the secret does not survive in freed heap memory.
	defer func() {
		if record.CredentialBlob != nil && record.CredentialBlobSize > 0 {
			blob := unsafe.Slice(record.CredentialBlob, int(record.CredentialBlobSize))
			clear(blob)
			if managedCredentialWipeHook != nil {
				managedCredentialWipeHook(blob)
			}
		}
		procCredFree.Call(uintptr(unsafe.Pointer(record)))
	}()
	account := ""
	if record.UserName != nil {
		name, err := managedUTF16PtrToString(record.UserName)
		if err != nil {
			return 0, "", err
		}
		account = name
	}
	if strings.TrimSpace(account) == "" {
		return 0, "", fmt.Errorf("%w: the dedicated logon credential carries no account name", ErrSpawnOwnership)
	}
	if pinned != "" && !strings.EqualFold(pinned, account) {
		return 0, "", fmt.Errorf("%w: the stored dedicated credential names a different account", ErrSpawnOwnership)
	}
	blobSize := int(record.CredentialBlobSize)
	if blobSize <= 0 || record.CredentialBlob == nil {
		return 0, "", fmt.Errorf("%w: the dedicated logon credential carries no usable secret", ErrSpawnOwnership)
	}
	// G-3: the UTF-16 units are decoded from BYTES in little-endian order. A
	// (*uint16)(unsafe.Pointer(blob)) cast would hand the race detector/checkptr an
	// unaligned uint16 slice, and the credential buffer promises no alignment.
	password, err := managedCredentialPassword(unsafe.Slice(record.CredentialBlob, blobSize))
	if err != nil {
		return 0, "", err
	}
	// The copy is NUL-terminated for LogonUserW and zeroed when this function
	// returns; KeepAlive pins it until after the clear.
	defer func() {
		clear(password)
		runtime.KeepAlive(password)
	}()
	user, err := syscall.UTF16PtrFromString(account)
	if err != nil {
		return 0, "", fmt.Errorf("%w: encode the dedicated account: %v", ErrSpawnOwnership, err)
	}
	// "." is the local machine: the credential names a local account, never a
	// domain account, so the logon can never be redirected to another authority.
	domain, err := syscall.UTF16PtrFromString(".")
	if err != nil {
		return 0, "", fmt.Errorf("%w: encode the logon domain: %v", ErrSpawnOwnership, err)
	}
	var token syscall.Handle
	loggedOn, _, logonErr := procLogonUserW.Call(
		uintptr(unsafe.Pointer(user)),
		uintptr(unsafe.Pointer(domain)),
		uintptr(unsafe.Pointer(&password[0])),
		uintptr(logon32LogonBatch),
		uintptr(logon32ProviderDefault),
		uintptr(unsafe.Pointer(&token)),
	)
	if loggedOn == 0 {
		return 0, "", fmt.Errorf("%w: log on the dedicated account: %v", ErrSpawnOwnership, logonErr)
	}
	return syscall.Token(token), account, nil
}

// managedCredentialPassword decodes the Credential Manager blob into the UTF-16
// password LogonUserW takes (G-3). The blob must be a whole number of UTF-16 units
// and must not contain a NUL unit: a NUL would truncate the C string LogonUserW
// reads, so the logon would silently run with a PREFIX of the stored secret. Both
// faces refuse with ErrSpawnOwnership. The returned slice has one trailing NUL and
// is owned (and cleared) by the caller.
func managedCredentialPassword(blob []byte) ([]uint16, error) {
	if len(blob) == 0 || len(blob)%2 != 0 {
		return nil, fmt.Errorf("%w: the dedicated logon credential carries no usable secret", ErrSpawnOwnership)
	}
	password := make([]uint16, len(blob)/2+1)
	for index := 0; index < len(blob)/2; index++ {
		unit := binary.LittleEndian.Uint16(blob[index*2:])
		if unit == 0 {
			clear(password)
			return nil, fmt.Errorf("%w: the dedicated logon credential carries no usable secret (an embedded NUL would truncate it)", ErrSpawnOwnership)
		}
		password[index] = unit
	}
	return password, nil
}

// managedSidAndAttributes converts text SIDs into the SID_AND_ATTRIBUTES array
// CreateRestrictedToken takes. Duplicates are dropped by the CANONICAL rendering of
// the parsed SID, so two spellings of one SID reach the token once (the deny-only
// union and the restricting closed set both deliberately overlap with the mandatory
// entries), and a text that is not a SID refuses the derivation instead of being
// skipped.
func managedSidAndAttributes(texts []string, attributes uint32) ([]sidAndAttributes, error) {
	entries := make([]sidAndAttributes, 0, len(texts))
	seen := make(map[string]bool, len(texts))
	for _, text := range texts {
		sid, err := syscall.StringToSid(text)
		if err != nil {
			return nil, fmt.Errorf("%w: parse the SID %q: %v", ErrSpawnOwnership, text, err)
		}
		canonical, err := sid.String()
		if err != nil {
			return nil, fmt.Errorf("%w: render the SID %q: %v", ErrSpawnOwnership, text, err)
		}
		if seen[canonical] {
			continue
		}
		seen[canonical] = true
		entries = append(entries, sidAndAttributes{Sid: sid, Attributes: attributes})
	}
	return entries, nil
}

// managedTokenUserSIDText renders the user SID of one token.
func managedTokenUserSIDText(token syscall.Token) (string, error) {
	user, err := token.GetTokenUser()
	if err != nil || user == nil || user.User.Sid == nil {
		return "", fmt.Errorf("%w: read the token user: %v", ErrSpawnOwnership, err)
	}
	text, err := user.User.Sid.String()
	if err != nil {
		return "", fmt.Errorf("%w: render the token user SID: %v", ErrSpawnOwnership, err)
	}
	return text, nil
}

// managedCredentialAccountMaxUnits bounds the account-name scan. A Windows
// account name is far shorter than this (a UPN is capped at 1024 UTF-16 units),
// so the bound never truncates a real credential; it exists because the
// credential buffer reports no length, and a corrupt blob without a NUL would
// otherwise run the scan past the end of the allocation.
const managedCredentialAccountMaxUnits = 1024

// managedUTF16PtrToString renders a NUL-terminated UTF-16 string. The standard
// library offers only the slice form in this package's syscall surface, and the
// credential buffer reports no length for its account name, so the scan is
// bounded and an unbounded run is a refusal rather than a silent truncation: a
// shortened name could be compared against the pinned account and let a
// different credential pass the pin check.
func managedUTF16PtrToString(pointer *uint16) (string, error) {
	if pointer == nil {
		return "", nil
	}
	length := 0
	for length < managedCredentialAccountMaxUnits {
		if *(*uint16)(unsafe.Add(unsafe.Pointer(pointer), uintptr(length)*2)) == 0 {
			return syscall.UTF16ToString(unsafe.Slice(pointer, length)), nil
		}
		length++
	}
	return "", fmt.Errorf("%w: the credential account name is not NUL-terminated within %d UTF-16 units", ErrSpawnOwnership, managedCredentialAccountMaxUnits)
}

// managedSidAndAttributesEntry mirrors SID_AND_ATTRIBUTES for the token-queries
// below; the syscall package exposes no typed reader for TOKEN_GROUPS or
// TOKEN_RESTRICTED_SIDS.
type managedSidAndAttributesEntry struct {
	Sid        *syscall.SID
	Attributes uint32
}

// managedTokenGroupsHeader mirrors TOKEN_GROUPS with its embedded array.
type managedTokenGroupsHeader struct {
	GroupCount uint32
	Groups     [1]managedSidAndAttributesEntry
}

// managedBorrowedLeaseMatchesSpec validates that a borrowed run-level LEASE was
// derived for the identity the spawn DECLARES (S2/A4, P127 r2 finding 1).
//
// Same-source is proven BY CONSTRUCTION: the lease type is opaque and can only be
// produced by DeriveManagedIdentityToken, which records the derivation-source
// binding (kind, account and effective SID sets). The spawn compares those fields
// with spec.Identity and refuses any mismatch. The token-shape checks below are a
// defense in depth only: they pin the primary-token type and, for a restricted
// lease, the restricting closed set and caller user. The old deny-only group
// heuristic (requiring Administrators as a deny-only group on the token) has been
// removed because a standard user's derived restricted token legitimately lacks it.
//
// M4 (P127 r7 finding): handle is the value returned by the in-flight borrow and
// is NOT re-read from lease.Handle(). A concurrent CloseManagedIdentityToken marks
// the shared state closed, which makes Handle() answer 0 immediately while the
// borrowed handle stays valid until the borrow is released; re-reading Handle()
// here would falsely refuse an admitted spawn.
func managedBorrowedLeaseMatchesSpec(spec ProcessIdentitySpec, lease *ManagedIdentityLease, handle uintptr) error {
	if lease == nil {
		return fmt.Errorf("%w: the borrowed identity token lease is missing", ErrSpawnOwnership)
	}
	if !lease.derived {
		return fmt.Errorf("%w: the borrowed identity token lease was not produced by the identity derivation; refusing (fail-closed)", ErrSpawnOwnership)
	}
	if handle == 0 {
		return fmt.Errorf("%w: the borrowed identity token lease carries no token handle", ErrSpawnOwnership)
	}
	switch spec.Kind {
	case IdentityRestricted:
		return managedBorrowedRestrictedLeaseMatchesSpec(spec, lease, handle)
	case IdentityDedicated:
		return managedBorrowedDedicatedLeaseMatchesSpec(spec, lease, handle)
	default:
		return fmt.Errorf("%w: the %q identity must not carry a borrowed identity token lease", ErrSpawnOwnership, spec.Kind)
	}
}

// managedBorrowedRestrictedLeaseMatchesSpec validates a restricted lease against
// the declared restricted binding: the lease must be a restricted lease derived
// for this spec (kind, no account, effective deny-only and restricting SID sets)
// and the borrowed token must be a primary token of the caller with the recorded
// restricting closed set. handle is the in-flight borrow's handle value; it is
// never re-read from lease.Handle() (M4, P127 r7 finding).
func managedBorrowedRestrictedLeaseMatchesSpec(spec ProcessIdentitySpec, lease *ManagedIdentityLease, handle uintptr) error {
	if strings.TrimSpace(spec.Account) != "" {
		return fmt.Errorf("%w: the %q identity must not carry an account binding", ErrSpawnOwnership, IdentityRestricted)
	}
	if lease.kind != IdentityRestricted {
		return fmt.Errorf("%w: the borrowed lease was derived for the %q identity, not %q", ErrSpawnOwnership, lease.kind, IdentityRestricted)
	}
	if strings.TrimSpace(lease.account) != "" {
		return fmt.Errorf("%w: the borrowed %q lease carries an account binding", ErrSpawnOwnership, IdentityRestricted)
	}
	if handle == 0 {
		return fmt.Errorf("%w: the borrowed %q identity token lease carries no token handle", ErrSpawnOwnership, IdentityRestricted)
	}
	token := syscall.Token(handle)
	if err := managedBorrowedTokenIsPrimary(token, IdentityRestricted); err != nil {
		return err
	}
	caller, err := managedCurrentProcessUserSIDText()
	if err != nil {
		return err
	}
	subject, err := managedTokenUserSIDText(token)
	if err != nil {
		return fmt.Errorf("%w: read the borrowed %q token user: %v", ErrSpawnOwnership, IdentityRestricted, err)
	}
	if !strings.EqualFold(subject, caller) {
		return fmt.Errorf("%w: the borrowed %q token user %s is not the caller %s", ErrSpawnOwnership, IdentityRestricted, subject, caller)
	}
	denyTexts, restrictedTexts, err := managedRestrictedSIDLists(&ProcessSpec{Identity: spec}, caller)
	if err != nil {
		return err
	}
	expectedDeny, err := managedCanonicalSIDTexts(denyTexts)
	if err != nil {
		return err
	}
	expectedRestricted, err := managedCanonicalSIDTexts(restrictedTexts)
	if err != nil {
		return err
	}
	if !managedSameSIDSet(lease.restrictedSIDs, expectedRestricted) {
		return fmt.Errorf("%w: the borrowed %q lease restricting SIDs %v do not match the declared closed set %v", ErrSpawnOwnership, IdentityRestricted, lease.restrictedSIDs, expectedRestricted)
	}
	if !managedSameSIDSet(lease.denyOnlySIDs, expectedDeny) {
		return fmt.Errorf("%w: the borrowed %q lease deny-only SIDs %v do not match the declared binding %v", ErrSpawnOwnership, IdentityRestricted, lease.denyOnlySIDs, expectedDeny)
	}
	actualTexts, err := managedTokenRestrictedSIDTexts(token)
	if err != nil {
		return fmt.Errorf("%w: read the borrowed %q token restricting SIDs: %v", ErrSpawnOwnership, IdentityRestricted, err)
	}
	actual, err := managedCanonicalSIDTexts(actualTexts)
	if err != nil {
		return err
	}
	if !managedSameSIDSet(actual, lease.restrictedSIDs) {
		return fmt.Errorf("%w: the borrowed %q token restricting SIDs %v do not match the lease binding %v", ErrSpawnOwnership, IdentityRestricted, actual, lease.restrictedSIDs)
	}
	return nil
}

// managedBorrowedDedicatedLeaseMatchesSpec validates a dedicated lease against the
// declared dedicated binding: the lease must be a dedicated lease that names the
// resolved local account, the spec must not carry SID options, and the borrowed
// token must be a primary token of that account carrying no restricting list.
// handle is the in-flight borrow's handle value; it is never re-read from
// lease.Handle() (M4, P127 r7 finding).
func managedBorrowedDedicatedLeaseMatchesSpec(spec ProcessIdentitySpec, lease *ManagedIdentityLease, handle uintptr) error {
	if len(spec.RestrictedSIDs) > 0 || len(spec.DenyOnlySIDs) > 0 {
		return fmt.Errorf("%w: the %q identity must not carry restricted or deny-only SID options", ErrSpawnOwnership, IdentityDedicated)
	}
	account := strings.TrimSpace(spec.Account)
	if strings.ContainsAny(account, `\@`) {
		return fmt.Errorf("%w: the dedicated account %q must be a local short name", ErrSpawnOwnership, account)
	}
	if lease.kind != IdentityDedicated {
		return fmt.Errorf("%w: the borrowed lease was derived for the %q identity, not %q", ErrSpawnOwnership, lease.kind, IdentityDedicated)
	}
	leaseAccount := strings.TrimSpace(lease.account)
	if leaseAccount == "" {
		return fmt.Errorf("%w: the %q borrowed lease names no derived account, so it cannot be the dedicated logon token", ErrSpawnOwnership, IdentityDedicated)
	}
	if strings.ContainsAny(leaseAccount, `\@`) {
		return fmt.Errorf("%w: the derived dedicated account %q must be a local short name", ErrSpawnOwnership, leaseAccount)
	}
	if account != "" && !strings.EqualFold(account, leaseAccount) {
		return fmt.Errorf("%w: the borrowed %q lease belongs to account %q, not the declared account %q", ErrSpawnOwnership, IdentityDedicated, leaseAccount, account)
	}
	if handle == 0 {
		return fmt.Errorf("%w: the borrowed %q identity token lease carries no token handle", ErrSpawnOwnership, IdentityDedicated)
	}
	token := syscall.Token(handle)
	if err := managedBorrowedTokenIsPrimary(token, IdentityDedicated); err != nil {
		return err
	}
	restricted, err := managedTokenRestrictedSIDTexts(token)
	if err != nil {
		return fmt.Errorf("%w: read the borrowed %q token restricting SIDs: %v", ErrSpawnOwnership, IdentityDedicated, err)
	}
	if len(restricted) > 0 {
		return fmt.Errorf("%w: the borrowed %q token carries the restricting SIDs %v, so it is not the dedicated account's logon token", ErrSpawnOwnership, IdentityDedicated, restricted)
	}
	expected, err := managedLocalAccountSIDText(leaseAccount)
	if err != nil {
		return err
	}
	subject, err := managedTokenUserSIDText(token)
	if err != nil {
		return err
	}
	if !strings.EqualFold(subject, expected) {
		return fmt.Errorf("%w: the borrowed %q token user %s is not the derived account %q (%s)", ErrSpawnOwnership, IdentityDedicated, subject, leaseAccount, expected)
	}
	return nil
}

// managedBorrowedTokenIsPrimary reports whether the borrowed token is a primary
// token so CreateProcessAsUserW accepts it.
func managedBorrowedTokenIsPrimary(token syscall.Token, kind IdentityKind) error {
	var tokenType uint32
	var returned uint32
	ok, _, callErr := procGetTokenInformation.Call(
		uintptr(token),
		uintptr(managedTokenTypeClass),
		uintptr(unsafe.Pointer(&tokenType)),
		unsafe.Sizeof(tokenType),
		uintptr(unsafe.Pointer(&returned)),
	)
	if ok == 0 {
		return fmt.Errorf("%w: read the borrowed %q token type: %v", ErrSpawnOwnership, kind, callErr)
	}
	if tokenType != managedTokenTypePrimary {
		return fmt.Errorf("%w: the borrowed %q token type %d is not a primary token", ErrSpawnOwnership, kind, tokenType)
	}
	return nil
}

// managedSameSIDSet reports whether two canonical SID text lists name the same
// set, ignoring order, spelling and duplicates.
func managedSameSIDSet(left, right []string) bool {
	leftSet := make(map[string]bool, len(left))
	for _, text := range left {
		leftSet[strings.ToUpper(text)] = true
	}
	rightSet := make(map[string]bool, len(right))
	for _, text := range right {
		rightSet[strings.ToUpper(text)] = true
	}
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

// managedTokenRestrictedSIDTexts renders the canonical texts of the token's
// restricting SIDs. A token without a restricting list answers an empty slice
// (GetTokenInformation reports ERROR_INVALID_PARAMETER), which is the "no
// restricting SIDs" face and not a read failure.
func managedTokenRestrictedSIDTexts(token syscall.Token) ([]string, error) {
	var size uint32
	ok, _, callErr := procGetTokenInformation.Call(
		uintptr(token),
		uintptr(managedTokenRestrictedSidsClass),
		0,
		0,
		uintptr(unsafe.Pointer(&size)),
	)
	if ok == 0 && errors.Is(callErr, managedErrorInvalidParameter) {
		return nil, nil
	}
	if size < 4 {
		if ok == 0 && !errors.Is(callErr, managedErrorInsufficientBuffer) {
			return nil, fmt.Errorf("size the token restricting SID list: %v", callErr)
		}
		return nil, nil
	}
	buffer := make([]byte, size)
	var returned uint32
	ok, _, callErr = procGetTokenInformation.Call(
		uintptr(token),
		uintptr(managedTokenRestrictedSidsClass),
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(size),
		uintptr(unsafe.Pointer(&returned)),
	)
	if ok == 0 {
		if errors.Is(callErr, managedErrorInvalidParameter) {
			return nil, nil
		}
		return nil, fmt.Errorf("read the token restricting SID list: %v", callErr)
	}
	header := (*managedTokenGroupsHeader)(unsafe.Pointer(&buffer[0]))
	offset := int(unsafe.Offsetof(managedTokenGroupsHeader{}.Groups))
	entrySize := int(unsafe.Sizeof(managedSidAndAttributesEntry{}))
	if entrySize <= 0 || int(header.GroupCount) > (len(buffer)-offset)/entrySize {
		return nil, fmt.Errorf("read the token restricting SID list: the reported count %d does not fit the %d-byte buffer", header.GroupCount, len(buffer))
	}
	texts := make([]string, 0, header.GroupCount)
	for _, entry := range unsafe.Slice(&header.Groups[0], int(header.GroupCount)) {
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

// managedCurrentProcessUserSIDText renders the user SID of this process's token,
// which is the caller SID the restricted derivation pins its non-current shape to.
func managedCurrentProcessUserSIDText() (string, error) {
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		return "", fmt.Errorf("%w: obtain the process handle: %v", ErrSpawnOwnership, err)
	}
	var base syscall.Token
	if err := syscall.OpenProcessToken(process, syscall.TOKEN_QUERY, &base); err != nil {
		return "", fmt.Errorf("%w: open the operator token: %v", ErrSpawnOwnership, err)
	}
	defer func() { _ = base.Close() }()
	return managedTokenUserSIDText(base)
}

// managedLocalAccountSIDText resolves one local account name to its SID text with
// LookupAccountNameW(NULL, account); the NULL system name is the local machine,
// matching the dedicated derivation's "." logon domain.
func managedLocalAccountSIDText(account string) (string, error) {
	name, err := syscall.UTF16PtrFromString(account)
	if err != nil {
		return "", fmt.Errorf("%w: encode the account name %q: %v", ErrSpawnOwnership, account, err)
	}
	var sidSize, domainSize, use uint32
	_, _, callErr := procLookupAccountNameW.Call(
		0,
		uintptr(unsafe.Pointer(name)),
		0,
		uintptr(unsafe.Pointer(&sidSize)),
		0,
		uintptr(unsafe.Pointer(&domainSize)),
		uintptr(unsafe.Pointer(&use)),
	)
	if sidSize == 0 {
		return "", fmt.Errorf("%w: resolve the local account %q: %v", ErrSpawnOwnership, account, callErr)
	}
	sidBuffer := make([]byte, sidSize)
	domainBuffer := make([]uint16, domainSize+1)
	ok, _, callErr := procLookupAccountNameW.Call(
		0,
		uintptr(unsafe.Pointer(name)),
		uintptr(unsafe.Pointer(&sidBuffer[0])),
		uintptr(unsafe.Pointer(&sidSize)),
		uintptr(unsafe.Pointer(&domainBuffer[0])),
		uintptr(unsafe.Pointer(&domainSize)),
		uintptr(unsafe.Pointer(&use)),
	)
	if ok == 0 {
		return "", fmt.Errorf("%w: resolve the local account %q: %v", ErrSpawnOwnership, account, callErr)
	}
	text, err := (*syscall.SID)(unsafe.Pointer(&sidBuffer[0])).String()
	if err != nil {
		return "", fmt.Errorf("%w: render the SID of the local account %q: %v", ErrSpawnOwnership, account, err)
	}
	return text, nil
}

// managedIdentitySpawnPlan decides whether one spawn is created with the operator's
// own token (CreateProcessW) or with a derived one (CreateProcessAsUserW).
//
// M-6.1: the decision is taken on the DECLARED identity kind, never on the value of
// the derived handle. Branching on the handle would treat a non-current kind whose
// derivation returned an empty handle as "current", which is exactly the silent
// fallback to the operator's token the identity description forbids; such a
// combination is a refusal instead. The empty kind is IdentityCurrent by contract,
// so it keeps the plain CreateProcessW path verbatim.
func managedIdentitySpawnPlan(kind IdentityKind, token syscall.Token) (bool, error) {
	switch kind {
	case "", IdentityCurrent:
		return true, nil
	}
	if token == 0 {
		return false, fmt.Errorf("%w: the %q identity derivation returned no token, so the spawn is refused instead of falling back to the operator's identity", ErrSpawnOwnership, kind)
	}
	return false, nil
}

// managedBorrowedIdentityKindSupported reports whether a declared identity kind
// belongs to the closed set of managed kinds that can carry a borrowed run-level
// token lease (CONTRACTS.md, A4): restricted and dedicated. A borrowed handle on
// any other kind (current, empty, appcontainer or unknown) is refused fail-closed
// instead of falling through to the spawn path. It lives beside the Windows
// spawn that enforces it; the other platforms refuse every borrowed lease
// outright, so they never reach this closed set.
func managedBorrowedIdentityKindSupported(kind IdentityKind) bool {
	switch kind {
	case IdentityRestricted, IdentityDedicated:
		return true
	default:
		return false
	}
}

// start creates the process suspended and already inside the managed job, with
// its standard streams wired to the spec writers.
func (process *platformProcess) start(spec *ProcessSpec) (*managedCommand, error) {
	job, ok := process.jobHandle()
	if !ok {
		return nil, errors.New("managed process job handle is closed")
	}
	// S2/A4: the identity is resolved BEFORE anything else so a refused identity
	// never leaves a partially built spawn behind. A borrowed handle (the single
	// run-level lease) is used as-is and NEVER closed here: the caller owns it. A
	// zero handle keeps the per-spawn derivation exactly, and only a handle this
	// call derived is closed on every exit path. deriveManagedIdentityToken already
	// wraps every failure in ErrSpawnOwnership and never falls back.
	identityToken := syscall.Token(0)
	owned := false
	if spec.IdentityLease != nil {
		// R2-1: a borrowed lease is only valid for the closed set of managed
		// kinds that can carry a lease (restricted, dedicated). current, empty,
		// appcontainer and unknown kinds are refused here instead of falling
		// through to CreateProcessAsUserW.
		if !managedBorrowedIdentityKindSupported(spec.Identity.Kind) {
			return nil, fmt.Errorf("%w: the %q identity must not carry a borrowed identity token lease", ErrSpawnOwnership, spec.Identity.Kind)
		}
		// M4 (P127 r6 finding 4): the borrow reference is taken BEFORE validation and
		// held until this function returns, i.e. across the CreateProcessAsUserW
		// call below. CloseManagedIdentityToken on another copy of the lease marks
		// the state closed (refusing new borrows) and waits for this borrow to drain
		// before it releases the handle, so a concurrent close cannot invalidate or
		// recycle the handle mid-use.
		borrowed, releaseBorrow, borrowOK := spec.IdentityLease.borrowIdentityLeaseHandle()
		if !borrowOK {
			return nil, fmt.Errorf("%w: the borrowed identity token lease carries no token handle", ErrSpawnOwnership)
		}
		defer releaseBorrow()
		// S2/A4: the borrowed lease is validated against the derivation-source
		// binding it carries (kind, account, effective SID sets) before the handle
		// can reach CreateProcessAsUserW. The lease type is opaque and can only be
		// produced by DeriveManagedIdentityToken, so a caller cannot fabricate one
		// from an arbitrary token handle; any binding mismatch refuses fail-closed.
		// Validation receives the borrowed handle value: a concurrent close can
		// make lease.Handle() answer 0 while this borrow still pins the handle.
		if err := managedBorrowedLeaseMatchesSpec(spec.Identity, spec.IdentityLease, borrowed); err != nil {
			return nil, err
		}
		identityToken = syscall.Token(borrowed)
	} else {
		derived, err := deriveManagedIdentityToken(spec)
		if err != nil {
			return nil, err
		}
		identityToken = derived
		owned = true
	}
	// M-6.1: the branch below is chosen by the declared kind, not by the handle
	// value; a non-current kind that produced no token is refused here.
	usesOperatorToken, planErr := managedIdentitySpawnPlan(spec.Identity.Kind, identityToken)
	if planErr != nil {
		return nil, planErr
	}
	if identityToken != 0 && owned {
		// Only a handle this call derived is closed here: the child receives its own
		// reference, so this one is closed on every exit path. This is a LIFECYCLE
		// defer only - it decides nothing about the branch above.
		defer func() { _ = identityToken.Close() }()
	}
	// T3 (P83 fix round 7): an approved digest names ONE object, and an approved
	// object is only addressable by a path. A bare command name would be resolved
	// through PATH at spawn time - a lookup that happens later and can select a file
	// the approval never saw - so it is refused here instead of being resolved
	// behind the approval's back.
	var approved *approvedExecutable
	executable := ""
	if spec.ExecutableDigest != "" {
		if !strings.ContainsAny(spec.Command, `\/`) {
			return nil, fmt.Errorf("%w: the approved executable must be named by path", ErrExecutableBinding)
		}
		executable = spec.Command
		// T3: the handle is opened with a share mode that denies write and delete,
		// hashed through that handle and held across the whole verify -> spawn
		// sequence below. While it is held the image can neither be rewritten in
		// place nor replaced, so the path CreateProcessW resolves is the verified
		// object. A handle that cannot be opened exclusively is a refusal, never a
		// spawn by path.
		var openErr error
		approved, openErr = verifyApprovedExecutable(executable, spec)
		if openErr != nil {
			return nil, openErr
		}
		// The defer runs when this function returns, which is after CreateProcessW.
		defer func() { _ = approved.Close() }()
	} else {
		var resolveErr error
		executable, resolveErr = resolveManagedExecutable(spec.Command)
		if resolveErr != nil {
			return nil, resolveErr
		}
	}
	commandLine, err := buildCommandLine(spec.Command, spec.Args)
	if err != nil {
		return nil, err
	}
	environment, err := buildEnvironmentBlock(spec.Env)
	if err != nil {
		return nil, err
	}
	// F7: the block owns secrets in UTF-16 form, so it is cleared on every exit path
	// of this function - a refusal below, a failed CreateProcessW, and the success
	// path alike. clear() zeroes each element, so no copy of the secrets survives.
	//
	// The two defers are ordered so the observation seam runs AFTER the clear (LIFO)
	// and therefore sees the zeros the contract promises.
	defer func() {
		if process.envClearHook != nil {
			process.envClearHook(environment)
		}
	}()
	defer clear(environment)
	var environmentPtr *uint16
	if len(environment) > 0 {
		environmentPtr = &environment[0]
	}
	currentDirectory, err := optionalUTF16(spec.Dir)
	if err != nil {
		return nil, err
	}
	handles, err := newChildStdHandles(spec)
	if err != nil {
		return nil, err
	}
	// The child ends are inheritable, but only they are inherited (handle list); the
	// parent copies are closed as soon as the process exists, so the readers see
	// end-of-file when the child tree is gone.
	defer handles.closeParent()
	attributeList, attributeStorage, err := buildCreationAttributes(job, []syscall.Handle{handles.stdin, handles.stdout, handles.stderr})
	if err != nil {
		return nil, err
	}
	defer func() {
		procDeleteProcThreadAttrs.Call(attributeList)
		runtime.KeepAlive(attributeStorage)
	}()

	executablePtr, err := syscall.UTF16PtrFromString(executable)
	if err != nil {
		return nil, err
	}
	startup := startupInfoEX{}
	startup.StartupInfo.Cb = uint32(unsafe.Sizeof(startup))
	startup.StartupInfo.Flags = startfUseStdHandles
	startup.StartupInfo.StdInput = handles.stdin
	startup.StartupInfo.StdOutput = handles.stdout
	startup.StartupInfo.StdErr = handles.stderr
	startup.AttributeList = attributeList
	var procInfo processInformation
	var created uintptr
	var callErr error
	if usesOperatorToken {
		created, _, callErr = procCreateProcessW.Call(
			uintptr(unsafe.Pointer(executablePtr)),
			uintptr(unsafe.Pointer(commandLine)),
			0,
			0,
			1,
			uintptr(uint32(createSuspended|createUnicodeEnvironment|createExtendedStartupInfoPresent)),
			uintptr(unsafe.Pointer(environmentPtr)),
			uintptr(unsafe.Pointer(currentDirectory)),
			uintptr(unsafe.Pointer(&startup)),
			uintptr(unsafe.Pointer(&procInfo)),
		)
	} else {
		// The only difference from CreateProcessW is the leading token: everything
		// else - the same command line, environment block, current directory,
		// STARTUPINFOEX with the job list and the handle list, and the same flags -
		// keeps the ownership anchor structural.
		created, _, callErr = procCreateProcessAsUserW.Call(
			uintptr(identityToken),
			uintptr(unsafe.Pointer(executablePtr)),
			uintptr(unsafe.Pointer(commandLine)),
			0,
			0,
			1,
			uintptr(uint32(createSuspended|createUnicodeEnvironment|createExtendedStartupInfoPresent)),
			uintptr(unsafe.Pointer(environmentPtr)),
			uintptr(unsafe.Pointer(currentDirectory)),
			uintptr(unsafe.Pointer(&startup)),
			uintptr(unsafe.Pointer(&procInfo)),
		)
	}
	if created == 0 {
		return nil, callErr
	}
	// The thread handle is not needed: resume goes through the process handle.
	syscall.CloseHandle(procInfo.Thread)
	process.mu.Lock()
	process.process = procInfo.Process
	process.mu.Unlock()

	command := &managedCommand{exitStatus: -1}
	// The closures read the process handle through the platform handle, so a handle
	// the platform already released can never be used again: Windows recycles handle
	// values, and a stale value could name an unrelated process.
	command.Process = &managedProcessHandle{
		pid: int(procInfo.ProcessID),
		killFn: func() error {
			handle, ok := process.processHandle()
			if !ok {
				return ErrInvalidProcess
			}
			return syscall.TerminateProcess(handle, 1)
		},
		waitFn: func() (*os.ProcessState, error) {
			handle, ok := process.processHandle()
			if !ok {
				return nil, ErrInvalidProcess
			}
			_, waitErr := syscall.WaitForSingleObject(handle, syscall.INFINITE)
			return nil, waitErr
		},
	}
	command.waitFn = func() error {
		handle, ok := process.processHandle()
		if !ok {
			handles.drain()
			return ErrInvalidProcess
		}
		_, waitErr := syscall.WaitForSingleObject(handle, syscall.INFINITE)
		var exitCode uint32
		if err := syscall.GetExitCodeProcess(handle, &exitCode); err == nil {
			command.exitStatus = int(exitCode)
		}
		// The output pipes end when the child tree is gone, so a caller that reads
		// the log artifacts after the run sees the complete stream.
		handles.drain()
		return waitErr
	}
	return command, nil
}

// childStdHandles holds the three standard handles of the child plus the parent
// side of the output pipes.
type childStdHandles struct {
	stdin  syscall.Handle
	stdout syscall.Handle
	stderr syscall.Handle
	// files are the parent-side pipe ends. They are closed through their *os.File:
	// closing the raw handle directly would leave the finalizer free to close the
	// same numeric handle after Windows had recycled it.
	files []*os.File
	// handles are the raw null-device handles this spawn opened itself.
	handles []syscall.Handle
	readers []pipeReader
	copies  sync.WaitGroup
}

// pipeReader is one parent-side output pipe that is copied into the spec writer.
type pipeReader struct {
	target io.Writer
	read   *os.File
}

// newChildStdHandles wires the standard streams. A nil writer means the child
// writes to NUL, exactly like an unset exec.Cmd stream: nothing is buffered, so a
// readable process never blocks on a full pipe nobody drains.
func newChildStdHandles(spec *ProcessSpec) (*childStdHandles, error) {
	handles := &childStdHandles{}
	nul, err := openNullHandle()
	if err != nil {
		return nil, err
	}
	handles.stdin = nul
	handles.handles = append(handles.handles, nul)
	for _, stream := range []struct {
		writer io.Writer
		child  *syscall.Handle
	}{
		{writer: spec.Stdout, child: &handles.stdout},
		{writer: spec.Stderr, child: &handles.stderr},
	} {
		if stream.writer == nil {
			quiet, openErr := openNullHandle()
			if openErr != nil {
				handles.closeParent()
				return nil, openErr
			}
			*stream.child = quiet
			handles.handles = append(handles.handles, quiet)
			continue
		}
		read, write, pipeErr := os.Pipe()
		if pipeErr != nil {
			handles.closeParent()
			return nil, pipeErr
		}
		child := syscall.Handle(write.Fd())
		if inheritErr := syscall.SetHandleInformation(child, handleFlagInherit, handleFlagInherit); inheritErr != nil {
			_ = read.Close()
			_ = write.Close()
			handles.closeParent()
			return nil, inheritErr
		}
		*stream.child = child
		handles.files = append(handles.files, write)
		handles.readers = append(handles.readers, pipeReader{target: stream.writer, read: read})
	}
	for _, reader := range handles.readers {
		handles.copies.Add(1)
		go func(reader pipeReader) {
			defer handles.copies.Done()
			_, _ = io.Copy(reader.target, reader.read)
			_ = reader.read.Close()
		}(reader)
	}
	return handles, nil
}

// closeParent closes the parent copies of the handles the child inherits. It is
// idempotent, and it must run as soon as CreateProcess returned: as long as the
// parent holds a write end, a reader never sees end-of-file.
func (handles *childStdHandles) closeParent() {
	if handles == nil {
		return
	}
	for _, file := range handles.files {
		_ = file.Close()
	}
	handles.files = nil
	for _, handle := range handles.handles {
		syscall.CloseHandle(handle)
	}
	handles.handles = nil
}

// drain waits for the output copies to finish.
func (handles *childStdHandles) drain() {
	if handles == nil {
		return
	}
	handles.copies.Wait()
}

// openNullHandle returns an inheritable handle to the null device.
func openNullHandle() (syscall.Handle, error) {
	handle, err := syscall.Open("NUL", syscall.O_RDWR, 0)
	if err != nil {
		return 0, err
	}
	if err := syscall.SetHandleInformation(handle, handleFlagInherit, handleFlagInherit); err != nil {
		syscall.CloseHandle(handle)
		return 0, err
	}
	return handle, nil
}

// resolveManagedExecutable mirrors exec.Command: a bare name is looked up so the
// launcher keeps working with both an absolute path and a PATH-resolved command.
func resolveManagedExecutable(name string) (string, error) {
	if strings.ContainsAny(name, `\/`) {
		return name, nil
	}
	return exec.LookPath(name)
}

// approvedExecutableOpenReparsePoint is FILE_FLAG_OPEN_REPARSE_POINT: the approved
// name is opened as itself, so the object class is read from the handle the spawn
// will use instead of from whatever a redirect points at (P85 F04).
const approvedExecutableOpenReparsePoint = 0x00200000

// openApprovedExecutable opens the approved executable with FILE_SHARE_READ and
// nothing else (P83 T3).
//
// FILE_SHARE_READ denies every other opener the write and delete access it would
// need to rewrite the image in place or to replace it by a rename, so as long as
// this handle is open the name keeps resolving to the object that was hashed. The
// handle is deliberately not FILE_FLAG_BACKUP_SEMANTICS: the approved object has
// to be a file, and a directory is refused by the open itself.
//
// P85 F04 (final start-name binding): the name is opened with
// FILE_FLAG_OPEN_REPARSE_POINT and the object class is read from THAT handle. A
// reparse point at the approved name (a symlink or junction standing in for the
// executable) is refused instead of being followed, and so is a directory. The
// kernel still re-resolves the whole name chain inside CreateProcessW; that window
// is a registered residual, narrowed on the proofrail side by the ancestor-chain
// proof (adapters: every component judged, no reparse point anywhere on the chain).
func openApprovedExecutable(path string) (*os.File, error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING,
		syscall.FILE_ATTRIBUTE_NORMAL|approvedExecutableOpenReparsePoint, 0)
	if err != nil {
		return nil, err
	}
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(handle, &info); err != nil {
		syscall.CloseHandle(handle)
		return nil, err
	}
	if info.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 || info.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY != 0 {
		syscall.CloseHandle(handle)
		return nil, fmt.Errorf("%w: the approved executable name resolves to a reparse point or a directory", ErrExecutableBinding)
	}
	return os.NewFile(uintptr(handle), path), nil
}

// buildCommandLine builds the command line the same way os/exec does: every
// argument escaped individually. argv[0] stays the name as the caller wrote it.
func buildCommandLine(name string, args []string) (*uint16, error) {
	parts := make([]string, 0, len(args)+1)
	parts = append(parts, syscall.EscapeArg(name))
	for _, arg := range args {
		parts = append(parts, syscall.EscapeArg(arg))
	}
	return syscall.UTF16PtrFromString(strings.Join(parts, " "))
}

// environmentBlockInitialCapacity is the capacity rule of the environment block:
// eight UTF-16 units per entry plus the terminating NUL.
//
// T7 (P83 fix round 6): the rule is a function so a test can compute the exact
// capacity and drive the builder to the boundary deterministically - one entry
// whose encoded length equals this capacity reaches the terminator-headroom branch
// without relying on a lucky combination of entries. Before this, the branch was
// only reachable by accident and no counterexample exercised it.
func environmentBlockInitialCapacity(entries int) int {
	return entries*8 + 1
}

// buildEnvironmentBlock encodes the child environment. A nil slice means "inherit
// the host environment", which is what an unset exec.Cmd environment does.
//
// F7 (CONTRACTS.md:216 "the adapter only ever receives a resolved, short-lived
// byte copy and clears it after use"): the block is returned as a slice the caller
// owns rather than as a raw pointer, because the block carries the child's
// secrets and the caller has to clear it. The previous signature returned
// &block[0], which had no owner: the buffer stayed live, uncleared, on both the
// success and every failure path.
//
// P83 FIX ROUND 4 (Item D): the per-entry UTF-16 slices this function allocates are
// intermediates that also carry secrets, and growing the block abandons a backing
// array that still holds them. Both are now owned by this function and cleared by
// one deferred helper, so no exit path - success, conversion error, or a grown
// block - can leave a readable copy behind.
//
// T7 (P83 fix round 6): every abandoned array and the partial block of the failure
// path is handed to the observer seam AFTER it was zeroed, so a test can hold the
// backing array and assert the clearing instead of merely asserting that the call
// returned an error.
func buildEnvironmentBlock(env []string) ([]uint16, error) {
	if env == nil {
		return nil, nil
	}
	scratch := make([][]uint16, 0, len(env))
	// The closure captures scratch by reference: a deferred call would snapshot the
	// empty slice header and clear nothing.
	defer func() { clearEnvironmentScratch(scratch) }()
	block := make([]uint16, 0, environmentBlockInitialCapacity(len(env)))
	for _, entry := range env {
		converted, err := syscall.UTF16FromString(entry)
		if err != nil {
			// The partially built block already holds secrets; clear it before the
			// error returns. The deferred helper clears every entry converted so far.
			clear(block)
			// T7: the zeroed partial block is reported through the same seam the growth
			// paths use, so the failure path has a direct counterexample.
			reportEnvironmentBlockScratch("partial-block", block)
			return nil, err
		}
		scratch = append(scratch, converted)
		// The seam observes the entry before the deferred clear runs, so a test can
		// hold this very backing array and assert after the call that it was zeroed.
		reportEnvironmentBlockScratch("entry", converted)
		if needed := len(block) + len(converted); needed > cap(block) {
			grown := make([]uint16, len(block), needed*2)
			copy(grown, block)
			// The previous backing array still carries the entries written so far, so
			// it is cleared before the slice is repointed at the new array.
			clear(block)
			reportEnvironmentBlockScratch("discarded-block", block)
			block = grown
		}
		block = append(block, converted...)
	}
	// F7 (P83 fix round): the terminating NUL is reserved before it is appended. A
	// slice that happens to be exactly full would otherwise make append allocate a
	// new backing array and abandon this one while it still holds the child's
	// environment - a reallocation the clear() calls above cannot see.
	//
	// T7 (P83 fix round 6): this branch is reachable deterministically through
	// environmentBlockInitialCapacity: entries whose encoded length equals the
	// capacity of the initial block arrive here with len == cap.
	if len(block) == cap(block) {
		grown := make([]uint16, len(block), len(block)*2+1)
		copy(grown, block)
		clear(block)
		reportEnvironmentBlockScratch("discarded-block-terminator", block)
		block = grown
	}
	block = append(block, 0)
	return block, nil
}

// clearEnvironmentScratch zeroes every intermediate UTF-16 slice a build
// allocated. F7 (Item D): it is called from one deferred site so the success path
// and every early return share the same guarantee instead of relying on each
// branch to remember.
func clearEnvironmentScratch(slices [][]uint16) {
	for _, slice := range slices {
		clear(slice)
	}
	runtime.KeepAlive(slices)
}

// environmentBlockScratchObserver is the F7 test seam of this file. Production
// leaves it nil; a test sets it to collect every intermediate UTF-16 slice and
// every backing array a growth abandons. The collected slices share their backing
// arrays with the builder, so a test can assert after the call that each one was
// zeroed - deleting any clear() in buildEnvironmentBlock turns it red.
var environmentBlockScratchObserver func(stage string, slice []uint16)

// reportEnvironmentBlockScratch hands one slice to the F7 test seam.
func reportEnvironmentBlockScratch(stage string, slice []uint16) {
	if environmentBlockScratchObserver != nil {
		environmentBlockScratchObserver(stage, slice)
	}
}

// optionalUTF16 encodes an optional path argument.
func optionalUTF16(value string) (*uint16, error) {
	if value == "" {
		return nil, nil
	}
	return syscall.UTF16PtrFromString(value)
}

// attach verifies the ownership anchor instead of establishing it: the child was
// created inside the job, so a process outside it means the creation did not
// honour the attribute list and the spawn must not proceed.
//
// G-4: the check runs on the process handle CreateProcess returned, not on a fresh
// OpenProcess by pid. A dedicated identity's child carries the dedicated token's
// default DACL, which may deny this process the QUERY right a reopen needs, so a
// reopen-by-pid could refuse a perfectly owned child.
func (process *platformProcess) attach(pid int) error {
	job, ok := process.jobHandle()
	if !ok {
		return errors.New("managed process job handle is closed")
	}
	handle, ok := process.processHandle()
	if !ok {
		return errors.New("managed process handle is closed")
	}
	var inJob int32
	verified, _, callErr := procIsProcessInJob.Call(uintptr(handle), uintptr(job), uintptr(unsafe.Pointer(&inJob)))
	if verified == 0 {
		return callErr
	}
	if inJob == 0 {
		return fmt.Errorf("managed process %d was created outside its job", pid)
	}
	return nil
}

// identity captures the creation-time token of the spawned process through the
// process handle the platform already owns (G-4), for the same reason attach does:
// reopening a dedicated-identity child by pid can be denied by the child's default
// DACL.
func (process *platformProcess) identity(pid int) (ProcessIdentity, error) {
	handle, ok := process.processHandle()
	if !ok {
		return ProcessIdentity{}, ErrInvalidProcess
	}
	var creation, exit, kernel, user syscall.Filetime
	queried, _, callErr := procGetProcessTimes.Call(uintptr(handle), uintptr(unsafe.Pointer(&creation)), uintptr(unsafe.Pointer(&exit)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user)))
	if queried == 0 {
		return ProcessIdentity{}, callErr
	}
	token := uint64(creation.HighDateTime)<<32 | uint64(creation.LowDateTime)
	return ProcessIdentity{PID: pid, StartToken: fmt.Sprintf("%016x", token)}, nil
}

// resume lets the process run for the first time. It is the last step of the
// startup order, so nothing the child does can happen before the ownership anchor
// and the OnSpawn hook are complete.
func (process *platformProcess) resume() error {
	handle, ok := process.processHandle()
	if !ok {
		return errors.New("managed process handle is closed")
	}
	status, _, _ := procNtResumeProcess.Call(uintptr(handle))
	if status != 0 {
		return fmt.Errorf("resume managed process: NTSTATUS 0x%x", status)
	}
	return nil
}

func (process *platformProcess) stop(_ ProcessIdentity, _ time.Duration) ([]string, error) {
	process.mu.Lock()
	defer process.mu.Unlock()
	if process.job == 0 {
		// The handle is already released: closing the Job object already killed
		// the tree (kill-on-job-close), so the stop is proven by construction.
		return []string{"job-object-released"}, nil
	}
	ok, _, callErr := procTerminateJobObject.Call(uintptr(process.job), 1)
	if ok == 0 {
		return []string{"terminate-job-object"}, callErr
	}
	return []string{"terminate-job-object"}, nil
}

func (process *platformProcess) terminate() error {
	process.mu.Lock()
	defer process.mu.Unlock()
	if process.job == 0 {
		return nil
	}
	ok, _, callErr := procTerminateJobObject.Call(uintptr(process.job), 1)
	if ok == 0 {
		return callErr
	}
	return nil
}

func (process *platformProcess) close() {
	process.mu.Lock()
	defer process.mu.Unlock()
	if process.process != 0 {
		syscall.CloseHandle(process.process)
		process.process = 0
	}
	if process.job != 0 {
		_ = syscall.CloseHandle(process.job)
		process.job = 0
		process.releases++
	}
}

// closeCount reports how many times the Job handle was really released.
func (process *platformProcess) closeCount() int {
	process.mu.Lock()
	defer process.mu.Unlock()
	return process.releases
}

func (process *platformProcess) verifyGone(_ context.Context) error { return nil }

func platformIdentity(pid int) (ProcessIdentity, error) {
	handle, _, callErr := procOpenProcess.Call(processQueryLimitedInformation, 0, uintptr(uint32(pid)))
	if handle == 0 {
		return ProcessIdentity{}, callErr
	}
	defer syscall.CloseHandle(syscall.Handle(handle))
	var creation, exit, kernel, user syscall.Filetime
	ok, _, callErr := procGetProcessTimes.Call(handle, uintptr(unsafe.Pointer(&creation)), uintptr(unsafe.Pointer(&exit)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user)))
	if ok == 0 {
		return ProcessIdentity{}, callErr
	}
	token := uint64(creation.HighDateTime)<<32 | uint64(creation.LowDateTime)
	return ProcessIdentity{PID: pid, StartToken: fmt.Sprintf("%016x", token)}, nil
}

func platformIdentityAlive(identity ProcessIdentity) (bool, error) {
	handle, _, callErr := procOpenProcess.Call(processQueryLimitedInformation, 0, uintptr(uint32(identity.PID)))
	if handle == 0 {
		if errors.Is(callErr, errorInvalidParameter) {
			return false, nil
		}
		return false, callErr
	}
	defer syscall.CloseHandle(syscall.Handle(handle))
	var exitCode uint32
	ok, _, callErr := procGetExitCodeProcess.Call(handle, uintptr(unsafe.Pointer(&exitCode)))
	if ok == 0 {
		return false, callErr
	}
	if exitCode != 259 {
		return false, nil
	}
	current, err := platformIdentity(identity.PID)
	if err != nil {
		if errors.Is(err, errorInvalidParameter) {
			return false, nil
		}
		return false, err
	}
	return current.StartToken == identity.StartToken, nil
}

// stopCommandResult carries one finished taskkill invocation back to the caller
// that is still waiting for it.
type stopCommandResult struct {
	output []byte
	err    error
}

// platformStopIdentity stops a persisted process identity through taskkill.
//
// taskkill is a detached child: it is never killed when it outlives bound, because
// a half-run taskkill leaves the tree partially stopped and its result unknown. The
// goroutine hands its result to a buffered channel so a late completion is still
// reclaimed (exactly one CombinedOutput/Wait per command) without blocking forever.
// On expiry the caller gets errStopCommandExpired and must verify the tree itself.
func platformStopIdentity(ctx context.Context, identity ProcessIdentity, _, bound time.Duration) ([]string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	actions := []string{"taskkill-process-tree"}
	if bound <= 0 {
		bound = identityStopCommandBound
	}
	command := exec.Command("taskkill", "/PID", strconv.Itoa(identity.PID), "/T", "/F")
	done := make(chan stopCommandResult, 1)
	go func() {
		output, err := command.CombinedOutput()
		done <- stopCommandResult{output: output, err: err}
	}()
	timer := time.NewTimer(bound)
	defer timer.Stop()
	var result stopCommandResult
	select {
	case result = <-done:
	case <-ctx.Done():
		// Same shape as an expiry: the detached command may still finish the job,
		// so this reports "unknown" rather than a failure.
		return append(actions, "taskkill-detached"), fmt.Errorf("%w: taskkill for pid %d was left running: %v", errStopCommandExpired, identity.PID, ctx.Err())
	case <-timer.C:
		return append(actions, "taskkill-detached"), fmt.Errorf("%w: taskkill did not finish for pid %d within %s", errStopCommandExpired, identity.PID, bound)
	}
	if result.err != nil {
		text := strings.ToLower(string(result.output))
		if strings.Contains(text, "not found") || strings.Contains(text, "no running instance") {
			return []string{"already-stopped"}, nil
		}
		trimmed := strings.TrimSpace(string(result.output))
		if trimmed == "" {
			return actions, result.err
		}
		return actions, fmt.Errorf("taskkill failed: %w (%s)", result.err, trimmed)
	}
	return actions, nil
}
