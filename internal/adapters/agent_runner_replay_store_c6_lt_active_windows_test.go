//go:build windows && c6slot

package adapters

// F-4 active-slot tests (P138 residual, closed by P139): concurrent collision
// rings across independent store instances on one shared root for both L
// (launch-intent) and T (terminal-intent) slots, plus the real
// AgentRunnerTerminalPublisher end-to-end chain (intent -> settle -> C ->
// closure) and its write-free reopen replay.
//
// Durability seam note (P139 stop-1 ruling H-1-A, re-pinned by P141 to the
// record-class granularity): the production resolver covers three record
// classes on windows && c6slot (request-completion, launch-intent and
// terminal-intent, with both intent classes backed by the P139 evidence), while
// launch-identity and terminal-closure stay unproven in production builds.
// c6LTProvenStore and c6LTProvenReopenedStore lift the launch/terminal
// durability gates in store-instance memory only; that lift is a test seam
// only, exactly like the other C6 tests. These tests exercise the active slot
// publication/read/convergence behaviour, not the production gate.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/larsonzh/prfrail/internal/tickets"
)

// c6LTProvenReopenedStore constructs one independent store instance on an
// existing root, verifies the shared prebuild through the reopen branch, and
// lifts the L/T durability claim through this instance's in-memory test seam
// only. The seed store must have completed the first prebuild before this
// helper runs, so the reopen never creates slots.
func c6LTProvenReopenedStore(t *testing.T, root string, requestIDs ...string) *AgentRunnerReplayStore {
	t.Helper()
	store, err := newAgentRunnerReplayStoreAt(root)
	if err != nil {
		t.Fatalf("reopen replay store at %s: %v", root, err)
	}
	if got := store.PublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh reopened R/C durability = %s, want unproven before prebuild verification", got)
	}
	if err := store.PrebuildReplaySlots(requestIDs); err != nil {
		t.Fatalf("reopen prebuild verification %v: %v", requestIDs, err)
	}
	if got := store.PublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("reopened R/C durability after prebuild verification = %s, want proven", got)
	}
	// P141 (compat layer C1): the historical launch/terminal fields gate only
	// the intent record classes now, so the same "all classes publishable" test
	// seam also lifts launch-identity and terminal-closure.
	store.launchPublicationDurability = PublishDurabilityProven
	store.launchIdentityPublicationDurability = PublishDurabilityProven
	store.terminalPublicationDurability = PublishDurabilityProven
	store.terminalClosurePublicationDurability = PublishDurabilityProven
	if got := store.LaunchIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("reopened launch-intent durability = %s, want proven via test seam", got)
	}
	if got := store.LaunchIdentityPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("reopened launch-identity durability = %s, want proven via test seam", got)
	}
	if got := store.TerminalIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("reopened terminal-intent durability = %s, want proven via test seam", got)
	}
	if got := store.TerminalClosurePublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("reopened terminal-closure durability = %s, want proven via test seam", got)
	}
	if got := store.LaunchPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("reopened launch aggregate durability = %s, want proven once intent and identity are proven", got)
	}
	if got := store.TerminalPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("reopened terminal aggregate durability = %s, want proven once intent and closure are proven", got)
	}
	return store
}

// c6LTReadCommittedSlot parses one prebuilt slot container and returns its
// committed payload, failing the test unless the magic, the non-zero payload
// length, the exact total length and the production readReplaySlot result all
// agree.
func c6LTReadCommittedSlot(t *testing.T, path string) []byte {
	t.Helper()
	raw := c6ReadFile(t, path)
	if len(raw) < replaySlotHeaderSize {
		t.Fatalf("slot %s is %d bytes, shorter than the %d byte header", path, len(raw), replaySlotHeaderSize)
	}
	if !bytes.Equal(raw[:len(replaySlotMagic)], replaySlotMagic[:]) {
		t.Fatalf("slot %s magic = %q, want %q", path, raw[:len(replaySlotMagic)], replaySlotMagic[:])
	}
	payloadLen := binary.LittleEndian.Uint64(raw[len(replaySlotMagic):replaySlotHeaderSize])
	if payloadLen == 0 {
		t.Fatalf("slot %s payloadLen = 0, want a committed payload", path)
	}
	if want := replaySlotHeaderSize + int(payloadLen); len(raw) != want {
		t.Fatalf("slot %s total length = %d, want %d", path, len(raw), want)
	}
	payload := raw[replaySlotHeaderSize:]
	readPayload, found, err := readReplaySlot(path)
	if err != nil || !found || !bytes.Equal(readPayload, payload) {
		t.Fatalf("readReplaySlot(%s) = found:%t payloadMatch:%t err:%v, want the committed payload", path, found, bytes.Equal(readPayload, payload), err)
	}
	return payload
}

