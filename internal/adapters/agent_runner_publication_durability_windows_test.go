//go:build windows

package adapters

import "testing"

// TestResolvePublicationDurabilityFalsifiableMatrix pins the pure resolver
// semantics (missing requirement, counterexample precedence, cross-class,
// cross-platform, cross-premise) in every Windows build. The production
// evidence set itself is pinned separately by build variant:
// agent_runner_publication_durability_default_windows_test.go (!c6slot) and
// agent_runner_publication_durability_c6slot_windows_test.go (windows && c6slot).
func TestResolvePublicationDurabilityFalsifiableMatrix(t *testing.T) {
	const (
		platform = "windows"
		premise  = "c6-slot"
	)
	complete := publicationDurabilityEvidence{
		Platform:           platform,
		Premise:            premise,
		RecordClass:        RecordClassRequestCompletion,
		InjectionEvidence:  true,
		DiscriminatingGate: true,
		MechanismEvidence:  true,
	}
	counterexample := publicationDurabilityEvidence{
		Platform:           platform,
		Premise:            premise,
		RecordClass:        RecordClassRequestCompletion,
		InjectionEvidence:  true,
		DiscriminatingGate: true,
		MechanismEvidence:  true,
		Counterexample:     true,
	}
	for _, testCase := range []struct {
		name       string
		record     AgentRunnerReplayRecordClass
		evidence   []publicationDurabilityEvidence
		wantResult PublishDurability
	}{
		{name: "empty evidence", record: RecordClassRequestCompletion, wantResult: PublishDurabilityUnproven},
		{name: "all requirements and covering class", record: RecordClassRequestCompletion, evidence: []publicationDurabilityEvidence{complete}, wantResult: PublishDurabilityProven},
		{name: "missing injection evidence", record: RecordClassRequestCompletion, evidence: []publicationDurabilityEvidence{{Platform: platform, Premise: premise, RecordClass: RecordClassRequestCompletion, DiscriminatingGate: true, MechanismEvidence: true}}, wantResult: PublishDurabilityUnproven},
		{name: "missing discriminating gate", record: RecordClassRequestCompletion, evidence: []publicationDurabilityEvidence{{Platform: platform, Premise: premise, RecordClass: RecordClassRequestCompletion, InjectionEvidence: true, MechanismEvidence: true}}, wantResult: PublishDurabilityUnproven},
		{name: "missing mechanism evidence", record: RecordClassRequestCompletion, evidence: []publicationDurabilityEvidence{{Platform: platform, Premise: premise, RecordClass: RecordClassRequestCompletion, InjectionEvidence: true, DiscriminatingGate: true}}, wantResult: PublishDurabilityUnproven},
		{name: "attributable counterexample", record: RecordClassRequestCompletion, evidence: []publicationDurabilityEvidence{complete, counterexample}, wantResult: PublishDurabilityUnproven},
		{name: "covering class only", record: RecordClassLaunch, evidence: []publicationDurabilityEvidence{complete}, wantResult: PublishDurabilityUnproven},
		{name: "other premise", record: RecordClassRequestCompletion, evidence: []publicationDurabilityEvidence{{Platform: platform, Premise: "other", RecordClass: RecordClassRequestCompletion, InjectionEvidence: true, DiscriminatingGate: true, MechanismEvidence: true}}, wantResult: PublishDurabilityUnproven},
		{name: "other platform", record: RecordClassRequestCompletion, evidence: []publicationDurabilityEvidence{{Platform: "linux", Premise: premise, RecordClass: RecordClassRequestCompletion, InjectionEvidence: true, DiscriminatingGate: true, MechanismEvidence: true}}, wantResult: PublishDurabilityUnproven},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			got := resolvePublicationDurability(platform, premise, testCase.record, testCase.evidence)
			if got != testCase.wantResult {
				t.Fatalf("resolved durability = %s, want %s", got, testCase.wantResult)
			}
		})
	}
}

func TestAgentRunnerReplayStoreLaunchAndTerminalDoNotInheritRequestCompletionDurabilityWindows(t *testing.T) {
	store, err := newAgentRunnerReplayStoreAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store.publicationDurability = PublishDurabilityProven
	if got := store.PublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("R/C durability = %s, want proven after the test seam", got)
	}
	if got := store.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("R/C evidence must not make launch durability proven, got %s", got)
	}
	if got := store.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("R/C evidence must not make terminal durability proven, got %s", got)
	}
	proven := resolvePublicationDurability("windows", "", RecordClassRequestCompletion, []publicationDurabilityEvidence{{
		Platform:           "windows",
		Premise:            "",
		RecordClass:        RecordClassRequestCompletion,
		InjectionEvidence:  true,
		DiscriminatingGate: true,
		MechanismEvidence:  true,
	}})
	if proven != PublishDurabilityProven {
		t.Fatalf("resolver-level R/C evidence should be proven, got %s", proven)
	}
	for _, recordClass := range []AgentRunnerReplayRecordClass{RecordClassLaunch, RecordClassTerminal} {
		if got := resolvePublicationDurability("windows", "", recordClass, []publicationDurabilityEvidence{{
			Platform:           "windows",
			Premise:            "",
			RecordClass:        RecordClassRequestCompletion,
			InjectionEvidence:  true,
			DiscriminatingGate: true,
			MechanismEvidence:  true,
		}}); got != PublishDurabilityUnproven {
			t.Fatalf("R/C evidence must not cover %q at resolver level, got %s", recordClass, got)
		}
	}
}
