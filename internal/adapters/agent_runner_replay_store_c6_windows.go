//go:build windows

package adapters

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"syscall"
	"time"
	"unsafe"

	"github.com/larsonzh/prfrail/internal/evidence"
)

// This file is the Windows C6 prebuilt-slot implementation (CONTRACTS.md §7
// 「C6 判定路径」, ADR-013). A slot is a fixed container:
//
//	offset 0..8   magic "PRSLOT1\0"
//	offset 8..16  payloadLen, uint64 little endian
//	offset 16..   payload: one canonical JSONL record, byte for byte the record
//	              the existing no-replace publication writes
//
// The directory entry is created once, before the first dispatch, and is never
// rebuilt, replaced or appended to afterwards. Publication writes the payload,
// flushes it, then commits the slot header (payloadLen 0 -> len) and flushes the
// header, so visibility is bounded by the header commit and not by the directory
// entry: "payload written, header not committed" is frozen as absent for a
// reader.
//
// Nothing here decides when a slot is used: this file only provides the
// primitives. The shared R/C and L/T intent publication wrappers and readers
// reach them through the hooks below, and the c6slot activation file is the only
// place that flips replayStoreSlotEnabled, so every other build keeps the
// ordinary record path.
//
// The slot creation chain lives in
// agent_runner_replay_store_c6_windows_create.go (windows && c6slot) so the
// default Windows build carries no unreferenced creation code.

const (
	// replaySlotHeaderSize is the fixed header size: 8 byte magic + uint64le.
	replaySlotHeaderSize = 16

	// Publication stages of one slot, in execution order. They are the crash
	// points a durability experiment stops at, and they are reported through the
	// existing replayStorePublishStage seam so a rig sees one token stream per
	// mechanism step.
	replaySlotStageCreated       = "slot-created"
	replaySlotStageWritten       = "slot-written"
	replaySlotStageDataSynced    = "slot-data-synced"
	replaySlotStageHeaderWritten = "slot-header-written"
	replaySlotStageHeaderSynced  = "slot-header-synced"
	replaySlotStageUnlocked      = "slot-unlocked"

	replaySlotGenericRead         = 0x80000000
	replaySlotGenericWrite        = 0x40000000
	replaySlotShareRead           = 0x00000001
	replaySlotShareWrite          = 0x00000002
	replaySlotOpenExisting        = 3
	replaySlotFileAttributeNormal = 0x00000080
	// replaySlotFileReadAttributes is FILE_READ_ATTRIBUTES, an access right
	// (not a file attribute) used only by the attribute-only probe handle of
	// F-6 fix5: it can classify a leaf's attributes without granting payload
	// or header I/O.
	replaySlotFileReadAttributes        = 0x00000080
	replaySlotFileAttributeDirectory    = 0x00000010
	replaySlotFileAttributeDevice       = 0x00000040
	replaySlotFileAttributeReparsePoint = 0x00000400
	replaySlotFlagOpenReparsePoint      = 0x00200000
	replaySlotFlagBackupSemantics       = 0x02000000
	replaySlotLockExclusive             = 0x00000002
	replaySlotLockFailImmediately       = 0x00000001
)

const (
	// replaySlotLockWaitLimit bounds the wait for a slot lock. A lock held past
	// the limit is reported as a convergence failure instead of blocking the run
	// forever: the caller's bounded-retry contract, not an unbounded kernel wait.
	replaySlotLockWaitLimit = 5 * time.Second
	// replaySlotLockPollInterval is the retry cadence of the non-blocking
	// LockFileEx probe inside that limit.
	replaySlotLockPollInterval = time.Millisecond
)

// replaySlotReadWaitLimit bounds how long a slot reader retries a read that
// failed with ERROR_LOCK_VIOLATION while a writer holds the exclusive slot
// lock. It defaults to replaySlotLockWaitLimit; private tests shorten it through
// this seam. Exhausting the limit is convergence/uncertain, never corruption.
var replaySlotReadWaitLimit = replaySlotLockWaitLimit

var (
	replaySlotMagic = [8]byte{'P', 'R', 'S', 'L', 'O', 'T', '1', 0x00}

	replaySlotErrorLockViolation = syscall.Errno(33)

	replaySlotKernel32         = syscall.NewLazyDLL("kernel32.dll")
	replaySlotProcLockFileEx   = replaySlotKernel32.NewProc("LockFileEx")
	replaySlotProcUnlockFileEx = replaySlotKernel32.NewProc("UnlockFileEx")
)

