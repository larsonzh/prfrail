package tickets

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// OpenDurableCostLedgerAt binds an EXISTING canonical ledger file to the frozen
// durable cost ledger protocol (P39/P40). Unlike OpenDurableCostLedger it does
// not derive the file name from the ledger scope: the caller names the file,
// which is how a production run binds <runDir>/cost-ledger.json (the ledger the
// CLI decodes and the cost report reads) to the same lock, reload, prefix and
// commit sequence.
//
// The ledger must already exist. A missing file fails closed with
// ErrInvalidCostLedger without writing an initialization marker or allocation,
// so this entry point can never issue an initial allocation or recreate a
// deleted ledger. The pre-check refuses a missing path before acquiring the
// scope lock; the locked open is exists-only and repeats the refusal if the
// ledger vanished in between. The identity is taken from the decoded record:
// the file on disk must carry exactly that ledger identity or the open is
// refused (identity drift).
//
// Path and alias discipline:
//   - the input path is normalized to an absolute clean path and its final
//     component is checked with Lstat: a symbolic link is refused (rather than
//     silently followed), and only a regular file is accepted, so directories,
//     FIFOs and other special files are refused before any potentially
//     blocking open;
//   - only the parent directory is resolved with EvalSymlinks; the original
//     final name is kept for the no-follow open, so the refusal checks see the
//     caller's spelling. After the no-follow handle verification the
//     canonical final name is bound from that verified handle itself
//     (GetFinalPathNameByHandle on Windows; the resolved parent plus leaf on
//     Unix), and path, root and the side-car lock path all derive from that
//     canonical name. Symlinked parent-directory aliases therefore read,
//     replace and lock the same file, Path() matches EvalSymlinks for a normal
//     regular leaf, and on Windows the 8.3 short spelling and the long
//     spelling bind the same canonical path and share one lock;
//   - the regular-file type, the hard-link count and a stable handle identity
//     are captured from each opened no-follow handle before any bytes are
//     read. The in-lock first read pins the identity from its own precheck
//     handle and compares it against the actual reading handle, so a name
//     swapped for a different object (even a byte-identical one) between the
//     two opens is refused. The pre-check that runs before the scope lock
//     also verifies regular file and single link count, so a hard-linked,
//     symbolic-link or non-regular ledger is refused before any .lock or
//     .init file is created;
//   - residual boundary: the frozen readDiskLocked/commitLocked protocol still
//     reads and atomically replaces ledger.path by name and cannot rebind file
//     identity on every disk access without modifying the P39/P40 frozen
//     files. A non-cooperative external actor that retargets a component of the
//     resolved path (renames it and substitutes a symbolic link) while the
//     ledger is open therefore remains an out-of-protocol threat.
func OpenDurableCostLedgerAt(ctx context.Context, path string, record CostLedgerRecord) (*DurableCostLedger, error) {
	if ctx == nil {
		return nil, fmt.Errorf("%w: durable ledger requires a context", ErrInvalidCostLedger)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	resolvedPath, err := resolveDurableCostLedgerPath(path)
	if err != nil {
		return nil, err
	}
	identity, err := durableLedgerIdentityFromRecord(record)
	if err != nil {
		return nil, err
	}
	// Verify the object on a no-follow handle before the scope lock is taken
	// and bind the canonical final name from that verified handle: a
	// hard-linked, symbolic-link or non-regular ledger is refused without
	// creating .lock or .init, and every later path (ledger.path, root,
	// lockPath) derives from the canonical name, so 8.3 short spellings and
	// parent aliases share one lock.
	canonicalPath, err := precheckDurableCostLedgerPath(resolvedPath)
	if err != nil {
		return nil, err
	}
	ledger := &DurableCostLedger{
		root:        filepath.Dir(canonicalPath),
		path:        canonicalPath,
		lockPath:    canonicalPath + ".lock",
		identity:    identity,
		initial:     AllocationInput{},
		commitFault: nil,
	}
	if durableCostLedgerAfterPrecheckHook != nil {
		durableCostLedgerAfterPrecheckHook()
	}
	if err := ledger.run(ctx, ledger.openExistingLocked); err != nil {
		return nil, err
	}
	return ledger, nil
}

// durableCostLedgerAfterPrecheckHook is test-only, invoked between the
// pre-check and the locked open. Production leaves it nil.
var durableCostLedgerAfterPrecheckHook func()

// durableCostLedgerBetweenReadHandlesHook is test-only, invoked inside
// ReadDurableCostLedgerAt between the precheck-handle identity capture/close
// and the reading-handle open. Production leaves it nil.
var durableCostLedgerBetweenReadHandlesHook func()

// durableCostLedgerHandleID is the stable identity of the object behind an
// opened no-follow handle. Windows fills the volume serial number plus the
// file index; Unix fills the device and inode. The third field stays zero on
// Unix. The struct is comparable, so equality is plain ==.
type durableCostLedgerHandleID struct {
	field1 uint64
	field2 uint64
	field3 uint64
}

// equal reports whether the handle identity matches another.
func (id durableCostLedgerHandleID) equal(other durableCostLedgerHandleID) bool {
	return id == other
}

// ReadDurableCostLedgerAt reads and decodes an existing canonical ledger with
// the same hardening as OpenDurableCostLedgerAt: the final component must be a
// regular, non-symlink, singly-linked file. The function opens a no-follow
// precheck handle, verifies it (regular file, exactly one hard link) and
// captures its stable handle identity, binds the canonical final name from
// that handle, closes it, then opens the actual reading handle at the
// canonical path, re-verifies it and compares its handle identity with the
// precheck identity before any bytes are read. A name that was swapped for a
// different object between the two opens is refused even when the substitute
// carries identical bytes. A missing path fails closed with the same
// pre-existing-ledger refusal used by the durable open, so a caller that reads
// before opening can never block on a FIFO or follow a symbolic-link alias.
func ReadDurableCostLedgerAt(path string) (CostLedgerRecord, error) {
	resolvedPath, err := resolveDurableCostLedgerPath(path)
	if err != nil {
		return CostLedgerRecord{}, err
	}
	precheck, err := openDurableCostLedgerFile(resolvedPath)
	if err != nil {
		return CostLedgerRecord{}, fmt.Errorf("%w: open durable ledger %q: %w", ErrInvalidCostLedger, resolvedPath, err)
	}
	if err := verifyDurableCostLedgerHandle(precheck, resolvedPath); err != nil {
		_ = precheck.Close()
		return CostLedgerRecord{}, err
	}
	precheckID, err := durableCostLedgerHandleIdentity(precheck)
	if err != nil {
		_ = precheck.Close()
		return CostLedgerRecord{}, fmt.Errorf("%w: durable ledger %q handle identity is unavailable: %w", ErrInvalidCostLedger, resolvedPath, err)
	}
	canonicalPath, err := durableCostLedgerCanonicalPath(precheck, resolvedPath)
	if err != nil {
		_ = precheck.Close()
		return CostLedgerRecord{}, err
	}
	if err := precheck.Close(); err != nil {
		return CostLedgerRecord{}, fmt.Errorf("%w: close durable ledger %q: %w", ErrInvalidCostLedger, resolvedPath, err)
	}
	if durableCostLedgerBetweenReadHandlesHook != nil {
		durableCostLedgerBetweenReadHandlesHook()
	}
	file, err := openDurableCostLedgerFile(canonicalPath)
	if err != nil {
		return CostLedgerRecord{}, fmt.Errorf("%w: open durable ledger %q: %w", ErrInvalidCostLedger, canonicalPath, err)
	}
	defer func() { _ = file.Close() }()
	if err := verifyDurableCostLedgerHandle(file, canonicalPath); err != nil {
		return CostLedgerRecord{}, err
	}
	readID, err := durableCostLedgerHandleIdentity(file)
	if err != nil {
		return CostLedgerRecord{}, fmt.Errorf("%w: durable ledger %q handle identity is unavailable: %w", ErrInvalidCostLedger, canonicalPath, err)
	}
	if !precheckID.equal(readID) {
		return CostLedgerRecord{}, fmt.Errorf("%w: durable ledger path %q changed identity while opening", ErrInvalidCostLedger, canonicalPath)
	}
	raw, err := io.ReadAll(file)
	if err != nil {
		return CostLedgerRecord{}, err
	}
	return DecodeCostLedgerRecord(raw)
}

// resolveDurableCostLedgerPath normalizes path, refuses missing paths and
// final-component symbolic links or non-regular files, and returns the path
// built from the EvalSymlinks-resolved parent directory plus the original leaf
// name. Only the parent is resolved: the leaf stays as written so the no-follow
// open still targets the caller's final component and a leaf symbolic link can
// never be resolved away. Hard-link and handle-identity checks run on the
// opened handle via verifyDurableCostLedgerHandle, and the canonical final
// name is bound from the verified handle, not here.
func resolveDurableCostLedgerPath(path string) (string, error) {
	rawPath := strings.TrimSpace(path)
	if rawPath == "" {
		return "", fmt.Errorf("%w: durable ledger path is required", ErrInvalidCostLedger)
	}
	absPath, err := filepath.Abs(rawPath)
	if err != nil {
		return "", err
	}
	cleanPath := filepath.Clean(absPath)
	// Fail closed before taking the writable scope lock: opening a missing
	// ledger must leave no side-car lock file or initialization marker behind.
	info, err := os.Lstat(cleanPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("%w: durable ledger %s does not exist; a production run requires a pre-existing ledger", ErrInvalidCostLedger, cleanPath)
		}
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("%w: durable ledger path %q must not be a symbolic link", ErrInvalidCostLedger, cleanPath)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%w: durable ledger path %q must be a regular file", ErrInvalidCostLedger, cleanPath)
	}
	parent := filepath.Dir(cleanPath)
	base := filepath.Base(cleanPath)
	realParent, err := filepath.EvalSymlinks(parent)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("%w: durable ledger %s does not exist; a production run requires a pre-existing ledger", ErrInvalidCostLedger, cleanPath)
		}
		return "", fmt.Errorf("%w: durable ledger path %q parent is unresolvable: %w", ErrInvalidCostLedger, cleanPath, err)
	}
	return filepath.Join(realParent, base), nil
}