// c6LTLedgerCounts returns the total ledger entry count and the number of
// settlement entries, so the publisher tests can assert exactly one settlement
// was booked and that replays add nothing.
func c6LTLedgerCounts(t *testing.T, ledger *tickets.CostLedger) (int, int) {
	t.Helper()
	snapshot, err := ledger.Snapshot()
	if err != nil {
		t.Fatalf("cost ledger snapshot: %v", err)
	}
	settlements := 0
	for _, entry := range snapshot.Ledger.Entries {
		if _, ok := entry.(tickets.CostSettlementEntry); ok {
			settlements++
		}
	}
	return len(snapshot.Ledger.Entries), settlements
}

// c6LTTreeSnapshot records SHA-256 digests of every file under root so a replay
// can be proven to create no new files and leave every existing byte unchanged.
func c6LTTreeSnapshot(t *testing.T, root string) map[string][sha256.Size]byte {
	t.Helper()
	snapshot := make(map[string][sha256.Size]byte)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		snapshot[relative] = sha256.Sum256(data)
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot replay root %s: %v", root, err)
	}
	return snapshot
}

func c6LTSnapshotEqual(before, after map[string][sha256.Size]byte) error {
	for path, hash := range before {
		afterHash, found := after[path]
		if !found {
			return fmt.Errorf("file removed during replay: %s", path)
		}
		if afterHash != hash {
			return fmt.Errorf("file changed during replay: %s", path)
		}
	}
	for path := range after {
		if _, found := before[path]; !found {
			return fmt.Errorf("file created during replay: %s", path)
		}
	}
	return nil
}

// c6LTSlotPublishCollisionRig forces and counts real no-replace slot
// publication collisions for one target slot leaf. It wraps the package
// replayStoreSlotPublishHook and installs slotBeforePayloadWriteFn so the
// first writer that acquires the slot lock holds the pre-payload commit window
// open after every worker is already inside the publish hook.
//
// The barrier sits inside the wrapped publish hook, which runs after the
// store's initial record read and before writeReplaySlotNoReplace, because the
// paused writer holds the exclusive slot lock: a worker that had not finished
// its initial read would block on ERROR_LOCK_VIOLATION in that read and never
// reach publication. Gating all workers into the hook first guarantees that
// every non-first worker really calls writeReplaySlotNoReplace and receives
// the real fs.ErrExist collision instead of resolving from an initial read of
// the committed slot.
type c6LTSlotPublishCollisionRig struct {
	targetPath      string
	workers         int
	waitLimit       time.Duration
	originalPublish func(path string, payload []byte) error

	paused     chan struct{}
	release    chan struct{}
	allEntered chan struct{}

	releaseOnce sync.Once
	pausedOnce  sync.Once
	enteredOnce sync.Once

	publishEntries  int32
	existCollisions int32
	barrierTimeouts int32
}

func c6LTNewSlotPublishCollisionRig(t *testing.T, targetPath string, workers int, waitLimit time.Duration) *c6LTSlotPublishCollisionRig {
	t.Helper()
	originalPublish := replayStoreSlotPublishHook
	if originalPublish == nil {
		t.Fatal("replayStoreSlotPublishHook is nil; the C6 slot publish pipeline must be installed")
	}
	if slotBeforePayloadWriteFn != nil {
		t.Fatal("slotBeforePayloadWriteFn is already installed; collision rigs must not overlap")
	}
	rig := &c6LTSlotPublishCollisionRig{
		targetPath:      filepath.Clean(targetPath),
		workers:         workers,
		waitLimit:       waitLimit,
		originalPublish: originalPublish,
		paused:          make(chan struct{}),
		release:         make(chan struct{}),
		allEntered:      make(chan struct{}),
	}
	replayStoreSlotPublishHook = rig.publish
	slotBeforePayloadWriteFn = rig.beforePayloadWrite
	return rig
}

