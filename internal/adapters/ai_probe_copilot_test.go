package adapters

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type fakeCopilotCLIProbeExecutor struct {
	called              bool
	invocation          CopilotCLIProbeInvocation
	retainedEnvironment map[string][]byte
	execution           CopilotCLIProbeExecution
}

func (executor *fakeCopilotCLIProbeExecutor) Execute(_ context.Context, invocation CopilotCLIProbeInvocation) CopilotCLIProbeExecution {
	executor.called = true
	executor.retainedEnvironment = invocation.Environment
	executor.invocation = invocation
	executor.invocation.Args = slices.Clone(invocation.Args)
	executor.invocation.Environment = make(map[string][]byte, len(invocation.Environment))
	for name, value := range invocation.Environment {
		executor.invocation.Environment[name] = slices.Clone(value)
	}
	return executor.execution
}

func TestCopilotCLIProbeBuildsIsolatedDeepSeekSmoke(t *testing.T) {
	executor := &fakeCopilotCLIProbeExecutor{execution: CopilotCLIProbeExecution{
		Outcome:               "exited",
		ExitCode:              0,
		ResultSeen:            true,
		ResultExit:            0,
		ResultUsageSeen:       true,
		Reply:                 "PONG",
		RequestsUsed:          1,
		UsageSeen:             true,
		UsageUserRequests:     1,
		UsageProviderRequests: 1,
		Evidence:              []string{queueHashOne},
	}}
	probe := CopilotCLIProbe{
		Executable:       `C:\bin\copilot.exe`,
		WorkingDirectory: `C:\probe`,
		Executor:         executor,
	}
	credential := []byte("not-a-real-secret")
	result, err := probe.Probe(context.Background(), deepSeekProfile(), credential, "agent-runner-cli", 1)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "available" || result.RequestsUsed != 1 {
		t.Fatalf("unexpected result: %+v", result)
	}
	// P85 F13 (`-C` ruling): a credential-bearing (secret) spawn carries NO working
	// directory argument - the child's working directory is decided by
	// ProcessSpec.Dir alone - while the host-auth path keeps `-C <dir>`. The expected
	// argv below is therefore the secret template.
	wantArgs := []string{
		"-p", "Reply with exactly PONG and nothing else. Do not call any tool.",
		"--name", "proofrail-availability-probe",
		"--model", "deepseek-flash",
		"--output-format", "json",
		"--stream", "on",
		"--max-ai-credits", "30",
		"--disable-builtin-mcps",
		"--disallow-temp-dir",
		"--no-custom-instructions",
		"--no-ask-user",
		"--no-auto-update",
		"--no-color",
		"--no-remote",
		"--no-remote-export",
		"--secret-env-vars", "COPILOT_PROVIDER_API_KEY",
		"--deny-url=https://*",
		"--deny-url=http://*",
		"--available-tools=powershell",
		"--deny-tool=shell",
	}
	if !slices.Equal(executor.invocation.Args, wantArgs) {
		t.Fatalf("unexpected args:\n got: %#v\nwant: %#v", executor.invocation.Args, wantArgs)
	}
	// P85 F13: the probe hands the executor the launch template it proved before the
	// credential was resolved, the template is the ONE constructor's output, and the
	// secret template cannot carry a working-directory flag (which is why the working
	// directory of a BYOK child is ProcessSpec.Dir alone).
	frozen := executor.invocation.FrozenSpawn
	if frozen == nil {
		t.Fatal("the probe must pass the frozen launch template to the executor")
	}
	if frozen.AuthMode != "secret" || frozen.Executable != probe.Executable || frozen.WorkingDirectory != probe.WorkingDirectory {
		t.Fatalf("unexpected frozen template header: %+v", *frozen)
	}
	if slices.Contains(frozen.Args, "-C") || slices.Contains(frozen.Args, "--working-directory") {
		t.Fatalf("the credential-bearing template must not name a working directory: %#v", frozen.Args)
	}
	wantTemplate, templateErr := copilotCLIProbeLaunchSpec(probe.Executable, probe.WorkingDirectory, "secret", deepSeekProfile().Model, 1, defaultCopilotCLIOutputBytes)
	if templateErr != nil {
		t.Fatalf("the frozen template must be constructible through the launch-template constructor: %v", templateErr)
	}
	if !slices.Equal(frozen.Args, wantTemplate.Args) || frozen.AuthMode != wantTemplate.AuthMode ||
		frozen.OutputBound != wantTemplate.OutputBound || !slices.Equal(frozen.EnvironmentKeys, wantTemplate.EnvironmentKeys) {
		t.Fatalf("the spawned template drifted from the constructor:\n got: %+v\nwant: %+v", *frozen, wantTemplate)
	}
	wantEnvironment := map[string]string{
		"COPILOT_PROVIDER_TYPE":     "anthropic",
		"COPILOT_PROVIDER_BASE_URL": "https://api.deepseek.com/anthropic",
		"COPILOT_PROVIDER_API_KEY":  "not-a-real-secret",
		"COPILOT_MODEL":             "deepseek-flash",
	}
	if len(executor.invocation.Environment) != len(wantEnvironment) {
		t.Fatalf("unexpected environment names: %#v", executor.invocation.Environment)
	}
	for name, want := range wantEnvironment {
		if got := string(executor.invocation.Environment[name]); got != want {
			t.Fatalf("unexpected %s value", name)
		}
	}
	for name, value := range executor.retainedEnvironment {
		for _, character := range value {
			if character != 0 {
				t.Fatalf("temporary %s value was not cleared", name)
			}
		}
	}
}

