package console

// P135 S2-REAL-DISPATCH-PILOT -- CLI opt-in identity selection tests.
//
// These tests pin the --agent-identity surface of the `run` command:
//
//   - the closed set is exactly `dedicated:<account>` and `restricted`;
//   - every other value is a usage error with zero side effect;
//   - absent keeps the zero value (current identity) and the pre-existing
//     behaviour;
//   - a supplied selection requires the AgentRunner assembly (no consumer on the
//     noop path) and counts as a provided AgentRunner input for the supervised
//     mutual exclusion;
//   - a valid selection reaches the assembly's C1 gate and is refused there.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/larsonzh/prfrail/internal/guard"
	"github.com/larsonzh/prfrail/internal/tickets"
)

// TestParseAgentRunnerIdentityFlagClosedSet pins the two accepted forms: a
// dedicated local account short name and the account-less restricted kind.
func TestParseAgentRunnerIdentityFlagClosedSet(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want guard.ProcessIdentitySpec
	}{
		{
			name: "dedicated local account",
			raw:  "dedicated:pfrail-agent",
			want: guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: "pfrail-agent"},
		},
		{
			name: "restricted",
			raw:  "restricted",
			want: guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := parseAgentRunnerIdentityFlag(testCase.raw)
			if err != nil {
				t.Fatalf("parseAgentRunnerIdentityFlag(%q) must succeed, got %v", testCase.raw, err)
			}
			if !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("parseAgentRunnerIdentityFlag(%q) = %+v, want %+v", testCase.raw, got, testCase.want)
			}
		})
	}
}

// TestParseAgentRunnerIdentityFlagInvalid pins the closed-set refusals: the
// empty value, current, appcontainer, an unknown kind, a dedicated identity
// without an account and a restricted identity with an account all fail closed.
func TestParseAgentRunnerIdentityFlagInvalid(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{name: "empty", raw: ""},
		{name: "current", raw: "current"},
		{name: "appcontainer", raw: "appcontainer"},
		{name: "dedicated without colon", raw: "dedicated"},
		{name: "dedicated empty account", raw: "dedicated:"},
		{name: "dedicated whitespace account", raw: "dedicated: "},
		{name: "dedicated domain qualified", raw: `dedicated:DOM\acct`},
		{name: "dedicated UPN", raw: "dedicated:acct@domain"},
		{name: "restricted with account", raw: "restricted:acct"},
		{name: "restricted with colon", raw: "restricted:"},
		{name: "unknown kind", raw: "foo:bar"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := parseAgentRunnerIdentityFlag(testCase.raw)
			if err == nil {
				t.Fatalf("parseAgentRunnerIdentityFlag(%q) must be refused, got %+v", testCase.raw, got)
			}
			if !reflect.DeepEqual(got, guard.ProcessIdentitySpec{}) {
				t.Fatalf("a refused value must leave the zero-value spec, got %+v", got)
			}
			if !strings.Contains(err.Error(), "--agent-identity") {
				t.Fatalf("the refusal must name the flag, got %v", err)
			}
		})
	}
}

// TestCLIAgentIdentityFlagInvalidIsUsageErrorWithZeroSideEffect pins the CLI
// layer refusal: an invalid value is a usage error and creates no run state.
func TestCLIAgentIdentityFlagInvalidIsUsageErrorWithZeroSideEffect(t *testing.T) {
	values := []string{
		"",
		"current",
		"appcontainer",
		"dedicated",
		"dedicated:",
		`dedicated:DOM\acct`,
		"dedicated:acct@domain",
		"restricted:acct",
		"restricted:",
		"foo:bar",
	}
	for _, value := range values {
		t.Run(value, func(t *testing.T) {
			root := t.TempDir()
			cli := newTestCLI(root)
			chainPath := p51WriteChainConfig(t, p51SingleTaskChain()...)
			runDir := filepath.Join(root, "tmp", "prfrail-runs", "agent-identity-invalid")
			code, stdout, stderr := runCLI(t, cli,
				"run",
				"--chain", chainPath,
				"--run-id", "run-agent-identity-invalid",
				"--run-dir", runDir,
				"--agent-identity", value,
			)
			if code != exitUsage {
				t.Fatalf("an invalid --agent-identity %q must be a usage error, code=%d stdout=%s stderr=%s", value, code, stdout, stderr)
			}
			if !strings.Contains(stderr, "--agent-identity") {
				t.Fatalf("the refusal must name the flag, stderr=%q", stderr)
			}
			if _, err := os.Stat(runDir); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("a refused selection must create no run state, stat error = %v", err)
			}
		})
	}
}

