package console

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/larsonzh/prfrail/internal/guard"
)

func p127NonCurrentIdentitySpec() guard.ProcessIdentitySpec {
	return guard.ProcessIdentitySpec{
		Kind:           guard.IdentityRestricted,
		RestrictedSIDs: []string{"S-1-1-0"},
	}
}

func TestAgentRunnerIdentitySelectionCurrentAlwaysPasses(t *testing.T) {
	for _, platform := range []string{"windows", "linux", "darwin"} {
		for _, spec := range []guard.ProcessIdentitySpec{
			{},
			{Kind: guard.IdentityCurrent},
		} {
			if err := agentRunnerValidateIdentitySelection(spec, platform); err != nil {
				t.Fatalf("current identity %+v on %s must pass, got %v", spec, platform, err)
			}
		}
	}
}

// TestAgentRunnerIdentitySelectionRefusesCurrentWithOptions pins R2-3: a
// current/empty kind that names an account or a SID list is refused at the C1
// selection gate with the identifiable refusal, on every platform and even when
// every prerequisite holds, instead of being classified as ordinary current.
func TestAgentRunnerIdentitySelectionRefusesCurrentWithOptions(t *testing.T) {
	specs := []guard.ProcessIdentitySpec{
		{Account: "someone"},
		{Kind: guard.IdentityCurrent, Account: "someone"},
		{DenyOnlySIDs: []string{"S-1-1-0"}},
		{Kind: guard.IdentityCurrent, RestrictedSIDs: []string{"S-1-5-11"}},
	}
	all := agentRunnerIdentitySelectionPrerequisites{
		identityAwareObservationWired: true,
		managedProvisioningAdmission:  true,
		publicationDurabilityProven:   true,
	}
	for _, spec := range specs {
		for _, platform := range []string{"windows", "linux", "darwin"} {
			err := agentRunnerValidateIdentitySelection(spec, platform)
			if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
				t.Fatalf("current identity with options %+v on %s must be refused, got %v", spec, platform, err)
			}
			if !strings.Contains(err.Error(), "must not carry an account or SID options") {
				t.Fatalf("the refusal must name the identity options for %+v, got %v", spec, err)
			}
			if err := agentRunnerValidateIdentitySelectionWithPrerequisites(spec, all); !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
				t.Fatalf("current identity with options %+v must be refused even with all prerequisites true, got %v", spec, err)
			}
		}
	}
}

func TestAgentRunnerIdentitySelectionRefusesNonCurrentOnWindows(t *testing.T) {
	spec := p127NonCurrentIdentitySpec()
	before := p127NonCurrentIdentitySpec()
	err := agentRunnerValidateIdentitySelection(spec, "windows")
	if err == nil {
		t.Fatal("a non-current identity must be refused when prerequisites are missing")
	}
	if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
		t.Fatalf("the refusal must be identifiable, got %v", err)
	}
	message := err.Error()
	for _, want := range []string{
		"managed-identity ACL provisioning admission not proven",
		"(platform x premise) publication durability not proven",
		"no run state was created",
	} {
		if !strings.Contains(message, want) {
			t.Fatalf("the refusal must name %q, got %v", want, err)
		}
	}
	if strings.Contains(message, "step 6b identity-aware observation not wired") {
		t.Fatalf("Windows Step 6b observation is wired and must not be named missing, got %v", err)
	}
	if !reflect.DeepEqual(spec, before) {
		t.Fatalf("a refused selection must never rewrite the spec: got %+v want %+v", spec, before)
	}
}

func TestAgentRunnerIdentitySelectionNamesMissingPrerequisiteOne(t *testing.T) {
	spec := p127NonCurrentIdentitySpec()
	err := agentRunnerValidateIdentitySelectionWithPrerequisites(spec, agentRunnerIdentitySelectionPrerequisites{
		identityAwareObservationWired: false,
		managedProvisioningAdmission:  true,
		publicationDurabilityProven:   true,
	})
	if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
		t.Fatalf("expected selection refusal, got %v", err)
	}
	if !strings.Contains(err.Error(), "step 6b identity-aware observation not wired for this platform") {
		t.Fatalf("the refusal must name the unwired observation, got %v", err)
	}
	if strings.Contains(err.Error(), "ACL provisioning") || strings.Contains(err.Error(), "publication durability") {
		t.Fatalf("only the missing prerequisite must be named, got %v", err)
	}
}

func TestAgentRunnerIdentitySelectionPassesWhenAllPrerequisitesHold(t *testing.T) {
	if err := agentRunnerValidateIdentitySelectionWithPrerequisites(p127NonCurrentIdentitySpec(), agentRunnerIdentitySelectionPrerequisites{
		identityAwareObservationWired: true,
		managedProvisioningAdmission:  true,
		publicationDurabilityProven:   true,
	}); err != nil {
		t.Fatalf("all prerequisites true must pass, got %v", err)
	}
}