// The slot primitives are named from here rather than from the activation file
// so that every Windows build references them and no symbol depends on the
// c6slot build for being used. The build capability bit is replayStoreSlotEnabled,
// declared in the shared layer (agent_runner_replay_store.go) because the shared
// R/C wrapper and readers consult it, and only the c6slot activation file sets it
// to true. Carrying the primitives is not enough on its own: the store also has to
// have completed its own prebuild (store.slotsActive) before the slot path is
// taken for it (CONTRACTS.md §7 「A2 激活语义」).
func init() {
	// The primitives are named here, in a file every Windows build compiles, so
	// the shared R/C and L/T intent wrappers and readers can reach them without
	// a build-tag fork. They stay inert until the c6slot activation file flips
	// replayStoreSlotEnabled and a store completes its prebuild.
	replayStoreSlotPublishHook = writeReplaySlotNoReplace
	replayStoreSlotReadRequestHook = loadRequestRecordSlot
	replayStoreSlotReadCompletionHook = loadCompletionRecordSlot
	replayStoreSlotReadLaunchHook = loadLaunchIntentSlot
	replayStoreSlotReadTerminalHook = loadTerminalIntentSlot
}

// Private seams of the C6 slot pipeline. They are nil in production, and while
// nil each step runs the mechanism the platform proves with. A seam replaces one
// mechanism token at a time so a falsification rig can build a degraded arm
// (skip a flush, skip the header commit) without editing the product path.
//
// Seam contract: they fire while the caller holds the slot lock and, for store
// methods, the store lock. They may not carry decisions and may not call back
// into the store.
//
// slotCreateFn lives in agent_runner_replay_store_c6_windows_create.go (windows && c6slot).
var (
	slotFlushFn       func(file *os.File) error
	slotHeaderWriteFn func(file *os.File, payloadLen uint64) error
	// slotBeforePayloadWriteFn is a private test seam (F-1 fix5). It is nil in
	// production and, when non-nil, fires while the writer holds the slot lock,
	// after the slot classified as empty and before the header truncate and
	// payload write. It may not carry decisions and must return before the
	// writer continues.
	slotBeforePayloadWriteFn func(path string)
	// replaySlotReadLockObservedFn is a private test seam (F-1 fix6). It is nil
	// in production and, when non-nil, fires after a slot reader actually
	// observed ERROR_LOCK_VIOLATION on a read, before the retry wait. It reports
	// only, carries no decision and must return before the reader retries.
	replaySlotReadLockObservedFn func(path string)
)

// replaySlotState is the classification a reader derives from the slot header,
// in the frozen order: magic first, then the length class.
type replaySlotState int

const (
	// replaySlotStateEmpty covers both the 16-byte prebuilt slot and the
	// uncommitted intermediate state (payload written, header not committed).
	// Both read as absent; neither is corruption.
	replaySlotStateEmpty replaySlotState = iota
	// replaySlotStatePublished means the committed payloadLen is non-zero and
	// the total length matches it exactly.
	replaySlotStatePublished
)

