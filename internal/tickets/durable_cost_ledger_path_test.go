package tickets

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larsonzh/prfrail/internal/evidence"
)

const (
	p145PathLedgerName     = "cost-ledger.json"
	p145PathHelperEnv      = "PRFRAIL_P145_PATH_HELPER"
	p145PathLedgerEnv      = "PRFRAIL_P145_PATH_LEDGER"
	p145PathReservationEnv = "PRFRAIL_P145_PATH_RESERVATION"
	p145PathBarrierEnv     = "PRFRAIL_P145_PATH_BARRIER"
	p145PathIndexEnv       = "PRFRAIL_P145_PATH_INDEX"
	p145PathHelperRun      = "^TestP145DurablePathHelperSettle$"
	p145PathExitOK         = 0
	p145PathExitSettled    = 3
)

type p145LedgerFixture struct {
	path            string
	record          CostLedgerRecord
	reservationHash string
}

// p145WriteExistingLedger writes one valid pre-existing canonical ledger at an
// arbitrary path (<root>/cost-ledger.json), mirroring the operator-created run
// ledger the production CLI binds to the durable protocol.
func p145WriteExistingLedger(t *testing.T, root string, amountMicros int64, callCap, tokenCap int) p145LedgerFixture {
	t.Helper()
	config := durableConfig(root, &amountMicros, callCap, tokenCap)
	ledger, err := NewCostLedger(config.Ledger)
	if err != nil {
		t.Fatalf("new cost ledger: %v", err)
	}
	if _, err := ledger.AppendAllocation(config.Initial); err != nil {
		t.Fatalf("append allocation: %v", err)
	}
	reservation, err := ledger.Reserve(durableReservationInput("reservation-one", "request-one", "reserve-key-one", 400, 1, 10))
	if err != nil {
		t.Fatalf("reserve: %v", err)
	}
	record, err := ledger.Snapshot()
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	canonical, err := evidence.EncodeCanonical(record)
	if err != nil {
		t.Fatalf("encode canonical: %v", err)
	}
	path := filepath.Join(root, p145PathLedgerName)
	if err := os.WriteFile(path, canonical, 0o600); err != nil {
		t.Fatalf("write existing ledger: %v", err)
	}
	return p145LedgerFixture{path: path, record: record, reservationHash: reservation.ReservationHash}
}

func p145ObservedInput(fixture p145LedgerFixture, key string, charged int64) SettlementInput {
	return SettlementInput{
		EntryID:             "settlement-" + key,
		OccurredAt:          costNow(),
		RunID:               "run-one",
		RequestID:           "request-one",
		IdempotencyKey:      key,
		ReservationHash:     fixture.reservationHash,
		Status:              CostSettlementObserved,
		ChargedAmountMicros: int64Pointer(charged),
		ProviderEvidence:    []string{costHashThree},
	}
}

func p145RequireSequencesContiguous(t *testing.T, record CostLedgerRecord) {
	t.Helper()
	for index, entry := range record.Ledger.Entries {
		var sequence int
		switch value := entry.(type) {
		case CostAllocationEntry:
			sequence = value.Sequence
		case CostReservationEntry:
			sequence = value.Sequence
		case CostSettlementEntry:
			sequence = value.Sequence
		default:
			t.Fatalf("entry %d has unexpected type %T", index, entry)
		}
		if sequence != index+1 {
			t.Fatalf("entry %d sequence = %d, want %d", index, sequence, index+1)
		}
	}
}

// T1: open an existing canonical ledger, settle once, and verify the on-disk
// bytes are canonical (UTF-8 without BOM), decodable, sequence-contiguous and
// reload to a ledger with the settlement applied.
func TestP145DurablePathOpenExistingAndSettle(t *testing.T) {
	root := t.TempDir()
	fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)
	ctx := context.Background()

	ledger, err := OpenDurableCostLedgerAt(ctx, fixture.path, fixture.record)
	if err != nil {
		t.Fatalf("open existing ledger at path: %v", err)
	}
	defer func() { _ = ledger.Close() }()
	// Path() is canonicalized from the verified handle (Windows long name,
	// resolved parent); normalize the expectation the same way so 8.3
	// ancestor spellings such as CI's RUNNER~1 compare equal.
	wantPath, err := filepath.EvalSymlinks(fixture.path)
	if err != nil {
		t.Fatalf("resolve fixture ledger path: %v", err)
	}
	if got := ledger.Path(); got != wantPath {
		t.Fatalf("ledger path = %q, want canonical %q", got, wantPath)
	}
	if got := filepath.Base(ledger.Path()); got != p145PathLedgerName {
		t.Fatalf("ledger path base = %q, want %q", got, p145PathLedgerName)
	}
	if _, statErr := os.Stat(fixture.path + ".init"); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("opening an existing ledger must not create an init marker: stat err=%v", statErr)
	}

	input := p145ObservedInput(fixture, "settle-key-one", 260)
	outcome, ack, err := ledger.Settle(ctx, input)
	if err != nil {
		t.Fatalf("settle through path-bound ledger: %v", err)
	}
	if !outcome.Appended {
		t.Fatalf("first settlement must be appended")
	}
	if outcome.EntryHash == "" {
		t.Fatalf("settlement outcome carries no entry hash")
	}
	if !ack.Valid() {
		t.Fatalf("successful settlement must carry a valid ack")
	}
	if err := ack.RequireEntry(outcome.EntryHash); err != nil {
		t.Fatalf("ack does not cover the settlement entry: %v", err)
	}
	if err := ack.RequireEntry("sha256:" + strings.Repeat("00", 32)); !errors.Is(err, ErrInvalidCostLedger) {
		t.Fatalf("ack must reject a foreign entry hash, got %v", err)
	}

	raw, err := os.ReadFile(fixture.path)
	if err != nil {
		t.Fatalf("read settled ledger: %v", err)
	}
	if bytes.HasPrefix(raw, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatalf("durable ledger bytes must not carry a UTF-8 BOM")
	}
	decoded, err := DecodeCostLedgerRecord(raw)
	if err != nil {
		t.Fatalf("decode settled ledger: %v", err)
	}
	reencoded, err := evidence.EncodeCanonical(decoded)
	if err != nil {
		t.Fatalf("re-encode settled ledger: %v", err)
	}
	if !bytes.Equal(raw, reencoded) {
		t.Fatalf("settled ledger bytes are not canonical JSON")
	}
	p145RequireSequencesContiguous(t, decoded)

	loaded, err := LoadCostLedger(decoded)
	if err != nil {
		t.Fatalf("reload settled ledger: %v", err)
	}
	counts := durableEntryCounts(t, loaded)
	if counts["allocation"] != 1 || counts["reservation"] != 1 || counts["settlement"] != 1 {
		t.Fatalf("unexpected entry counts after settle: %+v", counts)
	}
	settlement := durableSettlementEntry(t, loaded)
	if settlement.Status != CostSettlementObserved || settlement.IdempotencyKey != "settle-key-one" {
		t.Fatalf("unexpected settlement entry: %+v", settlement)
	}
	if settlement.ChargedAmountMicros == nil || *settlement.ChargedAmountMicros != 260 {
		t.Fatalf("settled amount = %v, want 260", settlement.ChargedAmountMicros)
	}
	if got := loaded.OutstandingReservations(); got != 0 {
		t.Fatalf("outstanding after settle = %d, want 0", got)
	}
	summary := loaded.Summary()
	if summary.SettledAmountMicros == nil || *summary.SettledAmountMicros != 260 {
		t.Fatalf("settled summary amount = %v, want 260", summary.SettledAmountMicros)
	}
}