// publish counts entries and real fs.ErrExist results for the target slot and
// gates every worker until all of them are past the initial record read.
func (rig *c6LTSlotPublishCollisionRig) publish(path string, payload []byte) error {
	if filepath.Clean(path) != rig.targetPath {
		return rig.originalPublish(path, payload)
	}
	if int(atomic.AddInt32(&rig.publishEntries, 1)) >= rig.workers {
		rig.enteredOnce.Do(func() { close(rig.allEntered) })
	}
	select {
	case <-rig.allEntered:
	case <-rig.release:
	case <-time.After(rig.waitLimit):
		atomic.AddInt32(&rig.barrierTimeouts, 1)
	}
	err := rig.originalPublish(path, payload)
	if errors.Is(err, fs.ErrExist) {
		atomic.AddInt32(&rig.existCollisions, 1)
	}
	return err
}

// beforePayloadWrite pauses the first writer that reaches the commit window
// while it holds the exclusive slot lock, and stops waiting when the test
// releases it or the bound expires.
func (rig *c6LTSlotPublishCollisionRig) beforePayloadWrite(path string) {
	if filepath.Clean(path) != rig.targetPath {
		return
	}
	rig.pausedOnce.Do(func() {
		close(rig.paused)
		select {
		case <-rig.release:
		case <-time.After(rig.waitLimit):
		}
	})
}

func (rig *c6LTSlotPublishCollisionRig) releaseAll() {
	rig.releaseOnce.Do(func() { close(rig.release) })
}

// cleanup is deferred right after the rig is installed. It closes the release
// channel exactly once on every exit path, reaps the worker goroutines within
// the bound and only then restores both package seams.
func (rig *c6LTSlotPublishCollisionRig) cleanup(t *testing.T, wg *sync.WaitGroup) {
	t.Helper()
	rig.releaseAll()
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(rig.waitLimit):
		t.Errorf("collision ring workers did not exit within %s after release", rig.waitLimit)
	}
	replayStoreSlotPublishHook = rig.originalPublish
	slotBeforePayloadWriteFn = nil
}

// waitEnteredAndPaused waits until every worker is inside the publish hook and
// the first writer has paused at the pre-payload seam, then releases the
// writer. Every wait is bounded and fails with the observed entry counts.
func (rig *c6LTSlotPublishCollisionRig) waitEnteredAndPaused(t *testing.T, label string) {
	t.Helper()
	select {
	case <-rig.allEntered:
	case <-time.After(rig.waitLimit):
		t.Fatalf("%s: workers did not all enter the slot publish hook within %s (entries=%d/%d)", label, rig.waitLimit, atomic.LoadInt32(&rig.publishEntries), rig.workers)
	}
	if entries := int(atomic.LoadInt32(&rig.publishEntries)); entries != rig.workers {
		t.Fatalf("%s: publish hook entries after the entry barrier = %d, want %d", label, entries, rig.workers)
	}
	select {
	case <-rig.paused:
	case <-time.After(rig.waitLimit):
		t.Fatalf("%s: first writer did not pause at the pre-payload seam within %s", label, rig.waitLimit)
	}
	rig.releaseAll()
}

func (rig *c6LTSlotPublishCollisionRig) waitWorkers(t *testing.T, wg *sync.WaitGroup, label string) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(rig.waitLimit):
		t.Fatalf("%s: workers did not finish within %s after the pre-payload pause was released (publish entries=%d, collisions=%d)", label, rig.waitLimit, atomic.LoadInt32(&rig.publishEntries), atomic.LoadInt32(&rig.existCollisions))
	}
}

// requireCollisions pins the R2-4 proof: every worker entered the publish hook
// before the slot committed, so every non-first worker must have received a
// real fs.ErrExist from writeReplaySlotNoReplace.
func (rig *c6LTSlotPublishCollisionRig) requireCollisions(t *testing.T, label string) {
	t.Helper()
	entries := int(atomic.LoadInt32(&rig.publishEntries))
	collisions := int(atomic.LoadInt32(&rig.existCollisions))
	if timeouts := atomic.LoadInt32(&rig.barrierTimeouts); timeouts != 0 {
		t.Fatalf("%s: publish entry barrier timed out %d times", label, timeouts)
	}
	if entries != rig.workers {
		t.Fatalf("%s: publish hook entries for the target slot = %d, want %d", label, entries, rig.workers)
	}
	t.Logf("%s: publish entries=%d, real fs.ErrExist collisions=%d, workers=%d", label, entries, collisions, rig.workers)
	if collisions < 1 {
		t.Fatalf("%s: real fs.ErrExist slot publication collisions = %d, want at least 1", label, collisions)
	}
	if collisions < rig.workers-1 {
		t.Fatalf("%s: real fs.ErrExist collisions = %d, want at least %d (all %d workers entered publish before the slot committed)", label, collisions, rig.workers-1, rig.workers)
	}
}

