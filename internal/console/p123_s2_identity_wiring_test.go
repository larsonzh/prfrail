package console

// P123 S2-ASSEMBLY-IDENTITY-WIRING -- console carrier tests.
//
// These tests pin the assembly-side half of the identity wiring:
//
//   - T-C1: a zero AgentCLI.Identity stays the operator's current identity through
//     the process config and the (A') waiting launch request;
//   - T-C2: a non-zero identity reaches both constructions, and every hop holds
//     independent SID slices (no aliasing of the source).

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/larsonzh/prfrail/internal/adapters"
	"github.com/larsonzh/prfrail/internal/guard"
	"github.com/larsonzh/prfrail/internal/snapshot"
)

func p123IdentityTestRecord() adapters.AgentRunnerRequestRecord {
	return adapters.AgentRunnerRequestRecord{
		SchemaVersion: "1",
		Request: adapters.AgentRunnerRequest{
			RequestID: "request-p123",
			RunID:     "run-p123",
			TaskID:    "task-p123",
			StepID:    "step-p123",
			Attempt:   1,
			AdapterID: "adapter-p123",
		},
		RecordHash: "sha256:0000000000000000000000000000000000000000000000000000000000000000",
	}
}

func p123ZeroIdentityTestOptions() AgentRunnerAssemblyOptions {
	return AgentRunnerAssemblyOptions{
		AgentCLI: AgentRunnerCLIOptions{
			Executable:  "agent-cli",
			Version:     "1.0.0",
			VersionArgs: []string{"--version"},
			RunArgs:     []string{"-p", "prompt"},
			Env:         []string{"PATH=/usr/bin"},
			Grace:       2 * time.Second,
			Timeout:     time.Minute,
			MaxLogBytes: 1 << 20,
		},
	}
}

// TestP123IdentityZeroValueStaysCurrentThroughAssembly pins T-C1: the zero
// ProcessIdentitySpec remains the operator's current identity through the
// assembly's process config and launch request, and the existing fields keep
// their exact values.
func TestP123IdentityZeroValueStaysCurrentThroughAssembly(t *testing.T) {
	options := p123ZeroIdentityTestOptions()
	process := agentRunnerProcessConfig(options)
	if !reflect.DeepEqual(process.Identity, guard.ProcessIdentitySpec{}) {
		t.Fatalf("zero CLI identity must stay current through the process config, got %+v", process.Identity)
	}
	if process.Command != options.AgentCLI.Executable ||
		!reflect.DeepEqual(process.Args, options.AgentCLI.RunArgs) ||
		!reflect.DeepEqual(process.Env, options.AgentCLI.Env) ||
		process.Grace != options.AgentCLI.Grace {
		t.Fatalf("the zero-identity process config must keep the existing fields unchanged, got %+v", process)
	}

	record := p123IdentityTestRecord()
	request := agentRunnerRunRequest(record, process, "/workspace-p123", options.AgentCLI, nil)
	if !reflect.DeepEqual(request.Launch.Identity, guard.ProcessIdentitySpec{}) {
		t.Fatalf("zero process identity must stay zero in the launch request, got %+v", request.Launch.Identity)
	}
	if request.Launch.RequestID != record.Request.RequestID ||
		request.Launch.RunID != record.Request.RunID ||
		request.Launch.AdapterID != record.Request.AdapterID ||
		request.Launch.Command != process.Command ||
		!reflect.DeepEqual(request.Launch.Args, options.AgentCLI.RunArgs) ||
		request.Launch.Dir != "/workspace-p123" ||
		!reflect.DeepEqual(request.Launch.Env, options.AgentCLI.Env) ||
		request.Launch.Grace != process.Grace ||
		request.Launch.WorkspaceRoot != "/workspace-p123" {
		t.Fatalf("the zero-identity launch request must keep the existing fields unchanged, got %+v", request.Launch)
	}
}

