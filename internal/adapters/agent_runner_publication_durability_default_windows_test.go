//go:build windows && !c6slot

package adapters

import (
	"errors"
	"io/fs"
	"os"
	"testing"
)

// The default Windows build (!c6slot) carries no C6 evidence entry: the
// production evidence set stays empty, every class and platform resolves
// unproven, and every publication point keeps refusing before any write
// (fail-closed).
// P134 fix round 7 (MEDIUM): this file is compiled only for windows && !c6slot
// and explicitly asserts unproven; it never skips based on the tested resolver
// result, so a default-build regression to proven fails instead of skipping.
func TestPublicationDurabilityForProductionEvidenceIsUnprovenWindows(t *testing.T) {
	if got := len(publicationDurabilityProductionEvidence); got != 0 {
		t.Fatalf("default Windows build production evidence set has %d entries, want empty", got)
	}
	for _, recordClass := range []AgentRunnerReplayRecordClass{
		RecordClassRequestCompletion,
		RecordClassLaunchIntent,
		RecordClassLaunchIdentity,
		RecordClassTerminalIntent,
		RecordClassTerminalClosure,
	} {
		if got := PublicationDurabilityFor("windows", "", recordClass); got != PublishDurabilityUnproven {
			t.Fatalf("windows record class %q durability = %s, want unproven", recordClass, got)
		}
		if got := PublicationDurabilityFor("linux", "local-unix-filesystem", recordClass); got != PublishDurabilityUnproven {
			t.Fatalf("production evidence set is empty, so %q on linux must also resolve unproven, got %s", recordClass, got)
		}
	}
}

func TestAgentRunnerReplayStoreProductionRecordRequestRefusesWindows(t *testing.T) {
	store, err := newAgentRunnerReplayStoreAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if got := store.PublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("R/C durability = %s, want unproven", got)
	}
	if got := store.LaunchIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch-intent durability = %s, want unproven", got)
	}
	if got := store.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch-identity durability = %s, want unproven", got)
	}
	if got := store.TerminalIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal-intent durability = %s, want unproven", got)
	}
	if got := store.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal-closure durability = %s, want unproven", got)
	}
	if got := store.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("legacy launch aggregate durability = %s, want unproven", got)
	}
	if got := store.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("legacy terminal aggregate durability = %s, want unproven", got)
	}
	request := replayStoreRequestRecord(t, "request-p127")
	decision, err := store.RecordRequest(request)
	if !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("expected durability-unproven error, got decision=%q err=%v", decision, err)
	}
	if decision == AgentRunnerReplayDecisionFirstDispatch {
		t.Fatal("unproven durability must never return first-dispatch")
	}
	path, pathErr := store.requestPath(request.Request.RequestID)
	if pathErr != nil {
		t.Fatal(pathErr)
	}
	if _, statErr := os.Stat(path); !errors.Is(statErr, fs.ErrNotExist) {
		t.Fatalf("an unproven request must not create a request file, stat error = %v", statErr)
	}
}

// TestP141DefaultWindowsPublicationPointsRefuseZeroWrites pins the P141
// re-mapped publication gates on the default Windows build: every one of the
// four L/T publication points refuses with the exact record-class refusal
// wording and leaves no file behind.
func TestP141DefaultWindowsPublicationPointsRefuseZeroWrites(t *testing.T) {
	store, err := newAgentRunnerReplayStoreAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	request := replayStoreRequestRecord(t, "request-p141")
	receipt := launchReceiptRecordFor(t, request)
	identity := launchIdentityRecordFor(t, receipt)
	intent := terminalIntentRecordFor(t, request, "completion-p141")
	closure := terminalClosureRecordFor(t, intent)

	launchPath, err := store.launchReceiptPath(request.Request.RequestID)
	if err != nil {
		t.Fatal(err)
	}
	identityPath, err := store.launchIdentityPath(receipt.Receipt.LaunchID)
	if err != nil {
		t.Fatal(err)
	}
	intentPath, err := store.terminalIntentPath(request.Request.RequestID)
	if err != nil {
		t.Fatal(err)
	}
	closurePath, err := store.terminalClosurePath(request.Request.RequestID)
	if err != nil {
		t.Fatal(err)
	}

	if decision, err := store.RecordLaunchReceipt(receipt); decision != "" || !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("RecordLaunchReceipt = decision=%q err=%v, want durability unproven", decision, err)
	} else if want := "AgentRunner replay store publication durability unproven: launch receipt publication"; err.Error() != want {
		t.Fatalf("launch receipt refusal error = %q, want exact %q", err.Error(), want)
	}
	if replay, err := store.RecordLaunchIdentity(identity); replay || !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("RecordLaunchIdentity = replay=%t err=%v, want durability unproven", replay, err)
	} else if want := "AgentRunner replay store publication durability unproven: process identity publication"; err.Error() != want {
		t.Fatalf("process identity refusal error = %q, want exact %q", err.Error(), want)
	}
	if decision, err := store.RecordTerminalIntent(intent); decision != "" || !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("RecordTerminalIntent = decision=%q err=%v, want durability unproven", decision, err)
	} else if want := "AgentRunner replay store publication durability unproven: terminal intent publication"; err.Error() != want {
		t.Fatalf("terminal intent refusal error = %q, want exact %q", err.Error(), want)
	}
	if replay, err := store.RecordTerminalClosure(closure); replay || !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("RecordTerminalClosure = replay=%t err=%v, want durability unproven", replay, err)
	} else if want := "AgentRunner replay store publication durability unproven: terminal closure publication"; err.Error() != want {
		t.Fatalf("terminal closure refusal error = %q, want exact %q", err.Error(), want)
	}

	for _, path := range []string{launchPath, identityPath, intentPath, closurePath} {
		if _, statErr := os.Stat(path); !errors.Is(statErr, fs.ErrNotExist) {
			t.Fatalf("a refused publication must not create %s, stat error = %v", path, statErr)
		}
	}
}
