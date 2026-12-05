package adapters

// P113 FIX-AGENT-CLI-EXEC-BOUND counterexamples (§13.1.2): the executable the
// probe binds is admitted right below the byte cap and refused one byte past it.
// The tests extend the files with Truncate and do not require sparse allocation.
//
// Mutation contracts. The admitting direction goes through CopilotCLIExecutableHash,
// the production entry the probe uses, so the bound under test is the bound the
// probe actually applies: reverting the bound handed to evidence.OpenBoundFile
// inside that function turns the admits test red, which a test-side
// evidence.OpenBoundFile call could never do. The refuses test keeps exercising
// the evidence layer directly: deleting the `info.Size() > bound` refusal in
// evidence.NewBoundFile turns it red (an oversized image would bind instead of
// refusing).
//
// The admits test does NOT catch a tightened CopilotCLIExecutableMaxBytes on its
// own: the image sizes and the bound both derive from the constant, so they move
// together and the +/-1 boundary stays green. What catches a drifted constant is
// TestP113ExecBoundConstantsArePinned, which names the value as a literal.
//
// Boundary: the refusal test sits one byte past the cap, so the exact cap is
// exercised as an admitting size - the refusal is `size > bound`, not `>=`.
//
// Cost: the admitting subtests stream roughly 512 MiB through SHA-256 in total
// (one digest pass per image). Truncate makes an image sparse only on file
// systems that support it - on Windows NTFS a truncated file may still be
// allocated at its full length - so the disk cost is up to the image sizes, not
// zero.

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/larsonzh/prfrail/internal/evidence"
)

// p113ExecBoundSparseImage writes one executable image of size bytes, sparsely.
func p113ExecBoundSparseImage(t *testing.T, size int64) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "copilot.exe")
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

// TestP113ExecBoundConstantsArePinned is the constant-drift sentinel. The
// expected value is written as a literal on purpose: asserting against the
// constant itself would be tautological and would stay green after a drift.
func TestP113ExecBoundConstantsArePinned(t *testing.T) {
	const pinned = int64(256 << 20) // 268435456 bytes
	if CopilotCLIExecutableMaxBytes != pinned {
		t.Fatalf("CopilotCLIExecutableMaxBytes must stay pinned at %d bytes (256 MiB), got %d", pinned, CopilotCLIExecutableMaxBytes)
	}
}

// TestP113ExecBoundAdmitsAtCap is the admitting direction: an image one byte
// below the cap and an image exactly at the cap are both admitted by the probe's
// production entry, which binds the executable once and hashes that same handle.
func TestP113ExecBoundAdmitsAtCap(t *testing.T) {
	for _, tc := range []struct {
		name string
		size int64
	}{
		{name: "one byte below the cap", size: CopilotCLIExecutableMaxBytes - 1},
		{name: "exactly at the cap", size: CopilotCLIExecutableMaxBytes},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := p113ExecBoundSparseImage(t, tc.size)
			// The admission goes through the production entry, so a bound
			// regression inside CopilotCLIExecutableHash is what this test sees;
			// binding here directly would keep it green while the pinned CLI is
			// refused again.
			digest, err := CopilotCLIExecutableHash(path)
			if err != nil {
				t.Fatalf("an image of %d bytes at the %d byte cap must be admitted by the probe entry, got %v", tc.size, CopilotCLIExecutableMaxBytes, err)
			}
			if !evidence.ValidHash(digest) {
				t.Fatalf("the admitted image must yield a well-formed digest, got %q", digest)
			}
		})
	}
}

// TestP113ExecBoundRefusesOverCap is the refusing direction: an image one byte
// past the cap is refused at open time with the bound error and yields no handle,
// so nothing is ever digested over a prefix.
func TestP113ExecBoundRefusesOverCap(t *testing.T) {
	path := p113ExecBoundSparseImage(t, CopilotCLIExecutableMaxBytes+1)
	file, err := evidence.OpenBoundFile(path, CopilotCLIExecutableMaxBytes)
	if !errors.Is(err, evidence.ErrBoundArtifactExceedsBound) {
		t.Fatalf("an image one byte past the cap must refuse with the bound error, got %v", err)
	}
	if file != nil {
		_ = file.Close()
		t.Fatal("a refused image must yield no handle")
	}
}
