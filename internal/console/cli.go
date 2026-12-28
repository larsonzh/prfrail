package console

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/larsonzh/prfrail/internal/adapters"
	"github.com/larsonzh/prfrail/internal/chain"
	"github.com/larsonzh/prfrail/internal/evidence"
	"github.com/larsonzh/prfrail/internal/gates"
	"github.com/larsonzh/prfrail/internal/guard"
	"github.com/larsonzh/prfrail/internal/tickets"
)

const (
	exitSuccess = 0
	exitFailure = 1
	exitUsage   = 2
)

type CLI struct {
	version           string
	now               func() time.Time
	getwd             func() (string, error)
	stdin             io.Reader
	stopRun           func(context.Context, string, string) ([]string, error)
	appendInteraction func(string, chain.OperatorInteractionRecord) error
	secretManager     adapters.AISecretManager
	readSecret        func() ([]byte, error)
	// checkAIAvailability receives the admitted receiver - the executable path plus
	// the digest the approval carried - so no implementation has to re-derive the
	// approved identity from the path (T3, P83 fix round 6).
	checkAIAvailability func(context.Context, adapters.AIProviderProfile, string, int, aiProbeReceiver, string) (adapters.AIAvailabilityRecord, error)
	// visibleSender is the visible channel of the supervised-black-box assembly.
	// It defaults to the fail-closed placeholder until the real SessionBridge
	// visible wiring lands (T027-B).
	visibleSender adapters.VisibleClient
	// observeAgentRunnerOptions is an optional test-only observation seam; nil in
	// production. Tests use it to inspect the AgentRunner assembly options the CLI
	// constructs without driving the full assembly.
	observeAgentRunnerOptions func(AgentRunnerAssemblyOptions)
}

type commandResponse struct {
	Command  string `json:"command"`
	OK       bool   `json:"ok"`
	ExitCode int    `json:"exitCode"`
	Message  string `json:"message,omitempty"`
	Error    string `json:"error,omitempty"`
	// ErrorClass is the structured, closed-set classification of a refusal (P85
	// F15). It is a CONSOLE-LOCAL output shape: it is not a wire record, no schema
	// covers it, and a caller that does not know it simply ignores the omitted
	// field. Text mode renders the same class as a prefix instead.
	ErrorClass string `json:"errorClass,omitempty"`
	Usage      string `json:"usage,omitempty"`
	Data       any    `json:"data,omitempty"`
}

func NewCLI(version string) CLI {
	cli := CLI{
		version:       version,
		now:           time.Now,
		getwd:         os.Getwd,
		stdin:         os.Stdin,
		secretManager: adapters.NewPlatformAISecretManager(),
		readSecret:    readTerminalSecret,
		visibleSender: unavailableVisibleClient{},
	}
	cli.stopRun = newDefaultStopRun(cli.getwd)
	cli.appendInteraction = appendOperatorInteractionRecord
	cli.checkAIAvailability = cli.defaultAICheck
	return cli
}

