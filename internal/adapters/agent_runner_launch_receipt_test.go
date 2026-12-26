package adapters

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"

	"github.com/larsonzh/prfrail/internal/evidence"
)

func launchWire(t *testing.T, value any) []byte {
	t.Helper()
	wire, err := evidence.EncodeCanonical(value)
	if err != nil {
		t.Fatal(err)
	}
	return wire
}

func launchReceiptRecordFor(t *testing.T, request AgentRunnerRequestRecord) AgentRunnerLaunchReceiptRecord {
	t.Helper()
	receipt, err := NewAgentRunnerLaunchReceiptRecord(AgentRunnerLaunchReceipt{
		LaunchID:          "launch-" + request.Request.RequestID,
		RequestID:         request.Request.RequestID,
		RequestHash:       request.RecordHash,
		RunID:             request.Request.RunID,
		TaskID:            request.Request.TaskID,
		StepID:            request.Request.StepID,
		Attempt:           request.Request.Attempt,
		AdapterID:         request.Request.AdapterID,
		ReconfirmedAt:     "2026-09-11T08:05:00Z",
		AuthorizationHash: request.Request.AuthorizationHash,
		BudgetHash:        request.Request.BudgetHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	return receipt
}

func launchIdentityRecordFor(t *testing.T, receipt AgentRunnerLaunchReceiptRecord) AgentRunnerLaunchIdentityRecord {
	t.Helper()
	identity, err := NewAgentRunnerLaunchIdentityRecord(AgentRunnerLaunchIdentity{
		LaunchID:         receipt.Receipt.LaunchID,
		RequestID:        receipt.Receipt.RequestID,
		IntentRecordHash: receipt.RecordHash,
		ProcessID:        "process-stub-one",
		StartedAt:        "2026-09-11T08:05:01Z",
	})
	if err != nil {
		t.Fatal(err)
	}
	return identity
}

func TestAgentRunnerLaunchReceiptRecordsValidateBindings(t *testing.T) {
	record := replayStoreRequestRecord(t, "request-one")
	receipt := launchReceiptRecordFor(t, record)
	if err := ValidateAgentRunnerLaunchReceiptRecord(receipt); err != nil {
		t.Fatalf("expected valid receipt, got %v", err)
	}
	if decoded, err := DecodeAgentRunnerLaunchReceiptRecord(launchWire(t, receipt)); err != nil || decoded.RecordHash != receipt.RecordHash {
		t.Fatalf("receipt round trip failed: %v", err)
	}

	badKind := receipt.Receipt
	badKind.Kind = "other-receipt"
	if _, err := NewAgentRunnerLaunchReceiptRecord(badKind); !errors.Is(err, ErrInvalidAgentRunnerLaunchReceipt) {
		t.Fatalf("expected invalid receipt for bad kind, got %v", err)
	}
	badAttempt := receipt.Receipt
	badAttempt.Attempt = 0
	if _, err := NewAgentRunnerLaunchReceiptRecord(badAttempt); !errors.Is(err, ErrInvalidAgentRunnerLaunchReceipt) {
		t.Fatalf("expected invalid receipt for zero attempt, got %v", err)
	}
	badTime := receipt.Receipt
	badTime.ReconfirmedAt = "yesterday"
	if _, err := NewAgentRunnerLaunchReceiptRecord(badTime); !errors.Is(err, ErrInvalidAgentRunnerLaunchReceipt) {
		t.Fatalf("expected invalid receipt for bad reconfirmedAt, got %v", err)
	}
	tampered := receipt
	tampered.RecordHash = queueHashOne
	if err := ValidateAgentRunnerLaunchReceiptRecord(tampered); !errors.Is(err, ErrInvalidAgentRunnerLaunchReceipt) {
		t.Fatalf("expected invalid receipt for tampered hash, got %v", err)
	}

	identity := launchIdentityRecordFor(t, receipt)
	if err := ValidateAgentRunnerLaunchIdentityRecord(identity); err != nil {
		t.Fatalf("expected valid identity, got %v", err)
	}
	if decoded, err := DecodeAgentRunnerLaunchIdentityRecord(launchWire(t, identity)); err != nil || decoded.RecordHash != identity.RecordHash {
		t.Fatalf("identity round trip failed: %v", err)
	}
	badProcess := identity.Identity
	badProcess.ProcessID = "   "
	if _, err := NewAgentRunnerLaunchIdentityRecord(badProcess); !errors.Is(err, ErrInvalidAgentRunnerLaunchIdentity) {
		t.Fatalf("expected invalid identity for empty process id, got %v", err)
	}
	badStart := identity.Identity
	badStart.StartedAt = "never"
	if _, err := NewAgentRunnerLaunchIdentityRecord(badStart); !errors.Is(err, ErrInvalidAgentRunnerLaunchIdentity) {
		t.Fatalf("expected invalid identity for bad startedAt, got %v", err)
	}
}

func TestAgentRunnerReplayStoreLaunchReceiptRequiresPersistedRequest(t *testing.T) {
	store := replayStoreMustNew(t, t.TempDir())
	record := replayStoreRequestRecord(t, "request-one")
	receipt := launchReceiptRecordFor(t, record)
	if _, err := store.RecordLaunchReceipt(receipt); !errors.Is(err, ErrAgentRunnerRequestConflict) {
		t.Fatalf("expected request conflict without persisted request, got %v", err)
	}
	if _, found, err := store.LaunchReceipt("request-one"); err != nil || found {
		t.Fatalf("no receipt may be published without a request: found=%v err=%v", found, err)
	}
}

func TestAgentRunnerReplayStoreLaunchReceiptSingleWinnerReplayAndConflicts(t *testing.T) {
	store := replayStoreMustNew(t, t.TempDir())
	record := replayStoreRequestRecord(t, "request-one")
	if decision, err := store.RecordRequest(record); err != nil || decision != AgentRunnerReplayDecisionFirstDispatch {
		t.Fatalf("request publication failed: decision=%v err=%v", decision, err)
	}
	receipt := launchReceiptRecordFor(t, record)
	if decision, err := store.RecordLaunchReceipt(receipt); err != nil || decision != AgentRunnerLaunchDecisionFirstLaunch {
		t.Fatalf("expected first launch, got decision=%v err=%v", decision, err)
	}
	if decision, err := store.RecordLaunchReceipt(receipt); err != nil || decision != AgentRunnerLaunchDecisionAlreadyLaunched {
		t.Fatalf("expected already-launched replay, got decision=%v err=%v", decision, err)
	}

	changedPayload, err := NewAgentRunnerLaunchReceiptRecord(func() AgentRunnerLaunchReceipt {
		body := receipt.Receipt
		body.ReconfirmedAt = "2026-09-11T08:06:00Z"
		return body
	}())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RecordLaunchReceipt(changedPayload); !errors.Is(err, ErrAgentRunnerLaunchReceiptConflict) {
		t.Fatalf("expected receipt conflict for changed payload, got %v", err)
	}
	otherLaunch, err := NewAgentRunnerLaunchReceiptRecord(func() AgentRunnerLaunchReceipt {
		body := receipt.Receipt
		body.LaunchID = "launch-other-one"
		return body
	}())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RecordLaunchReceipt(otherLaunch); !errors.Is(err, ErrAgentRunnerLaunchReceiptConflict) {
		t.Fatalf("expected receipt conflict for foreign launchId, got %v", err)
	}
	foreignHash, err := NewAgentRunnerLaunchReceiptRecord(func() AgentRunnerLaunchReceipt {
		body := receipt.Receipt
		body.RequestHash = queueHashOne
		return body
	}())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RecordLaunchReceipt(foreignHash); !errors.Is(err, ErrAgentRunnerRequestConflict) {
		t.Fatalf("expected request conflict for foreign requestHash, got %v", err)
	}

	stored, found, err := store.LaunchReceipt("request-one")
	if err != nil || !found {
		t.Fatalf("stored receipt read failed: found=%v err=%v", found, err)
	}
	if stored.RecordHash != receipt.RecordHash {
		t.Fatalf("stored receipt hash = %s, want %s", stored.RecordHash, receipt.RecordHash)
	}
}

func TestAgentRunnerReplayStoreLaunchReceiptUnprovenStoreBlocksPublication(t *testing.T) {
	store := replayStoreMustNew(t, t.TempDir())
	record := replayStoreRequestRecord(t, "request-one")
	if _, err := store.RecordRequest(record); err != nil {
		t.Fatal(err)
	}
	receipt := launchReceiptRecordFor(t, record)
	store.launchPublicationDurability = PublishDurabilityUnproven
	if _, err := store.RecordLaunchReceipt(receipt); !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("expected durability gate, got %v", err)
	}
	store.launchPublicationDurability = PublishDurabilityProven
	if decision, err := store.RecordLaunchReceipt(receipt); err != nil || decision != AgentRunnerLaunchDecisionFirstLaunch {
		t.Fatalf("expected publication after durability restore, got decision=%v err=%v", decision, err)
	}
	// A proven publication followed by an unproven launch-intent gate still
	// accepts the exact existing launch-intent replay.
	store.launchPublicationDurability = PublishDurabilityUnproven
	if got := store.LaunchIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch-intent durability = %s, want unproven before replay", got)
	}
	if decision, err := store.RecordLaunchReceipt(receipt); err != nil || decision != AgentRunnerLaunchDecisionAlreadyLaunched {
		t.Fatalf("expected unproven launch-intent store to allow exact launch replay, got decision=%v err=%v", decision, err)
	}
}

func TestAgentRunnerReplayStoreLaunchReceiptRunIDBinding(t *testing.T) {
	store := replayStoreMustNew(t, t.TempDir())
	store.runID = "run-one"
	record := replayStoreRequestRecord(t, "request-one")
	if _, err := store.RecordRequest(record); err != nil {
		t.Fatal(err)
	}
	foreign, err := NewAgentRunnerLaunchReceiptRecord(func() AgentRunnerLaunchReceipt {
		body := launchReceiptRecordFor(t, record).Receipt
		body.RunID = "run-two"
		return body
	}())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RecordLaunchReceipt(foreign); !errors.Is(err, ErrAgentRunnerReplayRootConflict) {
		t.Fatalf("expected run binding conflict on write, got %v", err)
	}
	path, err := store.launchReceiptPath("request-one")
	if err != nil {
		t.Fatal(err)
	}
	if err := writeReplayRecordNoReplace(path, foreign); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.LaunchReceipt("request-one"); !errors.Is(err, ErrAgentRunnerReplayStoreCorruption) {
		t.Fatalf("expected corruption for foreign run binding on disk, got %v", err)
	}
}