// writeReplaySlotNoReplace publishes one payload into a prebuilt slot. The slot
// must already exist: this path never creates the directory entry.
//
// The six stages are reported in order - slot-created (the empty slot is
// confirmed under the lock), slot-written, slot-data-synced, slot-header-written,
// slot-header-synced and the unlock. A failure before the header commit leaves
// the slot absent for a reader; a failure after it leaves the slot published
// with the payload it carried, which a reopen converges on as published.
func writeReplaySlotNoReplace(path string, payload []byte) error {
	if len(payload) == 0 {
		// An empty payload would commit payloadLen = 0, which is exactly the
		// "not committed" state: refuse it instead of publishing a slot that can
		// never be read.
		return fmt.Errorf("%w: replay slot payload is empty", ErrInvalidAgentRunnerReplayStore)
	}
	if int64(len(payload)) > replayStoreRecordBound {
		return fmt.Errorf("%w: replay slot payload exceeds the %d byte bound", ErrInvalidAgentRunnerReplayStore, replayStoreRecordBound)
	}
	file, err := openReplaySlot(path, replaySlotGenericRead|replaySlotGenericWrite)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	if err := lockReplaySlot(file); err != nil {
		return err
	}
	unlocked := false
	defer func() {
		if !unlocked {
			unlockReplaySlot(file)
		}
	}()
	state, _, err := classifyReplaySlotFile(file, path)
	if err != nil {
		return err
	}
	if state == replaySlotStatePublished {
		// A committed slot is never rewritten or truncated: the no-replace
		// contract hands the collision to the caller's existing convergence path.
		return fs.ErrExist
	}
	replayStorePublishStage(replaySlotStageCreated, path)
	if slotBeforePayloadWriteFn != nil {
		// Test seam: the writer holds the slot lock and the slot is still the
		// empty header, so a test can hold this exact commit window open.
		slotBeforePayloadWriteFn(path)
	}
	// Reclaim an uncommitted intermediate state inside the lock: truncate to the
	// header so a longer failed payload cannot leave a tail behind a shorter
	// retry, then write the payload at its fixed offset.
	if err := file.Truncate(replaySlotHeaderSize); err != nil {
		return fmt.Errorf("replay slot %s: reclaim: %w", path, err)
	}
	if _, err := file.WriteAt(payload, replaySlotHeaderSize); err != nil {
		return fmt.Errorf("replay slot %s: payload write: %w", path, err)
	}
	replayStorePublishStage(replaySlotStageWritten, path)
	if err := flushSlotFile(file); err != nil {
		// No header on a failed data flush: the slot stays absent.
		return fmt.Errorf("replay slot %s: payload flush: %w", path, err)
	}
	replayStorePublishStage(replaySlotStageDataSynced, path)
	if err := writeSlotHeader(file, uint64(len(payload))); err != nil {
		return fmt.Errorf("replay slot %s: header commit: %w", path, err)
	}
	replayStorePublishStage(replaySlotStageHeaderWritten, path)
	if err := flushSlotFile(file); err != nil {
		// The header is already written, so the slot may be visible as published
		// from here on; a reopen converges on it instead of repairing it.
		return fmt.Errorf("replay slot %s: header flush: %w", path, err)
	}
	replayStorePublishStage(replaySlotStageHeaderSynced, path)
	unlockReplaySlot(file)
	unlocked = true
	replayStorePublishStage(replaySlotStageUnlocked, path)
	return nil
}

// readReplaySlot reads one slot. Absence and the uncommitted intermediate state
// both answer (nil, false, nil); an abnormal length, a bad magic or a payload
// that is not strict JSON is corruption.
func readReplaySlot(path string) ([]byte, bool, error) {
	payload, state, err := inspectReplaySlot(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, nil
		}
		return nil, false, err
	}
	if state != replaySlotStatePublished {
		return nil, false, nil
	}
	return payload, true, nil
}

// loadRequestRecordSlot is the slot form of the request reader: the header is
// classified first (bad magic, an abnormal length or a payload that is not strict
// JSON is corruption), the uncommitted intermediate state reads as absent, and
// only a committed payload is decoded and checked against requestID - the same
// order and the same corruption classification the plain record reader uses.
func loadRequestRecordSlot(path, requestID string) (AgentRunnerRequestRecord, bool, error) {
	payload, found, err := readReplaySlot(path)
	if err != nil || !found {
		return AgentRunnerRequestRecord{}, false, err
	}
	record, err := DecodeAgentRunnerRequestRecord(payload)
	if err != nil {
		return AgentRunnerRequestRecord{}, false, replayStoreCorruption(path, "request record decode failed", err)
	}
	if record.Request.RequestID != requestID {
		return AgentRunnerRequestRecord{}, false, replayStoreCorruption(path, fmt.Sprintf("requestId mismatch on disk (want %s, got %s)", requestID, record.Request.RequestID), nil)
	}
	return record, true, nil
}

