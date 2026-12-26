//go:build windows && c6slot

package adapters

// Tests for the P138 L/T intent slot wiring (CONTRACTS.md §7 「C6 判定路径」,
// ADR-013). P138 extends the prebuilt-slot container from the R/C records to
// the launch-intent (L) and terminal-intent (T) records: the prebuild derives
// four slots per requestId in fixed order R, C, L, T, and the L/T publication
// and read points dispatch through the same three-condition activation rule as
// R/C. Identity and closure records stay on the ordinary record path. Like the
// other C6 tests this file is compiled only for windows && c6slot, so the
// unactivated build never sees it.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// c6LTSlotPaths returns the four slots one requestId owns, in the fixed
// canonical prebuild order: request (R), completion (C), launch-intent (L) and
// terminal-intent (T). c6SlotPaths stays the two-slot helper for the tests
// whose subject is still exactly the R/C pair.
func c6LTSlotPaths(t *testing.T, store *AgentRunnerReplayStore, requestID string) []string {
	t.Helper()
	request, err := store.requestPath(requestID)
	if err != nil {
		t.Fatalf("request path for %s: %v", requestID, err)
	}
	completion, err := store.completionPath(requestID)
	if err != nil {
		t.Fatalf("completion path for %s: %v", requestID, err)
	}
	launch, err := store.launchReceiptPath(requestID)
	if err != nil {
		t.Fatalf("launch receipt path for %s: %v", requestID, err)
	}
	terminal, err := store.terminalIntentPath(requestID)
	if err != nil {
		t.Fatalf("terminal intent path for %s: %v", requestID, err)
	}
	return []string{request, completion, launch, terminal}
}

// c6LTProvenStore builds a prebuilt, activated store and lifts the launch and
// terminal durability claims through the store-instance test seam only (memory,
// never persisted). R/C are proven by the activation and both intent gates are
// proven by the P139 evidence entries; launch-identity and terminal-closure
// have no evidence entry, so this helper lifts those two new fields as well to
// preserve the pre-split "every class publishable" test semantics (P141 compat
// layer C1). The 16-byte slot files stay untouched, so a test can publish L/T
// payloads through the production publication points while every durability
// gate remains fail-closed in production builds.
func c6LTProvenStore(t *testing.T, requestIDs ...string) *AgentRunnerReplayStore {
	t.Helper()
	store := c6PrebuiltStore(t, requestIDs...)
	store.launchPublicationDurability = PublishDurabilityProven
	store.launchIdentityPublicationDurability = PublishDurabilityProven
	store.terminalPublicationDurability = PublishDurabilityProven
	store.terminalClosurePublicationDurability = PublishDurabilityProven
	return store
}

// c6LTSeedRequest records one request on an activated store and returns the
// persisted record so the caller can build L/T records bound to it.
func c6LTSeedRequest(t *testing.T, store *AgentRunnerReplayStore, requestID string) AgentRunnerRequestRecord {
	t.Helper()
	record := replayStoreRequestRecord(t, requestID)
	decision, err := store.RecordRequest(record)
	if err != nil || decision != AgentRunnerReplayDecisionFirstDispatch {
		t.Fatalf("seed request %s: decision=%s err=%v, want first-dispatch", requestID, decision, err)
	}
	return record
}

// c6RequireLTCorruption asserts that both the launch-intent and the
// terminal-intent read through the store fail closed as corruption carrying the
// same classification detail.
func c6RequireLTCorruption(t *testing.T, store *AgentRunnerReplayStore, requestID, wantDetail string) {
	t.Helper()
	if _, found, err := store.LaunchReceipt(requestID); found || !errors.Is(err, ErrAgentRunnerReplayStoreCorruption) {
		t.Fatalf("launch receipt read: found=%t err=%v, want corruption", found, err)
	} else if wantDetail != "" && !strings.Contains(err.Error(), wantDetail) {
		t.Fatalf("launch receipt corruption %q must contain %q", err.Error(), wantDetail)
	}
	if _, found, err := store.TerminalIntent(requestID); found || !errors.Is(err, ErrAgentRunnerReplayStoreCorruption) {
		t.Fatalf("terminal intent read: found=%t err=%v, want corruption", found, err)
	} else if wantDetail != "" && !strings.Contains(err.Error(), wantDetail) {
		t.Fatalf("terminal intent corruption %q must contain %q", err.Error(), wantDetail)
	}
}

// TestC6LTSlotPublishShapeMatchesPlainRecord pins the published shape: one
// activated L/T publication writes the 16-byte slot header followed by a
// payload byte-for-byte identical to the ordinary record path writes.
func TestC6LTSlotPublishShapeMatchesPlainRecord(t *testing.T) {
	requestID := "request-one"
	request := replayStoreRequestRecord(t, requestID)
	receipt := launchReceiptRecordFor(t, request)
	intent := terminalIntentRecordFor(t, request, "completion-one")

	// Control arm: never prebuilt, ordinary record path.
	control := c6Store(t)
	if decision, err := control.RecordRequest(request); err != nil || decision != AgentRunnerReplayDecisionFirstDispatch {
		t.Fatalf("control RecordRequest: decision=%s err=%v, want first-dispatch", decision, err)
	}
	if decision, err := control.RecordLaunchReceipt(receipt); err != nil || decision != AgentRunnerLaunchDecisionFirstLaunch {
		t.Fatalf("control RecordLaunchReceipt: decision=%s err=%v, want first-launch", decision, err)
	}
	if decision, err := control.RecordTerminalIntent(intent); err != nil || decision != AgentRunnerTerminalIntentDecisionFirst {
		t.Fatalf("control RecordTerminalIntent: decision=%s err=%v, want first-intent", decision, err)
	}

	// Call arm: prebuilt and activated, so L/T publish into the slot container.
	call := c6LTProvenStore(t, requestID)
	if decision, err := call.RecordRequest(request); err != nil || decision != AgentRunnerReplayDecisionFirstDispatch {
		t.Fatalf("activated RecordRequest: decision=%s err=%v, want first-dispatch", decision, err)
	}
	if decision, err := call.RecordLaunchReceipt(receipt); err != nil || decision != AgentRunnerLaunchDecisionFirstLaunch {
		t.Fatalf("activated RecordLaunchReceipt: decision=%s err=%v, want first-launch", decision, err)
	}
	if decision, err := call.RecordTerminalIntent(intent); err != nil || decision != AgentRunnerTerminalIntentDecisionFirst {
		t.Fatalf("activated RecordTerminalIntent: decision=%s err=%v, want first-intent", decision, err)
	}

	arms := []struct {
		name      string
		storePath func(*AgentRunnerReplayStore) (string, error)
	}{
		{name: "launch-intent", storePath: func(store *AgentRunnerReplayStore) (string, error) { return store.launchReceiptPath(requestID) }},
		{name: "terminal-intent", storePath: func(store *AgentRunnerReplayStore) (string, error) { return store.terminalIntentPath(requestID) }},
	}
	for _, arm := range arms {
		controlPath, err := arm.storePath(control)
		if err != nil {
			t.Fatalf("%s control path: %v", arm.name, err)
		}
		callPath, err := arm.storePath(call)
		if err != nil {
			t.Fatalf("%s call path: %v", arm.name, err)
		}
		controlPayload := c6PlainRecord(t, controlPath)
		callPayload := c6SlotPayload(t, callPath)
		c6RequireArmPayloadsAgree(t, arm.name, controlPayload, callPayload)
		if controlPayload == nil || callPayload == nil {
			t.Fatalf("%s: both arms must hold a published record", arm.name)
		}
		raw := c6ReadFile(t, callPath)
		if want := replaySlotHeaderSize + len(controlPayload); len(raw) != want {
			t.Fatalf("%s slot total length = %d, want %d", arm.name, len(raw), want)
		}
		if !bytes.Equal(raw[:len(replaySlotMagic)], replaySlotMagic[:]) {
			t.Fatalf("%s slot magic = %q, want %q", arm.name, raw[:len(replaySlotMagic)], replaySlotMagic[:])
		}
		if got := binary.LittleEndian.Uint64(raw[len(replaySlotMagic):replaySlotHeaderSize]); got != uint64(len(controlPayload)) {
			t.Fatalf("%s slot payloadLen = %d, want %d", arm.name, got, len(controlPayload))
		}
		if !bytes.Equal(raw[replaySlotHeaderSize:], controlPayload) {
			t.Fatalf("%s slot payload bytes differ from the ordinary record bytes", arm.name)
		}
	}
}

// TestC6LTEmptySlotReadsAbsentNotCorruption pins the empty prebuilt L/T slots:
// payloadLen 0 reads as absent and is never corruption.
func TestC6LTEmptySlotReadsAbsentNotCorruption(t *testing.T) {
	store := c6PrebuiltStore(t, "request-one")
	paths := c6LTSlotPaths(t, store, "request-one")
	for _, path := range paths[2:] {
		raw := c6ReadFile(t, path)
		if len(raw) != replaySlotHeaderSize {
			t.Fatalf("prebuilt L/T slot %s size = %d, want %d", path, len(raw), replaySlotHeaderSize)
		}
		if payload, found, err := readReplaySlot(path); err != nil || found || payload != nil {
			t.Fatalf("empty L/T slot %s must read absent: found=%t payload=%q err=%v", path, found, payload, err)
		}
	}
	receipt, found, err := store.LaunchReceipt("request-one")
	if err != nil || found || receipt.RecordHash != "" {
		t.Fatalf("LaunchReceipt on an empty slot = found=%t hash=%q err=%v, want absent", found, receipt.RecordHash, err)
	}
	intent, found, err := store.TerminalIntent("request-one")
	if err != nil || found || intent.RecordHash != "" {
		t.Fatalf("TerminalIntent on an empty slot = found=%t hash=%q err=%v, want absent", found, intent.RecordHash, err)
	}
}

