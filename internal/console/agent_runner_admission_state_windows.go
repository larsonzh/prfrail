//go:build windows

package console

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"github.com/larsonzh/prfrail/internal/adapters"
	"github.com/larsonzh/prfrail/internal/guard"
)

// P133 S2-BYOK-ACL-ADMISSION, Windows half: the fixed machine-level admission
// state path and the fail-closed reader that turns the record validation into a
// pure bool for the C1 identity selection gate.
//
// Every seam below is a package variable so an in-package test can redirect the
// state path, count reads (current short-circuit proof) and inject a deterministic
// account-to-SID resolver / operator SID. Production values never change: the
// path is %LOCALAPPDATA%\ProofRail\agent-runner-admission.json (os.UserCacheDir),
// the resolver is LookupAccountNameW and the operator SID comes from the current
// process token.
// test seam; production value unchanged; documented at slice closeout
var agentRunnerAdmissionStatePath = defaultAgentRunnerAdmissionStatePath

// test seam; production value unchanged; documented at slice closeout
var agentRunnerAdmissionStateReadFile = readAgentRunnerAdmissionStateFileBounded

// test seam; production value unchanged; documented at slice closeout
var agentRunnerAdmissionStateResolveAccountSID = lookupLocalAccountSIDText

// test seam; production value unchanged; documented at slice closeout
var agentRunnerAdmissionStateCurrentOperatorSID = currentOperatorUserSIDText

// test seam; production value unchanged; documented at slice closeout
// agentRunnerAdmissionStateRequireLocalAccountSID is the P127 A4 local SAM
// account proof (adapters.RequireLocalManagedAgentAccountSID). It is a seam only
// because the Windows tests drive synthetic SIDs through the admission state
// authorizer; production always uses the adapters verifier.
var agentRunnerAdmissionStateRequireLocalAccountSID = adapters.RequireLocalManagedAgentAccountSID

var (
	agentRunnerAdmissionAdvapi32              = syscall.NewLazyDLL("advapi32.dll")
	procAgentRunnerAdmissionLookupAccountName = agentRunnerAdmissionAdvapi32.NewProc("LookupAccountNameW")
	agentRunnerAdmissionKernel32              = syscall.NewLazyDLL("kernel32.dll")
	procAgentRunnerAdmissionFinalPathName     = agentRunnerAdmissionKernel32.NewProc("GetFinalPathNameByHandleW")
	procAgentRunnerAdmissionLongPathName      = agentRunnerAdmissionKernel32.NewProc("GetLongPathNameW")
)

// agentRunnerAdmissionSidTypeUser is SID_NAME_USE SidTypeUser (winnt.h): the
// only account type accepted as an admissible managed subject. Groups, aliases,
// services and unknown SIDs are refused fail-closed, mirroring the P116
// Resolve-P116SubjectSid (Test-P116UserSid) contract.
const agentRunnerAdmissionSidTypeUser uint32 = 1

// agentRunnerAdmissionRequireUserSIDType validates the SID_NAME_USE value
// returned by LookupAccountNameW. It is a pure helper so the refusal policy is
// mechanically testable without a real account.
func agentRunnerAdmissionRequireUserSIDType(use uint32) error {
	if use != agentRunnerAdmissionSidTypeUser {
		return fmt.Errorf("the account resolves to SID_NAME_USE %d, not SidTypeUser (1)", use)
	}
	return nil
}

// defaultAgentRunnerAdmissionStatePath resolves the fixed machine-level state
// path under the per-user local application data directory. On Windows
// os.UserCacheDir returns %LocalAppData%, so the path is
// %LOCALAPPDATA%\ProofRail\agent-runner-admission.json.
func defaultAgentRunnerAdmissionStatePath() (string, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(cacheDir) == "" {
		return "", errors.New("the user cache directory is empty")
	}
	return filepath.Join(cacheDir, "ProofRail", "agent-runner-admission.json"), nil
}