// precheckDurableCostLedgerPath opens the resolved ledger through the
// no-follow helper, verifies the opened handle (regular file, single hard
// link) and binds the canonical final name from that handle before closing
// it. It runs before the scope lock is acquired, so a refused ledger never
// leaves a .lock or .init file behind, and the canonical name (Windows
// GetFinalPathNameByHandle; the resolved path unchanged on Unix) is the one
// every later path and lock side-car derives from.
func precheckDurableCostLedgerPath(resolvedPath string) (string, error) {
	file, err := openDurableCostLedgerFile(resolvedPath)
	if err != nil {
		return "", fmt.Errorf("%w: open durable ledger %q: %w", ErrInvalidCostLedger, resolvedPath, err)
	}
	if err := verifyDurableCostLedgerHandle(file, resolvedPath); err != nil {
		_ = file.Close()
		return "", err
	}
	canonicalPath, err := durableCostLedgerCanonicalPath(file, resolvedPath)
	if err != nil {
		_ = file.Close()
		return "", err
	}
	if err := file.Close(); err != nil {
		return "", fmt.Errorf("%w: close durable ledger %q: %w", ErrInvalidCostLedger, resolvedPath, err)
	}
	return canonicalPath, nil
}

// verifyDurableCostLedgerHandle validates the object behind an already-opened
// no-follow handle before any byte is read: it must be a regular file that
// reports exactly one hard link. Both facts are read from the handle itself,
// so a path-based re-open can never follow a final-component alias or see a
// different object's type or link state. The stable handle identity is
// captured separately via durableCostLedgerHandleIdentity and compared between
// the precheck handle and the reading handle by the callers.
func verifyDurableCostLedgerHandle(file *os.File, resolvedPath string) error {
	fileInfo, err := file.Stat()
	if err != nil {
		return fmt.Errorf("%w: stat durable ledger %q: %w", ErrInvalidCostLedger, resolvedPath, err)
	}
	if !fileInfo.Mode().IsRegular() {
		return fmt.Errorf("%w: durable ledger path %q must be a regular file", ErrInvalidCostLedger, resolvedPath)
	}
	links, err := durableCostLedgerHandleLinkCount(file)
	if err != nil {
		return fmt.Errorf("%w: durable ledger path %q link count is unavailable: %w", ErrInvalidCostLedger, resolvedPath, err)
	}
	if links == 0 {
		return fmt.Errorf("%w: durable ledger path %q reports zero hard links; refusing an aliased ledger", ErrInvalidCostLedger, resolvedPath)
	}
	if links > 1 {
		return fmt.Errorf("%w: durable ledger path %q has %d hard links; refusing an aliased ledger", ErrInvalidCostLedger, resolvedPath, links)
	}
	return nil
}