func (cli CLI) Execute(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		writeMainUsage(stderr)
		return exitUsage
	}
	switch args[0] {
	case "help", "--help", "-h":
		writeMainUsage(stdout)
		return exitSuccess
	case "version":
		return cli.executeVersion(args[1:], stdout, stderr)
	case "init":
		return cli.executeInit(args[1:], stdout, stderr)
	case "validate":
		return cli.executeValidate(args[1:], stdout, stderr)
	case "preview":
		return cli.executePreview(args[1:], stdout, stderr)
	case "approvals":
		return cli.executeApprovals(ctx, args[1:], stdout, stderr)
	case "interactions":
		return cli.executeInteractions(args[1:], stdout, stderr)
	case "cost":
		return cli.executeCost(args[1:], stdout, stderr)
	case "secret":
		return cli.executeSecret(ctx, args[1:], stdout, stderr)
	case "ai":
		return cli.executeAI(ctx, args[1:], stdout, stderr)
	case "run":
		return cli.executeRun(ctx, args[1:], stdout, stderr)
	case "supervised":
		return cli.executeSupervised(ctx, args[1:], stdout, stderr)
	case "report":
		return cli.executeReport(ctx, args[1:], stdout, stderr)
	case "config":
		if len(args) < 2 || args[1] != "explain" {
			usage := "usage: prfrail config explain [--chain <path>] [--json]"
			fmt.Fprintln(stderr, usage)
			return exitUsage
		}
		return cli.executeConfigExplain(args[2:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command: %s\n", args[0])
		writeMainUsage(stderr)
		return exitUsage
	}
}

func (cli CLI) executeVersion(args []string, stdout, stderr io.Writer) int {
	set, parseErr := newFlagSet("version")
	jsonOutput := set.Bool("json", false, "output as JSON")
	if err := set.Parse(args); err != nil {
		return writeUsageError(stdout, stderr, "version", *jsonOutput, parseErr.String(), "usage: prfrail version [--json]")
	}
	if len(set.Args()) != 0 {
		return writeUsageError(stdout, stderr, "version", *jsonOutput, "version does not accept positional arguments", "usage: prfrail version [--json]")
	}
	if *jsonOutput {
		return writeJSONResponse(stdout, commandResponse{Command: "version", OK: true, ExitCode: exitSuccess, Data: map[string]string{"version": cli.version}})
	}
	fmt.Fprintf(stdout, "prfrail %s\n", cli.version)
	return exitSuccess
}

func (cli CLI) executeInit(args []string, stdout, stderr io.Writer) int {
	set, parseErr := newFlagSet("init")
	workspacePath := set.String("workspace", ".", "workspace root")
	chainPath := set.String("chain", "", "path to chain config file")
	force := set.Bool("force", false, "overwrite output config file")
	jsonOutput := set.Bool("json", false, "output as JSON")
	if err := set.Parse(args); err != nil {
		return writeUsageError(stdout, stderr, "init", *jsonOutput, parseErr.String(), "usage: prfrail init [--workspace <path>] [--chain <path>] [--force] [--json]")
	}
	if len(set.Args()) != 0 {
		return writeUsageError(stdout, stderr, "init", *jsonOutput, "init does not accept positional arguments", "usage: prfrail init [--workspace <path>] [--chain <path>] [--force] [--json]")
	}

	cwd, err := cli.getwd()
	if err != nil {
		return writeCommandError(stdout, stderr, "init", *jsonOutput, err)
	}
	workspaceAbs, err := resolvePathFromCWD(cwd, *workspacePath)
	if err != nil {
		return writeCommandError(stdout, stderr, "init", *jsonOutput, err)
	}
	info, err := os.Stat(workspaceAbs)
	if err != nil {
		return writeCommandError(stdout, stderr, "init", *jsonOutput, err)
	}
	if !info.IsDir() {
		return writeCommandError(stdout, stderr, "init", *jsonOutput, fmt.Errorf("workspace path %q is not a directory", workspaceAbs))
	}

	outputPath := *chainPath
	if outputPath == "" {
		outputPath = filepath.Join(workspaceAbs, DefaultChainConfigName)
	}
	outputPath, err = resolvePathFromCWD(cwd, outputPath)
	if err != nil {
		return writeCommandError(stdout, stderr, "init", *jsonOutput, err)
	}

	chainID := NormalizeChainID(filepath.Base(workspaceAbs))
	cfg := DefaultChainConfig(chainID)
	content, err := EncodeChainConfig(cfg)
	if err != nil {
		return writeCommandError(stdout, stderr, "init", *jsonOutput, err)
	}
	if err := writeFile(outputPath, content, *force); err != nil {
		return writeCommandError(stdout, stderr, "init", *jsonOutput, err)
	}

	data := map[string]any{"chainPath": outputPath, "chainId": cfg.Chain.ID, "profile": cfg.Chain.Profile}
	if *jsonOutput {
		return writeJSONResponse(stdout, commandResponse{Command: "init", OK: true, ExitCode: exitSuccess, Message: "template chain config created", Data: data})
	}
	fmt.Fprintf(stdout, "init: wrote %s\n", outputPath)
	fmt.Fprintf(stdout, "chain: %s profile=%s\n", cfg.Chain.ID, cfg.Chain.Profile)
	return exitSuccess
}

func (cli CLI) executeValidate(args []string, stdout, stderr io.Writer) int {
	set, parseErr := newFlagSet("validate")
	chainPath := set.String("chain", "", "path to chain config file")
	jsonOutput := set.Bool("json", false, "output as JSON")
	if err := set.Parse(args); err != nil {
		return writeUsageError(stdout, stderr, "validate", *jsonOutput, parseErr.String(), "usage: prfrail validate [--chain <path>] [--json]")
	}
	if len(set.Args()) != 0 {
		return writeUsageError(stdout, stderr, "validate", *jsonOutput, "validate does not accept positional arguments", "usage: prfrail validate [--chain <path>] [--json]")
	}

	cwd, err := cli.getwd()
	if err != nil {
		return writeCommandError(stdout, stderr, "validate", *jsonOutput, err)
	}
	resolvedPath, err := ResolveChainConfigPath(*chainPath, cwd)
	if err != nil {
		return writeCommandError(stdout, stderr, "validate", *jsonOutput, err)
	}
	cfg, _, err := LoadChainConfig(resolvedPath)
	if err != nil {
		return writeCommandError(stdout, stderr, "validate", *jsonOutput, err)
	}
	summary := ValidateSummary(resolvedPath, cfg)
	if *jsonOutput {
		return writeJSONResponse(stdout, commandResponse{Command: "validate", OK: true, ExitCode: exitSuccess, Message: "configuration is valid", Data: summary})
	}
	fmt.Fprintln(stdout, "validate: ok")
	fmt.Fprintf(stdout, "config: %s\n", summary.ConfigPath)
	fmt.Fprintf(stdout, "chain: %s tasks=%d steps=%d\n", summary.ChainID, summary.TaskCount, summary.StepCount)
	fmt.Fprintf(stdout, "runnableInCli: %t\n", summary.RunnableInCLI)
	for _, warning := range summary.Warnings {
		fmt.Fprintf(stdout, "warning: %s\n", warning)
	}
	return exitSuccess
}

func (cli CLI) executeConfigExplain(args []string, stdout, stderr io.Writer) int {
	set, parseErr := newFlagSet("config explain")
	chainPath := set.String("chain", "", "path to chain config file")
	jsonOutput := set.Bool("json", false, "output as JSON")
	if err := set.Parse(args); err != nil {
		return writeUsageError(stdout, stderr, "config explain", *jsonOutput, parseErr.String(), "usage: prfrail config explain [--chain <path>] [--json]")
	}
	if len(set.Args()) != 0 {
		return writeUsageError(stdout, stderr, "config explain", *jsonOutput, "config explain does not accept positional arguments", "usage: prfrail config explain [--chain <path>] [--json]")
	}

	cwd, err := cli.getwd()
	if err != nil {
		return writeCommandError(stdout, stderr, "config explain", *jsonOutput, err)
	}
	resolvedPath, err := ResolveChainConfigPath(*chainPath, cwd)
	if err != nil {
		return writeCommandError(stdout, stderr, "config explain", *jsonOutput, err)
	}
	cfg, rawConfig, err := LoadChainConfig(resolvedPath)
	if err != nil {
		return writeCommandError(stdout, stderr, "config explain", *jsonOutput, err)
	}
	report := BuildConfigExplain(resolvedPath, cfg, rawConfig)
	if *jsonOutput {
		return writeJSONResponse(stdout, commandResponse{Command: "config explain", OK: true, ExitCode: exitSuccess, Data: report})
	}
	fmt.Fprintf(stdout, "config: %s\n", report.ConfigPath)
	fmt.Fprintf(stdout, "chain: %s profile=%s\n", report.ChainID, report.Profile)
	fmt.Fprintf(stdout, "documentationPolicy: %s\n", report.DocumentationPolicy)
	fmt.Fprintf(stdout, "runnableInCli: %t\n", report.RunnableInCLI)
	for _, profile := range report.AIProfiles {
		fmt.Fprintf(stdout, "aiProfile: %s hash=%s\n", profile.ProfileID, profile.ProfileConfigHash)
	}
	for _, binding := range report.AIChannels {
		fmt.Fprintf(stdout, "aiChannel: %s profile=%s hash=%s\n", binding.Channel, binding.ProfileID, binding.ProfileConfigHash)
	}
	for _, policy := range report.TaskPolicies {
		source := policy.SourceKind
		if policy.SourcePointer != nil {
			source = source + " " + *policy.SourcePointer
		}
		fmt.Fprintf(stdout, "taskPolicy: %s=%s (%s)\n", policy.TaskID, policy.Policy, source)
	}
	return exitSuccess
}

func (cli CLI) executeRun(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	set, parseErr := newFlagSetRedactingValues("run")
	chainPath := set.String("chain", "", "path to chain config file")
	runDir := set.String("run-dir", "", "run directory")
	runID := set.String("run-id", "", "run identifier")
	jsonOutput := set.Bool("json", false, "output as JSON")
	progressOutput := set.Bool("progress", false, "stream per-task and per-step progress to stderr")
	requestRecord := set.String("request-record", "", "path to a declared AgentRunner request record (enables the AgentRunner assembly)")
	requestRecordPaths := make([]string, 0)
	set.Func("request-records", "path to a declared AgentRunner request record (repeatable; one per task/step)", func(value string) error {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("request record path is empty")
		}
		requestRecordPaths = append(requestRecordPaths, value)
		return nil
	})
	capabilityRecord := set.String("capability-record", "", "path to a declared AgentRunner capability record")
	enforcementRecord := set.String("enforcement-record", "", "path to a declared AgentRunner enforcement record")
	availabilityRecord := set.String("availability-record", "", "path to a declared AI availability record")
	authorizationLedger := set.String("authorization-ledger", "", "path to an authorization ledger")
	costLedger := set.String("cost-ledger", "", "path to a cost ledger")
	agentCLIPath := set.String("agent-cli", "", "path to the pinned agent CLI executable")
	agentVersion := set.String("agent-version", "", "pinned agent CLI version")
	// --agent-run-args is the argv the pinned CLI is launched with, one token per
	// occurrence. It is repeatable because an argv is a token sequence; a
	// comma-separated value would make a token that legitimately contains a comma
	// impossible to express. The prompt is part of that argv (-p/--prompt), which
	// is why the run command validates its presence below.
	agentRunArgs := make([]string, 0)
	set.Func("agent-run-args", "one token of the pinned agent CLI run argv (repeatable; must carry -p or --prompt)", func(value string) error {
		token := strings.TrimSpace(value)
		if token == "" {
			parseErr.withhold(value)
			return fmt.Errorf("agent run argument is empty")
		}
		if len(token) > adapters.AgentRunnerRunArgsMaxTokenBytes {
			parseErr.withhold(value)
			return fmt.Errorf("agent run argument exceeds %d bytes", adapters.AgentRunnerRunArgsMaxTokenBytes)
		}
		for _, char := range token {
			if unicode.IsControl(char) {
				parseErr.withhold(value)
				return fmt.Errorf("agent run argument contains a control character")
			}
		}
		agentRunArgs = append(agentRunArgs, token)
		return nil
	})
	// --agent-env-allow narrows the environment the pinned CLI inherits to the
	// declared names. Without it the child inherits the whole environment.
	agentEnvAllow := make([]string, 0)
	set.Func("agent-env-allow", "one environment variable name the pinned agent CLI may inherit (repeatable)", func(value string) error {
		name := strings.TrimSpace(value)
		if name == "" {
			parseErr.withhold(value)
			return fmt.Errorf("agent environment name is empty")
		}
		agentEnvAllow = append(agentEnvAllow, name)
		return nil
	})
	// --agent-identity is the explicit opt-in identity selection of the
	// assembled agent CLI. The closed set is exactly two kinds: restricted and
	// dedicated:<account>. Absent keeps the zero value (the operator's current
	// identity), so every pre-existing invocation stays byte-identical.
	agentIdentityFlag := set.String("agent-identity", "", "OS identity the assembled agent CLI runs under (closed set: restricted | dedicated:<account>; default current)")
	probePermit := set.String("probe-permit", "", "path to the one-shot probe permit marker (required for the AgentRunner and supervised assembly routes)")
	if err := set.Parse(args); err != nil {
		return writeUsageError(stdout, stderr, "run", *jsonOutput, parseErr.String(), runUsage)
	}
	if len(set.Args()) != 0 {
		return writeUsageError(stdout, stderr, "run", *jsonOutput, "run does not accept positional arguments", runUsage)
	}
	// The identity flag is parsed and validated here, before any file read and
	// before any side effect. The flag package leaves the empty string
	// indistinguishable from an absent flag, so Visit separates the two: absent
	// keeps the zero value (current identity), while an explicit empty value is
	// refused by the parser. An invalid value is a usage error and creates no
	// run state.
	agentIdentity := guard.ProcessIdentitySpec{}
	identityProvided := false
	set.Visit(func(changed *flag.Flag) {
		if changed.Name == "agent-identity" {
			identityProvided = true
		}
	})
	if identityProvided {
		parsed, identityErr := parseAgentRunnerIdentityFlag(*agentIdentityFlag)
		if identityErr != nil {
			return writeUsageError(stdout, stderr, "run", *jsonOutput, identityErr.Error(), runUsage)
		}
		agentIdentity = parsed
	}
	// The run argv is judged here, at the CLI layer, through the same shared
	// entry the assembly uses (adapters.ValidateAgentRunnerRunArgs): one rule
	// means the command line and a programmatic assembly cannot disagree about
	// what a usable argv is. Only the phrasing is CLI-flavoured.
	if len(agentRunArgs) > 0 {
		if err := adapters.ValidateAgentRunnerRunArgs(agentRunArgs); err != nil {
			return writeUsageError(stdout, stderr, "run", *jsonOutput, agentRunnerCLIRunArgsError(err), runUsage)
		}
	}
	// The sandbox trigger is resolved once, before any file read, and injected
	// into the two dispatch routes. An invalid value is a usage error with zero
	// side effect (CONTRACTS.md 7.2 (e)).
	sandboxEnforced, sandboxErr := sandboxEnforcementFromEnv()
	if sandboxErr != nil {
		return writeUsageError(stdout, stderr, "run", *jsonOutput, sandboxErr.Error(), runUsage)
	}

	cwd, err := cli.getwd()
	if err != nil {
		return writeCommandError(stdout, stderr, "run", *jsonOutput, err)
	}
	resolvedPath, err := ResolveChainConfigPath(*chainPath, cwd)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", *jsonOutput, err)
	}
	cfg, _, err := LoadChainConfig(resolvedPath)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", *jsonOutput, err)
	}
	executable := FindExecutableSteps(cfg)
	supervised := FindSupervisedSteps(cfg)
	inputs := agentRunnerRunInputs{
		requestRecord:       *requestRecord,
		requestRecords:      requestRecordPaths,
		capabilityRecord:    *capabilityRecord,
		enforcementRecord:   *enforcementRecord,
		availabilityRecord:  *availabilityRecord,
		authorizationLedger: *authorizationLedger,
		costLedger:          *costLedger,
		agentCLI:            *agentCLIPath,
		agentVersion:        *agentVersion,
		agentRunArgs:        agentRunArgs,
		agentEnvAllow:       agentEnvAllow,
		agentIdentity:       agentIdentity,
	}
	if strings.TrimSpace(inputs.requestRecord) != "" && len(inputs.requestRecords) > 0 {
		return writeUsageError(stdout, stderr, "run", *jsonOutput, "--request-record and --request-records are mutually exclusive", runUsage)
	}
	// A chain without executable steps never enters the AgentRunner assembly, so
	// a per-task registry declared against it has no consumer. Refuse instead of
	// running the noop path and silently dropping the declaration.
	if len(inputs.requestRecords) > 0 && len(executable) == 0 && len(supervised) == 0 {
		return writeCommandError(stdout, stderr, "run", *jsonOutput, fmt.Errorf("request records require at least one executable step in the chain definition"))
	}
	// The identity selection has a consumer only when the run enters the
	// AgentRunner assembly. A chain without executable or supervised steps runs
	// the noop path, which never creates a process under the selected identity,
	// so a supplied --agent-identity is refused instead of silently ignored.
	if !agentRunnerIdentitySpecIsCurrent(inputs.agentIdentity) && len(executable) == 0 && len(supervised) == 0 {
		return writeUsageError(stdout, stderr, "run", *jsonOutput, "--agent-identity requires at least one executable step in the chain definition (the AgentRunner assembly)", runUsage)
	}
	// P1: a supervised definition can never be entered by supplying AgentRunner
	// input flags, and it never falls back to the AgentRunner assembly.
	if len(supervised) > 0 && inputs.anyProvided() {
		err := fmt.Errorf("supervised-black-box definitions are mutually exclusive with AgentRunner input flags")
		return writeCommandError(stdout, stderr, "run", *jsonOutput, err)
	}
	if len(executable) > 0 && !inputs.complete() && len(supervised) == 0 {
		first := executable[0]
		err := fmt.Errorf("local runtime only supports noop steps; first executable step is %s/%s (%s)", first.TaskID, first.StepID, first.Kind)
		return writeCommandError(stdout, stderr, "run", *jsonOutput, err)
	}

	if *runID == "" {
		*runID = defaultRunID(cli.now())
	}
	if !evidence.ValidID(*runID) {
		return writeCommandError(stdout, stderr, "run", *jsonOutput, fmt.Errorf("run-id %q is invalid", *runID))
	}

	resolvedRunDir := *runDir
	if resolvedRunDir == "" {
		resolvedRunDir = filepath.Join(filepath.Dir(resolvedPath), "tmp", "prfrail-runs", *runID)
	}
	resolvedRunDir, err = resolvePathFromCWD(cwd, resolvedRunDir)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", *jsonOutput, err)
	}
	eventLogPath := runEventLogPath(resolvedRunDir)
	if _, err := os.Stat(eventLogPath); err == nil {
		return writeCommandError(stdout, stderr, "run", *jsonOutput, fmt.Errorf("event log already exists at %q", eventLogPath))
	} else if !errors.Is(err, os.ErrNotExist) {
		return writeCommandError(stdout, stderr, "run", *jsonOutput, err)
	}

	definition, err := cfg.ToDefinition()
	if err != nil {
		return writeCommandError(stdout, stderr, "run", *jsonOutput, err)
	}
	// The probe permit gate is a CLI-side presence check only. It resolves and
	// loads the marker so a bad path or an unreadable marker fails here, but it
	// never consumes the quota: consumption belongs to gates.ProbePermit.Require
	// at the assembly entry. A permit that passes this check can still be spent,
	// and the assembly entry is where that is decided.
	var gatePermit *gates.ProbePermit
	if len(supervised) > 0 || len(executable) > 0 {
		if strings.TrimSpace(*probePermit) == "" {
			err := fmt.Errorf("--probe-permit is required when the chain routes to the AgentRunner or supervised assembly")
			return writeCommandError(stdout, stderr, "run", *jsonOutput, err)
		}
		permitPath, err := resolvePathFromCWD(cwd, *probePermit)
		if err != nil {
			return writeCommandError(stdout, stderr, "run", *jsonOutput, err)
		}
		permit, err := gates.LoadProbePermit(permitPath)
		if err != nil {
			return writeCommandError(stdout, stderr, "run", *jsonOutput, err)
		}
		if _, err := gates.EvaluateT027BReadiness(gates.GoalProbe, gates.ReadinessInput{Permit: permit}); err != nil {
			return writeCommandError(stdout, stderr, "run", *jsonOutput, err)
		}
		gatePermit = permit
	}
	// The progress writer is resolved once, before routing, so all three routes
	// receive the same nil-or-stderr decision. A nil writer keeps every existing
	// output byte-identical: no route writes progress when the flag is absent.
	var progressWriter io.Writer
	if *progressOutput {
		progressWriter = stderr
	}
	if len(supervised) > 0 {
		return cli.executeSupervisedRun(ctx, *runID, resolvedRunDir, definition, gatePermit, sandboxEnforced, *jsonOutput, stdout, stderr, progressWriter)
	}
	if len(executable) > 0 {
		// T2 (finding F3): the assembly freezes the policy the operator previewed,
		// so the run command hands over the same snapshot BuildPreviewReport hashes
		// (previewPolicySnapshot of the same ChainConfig). No other derivation is
		// allowed here: grant.PolicyHash is PlanPreview.PolicyHash.
		policySnapshot := previewPolicySnapshot(cfg)
		return cli.executeAgentRunnerRun(ctx, *runID, resolvedRunDir, definition, policySnapshot, inputs, gatePermit, sandboxEnforced, *jsonOutput, stdout, stderr, progressWriter)
	}
	summary, err := ExecuteNoopRun(ctx, *runID, resolvedRunDir, definition, filepath.Dir(resolvedPath), cli.now, progressWriter)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", *jsonOutput, err)
	}
	return writeRunSummary(stdout, *jsonOutput, resolvedRunDir, summary)
}