// T2: a missing ledger fails closed without creating the ledger, the init
// marker or the side-car lock, and never re-issues an initial allocation.
func TestP145DurablePathMissingLedgerFailsClosed(t *testing.T) {
	ctx := context.Background()
	seedRoot := t.TempDir()
	seed := p145WriteExistingLedger(t, seedRoot, 1000, 10, 1000)

	t.Run("noLedgerNoMarker", func(t *testing.T) {
		root := t.TempDir()
		path := filepath.Join(root, p145PathLedgerName)
		_, err := OpenDurableCostLedgerAt(ctx, path, seed.record)
		if err == nil {
			t.Fatalf("missing ledger must fail closed")
		}
		if !errors.Is(err, ErrInvalidCostLedger) {
			t.Fatalf("want %v, got %v", ErrInvalidCostLedger, err)
		}
		entries, readErr := os.ReadDir(root)
		if readErr != nil {
			t.Fatalf("read dir: %v", readErr)
		}
		if len(entries) != 0 {
			t.Fatalf("missing-ledger refusal created files: %v", entries)
		}
	})

	t.Run("markerWithoutLedger", func(t *testing.T) {
		root := t.TempDir()
		path := filepath.Join(root, p145PathLedgerName)
		markerPath := path + ".init"
		markerPayload := []byte("pre-existing initialization marker\n")
		if err := os.WriteFile(markerPath, markerPayload, 0o600); err != nil {
			t.Fatalf("write marker: %v", err)
		}
		_, err := OpenDurableCostLedgerAt(ctx, path, seed.record)
		if err == nil {
			t.Fatalf("marker without ledger must fail closed")
		}
		if !errors.Is(err, ErrInvalidCostLedger) {
			t.Fatalf("want %v, got %v", ErrInvalidCostLedger, err)
		}
		if _, statErr := os.Stat(path); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("missing-ledger refusal recreated the ledger: stat err=%v", statErr)
		}
		if _, statErr := os.Stat(path + ".lock"); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("missing-ledger refusal created the side-car lock: stat err=%v", statErr)
		}
		afterMarker, readErr := os.ReadFile(markerPath)
		if readErr != nil {
			t.Fatalf("marker disappeared: %v", readErr)
		}
		if !bytes.Equal(afterMarker, markerPayload) {
			t.Fatalf("missing-ledger refusal mutated the init marker")
		}
	})

	t.Run("directoryPath", func(t *testing.T) {
		root := t.TempDir()
		dirPath := filepath.Join(root, "ledger-dir")
		if err := os.MkdirAll(dirPath, 0o700); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		_, err := OpenDurableCostLedgerAt(ctx, dirPath, seed.record)
		if !errors.Is(err, ErrInvalidCostLedger) {
			t.Fatalf("directory path: want %v, got %v", ErrInvalidCostLedger, err)
		}
		entries, readErr := os.ReadDir(dirPath)
		if readErr != nil {
			t.Fatalf("read dir: %v", readErr)
		}
		if len(entries) != 0 {
			t.Fatalf("directory refusal created files: %v", entries)
		}
	})

	t.Run("contextAndPathValidation", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), p145PathLedgerName)
		// Intentional: a nil context must be refused fail-closed. The explicit
		// variable keeps staticcheck SA1012 from flagging the rejection test.
		var nilCtx context.Context
		if _, err := OpenDurableCostLedgerAt(nilCtx, path, seed.record); !errors.Is(err, ErrInvalidCostLedger) {
			t.Fatalf("nil context: want %v, got %v", ErrInvalidCostLedger, err)
		}
		cancelled, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := OpenDurableCostLedgerAt(cancelled, path, seed.record); !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled context: want %v, got %v", context.Canceled, err)
		}
		if _, err := OpenDurableCostLedgerAt(ctx, "   ", seed.record); !errors.Is(err, ErrInvalidCostLedger) {
			t.Fatalf("blank path: want %v, got %v", ErrInvalidCostLedger, err)
		}
	})
}

// T3: the decoded record supplies the identity; a mismatch with the on-disk
// ledger is refused as identity drift and leaves the file untouched.
func TestP145DurablePathRejectsIdentityDrift(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)
	before, err := os.ReadFile(fixture.path)
	if err != nil {
		t.Fatalf("read ledger: %v", err)
	}

	t.Run("ledgerID", func(t *testing.T) {
		drifted := fixture.record
		drifted.Ledger.LedgerID = "durable-cost-ledger-other"
		_, err := OpenDurableCostLedgerAt(ctx, fixture.path, drifted)
		if err == nil {
			t.Fatalf("identity drift must be refused")
		}
		if !errors.Is(err, ErrInvalidCostLedger) || !strings.Contains(err.Error(), "identity drift") {
			t.Fatalf("want identity drift classification, got %v", err)
		}
	})

	t.Run("createdAt", func(t *testing.T) {
		drifted := fixture.record
		drifted.Ledger.CreatedAt = time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC).Format(timestampLayout)
		_, err := OpenDurableCostLedgerAt(ctx, fixture.path, drifted)
		if err == nil {
			t.Fatalf("createdAt drift must be refused")
		}
		if !errors.Is(err, ErrInvalidCostLedger) || !strings.Contains(err.Error(), "drift") {
			t.Fatalf("want drift classification, got %v", err)
		}
	})

	after, err := os.ReadFile(fixture.path)
	if err != nil {
		t.Fatalf("read ledger after drift refusal: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("identity drift refusal modified the ledger bytes")
	}
}

// T4: settling the same key with the same payload is idempotent across calls
// and across a reopen; the disk keeps exactly one settlement entry.
func TestP145DurablePathSameKeyReplayIsIdempotent(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)

	ledger, err := OpenDurableCostLedgerAt(ctx, fixture.path, fixture.record)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	input := p145ObservedInput(fixture, "settle-key-one", 260)
	first, firstAck, err := ledger.Settle(ctx, input)
	if err != nil {
		t.Fatalf("first settle: %v", err)
	}
	if !first.Appended || !firstAck.Valid() {
		t.Fatalf("first settle must append and confirm: appended=%v ack=%v", first.Appended, firstAck.Valid())
	}

	second, secondAck, err := ledger.Settle(ctx, input)
	if err != nil {
		t.Fatalf("idempotent settle must not fail: %v", err)
	}
	if second.Appended {
		t.Fatalf("idempotent settle must not append")
	}
	if second.EntryHash != first.EntryHash {
		t.Fatalf("idempotent settle hash = %q, want %q", second.EntryHash, first.EntryHash)
	}
	if !secondAck.Valid() {
		t.Fatalf("idempotent hit must be re-confirmed")
	}
	if err := secondAck.RequireEntry(first.EntryHash); err != nil {
		t.Fatalf("idempotent ack does not cover the entry: %v", err)
	}
	if err := ledger.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	reopened, err := OpenDurableCostLedgerAt(ctx, fixture.path, fixture.record)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	third, thirdAck, err := reopened.Settle(ctx, input)
	if err != nil {
		t.Fatalf("reopen replay: %v", err)
	}
	if third.Appended || third.EntryHash != first.EntryHash {
		t.Fatalf("reopen replay must hit the same entry: appended=%v hash=%q want %q", third.Appended, third.EntryHash, first.EntryHash)
	}
	if !thirdAck.Valid() {
		t.Fatalf("reopen replay must be re-confirmed")
	}
	if err := thirdAck.RequireEntry(first.EntryHash); err != nil {
		t.Fatalf("reopen ack does not cover the entry: %v", err)
	}

	loaded := reloadDurableLedger(t, fixture.path)
	if counts := durableEntryCounts(t, loaded); counts["settlement"] != 1 {
		t.Fatalf("settlement entries = %d, want 1: %+v", counts["settlement"], counts)
	}
	if got := loaded.OutstandingReservations(); got != 0 {
		t.Fatalf("outstanding after idempotent settle = %d, want 0", got)
	}
}

