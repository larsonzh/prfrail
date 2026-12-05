//go:build windows || linux

package guard

// P113 FIX-AGENT-CLI-EXEC-BOUND counterexamples (§13.1.2) on the guard side: the
// approved executable the guard digests is admitted right below the byte cap and
// refused one byte past it. The tests extend the files with Truncate and do not
// require sparse allocation.
//
// Mutation contracts. The admits test does NOT catch a tightened
// managedExecutableMaxBytes: the image sizes and the bound both derive from the
// constant, so they move together and the +/-1 boundary stays green. What catches
// a drifted constant is TestP113GuardExecBoundConstantIsPinned, which names the
// value as a literal.
//
// What the refuses test catches is the guard's own opening policy. The asserted
// text is the open-phase refusal "is <size> bytes at the <bound> byte bound" that
// only NewBoundFile emits when allowTruncation is false. Passing true at the
// guard's NewBoundFile call, or deleting the `info.Size() > bound` refusal, lets
// the oversized image bind and Hash then refuses with "digest refused for <name>"
// - the same ErrBoundArtifactExceedsBound sentinel, the same outer
// ErrExecutableBinding, a closed handle, but NOT the open-phase wording, so the
// assertion turns red. The refused handle is asserted nil for the same reason: a
// refusal must not hand back the object it refused.
//
// Boundary: the refusal test sits one byte past the cap, so the exact cap is
// exercised as an admitting size - the refusal is `size > bound`, not `>=`.
//
// Cost: the admitting subtests stream roughly 1 GiB through SHA-256 in total (two
// images, each digested once to build the expected value and once inside the
// verification). Truncate makes the images sparse only on file systems that
// support it - on Windows NTFS a truncated file may still be allocated at its
// full length - so the disk cost is up to the image sizes, not zero.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/larsonzh/prfrail/internal/evidence"
)

// p113GuardSparseImage writes one approved image of size bytes, sparsely.
func p113GuardSparseImage(t *testing.T, size int64) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "agent-runner.exe")
	image, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := image.Truncate(size); err != nil {
		_ = image.Close()
		t.Fatal(err)
	}
	if err := image.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

// p113GuardBoundDigest returns the digest verifyApprovedExecutable will recompute,
// taken from ONE bounded open of the same image (the sparse image cannot be
// buffered in memory to use evidence.Digest).
func p113GuardBoundDigest(t *testing.T, path string) string {
	t.Helper()
	file, err := evidence.OpenBoundFile(path, managedExecutableMaxBytes)
	if err != nil {
		t.Fatalf("bind the image to take its expected digest: %v", err)
	}
	defer func() { _ = file.Close() }()
	digest, err := file.Hash(p83Fix7ExecutableDomain)
	if err != nil {
		t.Fatalf("digest the image to take its expected digest: %v", err)
	}
	return digest
}

// TestP113GuardExecBoundConstantIsPinned is the constant-drift sentinel. The
// expected value is written as a literal on purpose: asserting against the
// constant itself would be tautological and would stay green after a drift.
func TestP113GuardExecBoundConstantIsPinned(t *testing.T) {
	const pinned = int64(256 << 20) // 268435456 bytes
	if managedExecutableMaxBytes != pinned {
		t.Fatalf("managedExecutableMaxBytes must stay pinned at %d bytes (256 MiB), got %d", pinned, managedExecutableMaxBytes)
	}
}

// TestP113GuardAdmitsAtCap is the admitting direction: an image one byte below
// the cap and an image exactly at the cap both verify, and the returned handle is
// the verified object.
func TestP113GuardAdmitsAtCap(t *testing.T) {
	for _, tc := range []struct {
		name string
		size int64
	}{
		{name: "one byte below the cap", size: managedExecutableMaxBytes - 1},
		{name: "exactly at the cap", size: managedExecutableMaxBytes},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := p113GuardSparseImage(t, tc.size)
			approved, err := verifyApprovedExecutable(path, &ProcessSpec{
				ExecutableDigest:       p113GuardBoundDigest(t, path),
				ExecutableDigestDomain: p83Fix7ExecutableDomain,
			})
			if err != nil {
				t.Fatalf("an image of %d bytes at the %d byte cap must verify, got %v", tc.size, managedExecutableMaxBytes, err)
			}
			if approved == nil {
				t.Fatal("an admitted image must yield the verified handle")
			}
			if err := approved.Close(); err != nil {
				t.Fatalf("closing the verified handle: %v", err)
			}
		})
	}
}

// TestP113GuardRefusesOverCap is the refusing direction: an image one byte past
// the cap refuses with the binding error AT THE OPEN, in the wording the opening
// check alone produces, and without a verified handle. The refusal also releases
// the handle it opened (the rename control below fails while the deny-delete share
// is held - Windows only).
//
// The open-phase wording is what separates this refusal from the digest refusal,
// which carries the same sentinel: asserting the sentinel alone would stay green
// if the size check disappeared and the truncating digest path took over. The
// control below pins that specificity - the same approval against a small image
// refuses for the digest, without the bound wording.
func TestP113GuardRefusesOverCap(t *testing.T) {
	// The refusal happens at the bound check, before any digest comparison, so the
	// expected digest only has to be present.
	approval := &ProcessSpec{
		ExecutableDigest:       evidence.Digest(p83Fix7ExecutableDomain, []byte("an image the guard refuses for its size")),
		ExecutableDigestDomain: p83Fix7ExecutableDomain,
	}

	oversized := managedExecutableMaxBytes + 1
	path := p113GuardSparseImage(t, oversized)
	approved, err := verifyApprovedExecutable(path, approval)
	if !errors.Is(err, ErrExecutableBinding) {
		t.Fatalf("an image one byte past the cap must refuse with the binding error, got %v", err)
	}
	if approved != nil {
		_ = approved.Close()
		t.Fatal("a refused image must not yield the verified handle")
	}
	refusal := fmt.Sprintf("is %d bytes at the %d byte bound", oversized, managedExecutableMaxBytes)
	if !strings.Contains(err.Error(), refusal) {
		t.Fatalf("an image one byte past the cap must refuse at the open with %q, got %v", refusal, err)
	}

	// The refusal must not retain the opened handle. The rename control only has
	// falsifying force on Windows, from the deny-delete share: once the handle is
	// released the rename succeeds.
	if runtime.GOOS == "windows" {
		if renameErr := os.Rename(path, path+".moved"); renameErr != nil {
			t.Fatalf("a refused verification must not keep the executable handle open, got %v", renameErr)
		}
	}
	// Linux has no os-observable release surface to assert: a still-open
	// descriptor never blocks a rename, so a rename control would pass whether or
	// not the refusal leaked a handle - a false positive. Release correctness
	// there rests on the code paths instead: NewBoundFile closes a refused handle
	// before returning, the approved handle is consumed by descriptor-exec, and a
	// replacement is caught by the digest and object-identity comparison.

	// Control: the very same approval against a small image refuses too, but for
	// the digest - so the bound wording above is specific to the oversized image.
	small := p113GuardSparseImage(t, 32)
	approved, err = verifyApprovedExecutable(small, approval)
	if !errors.Is(err, ErrExecutableBinding) {
		t.Fatalf("a mismatching approval must refuse with the binding error, got %v", err)
	}
	if approved != nil {
		_ = approved.Close()
		t.Fatal("a mismatching approval must not yield the verified handle")
	}
	if strings.Contains(err.Error(), "byte bound") {
		t.Fatalf("a small image must not be refused for its size, got %v", err)
	}
}