const runUsage = "usage: prfrail run [--chain <path>] [--run-id <id>] [--run-dir <path>] [--json] [--progress] (--request-record <path> | --request-records <path>)... --capability-record <path> --enforcement-record <path> --availability-record <path> --agent-cli <path> --agent-version <version> [--agent-run-args <token>]... [--agent-env-allow <name>]... --probe-permit <path> [--authorization-ledger <path>] [--cost-ledger <path>]"

// parseAgentRunnerIdentityFlag parses the closed-set --agent-identity value into
// a guard.ProcessIdentitySpec. The closed set is exactly two kinds (CONTRACTS.md
// C1): "restricted" carries no account, and "dedicated:<account>" names a
// non-empty local account short name without a domain separator or UPN suffix.
// The empty value, the current kind, the appcontainer kind and every unknown
// kind are refused, so an explicit selection can never silently mean current.
// The parser is pure: it reads no file and has no side effect.
func parseAgentRunnerIdentityFlag(raw string) (guard.ProcessIdentitySpec, error) {
	kind, account, hasAccount := strings.Cut(raw, ":")
	switch guard.IdentityKind(kind) {
	case guard.IdentityRestricted:
		if hasAccount {
			return guard.ProcessIdentitySpec{}, fmt.Errorf("--agent-identity restricted must not carry an account")
		}
		return guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}, nil
	case guard.IdentityDedicated:
		if !hasAccount {
			return guard.ProcessIdentitySpec{}, fmt.Errorf("--agent-identity dedicated requires an account: dedicated:<account>")
		}
		if strings.TrimSpace(account) == "" {
			return guard.ProcessIdentitySpec{}, fmt.Errorf("--agent-identity dedicated requires a non-empty local account short name")
		}
		if strings.ContainsAny(account, "\\@") {
			return guard.ProcessIdentitySpec{}, fmt.Errorf("--agent-identity dedicated account must be a local account short name (no domain separator or UPN suffix)")
		}
		return guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: account}, nil
	default:
		return guard.ProcessIdentitySpec{}, fmt.Errorf("--agent-identity must be restricted or dedicated:<account>")
	}
}

