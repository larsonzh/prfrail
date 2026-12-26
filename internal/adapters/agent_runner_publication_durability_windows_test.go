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
	completeLaunchIntent := complete
	completeLaunchIntent.RecordClass = RecordClassLaunchIntent
	completeTerminalIntent := complete
	completeTerminalIntent.RecordClass = RecordClassTerminalIntent
	counterexample := complete
	counterexample.Counterexample = true
	counterexampleLaunchIntent := completeLaunchIntent
	counterexampleLaunchIntent.Counterexample = true
	counterexampleTerminalIntent := completeTerminalIntent
	counterexampleTerminalIntent.Counterexample = true
	allComplete := []publicationDurabilityEvidence{complete, completeLaunchIntent, completeTerminalIntent}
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
		{name: "launch-intent complete evidence", record: RecordClassLaunchIntent, evidence: []publicationDurabilityEvidence{completeLaunchIntent}, wantResult: PublishDurabilityProven},
		{name: "terminal-intent complete evidence", record: RecordClassTerminalIntent, evidence: []publicationDurabilityEvidence{completeTerminalIntent}, wantResult: PublishDurabilityProven},
		{name: "launch-identity has no entry", record: RecordClassLaunchIdentity, evidence: allComplete, wantResult: PublishDurabilityUnproven},
		{name: "terminal-closure has no entry", record: RecordClassTerminalClosure, evidence: allComplete, wantResult: PublishDurabilityUnproven},
		{name: "request-completion evidence does not cover launch-intent", record: RecordClassLaunchIntent, evidence: []publicationDurabilityEvidence{complete}, wantResult: PublishDurabilityUnproven},
		{name: "request-completion evidence does not cover launch-identity", record: RecordClassLaunchIdentity, evidence: []publicationDurabilityEvidence{complete}, wantResult: PublishDurabilityUnproven},
		{name: "request-completion evidence does not cover terminal-intent", record: RecordClassTerminalIntent, evidence: []publicationDurabilityEvidence{complete}, wantResult: PublishDurabilityUnproven},
		{name: "request-completion evidence does not cover terminal-closure", record: RecordClassTerminalClosure, evidence: []publicationDurabilityEvidence{complete}, wantResult: PublishDurabilityUnproven},
		{name: "launch-intent evidence does not cover request-completion", record: RecordClassRequestCompletion, evidence: []publicationDurabilityEvidence{completeLaunchIntent}, wantResult: PublishDurabilityUnproven},
		{name: "launch-intent evidence does not cover launch-identity", record: RecordClassLaunchIdentity, evidence: []publicationDurabilityEvidence{completeLaunchIntent}, wantResult: PublishDurabilityUnproven},
		{name: "launch-intent evidence does not cover terminal-intent", record: RecordClassTerminalIntent, evidence: []publicationDurabilityEvidence{completeLaunchIntent}, wantResult: PublishDurabilityUnproven},
		{name: "launch-intent evidence does not cover terminal-closure", record: RecordClassTerminalClosure, evidence: []publicationDurabilityEvidence{completeLaunchIntent}, wantResult: PublishDurabilityUnproven},
		{name: "terminal-intent evidence does not cover request-completion", record: RecordClassRequestCompletion, evidence: []publicationDurabilityEvidence{completeTerminalIntent}, wantResult: PublishDurabilityUnproven},
		{name: "terminal-intent evidence does not cover launch-intent", record: RecordClassLaunchIntent, evidence: []publicationDurabilityEvidence{completeTerminalIntent}, wantResult: PublishDurabilityUnproven},
		{name: "terminal-intent evidence does not cover launch-identity", record: RecordClassLaunchIdentity, evidence: []publicationDurabilityEvidence{completeTerminalIntent}, wantResult: PublishDurabilityUnproven},
		{name: "terminal-intent evidence does not cover terminal-closure", record: RecordClassTerminalClosure, evidence: []publicationDurabilityEvidence{completeTerminalIntent}, wantResult: PublishDurabilityUnproven},
		{name: "counterexample overrides launch-intent complete evidence", record: RecordClassLaunchIntent, evidence: []publicationDurabilityEvidence{completeLaunchIntent, counterexampleLaunchIntent}, wantResult: PublishDurabilityUnproven},
		{name: "counterexample overrides terminal-intent complete evidence", record: RecordClassTerminalIntent, evidence: []publicationDurabilityEvidence{completeTerminalIntent, counterexampleTerminalIntent}, wantResult: PublishDurabilityUnproven},
		{name: "terminal-intent counterexample does not veto launch-intent complete evidence", record: RecordClassLaunchIntent, evidence: []publicationDurabilityEvidence{completeLaunchIntent, counterexampleTerminalIntent}, wantResult: PublishDurabilityProven},
		{name: "request-completion counterexample does not veto launch-intent complete evidence", record: RecordClassLaunchIntent, evidence: []publicationDurabilityEvidence{completeLaunchIntent, counterexample}, wantResult: PublishDurabilityProven},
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
	for _, testCase := range []struct {
		name string
		got  PublishDurability
	}{
		{name: "launch-intent", got: store.LaunchIntentPublicationDurability()},
		{name: "launch-identity", got: store.LaunchIdentityPublicationDurability()},
		{name: "terminal-intent", got: store.TerminalIntentPublicationDurability()},
		{name: "terminal-closure", got: store.TerminalClosurePublicationDurability()},
		{name: "legacy launch aggregate", got: store.LaunchPublicationDurability()},
		{name: "legacy terminal aggregate", got: store.TerminalPublicationDurability()},
	} {
		if testCase.got != PublishDurabilityUnproven {
			t.Fatalf("R/C evidence must not make %s durability proven, got %s", testCase.name, testCase.got)
		}
	}
	rcEvidence := []publicationDurabilityEvidence{{
		Platform:           "windows",
		Premise:            "",
		RecordClass:        RecordClassRequestCompletion,
		InjectionEvidence:  true,
		DiscriminatingGate: true,
		MechanismEvidence:  true,
	}}
	proven := resolvePublicationDurability("windows", "", RecordClassRequestCompletion, rcEvidence)
	if proven != PublishDurabilityProven {
		t.Fatalf("resolver-level R/C evidence should be proven, got %s", proven)
	}
	for _, recordClass := range []AgentRunnerReplayRecordClass{
		RecordClassLaunchIntent,
		RecordClassLaunchIdentity,
		RecordClassTerminalIntent,
		RecordClassTerminalClosure,
	} {
		if got := resolvePublicationDurability("windows", "", recordClass, rcEvidence); got != PublishDurabilityUnproven {
			t.Fatalf("R/C evidence must not cover %q at resolver level, got %s", recordClass, got)
		}
	}
	launchIntentEvidence := []publicationDurabilityEvidence{{
		Platform:           "windows",
		Premise:            "",
		RecordClass:        RecordClassLaunchIntent,
		InjectionEvidence:  true,
		DiscriminatingGate: true,
		MechanismEvidence:  true,
	}}
	if got := resolvePublicationDurability("windows", "", RecordClassLaunchIntent, launchIntentEvidence); got != PublishDurabilityProven {
		t.Fatalf("resolver-level launch-intent evidence should be proven, got %s", got)
	}
	for _, recordClass := range []AgentRunnerReplayRecordClass{
		RecordClassRequestCompletion,
		RecordClassLaunchIdentity,
		RecordClassTerminalIntent,
		RecordClassTerminalClosure,
	} {
		if got := resolvePublicationDurability("windows", "", recordClass, launchIntentEvidence); got != PublishDurabilityUnproven {
			t.Fatalf("launch-intent evidence must not cover %q at resolver level, got %s", recordClass, got)
		}
	}
	terminalIntentEvidence := []publicationDurabilityEvidence{{
		Platform:           "windows",
		Premise:            "",
		RecordClass:        RecordClassTerminalIntent,
		InjectionEvidence:  true,
		DiscriminatingGate: true,
		MechanismEvidence:  true,
	}}
	if got := resolvePublicationDurability("windows", "", RecordClassTerminalIntent, terminalIntentEvidence); got != PublishDurabilityProven {
		t.Fatalf("resolver-level terminal-intent evidence should be proven, got %s", got)
	}
	for _, recordClass := range []AgentRunnerReplayRecordClass{
		RecordClassRequestCompletion,
		RecordClassLaunchIntent,
		RecordClassLaunchIdentity,
		RecordClassTerminalClosure,
	} {
		if got := resolvePublicationDurability("windows", "", recordClass, terminalIntentEvidence); got != PublishDurabilityUnproven {
			t.Fatalf("terminal-intent evidence must not cover %q at resolver level, got %s", recordClass, got)
		}
	}
}