// T5: same key with a different payload is a settlement conflict; a different
// key for the same reservation is a reservation-already-settled refusal. Both
// reject without an ack and without mutating the ledger.
func TestP145DurablePathRejectsConflictingSettlements(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)
	ledger, err := OpenDurableCostLedgerAt(ctx, fixture.path, fixture.record)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = ledger.Close() }()

	input := p145ObservedInput(fixture, "settle-key-one", 260)
	if _, ack, err := ledger.Settle(ctx, input); err != nil || !ack.Valid() {
		t.Fatalf("seed settle: err=%v ack=%v", err, ack.Valid())
	}

	conflicting := input
	conflicting.ChargedAmountMicros = int64Pointer(300)
	if _, ack, err := ledger.Settle(ctx, conflicting); !errors.Is(err, ErrCostSettlementConflict) {
		t.Fatalf("same key different payload: want %v, got %v", ErrCostSettlementConflict, err)
	} else if ack.Valid() {
		t.Fatalf("conflicting settlement must not carry a valid ack")
	}

	other := p145ObservedInput(fixture, "settle-key-other", 200)
	if _, ack, err := ledger.Settle(ctx, other); !errors.Is(err, ErrCostReservationSettled) {
		t.Fatalf("same reservation different key: want %v, got %v", ErrCostReservationSettled, err)
	} else if ack.Valid() {
		t.Fatalf("already-settled refusal must not carry a valid ack")
	}

	loaded := reloadDurableLedger(t, fixture.path)
	if counts := durableEntryCounts(t, loaded); counts["settlement"] != 1 {
		t.Fatalf("rejected settlements mutated the ledger: %+v", counts)
	}
}

// T6: an unknown settlement ends outstanding eligibility but keeps the
// reservation charged against the shared cap across a reopen and replay.
func TestP145DurablePathUnknownSettlementSurvivesReopen(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	fixture := p145WriteExistingLedger(t, root, 1000, 3, 1000)

	ledger, err := OpenDurableCostLedgerAt(ctx, fixture.path, fixture.record)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	unknown := SettlementInput{
		EntryID:          "settlement-unknown",
		OccurredAt:       costNow(),
		RunID:            "run-one",
		RequestID:        "request-one",
		IdempotencyKey:   "settle-unknown-key",
		ReservationHash:  fixture.reservationHash,
		Status:           CostSettlementUnknown,
		ProviderEvidence: []string{costHashThree},
	}
	outcome, ack, err := ledger.Settle(ctx, unknown)
	if err != nil {
		t.Fatalf("unknown settle: %v", err)
	}
	if !ack.Valid() {
		t.Fatalf("unknown settle ack invalid")
	}
	if err := ledger.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	raw, err := os.ReadFile(fixture.path)
	if err != nil {
		t.Fatalf("read ledger: %v", err)
	}
	if !strings.Contains(string(raw), `"chargedAmountMicros":null`) {
		t.Fatalf("unknown settlement must serialize chargedAmountMicros as null")
	}

	reopened, err := OpenDurableCostLedgerAt(ctx, fixture.path, fixture.record)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()

	replay, replayAck, err := reopened.Settle(ctx, unknown)
	if err != nil {
		t.Fatalf("unknown replay after reopen: %v", err)
	}
	if replay.Appended || replay.EntryHash != outcome.EntryHash {
		t.Fatalf("unknown replay must hit the stored entry: appended=%v hash=%q want %q", replay.Appended, replay.EntryHash, outcome.EntryHash)
	}
	if !replayAck.Valid() {
		t.Fatalf("unknown replay must be re-confirmed")
	}

	loaded := reloadDurableLedger(t, fixture.path)
	if got := loaded.OutstandingReservations(); got != 0 {
		t.Fatalf("outstanding after unknown = %d, want 0", got)
	}
	if got := loaded.UnknownHoldReservations(); got != 1 {
		t.Fatalf("unknown hold after reopen = %d, want 1", got)
	}
	if got := durableUnknownAmount(t, loaded); got != 400 {
		t.Fatalf("unknown reserved amount = %d, want 400", got)
	}
	if _, err := reopened.RequireOutstandingReservation(ctx, fixture.reservationHash); !errors.Is(err, ErrCostReservationSettled) {
		t.Fatalf("unknown settlement must end outstanding eligibility, got %v", err)
	}

	if _, ack, err := reopened.Reserve(ctx, durableReservationInput("reservation-two", "request-two", "reserve-key-two", 700, 1, 10)); !errors.Is(err, ErrCostSharedCapExceeded) {
		t.Fatalf("unknown hold must still consume the shared cap, got %v (ack valid=%v)", err, ack.Valid())
	}
	if _, ack, err := reopened.Reserve(ctx, durableReservationInput("reservation-three", "request-three", "reserve-key-three", 600, 1, 10)); err != nil || !ack.Valid() {
		t.Fatalf("reservation within the remaining cap must succeed: err=%v ack=%v", err, ack.Valid())
	}
}