// TestC6LTCommittedSlotRejectsSecondWrite pins the no-replace contract for the
// L/T slots: the same payload replays without a write, a conflicting payload is
// refused, and the slot primitive refuses a second publication with fs.ErrExist;
// the committed bytes never change.
func TestC6LTCommittedSlotRejectsSecondWrite(t *testing.T) {
	store := c6LTProvenStore(t, "request-one")
	request := c6LTSeedRequest(t, store, "request-one")

	receipt := launchReceiptRecordFor(t, request)
	if decision, err := store.RecordLaunchReceipt(receipt); err != nil || decision != AgentRunnerLaunchDecisionFirstLaunch {
		t.Fatalf("first launch receipt publication: decision=%s err=%v", decision, err)
	}
	launchPath, err := store.launchReceiptPath("request-one")
	if err != nil {
		t.Fatalf("launch receipt path: %v", err)
	}
	launchBefore := c6ReadFile(t, launchPath)
	if decision, err := store.RecordLaunchReceipt(receipt); err != nil || decision != AgentRunnerLaunchDecisionAlreadyLaunched {
		t.Fatalf("replayed launch receipt: decision=%s err=%v, want already-launched", decision, err)
	}
	if after := c6ReadFile(t, launchPath); !bytes.Equal(launchBefore, after) {
		t.Fatal("a replayed launch receipt must not write the committed slot")
	}
	foreignBody := receipt.Receipt
	foreignBody.ReconfirmedAt = "2026-09-11T08:06:00Z"
	foreign, err := NewAgentRunnerLaunchReceiptRecord(foreignBody)
	if err != nil {
		t.Fatalf("build conflicting launch receipt: %v", err)
	}
	if _, err := store.RecordLaunchReceipt(foreign); !errors.Is(err, ErrAgentRunnerLaunchReceiptConflict) {
		t.Fatalf("conflicting launch receipt error = %v, want launch receipt conflict", err)
	}
	if after := c6ReadFile(t, launchPath); !bytes.Equal(launchBefore, after) {
		t.Fatal("a conflicting launch receipt must not rewrite the committed slot")
	}
	if err := writeReplaySlotNoReplace(launchPath, c6Payload(t, receipt)); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("second launch slot publication error = %v, want fs.ErrExist", err)
	}
	if after := c6ReadFile(t, launchPath); !bytes.Equal(launchBefore, after) {
		t.Fatal("a refused second launch slot publication must leave the slot unchanged")
	}

	intent := terminalIntentRecordFor(t, request, "completion-one")
	if decision, err := store.RecordTerminalIntent(intent); err != nil || decision != AgentRunnerTerminalIntentDecisionFirst {
		t.Fatalf("first terminal intent publication: decision=%s err=%v", decision, err)
	}
	terminalPath, err := store.terminalIntentPath("request-one")
	if err != nil {
		t.Fatalf("terminal intent path: %v", err)
	}
	terminalBefore := c6ReadFile(t, terminalPath)
	if decision, err := store.RecordTerminalIntent(intent); err != nil || decision != AgentRunnerTerminalIntentDecisionPresent {
		t.Fatalf("replayed terminal intent: decision=%s err=%v, want intent-present", decision, err)
	}
	if after := c6ReadFile(t, terminalPath); !bytes.Equal(terminalBefore, after) {
		t.Fatal("a replayed terminal intent must not write the committed slot")
	}
	conflictingIntent := terminalIntentRecordFor(t, request, "completion-two")
	if _, err := store.RecordTerminalIntent(conflictingIntent); !errors.Is(err, ErrAgentRunnerTerminalIntentConflict) {
		t.Fatalf("conflicting terminal intent error = %v, want terminal intent conflict", err)
	}
	if after := c6ReadFile(t, terminalPath); !bytes.Equal(terminalBefore, after) {
		t.Fatal("a conflicting terminal intent must not rewrite the committed slot")
	}
	if err := writeReplaySlotNoReplace(terminalPath, c6Payload(t, intent)); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("second terminal slot publication error = %v, want fs.ErrExist", err)
	}
	if after := c6ReadFile(t, terminalPath); !bytes.Equal(terminalBefore, after) {
		t.Fatal("a refused second terminal slot publication must leave the slot unchanged")
	}
}

// TestC6LTPrebuildIncludesLTSlots pins that the prebuild allocates all four
// slots per requestId (R, C, L, T) as 16-byte empty headers and that a reopen
// verifies without rewriting them.
func TestC6LTPrebuildIncludesLTSlots(t *testing.T) {
	store := c6Store(t)
	ids := []string{"request-one", "request-two"}
	if err := store.PrebuildReplaySlots(ids); err != nil {
		t.Fatalf("prebuild: %v", err)
	}
	first := make(map[string][]byte, len(ids)*4)
	firstInfo := make(map[string]os.FileInfo, len(ids)*4)
	for _, requestID := range ids {
		paths := c6LTSlotPaths(t, store, requestID)
		if len(paths) != 4 {
			t.Fatalf("slot path count for %s = %d, want 4", requestID, len(paths))
		}
		for _, path := range paths {
			raw := c6ReadFile(t, path)
			if len(raw) != replaySlotHeaderSize {
				t.Fatalf("prebuilt slot %s size = %d, want %d", path, len(raw), replaySlotHeaderSize)
			}
			if !bytes.Equal(raw[:len(replaySlotMagic)], replaySlotMagic[:]) {
				t.Fatalf("prebuilt slot %s magic = %q, want %q", path, raw[:len(replaySlotMagic)], replaySlotMagic[:])
			}
			if got := binary.LittleEndian.Uint64(raw[len(replaySlotMagic):replaySlotHeaderSize]); got != 0 {
				t.Fatalf("prebuilt slot %s payloadLen = %d, want 0", path, got)
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatalf("stat prebuilt slot %s: %v", path, err)
			}
			first[path] = raw
			firstInfo[path] = info
		}
	}
	if len(first) != len(ids)*4 {
		t.Fatalf("prebuilt slot count = %d, want %d", len(first), len(ids)*4)
	}
	setRecordPath := filepath.Join(store.root, agentRunnerReplayPrebuildSetFileName)
	firstSet := c6ReadFile(t, setRecordPath)

	// The reopen branch verifies existing slots and must not create or replace
	// any of them: any creation attempt fails the reopen immediately.
	originalCreate := slotCreateFn
	createCalls := 0
	slotCreateFn = func(string, string) (*os.File, error) {
		createCalls++
		return nil, errors.New("reopen must not create slots")
	}
	t.Cleanup(func() { slotCreateFn = originalCreate })
	reopenErr := store.PrebuildReplaySlots(ids)
	slotCreateFn = originalCreate
	if reopenErr != nil {
		t.Fatalf("reopen prebuild: %v", reopenErr)
	}
	if createCalls != 0 {
		t.Fatalf("reopen prebuild called slot creation %d times, want 0", createCalls)
	}
	if after := c6ReadFile(t, setRecordPath); !bytes.Equal(firstSet, after) {
		t.Fatal("the reopen branch must not rewrite the prebuild set record")
	}
	for path, before := range first {
		if after := c6ReadFile(t, path); !bytes.Equal(before, after) {
			t.Fatalf("the reopen branch must not rewrite the prebuilt slot %s", path)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat reopened slot %s: %v", path, err)
		}
		if !os.SameFile(firstInfo[path], info) {
			t.Fatalf("the reopen branch must not replace the prebuilt slot object %s", path)
		}
	}
}

// TestC6LTReopenMissingLTSlotIsCorruption pins that a declared prebuilt L/T
// slot missing on reopen is corruption and never silently recreated.
func TestC6LTReopenMissingLTSlotIsCorruption(t *testing.T) {
	for _, tc := range []struct {
		name  string
		index int
	}{
		{name: "launch-intent", index: 2},
		{name: "terminal-intent", index: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := c6PrebuiltStore(t, "request-one", "request-two")
			reopened, err := newAgentRunnerReplayStoreAt(store.root)
			if err != nil {
				t.Fatalf("reopen store: %v", err)
			}
			paths := c6LTSlotPaths(t, reopened, "request-two")
			target := paths[tc.index]
			if err := os.Remove(target); err != nil {
				t.Fatalf("remove %s: %v", target, err)
			}
			err = reopened.PrebuildReplaySlots([]string{"request-one", "request-two"})
			if !errors.Is(err, ErrAgentRunnerReplayStoreCorruption) {
				t.Fatalf("missing declared %s slot error = %v, want corruption", tc.name, err)
			}
			if !strings.Contains(err.Error(), "declared prebuilt slot is missing") {
				t.Fatalf("missing declared %s slot must be reported as such: %v", tc.name, err)
			}
			if reopened.slotsActive {
				t.Fatal("a refused reopen must leave the store on the ordinary record path")
			}
		})
	}
}

