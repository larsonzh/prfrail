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
	// Isolate the admission state seams: no test may depend on the machine's
	// %LOCALAPPDATA% admission state, and with a missing state prerequisite two is
	// false on every platform.
	isolateAgentRunnerAdmissionStateForTest(t)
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
	wantTokens := []string{
		"managed-identity ACL provisioning admission not proven",
		"no run state was created",
	}
	if !agentRunnerRequestCompletionEvidenceProven("windows") {
		wantTokens = append(wantTokens, "(platform x premise) publication durability not proven")
	}
	for _, want := range wantTokens {
		if !strings.Contains(message, want) {
			t.Fatalf("the refusal must name %q, got %v", want, err)
		}
	}
	if agentRunnerRequestCompletionEvidenceProven("windows") && strings.Contains(message, "publication durability not proven") {
		t.Fatalf("the refusal must not name publication durability when prerequisite three holds, got %v", err)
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
	all := agentRunnerIdentitySelectionPrerequisites{
		identityAwareObservationWired: true,
		managedProvisioningAdmission:  true,
		publicationDurabilityProven:   true,
	}
	for _, spec := range []guard.ProcessIdentitySpec{
		p127NonCurrentIdentitySpec(),
		{Kind: guard.IdentityDedicated, Account: "pfrail_dedicated"},
	} {
		if err := agentRunnerValidateIdentitySelectionWithPrerequisites(spec, all); err != nil {
			t.Fatalf("all prerequisites true must pass for %+v, got %v", spec, err)
		}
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
	// restricted and dedicated remain admissible when all prerequisites hold; a
	// dedicated identity names a local account short name.
	for _, spec := range []guard.ProcessIdentitySpec{
		{Kind: guard.IdentityRestricted},
		{Kind: guard.IdentityDedicated, Account: "pfrail_dedicated"},
	} {
		if err := agentRunnerValidateIdentitySelectionWithPrerequisites(spec, all); err != nil {
			t.Fatalf("identity %+v must pass the selection gate when all prerequisites hold, got %v", spec, err)
		}
	}
}

// TestAgentRunnerIdentitySelectionRefusesDedicatedAccountShape pins the C1
// dedicated account shape rule (P133 r1 ⑥ Medium): a dedicated identity must
// name a non-empty local account short name. Empty/whitespace accounts and
// accounts carrying a domain separator or a UPN suffix are refused independently
// of the prerequisite set, and the assembly entry leaves zero footprint.
func TestAgentRunnerIdentitySelectionRefusesDedicatedAccountShape(t *testing.T) {
	all := agentRunnerIdentitySelectionPrerequisites{
		identityAwareObservationWired: true,
		managedProvisioningAdmission:  true,
		publicationDurabilityProven:   true,
	}
	cases := []struct {
		name      string
		spec      guard.ProcessIdentitySpec
		wantError string
	}{
		{
			name:      "dedicated empty account",
			spec:      guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated},
			wantError: "must name a non-empty local account short name",
		},
		{
			name:      "dedicated whitespace account",
			spec:      guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: "   "},
			wantError: "must name a non-empty local account short name",
		},
		{
			name:      "dedicated domain-qualified account",
			spec:      guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: `CORP\pfrail_dedicated`},
			wantError: "must be a local account short name (no domain separator or UPN suffix)",
		},
		{
			name:      "dedicated UPN account",
			spec:      guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: "pfrail_dedicated@example.com"},
			wantError: "must be a local account short name (no domain separator or UPN suffix)",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := agentRunnerValidateIdentitySelectionWithPrerequisites(testCase.spec, all)
			if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
				t.Fatalf("the dedicated account shape must be refused even with all prerequisites true, got %v", err)
			}
			message := err.Error()
			if !strings.Contains(message, testCase.wantError) {
				t.Fatalf("the refusal must name %q, got %v", testCase.wantError, err)
			}
			if !strings.Contains(message, "no run state was created") {
				t.Fatalf("the refusal must keep the no-run-state sentence, got %v", err)
			}
			for _, other := range []string{"observation", "provisioning", "durability"} {
				if strings.Contains(message, other) {
					t.Fatalf("the dedicated account shape refusal must be independent of the prerequisite gates, got %v", err)
				}
			}
		})
	}

	// Assembly entry: the refusal happens before Step 0 and leaves zero footprint.
	isolateAgentRunnerAdmissionStateForTest(t)
	for _, testCase := range cases {
		runRoot := filepath.Join(t.TempDir(), "p133-must-not-exist")
		before := testCase.spec
		_, err := ExecuteAgentRunnerRun(context.Background(), AgentRunnerAssemblyOptions{
			RunID:   "run-p133-dedicated-shape",
			RunRoot: runRoot,
			AgentCLI: AgentRunnerCLIOptions{
				Identity: testCase.spec,
			},
		})
		if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
			t.Fatalf("%s: the assembly must refuse before Step 0, got %v", testCase.name, err)
		}
		if _, statErr := os.Stat(runRoot); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("%s: a refused selection must leave zero footprint, stat error = %v", testCase.name, statErr)
		}
		if !reflect.DeepEqual(testCase.spec, before) {
			t.Fatalf("%s: a refused selection must not rewrite the spec: got %+v want %+v", testCase.name, testCase.spec, before)
		}
	}
}