func TestC6LTActiveSamePayloadCollisionRing(t *testing.T) {
	const workers = 8
	for _, class := range []string{"L", "T"} {
		t.Run(class, func(t *testing.T) {
			requestID := "request-one"
			root := t.TempDir()
			seed, seedErr := newAgentRunnerReplayStoreAt(root)
			if seedErr != nil {
				t.Fatalf("seed store construct: %v", seedErr)
			}
			if err := seed.PrebuildReplaySlots([]string{requestID}); err != nil {
				t.Fatalf("seed store prebuild: %v", err)
			}
			request := c6LTSeedRequest(t, seed, requestID)
			receipt := launchReceiptRecordFor(t, request)
			intent := terminalIntentRecordFor(t, request, "completion-one")
			var path string
			var pathErr error
			if class == "L" {
				path, pathErr = seed.launchReceiptPath(requestID)
			} else {
				path, pathErr = seed.terminalIntentPath(requestID)
			}
			if pathErr != nil {
				t.Fatalf("slot path: %v", pathErr)
			}

			// One independent store instance per worker on the same root. The
			// reopen verifies the shared prebuild and lifts L/T durability per
			// instance through the test seam, so the workers contend on the real
			// file-level slot collision instead of one store mutex serializing them.
			stores := make([]*AgentRunnerReplayStore, workers)
			for index := range stores {
				stores[index] = c6LTProvenReopenedStore(t, root, requestID)
				if stores[index] == seed {
					t.Fatalf("worker store %d reused the seed store instance", index)
				}
			}

			const waitLimit = 5 * time.Second
			var wg sync.WaitGroup
			rig := c6LTNewSlotPublishCollisionRig(t, path, workers, waitLimit)
			defer rig.cleanup(t, &wg)

			start := make(chan struct{})
			decisions := make([]string, workers)
			errs := make([]error, workers)
			for index := 0; index < workers; index++ {
				wg.Add(1)
				go func(slot int) {
					defer wg.Done()
					workerStore := stores[slot]
					<-start
					if class == "L" {
						decision, err := workerStore.RecordLaunchReceipt(receipt)
						decisions[slot] = string(decision)
						errs[slot] = err
						return
					}
					decision, err := workerStore.RecordTerminalIntent(intent)
					decisions[slot] = string(decision)
					errs[slot] = err
				}(index)
			}
			close(start)
			label := "same-payload " + class
			rig.waitEnteredAndPaused(t, label)
			rig.waitWorkers(t, &wg, label)
			rig.requireCollisions(t, label)

			firstCount, restCount := 0, 0
			for index := range decisions {
				if errs[index] != nil {
					t.Fatalf("worker %d returned error: %v", index, errs[index])
				}
				if class == "L" {
					switch decisions[index] {
					case string(AgentRunnerLaunchDecisionFirstLaunch):
						firstCount++
					case string(AgentRunnerLaunchDecisionAlreadyLaunched):
						restCount++
					default:
						t.Fatalf("worker %d returned decision %q", index, decisions[index])
					}
					continue
				}
				switch decisions[index] {
				case string(AgentRunnerTerminalIntentDecisionFirst):
					firstCount++
				case string(AgentRunnerTerminalIntentDecisionPresent):
					restCount++
				default:
					t.Fatalf("worker %d returned decision %q", index, decisions[index])
				}
			}
			if firstCount != 1 || restCount != workers-1 {
				t.Fatalf("same-payload race counts = first:%d rest:%d, want 1/%d", firstCount, restCount, workers-1)
			}

			var (
				expected    []byte
				expectedRef string
			)
			if class == "L" {
				expected = c6Payload(t, receipt)
				expectedRef = receipt.RecordHash
			} else {
				expected = c6Payload(t, intent)
				expectedRef = intent.RecordHash
			}
			payload, found, readErr := readReplaySlot(path)
			if readErr != nil || !found {
				t.Fatalf("slot read after race = found:%t err:%v, want committed payload", found, readErr)
			}
			if !bytes.Equal(payload, expected) {
				t.Fatal("slot payload after race differs from the expected canonical record")
			}
			rawFirst := c6ReadFile(t, path)
			rawSecond := c6ReadFile(t, path)
			if !bytes.Equal(rawFirst, rawSecond) {
				t.Fatal("slot bytes changed between two reads after the race")
			}
			if !bytes.Equal(rawFirst[:len(replaySlotMagic)], replaySlotMagic[:]) {
				t.Fatal("slot header magic changed after the race")
			}
			if got := binary.LittleEndian.Uint64(rawFirst[len(replaySlotMagic):replaySlotHeaderSize]); got != uint64(len(expected)) {
				t.Fatalf("slot header payloadLen = %d, want %d", got, len(expected))
			}
			if len(rawFirst) != replaySlotHeaderSize+len(expected) {
				t.Fatalf("slot total size = %d, want %d", len(rawFirst), replaySlotHeaderSize+len(expected))
			}
			if class == "L" {
				got, found, err := seed.LaunchReceipt(requestID)
				if err != nil || !found || got.RecordHash != expectedRef {
					t.Fatalf("LaunchReceipt readback = found:%t hash:%q err:%v, want %s", found, got.RecordHash, err, expectedRef)
				}
			} else {
				got, found, err := seed.TerminalIntent(requestID)
				if err != nil || !found || got.RecordHash != expectedRef {
					t.Fatalf("TerminalIntent readback = found:%t hash:%q err:%v, want %s", found, got.RecordHash, err, expectedRef)
				}
			}
		})
	}
}

