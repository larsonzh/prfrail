package console

// P109 S2-ENFORCEMENT-ASSEMBLY -- console carriers.
//
// Two behaviours are pinned here:
//
//   - the declared enforcement matrix and the launched argv are reconciled at
//     assembly time, before the probe permit is claimed (design section 2.3);
//   - the run argv and the environment allowlist are a declared CLI surface that
//     reaches the assembly, and the argv carries the prompt (design section 2.2).
//
// Every leg is offline: temporary directories, the in-package stub ports and the
// deterministic offline agent stub. Nothing here calls a provider or the network.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/larsonzh/prfrail/internal/adapters"
	"github.com/larsonzh/prfrail/internal/snapshot"
)

// p109S2VerifiedFinding is a verified matrix finding. The reconciliation only
// reads the status, so no evidence digest is needed.
func p109S2VerifiedFinding() adapters.AgentRunnerCapabilityFinding {
	return adapters.AgentRunnerCapabilityFinding{Status: "verified"}
}

// p109S2UnsupportedFinding is an unsupported matrix finding.
func p109S2UnsupportedFinding() adapters.AgentRunnerCapabilityFinding {
	return adapters.AgentRunnerCapabilityFinding{Status: "unsupported"}
}

// p109S2Capability builds a capability record carrying only the two control
// findings the reconciliation reads.
func p109S2Capability(tool, network string) adapters.AgentRunnerCapabilityRecord {
	finding := func(status string) adapters.AgentRunnerCapabilityFinding {
		if status == "verified" {
			return p109S2VerifiedFinding()
		}
		return p109S2UnsupportedFinding()
	}
	return adapters.AgentRunnerCapabilityRecord{
		Capability: adapters.AgentRunnerCapability{
			Matrix: adapters.AgentRunnerCapabilityMatrix{ToolControl: finding(tool), NetworkControl: finding(network)},
		},
	}
}

// p109S2Enforcement builds an enforcement record carrying a verified matrix.
func p109S2Enforcement() *adapters.AgentRunnerEnforcementRecord {
	return &adapters.AgentRunnerEnforcementRecord{
		Enforcement: adapters.AgentRunnerEnforcement{
			Matrix: adapters.AgentRunnerEnforcementMatrix{
				ToolControl:    p109S2VerifiedFinding(),
				NetworkControl: p109S2VerifiedFinding(),
			},
		},
	}
}

// p109S2FullEnforcementArgv is the argv a fully verified declaration requires.
// One --deny-url is spelled inline on purpose: the reconciliation must count both
// spellings, not only the separated one the fixtures used to carry.
func p109S2FullEnforcementArgv() []string {
	return []string{"--available-tools", "*", "--deny-tool", "*", "--deny-url=https://*", "--deny-url", "http://*"}
}