// TestC6LTSlotCreateFailureIsFailClosed pins that a failed L/T slot creation
// fails the whole prebuild: no set record is published, the store stays
// unactivated and every durability claim stays unproven.
func TestC6LTSlotCreateFailureIsFailClosed(t *testing.T) {
	ids := []string{"request-one", "request-two"}
	arms := []struct {
		name    string
		pattern string
	}{
		{name: "launch-intent", pattern: "intent.request-two.jsonl"},
		{name: "terminal-intent", pattern: "terminal-intent.request-two.jsonl"},
	}
	for _, arm := range arms {
		t.Run(arm.name, func(t *testing.T) {
			store, err := newAgentRunnerReplayStoreAt(t.TempDir())
			if err != nil {
				t.Fatalf("construct replay store: %v", err)
			}
			original := slotCreateFn
			slotCreateFn = func(directory, pattern string) (*os.File, error) {
				if strings.HasPrefix(pattern, arm.pattern) {
					return nil, errors.New("injected slot creation failure")
				}
				return os.CreateTemp(directory, pattern)
			}
			t.Cleanup(func() { slotCreateFn = original })

			if err := store.PrebuildReplaySlots(ids); err == nil {
				t.Fatal("a prebuild with a failing L/T slot must fail the whole run")
			}
			if store.slotsActive {
				t.Fatal("a failed prebuild must leave the store on the ordinary record path")
			}
			if got := store.PublicationDurability(); got != PublishDurabilityUnproven {
				t.Fatalf("request-completion durability after failed prebuild = %s, want unproven", got)
			}
			if got := store.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
				t.Fatalf("launch durability after failed prebuild = %s, want unproven", got)
			}
			if got := store.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
				t.Fatalf("terminal durability after failed prebuild = %s, want unproven", got)
			}
			if got := store.LaunchIntentPublicationDurability(); got != PublishDurabilityUnproven {
				t.Fatalf("launch-intent durability after failed prebuild = %s, want unproven", got)
			}
			if got := store.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
				t.Fatalf("launch-identity durability after failed prebuild = %s, want unproven", got)
			}
			if got := store.TerminalIntentPublicationDurability(); got != PublishDurabilityUnproven {
				t.Fatalf("terminal-intent durability after failed prebuild = %s, want unproven", got)
			}
			if got := store.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
				t.Fatalf("terminal-closure durability after failed prebuild = %s, want unproven", got)
			}
			if _, statErr := os.Stat(filepath.Join(store.root, agentRunnerReplayPrebuildSetFileName)); !errors.Is(statErr, fs.ErrNotExist) {
				t.Fatalf("a failed prebuild must publish no set record, stat err = %v", statErr)
			}
		})
	}
}

// TestC6LTSlotValidationOrder pins the frozen validation order and the
// corruption classification for the L/T slot readers: magic, short file,
// length mismatch, payload bound, strict JSON, record-level decode and
// requestId mismatch; empty and uncommitted intermediate states read as absent.
func TestC6LTSlotValidationOrder(t *testing.T) {
	t.Run("bad magic is corruption", func(t *testing.T) {
		store := c6PrebuiltStore(t, "request-one")
		paths := c6LTSlotPaths(t, store, "request-one")
		raw := c6RawSlotBytes([]byte("BROKEN!!"), 5, []byte("abc"))
		c6WriteFile(t, paths[2], raw)
		c6WriteFile(t, paths[3], raw)
		c6RequireLTCorruption(t, store, "request-one", "slot magic mismatch")
	})
	t.Run("short file is corruption", func(t *testing.T) {
		store := c6PrebuiltStore(t, "request-one")
		paths := c6LTSlotPaths(t, store, "request-one")
		raw := []byte("PRSLOT1\x00")
		c6WriteFile(t, paths[2], raw)
		c6WriteFile(t, paths[3], raw)
		c6RequireLTCorruption(t, store, "request-one", "shorter than its")
	})
	t.Run("length mismatch is corruption", func(t *testing.T) {
		store := c6PrebuiltStore(t, "request-one")
		paths := c6LTSlotPaths(t, store, "request-one")
		raw := c6RawSlotBytes(replaySlotMagic[:], 8, []byte("abc"))
		c6WriteFile(t, paths[2], raw)
		c6WriteFile(t, paths[3], raw)
		c6RequireLTCorruption(t, store, "request-one", "does not match")
	})
	t.Run("payload bound exceeded is corruption", func(t *testing.T) {
		store := c6PrebuiltStore(t, "request-one")
		paths := c6LTSlotPaths(t, store, "request-one")
		raw := c6RawSlotBytes(replaySlotMagic[:], uint64(replayStoreRecordBound)+1, nil)
		c6WriteFile(t, paths[2], raw)
		c6WriteFile(t, paths[3], raw)
		c6RequireLTCorruption(t, store, "request-one", "exceeds the")
	})
	t.Run("non strict JSON is corruption", func(t *testing.T) {
		store := c6PrebuiltStore(t, "request-one")
		paths := c6LTSlotPaths(t, store, "request-one")
		payload := []byte("this is not json")
		raw := c6RawSlotBytes(replaySlotMagic[:], uint64(len(payload)), payload)
		c6WriteFile(t, paths[2], raw)
		c6WriteFile(t, paths[3], raw)
		c6RequireLTCorruption(t, store, "request-one", "slot payload is not strict JSON")
	})
	t.Run("wrong record type is decode failure", func(t *testing.T) {
		store := c6PrebuiltStore(t, "request-one")
		paths := c6LTSlotPaths(t, store, "request-one")
		wrongPayload := c6Payload(t, replayStoreRequestRecord(t, "request-one"))
		raw := c6RawSlotBytes(replaySlotMagic[:], uint64(len(wrongPayload)), wrongPayload)
		c6WriteFile(t, paths[2], raw)
		c6WriteFile(t, paths[3], raw)
		if _, found, err := store.LaunchReceipt("request-one"); found || !errors.Is(err, ErrAgentRunnerReplayStoreCorruption) || !strings.Contains(err.Error(), "launch receipt decode failed") {
			t.Fatalf("wrong-type launch slot read = found=%t err=%v, want launch receipt decode failure", found, err)
		}
		if _, found, err := store.TerminalIntent("request-one"); found || !errors.Is(err, ErrAgentRunnerReplayStoreCorruption) || !strings.Contains(err.Error(), "terminal intent decode failed") {
			t.Fatalf("wrong-type terminal slot read = found=%t err=%v, want terminal intent decode failure", found, err)
		}
	})
	t.Run("requestId mismatch is corruption", func(t *testing.T) {
		store := c6PrebuiltStore(t, "request-one", "request-two")
		request := replayStoreRequestRecord(t, "request-one")
		receipt := launchReceiptRecordFor(t, request)
		intent := terminalIntentRecordFor(t, request, "completion-one")
		pathTwo := c6LTSlotPaths(t, store, "request-two")
		launchPayload := c6Payload(t, receipt)
		terminalPayload := c6Payload(t, intent)
		c6WriteFile(t, pathTwo[2], c6RawSlotBytes(replaySlotMagic[:], uint64(len(launchPayload)), launchPayload))
		c6WriteFile(t, pathTwo[3], c6RawSlotBytes(replaySlotMagic[:], uint64(len(terminalPayload)), terminalPayload))

		// The same payloads are valid under the requestId that owns them: the
		// corruption below is the mismatch, not the record content.
		if _, found, err := loadLaunchIntentSlot(pathTwo[2], "request-one"); err != nil || !found {
			t.Fatalf("control launch slot read under its owning requestId: found=%t err=%v", found, err)
		}
		if _, found, err := loadTerminalIntentSlot(pathTwo[3], "request-one"); err != nil || !found {
			t.Fatalf("control terminal slot read under its owning requestId: found=%t err=%v", found, err)
		}
		if _, found, err := store.LaunchReceipt("request-two"); found || !errors.Is(err, ErrAgentRunnerReplayStoreCorruption) || !strings.Contains(err.Error(), "launch receipt requestId mismatch on disk") {
			t.Fatalf("mismatched launch slot read = found=%t err=%v, want launch receipt requestId mismatch", found, err)
		}
		if _, found, err := store.TerminalIntent("request-two"); found || !errors.Is(err, ErrAgentRunnerReplayStoreCorruption) || !strings.Contains(err.Error(), "terminal intent requestId mismatch on disk") {
			t.Fatalf("mismatched terminal slot read = found=%t err=%v, want terminal intent requestId mismatch", found, err)
		}
	})
	t.Run("empty and uncommitted slots read absent", func(t *testing.T) {
		store := c6PrebuiltStore(t, "request-one")
		paths := c6LTSlotPaths(t, store, "request-one")
		if receipt, found, err := store.LaunchReceipt("request-one"); err != nil || found || receipt.RecordHash != "" {
			t.Fatalf("empty launch slot = found=%t hash=%q err=%v, want absent", found, receipt.RecordHash, err)
		}
		if intent, found, err := store.TerminalIntent("request-one"); err != nil || found || intent.RecordHash != "" {
			t.Fatalf("empty terminal slot = found=%t hash=%q err=%v, want absent", found, intent.RecordHash, err)
		}
		uncommitted := c6RawSlotBytes(replaySlotMagic[:], 0, []byte("0123456789"))
		c6WriteFile(t, paths[2], uncommitted)
		c6WriteFile(t, paths[3], uncommitted)
		if receipt, found, err := store.LaunchReceipt("request-one"); err != nil || found || receipt.RecordHash != "" {
			t.Fatalf("uncommitted launch slot = found=%t hash=%q err=%v, want absent", found, receipt.RecordHash, err)
		}
		if intent, found, err := store.TerminalIntent("request-one"); err != nil || found || intent.RecordHash != "" {
			t.Fatalf("uncommitted terminal slot = found=%t hash=%q err=%v, want absent", found, intent.RecordHash, err)
		}
	})
}

