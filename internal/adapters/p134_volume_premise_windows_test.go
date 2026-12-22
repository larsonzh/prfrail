//go:build windows

package adapters

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

var (
	testP134Kernel32              = syscall.NewLazyDLL("kernel32.dll")
	testP134ProcGetVolumePathName = testP134Kernel32.NewProc("GetVolumePathNameW")
	testP134ProcGetDriveType      = testP134Kernel32.NewProc("GetDriveTypeW")
	testP134ProcGetVolumeInfo     = testP134Kernel32.NewProc("GetVolumeInformationW")
)

// requireP134TempFixedNTFSVolume explicitly skips the premise-P tests when the
// test temp directory is not hosted on a local fixed NTFS volume (for example
// when TEMP is redirected to ReFS or a network share). It calls kernel32
// directly and never reuses the production volume probe under test, so a
// production regression on an NTFS host cannot turn these tests into skips
// (P134 fix round 7, MEDIUM; non-NTFS skips are registered in the slice report).
func requireP134TempFixedNTFSVolume(t *testing.T, dir string) {
	t.Helper()
	dirPtr, err := syscall.UTF16PtrFromString(dir)
	if err != nil {
		t.Skipf("cannot convert temp dir %q for volume probing: %v", dir, err)
	}
	volumeBuffer := make([]uint16, 1024)
	succeeded, _, callErr := testP134ProcGetVolumePathName.Call(
		uintptr(unsafe.Pointer(dirPtr)),
		uintptr(unsafe.Pointer(&volumeBuffer[0])),
		uintptr(len(volumeBuffer)),
	)
	if succeeded == 0 {
		t.Skipf("cannot resolve volume path for temp dir %q: %v", dir, callErr)
	}
	volumeRoot := syscall.UTF16ToString(volumeBuffer)
	rootPtr, err := syscall.UTF16PtrFromString(volumeRoot)
	if err != nil {
		t.Skipf("cannot convert volume root %q for probing: %v", volumeRoot, err)
	}
	driveType, _, _ := testP134ProcGetDriveType.Call(uintptr(unsafe.Pointer(rootPtr)))
	fileSystemBuffer := make([]uint16, 1024)
	infoResult, _, infoErr := testP134ProcGetVolumeInfo.Call(
		uintptr(unsafe.Pointer(rootPtr)),
		0,
		0,
		0,
		0,
		0,
		uintptr(unsafe.Pointer(&fileSystemBuffer[0])),
		uintptr(len(fileSystemBuffer)),
	)
	if infoResult == 0 {
		t.Skipf("cannot read volume information for %q: %v", volumeRoot, infoErr)
	}
	fileSystem := syscall.UTF16ToString(fileSystemBuffer)
	const driveFixed = 3
	if uint32(driveType) != driveFixed || !strings.EqualFold(fileSystem, "NTFS") {
		t.Skipf("t.TempDir() volume %s is driveType=%d filesystem=%q, not a local fixed NTFS volume; premise-P tests skipped (registered in the slice report)", volumeRoot, uint32(driveType), fileSystem)
	}
}

// TestP134NearestExistingPathFixedVolumePremise pins the premise-P ancestor
// resolution on a fixed NTFS volume (P134 fix round 6, MEDIUM): an existing
// directory resolves to itself, a non-existent nested path resolves to its
// nearest existing ancestor on the same fixed NTFS volume, and empty or
// relative paths stay fail-closed.
func TestP134NearestExistingPathFixedVolumePremise(t *testing.T) {
	dir := t.TempDir()
	requireP134TempFixedNTFSVolume(t, dir)
	got, err := p134NearestExistingPath(dir)
	if err != nil {
		t.Fatalf("nearest existing path of existing dir: %v", err)
	}
	if !strings.EqualFold(filepath.Clean(got), filepath.Clean(dir)) {
		t.Fatalf("nearest existing path = %q, want %q", got, dir)
	}
	if !PublicationDurabilityPremiseSatisfiedForRoot(dir) {
		t.Fatalf("an existing directory on the fixed NTFS volume must satisfy premise P")
	}

	nested := filepath.Join(dir, "missing-level-one", "missing-level-two")
	got, err = p134NearestExistingPath(nested)
	if err != nil {
		t.Fatalf("nearest existing path of nested missing path: %v", err)
	}
	if !strings.EqualFold(filepath.Clean(got), filepath.Clean(dir)) {
		t.Fatalf("nested nearest existing path = %q, want %q", got, dir)
	}
	if !PublicationDurabilityPremiseSatisfiedForRoot(nested) {
		t.Fatalf("a non-existent nested path under a fixed NTFS directory must still satisfy premise P")
	}

	for _, invalid := range []string{"", "relative-root", `relative\path`} {
		if PublicationDurabilityPremiseSatisfiedForRoot(invalid) {
			t.Fatalf("invalid root %q must not satisfy premise P", invalid)
		}
	}
	if _, err := p134NearestExistingPath("relative-root"); err == nil {
		t.Fatal("a relative path must not resolve to an existing ancestor")
	}
}