// TestP109S2EnforcementArgvReconciliation pins the matrix <-> argv rule. The
// matrix is the fact declaration, the argv is the enforcement; neither may claim
// more than the other (A-pos2, A-neg1, A-neg2 at unit level).
func TestP109S2EnforcementArgvReconciliation(t *testing.T) {
	verified := p109S2Capability("verified", "verified")
	unverified := p109S2Capability("unsupported", "unsupported")
	cases := []struct {
		name        string
		capability  adapters.AgentRunnerCapabilityRecord
		enforcement *adapters.AgentRunnerEnforcementRecord
		runArgs     []string
		wantErr     bool
		wantText    string
	}{
		{
			name:       "verified declaration backed by the full argv",
			capability: verified,
			runArgs:    p109S2FullEnforcementArgv(),
		},
		{
			name:       "no declared control needs no enforcement flag",
			capability: unverified,
			runArgs:    []string{"-p", "prompt"},
		},
		{
			name:        "enforcement record alone can back the declaration",
			capability:  unverified,
			enforcement: p109S2Enforcement(),
			runArgs:     p109S2FullEnforcementArgv(),
		},
		{
			name:       "verified network control with a single deny-url is refused",
			capability: verified,
			runArgs:    []string{"--available-tools", "*", "--deny-tool", "*", "--deny-url", "https://*"},
			wantErr:    true,
			wantText:   "--deny-url",
		},
		{
			name:       "two deny-url entries of one family do not cover the other family",
			capability: verified,
			runArgs:    []string{"--available-tools", "*", "--deny-tool", "*", "--deny-url", "https://*", "--deny-url", "https://*"},
			wantErr:    true,
			wantText:   "--deny-url",
		},
		{
			name:       "a deny-url value outside its class is refused",
			capability: verified,
			runArgs:    []string{"--available-tools", "*", "--deny-tool", "*", "--deny-url", "foo", "--deny-url", "http://*"},
			wantErr:    true,
			wantText:   "--deny-url",
		},
		{
			name:       "an available-tools value outside its class is refused",
			capability: verified,
			runArgs:    []string{"--available-tools", "two tools", "--deny-tool", "*", "--deny-url=https://*", "--deny-url", "http://*"},
			wantErr:    true,
			wantText:   "--available-tools",
		},
		{
			name:       "verified tool control without deny-tool is refused",
			capability: verified,
			runArgs:    []string{"--available-tools", "*", "--deny-url", "https://*", "--deny-url", "http://*"},
			wantErr:    true,
			wantText:   "--deny-tool",
		},
		{
			name:       "enforcement flags without a declared fact are refused",
			capability: unverified,
			runArgs:    p109S2FullEnforcementArgv(),
			wantErr:    true,
			wantText:   "no declared capability fact backs",
		},
		{
			// M1: the reverse direction is per side. A verified tool control does
			// not license a --deny-url the network declaration cannot back.
			name:       "tool verified and network unverified carrying deny-url is refused",
			capability: p109S2Capability("verified", "unsupported"),
			runArgs:    []string{"--available-tools", "*", "--deny-tool", "*", "--deny-url", "https://*"},
			wantErr:    true,
			wantText:   "--deny-url",
		},
		{
			// M1, symmetric: a verified network control does not license tool
			// enforcement flags the tool declaration cannot back.
			name:       "network verified and tool unverified carrying tool flags is refused",
			capability: p109S2Capability("unsupported", "verified"),
			runArgs:    []string{"--deny-url", "https://*", "--deny-url", "http://*", "--available-tools", "*", "--deny-tool", "*"},
			wantErr:    true,
			wantText:   "--available-tools",
		},
		{
			// The per-side rule must not over-reject: a single verified side only
			// requires its own flags.
			name:       "tool verified with network unverified needs only the tool flags",
			capability: p109S2Capability("verified", "unsupported"),
			runArgs:    []string{"--available-tools", "*", "--deny-tool", "*"},
		},
		{
			name:       "network verified with tool unverified needs only the deny-url pair",
			capability: p109S2Capability("unsupported", "verified"),
			runArgs:    []string{"--deny-url", "https://*", "--deny-url", "http://*"},
		},
		{
			// H1 (P109 S2 fix round 3): "--" terminates the option scan, so the same
			// flags placed after it are positional data the child never parses as
			// options. A verified declaration backed only by such an argv is
			// unbacked enforcement and must be refused, not approved on spelling.
			name:       "enforcement flags after the terminator are not counted",
			capability: verified,
			runArgs:    append([]string{"-p", "prompt", "--"}, p109S2FullEnforcementArgv()...),
			wantErr:    true,
			wantText:   "--available-tools",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := agentRunnerValidateEnforcementArgv(testCase.capability, testCase.enforcement, testCase.runArgs)
			if testCase.wantErr {
				if !errors.Is(err, ErrInvalidConfig) {
					t.Fatalf("expected a fail-closed config refusal, got %v", err)
				}
				if !strings.Contains(err.Error(), testCase.wantText) {
					t.Fatalf("the refusal must name %q, got %v", testCase.wantText, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("a consistent declaration must pass, got %v", err)
			}
		})
	}
}

// TestP109S2AssemblyRefusesEnforcementArgvBeforePermitClaim is A-neg1 through the
// production entry: a verified declaration whose argv lacks the second --deny-url
// is refused in Step 1, so the run-root marker does not exist and the one-shot
// permit is still claimable (zero burned quota).
func TestP109S2AssemblyRefusesEnforcementArgvBeforePermitClaim(t *testing.T) {
	ctx := context.Background()
	fixture := newAssemblyFixture(t, assemblyKnobs{enforcementArgv: "single-deny-url"})

	_, err := ExecuteAgentRunnerRun(ctx, fixture.options)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("the assembly must refuse an unbacked network declaration, got %v", err)
	}
	if !strings.Contains(err.Error(), "--deny-url") {
		t.Fatalf("the refusal must name the missing --deny-url entry, got %v", err)
	}
	if _, statErr := os.Stat(runEventLogPath(fixture.runRoot)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a Step 1 refusal must not create the run-root marker (stat err=%v)", statErr)
	}
	// The refusal precedes requireProbePermit: the quota is still unclaimed.
	if err := fixture.options.ProbePermit.Require(ctx); err != nil {
		t.Fatalf("a Step 1 refusal must not burn the one-shot probe quota: %v", err)
	}
	if err := fixture.options.ProbePermit.Complete(); err != nil {
		t.Fatalf("complete the permit claimed by this leg: %v", err)
	}
	requireAgentRunnerZeroSpawn(t, fixture.runRoot)
}