// T7: commit fault injection covers all three outcome states, every failure
// rejects the ack and never removes an already visible snapshot.
func TestP145DurablePathCommitFaultsRejectAckAndKeepSnapshot(t *testing.T) {
	ctx := context.Background()

	t.Run("writeUncommitted", func(t *testing.T) {
		root := t.TempDir()
		fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)
		ledger, err := OpenDurableCostLedgerAt(ctx, fixture.path, fixture.record)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		defer func() { _ = ledger.Close() }()
		before, err := os.ReadFile(fixture.path)
		if err != nil {
			t.Fatalf("read before: %v", err)
		}
		injected := errors.New("injected write fault")
		ledger.commitFault = func(stage string) error {
			if stage == StageWrite {
				return injected
			}
			return nil
		}
		input := p145ObservedInput(fixture, "settle-fault-write", 100)
		_, ack, err := ledger.Settle(ctx, input)
		if err == nil {
			t.Fatalf("write fault must be reported")
		}
		if !errors.Is(err, ErrDurableNotCommitted) || !errors.Is(err, injected) {
			t.Fatalf("want %v wrapping %v, got %v", ErrDurableNotCommitted, injected, err)
		}
		if errors.Is(err, ErrDurableVisibleUnconfirmed) || errors.Is(err, ErrDurableOutcomeUnknown) {
			t.Fatalf("provably uncommitted failure misclassified: %v", err)
		}
		if ack.Valid() {
			t.Fatalf("faulted commit must not carry a valid ack")
		}
		if got := len(ledger.confirmed); got != 2 {
			t.Fatalf("confirmed prefix advanced on uncommitted failure: %d, want 2", got)
		}
		after, err := os.ReadFile(fixture.path)
		if err != nil {
			t.Fatalf("read after: %v", err)
		}
		if !bytes.Equal(before, after) {
			t.Fatalf("uncommitted failure mutated the canonical bytes")
		}

		ledger.commitFault = nil
		retry, retryAck, err := ledger.Settle(ctx, input)
		if err != nil {
			t.Fatalf("retry after uncommitted failure: %v", err)
		}
		if !retry.Appended || !retryAck.Valid() {
			t.Fatalf("retry must append and confirm: appended=%v ack=%v", retry.Appended, retryAck.Valid())
		}
	})

	t.Run("renameUncertain", func(t *testing.T) {
		root := t.TempDir()
		fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)
		ledger, err := OpenDurableCostLedgerAt(ctx, fixture.path, fixture.record)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		defer func() { _ = ledger.Close() }()
		injected := errors.New("injected rename fault")
		tampered := []byte("{not-a-ledger}")
		ledger.commitFault = func(stage string) error {
			if stage != StageRename {
				return nil
			}
			if err := os.WriteFile(fixture.path, tampered, 0o600); err != nil {
				return err
			}
			return injected
		}
		_, ack, err := ledger.Settle(ctx, p145ObservedInput(fixture, "settle-fault-rename-unknown", 100))
		if err == nil {
			t.Fatalf("rename fault must be reported")
		}
		if !errors.Is(err, ErrDurableOutcomeUnknown) || !errors.Is(err, ErrDurableNotCommitted) || !errors.Is(err, injected) {
			t.Fatalf("want %v wrapping %v, got %v", ErrDurableOutcomeUnknown, injected, err)
		}
		if ack.Valid() {
			t.Fatalf("unknown-outcome commit must not carry a valid ack")
		}
		after, err := os.ReadFile(fixture.path)
		if err != nil {
			t.Fatalf("visible snapshot was removed after unknown outcome: %v", err)
		}
		if !bytes.Equal(tampered, after) {
			t.Fatalf("unknown-outcome path removed or rewrote the visible snapshot")
		}
	})

	t.Run("renameTargetVisible", func(t *testing.T) {
		root := t.TempDir()
		fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)
		input := p145ObservedInput(fixture, "settle-fault-rename-visible", 100)
		model, err := LoadCostLedger(fixture.record)
		if err != nil {
			t.Fatalf("load model: %v", err)
		}
		if _, err := model.Settle(input); err != nil {
			t.Fatalf("model settle: %v", err)
		}
		expectedSnapshot, err := model.Snapshot()
		if err != nil {
			t.Fatalf("model snapshot: %v", err)
		}
		expectedPayload, err := evidence.EncodeCanonical(expectedSnapshot)
		if err != nil {
			t.Fatalf("encode expected snapshot: %v", err)
		}

		ledger, err := OpenDurableCostLedgerAt(ctx, fixture.path, fixture.record)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		defer func() { _ = ledger.Close() }()
		injected := errors.New("injected rename fault with visible target")
		ledger.commitFault = func(stage string) error {
			if stage != StageRename {
				return nil
			}
			if err := os.WriteFile(fixture.path, expectedPayload, 0o600); err != nil {
				return err
			}
			return injected
		}
		_, ack, err := ledger.Settle(ctx, input)
		if err == nil {
			t.Fatalf("rename fault must be reported")
		}
		if !errors.Is(err, ErrDurableVisibleUnconfirmed) || !errors.Is(err, ErrDurableNotCommitted) || !errors.Is(err, injected) {
			t.Fatalf("want %v wrapping %v, got %v", ErrDurableVisibleUnconfirmed, injected, err)
		}
		if ack.Valid() {
			t.Fatalf("visible-unconfirmed commit must not carry a valid ack")
		}
		if got := len(ledger.confirmed); got != 2 {
			t.Fatalf("confirmed prefix advanced on visible-unconfirmed commit: %d, want 2", got)
		}
		loaded := reloadDurableLedger(t, fixture.path)
		if counts := durableEntryCounts(t, loaded); counts["settlement"] != 1 {
			t.Fatalf("visible-unconfirmed snapshot must stay visible: %+v", counts)
		}
	})

	t.Run("dirBarrierVisibleUnconfirmed", func(t *testing.T) {
		root := t.TempDir()
		fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)
		ledger, err := OpenDurableCostLedgerAt(ctx, fixture.path, fixture.record)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		defer func() { _ = ledger.Close() }()
		before, err := os.ReadFile(fixture.path)
		if err != nil {
			t.Fatalf("read before: %v", err)
		}
		injected := errors.New("injected dir barrier fault")
		ledger.commitFault = func(stage string) error {
			if stage == StageDirBarrier {
				return injected
			}
			return nil
		}
		input := p145ObservedInput(fixture, "settle-fault-barrier", 100)
		outcome, ack, err := ledger.Settle(ctx, input)
		if err == nil {
			t.Fatalf("dir barrier fault must be reported")
		}
		if !errors.Is(err, ErrDurableVisibleUnconfirmed) || !errors.Is(err, ErrDurableNotCommitted) || !errors.Is(err, injected) {
			t.Fatalf("want %v wrapping %v, got %v", ErrDurableVisibleUnconfirmed, injected, err)
		}
		if ack.Valid() {
			t.Fatalf("visible-unconfirmed commit must not carry a valid ack")
		}
		if got := len(ledger.confirmed); got != 2 {
			t.Fatalf("confirmed prefix advanced on visible-unconfirmed commit: %d, want 2", got)
		}
		after, err := os.ReadFile(fixture.path)
		if err != nil {
			t.Fatalf("read after visible-unconfirmed commit: %v", err)
		}
		if bytes.Equal(before, after) {
			t.Fatalf("visible-unconfirmed commit must leave the new snapshot on disk")
		}
		decoded, err := DecodeCostLedgerRecord(after)
		if err != nil {
			t.Fatalf("visible snapshot must stay decodable: %v", err)
		}
		p145RequireSequencesContiguous(t, decoded)
		loaded, err := LoadCostLedger(decoded)
		if err != nil {
			t.Fatalf("visible snapshot must stay loadable: %v", err)
		}
		if counts := durableEntryCounts(t, loaded); counts["settlement"] != 1 {
			t.Fatalf("visible snapshot must contain the settlement: %+v", counts)
		}

		ledger.commitFault = nil
		retry, retryAck, err := ledger.Settle(ctx, input)
		if err != nil {
			t.Fatalf("replay after visible-unconfirmed: %v", err)
		}
		if retry.Appended {
			t.Fatalf("replay after visible-unconfirmed must not append a second entry")
		}
		if outcome.EntryHash != "" && retry.EntryHash != outcome.EntryHash {
			t.Fatalf("replay hash = %q, want %q", retry.EntryHash, outcome.EntryHash)
		}
		if !retryAck.Valid() {
			t.Fatalf("replay after visible-unconfirmed must re-confirm")
		}
		if err := retryAck.RequireEntry(retry.EntryHash); err != nil {
			t.Fatalf("re-confirmed ack does not cover the entry: %v", err)
		}
		if got := len(ledger.confirmed); got != 3 {
			t.Fatalf("confirmed prefix after re-confirmation = %d, want 3", got)
		}
		if counts := durableEntryCounts(t, reloadDurableLedger(t, fixture.path)); counts["settlement"] != 1 {
			t.Fatalf("re-confirmation must keep exactly one settlement: %+v", counts)
		}
	})
}

// TestP145DurablePathHelperSettle is the child process used by the concurrent
// settlement test. It must stay behind the environment switch so a normal run
// skips it.
func TestP145DurablePathHelperSettle(t *testing.T) {
	if os.Getenv(p145PathHelperEnv) != "settle" {
		t.Skip("helper process only")
	}
	path := os.Getenv(p145PathLedgerEnv)
	barrier := os.Getenv(p145PathBarrierEnv)
	index := os.Getenv(p145PathIndexEnv)
	reservationHash := os.Getenv(p145PathReservationEnv)

	rawBarrier, err := os.ReadFile(barrier)
	if err != nil {
		os.Exit(11)
	}
	deadlineNanos, err := strconv.ParseInt(strings.TrimSpace(string(rawBarrier)), 10, 64)
	if err != nil {
		os.Exit(11)
	}
	rawLedger, err := os.ReadFile(path)
	if err != nil {
		os.Exit(12)
	}
	record, err := DecodeCostLedgerRecord(rawLedger)
	if err != nil {
		os.Exit(12)
	}
	ledger, err := OpenDurableCostLedgerAt(context.Background(), path, record)
	if err != nil {
		os.Exit(13)
	}

	target := time.Unix(0, deadlineNanos)
	for time.Now().Before(target) {
		time.Sleep(2 * time.Millisecond)
	}
	input := SettlementInput{
		EntryID:             "settlement-race-" + index,
		OccurredAt:          costNow(),
		RunID:               "run-one",
		RequestID:           "request-one",
		IdempotencyKey:      "settle-race-" + index,
		ReservationHash:     reservationHash,
		Status:              CostSettlementObserved,
		ChargedAmountMicros: int64Pointer(200),
		ProviderEvidence:    []string{costHashThree},
	}
	outcome, ack, err := ledger.Settle(context.Background(), input)
	if err != nil {
		if errors.Is(err, ErrCostReservationSettled) {
			os.Exit(p145PathExitSettled)
		}
		os.Exit(14)
	}
	if !ack.Valid() {
		os.Exit(15)
	}
	if err := ack.RequireEntry(outcome.EntryHash); err != nil {
		os.Exit(16)
	}
	if err := ledger.Close(); err != nil {
		os.Exit(17)
	}
	os.Exit(p145PathExitOK)
}