func TestAgentRunnerReplayStoreLaunchReceiptCorruptionWithoutRequest(t *testing.T) {
	store := replayStoreMustNew(t, t.TempDir())
	record := replayStoreRequestRecord(t, "request-one")
	receipt := launchReceiptRecordFor(t, record)
	path, err := store.launchReceiptPath("request-one")
	if err != nil {
		t.Fatal(err)
	}
	if err := writeReplayRecordNoReplace(path, receipt); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RecordLaunchReceipt(receipt); !errors.Is(err, ErrAgentRunnerReplayStoreCorruption) {
		t.Fatalf("expected corruption for receipt without request, got %v", err)
	}
}

func TestAgentRunnerReplayStoreLaunchIdentityRequiresMatchingIntent(t *testing.T) {
	store := replayStoreMustNew(t, t.TempDir())
	record := replayStoreRequestRecord(t, "request-one")
	if _, err := store.RecordRequest(record); err != nil {
		t.Fatal(err)
	}
	receipt := launchReceiptRecordFor(t, record)
	identity := launchIdentityRecordFor(t, receipt)
	if _, err := store.RecordLaunchIdentity(identity); !errors.Is(err, ErrAgentRunnerLaunchReceiptConflict) {
		t.Fatalf("expected conflict without launch intent, got %v", err)
	}
	if _, err := store.RecordLaunchReceipt(receipt); err != nil {
		t.Fatal(err)
	}
	foreignIntent, err := NewAgentRunnerLaunchIdentityRecord(func() AgentRunnerLaunchIdentity {
		body := identity.Identity
		body.IntentRecordHash = queueHashOne
		return body
	}())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RecordLaunchIdentity(foreignIntent); !errors.Is(err, ErrAgentRunnerLaunchReceiptConflict) {
		t.Fatalf("expected conflict for foreign intent hash, got %v", err)
	}
}

func TestAgentRunnerReplayStoreLaunchIdentityReplayAndConflict(t *testing.T) {
	store := replayStoreMustNew(t, t.TempDir())
	record := replayStoreRequestRecord(t, "request-one")
	if _, err := store.RecordRequest(record); err != nil {
		t.Fatal(err)
	}
	receipt := launchReceiptRecordFor(t, record)
	if _, err := store.RecordLaunchReceipt(receipt); err != nil {
		t.Fatal(err)
	}
	identity := launchIdentityRecordFor(t, receipt)
	if replay, err := store.RecordLaunchIdentity(identity); err != nil || replay {
		t.Fatalf("expected first identity publication, got replay=%v err=%v", replay, err)
	}
	if replay, err := store.RecordLaunchIdentity(identity); err != nil || !replay {
		t.Fatalf("expected identity replay, got replay=%v err=%v", replay, err)
	}
	changed, err := NewAgentRunnerLaunchIdentityRecord(func() AgentRunnerLaunchIdentity {
		body := identity.Identity
		body.ProcessID = "process-stub-two"
		return body
	}())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RecordLaunchIdentity(changed); !errors.Is(err, ErrAgentRunnerLaunchIdentityConflict) {
		t.Fatalf("expected identity conflict for changed payload, got %v", err)
	}
	stored, found, err := store.LaunchIdentity("launch-request-one")
	if err != nil || !found || stored.RecordHash != identity.RecordHash {
		t.Fatalf("stored identity read failed: found=%v err=%v", found, err)
	}
}

func TestAgentRunnerReplayStoreLaunchIdentityUnprovenReplayOnly(t *testing.T) {
	store := replayStoreMustNew(t, t.TempDir())
	record := replayStoreRequestRecord(t, "request-one")
	if _, err := store.RecordRequest(record); err != nil {
		t.Fatal(err)
	}
	receipt := launchReceiptRecordFor(t, record)
	if _, err := store.RecordLaunchReceipt(receipt); err != nil {
		t.Fatal(err)
	}
	store.launchIdentityPublicationDurability = PublishDurabilityUnproven
	identity := launchIdentityRecordFor(t, receipt)
	if _, err := store.RecordLaunchIdentity(identity); !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("expected durability gate for new identity, got %v", err)
	}
	store.launchIdentityPublicationDurability = PublishDurabilityProven
	if replay, err := store.RecordLaunchIdentity(identity); err != nil || replay {
		t.Fatalf("expected publication after durability restore, got replay=%v err=%v", replay, err)
	}
	store.launchIdentityPublicationDurability = PublishDurabilityUnproven
	if replay, err := store.RecordLaunchIdentity(identity); err != nil || !replay {
		t.Fatalf("expected unproven store to allow exact identity replay, got replay=%v err=%v", replay, err)
	}
}

func TestAgentRunnerReplayStoreLaunchMethodsFailClosedOnZeroValueStore(t *testing.T) {
	var store AgentRunnerReplayStore
	record := replayStoreRequestRecord(t, "request-one")
	receipt := launchReceiptRecordFor(t, record)
	if _, err := store.RecordLaunchReceipt(receipt); !errors.Is(err, ErrInvalidAgentRunnerReplayStore) {
		t.Fatalf("zero-value store must reject receipt writes, got %v", err)
	}
	if _, _, err := store.LaunchReceipt("request-one"); !errors.Is(err, ErrInvalidAgentRunnerReplayStore) {
		t.Fatalf("zero-value store must reject receipt reads, got %v", err)
	}
	identity := launchIdentityRecordFor(t, receipt)
	if _, err := store.RecordLaunchIdentity(identity); !errors.Is(err, ErrInvalidAgentRunnerReplayStore) {
		t.Fatalf("zero-value store must reject identity writes, got %v", err)
	}
	if _, _, err := store.LaunchIdentity("launch-request-one"); !errors.Is(err, ErrInvalidAgentRunnerReplayStore) {
		t.Fatalf("zero-value store must reject identity reads, got %v", err)
	}
}

func TestAgentRunnerReplayStoreLaunchReceiptMessagesNameTheSlot(t *testing.T) {
	store := replayStoreMustNew(t, t.TempDir())
	record := replayStoreRequestRecord(t, "request-one")
	if _, err := store.RecordRequest(record); err != nil {
		t.Fatal(err)
	}
	receipt := launchReceiptRecordFor(t, record)
	if _, err := store.RecordLaunchReceipt(receipt); err != nil {
		t.Fatal(err)
	}
	other, err := NewAgentRunnerLaunchReceiptRecord(func() AgentRunnerLaunchReceipt {
		body := receipt.Receipt
		body.LaunchID = "launch-other-one"
		return body
	}())
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.RecordLaunchReceipt(other)
	if err == nil || !strings.Contains(err.Error(), "launch-request-one") {
		t.Fatalf("expected conflict message to name the owning launchId, got %v", err)
	}
}

func TestAgentRunnerReplayStoreLaunchReceiptCrossStoreSingleWinner(t *testing.T) {
	root := t.TempDir()
	storeA := replayStoreMustNew(t, root)
	storeB := replayStoreMustNew(t, root)
	record := replayStoreRequestRecord(t, "request-one")
	if _, err := storeA.RecordRequest(record); err != nil {
		t.Fatal(err)
	}
	receipt := launchReceiptRecordFor(t, record)

	const workers = 24
	start := make(chan struct{})
	decisions := make(chan AgentRunnerLaunchDecision, workers)
	errorsByCall := make(chan error, workers)
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		selected := storeA
		if worker%2 == 1 {
			selected = storeB
		}
		wg.Add(1)
		go func(active *AgentRunnerReplayStore) {
			defer wg.Done()
			<-start
			decision, err := active.RecordLaunchReceipt(receipt)
			decisions <- decision
			errorsByCall <- err
		}(selected)
	}
	close(start)
	wg.Wait()
	close(decisions)
	close(errorsByCall)

	for err := range errorsByCall {
		if err != nil {
			t.Fatal(err)
		}
	}
	firstLaunches := 0
	alreadyLaunched := 0
	for decision := range decisions {
		switch decision {
		case AgentRunnerLaunchDecisionFirstLaunch:
			firstLaunches++
		case AgentRunnerLaunchDecisionAlreadyLaunched:
			alreadyLaunched++
		default:
			t.Fatalf("unexpected decision %s", decision)
		}
	}
	if firstLaunches != 1 || alreadyLaunched != workers-1 {
		t.Fatalf("launch decisions = first:%d already:%d, want first:1 already:%d", firstLaunches, alreadyLaunched, workers-1)
	}
}

func TestAgentRunnerReplayStoreLaunchReceiptCollisionClassification(t *testing.T) {
	t.Run("visible winner with same payload resolves as replay", func(t *testing.T) {
		store := replayStoreMustNew(t, t.TempDir())
		record := replayStoreRequestRecord(t, "request-one")
		if _, err := store.RecordRequest(record); err != nil {
			t.Fatal(err)
		}
		receipt := launchReceiptRecordFor(t, record)
		path, err := store.launchReceiptPath("request-one")
		if err != nil {
			t.Fatal(err)
		}
		if err := writeReplayRecordNoReplace(path, receipt); err != nil {
			t.Fatal(err)
		}
		original := replayStoreLoadLaunchReceipt
		calls := 0
		replayStoreLoadLaunchReceipt = func(activePath, requestID string) (AgentRunnerLaunchReceiptRecord, bool, error) {
			calls++
			if calls == 1 {
				// Simulate the visibility gap where the winner exists on disk but
				// the first read has not yet observed it, forcing the collision path.
				return AgentRunnerLaunchReceiptRecord{}, false, nil
			}
			return original(activePath, requestID)
		}
		t.Cleanup(func() {
			replayStoreLoadLaunchReceipt = original
		})
		decision, err := store.RecordLaunchReceipt(receipt)
		if err != nil || decision != AgentRunnerLaunchDecisionAlreadyLaunched {
			t.Fatalf("expected collision replay, got decision=%v err=%v", decision, err)
		}
	})
	t.Run("visible winner with foreign payload surfaces conflict", func(t *testing.T) {
		store := replayStoreMustNew(t, t.TempDir())
		record := replayStoreRequestRecord(t, "request-one")
		if _, err := store.RecordRequest(record); err != nil {
			t.Fatal(err)
		}
		receipt := launchReceiptRecordFor(t, record)
		foreign, err := NewAgentRunnerLaunchReceiptRecord(func() AgentRunnerLaunchReceipt {
			body := receipt.Receipt
			body.ReconfirmedAt = "2026-09-11T08:06:00Z"
			return body
		}())
		if err != nil {
			t.Fatal(err)
		}
		path, err := store.launchReceiptPath("request-one")
		if err != nil {
			t.Fatal(err)
		}
		if err := writeReplayRecordNoReplace(path, foreign); err != nil {
			t.Fatal(err)
		}
		original := replayStoreLoadLaunchReceipt
		calls := 0
		replayStoreLoadLaunchReceipt = func(activePath, requestID string) (AgentRunnerLaunchReceiptRecord, bool, error) {
			calls++
			if calls == 1 {
				return AgentRunnerLaunchReceiptRecord{}, false, nil
			}
			return original(activePath, requestID)
		}
		t.Cleanup(func() {
			replayStoreLoadLaunchReceipt = original
		})
		if _, err := store.RecordLaunchReceipt(receipt); !errors.Is(err, ErrAgentRunnerLaunchReceiptConflict) {
			t.Fatalf("expected collision conflict, got %v", err)
		}
	})
}