// agentRunnerCLIRunArgsError keeps the CLI usage phrasing for the prompt rule
// while the rule itself lives in the shared adapters entry. The sentinels are the
// only thing read here; the rule is never re-implemented.
func agentRunnerCLIRunArgsError(err error) string {
	switch {
	case errors.Is(err, adapters.ErrAgentRunnerRunArgsPromptMissing):
		return "--agent-run-args must declare -p or --prompt with a prompt value"
	case errors.Is(err, adapters.ErrAgentRunnerRunArgsPromptValue):
		return fmt.Sprintf("--agent-run-args carries -p/--prompt without a prompt value (%v)", err)
	}
	return err.Error()
}

// agentRunnerRunInputs is the declared AgentRunner CLI surface. Before the
// run command routes to the AgentRunner assembly the request-record dimension
// must be supplied in exactly one of its two forms, the single-value
// requestRecord or the repeatable requestRecords, and the five remaining values
// that have no derived location must be present. A partially supplied set keeps
// the existing noop-only refusal instead of assembling from an incomplete
// declaration.
//
// The two ledger paths are deliberately absent from that requirement (T1/CLI,
// P83 fix round 6): they are derived from the durable run root, and requiring
// them made the derived default unreachable.
type agentRunnerRunInputs struct {
	requestRecord       string
	requestRecords      []string
	capabilityRecord    string
	enforcementRecord   string
	availabilityRecord  string
	authorizationLedger string
	costLedger          string
	agentCLI            string
	agentVersion        string
	// agentRunArgs is the argv the pinned CLI is launched with. It is part of the
	// declaration, not an assembly-time extra: an argv supplied by the caller is
	// the only way the production entry can hand the candidate its instruction.
	agentRunArgs []string
	// agentEnvAllow is the closed set of environment names the candidate may
	// inherit, frozen into the spawn template together with the evidence directory.
	agentEnvAllow []string
	// agentIdentity is the OS identity the assembled CLI runs under. The zero
	// value means the operator's current identity; a non-current value comes
	// only from an explicit --agent-identity selection and is judged by the C1
	// identity selection gate inside the assembly.
	agentIdentity guard.ProcessIdentitySpec
}