// TestAgentRunnerIdentitySelectionRefusesMalformedKindOptions pins P133 r1
// L-P1: a dedicated identity must not carry restricted/deny-only SID options and
// a restricted identity must not carry an account binding. Both are malformed
// kind option sets refused at the C1 gate independently of the prerequisites, so
// injecting all three prerequisites true must not admit them.
func TestAgentRunnerIdentitySelectionRefusesMalformedKindOptions(t *testing.T) {
	all := agentRunnerIdentitySelectionPrerequisites{
		identityAwareObservationWired: true,
		managedProvisioningAdmission:  true,
		publicationDurabilityProven:   true,
	}
	cases := []struct {
		name      string
		spec      guard.ProcessIdentitySpec
		wantError string
	}{
		{
			name:      "dedicated with restricted SIDs",
			spec:      guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: "pfrail_absent", RestrictedSIDs: []string{"S-1-1-0"}},
			wantError: "must not carry restricted or deny-only SID options",
		},
		{
			name:      "dedicated with deny-only SIDs",
			spec:      guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: "pfrail_absent", DenyOnlySIDs: []string{"S-1-1-0"}},
			wantError: "must not carry restricted or deny-only SID options",
		},
		{
			name:      "restricted with an account binding",
			spec:      guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted, Account: "pfrail_absent"},
			wantError: "must not carry an account binding",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := agentRunnerValidateIdentitySelectionWithPrerequisites(testCase.spec, all)
			if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
				t.Fatalf("the malformed selection must be refused even with all prerequisites true, got %v", err)
			}
			message := err.Error()
			if !strings.Contains(message, testCase.wantError) {
				t.Fatalf("the refusal must name %q, got %v", testCase.wantError, err)
			}
			if !strings.Contains(message, "no run state was created") {
				t.Fatalf("the refusal must keep the no-run-state sentence, got %v", err)
			}
			for _, other := range []string{"observation", "provisioning", "durability"} {
				if strings.Contains(message, other) {
					t.Fatalf("the malformed option refusal must be independent of the prerequisite gates, got %v", err)
				}
			}
		})
	}
}

// TestAgentRunnerIdentitySelectionMalformedKindOptionsRefusedWithZeroFootprint
// pins that the assembly gate refuses a malformed kind option set before Step 0
// and before any run state is created (P133 r1 L-P1).
func TestAgentRunnerIdentitySelectionMalformedKindOptionsRefusedWithZeroFootprint(t *testing.T) {
	isolateAgentRunnerAdmissionStateForTest(t)
	specs := []guard.ProcessIdentitySpec{
		{Kind: guard.IdentityDedicated, Account: "pfrail_absent", RestrictedSIDs: []string{"S-1-1-0"}},
		{Kind: guard.IdentityDedicated, Account: "pfrail_absent", DenyOnlySIDs: []string{"S-1-1-0"}},
		{Kind: guard.IdentityRestricted, Account: "pfrail_absent"},
	}
	for index, spec := range specs {
		runRoot := filepath.Join(t.TempDir(), "p133-must-not-exist")
		before := spec
		_, err := ExecuteAgentRunnerRun(context.Background(), AgentRunnerAssemblyOptions{
			RunID:   "run-p133-malformed",
			RunRoot: runRoot,
			AgentCLI: AgentRunnerCLIOptions{
				Identity: spec,
			},
		})
		if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
			t.Fatalf("case %d: the assembly must refuse the malformed selection before Step 0, got %v", index, err)
		}
		if _, statErr := os.Stat(runRoot); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("case %d: a refused selection must leave zero footprint, stat error = %v", index, statErr)
		}
		if !reflect.DeepEqual(spec, before) {
			t.Fatalf("case %d: a refused selection must not rewrite the spec: got %+v want %+v", index, spec, before)
		}
	}
}