// openExistingLocked loads an already-existing canonical ledger under the
// scope lock. This path is exists-only on purpose: it never re-enters
// bootstrap's create branch, so a ledger that vanishes between the pre-check
// and the lock acquisition can never receive an init marker, a recreated file
// or a re-issued initial allocation.
//
// The in-lock first read goes through ReadDurableCostLedgerAt, which re-checks
// the path's final component, verifies the opened precheck handle (regular
// file, no-follow, single hard link), captures its stable handle identity and
// then verifies the actual reading handle (same type and link gate) and
// compares its identity with the precheck identity before decoding, so an
// object whose type, link count or identity changed between the pre-check and
// the lock acquisition cannot bypass the gate.
func (ledger *DurableCostLedger) openExistingLocked() error {
	record, err := ReadDurableCostLedgerAt(ledger.path)
	if err != nil {
		if errors.Is(err, ErrInvalidCostLedger) {
			return err
		}
		return fmt.Errorf("%w: durable ledger %q is unreadable: %w", ErrInvalidCostLedger, ledger.path, err)
	}
	if err := ledger.verifyIdentityLocked(record); err != nil {
		return err
	}
	loaded, err := LoadCostLedger(record)
	if err != nil {
		if errors.Is(err, ErrInvalidCostLedger) {
			return err
		}
		return fmt.Errorf("%w: durable ledger %q is invalid: %w", ErrInvalidCostLedger, ledger.path, err)
	}
	ledger.confirmed = copyCostEntries(record.Ledger.Entries)
	ledger.confirmedModel = loaded
	return nil
}

// durableLedgerIdentityFromRecord builds the immutable ledger identity from
// the decoded record body, exactly like replayCostLedger does for an on-disk
// snapshot.
func durableLedgerIdentityFromRecord(record CostLedgerRecord) (CostLedgerConfig, error) {
	body := record.Ledger
	createdAt, err := time.Parse(timestampLayout, body.CreatedAt)
	if err != nil {
		return CostLedgerConfig{}, fmt.Errorf("%w: invalid createdAt", ErrInvalidCostLedger)
	}
	identity := CostLedgerConfig{
		LedgerID:       body.LedgerID,
		CreatedAt:      createdAt,
		ScopeKind:      body.ScopeKind,
		ScopeHash:      body.ScopeHash,
		Currency:       body.Currency,
		PricingMode:    body.PricingMode,
		PricingVersion: body.PricingVersion,
	}
	if err := validateCostLedgerConfig(identity); err != nil {
		return CostLedgerConfig{}, err
	}
	return identity, nil
}