// complete reports whether the AgentRunner CLI surface is fully declared enough to
// route to the AgentRunner assembly: the request-record dimension in exactly one
// of its two forms plus the five record/CLI values that have no derived location.
//
// T1/CLI (P83 fix round 6): --authorization-ledger and --cost-ledger are NOT part
// of this gate any more. Both have a derived default under the durable run root
// (trustedLedgerPath), so requiring them made the derived branch unreachable and
// left "the ledger next to the run" as dead code. An explicit flag is still
// honoured only when it names exactly the derived file; a disagreement is refused
// downstream, not resolved by honouring the caller's path.
func (inputs agentRunnerRunInputs) complete() bool {
	if strings.TrimSpace(inputs.requestRecord) == "" && len(inputs.requestRecords) == 0 {
		return false
	}
	for _, value := range []string{
		inputs.capabilityRecord,
		inputs.enforcementRecord,
		inputs.availabilityRecord,
		inputs.agentCLI,
		inputs.agentVersion,
	} {
		if strings.TrimSpace(value) == "" {
			return false
		}
	}
	return true
}

// anyProvided reports whether at least one AgentRunner input flag was supplied.
// It is the hazard half of the supervised/AgentRunner mutual exclusion.
func (inputs agentRunnerRunInputs) anyProvided() bool {
	if len(inputs.requestRecords) > 0 || len(inputs.agentRunArgs) > 0 || len(inputs.agentEnvAllow) > 0 {
		return true
	}
	if !agentRunnerIdentitySpecIsCurrent(inputs.agentIdentity) {
		return true
	}
	for _, value := range []string{
		inputs.requestRecord,
		inputs.capabilityRecord,
		inputs.enforcementRecord,
		inputs.availabilityRecord,
		inputs.authorizationLedger,
		inputs.costLedger,
		inputs.agentCLI,
		inputs.agentVersion,
	} {
		if strings.TrimSpace(value) != "" {
			return true
		}
	}
	return false
}