// loadCompletionRecordSlot is the completion form of loadRequestRecordSlot:
// identical classification order, identical corruption wording.
func loadCompletionRecordSlot(path, requestID string) (AgentRunnerCompletionRecord, bool, error) {
	payload, found, err := readReplaySlot(path)
	if err != nil || !found {
		return AgentRunnerCompletionRecord{}, false, err
	}
	record, err := DecodeAgentRunnerCompletionRecord(payload)
	if err != nil {
		return AgentRunnerCompletionRecord{}, false, replayStoreCorruption(path, "completion record decode failed", err)
	}
	if record.Completion.RequestID != requestID {
		return AgentRunnerCompletionRecord{}, false, replayStoreCorruption(path, fmt.Sprintf("completion requestId mismatch on disk (want %s, got %s)", requestID, record.Completion.RequestID), nil)
	}
	return record, true, nil
}

// loadLaunchIntentSlot is the launch-intent form of loadRequestRecordSlot:
// identical classification order, identical corruption wording as the plain
// launch receipt loader.
func loadLaunchIntentSlot(path, requestID string) (AgentRunnerLaunchReceiptRecord, bool, error) {
	payload, found, err := readReplaySlot(path)
	if err != nil || !found {
		return AgentRunnerLaunchReceiptRecord{}, false, err
	}
	record, err := DecodeAgentRunnerLaunchReceiptRecord(payload)
	if err != nil {
		return AgentRunnerLaunchReceiptRecord{}, false, replayStoreCorruption(path, "launch receipt decode failed", err)
	}
	if record.Receipt.RequestID != requestID {
		return AgentRunnerLaunchReceiptRecord{}, false, replayStoreCorruption(path, fmt.Sprintf("launch receipt requestId mismatch on disk (want %s, got %s)", requestID, record.Receipt.RequestID), nil)
	}
	return record, true, nil
}

// loadTerminalIntentSlot is the terminal-intent form of loadRequestRecordSlot:
// identical classification order, identical corruption wording as the plain
// terminal intent loader.
func loadTerminalIntentSlot(path, requestID string) (AgentRunnerTerminalIntentRecord, bool, error) {
	payload, found, err := readReplaySlot(path)
	if err != nil || !found {
		return AgentRunnerTerminalIntentRecord{}, false, err
	}
	record, err := DecodeAgentRunnerTerminalIntentRecord(payload)
	if err != nil {
		return AgentRunnerTerminalIntentRecord{}, false, replayStoreCorruption(path, "terminal intent decode failed", err)
	}
	if record.Intent.RequestID != requestID {
		return AgentRunnerTerminalIntentRecord{}, false, replayStoreCorruption(path, fmt.Sprintf("terminal intent requestId mismatch on disk (want %s, got %s)", requestID, record.Intent.RequestID), nil)
	}
	return record, true, nil
}

// inspectReplaySlot is the readReplaySlot form that keeps the missing-file case
// distinguishable from the empty-slot case: a caller that must tell "never
// prebuilt" from "prebuilt but not committed" needs that difference, and the
// classification below is shared by both forms so there is one validation order.
func inspectReplaySlot(path string) ([]byte, replaySlotState, error) {
	// The frozen arbitration protocol gives reader and writer the same handle
	// configuration (GENERIC_READ|GENERIC_WRITE, share read+write); only the
	// writer takes the slot lock, but both ask for the same access so neither can
	// be starved by a holder that shares less than the protocol assumes.
	file, err := openReplaySlot(path, replaySlotGenericRead|replaySlotGenericWrite)
	if err != nil {
		return nil, replaySlotStateEmpty, err
	}
	defer func() { _ = file.Close() }()
	state, payloadLen, err := classifyReplaySlotFile(file, path)
	if err != nil {
		return nil, replaySlotStateEmpty, err
	}
	if state != replaySlotStatePublished {
		return nil, state, nil
	}
	// The payload length comes from the same validated header and total-length
	// observation that classified the slot, never from a second stat: a writer
	// committing in between can otherwise pair a pre-commit size with a
	// post-commit header and report a false length mismatch.
	payload := make([]byte, int(payloadLen))
	if err := readReplaySlotPayload(file, path, payload); err != nil {
		return nil, replaySlotStateEmpty, err
	}
	// Strict decode at the container boundary: the payload must be exactly one
	// strict JSON value (canonicalization refuses duplicate keys, invalid UTF-8
	// and trailing values). The record-level decode and the requestId check stay
	// with the caller that knows which record type the slot holds.
	if _, err := evidence.Canonicalize(payload); err != nil {
		return nil, replaySlotStateEmpty, replayStoreCorruption(path, "slot payload is not strict JSON", err)
	}
	return payload, state, nil
}

