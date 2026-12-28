//go:build windows

package tickets

import (
	"os"
	"syscall"
)

// durableCostLedgerHandleLinkCount reports the number of hard links to the
// object behind an already-opened handle. Windows exposes the link count only
// through a handle, so the query uses GetFileInformationByHandle on the
// caller's file and never re-opens the path (a path re-open could follow a
// final-component reparse point). Retrieval failures are returned so the caller
// fails closed.
func durableCostLedgerHandleLinkCount(file *os.File) (uint64, error) {
	var native syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(syscall.Handle(file.Fd()), &native); err != nil {
		return 0, err
	}
	return uint64(native.NumberOfLinks), nil
}

// durableCostLedgerHandleIdentity captures the stable identity of the object
// behind an already-opened handle from GetFileInformationByHandle: the volume
// serial number plus the file index identify the object uniquely on its
// volume regardless of the name used to open it. Retrieval failures are
// returned so the caller fails closed.
func durableCostLedgerHandleIdentity(file *os.File) (durableCostLedgerHandleID, error) {
	var native syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(syscall.Handle(file.Fd()), &native); err != nil {
		return durableCostLedgerHandleID{}, err
	}
	return durableCostLedgerHandleID{
		field1: uint64(native.VolumeSerialNumber),
		field2: uint64(native.FileIndexHigh),
		field3: uint64(native.FileIndexLow),
	}, nil
}