// TestP141C6LTIntentGatesProvenIdentityClosureRefuse is the P141 re-pin of the
// former TestC6LTUnprovenGateRejectsBeforeAnyWrite. Under c6slot activation the
// P139 evidence entries prove the two intent record classes (launch-intent and
// terminal-intent), so RecordLaunchReceipt and RecordTerminalIntent publish
// into their prebuilt slots; launch-identity and terminal-closure have no
// evidence entry and still refuse with their exact refusal wording and zero
// writes.
func TestP141C6LTIntentGatesProvenIdentityClosureRefuse(t *testing.T) {
	if got := PublicationDurabilityFor("windows", "", RecordClassLaunchIntent); got != PublishDurabilityProven {
		t.Fatalf("PublicationDurabilityFor(windows, \"\", launch-intent) = %s, want proven", got)
	}
	if got := PublicationDurabilityFor("windows", "", RecordClassTerminalIntent); got != PublishDurabilityProven {
		t.Fatalf("PublicationDurabilityFor(windows, \"\", terminal-intent) = %s, want proven", got)
	}
	if got := PublicationDurabilityFor("windows", "", RecordClassLaunchIdentity); got != PublishDurabilityUnproven {
		t.Fatalf("PublicationDurabilityFor(windows, \"\", launch-identity) = %s, want unproven", got)
	}
	if got := PublicationDurabilityFor("windows", "", RecordClassTerminalClosure); got != PublishDurabilityUnproven {
		t.Fatalf("PublicationDurabilityFor(windows, \"\", terminal-closure) = %s, want unproven", got)
	}

	store := c6PrebuiltStore(t, "request-one")
	if got := store.LaunchIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("store launch-intent durability = %s, want proven after prebuild", got)
	}
	if got := store.TerminalIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("store terminal-intent durability = %s, want proven after prebuild", got)
	}
	if got := store.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("store launch-identity durability = %s, want unproven", got)
	}
	if got := store.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("store terminal-closure durability = %s, want unproven", got)
	}
	request := c6LTSeedRequest(t, store, "request-one")
	paths := c6LTSlotPaths(t, store, "request-one")

	receipt := launchReceiptRecordFor(t, request)
	if decision, err := store.RecordLaunchReceipt(receipt); err != nil || decision != AgentRunnerLaunchDecisionFirstLaunch {
		t.Fatalf("RecordLaunchReceipt = decision=%q err=%v, want first-launch", decision, err)
	}
	if payload := c6LTReadCommittedSlot(t, paths[2]); len(payload) == 0 {
		t.Fatal("launch-intent slot must hold a committed payload")
	}
	intent := terminalIntentRecordFor(t, request, "completion-one")
	if decision, err := store.RecordTerminalIntent(intent); err != nil || decision != AgentRunnerTerminalIntentDecisionFirst {
		t.Fatalf("RecordTerminalIntent = decision=%q err=%v, want first-intent", decision, err)
	}
	if payload := c6LTReadCommittedSlot(t, paths[3]); len(payload) == 0 {
		t.Fatal("terminal-intent slot must hold a committed payload")
	}

	identityPath, err := store.launchIdentityPath(receipt.Receipt.LaunchID)
	if err != nil {
		t.Fatal(err)
	}
	identity := launchIdentityRecordFor(t, receipt)
	if replay, err := store.RecordLaunchIdentity(identity); replay || !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("RecordLaunchIdentity = replay=%t err=%v, want durability unproven", replay, err)
	} else if want := "AgentRunner replay store publication durability unproven: process identity publication"; err.Error() != want {
		t.Fatalf("identity refusal error = %q, want exact %q", err.Error(), want)
	}
	if _, statErr := os.Stat(identityPath); !errors.Is(statErr, fs.ErrNotExist) {
		t.Fatalf("a refused identity publication must not create an identity file, stat error = %v", statErr)
	}

	closurePath, err := store.terminalClosurePath("request-one")
	if err != nil {
		t.Fatal(err)
	}
	closure := terminalClosureRecordFor(t, intent)
	if replay, err := store.RecordTerminalClosure(closure); replay || !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("RecordTerminalClosure = replay=%t err=%v, want durability unproven", replay, err)
	} else if want := "AgentRunner replay store publication durability unproven: terminal closure publication"; err.Error() != want {
		t.Fatalf("closure refusal error = %q, want exact %q", err.Error(), want)
	}
	if _, statErr := os.Stat(closurePath); !errors.Is(statErr, fs.ErrNotExist) {
		t.Fatalf("a refused closure publication must not create a closure file, stat error = %v", statErr)
	}
}

// TestC6LTMixedStorageSameDirectoryIsolation pins F-7: launches/ and terminals/
// hold the ordinary identity/closure files next to the intent slots, and the
// typed path prefixes isolate the two storage forms in both directions.
func TestC6LTMixedStorageSameDirectoryIsolation(t *testing.T) {
	store := c6LTProvenStore(t, "request-one")
	request := c6LTSeedRequest(t, store, "request-one")
	receipt := launchReceiptRecordFor(t, request)
	if decision, err := store.RecordLaunchReceipt(receipt); err != nil || decision != AgentRunnerLaunchDecisionFirstLaunch {
		t.Fatalf("RecordLaunchReceipt: decision=%s err=%v", decision, err)
	}
	intent := terminalIntentRecordFor(t, request, "completion-one")
	if decision, err := store.RecordTerminalIntent(intent); err != nil || decision != AgentRunnerTerminalIntentDecisionFirst {
		t.Fatalf("RecordTerminalIntent: decision=%s err=%v", decision, err)
	}
	identity := launchIdentityRecordFor(t, receipt)
	if replayed, err := store.RecordLaunchIdentity(identity); err != nil || replayed {
		t.Fatalf("RecordLaunchIdentity = replayed=%t err=%v, want a fresh identity", replayed, err)
	}
	closure := terminalClosureRecordFor(t, intent)
	if replayed, err := store.RecordTerminalClosure(closure); err != nil || replayed {
		t.Fatalf("RecordTerminalClosure = replayed=%t err=%v, want a fresh closure", replayed, err)
	}

	launchReceiptPath, err := store.launchReceiptPath("request-one")
	if err != nil {
		t.Fatalf("launch receipt path: %v", err)
	}
	launchIdentityPath, err := store.launchIdentityPath(receipt.Receipt.LaunchID)
	if err != nil {
		t.Fatalf("launch identity path: %v", err)
	}
	terminalIntentPath, err := store.terminalIntentPath("request-one")
	if err != nil {
		t.Fatalf("terminal intent path: %v", err)
	}
	terminalClosurePath, err := store.terminalClosurePath("request-one")
	if err != nil {
		t.Fatalf("terminal closure path: %v", err)
	}

	// The intent paths carry slot containers; the identity/closure paths carry
	// the ordinary JSONL records.
	if raw := c6ReadFile(t, launchReceiptPath); !bytes.Equal(raw[:len(replaySlotMagic)], replaySlotMagic[:]) {
		t.Fatalf("launch intent path does not hold a slot container: %q", raw[:min(len(raw), len(replaySlotMagic))])
	}
	if raw := c6ReadFile(t, terminalIntentPath); !bytes.Equal(raw[:len(replaySlotMagic)], replaySlotMagic[:]) {
		t.Fatalf("terminal intent path does not hold a slot container: %q", raw[:min(len(raw), len(replaySlotMagic))])
	}
	if raw := c6ReadFile(t, launchIdentityPath); !bytes.Equal(raw, c6Payload(t, identity)) {
		t.Fatalf("launch identity path must hold the ordinary JSONL payload, got %q", raw)
	}
	if raw := c6ReadFile(t, terminalClosurePath); !bytes.Equal(raw, c6Payload(t, closure)) {
		t.Fatalf("terminal closure path must hold the ordinary JSONL payload, got %q", raw)
	}

	// Positive reads through the store dispatch: each reader reaches its own
	// storage form in the shared directory.
	gotIdentity, found, err := store.LaunchIdentity(receipt.Receipt.LaunchID)
	if err != nil || !found || gotIdentity.RecordHash != identity.RecordHash {
		t.Fatalf("LaunchIdentity = found=%t hash=%q err=%v, want %s", found, gotIdentity.RecordHash, err, identity.RecordHash)
	}
	gotReceipt, found, err := store.LaunchReceipt("request-one")
	if err != nil || !found || gotReceipt.RecordHash != receipt.RecordHash {
		t.Fatalf("LaunchReceipt = found=%t hash=%q err=%v, want %s", found, gotReceipt.RecordHash, err, receipt.RecordHash)
	}
	gotClosure, found, err := store.TerminalClosure("request-one")
	if err != nil || !found || gotClosure.RecordHash != closure.RecordHash {
		t.Fatalf("TerminalClosure = found=%t hash=%q err=%v, want %s", found, gotClosure.RecordHash, err, closure.RecordHash)
	}
	gotIntent, found, err := store.TerminalIntent("request-one")
	if err != nil || !found || gotIntent.RecordHash != intent.RecordHash {
		t.Fatalf("TerminalIntent = found=%t hash=%q err=%v, want %s", found, gotIntent.RecordHash, err, intent.RecordHash)
	}

	// Negative launch arm: slot bytes written over the identity path are
	// corruption to the ordinary identity reader, while the intent slot stays
	// readable.
	c6WriteFile(t, launchIdentityPath, c6RawSlotBytes(replaySlotMagic[:], 0, nil))
	if got, found, err := store.LaunchIdentity(receipt.Receipt.LaunchID); found || !errors.Is(err, ErrAgentRunnerReplayStoreCorruption) {
		t.Fatalf("LaunchIdentity against slot bytes = found=%t err=%v, want corruption", found, err)
	} else if got.RecordHash != "" {
		t.Fatalf("corrupt LaunchIdentity must return the zero record, got hash %q", got.RecordHash)
	}
	if got, found, err := store.LaunchReceipt("request-one"); err != nil || !found || got.RecordHash != receipt.RecordHash {
		t.Fatalf("LaunchReceipt must stay isolated from the identity path: found=%t hash=%q err=%v", found, got.RecordHash, err)
	}
	// Negative launch arm: ordinary JSONL written over the intent slot path is
	// corruption to the slot reader.
	c6WriteFile(t, launchReceiptPath, c6Payload(t, receipt))
	if _, found, err := store.LaunchReceipt("request-one"); found || !errors.Is(err, ErrAgentRunnerReplayStoreCorruption) {
		t.Fatalf("LaunchReceipt against plain JSONL = found=%t err=%v, want corruption", found, err)
	}

	// Negative terminal arm: same two directions with closure and intent.
	c6WriteFile(t, terminalClosurePath, c6RawSlotBytes(replaySlotMagic[:], 0, nil))
	if got, found, err := store.TerminalClosure("request-one"); found || !errors.Is(err, ErrAgentRunnerReplayStoreCorruption) {
		t.Fatalf("TerminalClosure against slot bytes = found=%t err=%v, want corruption", found, err)
	} else if got.RecordHash != "" {
		t.Fatalf("corrupt TerminalClosure must return the zero record, got hash %q", got.RecordHash)
	}
	if got, found, err := store.TerminalIntent("request-one"); err != nil || !found || got.RecordHash != intent.RecordHash {
		t.Fatalf("TerminalIntent must stay isolated from the closure path: found=%t hash=%q err=%v", found, got.RecordHash, err)
	}
	c6WriteFile(t, terminalIntentPath, c6Payload(t, intent))
	if _, found, err := store.TerminalIntent("request-one"); found || !errors.Is(err, ErrAgentRunnerReplayStoreCorruption) {
		t.Fatalf("TerminalIntent against plain JSONL = found=%t err=%v, want corruption", found, err)
	}
}