// T8: two real processes settle the same reservation on one path-bound ledger;
// exactly one may win and the durable ledger holds a single settlement.
func TestP145DurablePathConcurrentProcessSettleSingleWinner(t *testing.T) {
	root := t.TempDir()
	fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)
	barrier := filepath.Join(root, "p145-settle.barrier")
	deadline := time.Now().Add(1500 * time.Millisecond).UnixNano()
	if err := os.WriteFile(barrier, []byte(strconv.FormatInt(deadline, 10)), 0o600); err != nil {
		t.Fatalf("write barrier: %v", err)
	}

	cmds := make([]*exec.Cmd, 0, 2)
	for index := 0; index < 2; index++ {
		cmd := exec.Command(os.Args[0], "-test.run="+p145PathHelperRun)
		cmd.Env = append(os.Environ(),
			p145PathHelperEnv+"=settle",
			p145PathLedgerEnv+"="+fixture.path,
			p145PathReservationEnv+"="+fixture.reservationHash,
			p145PathBarrierEnv+"="+barrier,
			p145PathIndexEnv+"="+strconv.Itoa(index),
		)
		if err := cmd.Start(); err != nil {
			t.Fatalf("start helper %d: %v", index, err)
		}
		cmds = append(cmds, cmd)
	}

	codes := make([]int, len(cmds))
	for index, cmd := range cmds {
		err := cmd.Wait()
		if err == nil {
			codes[index] = p145PathExitOK
			continue
		}
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("helper %d did not exit normally: %v", index, err)
		}
		codes[index] = exitErr.ExitCode()
	}

	winners, settled := 0, 0
	for _, code := range codes {
		switch code {
		case p145PathExitOK:
			winners++
		case p145PathExitSettled:
			settled++
		}
	}
	if winners != 1 || settled != 1 {
		t.Fatalf("want exactly one winner and one already-settled refusal, got exit codes %v", codes)
	}

	loaded := reloadDurableLedger(t, fixture.path)
	counts := durableEntryCounts(t, loaded)
	if counts["allocation"] != 1 || counts["reservation"] != 1 || counts["settlement"] != 1 {
		t.Fatalf("duplicate or missing entries after race: %+v", counts)
	}
	if got := loaded.OutstandingReservations(); got != 0 {
		t.Fatalf("outstanding after race = %d, want 0", got)
	}
	summary := loaded.Summary()
	if summary.SettledAmountMicros == nil || *summary.SettledAmountMicros != 200 {
		t.Fatalf("settled amount after race = %v, want 200", summary.SettledAmountMicros)
	}
}

// T9: the side-car lock file and a pre-existing init marker stay the same
// files across commits, and opening an existing ledger never mints an init
// marker or leaves temporary files behind.
func TestP145DurablePathLockAndInitMarkerStayStable(t *testing.T) {
	ctx := context.Background()

	t.Run("markerAndLockStableAcrossCommit", func(t *testing.T) {
		root := t.TempDir()
		fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)
		markerPath := fixture.path + ".init"
		markerPayload := []byte("pre-existing initialization marker\n")
		if err := os.WriteFile(markerPath, markerPayload, 0o600); err != nil {
			t.Fatalf("plant marker: %v", err)
		}
		markerBefore, err := os.Stat(markerPath)
		if err != nil {
			t.Fatalf("stat marker before: %v", err)
		}

		ledger, err := OpenDurableCostLedgerAt(ctx, fixture.path, fixture.record)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		defer func() { _ = ledger.Close() }()
		lockInfoBefore, err := os.Stat(fixture.path + ".lock")
		if err != nil {
			t.Fatalf("stat lock file after open: %v", err)
		}
		if _, ack, err := ledger.Settle(ctx, p145ObservedInput(fixture, "settle-lock-stable", 150)); err != nil || !ack.Valid() {
			t.Fatalf("settle: err=%v ack=%v", err, ack.Valid())
		}
		lockInfoAfter, err := os.Stat(fixture.path + ".lock")
		if err != nil {
			t.Fatalf("lock file disappeared after commit: %v", err)
		}
		if !os.SameFile(lockInfoBefore, lockInfoAfter) {
			t.Fatalf("lock file identity changed across commit")
		}
		markerAfter, err := os.Stat(markerPath)
		if err != nil {
			t.Fatalf("marker disappeared after commit: %v", err)
		}
		if !os.SameFile(markerBefore, markerAfter) {
			t.Fatalf("init marker identity changed across commit")
		}
		markerBytes, err := os.ReadFile(markerPath)
		if err != nil {
			t.Fatalf("read marker: %v", err)
		}
		if !bytes.Equal(markerBytes, markerPayload) {
			t.Fatalf("init marker content changed across commit")
		}
		entries, err := os.ReadDir(root)
		if err != nil {
			t.Fatalf("read dir: %v", err)
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".cost-ledger-") && strings.HasSuffix(entry.Name(), ".tmp") {
				t.Fatalf("temporary snapshot file left behind: %s", entry.Name())
			}
		}
	})

	t.Run("noInitMarkerCreated", func(t *testing.T) {
		root := t.TempDir()
		fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)
		ledger, err := OpenDurableCostLedgerAt(ctx, fixture.path, fixture.record)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		defer func() { _ = ledger.Close() }()
		if _, ack, err := ledger.Settle(ctx, p145ObservedInput(fixture, "settle-no-marker", 150)); err != nil || !ack.Valid() {
			t.Fatalf("settle: err=%v ack=%v", err, ack.Valid())
		}
		if _, statErr := os.Stat(fixture.path + ".init"); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("opening an existing ledger must never create an init marker: stat err=%v", statErr)
		}
	})
}

// T10: a ledger that vanishes between the pre-check and the locked open must
// never fall into bootstrap's create branch. The exists-only locked path fails
// closed with ErrInvalidCostLedger, writes no init marker, recreates no ledger
// and leaves no confirmed state behind.
func TestP145DurablePathMissingAfterPrecheckNeverBootstraps(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)

	identity, err := durableLedgerIdentityFromRecord(fixture.record)
	if err != nil {
		t.Fatalf("identity from record: %v", err)
	}
	if err := os.Remove(fixture.path); err != nil {
		t.Fatalf("remove ledger before locked open: %v", err)
	}
	ledger := &DurableCostLedger{
		root:        root,
		path:        fixture.path,
		lockPath:    fixture.path + ".lock",
		identity:    identity,
		initial:     AllocationInput{},
		commitFault: nil,
	}

	err = ledger.run(ctx, ledger.openExistingLocked)
	if err == nil {
		t.Fatalf("missing ledger must fail closed")
	}
	if !errors.Is(err, ErrInvalidCostLedger) {
		t.Fatalf("want %v, got %v", ErrInvalidCostLedger, err)
	}
	if _, statErr := os.Stat(fixture.path + ".init"); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("exists-only open must never create an init marker: stat err=%v", statErr)
	}
	if _, statErr := os.Stat(fixture.path); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("exists-only open must never recreate the ledger: stat err=%v", statErr)
	}
	if ledger.confirmedModel != nil || len(ledger.confirmed) != 0 {
		t.Fatalf("failed exists-only open must leave no confirmed state: model=%v entries=%d", ledger.confirmedModel, len(ledger.confirmed))
	}
}