func TestC6LTActiveDivergentPayloadCollisionRing(t *testing.T) {
	const workers = 6
	const iterations = 2
	const waitLimit = 5 * time.Second
	for _, class := range []string{"L", "T"} {
		t.Run(class, func(t *testing.T) {
			for iteration := 0; iteration < iterations; iteration++ {
				func() {
					requestID := fmt.Sprintf("request-race-%s-%02d", strings.ToLower(class), iteration)
					root := t.TempDir()
					seed, seedErr := newAgentRunnerReplayStoreAt(root)
					if seedErr != nil {
						t.Fatalf("seed store construct: %v", seedErr)
					}
					if err := seed.PrebuildReplaySlots([]string{requestID}); err != nil {
						t.Fatalf("seed store prebuild: %v", err)
					}
					request := c6LTSeedRequest(t, seed, requestID)

					var (
						path     string
						variants []any
						hashes   []string
						payloads [][]byte
						err      error
					)
					if class == "L" {
						base := launchReceiptRecordFor(t, request)
						for index := 0; index < workers; index++ {
							body := base.Receipt
							body.ReconfirmedAt = fmt.Sprintf("2026-09-11T08:05:%02dZ", index+1)
							variant, buildErr := NewAgentRunnerLaunchReceiptRecord(body)
							if buildErr != nil {
								t.Fatalf("build divergent launch receipt %d: %v", index, buildErr)
							}
							variants = append(variants, variant)
							hashes = append(hashes, variant.RecordHash)
							payloads = append(payloads, c6Payload(t, variant))
						}
						path, err = seed.launchReceiptPath(requestID)
					} else {
						for index := 0; index < workers; index++ {
							variant := terminalIntentRecordFor(t, request, fmt.Sprintf("completion-%02d", index+1))
							variants = append(variants, variant)
							hashes = append(hashes, variant.RecordHash)
							payloads = append(payloads, c6Payload(t, variant))
						}
						path, err = seed.terminalIntentPath(requestID)
					}
					if err != nil {
						t.Fatalf("slot path: %v", err)
					}
					distinctPayloads := make(map[string]struct{}, workers)
					for index := range payloads {
						distinctPayloads[string(payloads[index])] = struct{}{}
					}
					if len(distinctPayloads) != workers {
						t.Fatalf("iteration %d: divergent candidates collapsed to %d distinct payloads, want %d", iteration, len(distinctPayloads), workers)
					}

					// One independent store instance per worker on the same root, so the
					// divergent candidates hit the real cross-instance slot collision.
					stores := make([]*AgentRunnerReplayStore, workers)
					for index := range stores {
						stores[index] = c6LTProvenReopenedStore(t, root, requestID)
						if stores[index] == seed {
							t.Fatalf("iteration %d: worker store %d reused the seed store instance", iteration, index)
						}
					}

					var wg sync.WaitGroup
					rig := c6LTNewSlotPublishCollisionRig(t, path, workers, waitLimit)
					defer rig.cleanup(t, &wg)

					start := make(chan struct{})
					errs := make([]error, workers)
					decisions := make([]string, workers)
					for index := 0; index < workers; index++ {
						wg.Add(1)
						go func(slot int) {
							defer wg.Done()
							workerStore := stores[slot]
							<-start
							if class == "L" {
								decision, callErr := workerStore.RecordLaunchReceipt(variants[slot].(AgentRunnerLaunchReceiptRecord))
								decisions[slot] = string(decision)
								errs[slot] = callErr
								return
							}
							decision, callErr := workerStore.RecordTerminalIntent(variants[slot].(AgentRunnerTerminalIntentRecord))
							decisions[slot] = string(decision)
							errs[slot] = callErr
						}(index)
					}
					close(start)
					label := fmt.Sprintf("divergent %s iteration %d", class, iteration)
					rig.waitEnteredAndPaused(t, label)
					rig.waitWorkers(t, &wg, label)
					rig.requireCollisions(t, label)

					winner := -1
					for index := range errs {
						if errs[index] == nil {
							if winner >= 0 {
								t.Fatalf("iteration %d: two winners (%d and %d)", iteration, winner, index)
							}
							winner = index
							continue
						}
						if decisions[index] != "" {
							t.Fatalf("iteration %d: losing worker %d returned decision %q with error %v", iteration, index, decisions[index], errs[index])
						}
						if class == "L" {
							if !errors.Is(errs[index], ErrAgentRunnerLaunchReceiptConflict) && !errors.Is(errs[index], ErrAgentRunnerReplayStoreConvergence) {
								t.Fatalf("iteration %d: losing worker %d error = %v, want launch conflict or convergence", iteration, index, errs[index])
							}
						} else if !errors.Is(errs[index], ErrAgentRunnerTerminalIntentConflict) && !errors.Is(errs[index], ErrAgentRunnerReplayStoreConvergence) {
							t.Fatalf("iteration %d: losing worker %d error = %v, want terminal conflict or convergence", iteration, index, errs[index])
						}
					}
					if winner < 0 {
						t.Fatal("divergent-payload race produced no winner")
					}
					if class == "L" {
						if want := string(AgentRunnerLaunchDecisionFirstLaunch); decisions[winner] != want {
							t.Fatalf("winner decision = %q, want %q", decisions[winner], want)
						}
					} else if want := string(AgentRunnerTerminalIntentDecisionFirst); decisions[winner] != want {
						t.Fatalf("winner decision = %q, want %q", decisions[winner], want)
					}

					payload, found, readErr := readReplaySlot(path)
					if readErr != nil || !found {
						t.Fatalf("slot read after divergent race = found:%t err:%v", found, readErr)
					}
					if !bytes.Equal(payload, payloads[winner]) {
						t.Fatal("committed slot payload is not the winner payload")
					}
					rawFirst := c6ReadFile(t, path)
					rawSecond := c6ReadFile(t, path)
					if !bytes.Equal(rawFirst, rawSecond) {
						t.Fatal("committed slot bytes are not stable after the divergent race")
					}
					if class == "L" {
						got, found, err := seed.LaunchReceipt(requestID)
						if err != nil || !found || got.RecordHash != hashes[winner] {
							t.Fatalf("LaunchReceipt readback = found:%t hash:%q err:%v, want winner %s", found, got.RecordHash, err, hashes[winner])
						}
					} else {
						got, found, err := seed.TerminalIntent(requestID)
						if err != nil || !found || got.RecordHash != hashes[winner] {
							t.Fatalf("TerminalIntent readback = found:%t hash:%q err:%v, want winner %s", found, got.RecordHash, err, hashes[winner])
						}
					}
				}()
			}
		})
	}
}