// executeAgentRunnerRun decodes the declared record files and drives the
// production assembly. Decoding is CLI-side file IO; the assembly re-validates
// every record before the engine exists.
func (cli CLI) executeAgentRunnerRun(ctx context.Context, runID, runDir string, definition chain.Definition, policySnapshot previewPolicy, inputs agentRunnerRunInputs, probePermit *gates.ProbePermit, sandboxEnforced, jsonOutput bool, stdout, stderr io.Writer, progress io.Writer) int {
	// probePermit is only forwarded: the assembly entry evaluates and consumes it.
	cwd, err := cli.getwd()
	if err != nil {
		return writeCommandError(stdout, stderr, "run", jsonOutput, err)
	}
	readRecord := func(label, value string) ([]byte, error) {
		path, err := resolvePathFromCWD(cwd, value)
		if err != nil {
			return nil, err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", label, err)
		}
		return data, nil
	}
	var (
		requestRecord  adapters.AgentRunnerRequestRecord
		requestRecords map[string]adapters.AgentRunnerRequestRecord
	)
	if len(inputs.requestRecords) > 0 {
		// The repeatable form owns the whole registry: every planned task must be
		// declared here, and the single compatibility record stays zero so no task
		// can silently borrow it.
		requestRecords, err = readAgentRunnerRequestRecords(cwd, runID, definition, inputs.requestRecords)
		if err != nil {
			return writeCommandError(stdout, stderr, "run", jsonOutput, err)
		}
	} else {
		requestBytes, err := readRecord("request record", inputs.requestRecord)
		if err != nil {
			return writeCommandError(stdout, stderr, "run", jsonOutput, err)
		}
		requestRecord, err = adapters.DecodeAgentRunnerRequestRecord(requestBytes)
		if err != nil {
			return writeCommandError(stdout, stderr, "run", jsonOutput, err)
		}
	}
	capabilityBytes, err := readRecord("capability record", inputs.capabilityRecord)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", jsonOutput, err)
	}
	capabilityRecord, err := adapters.DecodeAgentRunnerCapabilityRecord(capabilityBytes)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", jsonOutput, err)
	}
	enforcementBytes, err := readRecord("enforcement record", inputs.enforcementRecord)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", jsonOutput, err)
	}
	enforcementRecord, err := adapters.DecodeAgentRunnerEnforcementRecord(enforcementBytes)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", jsonOutput, err)
	}
	availabilityBytes, err := readRecord("availability record", inputs.availabilityRecord)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", jsonOutput, err)
	}
	availabilityRecord, err := adapters.DecodeAIAvailabilityRecord(availabilityBytes)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", jsonOutput, err)
	}
	// T1 (finding F2): the approval source is the durable run root, not a
	// caller-selected file. The path is derived from the run directory, the flag may
	// only name that same file, and the assembly re-checks the derivation before it
	// builds the dispatch. An omitted flag now means "the ledger next to the run",
	// which is the same rule the probe applies to its chain configuration.
	selectedLedger := ""
	if strings.TrimSpace(inputs.authorizationLedger) != "" {
		selectedLedger, err = resolvePathFromCWD(cwd, inputs.authorizationLedger)
		if err != nil {
			return writeCommandError(stdout, stderr, "run", jsonOutput, err)
		}
	}
	ledgerPath, err := trustedLedgerPath(runDir, defaultApprovalsLedgerName, selectedLedger)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", jsonOutput, err)
	}
	authorizationLedger, err := loadAuthorizationLedger(ledgerPath)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", jsonOutput, err)
	}
	selectedCostLedger := ""
	if strings.TrimSpace(inputs.costLedger) != "" {
		selectedCostLedger, err = resolvePathFromCWD(cwd, inputs.costLedger)
		if err != nil {
			return writeCommandError(stdout, stderr, "run", jsonOutput, err)
		}
	}
	costLedgerPath, err := trustedLedgerPath(runDir, defaultCostLedgerName, selectedCostLedger)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", jsonOutput, err)
	}
	costLedgerRecord, err := tickets.ReadDurableCostLedgerAt(costLedgerPath)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", jsonOutput, err)
	}
	costLedger, err := tickets.LoadCostLedger(costLedgerRecord)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", jsonOutput, err)
	}
	// Bind the existing canonical ledger to the durable settlement protocol so
	// terminal settlement is persisted idempotently to <runDir>/cost-ledger.json.
	// A missing ledger fails closed before the assembly entry (no run-root marker).
	costLedgerSink, err := tickets.OpenDurableCostLedgerAt(ctx, costLedgerPath, costLedgerRecord)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", jsonOutput, err)
	}
	defer func() { _ = costLedgerSink.Close() }()
	agentCLIPath, err := resolvePathFromCWD(cwd, inputs.agentCLI)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", jsonOutput, err)
	}
	options := AgentRunnerAssemblyOptions{
		RunID:               runID,
		RunRoot:             runDir,
		Definition:          definition,
		PolicySnapshot:      &policySnapshot,
		ProbePermit:         probePermit,
		SandboxEnforced:     sandboxEnforced,
		RequestRecord:       requestRecord,
		RequestRecords:      requestRecords,
		CapabilityRecord:    capabilityRecord,
		EnforcementRecord:   &enforcementRecord,
		AvailabilityRecord:  availabilityRecord,
		AvailabilityPolicy:  AgentRunnerDefaultAvailabilityPolicy(availabilityRecord, cli.now()),
		AuthorizationLedger: authorizationLedger,
		CostLedger:          costLedger,
		CostLedgerSink:      costLedgerSink,
		// F2: the resolved ledger paths let the dispatch reread the authoritative
		// files after publishing R, so revocations and settlements persisted after
		// assembly are observed before any launch (CONTRACTS.md:212).
		AuthorizationLedgerPath: ledgerPath,
		CostLedgerPath:          costLedgerPath,
		AgentCLI: AgentRunnerCLIOptions{
			Executable:  agentCLIPath,
			Version:     inputs.agentVersion,
			VersionArgs: []string{agentRunnerDefaultVersionFlag},
			// RunArgs and EnvAllow are the launched candidate's argv and closed
			// environment. Env stays nil: inheriting the environment and filtering it
			// through EnvAllow is the existing semantics, and the frozen spawn template
			// is what makes the inherited key set provable.
			RunArgs:  append([]string(nil), inputs.agentRunArgs...),
			EnvAllow: append([]string(nil), inputs.agentEnvAllow...),
			// Identity is the CLI-selected OS identity; the zero value keeps the
			// operator's current identity and the pre-existing behaviour.
			Identity:    inputs.agentIdentity,
			Timeout:     agentRunnerDefaultRunTimeout,
			MaxLogBytes: agentRunnerDefaultMaxLogBytes,
		},
		Clock:    cli.now,
		Progress: progress,
	}
	if cli.observeAgentRunnerOptions != nil {
		cli.observeAgentRunnerOptions(options)
	}
	summary, err := ExecuteAgentRunnerRun(ctx, options)
	if err != nil {
		return writeCommandError(stdout, stderr, "run", jsonOutput, err)
	}
	return writeRunSummary(stdout, jsonOutput, runDir, summary)
}