// TestP109S2AssemblyRefusesUndeclaredEnforcementArgv is A-neg2 through the
// production entry: an argv that carries enforcement flags while no declared fact
// backs them is refused before anything is written.
func TestP109S2AssemblyRefusesUndeclaredEnforcementArgv(t *testing.T) {
	// The blocked disposition leaves tool/network control unsupported and declares
	// no enforcement record, so nothing may be enforced by the argv either.
	fixture := newAssemblyFixture(t, assemblyKnobs{capabilityDisposition: "blocked"})

	_, err := ExecuteAgentRunnerRun(context.Background(), fixture.options)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("the assembly must refuse enforcement the declaration does not back, got %v", err)
	}
	if !strings.Contains(err.Error(), "no declared capability fact backs") {
		t.Fatalf("the refusal must name the unbacked enforcement, got %v", err)
	}
	if _, statErr := os.Stat(runEventLogPath(fixture.runRoot)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a Step 1 refusal must not create the run-root marker (stat err=%v)", statErr)
	}
	requireAgentRunnerZeroSpawn(t, fixture.runRoot)
}

// TestP109S2AssemblyRefusesRunArgsWithoutPromptProgrammatically is M2 through the
// production entry: the prompt rule is no longer a CLI-only check, so an assembly
// constructed in code with a non-empty argv that carries no instruction is refused
// in Step 1, before the probe permit is claimed.
func TestP109S2AssemblyRefusesRunArgsWithoutPromptProgrammatically(t *testing.T) {
	ctx := context.Background()
	fixture := newAssemblyFixture(t, assemblyKnobs{})
	// The bypass: a non-empty argv with stub flags only, exactly what the fixtures
	// used before the shared rule existed.
	fixture.options.AgentCLI.RunArgs = []string{"-mode", "run"}

	_, err := ExecuteAgentRunnerRun(ctx, fixture.options)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("a programmatic argv without a prompt must be refused, got %v", err)
	}
	if !strings.Contains(err.Error(), "-p or --prompt") {
		t.Fatalf("the refusal must name the prompt rule, got %v", err)
	}
	if _, statErr := os.Stat(runEventLogPath(fixture.runRoot)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a Step 1 refusal must not create the run-root marker (stat err=%v)", statErr)
	}
	// The refusal precedes requireProbePermit: the quota is still unclaimed.
	if err := fixture.options.ProbePermit.Require(ctx); err != nil {
		t.Fatalf("a Step 1 refusal must not burn the one-shot probe quota: %v", err)
	}
	if err := fixture.options.ProbePermit.Complete(); err != nil {
		t.Fatalf("complete the permit claimed by this leg: %v", err)
	}
	requireAgentRunnerZeroSpawn(t, fixture.runRoot)
}

