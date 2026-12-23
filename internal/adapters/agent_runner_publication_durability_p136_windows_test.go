//go:build windows

package adapters

import "testing"

// TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows is the P136
// mechanical verification (stop-1 ruling item 3, D = honest unresolved):
//
//   - PublicationDurabilityFor("windows", "", Launch) == unproven
//   - PublicationDurabilityFor("windows", "", Terminal) == unproven
//
// in BOTH the default Windows build and the windows && c6slot build. The
// launch/terminal classes never inherit the single request-completion evidence
// entry, and no platform or premise may be extrapolated. Store-level
// LaunchPublicationDurability / TerminalPublicationDurability stay unproven even
// when the R/C store instance is marked proven by a test seam.
func TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows(t *testing.T) {
	for _, recordClass := range []AgentRunnerReplayRecordClass{RecordClassLaunch, RecordClassTerminal} {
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

	store, err := newAgentRunnerReplayStoreAt(t.TempDir())
	if err != nil {
		t.Fatalf("construct replay store: %v", err)
	}
	if got := store.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store launch durability = %s, want unproven", got)
	}
	if got := store.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store terminal durability = %s, want unproven", got)
	}
	// A proven R/C instance claim must never leak into the launch or terminal
	// record class (anti-extrapolation at the store-accessor level).
	store.publicationDurability = PublishDurabilityProven
	if got := store.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch durability after R/C proven seam = %s, want unproven", got)
	}
	if got := store.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal durability after R/C proven seam = %s, want unproven", got)
	}
}