// readAgentRunnerRequestRecords decodes the repeatable --request-records files
// into the per-task registry of the AgentRunner assembly. Every record is read,
// decoded, bound to the run and keyed by agentRunnerRequestRecordKey; the
// registry must then cover exactly the task/step pairs the assembly plan binds.
// The order of the refusals is fixed so the CLI failure is deterministic: the
// run binding and the duplicate key are judged per record while decoding, the
// key/definition match after every record is decoded, and the coverage of the
// definition last.
func readAgentRunnerRequestRecords(cwd, runID string, definition chain.Definition, paths []string) (map[string]adapters.AgentRunnerRequestRecord, error) {
	records := make(map[string]adapters.AgentRunnerRequestRecord, len(paths))
	// keys keeps the decoded keys in input order, so the stray-key refusal below
	// reports a deterministic key instead of a random map iteration order.
	keys := make([]string, 0, len(paths))
	for _, value := range paths {
		path, err := resolvePathFromCWD(cwd, value)
		if err != nil {
			return nil, fmt.Errorf("request record: %w", err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("request record: %w", err)
		}
		record, err := adapters.DecodeAgentRunnerRequestRecord(data)
		if err != nil {
			return nil, err
		}
		if record.Request.RunID != runID {
			return nil, fmt.Errorf("request record runId %q does not match run id %q", record.Request.RunID, runID)
		}
		key := agentRunnerRequestRecordKey(record.Request.TaskID, record.Request.StepID)
		if _, duplicate := records[key]; duplicate {
			return nil, fmt.Errorf("request records must bind distinct task/step keys: duplicate key %q", key)
		}
		records[key] = record
		keys = append(keys, key)
	}
	bindings := agentRunnerExecutableBindings(definition)
	if len(bindings) == 0 {
		return nil, fmt.Errorf("request records require at least one executable step in the chain definition")
	}
	planned := make(map[string]struct{}, len(bindings))
	for _, binding := range bindings {
		planned[agentRunnerRequestRecordKey(binding.TaskID, binding.StepID)] = struct{}{}
	}
	for _, key := range keys {
		if _, ok := planned[key]; !ok {
			return nil, fmt.Errorf("request record does not bind a task/step of the chain definition: %q", key)
		}
	}
	for _, binding := range bindings {
		if _, ok := records[agentRunnerRequestRecordKey(binding.TaskID, binding.StepID)]; !ok {
			return nil, fmt.Errorf("request record is missing for task %q step %q", binding.TaskID, binding.StepID)
		}
	}
	return records, nil
}

// agentRunnerExecutableBindings enumerates the task/step pairs of the definition
// that the AgentRunner assembly binds. The enumeration mirrors
// agentRunnerAssemblyPlan: a task contributes a binding only when it carries
// exactly one step and that step is the isolated-workspace code step the
// AgentRunner route can prove. A definition the plan refuses is left to the
// assembly's own refusal; the registry only has to cover what the plan binds.
func agentRunnerExecutableBindings(definition chain.Definition) []agentRunnerTaskBinding {
	bindings := make([]agentRunnerTaskBinding, 0, len(definition.Tasks))
	for _, task := range definition.Tasks {
		if len(task.Steps) != 1 {
			continue
		}
		step := task.Steps[0]
		if step.Kind != "code" || step.Mode != chain.IsolatedWorkspace {
			continue
		}
		bindings = append(bindings, agentRunnerTaskBinding{TaskID: task.ID, StepID: step.ID})
	}
	return bindings
}

func writeRunSummary(stdout io.Writer, jsonOutput bool, runDir string, summary RunSummary) int {
	if jsonOutput {
		return writeJSONResponse(stdout, commandResponse{Command: "run", OK: true, ExitCode: exitSuccess, Message: "run completed", Data: summary})
	}
	fmt.Fprintf(stdout, "run: completed\n")
	fmt.Fprintf(stdout, "runId: %s\n", summary.RunID)
	fmt.Fprintf(stdout, "runDir: %s\n", runDir)
	fmt.Fprintf(stdout, "chainState: %s\n", summary.ChainState)
	fmt.Fprintf(stdout, "events: %d\n", summary.Sequence)
	fmt.Fprintf(stdout, "eventLog: %s\n", summary.EventLogPath)
	return exitSuccess
}

func (cli CLI) executeReport(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	set, parseErr := newFlagSet("report")
	runDir := set.String("run-dir", "", "run directory")
	jsonOutput := set.Bool("json", false, "output as JSON")
	if err := set.Parse(args); err != nil {
		return writeUsageError(stdout, stderr, "report", *jsonOutput, parseErr.String(), "usage: prfrail report --run-dir <path> [--json]")
	}
	if len(set.Args()) != 0 {
		return writeUsageError(stdout, stderr, "report", *jsonOutput, "report does not accept positional arguments", "usage: prfrail report --run-dir <path> [--json]")
	}
	if strings.TrimSpace(*runDir) == "" {
		return writeUsageError(stdout, stderr, "report", *jsonOutput, "report requires --run-dir", "usage: prfrail report --run-dir <path> [--json]")
	}

	cwd, err := cli.getwd()
	if err != nil {
		return writeCommandError(stdout, stderr, "report", *jsonOutput, err)
	}
	resolvedRunDir, err := resolvePathFromCWD(cwd, *runDir)
	if err != nil {
		return writeCommandError(stdout, stderr, "report", *jsonOutput, err)
	}
	summary, err := LoadRunSummary(ctx, resolvedRunDir)
	if err != nil {
		return writeCommandError(stdout, stderr, "report", *jsonOutput, err)
	}
	if *jsonOutput {
		return writeJSONResponse(stdout, commandResponse{Command: "report", OK: true, ExitCode: exitSuccess, Data: summary})
	}
	fmt.Fprintf(stdout, "report: %s\n", summary.RunID)
	fmt.Fprintf(stdout, "chainState: %s\n", summary.ChainState)
	fmt.Fprintf(stdout, "events: %d\n", summary.Sequence)
	fmt.Fprintf(stdout, "eventLog: %s\n", summary.EventLogPath)
	for _, item := range summary.TaskStateCounts {
		fmt.Fprintf(stdout, "taskState: %s=%d\n", item.State, item.Count)
	}
	for _, item := range summary.StepStateCounts {
		fmt.Fprintf(stdout, "stepState: %s=%d\n", item.State, item.Count)
	}
	return exitSuccess
}

func defaultRunID(now time.Time) string {
	return "run-" + now.UTC().Format("20060102-150405")
}

func resolvePathFromCWD(cwd, value string) (string, error) {
	if filepath.IsAbs(value) {
		return filepath.Clean(value), nil
	}
	return filepath.Abs(filepath.Join(cwd, value))
}

func writeMainUsage(output io.Writer) {
	fmt.Fprintln(output, "usage: prfrail <command> [options]")
	fmt.Fprintln(output, "commands: version, init, validate, preview, approvals, interactions, cost, secret, ai, run, report, config explain")
}

func writeFile(path string, content []byte, force bool) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	flags := os.O_CREATE | os.O_WRONLY
	if force {
		flags |= os.O_TRUNC
	} else {
		flags |= os.O_EXCL
	}
	file, err := os.OpenFile(path, flags, 0644)
	if err != nil {
		return err
	}
	defer file.Close()
	if _, err := file.Write(content); err != nil {
		return err
	}
	return file.Sync()
}

