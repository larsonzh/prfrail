//go:build windows && !c6slot

package adapters

import (
	"errors"
	"io/fs"
	"os"
	"testing"
)

// The default Windows build (!c6slot) carries no C6 evidence entry (scheme X):
// the production evidence set stays empty, every class and platform resolves
// unproven, and RecordRequest keeps refusing before any write (fail-closed).
// P134 fix round 7 (MEDIUM): this file is compiled only for windows && !c6slot
// and explicitly asserts unproven; it never skips based on the tested resolver
// result, so a default-build regression to proven fails instead of skipping.
func TestPublicationDurabilityForProductionEvidenceIsUnprovenWindows(t *testing.T) {

	if got := len(publicationDurabilityProductionEvidence); got != 0 {
		t.Fatalf("default Windows build production evidence set has %d entries, want empty", got)
	}
	for _, recordClass := range []AgentRunnerReplayRecordClass{
		RecordClassRequestCompletion,
		RecordClassLaunch,
		RecordClassTerminal,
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
	if got := store.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch durability = %s, want unproven", got)
	}
	if got := store.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal durability = %s, want unproven", got)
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