// classifyReplaySlotFile applies the frozen validation order to one open slot:
// the header is read first, magic is checked before any length class, and the
// payload length bound is checked before the total-length arithmetic. The
// returned payload length is the one committed by the same validated header, so
// the caller reads a fixed-length payload instead of deriving a length from a
// second stat.
//
// A read that fails with ERROR_LOCK_VIOLATION while a writer holds the exclusive
// slot lock is retried within replaySlotReadWaitLimit; exhausting that limit is
// convergence/uncertain, never corruption. A stable bad slot still classifies
// as corruption in the unchanged order and wording.
func classifyReplaySlotFile(file *os.File, path string) (replaySlotState, uint64, error) {
	if file == nil {
		return replaySlotStateEmpty, 0, replayStoreCorruption(path, "slot file is nil", nil)
	}
	header := make([]byte, replaySlotHeaderSize)
	n, err := readReplaySlotAt(file, path, header, 0)
	if err != nil {
		if errors.Is(err, ErrAgentRunnerReplayStoreConvergence) {
			return replaySlotStateEmpty, 0, err
		}
		return replaySlotStateEmpty, 0, replayStoreCorruption(path, "slot header read failed", err)
	}
	if n < replaySlotHeaderSize {
		info, statErr := file.Stat()
		if statErr != nil {
			return replaySlotStateEmpty, 0, replayStoreCorruption(path, "slot stat failed", statErr)
		}
		return replaySlotStateEmpty, 0, replayStoreCorruption(path, fmt.Sprintf("slot is shorter than its %d-byte header (%d bytes)", replaySlotHeaderSize, info.Size()), nil)
	}
	if !bytes.Equal(header[:len(replaySlotMagic)], replaySlotMagic[:]) {
		return replaySlotStateEmpty, 0, replayStoreCorruption(path, "slot magic mismatch", nil)
	}
	payloadLen := binary.LittleEndian.Uint64(header[len(replaySlotMagic):])
	switch {
	case payloadLen == 0:
		// 16 bytes is the prebuilt empty slot; more than 16 is a payload written
		// without a header commit. Both are absent, and neither is corruption.
		return replaySlotStateEmpty, 0, nil
	case payloadLen > uint64(replayStoreRecordBound):
		return replaySlotStateEmpty, 0, replayStoreCorruption(path, fmt.Sprintf("slot payload length %d exceeds the %d byte bound", payloadLen, replayStoreRecordBound), nil)
	}
	// One total-length observation taken after the header: the total must equal
	// the header's committed payload length. A writer commits the header last and
	// never rewrites a committed slot, so a header read after the commit is
	// paired with a total that already includes its payload.
	info, err := file.Stat()
	if err != nil {
		return replaySlotStateEmpty, 0, replayStoreCorruption(path, "slot stat failed", err)
	}
	total := info.Size()
	if total != int64(replaySlotHeaderSize)+int64(payloadLen) {
		return replaySlotStateEmpty, 0, replayStoreCorruption(path, fmt.Sprintf("slot length %d does not match its committed payload length %d", total, payloadLen), nil)
	}
	return replaySlotStatePublished, payloadLen, nil
}

// readReplaySlotAt reads len(buffer) bytes at offset, retrying a transient
// ERROR_LOCK_VIOLATION while a writer holds the exclusive slot lock within
// replaySlotReadWaitLimit. A short read is reported through n with a nil error;
// exhausting the limit returns an error wrapping
// ErrAgentRunnerReplayStoreConvergence.
func readReplaySlotAt(file *os.File, path string, buffer []byte, offset int64) (int, error) {
	deadline := time.Now().Add(replaySlotReadWaitLimit)
	for {
		n, err := file.ReadAt(buffer, offset)
		if err == nil || errors.Is(err, io.EOF) {
			return n, nil
		}
		if errors.Is(err, replaySlotErrorLockViolation) {
			if replaySlotReadLockObservedFn != nil {
				// Test seam (F-1 fix6): reports that this read really hit the
				// slot lock, before the retry wait. Production leaves it nil.
				replaySlotReadLockObservedFn(path)
			}
			if !time.Now().Before(deadline) {
				return 0, fmt.Errorf("%w: replay slot %s read was blocked by the slot lock for %s", ErrAgentRunnerReplayStoreConvergence, path, replaySlotReadWaitLimit)
			}
			time.Sleep(replaySlotLockPollInterval)
			continue
		}
		return n, err
	}
}