func TestAgentRunnerReplayStoreLaunchIdentityOrphanIsCorruption(t *testing.T) {
	store := replayStoreMustNew(t, t.TempDir())
	record := replayStoreRequestRecord(t, "request-one")
	receipt := launchReceiptRecordFor(t, record)
	identity := launchIdentityRecordFor(t, receipt)
	path, err := store.launchIdentityPath(receipt.Receipt.LaunchID)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeReplayRecordNoReplace(path, identity); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RecordLaunchIdentity(identity); !errors.Is(err, ErrAgentRunnerReplayStoreCorruption) {
		t.Fatalf("expected corruption for identity without intent, got %v", err)
	}
}

// agentRunnerLaunchArgvDomainMirror is the literal domain of the launch argv
// summary. The argv tests recompute their expectation from this literal rather
// than from the package constant, so renaming the constant fails the test instead
// of silently agreeing with it.
const agentRunnerLaunchArgvDomainMirror = "proofrail:agent-runner-launch-argv:1\n"

// agentRunnerLaunchArgvSentinelToken is a value that must never reach any record
// byte, log line or error text.
const agentRunnerLaunchArgvSentinelToken = "SECRET-SENTINEL-ARGV-TOKEN"

// independentArgvSummary recomputes the argv summary without the production
// helper: canonical {executable, args} JSON, the domain-free digest and the two
// counts.
func independentArgvSummary(t *testing.T, executable string, args []string) (string, int, int) {
	t.Helper()
	body := struct {
		Executable string   `json:"executable"`
		Args       []string `json:"args"`
	}{Executable: executable, Args: args}
	canonical, err := evidence.EncodeCanonical(body)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, token := range args {
		total += len([]byte(token))
	}
	return evidence.Digest(agentRunnerLaunchArgvDomainMirror, canonical), len(args), total
}

