package adapters

// P109 S2-ENFORCEMENT-ASSEMBLY -- single environment snapshot (M4 fix round 2).
//
// The defect this file pins is a source-shape invariant rather than a runtime
// behaviour: StartAgentRunnerProcess used to read the effective child environment
// twice (once inside reconcileFrozenSpawn, once for the spawn), so a key that
// entered os.Environ() between the two reads was reconciled against one view and
// spawned from another. Injecting that interleaving deterministically is not
// possible from a test, so the invariant is asserted on the source text, the same
// way this repository pins other compile-time shapes.

import (
	"os"
	"strings"
	"testing"
)

// agentRunnerSourceFunctionBody returns the body of one top-level function from a
// Go source file, delimited by the next top-level "func " line.
func agentRunnerSourceFunctionBody(t *testing.T, source, signature string) string {
	t.Helper()
	start := strings.Index(source, signature)
	if start < 0 {
		t.Fatalf("signature %q not found in the source", signature)
	}
	rest := source[start+len(signature):]
	end := strings.Index(rest, "\nfunc ")
	if end < 0 {
		t.Fatalf("no following top-level function after %q", signature)
	}
	return rest[:end]
}

// TestAgentRunnerPinnedCLIReadsTheChildEnvOnce pins the single-snapshot rule:
// the launcher computes childEnv exactly once per start, hands that slice to the
// frozen-template reconciliation, and spawns with the same slice. A second
// childEnv call anywhere in either function reopens the escape window.
func TestAgentRunnerPinnedCLIReadsTheChildEnvOnce(t *testing.T) {
	source, err := os.ReadFile("agent_runner_pinned_cli.go")
	if err != nil {
		t.Fatalf("read the launcher source: %v", err)
	}
	text := string(source)

	start := agentRunnerSourceFunctionBody(t, text, "func (launcher *AgentRunnerPinnedCLILauncher) StartAgentRunnerProcess(")
	if count := strings.Count(start, "childEnv("); count != 1 {
		t.Fatalf("StartAgentRunnerProcess must read childEnv exactly once, found %d occurrences", count)
	}
	if !strings.Contains(start, "effectiveEnv := launcher.childEnv(launch.Env)") {
		t.Fatalf("StartAgentRunnerProcess must snapshot the effective env into effectiveEnv")
	}
	if !strings.Contains(start, "reconcileFrozenSpawn(launch, grace, effectiveEnv)") {
		t.Fatalf("the reconciliation must receive the same effectiveEnv snapshot the spawn uses")
	}
	if !strings.Contains(start, "append([]string(nil), effectiveEnv...)") {
		t.Fatalf("the spawn must use the reconciled effectiveEnv snapshot")
	}

	reconcile := agentRunnerSourceFunctionBody(t, text, "func (launcher *AgentRunnerPinnedCLILauncher) reconcileFrozenSpawn(")
	if strings.Contains(reconcile, "childEnv(") {
		t.Fatalf("reconcileFrozenSpawn must never read the environment itself; it judges the caller's snapshot")
	}
}