// TestC6LTSlotReopenRecoveryReadsSlotRecords is the end-to-end slot write and
// recovery arm: L/T intents published into the slot container on an activated
// store are recovered through the slot readers of a reopened store, and the
// existing-record replay resolves without any write. After a verified reopen the
// covered intent gates (launch-intent and terminal-intent) are proven again,
// while launch-identity and terminal-closure stay unproven, so the legacy L/T
// aggregates remain unproven under their strict AND.
func TestC6LTSlotReopenRecoveryReadsSlotRecords(t *testing.T) {
	ids := []string{"request-one", "request-two"}
	store := c6LTProvenStore(t, ids...)
	request := c6LTSeedRequest(t, store, "request-one")
	receipt := launchReceiptRecordFor(t, request)
	if decision, err := store.RecordLaunchReceipt(receipt); err != nil || decision != AgentRunnerLaunchDecisionFirstLaunch {
		t.Fatalf("RecordLaunchReceipt: decision=%s err=%v", decision, err)
	}
	intent := terminalIntentRecordFor(t, request, "completion-one")
	if decision, err := store.RecordTerminalIntent(intent); err != nil || decision != AgentRunnerTerminalIntentDecisionFirst {
		t.Fatalf("RecordTerminalIntent: decision=%s err=%v", decision, err)
	}

	reopened, err := newAgentRunnerReplayStoreAt(store.root)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	if err := reopened.PrebuildReplaySlots(ids); err != nil {
		t.Fatalf("reopen prebuild verification: %v", err)
	}
	if !reopened.slotsActive {
		t.Fatal("a verified reopen must activate the slot path for the reopened store")
	}
	// P141: a verified reopen lifts the two intent gates because they have C6
	// evidence entries, while launch-identity and terminal-closure have none and
	// stay unproven. The legacy aggregates therefore stay unproven too: they are
	// the strict AND of intent and identity/closure respectively.
	if got := reopened.LaunchIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("reopened launch-intent durability = %s, want proven", got)
	}
	if got := reopened.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("reopened launch-identity durability = %s, want unproven", got)
	}
	if got := reopened.TerminalIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("reopened terminal-intent durability = %s, want proven", got)
	}
	if got := reopened.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("reopened terminal-closure durability = %s, want unproven", got)
	}
	if got := reopened.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("reopened launch aggregate durability = %s, want unproven (identity unproven under strict AND)", got)
	}
	if got := reopened.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("reopened terminal aggregate durability = %s, want unproven (closure unproven under strict AND)", got)
	}

	gotReceipt, found, err := reopened.LaunchReceipt("request-one")
	if err != nil || !found || gotReceipt.RecordHash != receipt.RecordHash {
		t.Fatalf("reopened LaunchReceipt = found=%t hash=%q err=%v, want %s", found, gotReceipt.RecordHash, err, receipt.RecordHash)
	}
	gotIntent, found, err := reopened.TerminalIntent("request-one")
	if err != nil || !found || gotIntent.RecordHash != intent.RecordHash {
		t.Fatalf("reopened TerminalIntent = found=%t hash=%q err=%v, want %s", found, gotIntent.RecordHash, err, intent.RecordHash)
	}
	if got, found, err := reopened.LaunchReceipt("request-two"); err != nil || found || got.RecordHash != "" {
		t.Fatalf("empty L slot for request-two must read absent: found=%t hash=%q err=%v", found, got.RecordHash, err)
	}
	if got, found, err := reopened.TerminalIntent("request-two"); err != nil || found || got.RecordHash != "" {
		t.Fatalf("empty T slot for request-two must read absent: found=%t hash=%q err=%v", found, got.RecordHash, err)
	}

	// Existing-record replay converges on the slot record without a write. The
	// reopened intent gates are proven; identity/closure and the legacy aggregates
	// stay unproven, and this existing-record replay path resolves before and
	// independently of the durability gates.
	paths := c6LTSlotPaths(t, reopened, "request-one")
	launchBefore := c6ReadFile(t, paths[2])
	terminalBefore := c6ReadFile(t, paths[3])
	if decision, err := reopened.RecordLaunchReceipt(receipt); err != nil || decision != AgentRunnerLaunchDecisionAlreadyLaunched {
		t.Fatalf("reopened RecordLaunchReceipt replay = decision=%s err=%v, want already-launched", decision, err)
	}
	if decision, err := reopened.RecordTerminalIntent(intent); err != nil || decision != AgentRunnerTerminalIntentDecisionPresent {
		t.Fatalf("reopened RecordTerminalIntent replay = decision=%s err=%v, want intent-present", decision, err)
	}
	if after := c6ReadFile(t, paths[2]); !bytes.Equal(launchBefore, after) {
		t.Fatal("a replayed launch intent must not write the slot")
	}
	if after := c6ReadFile(t, paths[3]); !bytes.Equal(terminalBefore, after) {
		t.Fatal("a replayed terminal intent must not write the slot")
	}
}

// c6LockSlotForReadTest opens a second handle on a slot and takes the exclusive
// slot lock, returning the release function. The lock is released explicitly by
// the caller and again (idempotently) by test cleanup.
func c6LockSlotForReadTest(t *testing.T, path string) (*os.File, func()) {
	t.Helper()
	locker, err := openReplaySlot(path, replaySlotGenericRead|replaySlotGenericWrite)
	if err != nil {
		t.Fatalf("open second slot handle: %v", err)
	}
	if err := lockReplaySlot(locker); err != nil {
		_ = locker.Close()
		t.Fatalf("lock slot with second handle: %v", err)
	}
	var once sync.Once
	release := func() {
		once.Do(func() {
			unlockReplaySlot(locker)
			_ = locker.Close()
		})
	}
	t.Cleanup(release)
	return locker, release
}