// T11: a relative ledger path is resolved to an absolute canonical path before
// any use. Path() reports the absolute path and the bound ledger can settle.
// The process working directory is restored before the test returns.
func TestP145DurablePathRelativePathResolvesAbsolute(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)

	previousDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}
	defer func() {
		if restoreErr := os.Chdir(previousDir); restoreErr != nil {
			t.Fatalf("restore working directory: %v", restoreErr)
		}
	}()
	if err := os.Chdir(root); err != nil {
		t.Fatalf("chdir to ledger root: %v", err)
	}

	ledger, err := OpenDurableCostLedgerAt(ctx, p145PathLedgerName, fixture.record)
	if err != nil {
		t.Fatalf("open relative ledger path: %v", err)
	}
	defer func() { _ = ledger.Close() }()

	gotPath := ledger.Path()
	if !filepath.IsAbs(gotPath) {
		t.Fatalf("relative ledger input must resolve to an absolute path, got %q", gotPath)
	}
	if filepath.Base(gotPath) != p145PathLedgerName {
		t.Fatalf("resolved ledger path = %q, want base %q", gotPath, p145PathLedgerName)
	}
	gotInfo, err := os.Stat(gotPath)
	if err != nil {
		t.Fatalf("stat resolved ledger path: %v", err)
	}
	wantInfo, err := os.Stat(fixture.path)
	if err != nil {
		t.Fatalf("stat fixture ledger path: %v", err)
	}
	if !os.SameFile(gotInfo, wantInfo) {
		t.Fatalf("resolved ledger path %q does not name the fixture ledger %q", gotPath, fixture.path)
	}

	outcome, ack, err := ledger.Settle(ctx, p145ObservedInput(fixture, "settle-relative-path", 180))
	if err != nil {
		t.Fatalf("settle through relative-path ledger: %v", err)
	}
	if !outcome.Appended || !ack.Valid() {
		t.Fatalf("relative-path settlement must append and confirm: appended=%v ack=%v", outcome.Appended, ack.Valid())
	}
}

// T12: a symbolic link in the final path component is refused with
// ErrInvalidCostLedger instead of being silently followed, so a symlink alias
// cannot split the scope lock; no side-car lock is created. Platforms where
// creating a symlink is unsupported or denied skip.
func TestP145DurablePathSymlinkRejected(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)
	linkPath := filepath.Join(root, "ledger-alias.json")
	if err := os.Symlink(fixture.path, linkPath); err != nil {
		t.Skipf("creating a symbolic link is not supported here: %v", err)
	}

	ledger, err := OpenDurableCostLedgerAt(ctx, linkPath, fixture.record)
	if err == nil {
		_ = ledger.Close()
		t.Fatalf("symbolic link ledger path must be refused")
	}
	if !errors.Is(err, ErrInvalidCostLedger) {
		t.Fatalf("symbolic link path: want %v, got %v", ErrInvalidCostLedger, err)
	}
	if !strings.Contains(err.Error(), "symbolic link") {
		t.Fatalf("symbolic link refusal should name the reason, got %v", err)
	}
	for _, lockPath := range []string{linkPath + ".lock", fixture.path + ".lock"} {
		if _, statErr := os.Stat(lockPath); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("symlink refusal must not create a side-car lock at %q: stat err=%v", lockPath, statErr)
		}
	}
}