// agentRunnerAdmissionStateAuthorizes reports whether the machine-level admission
// state file authorizes the selected managed subject. It is intentionally a pure
// bool: no error, path, SID or record content ever leaves this function. Every
// failure - a non-dedicated selection kind, missing/oversized/invalid state file,
// missing/invalid subject binding, unavailable operator SID or account resolution -
// is false (fail-closed).
//
// The state schema is always dedicated (kind must be "dedicated") and the P116
// ACL provisioning admission covers only the dedicated identity surface, so a
// restricted selection can never reuse a dedicated admission state (CONTRACTS.md
// A5: the evidence must belong to THAT identity).
func agentRunnerAdmissionStateAuthorizes(spec guard.ProcessIdentitySpec) bool {
	// P133 r1 L-P1: only a well-formed dedicated selection can authorize the
	// admission state. Non-dedicated kinds, a dedicated selection carrying
	// restricted/deny-only SID options and an empty account are refused before
	// the state path is resolved or any file is read (fail-closed, zero reads).
	if spec.Kind != guard.IdentityDedicated || len(spec.RestrictedSIDs) > 0 || len(spec.DenyOnlySIDs) > 0 {
		return false
	}
	selectedAccount := strings.TrimSpace(spec.Account)
	if selectedAccount == "" {
		return false
	}
	// P133 r1 ⑥ Medium: a dedicated selection names a local account short name;
	// a domain separator or a UPN suffix is refused before the state file is
	// resolved or read (zero reads, fail-closed).
	if strings.ContainsAny(selectedAccount, "\\@") {
		return false
	}
	statePath, err := agentRunnerAdmissionStatePath()
	if err != nil || strings.TrimSpace(statePath) == "" {
		return false
	}
	raw, err := agentRunnerAdmissionStateReadFile(statePath)
	if err != nil {
		return false
	}
	operatorSID, err := agentRunnerAdmissionStateCurrentOperatorSID()
	if err != nil || strings.TrimSpace(operatorSID) == "" {
		return false
	}
	return agentRunnerAdmissionStateValidate(raw, agentRunnerAdmissionStateValidation{
		selectedAccount:        selectedAccount,
		currentOperatorSID:     operatorSID,
		resolveAccountSID:      agentRunnerAdmissionStateResolveAccountSID,
		requireLocalAccountSID: agentRunnerAdmissionStateRequireLocalAccountSID,
	}) == nil
}

// agentRunnerAdmissionFileAttributeReparse is FILE_ATTRIBUTE_REPARSE_POINT
// (winnt.h). The Windows file attribute check backs the os.Lstat ModeSymlink
// check so a junction or any other reparse tag is refused as well.
const agentRunnerAdmissionFileAttributeReparse = 0x00000400

// agentRunnerAdmissionPathIsReparse reports whether path itself is a symlink or
// another reparse point (including a directory junction). os.Lstat inspects the
// entry itself without following the link, and the Windows attribute check
// catches reparse tags that are not reported as ModeSymlink.
func agentRunnerAdmissionPathIsReparse(path string) (bool, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return false, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return true, nil
	}
	pointer, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return false, err
	}
	attributes, err := syscall.GetFileAttributes(pointer)
	if err != nil {
		return false, err
	}
	return attributes&agentRunnerAdmissionFileAttributeReparse != 0, nil
}

