//go:build !windows

package tickets

import (
	"os"
	"syscall"
)

// openDurableCostLedgerFile opens the resolved ledger path without following a
// final-component symbolic link and without blocking on a FIFO or other
// special file. O_CLOEXEC keeps the descriptor out of child processes.
func openDurableCostLedgerFile(resolved string) (*os.File, error) {
	fd, err := syscall.Open(resolved, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), resolved), nil
}

// durableCostLedgerCanonicalPath returns the resolved path unchanged: the
// EvalSymlinks-resolved parent plus the original leaf name is already the
// canonical name for a regular, non-symlink, singly-linked final component on
// Unix.
func durableCostLedgerCanonicalPath(_ *os.File, resolved string) (string, error) {
	return resolved, nil
}
