//go:build windows

package tickets

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

// openDurableCostLedgerFile opens the resolved ledger path read-only without
// following a final-component reparse point. The object class is classified on
// the opened handle itself: reparse points and directories are refused before
// any bytes are read, so a name swapped for a link or a directory between the
// Lstat pre-check and the open cannot redirect the read.
func openDurableCostLedgerFile(resolved string) (*os.File, error) {
	name, err := syscall.UTF16PtrFromString(resolved)
	if err != nil {
		return nil, fmt.Errorf("%w: durable ledger path %q: %w", ErrInvalidCostLedger, resolved, err)
	}
	handle, err := syscall.CreateFile(
		name,
		syscall.GENERIC_READ,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil,
		syscall.OPEN_EXISTING,
		syscall.FILE_FLAG_OPEN_REPARSE_POINT,
		0,
	)
	if err != nil {
		return nil, fmt.Errorf("%w: open durable ledger %q: %w", ErrInvalidCostLedger, resolved, err)
	}
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(handle, &info); err != nil {
		_ = syscall.CloseHandle(handle)
		return nil, fmt.Errorf("%w: stat durable ledger %q: %w", ErrInvalidCostLedger, resolved, err)
	}
	if info.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		_ = syscall.CloseHandle(handle)
		return nil, fmt.Errorf("%w: durable ledger path %q must not be a reparse point", ErrInvalidCostLedger, resolved)
	}
	if info.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY != 0 {
		_ = syscall.CloseHandle(handle)
		return nil, fmt.Errorf("%w: durable ledger path %q must be a regular file", ErrInvalidCostLedger, resolved)
	}
	return os.NewFile(uintptr(handle), resolved), nil
}

// durableCostLedgerCanonicalPathMaxUnits bounds the buffer-growth loop below
// (65536 UTF-16 units, far above the 32767-unit NT path limit); a required
// size at or above the cap fails closed instead of growing without bound.
const durableCostLedgerCanonicalPathMaxUnits = 65536

var (
	durableCostLedgerKernel32          = syscall.NewLazyDLL("kernel32.dll")
	procDurableCostLedgerFinalPathName = durableCostLedgerKernel32.NewProc("GetFinalPathNameByHandleW")
)

// durableCostLedgerCanonicalPath resolves the canonical final name of the
// object behind an already-open no-follow verified handle via
// GetFinalPathNameByHandleW, so the 8.3 short spelling and the long spelling
// of the same regular file bind the same canonical path and therefore the
// same lock side-car. Go's syscall package does not export
// GetFinalPathNameByHandleW, so the package-level proc is loaded from
// kernel32.dll directly and resolved with Find() before use. Any failure
// fails closed with ErrInvalidCostLedger.
func durableCostLedgerCanonicalPath(file *os.File, resolved string) (string, error) {
	if err := procDurableCostLedgerFinalPathName.Find(); err != nil {
		return "", fmt.Errorf("%w: resolve canonical name of durable ledger %q: final-path API unavailable: %v", ErrInvalidCostLedger, resolved, err)
	}
	bufSize := 256
	for {
		buf := make([]uint16, bufSize)
		result, _, callErr := procDurableCostLedgerFinalPathName.Call(
			uintptr(file.Fd()),
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)),
			0,
		)
		if result == 0 {
			return "", fmt.Errorf("%w: resolve canonical name of durable ledger %q: %v", ErrInvalidCostLedger, resolved, callErr)
		}
		if uint64(result) < uint64(len(buf)) {
			return normalizeDurableCostLedgerWindowsPath(syscall.UTF16ToString(buf[:result])), nil
		}
		if uint64(result) >= durableCostLedgerCanonicalPathMaxUnits {
			return "", fmt.Errorf("%w: canonical name of durable ledger %q requires %d UTF-16 units, exceeding the %d unit cap", ErrInvalidCostLedger, resolved, result, durableCostLedgerCanonicalPathMaxUnits)
		}
		bufSize = int(result) + 1
	}
}

// normalizeDurableCostLedgerWindowsPath converts the extended-length form
// returned by GetFinalPathNameByHandleW into a normal path: the \\?\ prefix
// is stripped and \\?\UNC\server\share becomes \\server\share.
func normalizeDurableCostLedgerWindowsPath(final string) string {
	const extendedPrefix = `\\?\`
	if !strings.HasPrefix(final, extendedPrefix) {
		return final
	}
	rest := final[len(extendedPrefix):]
	if strings.HasPrefix(rest, `UNC\`) {
		return `\` + rest[len(`UNC`):]
	}
	return rest
}