// argvDigestText and argvCountValue read a presence-carrying summary field
// without collapsing "absent" and "zero" at the assertion site.
func argvDigestText(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func argvCountValue(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func launchReceiptRecordWithArgv(t *testing.T, request AgentRunnerRequestRecord, executable string, args []string) AgentRunnerLaunchReceiptRecord {
	t.Helper()
	digest, tokens, size := independentArgvSummary(t, executable, args)
	body := launchReceiptRecordFor(t, request).Receipt
	body.RequestArgvDigest = &digest
	body.RequestArgvTokenCount = &tokens
	body.RequestArgvBytes = &size
	record, err := NewAgentRunnerLaunchReceiptRecord(body)
	if err != nil {
		t.Fatal(err)
	}
	return record
}

func launchIdentityRecordWithArgv(t *testing.T, receipt AgentRunnerLaunchReceiptRecord, executable string, args []string) AgentRunnerLaunchIdentityRecord {
	t.Helper()
	digest, tokens, size := independentArgvSummary(t, executable, args)
	body := launchIdentityRecordFor(t, receipt).Identity
	body.SpawnArgvDigest = &digest
	body.SpawnArgvTokenCount = &tokens
	body.SpawnArgvBytes = &size
	record, err := NewAgentRunnerLaunchIdentityRecord(body)
	if err != nil {
		t.Fatal(err)
	}
	return record
}

func TestAgentRunnerLaunchArgvSummaryDerivation(t *testing.T) {
	executable := "agent-stub"
	args := []string{"--mode", "edit", "workspace/one"}
	digest, tokens, size, err := newAgentRunnerLaunchArgvSummary(executable, args)
	if err != nil {
		t.Fatal(err)
	}
	wantDigest, wantTokens, wantSize := independentArgvSummary(t, executable, args)
	if digest != wantDigest {
		t.Fatalf("argv digest = %s, want the independent recomputation %s", digest, wantDigest)
	}
	if tokens != wantTokens || size != wantSize {
		t.Fatalf("argv counts = %d/%d, want %d/%d", tokens, size, wantTokens, wantSize)
	}
	if !evidence.ValidHash(digest) {
		t.Fatalf("argv digest is not a valid hash: %s", digest)
	}

	// An empty argv is not a missing summary: the digest stays legal and both
	// counts are zero.
	emptyDigest, emptyTokens, emptySize, err := newAgentRunnerLaunchArgvSummary(executable, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantEmptyDigest, _, _ := independentArgvSummary(t, executable, []string{})
	if emptyDigest != wantEmptyDigest {
		t.Fatalf("empty argv digest = %s, want %s", emptyDigest, wantEmptyDigest)
	}
	if emptyTokens != 0 || emptySize != 0 {
		t.Fatalf("empty argv counts = %d/%d, want 0/0", emptyTokens, emptySize)
	}
	if !evidence.ValidHash(emptyDigest) {
		t.Fatalf("empty argv digest is not a valid hash: %s", emptyDigest)
	}
	if emptyDigest == digest {
		t.Fatal("an empty argv must not share the digest of a populated one")
	}
}

func TestAgentRunnerLaunchReceiptRecordsWithArgvSummaryRoundTrip(t *testing.T) {
	request := replayStoreRequestRecord(t, "request-one")
	executable := "agent-stub"
	args := []string{"--mode", "edit", "workspace/one"}
	wantDigest, wantTokens, wantSize := independentArgvSummary(t, executable, args)

	receipt := launchReceiptRecordWithArgv(t, request, executable, args)
	if argvDigestText(receipt.Receipt.RequestArgvDigest) != wantDigest ||
		argvCountValue(receipt.Receipt.RequestArgvTokenCount) != wantTokens ||
		argvCountValue(receipt.Receipt.RequestArgvBytes) != wantSize {
		t.Fatalf("receipt argv summary = %s/%d/%d, want %s/%d/%d",
			argvDigestText(receipt.Receipt.RequestArgvDigest), argvCountValue(receipt.Receipt.RequestArgvTokenCount), argvCountValue(receipt.Receipt.RequestArgvBytes),
			wantDigest, wantTokens, wantSize)
	}
	if receipt.Receipt.RequestArgvDigest == nil || receipt.Receipt.RequestArgvTokenCount == nil || receipt.Receipt.RequestArgvBytes == nil {
		t.Fatalf("a recorded argv triple must be present, got %+v", receipt.Receipt)
	}
	if err := ValidateAgentRunnerLaunchReceiptRecord(receipt); err != nil {
		t.Fatalf("expected valid receipt with argv summary, got %v", err)
	}
	decodedReceipt, err := DecodeAgentRunnerLaunchReceiptRecord(launchWire(t, receipt))
	if err != nil {
		t.Fatalf("receipt round trip failed: %v", err)
	}
	if decodedReceipt.RecordHash != receipt.RecordHash ||
		argvDigestText(decodedReceipt.Receipt.RequestArgvDigest) != wantDigest ||
		argvCountValue(decodedReceipt.Receipt.RequestArgvTokenCount) != wantTokens ||
		argvCountValue(decodedReceipt.Receipt.RequestArgvBytes) != wantSize {
		t.Fatalf("receipt argv summary did not survive the round trip: %+v", decodedReceipt.Receipt)
	}

	identity := launchIdentityRecordWithArgv(t, receipt, executable, args)
	if argvDigestText(identity.Identity.SpawnArgvDigest) != wantDigest ||
		argvCountValue(identity.Identity.SpawnArgvTokenCount) != wantTokens ||
		argvCountValue(identity.Identity.SpawnArgvBytes) != wantSize {
		t.Fatalf("identity argv summary did not record the derivation: %+v", identity.Identity)
	}
	if identity.Identity.SpawnArgvDigest == nil || identity.Identity.SpawnArgvTokenCount == nil || identity.Identity.SpawnArgvBytes == nil {
		t.Fatalf("a recorded spawn triple must be present, got %+v", identity.Identity)
	}
	if err := ValidateAgentRunnerLaunchIdentityRecord(identity); err != nil {
		t.Fatalf("expected valid identity with argv summary, got %v", err)
	}
	decodedIdentity, err := DecodeAgentRunnerLaunchIdentityRecord(launchWire(t, identity))
	if err != nil {
		t.Fatalf("identity round trip failed: %v", err)
	}
	if decodedIdentity.RecordHash != identity.RecordHash ||
		argvDigestText(decodedIdentity.Identity.SpawnArgvDigest) != wantDigest ||
		argvCountValue(decodedIdentity.Identity.SpawnArgvTokenCount) != wantTokens ||
		argvCountValue(decodedIdentity.Identity.SpawnArgvBytes) != wantSize {
		t.Fatalf("identity argv summary did not survive the round trip: %+v", decodedIdentity.Identity)
	}
}

func TestAgentRunnerLaunchArgvSummaryRejectsIncompleteTriples(t *testing.T) {
	request := replayStoreRequestRecord(t, "request-one")
	receipt := launchReceiptRecordFor(t, request).Receipt
	identity := launchIdentityRecordFor(t, launchReceiptRecordFor(t, request)).Identity
	validDigest, validTokens, validSize := independentArgvSummary(t, "agent-stub", []string{"a", "bc"})

	// Presence is all-or-none: a lone digest no longer means "empty argv" - an
	// explicitly empty argv records the digest AND two zero counts - so both a
	// digest without counts and counts without a digest are refused, together with
	// every inconsistent complete triple.
	for name, mutate := range map[string]func(*AgentRunnerLaunchReceipt){
		"digest without counts": func(body *AgentRunnerLaunchReceipt) {
			digest := validDigest
			body.RequestArgvDigest = &digest
		},
		"token count without digest": func(body *AgentRunnerLaunchReceipt) {
			tokens := validTokens
			body.RequestArgvTokenCount = &tokens
		},
		"byte count without digest": func(body *AgentRunnerLaunchReceipt) {
			size := validSize
			body.RequestArgvBytes = &size
		},
		"counts without digest": func(body *AgentRunnerLaunchReceipt) {
			tokens, size := validTokens, validSize
			body.RequestArgvTokenCount, body.RequestArgvBytes = &tokens, &size
		},
		"digest not a hash": func(body *AgentRunnerLaunchReceipt) {
			digest, tokens, size := "not-a-hash", validTokens, validSize
			body.RequestArgvDigest, body.RequestArgvTokenCount, body.RequestArgvBytes = &digest, &tokens, &size
		},
		"empty digest with zero counts": func(body *AgentRunnerLaunchReceipt) {
			empty := ""
			zero := 0
			body.RequestArgvDigest, body.RequestArgvTokenCount, body.RequestArgvBytes = &empty, &zero, &zero
		},
		"negative token count": func(body *AgentRunnerLaunchReceipt) {
			digest, tokens, size := validDigest, -1, validSize
			body.RequestArgvDigest, body.RequestArgvTokenCount, body.RequestArgvBytes = &digest, &tokens, &size
		},
		"negative byte count": func(body *AgentRunnerLaunchReceipt) {
			digest, tokens, size := validDigest, validTokens, -3
			body.RequestArgvDigest, body.RequestArgvTokenCount, body.RequestArgvBytes = &digest, &tokens, &size
		},
		"bytes without tokens": func(body *AgentRunnerLaunchReceipt) {
			digest, tokens, size := validDigest, 0, 4
			body.RequestArgvDigest, body.RequestArgvTokenCount, body.RequestArgvBytes = &digest, &tokens, &size
		},
	} {
		body := receipt
		mutate(&body)
		if _, err := NewAgentRunnerLaunchReceiptRecord(body); !errors.Is(err, ErrInvalidAgentRunnerLaunchReceipt) {
			t.Fatalf("%s: expected invalid receipt, got %v", name, err)
		}
	}

	for name, mutate := range map[string]func(*AgentRunnerLaunchIdentity){
		"digest without counts": func(body *AgentRunnerLaunchIdentity) {
			digest := validDigest
			body.SpawnArgvDigest = &digest
		},
		"token count without digest": func(body *AgentRunnerLaunchIdentity) {
			tokens := validTokens
			body.SpawnArgvTokenCount = &tokens
		},
		"byte count without digest": func(body *AgentRunnerLaunchIdentity) {
			size := validSize
			body.SpawnArgvBytes = &size
		},
		"counts without digest": func(body *AgentRunnerLaunchIdentity) {
			tokens, size := validTokens, validSize
			body.SpawnArgvTokenCount, body.SpawnArgvBytes = &tokens, &size
		},
		"digest not a hash": func(body *AgentRunnerLaunchIdentity) {
			digest, tokens, size := "sha256:not-hex", validTokens, validSize
			body.SpawnArgvDigest, body.SpawnArgvTokenCount, body.SpawnArgvBytes = &digest, &tokens, &size
		},
		"negative token count": func(body *AgentRunnerLaunchIdentity) {
			digest, tokens, size := validDigest, -2, validSize
			body.SpawnArgvDigest, body.SpawnArgvTokenCount, body.SpawnArgvBytes = &digest, &tokens, &size
		},
		"bytes without tokens": func(body *AgentRunnerLaunchIdentity) {
			digest, tokens, size := validDigest, 0, 9
			body.SpawnArgvDigest, body.SpawnArgvTokenCount, body.SpawnArgvBytes = &digest, &tokens, &size
		},
	} {
		body := identity
		mutate(&body)
		if _, err := NewAgentRunnerLaunchIdentityRecord(body); !errors.Is(err, ErrInvalidAgentRunnerLaunchIdentity) {
			t.Fatalf("%s: expected invalid identity, got %v", name, err)
		}
	}
}

func TestAgentRunnerLaunchArgvSummaryMutationIsDetected(t *testing.T) {
	request := replayStoreRequestRecord(t, "request-one")
	baseline := launchReceiptRecordWithArgv(t, request, "agent-stub", []string{"--mode", "edit"})

	// One changed token changes the digest: the summary is over the whole argv. The
	// replacement has the same length, so only the digest may move.
	changed, changedTokens, changedSize, err := newAgentRunnerLaunchArgvSummary("agent-stub", []string{"--mode", "dedi"})
	if err != nil {
		t.Fatal(err)
	}
	if changed == argvDigestText(baseline.Receipt.RequestArgvDigest) {
		t.Fatal("a changed argv token must change the digest")
	}
	if changedTokens != argvCountValue(baseline.Receipt.RequestArgvTokenCount) || changedSize != argvCountValue(baseline.Receipt.RequestArgvBytes) {
		t.Fatalf("a same-length token change must not change the counts: %d/%d vs %d/%d",
			changedTokens, changedSize, argvCountValue(baseline.Receipt.RequestArgvTokenCount), argvCountValue(baseline.Receipt.RequestArgvBytes))
	}

	tamperedHash := baseline
	tamperedHash.RecordHash = queueHashOne
	if err := ValidateAgentRunnerLaunchReceiptRecord(tamperedHash); !errors.Is(err, ErrInvalidAgentRunnerLaunchReceipt) {
		t.Fatalf("expected invalid receipt for a tampered record hash, got %v", err)
	}

	// A tampered count no longer matches the digest the record was sealed over, so
	// the record digest recomputation disagrees.
	tamperedCount := baseline
	tamperedTokens := argvCountValue(baseline.Receipt.RequestArgvTokenCount) + 1
	tamperedCount.Receipt.RequestArgvTokenCount = &tamperedTokens
	if err := ValidateAgentRunnerLaunchReceiptRecord(tamperedCount); !errors.Is(err, ErrInvalidAgentRunnerLaunchReceipt) {
		t.Fatalf("expected invalid receipt for a tampered argv token count, got %v", err)
	}
	recordedDigest, recordedTokens, recordedSize, err := newAgentRunnerLaunchArgvSummary("agent-stub", []string{"--mode", "edit"})
	if err != nil {
		t.Fatal(err)
	}
	if recordedDigest != argvDigestText(baseline.Receipt.RequestArgvDigest) ||
		recordedTokens != argvCountValue(baseline.Receipt.RequestArgvTokenCount) ||
		recordedSize != argvCountValue(baseline.Receipt.RequestArgvBytes) {
		t.Fatal("the recomputed summary must equal the recorded one")
	}
}

func TestAgentRunnerLaunchRecordsNeverPersistArgvPlaintext(t *testing.T) {
	request := replayStoreRequestRecord(t, "request-one")
	args := []string{"--api-key", agentRunnerLaunchArgvSentinelToken}
	receipt := launchReceiptRecordWithArgv(t, request, "agent-stub", args)
	identity := launchIdentityRecordWithArgv(t, receipt, "agent-stub", args)

	for name, wire := range map[string][]byte{
		"receipt":  launchWire(t, receipt),
		"identity": launchWire(t, identity),
	} {
		if strings.Contains(string(wire), agentRunnerLaunchArgvSentinelToken) {
			t.Fatalf("%s record persisted an argv token: %s", name, wire)
		}
	}

	// The refusal text of an invalid record must not carry the token either.
	broken := receipt.Receipt
	broken.Kind = "other-receipt"
	_, err := NewAgentRunnerLaunchReceiptRecord(broken)
	if err == nil {
		t.Fatal("expected the invalid receipt to be refused")
	}
	if strings.Contains(err.Error(), agentRunnerLaunchArgvSentinelToken) {
		t.Fatalf("receipt error text carries an argv token: %v", err)
	}
}

func TestAgentRunnerLaunchRecordsWithoutArgvSummaryStayValid(t *testing.T) {
	request := replayStoreRequestRecord(t, "request-one")
	receipt := launchReceiptRecordFor(t, request)
	if receipt.Receipt.RequestArgvDigest != nil ||
		receipt.Receipt.RequestArgvTokenCount != nil ||
		receipt.Receipt.RequestArgvBytes != nil {
		t.Fatalf("a pre-summary receipt must not gain argv fields: %+v", receipt.Receipt)
	}
	if err := ValidateAgentRunnerLaunchReceiptRecord(receipt); err != nil {
		t.Fatalf("a pre-summary receipt must stay valid: %v", err)
	}
	wire := string(launchWire(t, receipt))
	for _, key := range []string{"requestArgvDigest", "requestArgvTokenCount", "requestArgvBytes"} {
		if strings.Contains(wire, key) {
			t.Fatalf("a pre-summary receipt must not serialize %q: %s", key, wire)
		}
	}
	decoded, err := DecodeAgentRunnerLaunchReceiptRecord([]byte(wire))
	if err != nil || decoded.RecordHash != receipt.RecordHash {
		t.Fatalf("pre-summary receipt round trip failed: %v", err)
	}

	identity := launchIdentityRecordFor(t, receipt)
	if identity.Identity.SpawnArgvDigest != nil ||
		identity.Identity.SpawnArgvTokenCount != nil ||
		identity.Identity.SpawnArgvBytes != nil {
		t.Fatalf("a pre-summary identity must not gain argv fields: %+v", identity.Identity)
	}
	if err := ValidateAgentRunnerLaunchIdentityRecord(identity); err != nil {
		t.Fatalf("a pre-summary identity must stay valid: %v", err)
	}
	identityWire := string(launchWire(t, identity))
	for _, key := range []string{"spawnArgvDigest", "spawnArgvTokenCount", "spawnArgvBytes"} {
		if strings.Contains(identityWire, key) {
			t.Fatalf("a pre-summary identity must not serialize %q: %s", key, identityWire)
		}
	}
	decodedIdentity, err := DecodeAgentRunnerLaunchIdentityRecord([]byte(identityWire))
	if err != nil || decodedIdentity.RecordHash != identity.RecordHash {
		t.Fatalf("pre-summary identity round trip failed: %v", err)
	}
}

// TestAgentRunnerLaunchRecordsLegacyShapeStaysByteIdentical pins the backward
// compatibility invariant the presence-carrying summary fields rest on: a record
// whose triple is fully absent must serialize exactly like the pre-summary shape,
// so an older on-disk record decodes, validates and keeps its recordHash.
func TestAgentRunnerLaunchRecordsLegacyShapeStaysByteIdentical(t *testing.T) {
	request := replayStoreRequestRecord(t, "request-one")

	legacyReceipt := struct {
		Kind              string `json:"kind"`
		LaunchID          string `json:"launchId"`
		RequestID         string `json:"requestId"`
		RequestHash       string `json:"requestHash"`
		RunID             string `json:"runId"`
		TaskID            string `json:"taskId"`
		StepID            string `json:"stepId"`
		Attempt           int    `json:"attempt"`
		AdapterID         string `json:"adapterId"`
		ReconfirmedAt     string `json:"reconfirmedAt"`
		AuthorizationHash string `json:"authorizationHash"`
		BudgetHash        string `json:"budgetHash"`
	}{
		Kind:              "agent-runner-launch-receipt",
		LaunchID:          "launch-" + request.Request.RequestID,
		RequestID:         request.Request.RequestID,
		RequestHash:       request.RecordHash,
		RunID:             request.Request.RunID,
		TaskID:            request.Request.TaskID,
		StepID:            request.Request.StepID,
		Attempt:           request.Request.Attempt,
		AdapterID:         request.Request.AdapterID,
		ReconfirmedAt:     "2026-09-11T08:05:00Z",
		AuthorizationHash: request.Request.AuthorizationHash,
		BudgetHash:        request.Request.BudgetHash,
	}
	canonicalBody, err := evidence.EncodeCanonical(legacyReceipt)
	if err != nil {
		t.Fatal(err)
	}
	wantReceiptHash := evidence.Digest("proofrail:agent-runner-launch-receipt:1\n", canonicalBody)
	receiptLiteral, err := evidence.EncodeCanonical(struct {
		SchemaVersion string `json:"schemaVersion"`
		Receipt       any    `json:"receipt"`
		RecordHash    string `json:"recordHash"`
	}{SchemaVersion: evidence.SchemaVersion, Receipt: legacyReceipt, RecordHash: wantReceiptHash})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"requestArgvDigest", "requestArgvTokenCount", "requestArgvBytes"} {
		if strings.Contains(string(receiptLiteral), key) {
			t.Fatalf("the legacy literal must carry no %q: %s", key, receiptLiteral)
		}
	}
	decoded, err := DecodeAgentRunnerLaunchReceiptRecord(receiptLiteral)
	if err != nil {
		t.Fatalf("the legacy receipt literal must decode and validate: %v", err)
	}
	if decoded.RecordHash != wantReceiptHash {
		t.Fatalf("legacy recordHash = %s, want %s", decoded.RecordHash, wantReceiptHash)
	}
	built := launchReceiptRecordFor(t, request)
	builtWire, err := evidence.EncodeCanonical(built)
	if err != nil {
		t.Fatal(err)
	}
	if string(builtWire) != string(receiptLiteral) {
		t.Fatalf("a record without a summary must serialize byte-identically to the legacy shape:\n got %s\nwant %s", builtWire, receiptLiteral)
	}

	legacyIdentity := struct {
		Kind             string `json:"kind"`
		LaunchID         string `json:"launchId"`
		RequestID        string `json:"requestId"`
		IntentRecordHash string `json:"intentRecordHash"`
		ProcessID        string `json:"processId"`
		StartedAt        string `json:"startedAt"`
	}{
		Kind:             "agent-runner-process-identity",
		LaunchID:         "launch-" + request.Request.RequestID,
		RequestID:        request.Request.RequestID,
		IntentRecordHash: wantReceiptHash,
		ProcessID:        "process-stub-one",
		StartedAt:        "2026-09-11T08:05:01Z",
	}
	canonicalIdentity, err := evidence.EncodeCanonical(legacyIdentity)
	if err != nil {
		t.Fatal(err)
	}
	wantIdentityHash := evidence.Digest("proofrail:agent-runner-process-identity:1\n", canonicalIdentity)
	identityLiteral, err := evidence.EncodeCanonical(struct {
		SchemaVersion string `json:"schemaVersion"`
		Identity      any    `json:"identity"`
		RecordHash    string `json:"recordHash"`
	}{SchemaVersion: evidence.SchemaVersion, Identity: legacyIdentity, RecordHash: wantIdentityHash})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"spawnArgvDigest", "spawnArgvTokenCount", "spawnArgvBytes"} {
		if strings.Contains(string(identityLiteral), key) {
			t.Fatalf("the legacy identity literal must carry no %q: %s", key, identityLiteral)
		}
	}
	decodedIdentity, err := DecodeAgentRunnerLaunchIdentityRecord(identityLiteral)
	if err != nil {
		t.Fatalf("the legacy identity literal must decode and validate: %v", err)
	}
	if decodedIdentity.RecordHash != wantIdentityHash {
		t.Fatalf("legacy identity recordHash = %s, want %s", decodedIdentity.RecordHash, wantIdentityHash)
	}
	builtIdentity := launchIdentityRecordFor(t, built)
	builtIdentityWire, err := evidence.EncodeCanonical(builtIdentity)
	if err != nil {
		t.Fatal(err)
	}
	if string(builtIdentityWire) != string(identityLiteral) {
		t.Fatalf("an identity without a summary must serialize byte-identically to the legacy shape:\n got %s\nwant %s", builtIdentityWire, identityLiteral)
	}
}

// TestAgentRunnerLaunchRecordsRecordAnEmptyArgvExplicitly pins the other half of
// the presence rule: a recorded empty argv is a complete triple (digest plus two
// explicit zero counts) and must serialize both zeros instead of being trimmed
// into the "absent" shape.
func TestAgentRunnerLaunchRecordsRecordAnEmptyArgvExplicitly(t *testing.T) {
	request := replayStoreRequestRecord(t, "request-one")
	digest, tokens, size := independentArgvSummary(t, "agent-stub", []string{})
	if tokens != 0 || size != 0 {
		t.Fatalf("an empty argv must have zero counts, got %d/%d", tokens, size)
	}

	receiptBody := launchReceiptRecordFor(t, request).Receipt
	receiptBody.RequestArgvDigest = &digest
	receiptBody.RequestArgvTokenCount = &tokens
	receiptBody.RequestArgvBytes = &size
	receipt, err := NewAgentRunnerLaunchReceiptRecord(receiptBody)
	if err != nil {
		t.Fatalf("an explicit empty argv must be a valid receipt: %v", err)
	}
	receiptWire := string(launchWire(t, receipt))
	for _, want := range []string{`"requestArgvDigest":"` + digest + `"`, `"requestArgvTokenCount":0`, `"requestArgvBytes":0`} {
		if !strings.Contains(receiptWire, want) {
			t.Fatalf("an empty-argv receipt must serialize %s: %s", want, receiptWire)
		}
	}
	decodedReceipt, err := DecodeAgentRunnerLaunchReceiptRecord([]byte(receiptWire))
	if err != nil {
		t.Fatalf("empty-argv receipt round trip failed: %v", err)
	}
	if decodedReceipt.Receipt.RequestArgvDigest == nil ||
		argvDigestText(decodedReceipt.Receipt.RequestArgvDigest) != digest ||
		decodedReceipt.Receipt.RequestArgvTokenCount == nil ||
		decodedReceipt.Receipt.RequestArgvBytes == nil ||
		argvCountValue(decodedReceipt.Receipt.RequestArgvTokenCount) != 0 ||
		argvCountValue(decodedReceipt.Receipt.RequestArgvBytes) != 0 {
		t.Fatalf("the empty-argv receipt lost its presence: %+v", decodedReceipt.Receipt)
	}

	identityBody := launchIdentityRecordFor(t, receipt).Identity
	identityBody.SpawnArgvDigest = &digest
	identityBody.SpawnArgvTokenCount = &tokens
	identityBody.SpawnArgvBytes = &size
	identity, err := NewAgentRunnerLaunchIdentityRecord(identityBody)
	if err != nil {
		t.Fatalf("an explicit empty spawn argv must be a valid identity: %v", err)
	}
	identityWire := string(launchWire(t, identity))
	for _, want := range []string{`"spawnArgvDigest":"` + digest + `"`, `"spawnArgvTokenCount":0`, `"spawnArgvBytes":0`} {
		if !strings.Contains(identityWire, want) {
			t.Fatalf("an empty-spawn identity must serialize %s: %s", want, identityWire)
		}
	}
	decodedIdentity, err := DecodeAgentRunnerLaunchIdentityRecord([]byte(identityWire))
	if err != nil {
		t.Fatalf("empty-spawn identity round trip failed: %v", err)
	}
	if decodedIdentity.Identity.SpawnArgvDigest == nil ||
		argvDigestText(decodedIdentity.Identity.SpawnArgvDigest) != digest ||
		decodedIdentity.Identity.SpawnArgvTokenCount == nil ||
		decodedIdentity.Identity.SpawnArgvBytes == nil ||
		argvCountValue(decodedIdentity.Identity.SpawnArgvTokenCount) != 0 ||
		argvCountValue(decodedIdentity.Identity.SpawnArgvBytes) != 0 {
		t.Fatalf("the empty-spawn identity lost its presence: %+v", decodedIdentity.Identity)
	}
}

// launchWireResealedWithout drops the named body fields from a canonical record
// envelope and re-seals the record: the recordHash is recomputed over exactly the
// modified body, so a decoder can never refuse the result for a stale hash. With
// no field named it is a pure reseal, which is how the positive control proves
// the helper itself produces records the decoder accepts.
func launchWireResealedWithout(t *testing.T, wire []byte, bodyKey, domain string, fields ...string) []byte {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(wire))
	decoder.UseNumber()
	var envelope map[string]any
	if err := decoder.Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	body, ok := envelope[bodyKey].(map[string]any)
	if !ok {
		t.Fatalf("the record envelope carries no %q object: %s", bodyKey, wire)
	}
	for _, field := range fields {
		if _, present := body[field]; !present {
			t.Fatalf("field %q is not present in the %s body: %s", field, bodyKey, wire)
		}
		delete(body, field)
	}
	canonicalBody, err := evidence.EncodeCanonical(body)
	if err != nil {
		t.Fatal(err)
	}
	envelope["recordHash"] = evidence.Digest(domain, canonicalBody)
	resealed, err := evidence.EncodeCanonical(envelope)
	if err != nil {
		t.Fatal(err)
	}
	return resealed
}

