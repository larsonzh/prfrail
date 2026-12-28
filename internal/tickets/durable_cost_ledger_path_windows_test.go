//go:build windows

package tickets

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// TestP145DurablePathWindowsShortNameSharesCanonicalLock proves that the 8.3
// short spelling of a long ledger name and its long spelling bind the same
// canonical path (and therefore one .lock side-car): both spellings must
// report the same canonical Path() and the directory must contain exactly one
// lock file. Volumes with 8.3 name generation disabled report the long path
// from GetShortPathName and are skipped honestly.
func TestP145DurablePathWindowsShortNameSharesCanonicalLock(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)
	longPath := filepath.Join(root, "LongLedgerFileName.json")
	if err := os.Rename(fixture.path, longPath); err != nil {
		t.Fatalf("rename ledger to long file name: %v", err)
	}
	shortPath, err := p145WindowsShortPath(longPath)
	if err != nil {
		t.Skipf("GetShortPathName is unavailable here: %v", err)
	}
	// Skip only when the leaf name itself has no 8.3 spelling; an 8.3
	// ancestor (CI's RUNNER~1) must not skip the leaf-name proof.
	if filepath.Base(shortPath) == filepath.Base(longPath) {
		t.Skipf("8.3 short-name generation for the leaf is disabled on this volume (short path %q)", shortPath)
	}
	wantLong, err := filepath.EvalSymlinks(longPath)
	if err != nil {
		t.Fatalf("resolve long ledger path %q: %v", longPath, err)
	}

	longLedger, err := OpenDurableCostLedgerAt(ctx, longPath, fixture.record)
	if err != nil {
		t.Fatalf("open ledger via long spelling %q: %v", longPath, err)
	}
	longCanonical := longLedger.Path()
	if longCanonical != wantLong {
		_ = longLedger.Close()
		t.Fatalf("long spelling Path() = %q, want canonical long name %q", longCanonical, wantLong)
	}
	if got := filepath.Base(longCanonical); got != "LongLedgerFileName.json" {
		_ = longLedger.Close()
		t.Fatalf("canonical ledger base = %q, want %q", got, "LongLedgerFileName.json")
	}

	shortLedger, err := OpenDurableCostLedgerAt(ctx, shortPath, fixture.record)
	if err != nil {
		_ = longLedger.Close()
		t.Fatalf("open ledger via 8.3 short spelling %q: %v", shortPath, err)
	}
	shortCanonical := shortLedger.Path()
	if shortCanonical != longCanonical {
		_ = shortLedger.Close()
		_ = longLedger.Close()
		t.Fatalf("short spelling Path() = %q, want canonical %q", shortCanonical, longCanonical)
	}
	if _, statErr := os.Stat(longCanonical + ".lock"); statErr != nil {
		_ = shortLedger.Close()
		_ = longLedger.Close()
		t.Fatalf("lock file must exist at the canonical path %q: %v", longCanonical+".lock", statErr)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		_ = shortLedger.Close()
		_ = longLedger.Close()
		t.Fatalf("read ledger directory: %v", err)
	}
	lockCount := 0
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".lock") {
			lockCount++
		}
	}
	if err := shortLedger.Close(); err != nil {
		t.Fatalf("close short-spelling ledger: %v", err)
	}
	if err := longLedger.Close(); err != nil {
		t.Fatalf("close long-spelling ledger: %v", err)
	}
	if lockCount != 1 {
		t.Fatalf("long and short spellings must share one lock file, found %d in %q", lockCount, root)
	}
}