func writeUsageError(stdout, stderr io.Writer, command string, jsonOutput bool, errText string, usage string) int {
	errText = strings.TrimSpace(errText)
	if errText == "" {
		errText = "invalid arguments"
	}
	if jsonOutput {
		_ = writeJSONResponse(stdout, commandResponse{Command: command, OK: false, ExitCode: exitUsage, Error: errText, Usage: usage})
		return exitUsage
	}
	fmt.Fprintf(stderr, "%s: %s\n", command, errText)
	fmt.Fprintln(stderr, usage)
	return exitUsage
}

func writeCommandError(stdout, stderr io.Writer, command string, jsonOutput bool, err error) int {
	if jsonOutput {
		_ = writeJSONResponse(stdout, commandResponse{Command: command, OK: false, ExitCode: exitFailure, Error: err.Error()})
		return exitFailure
	}
	fmt.Fprintf(stderr, "%s: %v\n", command, err)
	return exitFailure
}

// aiCheckRefusalClass is the closed-set failure class of a probe whose CLI channel
// is unavailable: the install source cannot be proven, the receiver binding or the
// authorization ledger does not admit the receiver, or the invocation cannot be
// configured (P85 F15). S1 has exactly one such class; a refusal that happens
// INSIDE the checker is reported through the record's `reason` field instead, so
// the two sources of classification never overlap.
const aiCheckRefusalClass = "cli_unavailable"

// writeAICheckRefusal publishes one CLASSIFIED refusal of `ai check`. Text mode
// prefixes the class (`ai check: cli_unavailable: <detail>`) and JSON mode carries
// it as the structured errorClass field, so a caller no longer has to parse a
// free-text marker out of the detail message.
func writeAICheckRefusal(stdout, stderr io.Writer, jsonOutput bool, class string, err error) int {
	if jsonOutput {
		_ = writeJSONResponse(stdout, commandResponse{Command: "ai check", OK: false, ExitCode: exitFailure, Error: err.Error(), ErrorClass: class})
		return exitFailure
	}
	fmt.Fprintf(stderr, "ai check: %s: %v\n", class, err)
	return exitFailure
}

func writeJSONResponse(output io.Writer, response commandResponse) int {
	encoder := json.NewEncoder(output)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(response)
	return response.ExitCode
}

func newFlagSet(name string) (*flag.FlagSet, *bytes.Buffer) {
	buffer := &bytes.Buffer{}
	set := flag.NewFlagSet(name, flag.ContinueOnError)
	set.SetOutput(buffer)
	return set, buffer
}

// flagValueRedactor collects flag-package diagnostics while withholding every
// value a flag callback refused. The flag package echoes a refused value as %q
// ("invalid value %q for flag -name: ..."), which would put a launch argv token
// on the error surface; each withheld value is replaced by a fixed marker while
// the flag name and the refusal classification stay diagnosable.
type flagValueRedactor struct {
	buffer   bytes.Buffer
	withheld []string
}

// withhold registers a value that must not appear in the collected diagnostics.
// A callback calls it before returning its error, so the redaction is already in
// effect when the flag package echoes the value.
//
// Only the form the flag package actually prints is registered. It echoes a
// refused value with %q, which is exactly strconv.Quote (and QuoteToASCII only
// differs for non-ASCII runes, where the two spellings are registered as well so
// a downstream re-formatting of the diagnostic stays covered). A bare value is
// deliberately NOT registered: for a whitespace value - a single space is a
// perfectly ordinary refused argv token - a plain substring replacement would
// rewrite every space of the whole diagnostic block, including the help text of
// unrelated flags, and destroy the very diagnostics this type exists to keep.
func (redactor *flagValueRedactor) withhold(value string) {
	if value == "" {
		return
	}
	quoted := strconv.Quote(value)
	redactor.withheld = append(redactor.withheld, quoted)
	if ascii := strconv.QuoteToASCII(value); ascii != quoted {
		redactor.withheld = append(redactor.withheld, ascii)
	}
}

func (redactor *flagValueRedactor) Write(chunk []byte) (int, error) {
	text := string(chunk)
	for _, value := range redactor.withheld {
		text = strings.ReplaceAll(text, value, "<redacted>")
	}
	if _, err := redactor.buffer.WriteString(text); err != nil {
		return 0, err
	}
	return len(chunk), nil
}

func (redactor *flagValueRedactor) String() string {
	return redactor.buffer.String()
}

// newFlagSetRedactingValues is newFlagSet for the flag sets that carry argv
// tokens: their diagnostics are collected through a redactor, so a refused value
// is never echoed back.
func newFlagSetRedactingValues(name string) (*flag.FlagSet, *flagValueRedactor) {
	redactor := &flagValueRedactor{}
	set := flag.NewFlagSet(name, flag.ContinueOnError)
	set.SetOutput(redactor)
	return set, redactor
}