// TestAgentRunnerLaunchArgvSummaryFieldRemovalIsRefused pins the fail-closed rule
// against a writer that CAN recompute the record hash: deleting any one summary
// field from the serialized body still leaves a partial triple, and a partial
// triple is refused on its shape - the record hash is recomputed over the exact
// modified body, so the refusal cannot be explained by a stale hash.
func TestAgentRunnerLaunchArgvSummaryFieldRemovalIsRefused(t *testing.T) {
	const (
		receiptDomain  = "proofrail:agent-runner-launch-receipt:1\n"
		identityDomain = "proofrail:agent-runner-process-identity:1\n"
	)
	request := replayStoreRequestRecord(t, "request-one")
	args := []string{"--mode", "edit", "workspace/one"}
	receipt := launchReceiptRecordWithArgv(t, request, "agent-stub", args)
	identity := launchIdentityRecordWithArgv(t, receipt, "agent-stub", args)

	// Positive control: resealing the unmodified body keeps the record valid, so
	// every refusal below is caused by the removed field, not by the reseal.
	if _, err := DecodeAgentRunnerLaunchReceiptRecord(launchWireResealedWithout(t, launchWire(t, receipt), "receipt", receiptDomain)); err != nil {
		t.Fatalf("a pure reseal of the receipt must stay valid: %v", err)
	}
	if _, err := DecodeAgentRunnerLaunchIdentityRecord(launchWireResealedWithout(t, launchWire(t, identity), "identity", identityDomain)); err != nil {
		t.Fatalf("a pure reseal of the identity must stay valid: %v", err)
	}

	for _, field := range []string{"requestArgvDigest", "requestArgvTokenCount", "requestArgvBytes"} {
		t.Run("receipt/"+field, func(t *testing.T) {
			tampered := launchWireResealedWithout(t, launchWire(t, receipt), "receipt", receiptDomain, field)
			if _, err := DecodeAgentRunnerLaunchReceiptRecord(tampered); !errors.Is(err, ErrInvalidAgentRunnerLaunchReceipt) {
				t.Fatalf("a receipt without %q and a recomputed record hash must be refused, got %v", field, err)
			}
			var decoded AgentRunnerLaunchReceiptRecord
			if err := json.Unmarshal(tampered, &decoded); err != nil {
				t.Fatal(err)
			}
			if err := ValidateAgentRunnerLaunchReceiptRecord(decoded); !errors.Is(err, ErrInvalidAgentRunnerLaunchReceipt) {
				t.Fatalf("validate must refuse a receipt without %q even with a recomputed record hash, got %v", field, err)
			}
		})
	}

	for _, field := range []string{"spawnArgvDigest", "spawnArgvTokenCount", "spawnArgvBytes"} {
		t.Run("identity/"+field, func(t *testing.T) {
			tampered := launchWireResealedWithout(t, launchWire(t, identity), "identity", identityDomain, field)
			if _, err := DecodeAgentRunnerLaunchIdentityRecord(tampered); !errors.Is(err, ErrInvalidAgentRunnerLaunchIdentity) {
				t.Fatalf("an identity without %q and a recomputed record hash must be refused, got %v", field, err)
			}
			var decoded AgentRunnerLaunchIdentityRecord
			if err := json.Unmarshal(tampered, &decoded); err != nil {
				t.Fatal(err)
			}
			if err := ValidateAgentRunnerLaunchIdentityRecord(decoded); !errors.Is(err, ErrInvalidAgentRunnerLaunchIdentity) {
				t.Fatalf("validate must refuse an identity without %q even with a recomputed record hash, got %v", field, err)
			}
		})
	}
}