// TestP123IdentityPropagatesToProcessConfigAndRunRequest pins T-C2: a non-zero
// identity (restricted kind with both SID lists) reaches the process config and
// the (A') launch request with deep copies at each hop.
func TestP123IdentityPropagatesToProcessConfigAndRunRequest(t *testing.T) {
	want := guard.ProcessIdentitySpec{
		Kind:           guard.IdentityRestricted,
		DenyOnlySIDs:   []string{"S-1-5-32-544"},
		RestrictedSIDs: []string{"S-1-1-0", "S-1-5-32-545"},
	}
	options := p123ZeroIdentityTestOptions()
	options.AgentCLI.Identity = guard.ProcessIdentitySpec{
		Kind:           want.Kind,
		DenyOnlySIDs:   append([]string(nil), want.DenyOnlySIDs...),
		RestrictedSIDs: append([]string(nil), want.RestrictedSIDs...),
	}

	process := agentRunnerProcessConfig(options)
	if !reflect.DeepEqual(process.Identity, want) {
		t.Fatalf("the process config identity = %+v, want %+v", process.Identity, want)
	}
	// Mutating the assembly options after the call must not change the result: the
	// helper deep-copied both SID slices.
	options.AgentCLI.Identity.DenyOnlySIDs[0] = "S-1-5-32-544-mutated"
	options.AgentCLI.Identity.RestrictedSIDs[0] = "S-1-1-0-mutated"
	if !reflect.DeepEqual(process.Identity, want) {
		t.Fatalf("mutating the CLI option SID slices must not change the process config, got %+v", process.Identity)
	}

	record := p123IdentityTestRecord()
	request := agentRunnerRunRequest(record, process, "/workspace-p123", options.AgentCLI, nil)
	if !reflect.DeepEqual(request.Launch.Identity, want) {
		t.Fatalf("the launch identity = %+v, want %+v", request.Launch.Identity, want)
	}
	// Mutating the process spec after the call must not change the launch request:
	// the launch hop deep-copied both SID slices too.
	process.Identity.DenyOnlySIDs[0] = "S-1-5-32-544-mutated-again"
	process.Identity.RestrictedSIDs[1] = "S-1-5-32-545-mutated"
	if !reflect.DeepEqual(request.Launch.Identity, want) {
		t.Fatalf("mutating the process SID slices must not change the launch identity, got %+v", request.Launch.Identity)
	}
}

// TestP123IdentityReachesBoundTaskProcessThroughAssembly pins the console seam
// itself: agentRunnerBindTasks must carry the assembly identity both into the
// per-task process config and into the dispatcher.Process used by the live
// dispatch. It also pins that the bound configs do not alias the option slices.
func TestP123IdentityReachesBoundTaskProcessThroughAssembly(t *testing.T) {
	fixture := newAssemblyFixture(t, assemblyKnobs{})
	options := fixture.options
	want := guard.ProcessIdentitySpec{
		Kind:           guard.IdentityRestricted,
		DenyOnlySIDs:   []string{"S-1-5-32-544"},
		RestrictedSIDs: []string{"S-1-1-0", "S-1-5-32-545"},
	}
	options.AgentCLI.Identity = guard.ProcessIdentitySpec{
		Kind:           want.Kind,
		DenyOnlySIDs:   append([]string(nil), want.DenyOnlySIDs...),
		RestrictedSIDs: append([]string(nil), want.RestrictedSIDs...),
	}
	if err := ensureAgentRunnerEventLogMarker(runEventLogPath(options.RunRoot)); err != nil {
		t.Fatal(err)
	}
	store, err := adapters.NewAgentRunnerReplayStoreForRun(options.RunRoot, options.RunID)
	if err != nil {
		t.Fatal(err)
	}
	snapshotStore, err := snapshot.NewStore(filepath.Join(options.RunRoot, "p123-snapshot-store"), 0)
	if err != nil {
		t.Fatal(err)
	}
	snapshotRoot := filepath.Join(options.RunRoot, "p123-snapshots")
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
		options.Clock,
	)
	if err != nil {
		t.Fatalf("bind the task ports: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("the single-task plan must bind one task, got %d", len(tasks))
	}
	if !reflect.DeepEqual(tasks[0].process.Identity, want) {
		t.Fatalf("the bound task process identity = %+v, want %+v", tasks[0].process.Identity, want)
	}
	dispatcher, ok := tasks[0].dispatcher.(*adapters.AgentRunnerReplayDispatcher)
	if !ok {
		t.Fatalf("the bound dispatcher = %T, want *adapters.AgentRunnerReplayDispatcher", tasks[0].dispatcher)
	}
	if !reflect.DeepEqual(dispatcher.Process.Identity, want) {
		t.Fatalf("the dispatcher process identity = %+v, want %+v", dispatcher.Process.Identity, want)
	}
	options.AgentCLI.Identity.RestrictedSIDs[0] = "S-1-1-0-mutated"
	if !reflect.DeepEqual(tasks[0].process.Identity, want) || !reflect.DeepEqual(dispatcher.Process.Identity, want) {
		t.Fatal("the bound process configs must not alias the assembly option SID slices")
	}
}