// TestP145DurablePathWindowsShortAncestorSharesCanonicalLock covers the CI
// RUNNER~1 failure mode: only an ancestor directory carries an 8.3 short
// spelling while the ledger leaf keeps its regular name. The canonical Path()
// bound from the verified handle must be the long spelling for either input
// spelling, and both opens must share one .lock side-car. Volumes with 8.3
// name generation disabled for the directory are skipped honestly.
func TestP145DurablePathWindowsShortAncestorSharesCanonicalLock(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	longDir := filepath.Join(root, "LongLedgerDirectoryName")
	if err := os.MkdirAll(longDir, 0o700); err != nil {
		t.Fatalf("mkdir long ledger directory: %v", err)
	}
	fixture := p145WriteExistingLedger(t, longDir, 1000, 10, 1000)
	longPath := fixture.path

	shortDir, err := p145WindowsShortPath(longDir)
	if err != nil {
		t.Skipf("GetShortPathName is unavailable here: %v", err)
	}
	if shortDir == longDir {
		t.Skipf("8.3 short-name generation is disabled on this volume (directory short path equals long path %q)", longDir)
	}
	shortPath := filepath.Join(shortDir, p145PathLedgerName)
	wantCanonical, err := filepath.EvalSymlinks(longPath)
	if err != nil {
		t.Fatalf("resolve long ledger path %q: %v", longPath, err)
	}
	// Guard that the fixture actually exercises the shortened-ancestor case:
	// the raw short spelling must differ from the canonical long path, so a
	// literal Path() == shortPath comparison would deterministically fail.
	if shortPath == wantCanonical {
		t.Fatalf("shortened-ancestor fixture did not shorten the path: short=%q canonical=%q", shortPath, wantCanonical)
	}
	if got := filepath.Base(wantCanonical); got != p145PathLedgerName {
		t.Fatalf("canonical ledger base = %q, want %q", got, p145PathLedgerName)
	}

	shortLedger, err := OpenDurableCostLedgerAt(ctx, shortPath, fixture.record)
	if err != nil {
		t.Fatalf("open ledger via shortened ancestor %q: %v", shortPath, err)
	}
	if got := shortLedger.Path(); got != wantCanonical {
		_ = shortLedger.Close()
		t.Fatalf("shortened-ancestor Path() = %q, want canonical %q", got, wantCanonical)
	}

	longLedger, err := OpenDurableCostLedgerAt(ctx, longPath, fixture.record)
	if err != nil {
		_ = shortLedger.Close()
		t.Fatalf("open ledger via long path %q: %v", longPath, err)
	}
	if got := longLedger.Path(); got != wantCanonical {
		_ = longLedger.Close()
		_ = shortLedger.Close()
		t.Fatalf("long-ancestor Path() = %q, want canonical %q", got, wantCanonical)
	}
	if _, statErr := os.Stat(wantCanonical + ".lock"); statErr != nil {
		_ = longLedger.Close()
		_ = shortLedger.Close()
		t.Fatalf("lock file must exist at the canonical path %q: %v", wantCanonical+".lock", statErr)
	}
	entries, err := os.ReadDir(longDir)
	if err != nil {
		_ = longLedger.Close()
		_ = shortLedger.Close()
		t.Fatalf("read ledger directory: %v", err)
	}
	lockCount := 0
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".lock") {
			lockCount++
		}
	}
	if err := longLedger.Close(); err != nil {
		t.Fatalf("close long-path ledger: %v", err)
	}
	if err := shortLedger.Close(); err != nil {
		t.Fatalf("close shortened-ancestor ledger: %v", err)
	}
	if lockCount != 1 {
		t.Fatalf("shortened ancestor and long path must share one lock file, found %d in %q", lockCount, longDir)
	}
}

// p145WindowsShortPath returns the 8.3 short spelling of the path.
func p145WindowsShortPath(longPath string) (string, error) {
	longPtr, err := syscall.UTF16PtrFromString(longPath)
	if err != nil {
		return "", err
	}
	var buf [512]uint16
	n, err := syscall.GetShortPathName(longPtr, &buf[0], uint32(len(buf)))
	if err != nil {
		return "", err
	}
	if n == 0 {
		return "", fmt.Errorf("GetShortPathName(%q) returned zero", longPath)
	}
	if uint32(n) >= uint32(len(buf)) {
		return "", fmt.Errorf("GetShortPathName(%q) buffer too small: need %d", longPath, n)
	}
	return syscall.UTF16ToString(buf[:n]), nil
}