func TestParseCopilotCLIProbeOutputRequiresOneStructuredRequest(t *testing.T) {
	stdout := strings.Join([]string{
		`{"type":"model.call_start","data":{"model":"deepseek-flash"}}`,
		`{"type":"assistant.message","data":{"content":"PONG","toolRequests":[]}}`,
		`{"type":"result","exitCode":0,"usage":{"premiumRequests":0}}`,
	}, "\n")
	usage := `{"totalUserRequests":1,"modelMetrics":{"deepseek-flash":{"requests":{"count":1}}}}`
	execution := parseCopilotCLIProbeOutput([]byte(stdout), []byte(usage))
	if execution.FailureCode != "" || !execution.ResultSeen || execution.ResultExit != 0 || execution.Reply != "PONG" || execution.ToolCalls != 0 || execution.RequestsUsed != 1 || !execution.UsageSeen {
		t.Fatalf("unexpected execution: %+v", execution)
	}
}

func TestCopilotCLIProbeRejectsMissingOrContradictoryUsage(t *testing.T) {
	for name, execution := range map[string]CopilotCLIProbeExecution{
		"missing": {
			Outcome:         "exited",
			ExitCode:        0,
			ResultSeen:      true,
			ResultUsageSeen: true,
			Reply:           "PONG",
			RequestsUsed:    1,
		},
		"zero-user-requests": {
			Outcome:               "exited",
			ExitCode:              0,
			ResultSeen:            true,
			ResultUsageSeen:       true,
			Reply:                 "PONG",
			RequestsUsed:          1,
			UsageSeen:             true,
			UsageUserRequests:     0,
			UsageProviderRequests: 1,
		},
		"two-provider-requests": {
			Outcome:               "exited",
			ExitCode:              0,
			ResultSeen:            true,
			ResultUsageSeen:       true,
			Reply:                 "PONG",
			RequestsUsed:          2,
			UsageSeen:             true,
			UsageUserRequests:     1,
			UsageProviderRequests: 2,
		},
	} {
		t.Run(name, func(t *testing.T) {
			executor := &fakeCopilotCLIProbeExecutor{execution: execution}
			probe := CopilotCLIProbe{Executable: "copilot.exe", WorkingDirectory: `C:\probe`, Executor: executor}
			result, err := probe.Probe(context.Background(), deepSeekProfile(), []byte("not-a-real-secret"), "agent-runner-cli", 1)
			if err != nil {
				t.Fatal(err)
			}
			if result.Status != "unavailable" || result.Reason != "response_invalid" {
				t.Fatalf("incomplete usage was accepted: %+v", result)
			}
		})
	}
}