// TestP134NearestExistingPathDanglingJunctionFailsClosed is the counterexample
// for "unprobeable path falls back to its fixed NTFS parent" (P134 fix round 6,
// MEDIUM): a dangling junction under a fixed NTFS temp directory must not
// resolve to the parent, and Premise P must stay false through it.
func TestP134NearestExistingPathDanglingJunctionFailsClosed(t *testing.T) {
	holder := t.TempDir()
	requireP134TempFixedNTFSVolume(t, holder)
	target := filepath.Join(holder, "missing-junction-target")
	link := filepath.Join(holder, "dangling-junction")
	output, err := exec.Command("cmd.exe", "/c", "mklink", "/J", link, target).CombinedOutput()
	if err != nil {
		t.Skipf("mklink /J is unavailable on this host: %v (%s)", err, strings.TrimSpace(string(output)))
	}
	t.Cleanup(func() { _ = os.Remove(link) })

	if _, err := p134NearestExistingPath(link); err == nil {
		t.Fatal("a dangling junction itself must not resolve as an existing ancestor")
	}
	if _, err := p134NearestExistingPath(filepath.Join(link, "nested")); err == nil {
		t.Fatal("a path through a dangling junction must not walk up to the fixed NTFS parent")
	}
	if PublicationDurabilityPremiseSatisfiedForRoot(filepath.Join(link, "nested")) {
		t.Fatal("a path through a dangling junction must not satisfy premise P")
	}
	if !PublicationDurabilityPremiseSatisfiedForRoot(holder) {
		t.Fatal("the fixed NTFS parent directory must still satisfy premise P")
	}
}

// TestP134NearestExistingPathErrorWhitelist pins the error-class whitelist: only
// not-exist errors may walk up to the parent; any other Stat/Lstat error fails
// closed instead of falling back to a fixed NTFS ancestor.
func TestP134NearestExistingPathErrorWhitelist(t *testing.T) {
	dir := t.TempDir()
	requireP134TempFixedNTFSVolume(t, dir)
	originalStat := p134PremiseStat
	originalLstat := p134PremiseLstat
	t.Cleanup(func() {
		p134PremiseStat = originalStat
		p134PremiseLstat = originalLstat
	})

	missing := filepath.Join(dir, "missing-one", "missing-two")
	got, err := p134NearestExistingPath(missing)
	if err != nil || !strings.EqualFold(filepath.Clean(got), filepath.Clean(dir)) {
		t.Fatalf("not-exist walk-up = %q, %v; want %q", got, err, dir)
	}

	permission := &os.PathError{Op: "stat", Path: missing, Err: fs.ErrPermission}
	p134PremiseStat = func(name string) (os.FileInfo, error) {
		if strings.EqualFold(filepath.Clean(name), filepath.Clean(missing)) {
			return nil, permission
		}
		return originalStat(name)
	}
	if _, err := p134NearestExistingPath(missing); err == nil {
		t.Fatal("a permission error must not walk up to the fixed NTFS parent")
	}
	if PublicationDurabilityPremiseSatisfiedForRoot(missing) {
		t.Fatal("a permission error must fail premise P closed")
	}

	p134PremiseStat = originalStat
	p134PremiseLstat = func(name string) (os.FileInfo, error) {
		if strings.Contains(strings.ToLower(name), "blocked-component") {
			return nil, &os.PathError{Op: "lstat", Path: name, Err: fs.ErrPermission}
		}
		return originalLstat(name)
	}
	if _, err := p134NearestExistingPath(filepath.Join(dir, "blocked-component", "child")); err == nil {
		t.Fatal("a non-not-exist Lstat error must fail closed")
	}
}
