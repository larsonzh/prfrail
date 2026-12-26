//go:build windows && c6slot

package adapters

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io/fs"
	"os"
	"testing"
	"time"
)

// P141 ②b fix2 (Sol r1 M-2): the publisher negative examples must run on a
// store that was activated through the real c6slot prebuild path, with no
// hand-written durability field. Under this build the resolver proves
// request-completion, launch-intent and terminal-intent, while launch-identity
// and terminal-closure have no evidence entry and stay unproven; every new
// terminal publication and every incomplete-chain recovery must therefore be
// refused by the terminal-closure gate, with zero settlement and no C or
// closure publication.

func p141C6SlotPublisherFixture(t *testing.T) (*AgentRunnerTerminalPublisher, AgentRunnerCompositeAdmission, *AgentRunnerReplayStore, string, AgentRunnerTerminalOutcome) {
	t.Helper()
	admission, _ := compositeAdmissionFixture(t)
	requestID := admission.RequestRecord.Request.RequestID
	store, err := newAgentRunnerReplayStoreAt(t.TempDir())
	if err != nil {
		t.Fatalf("construct replay store: %v", err)
	}
	if err := store.PrebuildReplaySlots([]string{requestID}); err != nil {
		t.Fatalf("prebuild replay slots for %q: %v", requestID, err)
	}
	for _, testCase := range []struct {
		name string
		got  PublishDurability
		want PublishDurability
	}{
		{name: "request-completion", got: store.PublicationDurability(), want: PublishDurabilityProven},
		{name: "launch-intent", got: store.LaunchIntentPublicationDurability(), want: PublishDurabilityProven},
		{name: "launch-identity", got: store.LaunchIdentityPublicationDurability(), want: PublishDurabilityUnproven},
		{name: "terminal-intent", got: store.TerminalIntentPublicationDurability(), want: PublishDurabilityProven},
		{name: "terminal-closure", got: store.TerminalClosurePublicationDurability(), want: PublishDurabilityUnproven},
	} {
		if testCase.got != testCase.want {
			t.Fatalf("activated c6slot store %s durability = %s, want %s (no test seam may lift a class)", testCase.name, testCase.got, testCase.want)
		}
	}
	if decision, err := store.RecordRequest(admission.RequestRecord); err != nil || decision != AgentRunnerReplayDecisionFirstDispatch {
		t.Fatalf("RecordRequest = decision %q err %v, want first-dispatch", decision, err)
	}
	publisher := &AgentRunnerTerminalPublisher{
		Store:         store,
		CostLedger:    admission.CostLedger,
		RequestRecord: admission.RequestRecord,
		Clock:         func() time.Time { return aiAvailabilityPolicy().EvaluatedAt },
	}
	outcome := terminalOutcomeFor(t, admission.RequestRecord, "completion-one", terminalObservedSettlement())
	return publisher, admission, store, requestID, outcome
}

// requireP141C6Slot reads one prebuilt slot and asserts its header and commit
// state. A committed slot returns its payload; an uncommitted slot must be the
// exact 16-byte header with payloadLen 0.
func requireP141C6Slot(t *testing.T, path string, wantCommitted bool) []byte {
	t.Helper()
	raw := c6ReadFile(t, path)
	if len(raw) < replaySlotHeaderSize {
		t.Fatalf("slot %s is %d bytes, shorter than the %d-byte header", path, len(raw), replaySlotHeaderSize)
	}
	if string(raw[:len(replaySlotMagic)]) != string(replaySlotMagic[:]) {
		t.Fatalf("slot %s magic = %q, want %q", path, raw[:len(replaySlotMagic)], replaySlotMagic[:])
	}
	payloadLen := binary.LittleEndian.Uint64(raw[len(replaySlotMagic):replaySlotHeaderSize])
	if wantCommitted {
		if payloadLen == 0 {
			t.Fatalf("slot %s payloadLen = 0, want a committed payload", path)
		}
		if want := replaySlotHeaderSize + int(payloadLen); len(raw) != want {
			t.Fatalf("committed slot %s total size = %d, want %d", path, len(raw), want)
		}
		return raw[replaySlotHeaderSize:]
	}
	if payloadLen != 0 {
		t.Fatalf("slot %s payloadLen = %d, want uncommitted (0)", path, payloadLen)
	}
	if len(raw) != replaySlotHeaderSize {
		t.Fatalf("uncommitted slot %s size = %d, want exactly the %d-byte header", path, len(raw), replaySlotHeaderSize)
	}
	return nil
}

func requireP141C6SlotAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected no file at %s, stat error = %v", path, err)
	}
}

