package console

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/larsonzh/prfrail/internal/adapters"
	"github.com/larsonzh/prfrail/internal/evidence"
	"github.com/larsonzh/prfrail/internal/snapshot"
	"github.com/larsonzh/prfrail/internal/tickets"
)

// TestP145AgentRunnerOptionsCostLedgerSinkReachesPublisher pins the assembly
// wiring: AgentRunnerAssemblyOptions.CostLedgerSink must be forwarded to the
// terminal publisher bound for each task.
//
// Mutation check: removing CostLedgerSink: options.CostLedgerSink from the
// publisher literal in agentRunnerBindTasks leaves the sink nil and turns this
// red.
func TestP145AgentRunnerOptionsCostLedgerSinkReachesPublisher(t *testing.T) {
	fixture := newAssemblyFixture(t, assemblyKnobs{})
	options := fixture.options

	snapshotRecord, err := options.CostLedger.Snapshot()
	if err != nil {
		t.Fatalf("snapshot fixture cost ledger: %v", err)
	}
	canonical, err := evidence.EncodeCanonical(snapshotRecord)
	if err != nil {
		t.Fatalf("encode fixture cost ledger: %v", err)
	}
	ledgerPath := filepath.Join(fixture.runRoot, defaultCostLedgerName)
	if err := os.WriteFile(ledgerPath, canonical, 0o600); err != nil {
		t.Fatalf("write existing cost ledger: %v", err)
	}
	sink, err := tickets.OpenDurableCostLedgerAt(context.Background(), ledgerPath, snapshotRecord)
	if err != nil {
		t.Fatalf("open durable cost ledger sink: %v", err)
	}
	t.Cleanup(func() { _ = sink.Close() })
	options.CostLedgerSink = sink

	if err := ensureAgentRunnerEventLogMarker(runEventLogPath(options.RunRoot)); err != nil {
		t.Fatalf("write run-root marker: %v", err)
	}
	store, err := adapters.NewAgentRunnerReplayStoreForRun(options.RunRoot, options.RunID)
	if err != nil {
		t.Fatalf("new replay store: %v", err)
	}
	snapshotStore, err := snapshot.NewStore(filepath.Join(options.RunRoot, "p145-snapshot-store"), 0)
	if err != nil {
		t.Fatalf("new snapshot store: %v", err)
	}
	snapshotRoot := filepath.Join(options.RunRoot, "p145-snapshots")
	if err := os.MkdirAll(snapshotRoot, 0o755); err != nil {
		t.Fatalf("mkdir snapshot root: %v", err)
	}
	workspaceRoot := agentRunnerWorkspacePath(options.RunRoot, assemblyTaskID, 1)
	if err := os.MkdirAll(workspaceRoot, 0o755); err != nil {
		t.Fatalf("mkdir workspace: %v", err)
	}

	tasks, err := agentRunnerBindTasks(
		options,
		[]agentRunnerTaskBinding{{TaskID: assemblyTaskID, StepID: assemblyStepID}},
		[]adapters.AgentRunnerRequestRecord{options.RequestRecord},
		store, nil, snapshotStore, snapshotRoot,
		func() time.Time { return time.Now().UTC() },
	)
	if err != nil {
		t.Fatalf("bind task ports: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("single-task plan must bind one task, got %d", len(tasks))
	}
	if tasks[0].publisher == nil {
		t.Fatalf("task publisher must be bound")
	}
	if tasks[0].publisher.CostLedgerSink != sink {
		t.Fatalf("agentRunnerBindTasks must forward options.CostLedgerSink to the terminal publisher, got %v", tasks[0].publisher.CostLedgerSink)
	}
	wantLedgerPath, err := filepath.EvalSymlinks(ledgerPath)
	if err != nil {
		t.Fatalf("resolve cost ledger path: %v", err)
	}
	if got := tasks[0].publisher.CostLedgerSink.Path(); got != wantLedgerPath {
		t.Fatalf("publisher durable sink path = %q, want %q", got, wantLedgerPath)
	}
}

// TestP145ExecuteAgentRunnerRunOpensDurableCostLedgerSink pins the CLI wiring:
// executeAgentRunnerRun opens the durable sink over the derived existing cost
// ledger before the assembly entry runs, so the side-car lock exists even when
// the assembly refuses the run (here at the identity gate, before any run
// state). A missing OpenDurableCostLedgerAt call turns this red.
//
// Mutation check: removing the OpenDurableCostLedgerAt call from
// executeAgentRunnerRun leaves cost-ledger.json.lock absent and turns this red.
func TestP145ExecuteAgentRunnerRunOpensDurableCostLedgerSink(t *testing.T) {
	runRoot := t.TempDir()
	recordsDir := t.TempDir()
	cli := newTestCLI(t.TempDir())
	var observedOptions AgentRunnerAssemblyOptions
	observed := false
	cli.observeAgentRunnerOptions = func(options AgentRunnerAssemblyOptions) {
		observed = true
		observedOptions = options
	}
	defer func() { cli.observeAgentRunnerOptions = nil }()
	chainPath := p51WriteChainConfig(t, p51SingleTaskChain()...)
	records := p83Fix6WriteAgentRunnerRecords(t, recordsDir, p51RunID)
	amount := int64(1000)
	ledgerPath := writeCostLedgerFixture(t, runRoot, tickets.CostPricingDocumented, &amount)
	before, err := os.ReadFile(ledgerPath)
	if err != nil {
		t.Fatalf("read cost ledger before run: %v", err)
	}
	lockPath := ledgerPath + ".lock"
	if _, statErr := os.Stat(lockPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("test precondition: lock file must not exist yet, stat err=%v", statErr)
	}

	args := append([]string{
		"run",
		"--chain", chainPath,
		"--run-id", p51RunID,
		"--run-dir", runRoot,
		"--agent-identity", "restricted",
	}, records...)
	code, stdout, stderr := runCLI(t, cli, args...)
	if code == exitSuccess {
		t.Fatalf("a non-current selection must be refused by the assembly gate, stdout=%s", stdout)
	}
	if !strings.Contains(stderr, ErrAgentRunnerIdentitySelectionRefused.Error()) {
		t.Fatalf("the flag must reach the assembly identity gate, stderr=%q", stderr)
	}
	if _, statErr := os.Stat(lockPath); statErr != nil {
		t.Fatalf("executeAgentRunnerRun must open the durable cost ledger sink at %q: %v", ledgerPath, statErr)
	}
	if _, statErr := os.Stat(ledgerPath + ".init"); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("opening an existing ledger must never write an init marker, stat err=%v", statErr)
	}
	after, err := os.ReadFile(ledgerPath)
	if err != nil {
		t.Fatalf("read cost ledger after run: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("opening the durable sink must not mutate the existing ledger bytes")
	}
	if _, statErr := os.Stat(runEventLogPath(runRoot)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a refused selection must create no event log, stat error = %v", statErr)
	}
	if !observed {
		t.Fatalf("executeAgentRunnerRun must construct the AgentRunner assembly options")
	}
	if observedOptions.CostLedgerSink == nil {
		t.Fatalf("executeAgentRunnerRun must wire the durable cost ledger sink into AgentRunnerAssemblyOptions.CostLedgerSink")
	}
	wantLedgerPath, err := filepath.EvalSymlinks(ledgerPath)
	if err != nil {
		t.Fatalf("resolve cost ledger path: %v", err)
	}
	if got := observedOptions.CostLedgerSink.Path(); got != wantLedgerPath {
		t.Fatalf("CLI-wired durable cost ledger sink path = %q, want %q", got, wantLedgerPath)
	}
}