func TestCopilotCLIProbeRejectsResultWithoutUsage(t *testing.T) {
	executor := &fakeCopilotCLIProbeExecutor{execution: CopilotCLIProbeExecution{
		Outcome:               "exited",
		ExitCode:              0,
		ResultSeen:            true,
		Reply:                 "PONG",
		RequestsUsed:          1,
		UsageSeen:             true,
		UsageUserRequests:     1,
		UsageProviderRequests: 1,
	}}
	probe := CopilotCLIProbe{Executable: "copilot.exe", WorkingDirectory: `C:\probe`, Executor: executor}
	result, err := probe.Probe(context.Background(), deepSeekProfile(), []byte("not-a-real-secret"), "agent-runner-cli", 1)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "unavailable" || result.Reason != "response_invalid" {
		t.Fatalf("missing result usage was accepted: %+v", result)
	}
}

func TestParseCopilotCLIProbeOutputClassifiesOnlyStructuredFailure(t *testing.T) {
	stdout := `{"type":"error","data":{"error":{"code":"invalid_api_key","message":"not-a-real-secret"}}}`
	execution := parseCopilotCLIProbeOutput([]byte(stdout), nil)
	if execution.FailureCode != "credential_rejected" {
		t.Fatalf("unexpected failure classification: %+v", execution)
	}
}

func TestManagedCopilotCLIProbeExecutorFailsClosedWhenExecutableIsMissing(t *testing.T) {
	executor := ManagedCopilotCLIProbeExecutor{TemporaryDirectory: t.TempDir()}
	execution := executor.Execute(context.Background(), CopilotCLIProbeInvocation{
		Executable:       t.TempDir() + string([]byte{92}) + "missing-copilot.exe",
		WorkingDirectory: t.TempDir(),
	})
	if execution.Outcome != "start-failed" || len(execution.Evidence) == 0 {
		t.Fatalf("unexpected execution: %+v", execution)
	}
}

// TestManagedCopilotCLIProbeExecutorNeverPassesLogDir is the F8 regression: the
// child argv must carry no log destination at all, so the only artifact the child
// can write is the bounded, structured usage file.
// Mutation check: re-adding "--log-dir" (and a directory) to copilotCLIProbeExecArgs
// turns this test red.
func TestManagedCopilotCLIProbeExecutorNeverPassesLogDir(t *testing.T) {
	usagePath := filepath.Join(t.TempDir(), "usage.json")
	args := copilotCLIProbeExecArgs([]string{"-p", "prompt"}, usagePath)
	logDirFlags := 0
	usageFlagAt := -1
	for index, arg := range args {
		if strings.HasPrefix(strings.ToLower(arg), "--log") {
			logDirFlags++
		}
		if arg == "--usage-output-file" {
			usageFlagAt = index
		}
	}
	if logDirFlags != 0 {
		t.Fatalf("the probe argv must never name a log destination, got %#v", args)
	}
	if usageFlagAt < 0 || usageFlagAt+1 >= len(args) || args[usageFlagAt+1] != usagePath {
		t.Fatalf("the probe must keep the structured usage output, got %#v", args)
	}
	if len(args) != 4 {
		t.Fatalf("the probe argv must carry exactly the invocation args plus one usage pair, got %#v", args)
	}
}

// TestManagedCopilotCLIProbeExecutorRefusesHashMismatch is the F6 regression: an
// executor bound to an approved executable refuses to start when the file no
// longer matches, and no process is spawned (the outcome is the executor's own
// pre-spawn refusal, not a launcher result).
func TestManagedCopilotCLIProbeExecutorRefusesHashMismatch(t *testing.T) {
	root := t.TempDir()
	executablePath := filepath.Join(root, "copilot-probe")
	if err := os.WriteFile(executablePath, []byte("approved-content"), 0o700); err != nil {
		t.Fatal(err)
	}
	approved, err := CopilotCLIExecutableHash(executablePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(executablePath, []byte("swapped-content!"), 0o700); err != nil {
		t.Fatal(err)
	}
	executor := ManagedCopilotCLIProbeExecutor{TemporaryDirectory: root, ExpectedExecutableHash: approved}
	execution := executor.Execute(context.Background(), CopilotCLIProbeInvocation{
		Executable:       executablePath,
		WorkingDirectory: root,
	})
	if execution.Outcome != "start-failed" || len(execution.Evidence) == 0 {
		t.Fatalf("a mismatched executable must refuse before the spawn, got %+v", execution)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), "proofrail-ai-probe-") {
			t.Fatalf("a refused probe must leave no temporary directory, found %q", entry.Name())
		}
	}
}