// TestCLIAgentIdentityAbsentKeepsNoopBehavior pins the byte-identical default:
// without the flag a noop chain still runs, and the flag has a consumer only
// when the run enters the AgentRunner assembly.
func TestCLIAgentIdentityAbsentKeepsNoopBehavior(t *testing.T) {
	root := t.TempDir()
	cli := newTestCLI(root)
	chainPath := agentIdentityNoopChainConfig(t)
	runDir := filepath.Join(root, "tmp", "prfrail-runs", "agent-identity-noop-absent")

	code, stdout, stderr := runCLI(t, cli,
		"run",
		"--chain", chainPath,
		"--run-id", "run-agent-identity-noop-absent",
		"--run-dir", runDir,
	)
	if code != exitSuccess {
		t.Fatalf("a noop run without --agent-identity must keep its behaviour, code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}

	rejectedRunDir := filepath.Join(root, "tmp", "prfrail-runs", "agent-identity-noop-rejected")
	code, stdout, stderr = runCLI(t, cli,
		"run",
		"--chain", chainPath,
		"--run-id", "run-agent-identity-noop-rejected",
		"--run-dir", rejectedRunDir,
		"--agent-identity", "restricted",
	)
	if code != exitUsage {
		t.Fatalf("a selection without an AgentRunner consumer must be a usage error, code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "requires at least one executable step") {
		t.Fatalf("the refusal must name the missing consumer, stderr=%q", stderr)
	}
	if _, err := os.Stat(rejectedRunDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a refused selection must create no run state, stat error = %v", err)
	}
}

// TestCLIAgentIdentitySupervisedMutualExclusion pins that a non-current
// selection counts as a provided AgentRunner input.
func TestCLIAgentIdentitySupervisedMutualExclusion(t *testing.T) {
	root := t.TempDir()
	cli := newTestCLI(root)
	chainPath := writeSupervisedChainConfig(t)

	code, stdout, stderr := runCLI(t, cli,
		"run",
		"--chain", chainPath,
		"--run-id", "run-agent-identity-supervised",
		"--agent-identity", "dedicated:pfrail-agent",
	)
	if code == exitSuccess {
		t.Fatalf("a supervised definition with --agent-identity must be refused, stdout=%s", stdout)
	}
	if !strings.Contains(stderr, "mutually exclusive with AgentRunner input flags") {
		t.Fatalf("the refusal must be the mutual exclusion, stderr=%q", stderr)
	}
}

// TestAgentRunnerRunInputsIdentityCountsAsProvided pins the hazard half of the
// mutual exclusion and that the zero value stays "not provided".
func TestAgentRunnerRunInputsIdentityCountsAsProvided(t *testing.T) {
	if (agentRunnerRunInputs{}).anyProvided() {
		t.Fatal("an empty declaration must not count as provided")
	}
	restricted := agentRunnerRunInputs{agentIdentity: guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}}
	if !restricted.anyProvided() {
		t.Fatal("a restricted identity must count as a provided AgentRunner input")
	}
	dedicated := agentRunnerRunInputs{agentIdentity: guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: "pfrail-agent"}}
	if !dedicated.anyProvided() {
		t.Fatal("a dedicated identity must count as a provided AgentRunner input")
	}
}

// runUsageBaseline is the byte-for-byte run usage line before the
// --agent-identity flag was added. The flag's own help description is the only
// help text addition; the usage constant and every usage-error payload must
// stay byte-identical.
const runUsageBaseline = "usage: prfrail run [--chain <path>] [--run-id <id>] [--run-dir <path>] [--json] [--progress] (--request-record <path> | --request-records <path>)... --capability-record <path> --enforcement-record <path> --availability-record <path> --agent-cli <path> --agent-version <version> [--agent-run-args <token>]... [--agent-env-allow <name>]... --probe-permit <path> [--authorization-ledger <path>] [--cost-ledger <path>]"

// TestRunUsageUnchangedByAgentIdentityFlag pins the usage constant byte-for-byte:
// any change to the usage text fails this test.
func TestRunUsageUnchangedByAgentIdentityFlag(t *testing.T) {
	if runUsage != runUsageBaseline {
		t.Fatalf("runUsage changed:\n got: %q\nwant: %q", runUsage, runUsageBaseline)
	}
	if strings.Contains(runUsage, "--agent-identity") {
		t.Fatalf("runUsage must not document --agent-identity: %s", runUsage)
	}
}

// TestRunUsageErrorJSONUnchangedByAgentIdentityFlag pins the reported path: a
// default (no flag) usage error with --json carries the original usage text
// byte-for-byte in the JSON usage field.
func TestRunUsageErrorJSONUnchangedByAgentIdentityFlag(t *testing.T) {
	cli := newTestCLI(t.TempDir())
	code, stdout, stderr := runCLI(t, cli, "run", "--json", "unexpected")
	if code != exitUsage {
		t.Fatalf("a positional argument must be a usage error, code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	var response struct {
		OK       bool   `json:"ok"`
		ExitCode int    `json:"exitCode"`
		Usage    string `json:"usage"`
	}
	if err := json.Unmarshal([]byte(stdout), &response); err != nil {
		t.Fatalf("failed to decode usage response %q: %v", stdout, err)
	}
	if response.OK || response.ExitCode != exitUsage {
		t.Fatalf("the usage response must fail closed, got ok=%t exitCode=%d", response.OK, response.ExitCode)
	}
	if response.Usage != runUsageBaseline {
		t.Fatalf("JSON usage field changed:\n got: %q\nwant: %q", response.Usage, runUsageBaseline)
	}
}

// TestCLIAgentIdentityReachesAgentRunnerAssembly pins the wiring from the flag
// through agentRunnerRunInputs into AgentRunnerCLIOptions.Identity: a valid
// selection on a complete declaration reaches the assembly's C1 gate and is
// refused there (fail-closed on the default build), leaving no run state.
func TestCLIAgentIdentityReachesAgentRunnerAssembly(t *testing.T) {
	runRoot := t.TempDir()
	recordsDir := t.TempDir()
	cli := newTestCLI(t.TempDir())
	chainPath := p51WriteChainConfig(t, p51SingleTaskChain()...)
	records := p83Fix6WriteAgentRunnerRecords(t, recordsDir, p51RunID)
	amount := int64(1000)
	writeCostLedgerFixture(t, runRoot, tickets.CostPricingDocumented, &amount)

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
	if _, err := os.Stat(runEventLogPath(runRoot)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a refused selection must create no event log, stat error = %v", err)
	}
}

// agentIdentityNoopChainConfig writes a valid chain whose single step is noop,
// so the run never enters the AgentRunner assembly.
func agentIdentityNoopChainConfig(t *testing.T) string {
	t.Helper()
	cfg := DefaultChainConfig("agent-identity-noop")
	cfg.Tasks = []TaskConfig{{
		ID:     "task-agent-identity",
		Review: "manual",
		Steps:  []StepConfig{{ID: "step-agent-identity", Kind: "noop", Reason: "agent-identity test"}},
	}}
	if err := ValidateChainConfig(cfg); err != nil {
		t.Fatalf("the noop fixture chain must validate: %v", err)
	}
	content, err := EncodeChainConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), DefaultChainConfigName)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