// T13: reaching the same ledger through a symlinked parent directory shares
// the lock derived from the EvalSymlinks realpath (no second lock file), and
// Path() reports that resolved realpath so reads, replaces and locks are all
// bound to one path. Platforms where creating a directory symlink is
// unsupported or denied skip.
func TestP145DurablePathParentSymlinkAliasSharesLock(t *testing.T) {
	ctx := context.Background()
	outer := t.TempDir()
	realDir := filepath.Join(outer, "real")
	if err := os.MkdirAll(realDir, 0o700); err != nil {
		t.Fatalf("mkdir real dir: %v", err)
	}
	fixture := p145WriteExistingLedger(t, realDir, 1000, 10, 1000)
	aliasDir := filepath.Join(outer, "alias")
	if err := os.Symlink(realDir, aliasDir); err != nil {
		t.Skipf("creating a directory symbolic link is not supported here: %v", err)
	}
	aliasPath := filepath.Join(aliasDir, p145PathLedgerName)
	resolvedPath, err := filepath.EvalSymlinks(aliasPath)
	if err != nil {
		t.Fatalf("resolve alias path: %v", err)
	}

	ledger, err := OpenDurableCostLedgerAt(ctx, aliasPath, fixture.record)
	if err != nil {
		t.Fatalf("open ledger through parent symlink alias: %v", err)
	}
	defer func() { _ = ledger.Close() }()

	if got := ledger.Path(); got != resolvedPath {
		t.Fatalf("alias ledger Path() = %q, want resolved realpath %q", got, resolvedPath)
	}
	resolvedDir, err := filepath.EvalSymlinks(realDir)
	if err != nil {
		t.Fatalf("resolve real dir: %v", err)
	}
	realLockPath := resolvedPath + ".lock"
	if _, statErr := os.Stat(realLockPath); statErr != nil {
		t.Fatalf("lock file must exist at the real path %q: %v", realLockPath, statErr)
	}
	entries, err := os.ReadDir(resolvedDir)
	if err != nil {
		t.Fatalf("read real dir: %v", err)
	}
	lockCount := 0
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".lock") {
			lockCount++
		}
	}
	if lockCount != 1 {
		t.Fatalf("parent alias must share one lock file, found %d in %q", lockCount, resolvedDir)
	}

	outcome, ack, err := ledger.Settle(ctx, p145ObservedInput(fixture, "settle-parent-alias", 170))
	if err != nil {
		t.Fatalf("settle through parent symlink alias: %v", err)
	}
	if !outcome.Appended || !ack.Valid() {
		t.Fatalf("alias settlement must append and confirm: appended=%v ack=%v", outcome.Appended, ack.Valid())
	}
	if err := ledger.Close(); err != nil {
		t.Fatalf("close alias ledger: %v", err)
	}

	reopened, err := OpenDurableCostLedgerAt(ctx, fixture.path, fixture.record)
	if err != nil {
		t.Fatalf("reopen ledger through real path after alias settle: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	replay, replayAck, err := reopened.Settle(ctx, p145ObservedInput(fixture, "settle-parent-alias", 170))
	if err != nil {
		t.Fatalf("replay through real path after alias settle: %v", err)
	}
	if replay.Appended || !replayAck.Valid() {
		t.Fatalf("real-path replay must hit the alias settlement: appended=%v ack=%v", replay.Appended, replayAck.Valid())
	}
}

// T15: a hard-link alias of the ledger is refused before any lock or marker is
// created. Both the durable open and the safe read entry point fail closed
// with ErrInvalidCostLedger. Platforms where creating a hard link is
// unsupported or denied skip.
func TestP145DurablePathHardlinkRejected(t *testing.T) {
	ctx := context.Background()
	fixture := p145WriteExistingLedger(t, t.TempDir(), 1000, 10, 1000)
	aliasRoot := t.TempDir()
	aliasPath := filepath.Join(aliasRoot, p145PathLedgerName)
	if err := os.Link(fixture.path, aliasPath); err != nil {
		t.Skipf("creating a hard link is not supported here: %v", err)
	}

	if _, err := ReadDurableCostLedgerAt(aliasPath); err == nil {
		t.Fatalf("hard-linked ledger path must be refused by ReadDurableCostLedgerAt")
	} else if !errors.Is(err, ErrInvalidCostLedger) || !strings.Contains(err.Error(), "hard links") {
		t.Fatalf("hard-linked read: want %v naming hard links, got %v", ErrInvalidCostLedger, err)
	}

	ledger, err := OpenDurableCostLedgerAt(ctx, aliasPath, fixture.record)
	if err == nil {
		_ = ledger.Close()
		t.Fatalf("hard-linked ledger path must be refused by OpenDurableCostLedgerAt")
	}
	if !errors.Is(err, ErrInvalidCostLedger) || !strings.Contains(err.Error(), "hard links") {
		t.Fatalf("hard-linked open: want %v naming hard links, got %v", ErrInvalidCostLedger, err)
	}
	for _, rejectedPath := range []string{aliasPath, fixture.path} {
		for _, suffix := range []string{".lock", ".init"} {
			if _, statErr := os.Stat(rejectedPath + suffix); !errors.Is(statErr, os.ErrNotExist) {
				t.Fatalf("hard-link refusal must not create %q: stat err=%v", rejectedPath+suffix, statErr)
			}
		}
	}
	entries, err := os.ReadDir(aliasRoot)
	if err != nil {
		t.Fatalf("read alias directory: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != p145PathLedgerName {
		t.Fatalf("hard-link refusal created side-car files in %q: %v", aliasRoot, entries)
	}
}

// T16: ReadDurableCostLedgerAt decodes a valid canonical ledger exactly like
// DecodeCostLedgerRecord and refuses missing paths, symbolic links and
// directories before any open that could block or follow an alias.
func TestP145ReadDurableCostLedgerAt(t *testing.T) {
	root := t.TempDir()
	fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)

	record, err := ReadDurableCostLedgerAt(fixture.path)
	if err != nil {
		t.Fatalf("read valid ledger: %v", err)
	}
	raw, err := os.ReadFile(fixture.path)
	if err != nil {
		t.Fatalf("read raw ledger: %v", err)
	}
	decoded, err := DecodeCostLedgerRecord(raw)
	if err != nil {
		t.Fatalf("decode raw ledger: %v", err)
	}
	gotCanonical, err := evidence.EncodeCanonical(record)
	if err != nil {
		t.Fatalf("encode read record: %v", err)
	}
	wantCanonical, err := evidence.EncodeCanonical(decoded)
	if err != nil {
		t.Fatalf("encode decoded record: %v", err)
	}
	if !bytes.Equal(gotCanonical, wantCanonical) {
		t.Fatalf("ReadDurableCostLedgerAt record differs from DecodeCostLedgerRecord")
	}
	if _, err := LoadCostLedger(record); err != nil {
		t.Fatalf("read record must load as a cost ledger: %v", err)
	}

	t.Run("missing", func(t *testing.T) {
		missingPath := filepath.Join(t.TempDir(), p145PathLedgerName)
		_, err := ReadDurableCostLedgerAt(missingPath)
		if !errors.Is(err, ErrInvalidCostLedger) || !strings.Contains(err.Error(), "pre-existing ledger") {
			t.Fatalf("missing ledger: want %v with pre-existing ledger, got %v", ErrInvalidCostLedger, err)
		}
	})

	t.Run("symlink", func(t *testing.T) {
		linkPath := filepath.Join(t.TempDir(), "ledger-alias.json")
		if err := os.Symlink(fixture.path, linkPath); err != nil {
			t.Skipf("creating a symbolic link is not supported here: %v", err)
		}
		_, err := ReadDurableCostLedgerAt(linkPath)
		if !errors.Is(err, ErrInvalidCostLedger) || !strings.Contains(err.Error(), "symbolic link") {
			t.Fatalf("symlink ledger: want %v naming symbolic link, got %v", ErrInvalidCostLedger, err)
		}
	})

	t.Run("directory", func(t *testing.T) {
		dirPath := filepath.Join(t.TempDir(), "ledger-dir")
		if err := os.MkdirAll(dirPath, 0o700); err != nil {
			t.Fatalf("mkdir ledger dir: %v", err)
		}
		_, err := ReadDurableCostLedgerAt(dirPath)
		if !errors.Is(err, ErrInvalidCostLedger) || !strings.Contains(err.Error(), "regular file") {
			t.Fatalf("directory ledger: want %v naming regular file, got %v", ErrInvalidCostLedger, err)
		}
	})

	t.Run("hardlink", func(t *testing.T) {
		aliasPath := filepath.Join(t.TempDir(), p145PathLedgerName)
		if err := os.Link(fixture.path, aliasPath); err != nil {
			t.Skipf("creating a hard link is not supported here: %v", err)
		}
		t.Cleanup(func() { _ = os.Remove(aliasPath) })
		before, err := os.ReadFile(fixture.path)
		if err != nil {
			t.Fatalf("read ledger before hard-link refusal: %v", err)
		}
		_, err = ReadDurableCostLedgerAt(aliasPath)
		if !errors.Is(err, ErrInvalidCostLedger) || !strings.Contains(err.Error(), "hard links") {
			t.Fatalf("hard-link ledger: want %v naming hard links, got %v", ErrInvalidCostLedger, err)
		}
		after, err := os.ReadFile(fixture.path)
		if err != nil {
			t.Fatalf("read ledger after hard-link refusal: %v", err)
		}
		if !bytes.Equal(before, after) {
			t.Fatalf("hard-link read refusal mutated the ledger bytes")
		}
		for _, sidecar := range []string{aliasPath + ".lock", aliasPath + ".init", fixture.path + ".lock", fixture.path + ".init"} {
			if _, statErr := os.Stat(sidecar); !errors.Is(statErr, os.ErrNotExist) {
				t.Fatalf("hard-link read refusal must not create %q: stat err=%v", sidecar, statErr)
			}
		}
	})
}

// TestP145DurableCostLedgerHandleLinkCountReadsOpenedHandle proves the
// hard-link gate reads the link count from the same opened no-follow handle
// (fstat / GetFileInformationByHandle) rather than re-opening the path: one
// open reports 1, the very same open handle reports 2 once a hard link is
// created while it stays open, and the safe read entry refuses the aliased
// path without mutating bytes or creating side-car files. It needs no symlink
// privilege and runs wherever os.Link is supported.
func TestP145DurableCostLedgerHandleLinkCountReadsOpenedHandle(t *testing.T) {
	fixture := p145WriteExistingLedger(t, t.TempDir(), 1000, 10, 1000)

	file, err := openDurableCostLedgerFile(fixture.path)
	if err != nil {
		t.Fatalf("open singly-linked ledger handle: %v", err)
	}
	links, linkErr := durableCostLedgerHandleLinkCount(file)
	if linkErr != nil {
		_ = file.Close()
		t.Fatalf("singly-linked handle link count: %v", linkErr)
	}
	if links != 1 {
		_ = file.Close()
		t.Fatalf("singly-linked ledger handle link count = %d, want 1", links)
	}

	aliasPath := filepath.Join(t.TempDir(), p145PathLedgerName)
	if err := os.Link(fixture.path, aliasPath); err != nil {
		_ = file.Close()
		t.Skipf("creating a hard link is not supported here: %v", err)
	}
	t.Cleanup(func() { _ = os.Remove(aliasPath) })
	before, err := os.ReadFile(fixture.path)
	if err != nil {
		_ = file.Close()
		t.Fatalf("read ledger before same-handle link recheck: %v", err)
	}

	links, linkErr = durableCostLedgerHandleLinkCount(file)
	if linkErr != nil {
		_ = file.Close()
		t.Fatalf("same-handle link count after hard link: %v", linkErr)
	}
	if links != 2 {
		_ = file.Close()
		t.Fatalf("same open handle link count = %d, want 2 after the hard link", links)
	}
	if closeErr := file.Close(); closeErr != nil {
		t.Fatalf("close ledger handle: %v", closeErr)
	}

	if _, err := ReadDurableCostLedgerAt(aliasPath); err == nil {
		t.Fatalf("hard-linked ledger path must be refused by ReadDurableCostLedgerAt")
	} else if !errors.Is(err, ErrInvalidCostLedger) || !strings.Contains(err.Error(), "hard links") {
		t.Fatalf("hard-linked read: want %v naming hard links, got %v", ErrInvalidCostLedger, err)
	}
	after, err := os.ReadFile(fixture.path)
	if err != nil {
		t.Fatalf("read ledger after hard-link read refusal: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("hard-link read refusal mutated the ledger bytes")
	}
	for _, sidecar := range []string{aliasPath + ".lock", aliasPath + ".init", fixture.path + ".lock", fixture.path + ".init"} {
		if _, statErr := os.Stat(sidecar); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("hard-link read refusal must not create %q: stat err=%v", sidecar, statErr)
		}
	}
}

// TestP145DurablePathPublicOpenRefusesMissingLedgerAfterPrecheck pins the
// public entry to the exists-only locked open: the test-only after-precheck
// hook deletes the ledger between the pre-check and the locked open. Rewiring
// the public entry back to bootstrap would enter the create branch, write an
// init marker and fail on the empty initial allocation instead of failing
// closed here.
func TestP145DurablePathPublicOpenRefusesMissingLedgerAfterPrecheck(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)

	hookInvoked := false
	previousHook := durableCostLedgerAfterPrecheckHook
	durableCostLedgerAfterPrecheckHook = func() {
		hookInvoked = true
		if err := os.Remove(fixture.path); err != nil {
			t.Fatalf("remove ledger after pre-check: %v", err)
		}
	}
	t.Cleanup(func() { durableCostLedgerAfterPrecheckHook = previousHook })

	ledger, err := OpenDurableCostLedgerAt(ctx, fixture.path, fixture.record)
	if err == nil {
		_ = ledger.Close()
		t.Fatalf("ledger that vanished after the pre-check must fail closed")
	}
	if !hookInvoked {
		t.Fatalf("after-precheck hook was not invoked")
	}
	if ledger != nil {
		t.Fatalf("failed open must not return a ledger handle")
	}
	if !errors.Is(err, ErrInvalidCostLedger) {
		t.Fatalf("want %v, got %v", ErrInvalidCostLedger, err)
	}
	if _, statErr := os.Stat(fixture.path); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("exists-only open must not recreate the ledger: stat err=%v", statErr)
	}
	if _, statErr := os.Stat(fixture.path + ".init"); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("exists-only open must not create an init marker: stat err=%v", statErr)
	}
}