func TestCopilotCLIProbeMapsStructuredFailuresWithoutDisclosure(t *testing.T) {
	for _, reason := range []string{
		"credential_rejected", "account_unavailable", "quota_exhausted", "network_unreachable",
		"tls_or_proxy_failure", "provider_unavailable", "model_unavailable", "policy_blocked",
	} {
		t.Run(reason, func(t *testing.T) {
			executor := &fakeCopilotCLIProbeExecutor{execution: CopilotCLIProbeExecution{
				Outcome:      "exited",
				ExitCode:     1,
				FailureCode:  reason,
				RequestsUsed: 1,
			}}
			probe := CopilotCLIProbe{Executable: "copilot.exe", WorkingDirectory: `C:\probe`, Executor: executor}
			secret := []byte("not-a-real-secret")
			result, err := probe.Probe(context.Background(), deepSeekProfile(), secret, "agent-runner-cli", 1)
			if err != nil {
				t.Fatal(err)
			}
			if result.Status != "unavailable" || result.Reason != reason || strings.Contains(result.Reason+strings.Join(result.Evidence, ""), string(secret)) {
				t.Fatalf("unexpected result: %+v", result)
			}
		})
	}
}

func TestCopilotCLIProbeRejectsIncompleteResponseAndDoesNotFallback(t *testing.T) {
	invalidExecutions := map[string]CopilotCLIProbeExecution{
		"missing-result": {Outcome: "exited", ExitCode: 0, Reply: "PONG", RequestsUsed: 1},
		"wrong-reply":    {Outcome: "exited", ExitCode: 0, ResultSeen: true, Reply: "pong", RequestsUsed: 1},
		"tool-called":    {Outcome: "exited", ExitCode: 0, ResultSeen: true, Reply: "PONG", ToolCalls: 1, RequestsUsed: 1},
		"no-request":     {Outcome: "exited", ExitCode: 0, ResultSeen: true, Reply: "PONG"},
		"two-requests":   {Outcome: "exited", ExitCode: 0, ResultSeen: true, Reply: "PONG", RequestsUsed: 2},
	}
	for name, execution := range invalidExecutions {
		t.Run(name, func(t *testing.T) {
			executor := &fakeCopilotCLIProbeExecutor{execution: execution}
			probe := CopilotCLIProbe{Executable: "copilot.exe", WorkingDirectory: `C:\probe`, Executor: executor}
			result, err := probe.Probe(context.Background(), deepSeekProfile(), []byte("not-a-real-secret"), "agent-runner-cli", 1)
			if err != nil {
				t.Fatal(err)
			}
			if result.Status != "unavailable" || result.Reason != "response_invalid" {
				t.Fatalf("unexpected result: %+v", result)
			}
		})
	}

	executor := &fakeCopilotCLIProbeExecutor{}
	probe := CopilotCLIProbe{Executable: "copilot.exe", WorkingDirectory: `C:\probe`, Executor: executor}
	if _, err := probe.Probe(context.Background(), deepSeekProfile(), []byte("not-a-real-secret"), "sessionbridge-silent", 1); err == nil {
		t.Fatal("expected unsupported channel error")
	}
	if executor.called {
		t.Fatal("probe fell back to the CLI for another channel")
	}
}