// TestP109S2RunArgsReachTheLaunchIntroduction is A-pos1: the declared argv is the
// argv the process config and the (A') launch request carry, element for element.
func TestP109S2RunArgsReachTheLaunchIntroduction(t *testing.T) {
	fixture := newAssemblyFixture(t, assemblyKnobs{})
	options := fixture.options
	if err := ensureAgentRunnerEventLogMarker(runEventLogPath(options.RunRoot)); err != nil {
		t.Fatal(err)
	}
	store, err := adapters.NewAgentRunnerReplayStoreForRun(options.RunRoot, options.RunID)
	if err != nil {
		t.Fatal(err)
	}
	snapshotStore, err := snapshot.NewStore(filepath.Join(options.RunRoot, "p109-s2-snapshot-store"), 0)
	if err != nil {
		t.Fatal(err)
	}
	snapshotRoot := filepath.Join(options.RunRoot, "p109-s2-snapshots")
	if err := os.MkdirAll(snapshotRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(agentRunnerWorkspacePath(options.RunRoot, assemblyTaskID, 1), 0o755); err != nil {
		t.Fatal(err)
	}
	tasks, err := agentRunnerBindTasks(
		options,
		[]agentRunnerTaskBinding{{TaskID: assemblyTaskID, StepID: assemblyStepID}},
		[]adapters.AgentRunnerRequestRecord{options.RequestRecord},
		store, nil, snapshotStore, snapshotRoot,
		func() time.Time { return time.Now().UTC() },
	)
	if err != nil {
		t.Fatalf("bind the task ports: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("the single-task plan must bind one task, got %d", len(tasks))
	}
	process := tasks[0].process
	if process.Command != options.AgentCLI.Executable {
		t.Fatalf("the process command = %q, want %q", process.Command, options.AgentCLI.Executable)
	}
	if !equalStrings(process.Args, options.AgentCLI.RunArgs) {
		t.Fatalf("the process argv = %q, want %q", process.Args, options.AgentCLI.RunArgs)
	}
	request := agentRunnerRunRequest(tasks[0].record, process, tasks[0].workspaceRoot, options.AgentCLI, nil)
	if request.Launch.Command != options.AgentCLI.Executable {
		t.Fatalf("the launch command = %q, want %q", request.Launch.Command, options.AgentCLI.Executable)
	}
	if !equalStrings(request.Launch.Args, options.AgentCLI.RunArgs) {
		t.Fatalf("the launch argv = %q, want %q", request.Launch.Args, options.AgentCLI.RunArgs)
	}
}

// TestP109S2ValidateCLIRequiresTheRunArgs pins the assembly-side half of the argv
// requirement: the prompt itself is a CLI-layer rule, but an empty argv never
// reaches the launcher.
func TestP109S2ValidateCLIRequiresTheRunArgs(t *testing.T) {
	options := AgentRunnerCLIOptions{
		Executable:  "agent-cli",
		Version:     "1.0.0",
		Timeout:     time.Second,
		MaxLogBytes: 1,
	}
	err := agentRunnerValidateCLI(options)
	if !errors.Is(err, ErrInvalidConfig) || !strings.Contains(err.Error(), "run args are required") {
		t.Fatalf("an empty run argv must be refused with the config sentinel, got %v", err)
	}
	options.RunArgs = []string{"-p", "prompt"}
	if err := agentRunnerValidateCLI(options); err != nil {
		t.Fatalf("a declared run argv must pass: %v", err)
	}
}

// TestP109S2FrozenEnvKeysAreClosed pins the frozen key set of the spawn template:
// upper-cased, de-duplicated, sorted and always carrying the evidence directory.
// Without a declared allowlist the production default is inheritance, so the
// closed set must be the inherited key set plus the evidence directory - the set
// the launcher's spawn reconciliation compares against (F1 fix round).
func TestP109S2FrozenEnvKeysAreClosed(t *testing.T) {
	keys := agentRunnerFrozenEnvKeys([]string{"path", "PATH", "Path2"})
	if len(keys) != 3 {
		t.Fatalf("the frozen key set must de-duplicate by upper case, got %v", keys)
	}
	if keys[0] != "PATH" || keys[1] != "PATH2" || keys[2] != adapters.AgentRunnerEvidenceDirEnvVar {
		t.Fatalf("the frozen key set must be sorted and carry the evidence directory, got %v", keys)
	}

	// A declared allowlist is closed at exactly the allowed names plus the
	// evidence directory: an inherited key it does not name stays out.
	allowlisted := agentRunnerFrozenEnvKeys([]string{"only"})
	for _, key := range allowlisted {
		if key != "ONLY" && key != adapters.AgentRunnerEvidenceDirEnvVar {
			t.Fatalf("a declared allowlist must freeze only its names plus the evidence directory, got %v", allowlisted)
		}
	}

	// No allowlist declaration means the child inherits the environment, so the
	// closed set is the inherited key set plus the evidence directory.
	inherited := agentRunnerFrozenEnvKeys(nil)
	if len(inherited) < 2 {
		t.Fatalf("an absent allowlist must freeze the inherited keys plus the evidence directory, got %v", inherited)
	}
	if !sort.StringsAreSorted(inherited) {
		t.Fatalf("the inherited frozen key set must be sorted, got %v", inherited)
	}
	frozen := make(map[string]struct{}, len(inherited))
	for _, key := range inherited {
		if key != strings.ToUpper(key) {
			t.Fatalf("the inherited frozen key set must be upper-cased, got %q in %v", key, inherited)
		}
		frozen[key] = struct{}{}
	}
	if _, ok := frozen[adapters.AgentRunnerEvidenceDirEnvVar]; !ok {
		t.Fatalf("an absent allowlist still freezes the evidence directory, got %v", inherited)
	}
	for _, name := range agentRunnerInheritedEnvKeys() {
		if _, ok := frozen[strings.ToUpper(strings.TrimSpace(name))]; !ok {
			t.Fatalf("the inherited key %q must be part of the frozen closed set, got %v", name, inherited)
		}
	}
	if os.Getenv("PATH") != "" {
		if _, ok := frozen["PATH"]; !ok {
			t.Fatalf("the inherited PATH must be frozen when the child inherits the environment, got %v", inherited)
		}
	}
}

// TestP109S2AgentRunnerRunInputsCoverTheNewFlags pins the hazard half of the
// supervised mutual exclusion: the new declaration surfaces are AgentRunner
// inputs even before the assembly is reached.
func TestP109S2AgentRunnerRunInputsCoverTheNewFlags(t *testing.T) {
	if !(agentRunnerRunInputs{agentRunArgs: []string{"-p", "prompt"}}).anyProvided() {
		t.Fatal("a declared run argv must count as a provided AgentRunner input")
	}
	if !(agentRunnerRunInputs{agentEnvAllow: []string{"PATH"}}).anyProvided() {
		t.Fatal("a declared environment allowlist must count as a provided AgentRunner input")
	}
	if (agentRunnerRunInputs{}).anyProvided() {
		t.Fatal("an empty declaration must not count as provided")
	}
}

// TestP109S2CLIRefusesRunArgsWithoutPrompt pins the CLI-layer prompt rule: the
// argv must carry -p/--prompt with a value, and the refusal is a usage error.
func TestP109S2CLIRefusesRunArgsWithoutPrompt(t *testing.T) {
	cli := newTestCLI(t.TempDir())
	chainPath := p51WriteChainConfig(t, p51SingleTaskChain()...)

	code, stdout, stderr := runCLI(t, cli, p51RunArgs(chainPath, "--agent-run-args", "-mode", "--agent-run-args", "run")...)
	if code != exitUsage {
		t.Fatalf("an argv without a prompt must be a usage error, code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "--agent-run-args must declare -p or --prompt") {
		t.Fatalf("the refusal must name the prompt rule, stderr=%q", stderr)
	}
}

// TestP109S2CLIRefusesPromptWithoutAValue pins the value half of the rule: the
// prompt flag must be followed by a value that is not another flag.
func TestP109S2CLIRefusesPromptWithoutAValue(t *testing.T) {
	cli := newTestCLI(t.TempDir())
	chainPath := p51WriteChainConfig(t, p51SingleTaskChain()...)

	code, stdout, stderr := runCLI(t, cli, p51RunArgs(chainPath, "--agent-run-args", "-p", "--agent-run-args", "--mode")...)
	if code != exitUsage {
		t.Fatalf("a prompt followed by a flag must be a usage error, code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "without a prompt value") {
		t.Fatalf("the refusal must name the missing prompt value, stderr=%q", stderr)
	}
	_ = stdout
}

// TestP109S2CLIAcceptsPromptRunArgs is the positive control: a prompt-carrying
// argv passes the CLI layer and the run proceeds to its ordinary refusals.
func TestP109S2CLIAcceptsPromptRunArgs(t *testing.T) {
	cli := newTestCLI(t.TempDir())
	chainPath := p51WriteChainConfig(t, p51SingleTaskChain()...)

	code, stdout, stderr := runCLI(t, cli, p51RunArgs(chainPath, "--agent-run-args", "-p", "--agent-run-args", "do the thing")...)
	if code == exitUsage {
		t.Fatalf("a prompt-carrying argv must pass the CLI layer, stderr=%s", stderr)
	}
	if strings.Contains(stderr, "--agent-run-args") {
		t.Fatalf("the argv flags must be accepted, stderr=%q", stderr)
	}
	_ = stdout
}

// TestP109S2CLIRefusesUnusableRunArgsTokens pins the token rules: a control
// character, an over-long token and an empty value are usage errors.
func TestP109S2CLIRefusesUnusableRunArgsTokens(t *testing.T) {
	cli := newTestCLI(t.TempDir())
	chainPath := p51WriteChainConfig(t, p51SingleTaskChain()...)
	cases := []struct {
		name    string
		tokens  []string
		wantMsg string
	}{
		{
			name:    "control character",
			tokens:  []string{"--agent-run-args", "bad\ntoken", "--agent-run-args", "-p", "--agent-run-args", "prompt"},
			wantMsg: "control character",
		},
		{
			name:    "over-long token",
			tokens:  []string{"--agent-run-args", strings.Repeat("a", adapters.AgentRunnerRunArgsMaxTokenBytes+1)},
			wantMsg: "exceeds",
		},
		{
			name:    "empty environment name",
			tokens:  []string{"--agent-env-allow", ""},
			wantMsg: "environment name is empty",
		},
		{
			// L1: the prompt rule judges every instance, so a usable first -p does
			// not hide a later one whose value is another flag.
			name:    "second prompt instance is a flag",
			tokens:  []string{"--agent-run-args", "-p", "--agent-run-args", "a", "--agent-run-args", "-p", "--agent-run-args", "-bad"},
			wantMsg: "without a prompt value",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(t, cli, p51RunArgs(chainPath, testCase.tokens...)...)
			if code != exitUsage {
				t.Fatalf("an unusable declaration must be a usage error, code=%d stdout=%s stderr=%s", code, stdout, stderr)
			}
			if !strings.Contains(stderr, testCase.wantMsg) {
				t.Fatalf("the refusal must name %q, stderr=%q", testCase.wantMsg, stderr)
			}
		})
	}
}

// TestP109S2CLINeverEchoesRefusedRunArgsTokens pins the diagnostic redaction: the
// flag package echoes a refused value verbatim, so neither the text output nor the
// --json error field may carry the token, while the stable classification and the
// flag name stay diagnosable.
func TestP109S2CLINeverEchoesRefusedRunArgsTokens(t *testing.T) {
	cli := newTestCLI(t.TempDir())
	chainPath := p51WriteChainConfig(t, p51SingleTaskChain()...)
	const sentinel = "SECRET-SENTINEL-ARGV-TOKEN"
	cases := []struct {
		name    string
		tokens  []string
		wantMsg string
	}{
		{
			name:    "control character",
			tokens:  []string{"--agent-run-args", sentinel + "\ntail", "--agent-run-args", "-p", "--agent-run-args", "prompt"},
			wantMsg: "control character",
		},
		{
			name:    "over-long token",
			tokens:  []string{"--agent-run-args", sentinel + strings.Repeat("a", adapters.AgentRunnerRunArgsMaxTokenBytes)},
			wantMsg: "exceeds",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			for _, jsonMode := range []bool{false, true} {
				extra := testCase.tokens
				if jsonMode {
					// --json must precede the failing flag: the parse aborts at the
					// refusal, so a later --json would never be applied.
					extra = append([]string{"--json"}, testCase.tokens...)
				}
				code, stdout, stderr := runCLI(t, cli, p51RunArgs(chainPath, extra...)...)
				if code != exitUsage {
					t.Fatalf("jsonMode=%v: an unusable declaration must be a usage error, code=%d stdout=%s stderr=%s", jsonMode, code, stdout, stderr)
				}
				if !strings.Contains(stdout+stderr, testCase.wantMsg) {
					t.Fatalf("jsonMode=%v: the refusal must keep %q, stdout=%q stderr=%q", jsonMode, testCase.wantMsg, stdout, stderr)
				}
				if strings.Contains(stdout, sentinel) || strings.Contains(stderr, sentinel) {
					t.Fatalf("jsonMode=%v: the refusal echoed the argv token, stdout=%q stderr=%q", jsonMode, stdout, stderr)
				}
			}
		})
	}
}

// TestP109S2CLICollectsTheNewFlags pins that the two repeatable flags reach the
// declaration: on a supervised definition they are AgentRunner inputs, so the
// mutual exclusion must refuse before anything is read.
func TestP109S2CLICollectsTheNewFlags(t *testing.T) {
	cli := newTestCLI(t.TempDir())
	chainPath := writeSupervisedChainConfig(t)
	cases := []struct {
		name  string
		extra []string
	}{
		{name: "run args", extra: []string{"--agent-run-args", "-p", "--agent-run-args", "prompt"}},
		{name: "environment allowlist", extra: []string{"--agent-env-allow", "PATH"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(t, cli, p51RunArgs(chainPath, testCase.extra...)...)
			if code == exitSuccess {
				t.Fatalf("a supervised definition with AgentRunner flags must be refused, stdout=%s", stdout)
			}
			if !strings.Contains(stderr, "mutually exclusive with AgentRunner input flags") {
				t.Fatalf("the refusal must be the mutual exclusion, stderr=%q", stderr)
			}
		})
	}
}

// equalStrings compares two string slices element for element.
func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