// TestP145DurablePathInLockHardlinkSubstitutionRejected proves the in-lock
// first read is identity/type/link gated: after the pre-check accepted a real
// singly-linked ledger, the hook renames it to a sibling backup and links it
// back at the original path, so the path now names a two-link alias with the
// same bytes and identity. The public open must refuse it with
// ErrInvalidCostLedger, leaving the ledger bytes untouched, no init marker and
// no confirmed state. A plain in-lock os.ReadFile would accept the alias.
func TestP145DurablePathInLockHardlinkSubstitutionRejected(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()

	probeSource := filepath.Join(root, "link-probe-source")
	probeLink := filepath.Join(root, "link-probe-link")
	if err := os.WriteFile(probeSource, []byte("probe"), 0o600); err != nil {
		t.Fatalf("write link probe source: %v", err)
	}
	if err := os.Link(probeSource, probeLink); err != nil {
		t.Skipf("creating a hard link is not supported here: %v", err)
	}
	if err := os.Remove(probeSource); err != nil {
		t.Fatalf("remove link probe source: %v", err)
	}
	if err := os.Remove(probeLink); err != nil {
		t.Fatalf("remove link probe link: %v", err)
	}

	fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)
	before, err := os.ReadFile(fixture.path)
	if err != nil {
		t.Fatalf("read ledger before substitution: %v", err)
	}
	backupPath := fixture.path + ".backup"
	hookInvoked := false
	previousHook := durableCostLedgerAfterPrecheckHook
	durableCostLedgerAfterPrecheckHook = func() {
		hookInvoked = true
		if err := os.Rename(fixture.path, backupPath); err != nil {
			t.Fatalf("rename ledger to sibling backup: %v", err)
		}
		if err := os.Link(backupPath, fixture.path); err != nil {
			t.Fatalf("link backup back at the original path: %v", err)
		}
	}
	t.Cleanup(func() { durableCostLedgerAfterPrecheckHook = previousHook })

	ledger, err := OpenDurableCostLedgerAt(ctx, fixture.path, fixture.record)
	if err == nil {
		_ = ledger.Close()
		t.Fatalf("in-lock hardlink alias must be refused")
	}
	if !hookInvoked {
		t.Fatalf("after-precheck hook was not invoked")
	}
	if ledger != nil {
		t.Fatalf("failed open must not return a ledger handle")
	}
	if !errors.Is(err, ErrInvalidCostLedger) {
		t.Fatalf("want %v, got %v", ErrInvalidCostLedger, err)
	}
	if !strings.Contains(err.Error(), "hard links") {
		t.Fatalf("in-lock substitution refusal should name hard links, got %v", err)
	}
	if _, statErr := os.Stat(fixture.path + ".init"); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("in-lock hardlink refusal must not create an init marker: stat err=%v", statErr)
	}
	after, err := os.ReadFile(fixture.path)
	if err != nil {
		t.Fatalf("read ledger after refusal: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("in-lock hardlink refusal mutated the ledger bytes")
	}
	pathInfo, err := os.Stat(fixture.path)
	if err != nil {
		t.Fatalf("stat substituted path: %v", err)
	}
	backupInfo, err := os.Stat(backupPath)
	if err != nil {
		t.Fatalf("stat sibling backup: %v", err)
	}
	if !os.SameFile(pathInfo, backupInfo) {
		t.Fatalf("substituted path must alias the sibling backup")
	}
	decoded, err := DecodeCostLedgerRecord(after)
	if err != nil {
		t.Fatalf("decode ledger after refusal: %v", err)
	}
	loaded, err := LoadCostLedger(decoded)
	if err != nil {
		t.Fatalf("load ledger after refusal: %v", err)
	}
	if counts := durableEntryCounts(t, loaded); counts["settlement"] != 0 {
		t.Fatalf("in-lock hardlink refusal must not settle the ledger: %+v", counts)
	}
}

// TestP145DurablePathInLockIdentitySwapRejected proves the in-lock first read
// pins the file identity from its own precheck handle: after the in-lock
// precheck handle was verified and closed, the hook renames the ledger aside
// and writes a byte-identical copy at the original path (new file identity,
// nlink=1, same record bytes and record identity). Only the handle-identity
// comparison rejects the swap: the public open must fail closed with
// ErrInvalidCostLedger naming the identity change, without an init marker and
// with unchanged ledger bytes.
func TestP145DurablePathInLockIdentitySwapRejected(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	fixture := p145WriteExistingLedger(t, root, 1000, 10, 1000)
	before, err := os.ReadFile(fixture.path)
	if err != nil {
		t.Fatalf("read ledger before identity swap: %v", err)
	}
	backupPath := fixture.path + ".backup"
	hookInvoked := false
	previousHook := durableCostLedgerBetweenReadHandlesHook
	durableCostLedgerBetweenReadHandlesHook = func() {
		hookInvoked = true
		if err := os.Rename(fixture.path, backupPath); err != nil {
			t.Fatalf("rename ledger to sibling backup: %v", err)
		}
		if err := os.WriteFile(fixture.path, before, 0o600); err != nil {
			t.Fatalf("write byte-identical copy at the original path: %v", err)
		}
	}
	t.Cleanup(func() { durableCostLedgerBetweenReadHandlesHook = previousHook })

	ledger, err := OpenDurableCostLedgerAt(ctx, fixture.path, fixture.record)
	if err == nil {
		_ = ledger.Close()
		t.Fatalf("in-lock identity swap must be refused")
	}
	if !hookInvoked {
		t.Fatalf("between-read-handles hook was not invoked")
	}
	if ledger != nil {
		t.Fatalf("failed open must not return a ledger handle")
	}
	if !errors.Is(err, ErrInvalidCostLedger) {
		t.Fatalf("want %v, got %v", ErrInvalidCostLedger, err)
	}
	if !strings.Contains(err.Error(), "changed identity") {
		t.Fatalf("in-lock identity-swap refusal should name the identity change, got %v", err)
	}
	if _, statErr := os.Stat(fixture.path + ".init"); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("identity-swap refusal must not create an init marker: stat err=%v", statErr)
	}
	after, err := os.ReadFile(fixture.path)
	if err != nil {
		t.Fatalf("read ledger after identity-swap refusal: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("identity-swap refusal mutated the ledger bytes")
	}
}