func TestAgentRunnerIdentitySelectionPrerequisiteSources(t *testing.T) {
	isolateAgentRunnerAdmissionStateForTest(t)
	spec := p127NonCurrentIdentitySpec()
	if !agentRunnerStep6bIdentityAwareObservationWired("windows") {
		t.Fatal("Windows Step 6b identity-aware observation must be wired after Gap 2")
	}
	for _, platform := range []string{"linux", "darwin", "freebsd"} {
		if agentRunnerStep6bIdentityAwareObservationWired(platform) {
			t.Fatalf("%s must not report wired identity-aware observation", platform)
		}
	}
	// Non-Windows platforms are structurally false and never read a state file.
	for _, platform := range []string{"linux", "darwin", "freebsd"} {
		if agentRunnerManagedProvisioningAdmissionInEffect(platform, spec) {
			t.Fatalf("%s must never report managed-identity ACL provisioning admission in effect", platform)
		}
	}
	// With the isolated (missing) state, Windows must also be false fail-closed.
	if agentRunnerManagedProvisioningAdmissionInEffect("windows", spec) {
		t.Fatal("managed-identity ACL provisioning admission must be false when the admission state is absent")
	}
	prerequisites := agentRunnerIdentitySelectionPrerequisitesFor("windows", spec)
	if !prerequisites.identityAwareObservationWired {
		t.Fatal("Windows prerequisite one must be true")
	}
	if prerequisites.managedProvisioningAdmission {
		t.Fatal("prerequisite two must be false when the isolated admission state is absent")
	}
	if prerequisites.publicationDurabilityProven != agentRunnerRequestCompletionEvidenceProven("windows") {
		t.Fatalf("prerequisite three on Windows = %t, want the build-variant evidence state %t", prerequisites.publicationDurabilityProven, agentRunnerRequestCompletionEvidenceProven("windows"))
	}
	for _, platform := range []string{"linux", "darwin", "freebsd"} {
		other := agentRunnerIdentitySelectionPrerequisitesFor(platform, spec)
		if other.identityAwareObservationWired || other.managedProvisioningAdmission || other.publicationDurabilityProven {
			t.Fatalf("%s prerequisites must all be false, got %+v", platform, other)
		}
	}
}

func TestAgentRunnerIdentitySelectionAssemblyRefusesWithZeroFootprint(t *testing.T) {
	isolateAgentRunnerAdmissionStateForTest(t)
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
// F-2.2 with the isolated (missing) admission state: the run-level lease
// derivation in ExecuteAgentRunnerRun (runtime_agent.go:
// guard.DeriveManagedIdentityToken) sits AFTER the C1 gate, and the isolated
// missing state keeps prerequisite two false on every platform (the windows test
// file additionally pins the valid-state case: prerequisite two true,
// prerequisite three still false, so the gate still refuses before the lease).
// This test pins that combination without changing the gate; the lease semantics
// themselves are covered directly by the guard and adapters lease tests.
func TestAgentRunnerIdentitySelectionKeepsRunLevelLeaseUnreachable(t *testing.T) {
	isolateAgentRunnerAdmissionStateForTest(t)
	spec := p127NonCurrentIdentitySpec()
	for _, platform := range []string{"windows", "linux", "darwin"} {
		if prerequisites := agentRunnerIdentitySelectionPrerequisitesFor(platform, spec); prerequisites.managedProvisioningAdmission {
			t.Fatalf("%s: prerequisite two must stay false with the isolated missing state, so the run-level lease remains unreachable in production", platform)
		}
		if err := agentRunnerValidateIdentitySelection(spec, platform); !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
			t.Fatalf("%s: a non-current identity must be refused before the run-level lease derivation, got %v", platform, err)
		}
	}
}
