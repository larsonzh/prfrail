//go:build windows

package adapters

import (
	"errors"
	"io/fs"
	"os"
	"testing"
)

func TestPublicationDurabilityForProductionEvidenceIsUnprovenWindows(t *testing.T) {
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