func TestP141C6SlotTerminalPublisherNewPublicationRefusesOnClosureGate(t *testing.T) {
	publisher, admission, store, requestID, outcome := p141C6SlotPublisherFixture(t)
	requestPath, err := store.requestPath(requestID)
	if err != nil {
		t.Fatal(err)
	}
	completionPath, err := store.completionPath(requestID)
	if err != nil {
		t.Fatal(err)
	}
	intentPath, err := store.terminalIntentPath(requestID)
	if err != nil {
		t.Fatal(err)
	}
	closurePath, err := store.terminalClosurePath(requestID)
	if err != nil {
		t.Fatal(err)
	}

	requestBefore := requireP141C6Slot(t, requestPath, true)
	requireP141C6Slot(t, completionPath, false)
	requireP141C6Slot(t, intentPath, false)
	requireP141C6SlotAbsent(t, closurePath)
	treeBefore := c6LTTreeSnapshot(t, store.root)
	entriesBefore, settlementsBefore := c6LTLedgerCounts(t, admission.CostLedger)
	// Sol r2 M-2 hardening: the closure gate must refuse before settlement. The
	// ledger-count and snapshot assertions below catch a write, but these hooks
	// fire on the single settlement choke point itself, so a mistaken Settle call
	// fails the test even if it left the ledger counts unchanged.
	publisher.beforeSettle = func() error {
		t.Fatal("a new terminal publication refused on the closure gate must not call Settle")
		return nil
	}
	publisher.afterSettle = func() error {
		t.Fatal("a new terminal publication refused on the closure gate must not settle")
		return nil
	}

	if _, err := publisher.PublishTerminal(context.Background(), outcome); !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("new terminal publication on the activated c6slot store must refuse, got %v", err)
	} else if want := "AgentRunner replay store publication durability unproven: terminal publication requires proven terminal closure publication durability"; err.Error() != want {
		t.Fatalf("new terminal publication refusal error = %q, want exact %q", err.Error(), want)
	}

	entriesAfter, settlementsAfter := c6LTLedgerCounts(t, admission.CostLedger)
	if entriesAfter != entriesBefore || settlementsAfter != settlementsBefore {
		t.Fatalf("a closure-gate refusal must not settle: entries %d->%d settlements %d->%d, want unchanged", entriesBefore, entriesAfter, settlementsBefore, settlementsAfter)
	}
	if _, err := admission.CostLedger.RequireOutstandingReservation(admission.RequestRecord.Request.BudgetHash); err != nil {
		t.Fatalf("the reservation must stay outstanding after the refusal: %v", err)
	}
	requestAfter := requireP141C6Slot(t, requestPath, true)
	if !bytes.Equal(requestAfter, requestBefore) {
		t.Fatal("a closure-gate refusal must not change the committed R slot bytes")
	}
	requireP141C6Slot(t, completionPath, false)
	requireP141C6Slot(t, intentPath, false)
	requireP141C6SlotAbsent(t, closurePath)
	if err := c6LTSnapshotEqual(treeBefore, c6LTTreeSnapshot(t, store.root)); err != nil {
		t.Fatalf("a new-terminal refusal must leave the replay root byte-identical: %v", err)
	}
}

func TestP141C6SlotTerminalPublisherRecoveryWithoutCRefusesOnClosureGate(t *testing.T) {
	publisher, admission, store, requestID, outcome := p141C6SlotPublisherFixture(t)
	completionPath, err := store.completionPath(requestID)
	if err != nil {
		t.Fatal(err)
	}
	intentPath, err := store.terminalIntentPath(requestID)
	if err != nil {
		t.Fatal(err)
	}
	closurePath, err := store.terminalClosurePath(requestID)
	if err != nil {
		t.Fatal(err)
	}

	intent := terminalIntentRecordFor(t, admission.RequestRecord, "completion-one")
	if decision, err := store.RecordTerminalIntent(intent); err != nil || decision != AgentRunnerTerminalIntentDecisionFirst {
		t.Fatalf("RecordTerminalIntent = decision %q err %v, want first-intent", decision, err)
	}
	intentBefore := requireP141C6Slot(t, intentPath, true)
	requireP141C6Slot(t, completionPath, false)
	requireP141C6SlotAbsent(t, closurePath)
	treeBefore := c6LTTreeSnapshot(t, store.root)
	entriesBefore, settlementsBefore := c6LTLedgerCounts(t, admission.CostLedger)
	// Sol r2 M-2 hardening: a T-only recovery refused on the closure gate must
	// never call Settle, even if a mistaken settlement left the ledger counts
	// unchanged.
	publisher.beforeSettle = func() error {
		t.Fatal("a T-only recovery refused on the closure gate must not call Settle")
		return nil
	}
	publisher.afterSettle = func() error {
		t.Fatal("a T-only recovery refused on the closure gate must not settle")
		return nil
	}

	if _, err := publisher.PublishTerminal(context.Background(), outcome); !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("T-only recovery on the activated c6slot store must refuse, got %v", err)
	} else if want := "AgentRunner replay store publication durability unproven: terminal recovery requires proven terminal closure publication durability"; err.Error() != want {
		t.Fatalf("T-only recovery refusal error = %q, want exact %q", err.Error(), want)
	}

	entriesAfter, settlementsAfter := c6LTLedgerCounts(t, admission.CostLedger)
	if entriesAfter != entriesBefore || settlementsAfter != settlementsBefore {
		t.Fatalf("a recovery closure-gate refusal must not settle: entries %d->%d settlements %d->%d, want unchanged", entriesBefore, entriesAfter, settlementsBefore, settlementsAfter)
	}
	if _, err := admission.CostLedger.RequireOutstandingReservation(admission.RequestRecord.Request.BudgetHash); err != nil {
		t.Fatalf("the reservation must stay outstanding after the refusal: %v", err)
	}
	if intentAfter := requireP141C6Slot(t, intentPath, true); !bytes.Equal(intentAfter, intentBefore) {
		t.Fatal("a recovery refusal must not change the committed T slot bytes")
	}
	requireP141C6Slot(t, completionPath, false)
	requireP141C6SlotAbsent(t, closurePath)
	if err := c6LTSnapshotEqual(treeBefore, c6LTTreeSnapshot(t, store.root)); err != nil {
		t.Fatalf("a T-only recovery refusal must only keep the already-written T slot unchanged: %v", err)
	}
}