func TestC6LTActiveTerminalPublisherEndToEnd(t *testing.T) {
	admission, _ := compositeAdmissionFixture(t)
	requestID := admission.RequestRecord.Request.RequestID
	// Test-only durability seam: c6LTProvenStore lifts all five record classes in
	// store-instance memory only. Under P141 the production resolver covers
	// request-completion, launch-intent and terminal-intent, while launch-identity
	// and terminal-closure have no evidence entry and stay unproven in every
	// production build; the in-memory lift preserves this helper's pre-split
	// "every class publishable" test semantics.
	store := c6LTProvenStore(t, requestID)
	if got := store.LaunchIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("test seam launch-intent durability = %s, want proven", got)
	}
	if got := store.LaunchIdentityPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("test seam launch-identity durability = %s, want proven", got)
	}
	if got := store.TerminalIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("test seam terminal-intent durability = %s, want proven", got)
	}
	if got := store.TerminalClosurePublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("test seam terminal-closure durability = %s, want proven", got)
	}
	if decision, err := store.RecordRequest(admission.RequestRecord); err != nil || decision != AgentRunnerReplayDecisionFirstDispatch {
		t.Fatalf("RecordRequest: decision=%s err=%v, want first-dispatch", decision, err)
	}

	clock := func() time.Time { return aiAvailabilityPolicy().EvaluatedAt }
	publisher := &AgentRunnerTerminalPublisher{
		Store:         store,
		CostLedger:    admission.CostLedger,
		RequestRecord: admission.RequestRecord,
		Clock:         clock,
	}
	outcome := terminalOutcomeFor(t, admission.RequestRecord, "completion-one", terminalObservedSettlement())
	result, err := publisher.PublishTerminal(context.Background(), outcome)
	if err != nil {
		t.Fatalf("first PublishTerminal: %v", err)
	}
	if result.Replayed {
		t.Fatal("first PublishTerminal must not report a replay")
	}
	if len(result.Evidence) != 3 {
		t.Fatalf("first PublishTerminal evidence count = %d, want 3", len(result.Evidence))
	}

	intentPath, err := store.terminalIntentPath(requestID)
	if err != nil {
		t.Fatalf("terminal intent path: %v", err)
	}
	if got, want := filepath.Base(intentPath), "terminal-intent."+requestID+".jsonl"; got != want {
		t.Fatalf("terminal intent file name = %s, want %s", got, want)
	}
	if got, want := filepath.Base(filepath.Dir(intentPath)), "terminals"; got != want {
		t.Fatalf("terminal intent directory = %s, want %s", got, want)
	}
	completionPath, err := store.completionPath(requestID)
	if err != nil {
		t.Fatalf("completion path: %v", err)
	}
	if got, want := filepath.Base(completionPath), "completion."+requestID+".jsonl"; got != want {
		t.Fatalf("completion file name = %s, want %s", got, want)
	}
	if got, want := filepath.Base(filepath.Dir(completionPath)), "completions"; got != want {
		t.Fatalf("completion directory = %s, want %s", got, want)
	}
	closurePath, err := store.terminalClosurePath(requestID)
	if err != nil {
		t.Fatalf("terminal closure path: %v", err)
	}
	if got, want := filepath.Base(closurePath), "terminal-closure."+requestID+".jsonl"; got != want {
		t.Fatalf("terminal closure file name = %s, want %s", got, want)
	}

	// T and C must be prebuilt slot containers with committed payloads; the
	// terminal closure stays on the ordinary non-slot JSONL path (P137 ruling).
	intentPayload := c6LTReadCommittedSlot(t, intentPath)
	completionPayload := c6LTReadCommittedSlot(t, completionPath)
	storedIntent, found, err := store.TerminalIntent(requestID)
	if err != nil || !found {
		t.Fatalf("TerminalIntent readback = found:%t err:%v, want persisted intent", found, err)
	}
	if storedIntent.RecordHash != result.Evidence[0] {
		t.Fatalf("persisted terminal intent hash = %s, want %s", storedIntent.RecordHash, result.Evidence[0])
	}
	if !bytes.Equal(intentPayload, c6Payload(t, storedIntent)) {
		t.Fatal("T slot payload differs from the persisted terminal-intent record")
	}
	persistedCompletion, err := DecodeAgentRunnerCompletionRecord(completionPayload)
	if err != nil {
		t.Fatalf("decode C slot payload: %v", err)
	}
	if persistedCompletion.Completion.RequestID != requestID {
		t.Fatalf("C slot completion requestId = %s, want %s", persistedCompletion.Completion.RequestID, requestID)
	}
	if persistedCompletion.RecordHash != result.Evidence[1] {
		t.Fatalf("C slot completion hash = %s, want %s", persistedCompletion.RecordHash, result.Evidence[1])
	}

	closureRaw := c6ReadFile(t, closurePath)
	if bytes.HasPrefix(closureRaw, replaySlotMagic[:]) {
		t.Fatal("terminal closure unexpectedly uses the slot container")
	}
	storedClosure, found, err := store.TerminalClosure(requestID)
	if err != nil || !found {
		t.Fatalf("TerminalClosure readback = found:%t err:%v, want persisted closure", found, err)
	}
	if storedClosure.RecordHash != result.Evidence[2] {
		t.Fatalf("persisted terminal closure hash = %s, want %s", storedClosure.RecordHash, result.Evidence[2])
	}
	if !bytes.Equal(closureRaw, c6Payload(t, storedClosure)) {
		t.Fatalf("terminal closure must hold the ordinary JSONL payload, got %q", closureRaw)
	}

	totalEntries, settlementEntries := c6LTLedgerCounts(t, admission.CostLedger)
	if totalEntries != 3 || settlementEntries != 1 {
		t.Fatalf("cost ledger after first publish = total:%d settlements:%d, want total:3 settlements:1", totalEntries, settlementEntries)
	}
	if _, err := admission.CostLedger.RequireOutstandingReservation(admission.RequestRecord.Request.BudgetHash); !errors.Is(err, tickets.ErrCostReservationSettled) {
		t.Fatalf("reservation settlement error = %v, want ErrCostReservationSettled", err)
	}

	// Reopen the same root without any durability lift: after the reopen
	// prebuild verification P141 proves request-completion, launch-intent and
	// terminal-intent, while the legacy launch/terminal aggregates stay unproven
	// because launch-identity and terminal-closure have no evidence entry; the
	// fresh publisher must replay write-free.
	reopened, err := newAgentRunnerReplayStoreAt(store.root)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	if got := reopened.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh reopened launch durability = %s, want unproven", got)
	}
	if got := reopened.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh reopened terminal durability = %s, want unproven", got)
	}
	if err := reopened.PrebuildReplaySlots([]string{requestID}); err != nil {
		t.Fatalf("reopened prebuild verification: %v", err)
	}
	if got := reopened.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("reopened launch aggregate durability = %s, want unproven (launch-identity has no evidence entry under P141)", got)
	}
	if got := reopened.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("reopened terminal aggregate durability = %s, want unproven (terminal-closure has no evidence entry under P141)", got)
	}

	intentBeforeReplay := c6ReadFile(t, intentPath)
	completionBeforeReplay := c6ReadFile(t, completionPath)
	closureBeforeReplay := c6ReadFile(t, closurePath)
	treeBeforeReplay := c6LTTreeSnapshot(t, store.root)

	replayPublisher := &AgentRunnerTerminalPublisher{
		Store:         reopened,
		CostLedger:    admission.CostLedger,
		RequestRecord: admission.RequestRecord,
		Clock:         clock,
	}
	replayed, err := replayPublisher.PublishTerminal(context.Background(), outcome)
	if err != nil {
		t.Fatalf("replay PublishTerminal: %v", err)
	}
	if !replayed.Replayed {
		t.Fatal("replay PublishTerminal must report Replayed=true")
	}
	if len(replayed.Evidence) != len(result.Evidence) {
		t.Fatalf("replay evidence count = %d, want %d", len(replayed.Evidence), len(result.Evidence))
	}
	for index := range result.Evidence {
		if replayed.Evidence[index] != result.Evidence[index] {
			t.Fatalf("replay evidence[%d] = %s, want %s", index, replayed.Evidence[index], result.Evidence[index])
		}
	}

	if after := c6ReadFile(t, intentPath); !bytes.Equal(intentBeforeReplay, after) {
		t.Fatal("replay changed the T slot bytes")
	}
	if after := c6ReadFile(t, completionPath); !bytes.Equal(completionBeforeReplay, after) {
		t.Fatal("replay changed the C slot bytes")
	}
	if after := c6ReadFile(t, closurePath); !bytes.Equal(closureBeforeReplay, after) {
		t.Fatal("replay changed the terminal closure bytes")
	}
	if err := c6LTSnapshotEqual(treeBeforeReplay, c6LTTreeSnapshot(t, store.root)); err != nil {
		t.Fatalf("replay changed the replay root: %v", err)
	}
	totalEntries, settlementEntries = c6LTLedgerCounts(t, admission.CostLedger)
	if totalEntries != 3 || settlementEntries != 1 {
		t.Fatalf("cost ledger after replay = total:%d settlements:%d, want unchanged total:3 settlements:1", totalEntries, settlementEntries)
	}
}