// readReplaySlotPayload reads the committed payload at the fixed header offset.
// The header and total length already matched, so a short read or any other
// read failure is corruption; a lock held past replaySlotReadWaitLimit is
// convergence, never corruption. The payload is read with the length committed
// by the validated header, never from a second stat.
func readReplaySlotPayload(file *os.File, path string, payload []byte) error {
	n, err := readReplaySlotAt(file, path, payload, replaySlotHeaderSize)
	if err != nil {
		if errors.Is(err, ErrAgentRunnerReplayStoreConvergence) {
			return err
		}
		return replayStoreCorruption(path, "slot payload read failed", err)
	}
	if n != len(payload) {
		return replayStoreCorruption(path, "slot payload read failed", io.ErrUnexpectedEOF)
	}
	return nil
}

// openReplaySlot opens a slot with the access and sharing the arbitration
// protocol fixes: readers and writers both take read and write access, and both
// share read and write so the lock, not the share mode, arbitrates.
//
// F-6 fix5: the handle handed to the caller is opened with ordinary access
// semantics - FILE_ATTRIBUTE_NORMAL | FILE_FLAG_OPEN_REPARSE_POINT and never
// FILE_FLAG_BACKUP_SEMANTICS. FILE_FLAG_BACKUP_SEMANTICS would let a token that
// holds backup/restore privileges open a regular slot the DACL denies, so it is
// confined to a separate attribute-only probe handle that is never used for
// payload or header I/O and never returned to the caller.
//
// The leaf is still opened as itself (FILE_FLAG_OPEN_REPARSE_POINT) and the
// actual handle's attributes are verified before it is returned: a reparse
// point, a directory and any other non-regular object are refused as an unsafe
// path, so a slot name can never redirect a read or a write to another file. If
// the actual open fails, the probe classifies the leaf so a directory or
// reparse point still reports the unsafe path error; otherwise the actual
// *os.PathError is returned unchanged, keeping fs.ErrNotExist and access-denied
// recognizable.
func openReplaySlot(path string, access uint32) (*os.File, error) {
	pointer, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	handle, openErr := syscall.CreateFile(
		pointer,
		access,
		replaySlotShareRead|replaySlotShareWrite,
		nil,
		replaySlotOpenExisting,
		replaySlotFileAttributeNormal|replaySlotFlagOpenReparsePoint,
		0,
	)
	if openErr != nil {
		pathErr := &os.PathError{Op: "open", Path: path, Err: openErr}
		if unsafeErr := probeReplaySlotLeafUnsafe(pointer, path); unsafeErr != nil {
			return nil, unsafeErr
		}
		return nil, pathErr
	}
	if err := verifyReplaySlotHandle(handle, path); err != nil {
		_ = syscall.CloseHandle(handle)
		return nil, err
	}
	return os.NewFile(uintptr(handle), path), nil
}

// probeReplaySlotLeafUnsafe is the attribute-only probe of F-6 fix5. It opens
// the leaf as itself with FILE_READ_ATTRIBUTES and FILE_FLAG_BACKUP_SEMANTICS so
// a directory or reparse point is reachable for classification, reads the
// attributes and closes the handle without touching payload or header bytes. It
// returns nil when the probe cannot open or the leaf is an ordinary file, so the
// caller keeps the actual open error.
func probeReplaySlotLeafUnsafe(pointer *uint16, path string) error {
	probe, err := syscall.CreateFile(
		pointer,
		replaySlotFileReadAttributes,
		replaySlotShareRead|replaySlotShareWrite,
		nil,
		replaySlotOpenExisting,
		replaySlotFileAttributeNormal|replaySlotFlagOpenReparsePoint|replaySlotFlagBackupSemantics,
		0,
	)
	if err != nil {
		return nil
	}
	defer func() { _ = syscall.CloseHandle(probe) }()
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(probe, &info); err != nil {
		return nil
	}
	return replaySlotLeafUnsafe(path, info.FileAttributes)
}

