//go:build !windows

package tickets

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// T14: a FIFO (named pipe) in the ledger path is refused as a non-regular file
// before any open (which could block with no writer) or side-car lock
// creation. Platforms where mkfifo is unavailable skip.
func TestP145DurablePathNonRegularFileRejected(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	seed := p145WriteExistingLedger(t, t.TempDir(), 1000, 10, 1000)
	fifoPath := filepath.Join(root, "ledger-fifo")
	if err := syscall.Mkfifo(fifoPath, 0o600); err != nil {
		t.Skipf("mkfifo is not available here: %v", err)
	}

	ledger, err := OpenDurableCostLedgerAt(ctx, fifoPath, seed.record)
	if err == nil {
		_ = ledger.Close()
		t.Fatalf("FIFO ledger path must be refused")
	}
	if !errors.Is(err, ErrInvalidCostLedger) {
		t.Fatalf("FIFO path: want %v, got %v", ErrInvalidCostLedger, err)
	}
	if _, statErr := os.Stat(fifoPath + ".lock"); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("FIFO refusal must not create a side-car lock: stat err=%v", statErr)
	}

	readDone := make(chan error, 1)
	go func() {
		_, readErr := ReadDurableCostLedgerAt(fifoPath)
		readDone <- readErr
	}()
	select {
	case readErr := <-readDone:
		if readErr == nil {
			t.Fatalf("ReadDurableCostLedgerAt must refuse a FIFO ledger path")
		}
		if !errors.Is(readErr, ErrInvalidCostLedger) {
			t.Fatalf("FIFO read: want %v, got %v", ErrInvalidCostLedger, readErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("ReadDurableCostLedgerAt blocked on a FIFO ledger path")
	}
}