// TestC6LTSlotReadRetriesTransientWriterLock pins F-1: a reader blocked by
// another handle's exclusive slot lock retries within the bounded limit and
// returns the committed record instead of classifying the contention as
// corruption. Both L and T slots are covered.
func TestC6LTSlotReadRetriesTransientWriterLock(t *testing.T) {
	for _, arm := range []string{"launch-intent", "terminal-intent"} {
		t.Run(arm, func(t *testing.T) {
			store := c6LTProvenStore(t, "request-one")
			request := c6LTSeedRequest(t, store, "request-one")
			receipt := launchReceiptRecordFor(t, request)
			intent := terminalIntentRecordFor(t, request, "completion-one")

			var (
				path     string
				wantHash string
			)
			switch arm {
			case "launch-intent":
				if decision, err := store.RecordLaunchReceipt(receipt); err != nil || decision != AgentRunnerLaunchDecisionFirstLaunch {
					t.Fatalf("seed launch receipt: decision=%s err=%v", decision, err)
				}
				p, err := store.launchReceiptPath("request-one")
				if err != nil {
					t.Fatalf("launch receipt path: %v", err)
				}
				path, wantHash = p, receipt.RecordHash
			case "terminal-intent":
				if decision, err := store.RecordTerminalIntent(intent); err != nil || decision != AgentRunnerTerminalIntentDecisionFirst {
					t.Fatalf("seed terminal intent: decision=%s err=%v", decision, err)
				}
				p, err := store.terminalIntentPath("request-one")
				if err != nil {
					t.Fatalf("terminal intent path: %v", err)
				}
				path, wantHash = p, intent.RecordHash
			default:
				t.Fatalf("unknown arm %q", arm)
			}

			_, release := c6LockSlotForReadTest(t, path)
			lockedAt := time.Now()
			type outcome struct {
				found bool
				hash  string
				err   error
			}
			done := make(chan outcome, 1)
			go func() {
				var (
					found bool
					hash  string
					err   error
				)
				if arm == "launch-intent" {
					record, f, e := store.LaunchReceipt("request-one")
					found, hash, err = f, record.RecordHash, e
				} else {
					record, f, e := store.TerminalIntent("request-one")
					found, hash, err = f, record.RecordHash, e
				}
				done <- outcome{found: found, hash: hash, err: err}
			}()

			select {
			case result := <-done:
				t.Fatalf("slot read returned after %s while the exclusive slot lock was held: found=%t err=%v", time.Since(lockedAt), result.found, result.err)
			case <-time.After(30 * time.Millisecond):
			}
			release()

			select {
			case result := <-done:
				if result.err != nil {
					t.Fatalf("slot read after lock release failed: %v", result.err)
				}
				if !result.found || result.hash != wantHash {
					t.Fatalf("slot read after lock release = found=%t hash=%q, want %q", result.found, result.hash, wantHash)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("slot read did not complete after the slot lock was released")
			}
		})
	}
}

// c6RunCommitWindowReadRace runs one writer and one reader against a fresh
// prebuilt slot and pauses the writer at its first flush (payload written,
// header uncommitted, exclusive slot lock held). The reader must wait for the
// lock instead of returning corruption, and after the commit it must observe the
// exact committed payload; a later read must also confirm the commit.
func c6RunCommitWindowReadRace(t *testing.T, iteration int, arm, path string, payload []byte) {
	t.Helper()
	originalFlush := slotFlushFn
	firstFlush := true
	entered := make(chan struct{})
	proceed := make(chan struct{})
	var proceedOnce sync.Once
	releaseWriter := func() { proceedOnce.Do(func() { close(proceed) }) }
	slotFlushFn = func(file *os.File) error {
		var err error
		if originalFlush != nil {
			err = originalFlush(file)
		} else {
			err = syscall.FlushFileBuffers(syscall.Handle(file.Fd()))
		}
		if err != nil {
			return err
		}
		if firstFlush {
			firstFlush = false
			close(entered)
			<-proceed
		}
		return nil
	}

	type readOutcome struct {
		payload []byte
		found   bool
		err     error
	}
	writeDone := make(chan error, 1)
	readDone := make(chan readOutcome, 1)
	writeStarted, readStarted := false, false
	writeReaped, readReaped := false, false
	const waitLimit = 5 * time.Second

	// L-1 cleanup ordering: a single deferred cleanup runs on every exit path,
	// including t.Fatalf. It releases the writer at most once, waits for the
	// writer goroutine and then the reader goroutine if they were started and
	// not already reaped, and only THEN restores the global slotFlushFn. A
	// timed-out goroutine may still touch the seam, so on that timeout the test
	// fails and leaves the seam in place instead of racing a live goroutine.
	defer func() {
		releaseWriter()
		if writeStarted && !writeReaped {
			select {
			case <-writeDone:
				writeReaped = true
			case <-time.After(waitLimit):
				t.Errorf("iteration %d %s: writer goroutine did not exit within %s; leaving slotFlushFn in place", iteration, arm, waitLimit)
				return
			}
		}
		if readStarted && !readReaped {
			select {
			case <-readDone:
				readReaped = true
			case <-time.After(waitLimit):
				t.Errorf("iteration %d %s: reader goroutine did not exit within %s; leaving slotFlushFn in place", iteration, arm, waitLimit)
				return
			}
		}
		slotFlushFn = originalFlush
	}()

	writeStarted = true
	go func() { writeDone <- writeReplaySlotNoReplace(path, payload) }()
	select {
	case <-entered:
	case err := <-writeDone:
		writeReaped = true
		t.Fatalf("iteration %d %s: writer returned before the pre-commit window: %v", iteration, arm, err)
	case <-time.After(waitLimit):
		t.Fatalf("iteration %d %s: writer did not reach the pre-commit window", iteration, arm)
	}

	readStarted = true
	go func() {
		payloadRead, found, err := readReplaySlot(path)
		readDone <- readOutcome{payload: payloadRead, found: found, err: err}
	}()

	// While the writer holds the exclusive slot lock, a correct reader waits.
	select {
	case result := <-readDone:
		readReaped = true
		t.Fatalf("iteration %d %s: reader returned while the writer held the slot lock: found=%t err=%v", iteration, arm, result.found, result.err)
	case <-time.After(10 * time.Millisecond):
	}
	releaseWriter()

	select {
	case err := <-writeDone:
		writeReaped = true
		if err != nil {
			t.Fatalf("iteration %d %s: writer failed: %v", iteration, arm, err)
		}
	case <-time.After(waitLimit):
		t.Fatalf("iteration %d %s: writer did not complete after the pre-commit window was released", iteration, arm)
	}
	var result readOutcome
	select {
	case result = <-readDone:
		readReaped = true
	case <-time.After(waitLimit):
		t.Fatalf("iteration %d %s: reader did not complete after the slot commit", iteration, arm)
	}
	if result.err != nil {
		if errors.Is(result.err, ErrAgentRunnerReplayStoreCorruption) {
			t.Fatalf("iteration %d %s: reader reported corruption during the commit window: %v", iteration, arm, result.err)
		}
		t.Fatalf("iteration %d %s: reader failed during the commit window: %v", iteration, arm, result.err)
	}
	if result.found {
		if !bytes.Equal(result.payload, payload) {
			t.Fatalf("iteration %d %s: reader returned a payload other than the committed one", iteration, arm)
		}
		return
	}
	after, foundAfter, errAfter := readReplaySlot(path)
	if errAfter != nil || !foundAfter || !bytes.Equal(after, payload) {
		t.Fatalf("iteration %d %s: post-commit read = found=%t err=%v", iteration, arm, foundAfter, errAfter)
	}
}

// TestC6LTSlotReadNeverReportsCorruptionDuringCommitWindow pins F-1 across the
// commit window: a reader racing a writer through payload write, data flush,
// header commit and unlock observes only a clean absent or committed payload,
// never ErrAgentRunnerReplayStoreCorruption, for both L and T slots.
func TestC6LTSlotReadNeverReportsCorruptionDuringCommitWindow(t *testing.T) {
	const iterations = 25
	ids := make([]string, iterations)
	for index := range ids {
		ids[index] = fmt.Sprintf("request-%02d", index)
	}
	store := c6PrebuiltStore(t, ids...)
	for index, requestID := range ids {
		request := replayStoreRequestRecord(t, requestID)
		receipt := launchReceiptRecordFor(t, request)
		intent := terminalIntentRecordFor(t, request, "completion-"+requestID)
		paths := c6LTSlotPaths(t, store, requestID)
		for _, arm := range []struct {
			name    string
			path    string
			payload []byte
		}{
			{name: "launch-intent", path: paths[2], payload: c6Payload(t, receipt)},
			{name: "terminal-intent", path: paths[3], payload: c6Payload(t, intent)},
		} {
			c6RunCommitWindowReadRace(t, index, arm.name, arm.path, arm.payload)
		}
	}
}

// TestC6LTSlotReadAcrossCommitWindowFromEmptySlot pins F-1 at the narrowest
// point of the commit window: the writer holds the exclusive slot lock but has
// not truncated or grown the slot yet, so the file is still the 16-byte
// prebuilt header when the reader starts. The test does not infer that the
// reader ran from elapsed time: the read seam signals only after the reader's
// header read actually observed ERROR_LOCK_VIOLATION under the writer's lock,
// so a reader scheduled after the commit can no longer slip through. A reader
// that snapshots the size before waiting for the lock would pair that
// pre-commit 16-byte size with the post-commit header and report a false
// length mismatch; a reader without bounded lock retry would report the lock
// violation as corruption. Both L and T slot leaves are covered.
func TestC6LTSlotReadAcrossCommitWindowFromEmptySlot(t *testing.T) {
	const waitLimit = 5 * time.Second
	arms := []struct {
		name    string
		index   int
		payload func(AgentRunnerRequestRecord) []byte
	}{
		{name: "launch-intent", index: 2, payload: func(request AgentRunnerRequestRecord) []byte {
			return c6Payload(t, launchReceiptRecordFor(t, request))
		}},
		{name: "terminal-intent", index: 3, payload: func(request AgentRunnerRequestRecord) []byte {
			return c6Payload(t, terminalIntentRecordFor(t, request, "completion-one"))
		}},
	}
	for _, arm := range arms {
		// Start the next arm only when this arm passed, which means every
		// started goroutine was reaped and both global seams are confirmed
		// nil. A reaping timeout leaves the seams in place, so starting T
		// after a failed L would clear the hooks while a lingering L writer
		// could still read them.
		if !t.Run(arm.name, func(t *testing.T) {
			slotBeforePayloadWriteFn = nil
			replaySlotReadLockObservedFn = nil
			store := c6PrebuiltStore(t, "request-one")
			path := c6LTSlotPaths(t, store, "request-one")[arm.index]
			payload := arm.payload(replayStoreRequestRecord(t, "request-one"))

			if got := len(c6ReadFile(t, path)); got != replaySlotHeaderSize {
				t.Fatalf("prebuilt slot size = %d, want the empty %d-byte header", got, replaySlotHeaderSize)
			}

			type readOutcome struct {
				payload []byte
				found   bool
				err     error
			}

			entered := make(chan struct{})
			release := make(chan struct{})
			lockObserved := make(chan struct{})
			var enteredOnce, releaseOnce, lockObservedOnce sync.Once
			releaseWriter := func() { releaseOnce.Do(func() { close(release) }) }

			slotBeforePayloadWriteFn = func(calledPath string) {
				if calledPath != path {
					return
				}
				enteredOnce.Do(func() { close(entered) })
				<-release
			}
			// The reader reports only after its header read really hit the
			// writer's exclusive lock, before entering the retry wait.
			replaySlotReadLockObservedFn = func(observedPath string) {
				if observedPath != path {
					return
				}
				lockObservedOnce.Do(func() { close(lockObserved) })
			}

			writeDone := make(chan error, 1)
			readDone := make(chan readOutcome, 1)
			writeStarted, readStarted := false, false
			writeReaped, readReaped := false, false

			// Every exit path releases the writer first and reaps the started
			// goroutines with a local timeout. The global seams are restored to
			// nil only after every started goroutine is confirmed exited: a
			// timed-out goroutine may still be touching the seams, so on any
			// timeout the test is failed and the seams are left untouched to
			// avoid a data race with cleanup or a later subtest.
			defer func() {
				releaseWriter()
				if writeStarted && !writeReaped {
					select {
					case <-writeDone:
						writeReaped = true
					case <-time.After(waitLimit):
						t.Errorf("writer goroutine did not exit within %s; leaving hooks in place", waitLimit)
						return
					}
				}
				if readStarted && !readReaped {
					select {
					case <-readDone:
						readReaped = true
					case <-time.After(waitLimit):
						t.Errorf("reader goroutine did not exit within %s; leaving hooks in place", waitLimit)
						return
					}
				}
				slotBeforePayloadWriteFn = nil
				replaySlotReadLockObservedFn = nil
			}()

			writeStarted = true
			go func() { writeDone <- writeReplaySlotNoReplace(path, payload) }()

			select {
			case <-entered:
			case err := <-writeDone:
				writeReaped = true
				t.Fatalf("writer returned before the pre-payload seam: %v", err)
			case <-time.After(waitLimit):
				t.Fatal("writer did not reach the pre-payload seam")
			}
			// The seam fires under the exclusive slot lock and before the
			// truncate/payload write, so the file must still be the empty header.
			info, err := os.Stat(path)
			if err != nil {
				t.Fatalf("stat slot inside the pre-payload window: %v", err)
			}
			if info.Size() != replaySlotHeaderSize {
				t.Fatalf("slot size inside the pre-payload window = %d, want %d", info.Size(), replaySlotHeaderSize)
			}

			readStarted = true
			go func() {
				payloadRead, found, err := readReplaySlot(path)
				readDone <- readOutcome{payload: payloadRead, found: found, err: err}
			}()

			// Wait until the reader has actually attempted the header read and
			// hit ERROR_LOCK_VIOLATION while the writer holds the lock. Only then
			// does the test release the writer.
			select {
			case <-lockObserved:
			case result := <-readDone:
				readReaped = true
				t.Fatalf("reader returned before observing the slot lock: found=%t err=%v", result.found, result.err)
			case <-time.After(waitLimit):
				t.Fatalf("reader did not observe ERROR_LOCK_VIOLATION on the slot header within %s", waitLimit)
			}

			releaseWriter()
			select {
			case err := <-writeDone:
				writeReaped = true
				if err != nil {
					t.Fatalf("writer failed: %v", err)
				}
			case <-time.After(waitLimit):
				t.Fatal("writer did not complete after the pre-payload window was released")
			}
			select {
			case result := <-readDone:
				readReaped = true
				if result.err != nil {
					t.Fatalf("reader failed across the commit window: %v", result.err)
				}
				if !result.found {
					t.Fatal("reader returned absent after the slot was committed")
				}
				if !bytes.Equal(result.payload, payload) {
					t.Fatal("reader returned a payload other than the committed bytes")
				}
			case <-time.After(waitLimit):
				t.Fatal("reader did not complete after the slot commit")
			}
		}) {
			return
		}
	}
}

// TestC6LTSlotReadLockExhaustionIsConvergence pins the bounded read retry limit:
// a lock held past replaySlotReadWaitLimit reports convergence/uncertain and is
// never classified as corruption.
func TestC6LTSlotReadLockExhaustionIsConvergence(t *testing.T) {
	original := replaySlotReadWaitLimit
	replaySlotReadWaitLimit = 40 * time.Millisecond
	t.Cleanup(func() { replaySlotReadWaitLimit = original })

	store := c6PrebuiltStore(t, "request-one")
	path, err := store.launchReceiptPath("request-one")
	if err != nil {
		t.Fatalf("launch receipt path: %v", err)
	}
	_, release := c6LockSlotForReadTest(t, path)
	defer release()

	start := time.Now()
	record, found, err := store.LaunchReceipt("request-one")
	if found || record.RecordHash != "" {
		t.Fatalf("locked slot read = found=%t hash=%q, want absent", found, record.RecordHash)
	}
	if !errors.Is(err, ErrAgentRunnerReplayStoreConvergence) {
		t.Fatalf("locked slot read error = %v, want ErrAgentRunnerReplayStoreConvergence", err)
	}
	if errors.Is(err, ErrAgentRunnerReplayStoreCorruption) {
		t.Fatalf("locked slot read must never be corruption: %v", err)
	}
	if elapsed := time.Since(start); elapsed < replaySlotReadWaitLimit {
		t.Fatalf("locked slot read gave up after %s, want at least %s", elapsed, replaySlotReadWaitLimit)
	}
}

// c6RequireReparsePointRefusal asserts that an unsafe slot leaf error comes
// from the reparse-point branch rather than the non-regular-object branch: a
// directory junction must be refused for being a reparse point, not merely for
// being a directory.
func c6RequireReparsePointRefusal(t *testing.T, what string, err error) {
	t.Helper()
	if !errors.Is(err, ErrAgentRunnerReplayRootUnsafePath) {
		t.Fatalf("%s error = %v, want ErrAgentRunnerReplayRootUnsafePath", what, err)
	}
	if !strings.Contains(err.Error(), "is a reparse point") {
		t.Fatalf("%s error = %v, want the reparse point refusal", what, err)
	}
}

// TestC6LTSlotLeafReparsePointIsRejected pins F-2 for a symbolic-link slot leaf:
// the leaf is opened as itself and refused as an unsafe path during both the
// first prebuild and reopen verification, without reading or modifying the
// link target.
func TestC6LTSlotLeafReparsePointIsRejected(t *testing.T) {
	targetPath := filepath.Join(t.TempDir(), "outside-target.txt")
	targetOriginal := []byte("outside target must never be read or modified")
	if err := os.WriteFile(targetPath, targetOriginal, 0o644); err != nil {
		t.Fatalf("write symlink target: %v", err)
	}

	t.Run("first-prebuild", func(t *testing.T) {
		root := t.TempDir()
		store, err := newAgentRunnerReplayStoreAt(root)
		if err != nil {
			t.Fatalf("construct replay store: %v", err)
		}
		slotPath, err := store.launchReceiptPath("request-one")
		if err != nil {
			t.Fatalf("launch receipt path: %v", err)
		}
		if err := os.MkdirAll(filepath.Dir(slotPath), 0o755); err != nil {
			t.Fatalf("create launch slot directory: %v", err)
		}
		if err := os.Symlink(targetPath, slotPath); err != nil {
			t.Skipf("symlink creation unavailable: %v", err)
		}
		if err := writeReplaySlotNoReplace(slotPath, c6Payload(t, replayStoreRequestRecord(t, "request-one"))); !errors.Is(err, ErrAgentRunnerReplayRootUnsafePath) {
			t.Fatalf("write over symlink slot error = %v, want ErrAgentRunnerReplayRootUnsafePath", err)
		}

		err = store.PrebuildReplaySlots([]string{"request-one"})
		if !errors.Is(err, ErrAgentRunnerReplayRootUnsafePath) {
			t.Fatalf("first prebuild over symlink slot error = %v, want ErrAgentRunnerReplayRootUnsafePath", err)
		}
		if store.slotsActive {
			t.Fatal("a prebuild that refused an unsafe slot leaf must not activate the store")
		}
		if _, statErr := os.Stat(filepath.Join(root, agentRunnerReplayPrebuildSetFileName)); !errors.Is(statErr, fs.ErrNotExist) {
			t.Fatalf("a prebuild that refused an unsafe slot leaf must publish no set record, stat err = %v", statErr)
		}
		if got := c6ReadFile(t, targetPath); !bytes.Equal(got, targetOriginal) {
			t.Fatalf("symlink target was modified: %q", got)
		}
	})

	t.Run("reopen", func(t *testing.T) {
		store := c6PrebuiltStore(t, "request-one")
		slotPath, err := store.terminalIntentPath("request-one")
		if err != nil {
			t.Fatalf("terminal intent path: %v", err)
		}
		if err := os.Remove(slotPath); err != nil {
			t.Fatalf("remove declared terminal slot: %v", err)
		}
		if err := os.Symlink(targetPath, slotPath); err != nil {
			t.Skipf("symlink creation unavailable: %v", err)
		}
		if err := writeReplaySlotNoReplace(slotPath, c6Payload(t, replayStoreRequestRecord(t, "request-one"))); !errors.Is(err, ErrAgentRunnerReplayRootUnsafePath) {
			t.Fatalf("write over symlink slot error = %v, want ErrAgentRunnerReplayRootUnsafePath", err)
		}
		reopened, err := newAgentRunnerReplayStoreAt(store.root)
		if err != nil {
			t.Fatalf("reopen store: %v", err)
		}
		err = reopened.PrebuildReplaySlots([]string{"request-one"})
		if !errors.Is(err, ErrAgentRunnerReplayRootUnsafePath) {
			t.Fatalf("reopen prebuild over symlink slot error = %v, want ErrAgentRunnerReplayRootUnsafePath", err)
		}
		if reopened.slotsActive {
			t.Fatal("a reopen that refused an unsafe slot leaf must not activate the store")
		}
		if got := c6ReadFile(t, targetPath); !bytes.Equal(got, targetOriginal) {
			t.Fatalf("symlink target was modified: %q", got)
		}
	})

	// A junction is a reparse point that needs no elevation to create, so the
	// reparse branch is reachable on hosts where os.Symlink is unavailable.
	t.Run("junction", func(t *testing.T) {
		base := t.TempDir()
		targetDir := filepath.Join(base, "outside-target")
		if err := os.MkdirAll(targetDir, 0o755); err != nil {
			t.Fatalf("create junction target directory: %v", err)
		}
		markerPath := filepath.Join(targetDir, "marker.txt")
		markerOriginal := []byte("junction target must never be read or modified")
		if err := os.WriteFile(markerPath, markerOriginal, 0o644); err != nil {
			t.Fatalf("write junction target marker: %v", err)
		}
		root := t.TempDir()
		store, err := newAgentRunnerReplayStoreAt(root)
		if err != nil {
			t.Fatalf("construct replay store: %v", err)
		}
		slotPath, err := store.launchReceiptPath("request-one")
		if err != nil {
			t.Fatalf("launch receipt path: %v", err)
		}
		if err := os.MkdirAll(filepath.Dir(slotPath), 0o755); err != nil {
			t.Fatalf("create launch slot directory: %v", err)
		}
		if output, err := exec.Command("cmd", "/c", "mklink", "/J", slotPath, targetDir).CombinedOutput(); err != nil {
			t.Skipf("junction creation unavailable: %v (%s)", err, strings.TrimSpace(string(output)))
		}

		err = writeReplaySlotNoReplace(slotPath, c6Payload(t, replayStoreRequestRecord(t, "request-one")))
		c6RequireReparsePointRefusal(t, "write over junction slot", err)
		err = store.PrebuildReplaySlots([]string{"request-one"})
		c6RequireReparsePointRefusal(t, "first prebuild over junction slot", err)
		if store.slotsActive {
			t.Fatal("a prebuild that refused a junction slot leaf must not activate the store")
		}
		if _, statErr := os.Stat(filepath.Join(root, agentRunnerReplayPrebuildSetFileName)); !errors.Is(statErr, fs.ErrNotExist) {
			t.Fatalf("a prebuild that refused a junction slot leaf must publish no set record, stat err = %v", statErr)
		}
		entries, err := os.ReadDir(targetDir)
		if err != nil {
			t.Fatalf("read junction target directory: %v", err)
		}
		if len(entries) != 1 || entries[0].Name() != "marker.txt" {
			t.Fatalf("junction target directory changed: %v", entries)
		}
		if got := c6ReadFile(t, markerPath); !bytes.Equal(got, markerOriginal) {
			t.Fatalf("junction target marker was modified: %q", got)
		}
	})

	// F-2 fix5: the reopen arm must not depend on os.Symlink, which is skipped on
	// hosts without the privilege. A directory junction needs no elevation and
	// its name still carries the .jsonl slot name, so a reopened store reaching
	// it must refuse the unsafe leaf on both the L and T slot paths instead of
	// following the link.
	for _, arm := range []struct {
		name  string
		index int
	}{
		{name: "launch-intent", index: 2},
		{name: "terminal-intent", index: 3},
	} {
		t.Run("junction-reopen-"+arm.name, func(t *testing.T) {
			base := t.TempDir()
			targetDir := filepath.Join(base, "external-target")
			if err := os.MkdirAll(targetDir, 0o755); err != nil {
				t.Fatalf("create junction target directory: %v", err)
			}
			markerPath := filepath.Join(targetDir, "marker.txt")
			markerOriginal := []byte("junction target must never be read or modified")
			if err := os.WriteFile(markerPath, markerOriginal, 0o644); err != nil {
				t.Fatalf("write junction target marker: %v", err)
			}

			store := c6PrebuiltStore(t, "request-one")
			if !store.slotsActive {
				t.Fatal("prebuilt store must be activated before the reopen arm")
			}
			slotPath := c6LTSlotPaths(t, store, "request-one")[arm.index]
			if err := os.Remove(slotPath); err != nil {
				t.Fatalf("remove declared %s slot: %v", arm.name, err)
			}
			if output, err := exec.Command("cmd", "/c", "mklink", "/J", slotPath, targetDir).CombinedOutput(); err != nil {
				t.Skipf("junction creation unavailable: %v (%s)", err, strings.TrimSpace(string(output)))
			}
			setPath := filepath.Join(store.root, agentRunnerReplayPrebuildSetFileName)
			setBefore := c6ReadFile(t, setPath)

			writeErr := writeReplaySlotNoReplace(slotPath, c6Payload(t, replayStoreRequestRecord(t, "request-one")))
			c6RequireReparsePointRefusal(t, "write over "+arm.name+" junction slot", writeErr)

			reopened, err := newAgentRunnerReplayStoreAt(store.root)
			if err != nil {
				t.Fatalf("reopen store: %v", err)
			}
			err = reopened.PrebuildReplaySlots([]string{"request-one"})
			c6RequireReparsePointRefusal(t, "reopen prebuild over "+arm.name+" junction slot", err)
			if reopened.slotsActive {
				t.Fatal("a reopen that refused a junction slot leaf must not activate the store")
			}
			if got := reopened.PublicationDurability(); got != PublishDurabilityUnproven {
				t.Fatalf("reopen durability over a refused junction slot = %s, want unproven", got)
			}
			if after := c6ReadFile(t, setPath); !bytes.Equal(setBefore, after) {
				t.Fatal("a refused reopen must not rewrite the prebuild set record")
			}
			entries, err := os.ReadDir(targetDir)
			if err != nil {
				t.Fatalf("read junction target directory: %v", err)
			}
			if len(entries) != 1 || entries[0].Name() != "marker.txt" {
				t.Fatalf("junction target directory changed: %v", entries)
			}
			if got := c6ReadFile(t, markerPath); !bytes.Equal(got, markerOriginal) {
				t.Fatalf("junction target marker was modified: %q", got)
			}
		})
	}
}

// TestC6LTSlotLeafDirectoryIsRejected pins F-2 for non-regular leaves: a slot
// path replaced by a directory is refused as an unsafe path on both the first
// prebuild and reopen verification, and never activates the store.
func TestC6LTSlotLeafDirectoryIsRejected(t *testing.T) {
	t.Run("first-prebuild", func(t *testing.T) {
		root := t.TempDir()
		store, err := newAgentRunnerReplayStoreAt(root)
		if err != nil {
			t.Fatalf("construct replay store: %v", err)
		}
		slotPath, err := store.terminalIntentPath("request-one")
		if err != nil {
			t.Fatalf("terminal intent path: %v", err)
		}
		if err := os.MkdirAll(slotPath, 0o755); err != nil {
			t.Fatalf("create directory at slot path: %v", err)
		}

		err = store.PrebuildReplaySlots([]string{"request-one"})
		if !errors.Is(err, ErrAgentRunnerReplayRootUnsafePath) {
			t.Fatalf("first prebuild over directory slot error = %v, want ErrAgentRunnerReplayRootUnsafePath", err)
		}
		if store.slotsActive {
			t.Fatal("a prebuild that refused a directory slot leaf must not activate the store")
		}
		if _, statErr := os.Stat(filepath.Join(root, agentRunnerReplayPrebuildSetFileName)); !errors.Is(statErr, fs.ErrNotExist) {
			t.Fatalf("a prebuild that refused a directory slot leaf must publish no set record, stat err = %v", statErr)
		}
	})

	t.Run("reopen", func(t *testing.T) {
		store := c6PrebuiltStore(t, "request-one")
		slotPath, err := store.launchReceiptPath("request-one")
		if err != nil {
			t.Fatalf("launch receipt path: %v", err)
		}
		if err := os.Remove(slotPath); err != nil {
			t.Fatalf("remove declared launch slot: %v", err)
		}
		if err := os.Mkdir(slotPath, 0o755); err != nil {
			t.Fatalf("create directory at slot path: %v", err)
		}
		if err := writeReplaySlotNoReplace(slotPath, c6Payload(t, replayStoreRequestRecord(t, "request-one"))); !errors.Is(err, ErrAgentRunnerReplayRootUnsafePath) {
			t.Fatalf("write over directory slot error = %v, want ErrAgentRunnerReplayRootUnsafePath", err)
		}
		reopened, err := newAgentRunnerReplayStoreAt(store.root)
		if err != nil {
			t.Fatalf("reopen store: %v", err)
		}
		err = reopened.PrebuildReplaySlots([]string{"request-one"})
		if !errors.Is(err, ErrAgentRunnerReplayRootUnsafePath) {
			t.Fatalf("reopen prebuild over directory slot error = %v, want ErrAgentRunnerReplayRootUnsafePath", err)
		}
		if reopened.slotsActive {
			t.Fatal("a reopen that refused a directory slot leaf must not activate the store")
		}
	})
}