// verifyReplaySlotHandle classifies the actual I/O handle before it is handed
// out: an unavailable attribute read, a reparse point, a directory or a device
// refuses the handle as an unsafe path.
func verifyReplaySlotHandle(handle syscall.Handle, path string) error {
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(handle, &info); err != nil {
		return fmt.Errorf("%w: replay slot %s attributes unavailable: %v", ErrAgentRunnerReplayRootUnsafePath, path, err)
	}
	return replaySlotLeafUnsafe(path, info.FileAttributes)
}

// replaySlotLeafUnsafe maps file attributes to the unsafe-path refusal in the
// unchanged order and wording: reparse point first, then non-regular objects.
func replaySlotLeafUnsafe(path string, attributes uint32) error {
	if attributes&replaySlotFileAttributeReparsePoint != 0 {
		return fmt.Errorf("%w: replay slot %s is a reparse point (attributes 0x%08x)", ErrAgentRunnerReplayRootUnsafePath, path, attributes)
	}
	if attributes&(replaySlotFileAttributeDirectory|replaySlotFileAttributeDevice) != 0 {
		return fmt.Errorf("%w: replay slot %s is not a regular file (attributes 0x%08x)", ErrAgentRunnerReplayRootUnsafePath, path, attributes)
	}
	return nil
}

// lockReplaySlot takes the exclusive slot lock whose range covers the whole
// file, waiting at most replaySlotLockWaitLimit. The wait is bounded because the
// protocol requires an uncertain outcome instead of an unbounded block.
func lockReplaySlot(file *os.File) error {
	deadline := time.Now().Add(replaySlotLockWaitLimit)
	for {
		locked, err := tryLockReplaySlot(file)
		if err != nil {
			return err
		}
		if locked {
			return nil
		}
		if !time.Now().Before(deadline) {
			return fmt.Errorf("%w: replay slot lock was not acquired within %s", ErrAgentRunnerReplayStoreConvergence, replaySlotLockWaitLimit)
		}
		time.Sleep(replaySlotLockPollInterval)
	}
}

// tryLockReplaySlot is the non-blocking LockFileEx probe. A held lock reports
// (false, nil): that is contention, not a failure.
func tryLockReplaySlot(file *os.File) (bool, error) {
	if file == nil {
		return false, os.ErrInvalid
	}
	overlapped := new(syscall.Overlapped)
	locked, _, callErr := replaySlotProcLockFileEx.Call(
		file.Fd(),
		replaySlotLockExclusive|replaySlotLockFailImmediately,
		0,
		0xffffffff,
		0xffffffff,
		uintptr(unsafe.Pointer(overlapped)),
	)
	if locked == 0 {
		if errors.Is(callErr, replaySlotErrorLockViolation) {
			return false, nil
		}
		return false, callErr
	}
	return true, nil
}

// unlockReplaySlot releases the same exact range that was locked. Closing the
// handle releases it as well, so this is the explicit form the protocol names.
func unlockReplaySlot(file *os.File) {
	if file == nil {
		return
	}
	overlapped := new(syscall.Overlapped)
	_, _, _ = replaySlotProcUnlockFileEx.Call(file.Fd(), 0, 0xffffffff, 0xffffffff, uintptr(unsafe.Pointer(overlapped)))
}

// replaySlotHeader builds the fixed header: magic followed by the little-endian
// payload length.
func replaySlotHeader(payloadLen uint64) [replaySlotHeaderSize]byte {
	var header [replaySlotHeaderSize]byte
	copy(header[:], replaySlotMagic[:])
	binary.LittleEndian.PutUint64(header[len(replaySlotMagic):], payloadLen)
	return header
}

func flushSlotFile(file *os.File) error {
	if slotFlushFn != nil {
		return slotFlushFn(file)
	}
	return syscall.FlushFileBuffers(syscall.Handle(file.Fd()))
}

func writeSlotHeader(file *os.File, payloadLen uint64) error {
	if slotHeaderWriteFn != nil {
		return slotHeaderWriteFn(file, payloadLen)
	}
	header := replaySlotHeader(payloadLen)
	_, err := file.WriteAt(header[len(replaySlotMagic):], int64(len(replaySlotMagic)))
	return err
}