// TestAgentRunnerIdentitySelectionRefusesUnknownAndAppContainerKinds pins finding
// 6 (C1): the selection gate itself enforces the kind closed set. appcontainer is
// named in the contract but stays fail-closed/unobservable in S2, and an unknown
// kind is refused independently of the other prerequisites - injecting all three
// prerequisites true must not admit them.
func TestAgentRunnerIdentitySelectionRefusesUnknownAndAppContainerKinds(t *testing.T) {
	all := agentRunnerIdentitySelectionPrerequisites{
		identityAwareObservationWired: true,
		managedProvisioningAdmission:  true,
		publicationDurabilityProven:   true,
	}
	for _, kind := range []guard.IdentityKind{guard.IdentityAppContainer, guard.IdentityKind("service"), guard.IdentityKind("unknown")} {
		err := agentRunnerValidateIdentitySelectionWithPrerequisites(guard.ProcessIdentitySpec{Kind: kind}, all)
		if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
			t.Fatalf("kind %q must be refused by the C1 kind closed set even with all prerequisites true, got %v", kind, err)
		}
		if !strings.Contains(err.Error(), "not a supported managed identity kind") {
			t.Fatalf("the refusal for kind %q must name the unsupported kind, got %v", kind, err)
		}
		for _, other := range []string{"observation", "provisioning", "durability"} {
			if strings.Contains(err.Error(), other) {
				t.Fatalf("the kind closed set refusal for %q must not depend on another gate, got %v", kind, err)
			}
		}
	}
	// restricted and dedicated remain admissible when all prerequisites hold.
	for _, kind := range []guard.IdentityKind{guard.IdentityRestricted, guard.IdentityDedicated} {
		if err := agentRunnerValidateIdentitySelectionWithPrerequisites(guard.ProcessIdentitySpec{Kind: kind}, all); err != nil {
			t.Fatalf("kind %q must pass the selection gate when all prerequisites hold, got %v", kind, err)
		}
	}
}

func TestAgentRunnerIdentitySelectionPrerequisiteSources(t *testing.T) {
	if !agentRunnerStep6bIdentityAwareObservationWired("windows") {
		t.Fatal("Windows Step 6b identity-aware observation must be wired after Gap 2")
	}
	for _, platform := range []string{"linux", "darwin", "freebsd"} {
		if agentRunnerStep6bIdentityAwareObservationWired(platform) {
			t.Fatalf("%s must not report wired identity-aware observation", platform)
		}
	}
	if agentRunnerManagedProvisioningAdmissionInEffect() {
		t.Fatal("managed-identity ACL provisioning admission is structurally false in this slice")
	}
	prerequisites := agentRunnerIdentitySelectionPrerequisitesFor("windows")
	if !prerequisites.identityAwareObservationWired {
		t.Fatal("Windows prerequisite one must be true")
	}
	if prerequisites.managedProvisioningAdmission {
		t.Fatal("prerequisite two must be false")
	}
	if prerequisites.publicationDurabilityProven {
		t.Fatal("prerequisite three must be false without production evidence")
	}
}

func TestAgentRunnerIdentitySelectionAssemblyRefusesWithZeroFootprint(t *testing.T) {
	runRoot := filepath.Join(t.TempDir(), "p127-must-not-exist")
	options := AgentRunnerAssemblyOptions{
		RunID:   "run-p127",
		RunRoot: runRoot,
		AgentCLI: AgentRunnerCLIOptions{
			Identity: p127NonCurrentIdentitySpec(),
		},
	}
	before := p127NonCurrentIdentitySpec()
	_, err := ExecuteAgentRunnerRun(context.Background(), options)
	if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
		t.Fatalf("the assembly must refuse non-current selection before Step 0, got %v", err)
	}
	if _, statErr := os.Stat(runRoot); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a refused selection must leave zero footprint, stat error = %v", statErr)
	}
	if !reflect.DeepEqual(options.AgentCLI.Identity, before) {
		t.Fatalf("a refused selection must not downgrade the options identity: got %+v want %+v", options.AgentCLI.Identity, before)
	}
}

// TestAgentRunnerIdentitySelectionKeepsRunLevelLeaseUnreachable pins finding
// F-2.2: the run-level lease derivation in ExecuteAgentRunnerRun
// (runtime_agent.go: guard.DeriveManagedIdentityToken) sits AFTER the C1 gate,
// and prerequisite two (managed-identity ACL provisioning admission) is a
// structural false in this slice. A non-current identity is therefore refused by
// the gate before any run state (and before the lease) exists on every platform,
// so the production run-level lease call is unreachable today. This test pins
// that combination without changing the gate; the lease semantics themselves are
// covered directly by the guard and adapters lease tests.
func TestAgentRunnerIdentitySelectionKeepsRunLevelLeaseUnreachable(t *testing.T) {
	spec := p127NonCurrentIdentitySpec()
	for _, platform := range []string{"windows", "linux", "darwin"} {
		if prerequisites := agentRunnerIdentitySelectionPrerequisitesFor(platform); prerequisites.managedProvisioningAdmission {
			t.Fatalf("%s: prerequisite two must stay structurally false, so the run-level lease remains unreachable in production", platform)
		}
		if err := agentRunnerValidateIdentitySelection(spec, platform); !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
			t.Fatalf("%s: a non-current identity must be refused before the run-level lease derivation, got %v", platform, err)
		}
	}
}