// TestAgentRunnerLaunchArgvSummaryRejectsInvalidUTF8 pins the derivation refusal:
// JSON canonicalization would silently replace undecodable bytes with U+FFFD, so a
// digest over such input would not describe the argv that is spawned. Two distinct
// undecodable single bytes are refused, and the refusal text carries neither the
// bytes nor their hex or quoted representation.
func TestAgentRunnerLaunchArgvSummaryRejectsInvalidUTF8(t *testing.T) {
	cases := []struct {
		name       string
		executable string
		args       []string
		token      string
	}{
		{name: "executable byte 0x80", executable: "agent-\x80", token: "agent-\x80"},
		{name: "token byte 0x80", executable: "agent-stub", args: []string{"--mode", "bad\x80token"}, token: "bad\x80token"},
		{name: "token byte 0xff", executable: "agent-stub", args: []string{"--mode", "bad\xfftoken"}, token: "bad\xfftoken"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, _, _, err := newAgentRunnerLaunchArgvSummary(testCase.executable, testCase.args)
			if !errors.Is(err, errAgentRunnerLaunchArgvNotUTF8) {
				t.Fatalf("expected the not-UTF-8 refusal, got %v", err)
			}
			for _, representation := range []string{
				testCase.token,
				fmt.Sprintf("%x", testCase.token),
				fmt.Sprintf("%q", testCase.token),
			} {
				if strings.Contains(err.Error(), representation) {
					t.Fatalf("the refusal carries the refused bytes (%q): %v", representation, err)
				}
			}
		})
	}
}

// TestAgentRunnerLaunchArgvSummaryCountsStayExactlyRoundTrippable pins the record
// count bound: a count above 2^53-1 could be published but not read back exactly
// through a float64, so both counts are refused there and accepted at the bound.
func TestAgentRunnerLaunchArgvSummaryCountsStayExactlyRoundTrippable(t *testing.T) {
	if agentRunnerLaunchArgvCountLimit != 1<<53-1 {
		t.Fatalf("the count limit must stay 2^53-1, got %d", agentRunnerLaunchArgvCountLimit)
	}
	request := replayStoreRequestRecord(t, "request-one")
	receipt := launchReceiptRecordFor(t, request).Receipt
	identity := launchIdentityRecordFor(t, launchReceiptRecordFor(t, request)).Identity
	digest := queueHashOne
	overLimit := agentRunnerLaunchArgvCountLimit + 1

	overLimitCases := map[string][2]int{
		"token count 1<<53":    {overLimit, overLimit},
		"byte count 1<<53":     {1, overLimit},
		"token count MaxInt64": {math.MaxInt64, math.MaxInt64},
		"byte count MaxInt64":  {1, math.MaxInt64},
	}
	for name, counts := range overLimitCases {
		t.Run("receipt/"+name, func(t *testing.T) {
			tokens, size := counts[0], counts[1]
			body := receipt
			body.RequestArgvDigest, body.RequestArgvTokenCount, body.RequestArgvBytes = &digest, &tokens, &size
			if _, err := NewAgentRunnerLaunchReceiptRecord(body); !errors.Is(err, ErrInvalidAgentRunnerLaunchReceipt) {
				t.Fatalf("a receipt with counts beyond the exact range must be refused, got %v", err)
			}
		})
		t.Run("identity/"+name, func(t *testing.T) {
			tokens, size := counts[0], counts[1]
			body := identity
			body.SpawnArgvDigest, body.SpawnArgvTokenCount, body.SpawnArgvBytes = &digest, &tokens, &size
			if _, err := NewAgentRunnerLaunchIdentityRecord(body); !errors.Is(err, ErrInvalidAgentRunnerLaunchIdentity) {
				t.Fatalf("an identity with counts beyond the exact range must be refused, got %v", err)
			}
		})
	}

	boundaryTokens, boundarySize := agentRunnerLaunchArgvCountLimit, agentRunnerLaunchArgvCountLimit
	boundaryReceipt := receipt
	boundaryReceipt.RequestArgvDigest, boundaryReceipt.RequestArgvTokenCount, boundaryReceipt.RequestArgvBytes = &digest, &boundaryTokens, &boundarySize
	if _, err := NewAgentRunnerLaunchReceiptRecord(boundaryReceipt); err != nil {
		t.Fatalf("the exact-round-trip bound itself must be accepted, got %v", err)
	}
	boundaryIdentity := identity
	boundaryIdentity.SpawnArgvDigest, boundaryIdentity.SpawnArgvTokenCount, boundaryIdentity.SpawnArgvBytes = &digest, &boundaryTokens, &boundarySize
	if _, err := NewAgentRunnerLaunchIdentityRecord(boundaryIdentity); err != nil {
		t.Fatalf("the exact-round-trip bound itself must be accepted, got %v", err)
	}
}

// launchWireWithNullField inserts an explicit JSON null for one body field while
// keeping the retained recordHash. This models the hole the raw-bytes check
// closes: null and an absent key are indistinguishable after unmarshalling, so the
// retained hash still matches the body the decoder rebuilds (the recomputed hash
// is the same one), and only the raw-null refusal can catch it.
func launchWireWithNullField(t *testing.T, wire []byte, bodyKey, field string) []byte {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(wire))
	decoder.UseNumber()
	var envelope map[string]any
	if err := decoder.Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	body, ok := envelope[bodyKey].(map[string]any)
	if !ok {
		t.Fatalf("the record envelope carries no %q object: %s", bodyKey, wire)
	}
	if _, present := body[field]; present {
		t.Fatalf("field %q is already present in the %s body: %s", field, bodyKey, wire)
	}
	body[field] = json.RawMessage("null")
	withNull, err := evidence.EncodeCanonical(envelope)
	if err != nil {
		t.Fatal(err)
	}
	return withNull
}

// TestAgentRunnerLaunchRecordsRefuseExplicitNullSummaryFields pins the other half
// of the compatibility rule: only an absent key means "pre-summary record". An
// explicit JSON null decodes to the same nil pointer, so it is refused from the
// raw bytes even though its retained recordHash still matches the rebuilt body.
func TestAgentRunnerLaunchRecordsRefuseExplicitNullSummaryFields(t *testing.T) {
	request := replayStoreRequestRecord(t, "request-one")
	receipt := launchReceiptRecordFor(t, request)
	identity := launchIdentityRecordFor(t, receipt)
	receiptWire := launchWire(t, receipt)
	identityWire := launchWire(t, identity)

	// Positive control: the untouched pre-summary records still decode.
	if _, err := DecodeAgentRunnerLaunchReceiptRecord(receiptWire); err != nil {
		t.Fatalf("a truly pre-summary receipt must stay valid: %v", err)
	}
	if _, err := DecodeAgentRunnerLaunchIdentityRecord(identityWire); err != nil {
		t.Fatalf("a truly pre-summary identity must stay valid: %v", err)
	}

	for _, field := range agentRunnerLaunchRequestArgvFields {
		t.Run("receipt/"+field, func(t *testing.T) {
			tampered := launchWireWithNullField(t, receiptWire, "receipt", field)
			var decoded AgentRunnerLaunchReceiptRecord
			if err := json.Unmarshal(tampered, &decoded); err != nil {
				t.Fatal(err)
			}
			// Control: the null is invisible to the struct decode, so the retained
			// recordHash still matches the body the decoder rebuilds and Validate
			// accepts it. The refusal below can only come from the raw-null check.
			expected, err := digestMessage(agentRunnerLaunchReceiptDomain, decoded.Receipt)
			if err != nil {
				t.Fatal(err)
			}
			if expected != decoded.RecordHash {
				t.Fatalf("control: recomputed recordHash %s must equal the retained %s", expected, decoded.RecordHash)
			}
			if err := ValidateAgentRunnerLaunchReceiptRecord(decoded); err != nil {
				t.Fatalf("control: the null-only tamper must stay structurally valid, got %v", err)
			}
			if _, err := DecodeAgentRunnerLaunchReceiptRecord(tampered); !errors.Is(err, ErrInvalidAgentRunnerLaunchReceipt) {
				t.Fatalf("a receipt with an explicit null %q must be refused, got %v", field, err)
			}
		})
	}

	for _, field := range agentRunnerLaunchSpawnArgvFields {
		t.Run("identity/"+field, func(t *testing.T) {
			tampered := launchWireWithNullField(t, identityWire, "identity", field)
			var decoded AgentRunnerLaunchIdentityRecord
			if err := json.Unmarshal(tampered, &decoded); err != nil {
				t.Fatal(err)
			}
			expected, err := digestMessage(agentRunnerLaunchIdentityDomain, decoded.Identity)
			if err != nil {
				t.Fatal(err)
			}
			if expected != decoded.RecordHash {
				t.Fatalf("control: recomputed recordHash %s must equal the retained %s", expected, decoded.RecordHash)
			}
			if err := ValidateAgentRunnerLaunchIdentityRecord(decoded); err != nil {
				t.Fatalf("control: the null-only tamper must stay structurally valid, got %v", err)
			}
			if _, err := DecodeAgentRunnerLaunchIdentityRecord(tampered); !errors.Is(err, ErrInvalidAgentRunnerLaunchIdentity) {
				t.Fatalf("an identity with an explicit null %q must be refused, got %v", field, err)
			}
		})
	}
}

// launchCaseVariant re-spells one argv summary key with an upper-case first
// letter. encoding/json binds an object key to a struct field by exact match and
// then by a case-insensitive fallback, so such a spelling decodes into the very
// same field as the canonical one.
func launchCaseVariant(field string) string {
	return strings.ToUpper(field[:1]) + field[1:]
}