// agentRunnerAdmissionStateRequireNoReparseChain checks the state file path and
// every existing ancestor up to the volume root with os.Lstat; any symlink or
// reparse point (junction) at any depth is refused fail-closed, so a redirected
// directory cannot supply a state file outside the fixed location. Missing
// components are skipped so the caller still reaches the open call (which
// fails closed).
func agentRunnerAdmissionStateRequireNoReparseChain(path string) error {
	current := filepath.Clean(path)
	for {
		reparse, err := agentRunnerAdmissionPathIsReparse(current)
		if err == nil {
			if reparse {
				return errors.New("the admission state path or an ancestor is a reparse point")
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}
	return nil
}

// agentRunnerAdmissionStateNormalizeHandleFinalPath strips the Win32 verbatim
// prefixes GetFinalPathNameByHandleW returns: \\?\UNC\server\share ->
// \\server\share and \\?\C:\... -> C:\....
func agentRunnerAdmissionStateNormalizeHandleFinalPath(path string) string {
	const (
		verbatimPrefix    = `\\?\`
		verbatimUNCPrefix = `\\?\UNC\`
	)
	if len(path) >= len(verbatimUNCPrefix) && strings.EqualFold(path[:len(verbatimUNCPrefix)], verbatimUNCPrefix) {
		return `\\` + path[len(verbatimUNCPrefix):]
	}
	if strings.HasPrefix(path, verbatimPrefix) {
		return path[len(verbatimPrefix):]
	}
	return path
}

// agentRunnerAdmissionStateHandleFinalPath resolves the opened handle's
// normalized DOS final path with GetFinalPathNameByHandleW (two-call contract).
// An unavailable API, a failed call or a length mismatch is an error
// (fail-closed).
func agentRunnerAdmissionStateHandleFinalPath(file *os.File) (string, error) {
	if err := procAgentRunnerAdmissionFinalPathName.Find(); err != nil {
		return "", fmt.Errorf("the final-path API is unavailable: %v", err)
	}
	handle := file.Fd()
	required, _, callErr := procAgentRunnerAdmissionFinalPathName.Call(handle, 0, 0, 0)
	if required == 0 {
		return "", fmt.Errorf("resolve the opened file final path: %v", callErr)
	}
	buffer := make([]uint16, int(required)+1)
	written, _, callErr := procAgentRunnerAdmissionFinalPathName.Call(
		handle,
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(len(buffer)),
		0,
	)
	if written == 0 || int(written) >= len(buffer) {
		return "", fmt.Errorf("resolve the opened file final path: %v", callErr)
	}
	text := syscall.UTF16ToString(buffer[:int(written)])
	return agentRunnerAdmissionStateNormalizeHandleFinalPath(text), nil
}

// agentRunnerAdmissionStateLongPath resolves the long spelling of an existing
// path with GetLongPathNameW (two-call contract). Windows can expose the same
// file through an 8.3 short alias (for example the CI runner's RUNNER~1
// profile) while GetFinalPathNameByHandleW returns the long spelling; both
// sides of the handle comparison are normalized to the long spelling before
// the ASCII fold so equivalent spellings of the same object compare equal. An
// unavailable API, a failed call or a length mismatch is an error
// (fail-closed).
func agentRunnerAdmissionStateLongPath(path string) (string, error) {
	if err := procAgentRunnerAdmissionLongPathName.Find(); err != nil {
		return "", fmt.Errorf("the long-path API is unavailable: %v", err)
	}
	pointer, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return "", fmt.Errorf("encode the admission state path: %v", err)
	}
	buffer := make([]uint16, len(path)+1)
	written, _, callErr := procAgentRunnerAdmissionLongPathName.Call(
		uintptr(unsafe.Pointer(pointer)),
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(len(buffer)),
	)
	if written == 0 {
		return "", fmt.Errorf("resolve the admission state long path: %v", callErr)
	}
	if int(written) >= len(buffer) {
		buffer = make([]uint16, int(written)+1)
		written, _, callErr = procAgentRunnerAdmissionLongPathName.Call(
			uintptr(unsafe.Pointer(pointer)),
			uintptr(unsafe.Pointer(&buffer[0])),
			uintptr(len(buffer)),
		)
		if written == 0 || int(written) >= len(buffer) {
			return "", fmt.Errorf("resolve the admission state long path: %v", callErr)
		}
	}
	return syscall.UTF16ToString(buffer[:int(written)]), nil
}

// readAgentRunnerAdmissionStateFileBounded reads at most one byte past the
// state byte bound, so an oversized state file is refused by the validator
// without being fully buffered.
//
// P133 r1 L-P2 / r2: before opening, the state file itself and every existing
// ancestor up to the volume root are checked with os.Lstat; any symlink or
// reparse point (junction) is refused fail-closed. After opening, the handle
// must be a regular file and its final path (GetFinalPathNameByHandleW) must
// match the expected path (both sides normalized to the long spelling with
// GetLongPathNameW, then filepath.Clean and the ASCII-only case fold shared
// with the proof path relation); any mismatch or API failure is refused, so a
// redirected handle cannot supply a state file outside the fixed location.
func readAgentRunnerAdmissionStateFileBounded(path string) ([]byte, error) {
	if err := agentRunnerAdmissionStateRequireNoReparseChain(path); err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("the admission state path is not a regular file")
	}
	finalPath, err := agentRunnerAdmissionStateHandleFinalPath(file)
	if err != nil {
		return nil, err
	}
	finalLongPath, err := agentRunnerAdmissionStateLongPath(finalPath)
	if err != nil {
		return nil, err
	}
	expectedLongPath, err := agentRunnerAdmissionStateLongPath(path)
	if err != nil {
		return nil, err
	}
	if agentRunnerAdmissionStateFoldASCIIPath(filepath.Clean(finalLongPath)) != agentRunnerAdmissionStateFoldASCIIPath(filepath.Clean(expectedLongPath)) {
		return nil, errors.New("the opened admission state handle does not match the expected path")
	}
	return io.ReadAll(io.LimitReader(file, agentRunnerAdmissionStateByteBound+1))
}

// lookupLocalAccountSIDText resolves one local account name to its SID text with
// LookupAccountNameW(NULL, account). It implements the two-call contract: the
// sizing call fills the required SID/domain buffer sizes and the second call
// translates the name and reports the SID_NAME_USE. Only SidTypeUser is
// accepted; any failure (including a non-user account type) returns an error,
// which the gate turns into false.
func lookupLocalAccountSIDText(account string) (string, error) {
	namePointer, err := syscall.UTF16PtrFromString(account)
	if err != nil {
		return "", fmt.Errorf("encode the account name: %v", err)
	}
	var sidSize, domainSize, use uint32
	_, _, _ = procAgentRunnerAdmissionLookupAccountName.Call(
		0,
		uintptr(unsafe.Pointer(namePointer)),
		0,
		uintptr(unsafe.Pointer(&sidSize)),
		0,
		uintptr(unsafe.Pointer(&domainSize)),
		uintptr(unsafe.Pointer(&use)),
	)
	if sidSize == 0 {
		return "", errors.New("the account name does not resolve to a SID")
	}
	sidBuffer := make([]byte, sidSize)
	domainBuffer := make([]uint16, domainSize+1)
	ok, _, callErr := procAgentRunnerAdmissionLookupAccountName.Call(
		0,
		uintptr(unsafe.Pointer(namePointer)),
		uintptr(unsafe.Pointer(&sidBuffer[0])),
		uintptr(unsafe.Pointer(&sidSize)),
		uintptr(unsafe.Pointer(&domainBuffer[0])),
		uintptr(unsafe.Pointer(&domainSize)),
		uintptr(unsafe.Pointer(&use)),
	)
	if ok == 0 {
		return "", fmt.Errorf("resolve the account SID: %v", callErr)
	}
	if err := agentRunnerAdmissionRequireUserSIDType(use); err != nil {
		return "", fmt.Errorf("resolve the account SID: %v", err)
	}
	text, err := (*syscall.SID)(unsafe.Pointer(&sidBuffer[0])).String()
	if err != nil {
		return "", fmt.Errorf("render the account SID: %v", err)
	}
	return text, nil
}

// currentOperatorUserSIDText renders the invoking process token's user SID.
func currentOperatorUserSIDText() (string, error) {
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		return "", fmt.Errorf("obtain the process handle: %v", err)
	}
	var token syscall.Token
	if err := syscall.OpenProcessToken(process, syscall.TOKEN_QUERY, &token); err != nil {
		return "", fmt.Errorf("open the process token: %v", err)
	}
	defer func() { _ = token.Close() }()
	user, err := token.GetTokenUser()
	if err != nil || user == nil || user.User.Sid == nil {
		return "", fmt.Errorf("read the process token user: %v", err)
	}
	text, err := user.User.Sid.String()
	if err != nil {
		return "", fmt.Errorf("render the process token user SID: %v", err)
	}
	return text, nil
}
