//go:build windows

package adapters

import "testing"

// TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows is the P136
// historical pin, re-pinned by P141 to the five-name record-class closed set
// (stop-1 ruling e: precise re-pin, no over-claiming in the c6slot build):
//
//   - LaunchIdentity and TerminalClosure have no evidence entry in any build:
//     ("windows", ""), ("windows", "other-premise") and
//     ("linux", "local-unix-filesystem") all resolve unproven.
//   - LaunchIntent and TerminalIntent are covered by the P139 entries in the
//     windows && c6slot build, so this file asserts them unproven only on
//     ("windows", "other-premise") and ("linux", "local-unix-filesystem"); the
//     ("windows", "") proven arm is pinned in
//     agent_runner_publication_durability_c6slot_windows_test.go.
//
// At the store level a fresh store reports every granular accessor unproven; a
// proven R/C seam never leaks into the four L/T classes; and a proven legacy
// intent-field seam never lifts launch-identity or terminal-closure (the legacy
// aggregates stay unproven because they are strict AND over intent + identity /
// intent + closure).
func TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows(t *testing.T) {
	alwaysUnproven := []AgentRunnerReplayRecordClass{
		RecordClassLaunchIdentity,
		RecordClassTerminalClosure,
	}
	for _, recordClass := range alwaysUnproven {
		if got := PublicationDurabilityFor("windows", "", recordClass); got != PublishDurabilityUnproven {
			t.Fatalf("PublicationDurabilityFor(windows, \"\", %q) = %s, want unproven", recordClass, got)
		}
		if got := PublicationDurabilityFor("windows", "other-premise", recordClass); got != PublishDurabilityUnproven {
			t.Fatalf("PublicationDurabilityFor(windows, other-premise, %q) = %s, want unproven", recordClass, got)
		}
		if got := PublicationDurabilityFor("linux", "local-unix-filesystem", recordClass); got != PublishDurabilityUnproven {
			t.Fatalf("PublicationDurabilityFor(linux, local-unix-filesystem, %q) = %s, want unproven", recordClass, got)
		}
	}
	for _, recordClass := range []AgentRunnerReplayRecordClass{RecordClassLaunchIntent, RecordClassTerminalIntent} {
		if got := PublicationDurabilityFor("windows", "other-premise", recordClass); got != PublishDurabilityUnproven {
			t.Fatalf("PublicationDurabilityFor(windows, other-premise, %q) = %s, want unproven", recordClass, got)
		}
		if got := PublicationDurabilityFor("linux", "local-unix-filesystem", recordClass); got != PublishDurabilityUnproven {
			t.Fatalf("PublicationDurabilityFor(linux, local-unix-filesystem, %q) = %s, want unproven", recordClass, got)
		}
	}

	store, err := newAgentRunnerReplayStoreAt(t.TempDir())
	if err != nil {
		t.Fatalf("construct replay store: %v", err)
	}
	if got := store.PublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store R/C durability = %s, want unproven", got)
	}
	if got := store.LaunchIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store launch-intent durability = %s, want unproven", got)
	}
	if got := store.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store launch-identity durability = %s, want unproven", got)
	}
	if got := store.TerminalIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store terminal-intent durability = %s, want unproven", got)
	}
	if got := store.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store terminal-closure durability = %s, want unproven", got)
	}
	if got := store.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store legacy launch aggregate = %s, want unproven", got)
	}
	if got := store.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store legacy terminal aggregate = %s, want unproven", got)
	}
	// A proven R/C instance claim must never leak into the four L/T classes
	// (anti-extrapolation at the store-accessor level).
	store.publicationDurability = PublishDurabilityProven
	if got := store.LaunchIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch-intent durability after R/C proven seam = %s, want unproven", got)
	}
	if got := store.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch-identity durability after R/C proven seam = %s, want unproven", got)
	}
	if got := store.TerminalIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal-intent durability after R/C proven seam = %s, want unproven", got)
	}
	if got := store.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal-closure durability after R/C proven seam = %s, want unproven", got)
	}
	// A proven legacy intent-field seam lifts only the intent record classes:
	// launch-identity and terminal-closure stay unproven, and the legacy
	// aggregates (strict AND) stay unproven too (anti-linkage arms).
	store.launchPublicationDurability = PublishDurabilityProven
	store.terminalPublicationDurability = PublishDurabilityProven
	if got := store.LaunchIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("launch-intent durability after intent seam = %s, want proven", got)
	}
	if got := store.TerminalIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("terminal-intent durability after intent seam = %s, want proven", got)
	}
	if got := store.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch-identity durability after intent seam = %s, want unproven", got)
	}
	if got := store.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal-closure durability after intent seam = %s, want unproven", got)
	}
	if got := store.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("legacy launch aggregate after intent seam = %s, want unproven (intent AND identity)", got)
	}
	if got := store.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("legacy terminal aggregate after intent seam = %s, want unproven (intent AND closure)", got)
	}
}