// launchWireWithCaseVariantField inserts one argv summary key spelled in a case
// variant and then re-seals the recordHash over the body the struct decode
// rebuilds. Re-sealing keeps the test about the raw-key rule: with the hash
// matching again, only an inspection of the raw key spelling can tell the
// tampered bytes apart from a legitimately written record.
func launchWireWithCaseVariantField(t *testing.T, wire []byte, bodyKey, field, variantKey string, value json.RawMessage) []byte {
	t.Helper()
	if variantKey == field || !strings.EqualFold(variantKey, field) {
		t.Fatalf("variant %q must be a different spelling of %q", variantKey, field)
	}
	decoder := json.NewDecoder(bytes.NewReader(wire))
	decoder.UseNumber()
	var envelope map[string]any
	if err := decoder.Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	body, ok := envelope[bodyKey].(map[string]any)
	if !ok {
		t.Fatalf("the record envelope carries no %q object: %s", bodyKey, wire)
	}
	if _, present := body[field]; present {
		t.Fatalf("field %q is already present in the %s body: %s", field, bodyKey, wire)
	}
	body[variantKey] = value
	tampered, err := evidence.EncodeCanonical(envelope)
	if err != nil {
		t.Fatal(err)
	}
	// Re-seal: the decoder hashes the struct it rebuilt, so recomputing that
	// digest and writing it back makes the hash check pass by construction.
	var recordHash string
	switch bodyKey {
	case "receipt":
		var record AgentRunnerLaunchReceiptRecord
		if err := json.Unmarshal(tampered, &record); err != nil {
			t.Fatal(err)
		}
		recordHash, err = digestMessage(agentRunnerLaunchReceiptDomain, record.Receipt)
	case "identity":
		var record AgentRunnerLaunchIdentityRecord
		if err := json.Unmarshal(tampered, &record); err != nil {
			t.Fatal(err)
		}
		recordHash, err = digestMessage(agentRunnerLaunchIdentityDomain, record.Identity)
	default:
		t.Fatalf("unknown record body key %q", bodyKey)
	}
	if err != nil {
		t.Fatal(err)
	}
	envelope["recordHash"] = recordHash
	return launchWire(t, envelope)
}

// TestAgentRunnerLaunchRecordsRefuseCaseVariantNullSummaryFields pins the
// case-insensitive half of the null rule (P111 S2 F-04). The struct decoder
// treats {"RequestArgvDigest": null} exactly like the canonical spelling - it
// becomes the same nil pointer - so an exact-key raw check would let it pass as a
// pre-summary record while really claiming and withholding the field. Every case
// variant of every one of the six keys must be refused, while the truly absent
// key stays valid.
func TestAgentRunnerLaunchRecordsRefuseCaseVariantNullSummaryFields(t *testing.T) {
	request := replayStoreRequestRecord(t, "request-one")
	receipt := launchReceiptRecordFor(t, request)
	identity := launchIdentityRecordFor(t, receipt)
	receiptWire := launchWire(t, receipt)
	identityWire := launchWire(t, identity)

	// Positive control: a record whose summary keys are truly absent still decodes.
	if _, err := DecodeAgentRunnerLaunchReceiptRecord(receiptWire); err != nil {
		t.Fatalf("a truly pre-summary receipt must stay valid: %v", err)
	}
	if _, err := DecodeAgentRunnerLaunchIdentityRecord(identityWire); err != nil {
		t.Fatalf("a truly pre-summary identity must stay valid: %v", err)
	}

	for _, field := range agentRunnerLaunchRequestArgvFields {
		t.Run("receipt/"+field, func(t *testing.T) {
			variant := launchCaseVariant(field)
			tampered := launchWireWithCaseVariantField(t, receiptWire, "receipt", field, variant, json.RawMessage("null"))
			if _, err := DecodeAgentRunnerLaunchReceiptRecord(tampered); !errors.Is(err, ErrInvalidAgentRunnerLaunchReceipt) {
				t.Fatalf("a receipt with a case-variant null %q must be refused, got %v", variant, err)
			}
			// Validate alone cannot see the spelling: the null decodes to the same
			// nil pointer the hash was sealed over, so the raw key rule is the only
			// refusal that catches it.
			var decoded AgentRunnerLaunchReceiptRecord
			if err := json.Unmarshal(tampered, &decoded); err != nil {
				t.Fatal(err)
			}
			if err := ValidateAgentRunnerLaunchReceiptRecord(decoded); err != nil {
				t.Fatalf("control: the case-variant null must stay invisible to Validate, got %v", err)
			}
		})
	}

	for _, field := range agentRunnerLaunchSpawnArgvFields {
		t.Run("identity/"+field, func(t *testing.T) {
			variant := launchCaseVariant(field)
			tampered := launchWireWithCaseVariantField(t, identityWire, "identity", field, variant, json.RawMessage("null"))
			if _, err := DecodeAgentRunnerLaunchIdentityRecord(tampered); !errors.Is(err, ErrInvalidAgentRunnerLaunchIdentity) {
				t.Fatalf("an identity with a case-variant null %q must be refused, got %v", variant, err)
			}
			var decoded AgentRunnerLaunchIdentityRecord
			if err := json.Unmarshal(tampered, &decoded); err != nil {
				t.Fatal(err)
			}
			if err := ValidateAgentRunnerLaunchIdentityRecord(decoded); err != nil {
				t.Fatalf("control: the case-variant null must stay invisible to Validate, got %v", err)
			}
		})
	}

	// The other half of the rule, confirmed rather than assumed: a case variant
	// that carries a value needs no branch of its own. The value decodes into the
	// canonical field, and the existing all-or-none rule refuses the record because
	// the other two keys of the triple are absent.
	for _, field := range []string{agentRunnerLaunchRequestArgvFields[0], agentRunnerLaunchSpawnArgvFields[2]} {
		t.Run("lone non-null case variant/"+field, func(t *testing.T) {
			variant := launchCaseVariant(field)
			// The variant must carry a value the field's own Go type accepts: a
			// quoted string for a digest, a bare number for a count.
			value := json.RawMessage(`"` + strings.Repeat("a", 64) + `"`)
			if strings.HasSuffix(field, "Bytes") || strings.HasSuffix(field, "TokenCount") {
				value = json.RawMessage("7")
			}
			if strings.HasPrefix(field, "request") {
				tampered := launchWireWithCaseVariantField(t, receiptWire, "receipt", field, variant, value)
				_, err := DecodeAgentRunnerLaunchReceiptRecord(tampered)
				if !errors.Is(err, ErrInvalidAgentRunnerLaunchReceipt) || !strings.Contains(err.Error(), "incomplete argv summary") {
					t.Fatalf("a lone non-null case variant %q must fail the all-or-none rule, got %v", variant, err)
				}
				return
			}
			tampered := launchWireWithCaseVariantField(t, identityWire, "identity", field, variant, value)
			_, err := DecodeAgentRunnerLaunchIdentityRecord(tampered)
			if !errors.Is(err, ErrInvalidAgentRunnerLaunchIdentity) || !strings.Contains(err.Error(), "incomplete argv summary") {
				t.Fatalf("a lone non-null case variant %q must fail the all-or-none rule, got %v", variant, err)
			}
		})
	}
}

// launchResealedRecordHash recomputes the recordHash of a tampered record over the
// struct the decoder rebuilds from it, so a test that inspects raw spelling is not
// also re-testing the hash rule.
func launchResealedRecordHash(t *testing.T, wire []byte, bodyKey string) string {
	t.Helper()
	var envelope map[string]any
	decoder := json.NewDecoder(bytes.NewReader(wire))
	decoder.UseNumber()
	if err := decoder.Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	var recordHash string
	var err error
	switch bodyKey {
	case "receipt":
		var record AgentRunnerLaunchReceiptRecord
		if unmarshalErr := json.Unmarshal(wire, &record); unmarshalErr != nil {
			t.Fatal(unmarshalErr)
		}
		recordHash, err = digestMessage(agentRunnerLaunchReceiptDomain, record.Receipt)
	case "identity":
		var record AgentRunnerLaunchIdentityRecord
		if unmarshalErr := json.Unmarshal(wire, &record); unmarshalErr != nil {
			t.Fatal(unmarshalErr)
		}
		recordHash, err = digestMessage(agentRunnerLaunchIdentityDomain, record.Identity)
	default:
		t.Fatalf("unknown record body key %q", bodyKey)
	}
	if err != nil {
		t.Fatal(err)
	}
	envelope["recordHash"] = recordHash
	return string(launchWire(t, envelope))
}

// launchWireWithOuterKeyVariant re-spells the record wrapper key ("receipt" /
// "identity") with a case variant and optionally inserts an explicit JSON null for
// one body field. The recordHash is re-sealed over the struct the decoder rebuilds,
// so a refusal can only come from the raw-document rule, never from a stale digest.
func launchWireWithOuterKeyVariant(t *testing.T, wire []byte, bodyKey, variantBodyKey, nullField string) []byte {
	t.Helper()
	if variantBodyKey == bodyKey || !strings.EqualFold(variantBodyKey, bodyKey) {
		t.Fatalf("outer variant %q must be a different spelling of %q", variantBodyKey, bodyKey)
	}
	var envelope map[string]any
	decoder := json.NewDecoder(bytes.NewReader(wire))
	decoder.UseNumber()
	if err := decoder.Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	body, ok := envelope[bodyKey].(map[string]any)
	if !ok {
		t.Fatalf("the record envelope carries no %q object: %s", bodyKey, wire)
	}
	delete(envelope, bodyKey)
	if nullField != "" {
		if _, present := body[nullField]; present {
			t.Fatalf("field %q is already present in the %s body: %s", nullField, bodyKey, wire)
		}
		body[nullField] = nil
	}
	envelope[variantBodyKey] = body
	respelled, err := evidence.EncodeCanonical(envelope)
	if err != nil {
		t.Fatal(err)
	}
	return []byte(launchResealedRecordHash(t, respelled, bodyKey))
}

// launchWireWithRespelledFields re-spells present body keys of a record and
// re-seals the recordHash, producing a complete, consistent summary written in
// another case rather than a tampered one.
func launchWireWithRespelledFields(t *testing.T, wire []byte, bodyKey string, renames map[string]string) []byte {
	t.Helper()
	var envelope map[string]any
	decoder := json.NewDecoder(bytes.NewReader(wire))
	decoder.UseNumber()
	if err := decoder.Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	body, ok := envelope[bodyKey].(map[string]any)
	if !ok {
		t.Fatalf("the record envelope carries no %q object: %s", bodyKey, wire)
	}
	for field, variant := range renames {
		if variant == field || !strings.EqualFold(variant, field) {
			t.Fatalf("variant %q must be a different spelling of %q", variant, field)
		}
		value, present := body[field]
		if !present {
			t.Fatalf("field %q is absent from the %s body: %s", field, bodyKey, wire)
		}
		delete(body, field)
		body[variant] = value
	}
	respelled, err := evidence.EncodeCanonical(envelope)
	if err != nil {
		t.Fatal(err)
	}
	return []byte(launchResealedRecordHash(t, respelled, bodyKey))
}