func TestCopilotCLIProbeMapsTimeoutWithoutRawError(t *testing.T) {
	executor := &fakeCopilotCLIProbeExecutor{execution: CopilotCLIProbeExecution{
		Outcome:      "timed-out",
		RequestsUsed: 1,
	}}
	probe := CopilotCLIProbe{Executable: "copilot.exe", WorkingDirectory: `C:\probe`, Executor: executor}
	result, err := probe.Probe(context.Background(), deepSeekProfile(), []byte("not-a-real-secret"), "agent-runner-cli", 1)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "unknown" || result.Reason != "timeout" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func copilotCLIProbeCreditArgument(t *testing.T, args []string) string {
	t.Helper()
	for index, argument := range args {
		if argument != "--max-ai-credits" {
			continue
		}
		if index+1 >= len(args) {
			t.Fatal("--max-ai-credits carries no value")
		}
		return args[index+1]
	}
	t.Fatal("--max-ai-credits is missing from the probe arguments")
	return ""
}

func TestCopilotCLIProbeAppliesCreditFloorWithoutChangingRequestBudget(t *testing.T) {
	for name, maximumRequests := range map[string]int{"floor-raised": 1, "floor-exact": copilotCLICreditFloor, "above-floor": 40} {
		t.Run(name, func(t *testing.T) {
			executor := &fakeCopilotCLIProbeExecutor{execution: CopilotCLIProbeExecution{
				Outcome:               "exited",
				ExitCode:              0,
				ResultSeen:            true,
				ResultExit:            0,
				ResultUsageSeen:       true,
				Reply:                 "PONG",
				RequestsUsed:          1,
				UsageSeen:             true,
				UsageUserRequests:     1,
				UsageProviderRequests: 1,
				Evidence:              []string{queueHashOne},
			}}
			probe := CopilotCLIProbe{Executable: "copilot.exe", WorkingDirectory: `C:\probe`, Executor: executor}
			result, err := probe.Probe(context.Background(), deepSeekProfile(), []byte("not-a-real-secret"), "agent-runner-cli", maximumRequests)
			if err != nil {
				t.Fatal(err)
			}
			wantCredits := maximumRequests
			if wantCredits < copilotCLICreditFloor {
				wantCredits = copilotCLICreditFloor
			}
			if got := copilotCLIProbeCreditArgument(t, executor.invocation.Args); got != strconv.Itoa(wantCredits) {
				t.Fatalf("unexpected --max-ai-credits: got %q want %d", got, wantCredits)
			}
			if result.Status != "available" || result.RequestsUsed != 1 {
				t.Fatalf("the product request budget must stay unchanged: %+v", result)
			}
		})
	}
}

func TestCopilotCLIProbeCreditFloorKeepsCliRejectionFailClosed(t *testing.T) {
	executor := &fakeCopilotCLIProbeExecutor{execution: CopilotCLIProbeExecution{
		Outcome:     "exited",
		ExitCode:    1,
		FailureCode: "policy_blocked",
	}}
	probe := CopilotCLIProbe{Executable: "copilot.exe", WorkingDirectory: `C:\probe`, Executor: executor}
	result, err := probe.Probe(context.Background(), deepSeekProfile(), []byte("not-a-real-secret"), "agent-runner-cli", 1)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status == "available" || result.Reason != "policy_blocked" {
		t.Fatalf("a CLI rejection must stay fail-closed: %+v", result)
	}
	if got := copilotCLIProbeCreditArgument(t, executor.invocation.Args); got != strconv.Itoa(copilotCLICreditFloor) {
		t.Fatalf("the floor must still be applied when the CLI rejects: got %q", got)
	}
}

// TestCopilotCLIProbeRejectsAutoModel pins OB-53's fifth item: `auto` is a routing
// alias, not a pinned model, so the argv layer refuses it before the CLI can pick a
// model the whitelist cannot check. Deleting the guard makes this test red.
func TestCopilotCLIProbeRejectsAutoModel(t *testing.T) {
	for _, value := range []string{"auto", "AUTO", " Auto "} {
		if err := copilotCLIProbeValidateFlagValue("--model", value); !errors.Is(err, ErrAIBYOKConfinement) {
			t.Fatalf("--model %q must be refused fail-closed, got %v", value, err)
		}
	}
	if err := copilotCLIProbeValidateFlagValue("--model", "deepseek-flash"); err != nil {
		t.Fatalf("a pinned model id must stay accepted, got %v", err)
	}
}

// TestCopilotCLIProbeLaunchSpecRejectsAutoModel covers the same guard through the one
// launch-spec constructor, so an `auto` model cannot reach a spawnable specification
// on either auth path (the host-auth path is covered by §2.4's ban).
func TestCopilotCLIProbeLaunchSpecRejectsAutoModel(t *testing.T) {
	_, err := copilotCLIProbeLaunchSpec(`C:\bin\copilot.exe`, `C:\probe`, "host", "auto", 1, defaultCopilotCLIOutputBytes)
	if !errors.Is(err, ErrAIBYOKConfinement) {
		t.Fatalf("the launch-spec constructor must refuse the auto model fail-closed, got %v", err)
	}
}
