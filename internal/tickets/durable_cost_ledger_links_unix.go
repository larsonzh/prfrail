//go:build !windows

package tickets

import (
	"fmt"
	"os"
	"syscall"
)

// durableCostLedgerHandleLinkCount reports the number of hard links to the
// object behind an already-opened descriptor. file.Stat() issues fstat on that
// descriptor (never a path lookup), so the link count cannot be redirected by a
// final-component alias. Retrieval failures are returned so the caller fails
// closed.
func durableCostLedgerHandleLinkCount(file *os.File) (uint64, error) {
	info, err := file.Stat()
	if err != nil {
		return 0, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat == nil {
		return 0, fmt.Errorf("unexpected file stat type %T", info.Sys())
	}
	return uint64(stat.Nlink), nil
}

// durableCostLedgerHandleIdentity captures the stable identity of the object
// behind an already-opened descriptor from fstat: the device and inode number
// identify the object uniquely regardless of the name used to open it.
// Retrieval failures are returned so the caller fails closed.
func durableCostLedgerHandleIdentity(file *os.File) (durableCostLedgerHandleID, error) {
	info, err := file.Stat()
	if err != nil {
		return durableCostLedgerHandleID{}, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat == nil {
		return durableCostLedgerHandleID{}, fmt.Errorf("unexpected file stat type %T", info.Sys())
	}
	return durableCostLedgerHandleID{field1: uint64(stat.Dev), field2: uint64(stat.Ino)}, nil
}