// TestAgentRunnerLaunchRecordsRefuseOuterCaseVariantNullSummaryFields pins the
// outer half of the null rule (P111 S2 F-04 residual). The record decoder binds the
// wrapper key "receipt"/"identity" case-insensitively as well, so a record written
// as {"Receipt": {...}} decodes into the very same struct. A check that looked up
// the canonical wrapper key skipped that whole body, letting an explicit null pass
// as a pre-summary record; the document-wide scan refuses it, while a case-variant
// wrapper with no null stays valid.
func TestAgentRunnerLaunchRecordsRefuseOuterCaseVariantNullSummaryFields(t *testing.T) {
	request := replayStoreRequestRecord(t, "request-one")
	receipt := launchReceiptRecordFor(t, request)
	identity := launchIdentityRecordFor(t, receipt)
	receiptWire := launchWire(t, receipt)
	identityWire := launchWire(t, identity)

	// Positive controls: truly pre-summary records stay valid, and so does the same
	// record written under a case-variant wrapper key. The spelling alone is not a
	// defect; only a null under it is.
	if _, err := DecodeAgentRunnerLaunchReceiptRecord(receiptWire); err != nil {
		t.Fatalf("a truly pre-summary receipt must stay valid: %v", err)
	}
	if _, err := DecodeAgentRunnerLaunchIdentityRecord(identityWire); err != nil {
		t.Fatalf("a truly pre-summary identity must stay valid: %v", err)
	}
	if _, err := DecodeAgentRunnerLaunchReceiptRecord(launchWireWithOuterKeyVariant(t, receiptWire, "receipt", "Receipt", "")); err != nil {
		t.Fatalf("a case-variant wrapper key alone must stay valid: %v", err)
	}
	if _, err := DecodeAgentRunnerLaunchIdentityRecord(launchWireWithOuterKeyVariant(t, identityWire, "identity", "Identity", "")); err != nil {
		t.Fatalf("a case-variant wrapper key alone must stay valid: %v", err)
	}

	for _, field := range agentRunnerLaunchRequestArgvFields {
		t.Run("Receipt/"+field, func(t *testing.T) {
			tampered := launchWireWithOuterKeyVariant(t, receiptWire, "receipt", "Receipt", field)
			var decoded AgentRunnerLaunchReceiptRecord
			if err := json.Unmarshal(tampered, &decoded); err != nil {
				t.Fatal(err)
			}
			// Control: the variant wrapper binds, the null is invisible to the struct
			// decode and the re-sealed hash matches, so Validate accepts the record.
			// Only the raw-document scan can refuse it - the exact outer-key lookup
			// this test replaces could not see the body at all.
			expected, err := digestMessage(agentRunnerLaunchReceiptDomain, decoded.Receipt)
			if err != nil {
				t.Fatal(err)
			}
			if expected != decoded.RecordHash {
				t.Fatalf("control: recomputed recordHash %s must equal the retained %s", expected, decoded.RecordHash)
			}
			if err := ValidateAgentRunnerLaunchReceiptRecord(decoded); err != nil {
				t.Fatalf("control: the outer-variant null must stay structurally valid, got %v", err)
			}
			if _, err := DecodeAgentRunnerLaunchReceiptRecord(tampered); !errors.Is(err, ErrInvalidAgentRunnerLaunchReceipt) {
				t.Fatalf("a receipt under a case-variant wrapper with an explicit null %q must be refused, got %v", field, err)
			}
		})
	}

	for _, field := range agentRunnerLaunchSpawnArgvFields {
		t.Run("Identity/"+field, func(t *testing.T) {
			tampered := launchWireWithOuterKeyVariant(t, identityWire, "identity", "Identity", field)
			var decoded AgentRunnerLaunchIdentityRecord
			if err := json.Unmarshal(tampered, &decoded); err != nil {
				t.Fatal(err)
			}
			expected, err := digestMessage(agentRunnerLaunchIdentityDomain, decoded.Identity)
			if err != nil {
				t.Fatal(err)
			}
			if expected != decoded.RecordHash {
				t.Fatalf("control: recomputed recordHash %s must equal the retained %s", expected, decoded.RecordHash)
			}
			if err := ValidateAgentRunnerLaunchIdentityRecord(decoded); err != nil {
				t.Fatalf("control: the outer-variant null must stay structurally valid, got %v", err)
			}
			if _, err := DecodeAgentRunnerLaunchIdentityRecord(tampered); !errors.Is(err, ErrInvalidAgentRunnerLaunchIdentity) {
				t.Fatalf("an identity under a case-variant wrapper with an explicit null %q must be refused, got %v", field, err)
			}
		})
	}

	// A record wrapped one level deeper cannot decode at all; the depth-agnostic
	// scan is pinned separately by TestAgentRunnerLaunchNullSummaryScanCoversEveryLevel.
	var envelope map[string]any
	if err := json.Unmarshal(receiptWire, &envelope); err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeAgentRunnerLaunchReceiptRecord(launchWire(t, map[string]any{"envelope": envelope})); err == nil {
		t.Fatal("a record nested one level deeper must not decode")
	}
}

// TestAgentRunnerLaunchNullSummaryScanCoversEveryLevel pins the document-level
// traversal itself (P111 S2 F-04 residual): the null rule is applied to every
// object of the decoded document, whatever its depth or container, so no spelling
// or nesting can route around it. Inputs outside the rule - a value under any of
// the six keys, an unrelated null, a malformed document - are left to the record
// rules and the strict decoder.
func TestAgentRunnerLaunchNullSummaryScanCoversEveryLevel(t *testing.T) {
	fields := agentRunnerLaunchRequestArgvFields
	cases := []struct {
		name     string
		document any
	}{
		{
			name:     "null under a case-variant wrapper",
			document: map[string]any{"Receipt": map[string]any{"requestArgvDigest": nil}},
		},
		{
			name:     "null under two nested objects",
			document: map[string]any{"outer": map[string]any{"inner": map[string]any{"RequestArgvDigest": nil}}},
		},
		{
			name:     "null inside an array element",
			document: map[string]any{"records": []any{map[string]any{"requestArgvDigest": nil}}},
		},
		{
			name:     "null inside an array inside an object",
			document: map[string]any{"outer": map[string]any{"records": []any{"plain", map[string]any{"REQUESTARGVDIGEST": nil}}}},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if err := rejectNullArgvSummaryFields(launchWire(t, testCase.document), fields, ErrInvalidAgentRunnerLaunchReceipt); !errors.Is(err, ErrInvalidAgentRunnerLaunchReceipt) {
				t.Fatalf("a null at any depth must be refused, got %v", err)
			}
		})
	}

	benign := launchWire(t, map[string]any{"records": []any{map[string]any{"requestArgvDigest": strings.Repeat("a", 64)}}})
	if err := rejectNullArgvSummaryFields(benign, fields, ErrInvalidAgentRunnerLaunchReceipt); err != nil {
		t.Fatalf("a non-null key must not be refused by the null scan, got %v", err)
	}
	unrelated := launchWire(t, map[string]any{"records": []any{map[string]any{"note": nil}}})
	if err := rejectNullArgvSummaryFields(unrelated, fields, ErrInvalidAgentRunnerLaunchReceipt); err != nil {
		t.Fatalf("an unrelated null must not be refused by the null scan, got %v", err)
	}
	if err := rejectNullArgvSummaryFields([]byte("{"), fields, ErrInvalidAgentRunnerLaunchReceipt); err != nil {
		t.Fatalf("a malformed document must be left to the strict decoder, got %v", err)
	}
}

// TestAgentRunnerLaunchRecordsAcceptCompleteCaseVariantSummaryTriples pins the
// no-false-refusal half of the rule: a complete, consistent summary triple written
// entirely in case-variant keys is the canonical summary in another spelling, so it
// must still decode with every value intact.
func TestAgentRunnerLaunchRecordsAcceptCompleteCaseVariantSummaryTriples(t *testing.T) {
	request := replayStoreRequestRecord(t, "request-one")
	argv := []string{"--mode", "edit", "workspace/one"}

	receipt := launchReceiptRecordWithArgv(t, request, "agent-stub", argv)
	receiptRenames := map[string]string{}
	for _, field := range agentRunnerLaunchRequestArgvFields {
		receiptRenames[field] = launchCaseVariant(field)
	}
	respelledReceipt := launchWireWithRespelledFields(t, launchWire(t, receipt), "receipt", receiptRenames)
	for _, field := range agentRunnerLaunchRequestArgvFields {
		if strings.Contains(string(respelledReceipt), `"`+field+`"`) {
			t.Fatalf("the re-spelled receipt still carries the canonical %q key: %s", field, respelledReceipt)
		}
	}
	decodedReceipt, err := DecodeAgentRunnerLaunchReceiptRecord(respelledReceipt)
	if err != nil {
		t.Fatalf("a complete case-variant summary triple must stay valid: %v", err)
	}
	if decodedReceipt.Receipt.RequestArgvDigest == nil ||
		argvDigestText(decodedReceipt.Receipt.RequestArgvDigest) != argvDigestText(receipt.Receipt.RequestArgvDigest) ||
		argvCountValue(decodedReceipt.Receipt.RequestArgvTokenCount) != argvCountValue(receipt.Receipt.RequestArgvTokenCount) ||
		argvCountValue(decodedReceipt.Receipt.RequestArgvBytes) != argvCountValue(receipt.Receipt.RequestArgvBytes) {
		t.Fatalf("the re-spelled receipt lost its summary: %+v", decodedReceipt.Receipt)
	}

	identity := launchIdentityRecordWithArgv(t, receipt, "agent-stub", argv)
	identityRenames := map[string]string{}
	for _, field := range agentRunnerLaunchSpawnArgvFields {
		identityRenames[field] = launchCaseVariant(field)
	}
	respelledIdentity := launchWireWithRespelledFields(t, launchWire(t, identity), "identity", identityRenames)
	for _, field := range agentRunnerLaunchSpawnArgvFields {
		if strings.Contains(string(respelledIdentity), `"`+field+`"`) {
			t.Fatalf("the re-spelled identity still carries the canonical %q key: %s", field, respelledIdentity)
		}
	}
	decodedIdentity, err := DecodeAgentRunnerLaunchIdentityRecord(respelledIdentity)
	if err != nil {
		t.Fatalf("a complete case-variant spawn summary triple must stay valid: %v", err)
	}
	if decodedIdentity.Identity.SpawnArgvDigest == nil ||
		argvDigestText(decodedIdentity.Identity.SpawnArgvDigest) != argvDigestText(identity.Identity.SpawnArgvDigest) ||
		argvCountValue(decodedIdentity.Identity.SpawnArgvTokenCount) != argvCountValue(identity.Identity.SpawnArgvTokenCount) ||
		argvCountValue(decodedIdentity.Identity.SpawnArgvBytes) != argvCountValue(identity.Identity.SpawnArgvBytes) {
		t.Fatalf("the re-spelled identity lost its summary: %+v", decodedIdentity.Identity)
	}
}