func TestP141C6SlotTerminalPublisherRecoveryWithCRefusesOnClosureGate(t *testing.T) {
	publisher, admission, store, requestID, outcome := p141C6SlotPublisherFixture(t)
	completionPath, err := store.completionPath(requestID)
	if err != nil {
		t.Fatal(err)
	}
	intentPath, err := store.terminalIntentPath(requestID)
	if err != nil {
		t.Fatal(err)
	}
	closurePath, err := store.terminalClosurePath(requestID)
	if err != nil {
		t.Fatal(err)
	}

	intent := terminalIntentRecordFor(t, admission.RequestRecord, "completion-one")
	if decision, err := store.RecordTerminalIntent(intent); err != nil || decision != AgentRunnerTerminalIntentDecisionFirst {
		t.Fatalf("RecordTerminalIntent = decision %q err %v, want first-intent", decision, err)
	}
	if replay, err := store.RecordCompletion(admission.RequestRecord, intent.Intent.Completion); err != nil || replay {
		t.Fatalf("RecordCompletion = replay %t err %v, want a fresh C publication", replay, err)
	}
	if state, err := store.State(requestID); err != nil || state != AgentRunnerReplayStateTerminalReceiptPresent {
		t.Fatalf("state after T+C = %q err %v, want terminal-receipt-present", state, err)
	}
	intentBefore := requireP141C6Slot(t, intentPath, true)
	completionBefore := requireP141C6Slot(t, completionPath, true)
	requireP141C6SlotAbsent(t, closurePath)
	treeBefore := c6LTTreeSnapshot(t, store.root)
	entriesBefore, settlementsBefore := c6LTLedgerCounts(t, admission.CostLedger)
	// Sol r2 M-2 hardening: a T+C recovery refused on the closure gate must
	// never call Settle, even if a mistaken settlement left the ledger counts
	// unchanged.
	publisher.beforeSettle = func() error {
		t.Fatal("a T+C recovery refused on the closure gate must not call Settle")
		return nil
	}
	publisher.afterSettle = func() error {
		t.Fatal("a T+C recovery refused on the closure gate must not settle")
		return nil
	}

	if _, err := publisher.PublishTerminal(context.Background(), outcome); !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("T+C recovery on the activated c6slot store must refuse, got %v", err)
	} else if want := "AgentRunner replay store publication durability unproven: terminal recovery requires proven terminal closure publication durability"; err.Error() != want {
		t.Fatalf("T+C recovery refusal error = %q, want exact %q", err.Error(), want)
	}

	entriesAfter, settlementsAfter := c6LTLedgerCounts(t, admission.CostLedger)
	if entriesAfter != entriesBefore || settlementsAfter != settlementsBefore {
		t.Fatalf("a T+C recovery closure-gate refusal must not settle: entries %d->%d settlements %d->%d, want unchanged", entriesBefore, entriesAfter, settlementsBefore, settlementsAfter)
	}
	if _, err := admission.CostLedger.RequireOutstandingReservation(admission.RequestRecord.Request.BudgetHash); err != nil {
		t.Fatalf("the reservation must stay outstanding after the refusal: %v", err)
	}
	if intentAfter := requireP141C6Slot(t, intentPath, true); !bytes.Equal(intentAfter, intentBefore) {
		t.Fatal("a T+C recovery refusal must not change the committed T slot bytes")
	}
	if completionAfter := requireP141C6Slot(t, completionPath, true); !bytes.Equal(completionAfter, completionBefore) {
		t.Fatal("a T+C recovery refusal must not change the committed C slot bytes")
	}
	requireP141C6SlotAbsent(t, closurePath)
	if err := c6LTSnapshotEqual(treeBefore, c6LTTreeSnapshot(t, store.root)); err != nil {
		t.Fatalf("a T+C recovery refusal must leave the replay root byte-identical: %v", err)
	}
}
