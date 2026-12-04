package adapters

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/larsonzh/prfrail/internal/evidence"
)

// AgentRunner run argv: the single construction/validation entry of the argv the
// pinned agent CLI is launched with.
//
// The distinction this file exists to keep is the one the enforcement assembly
// rests on: the enforcement matrix (AgentRunnerEnforcementMatrix, see
// agent_runner_enforcement.go) is a FACT DECLARATION, while the run argv is the
// ENFORCEMENT itself. Declaring "verified" changes nothing about what a child
// process may do; only the flags actually present in the argv do. The console
// therefore validates a declared matrix against the argv it is about to freeze
// (agentRunnerValidateEnforcementArgv), and this file owns the flag spelling and
// the value rules so that "declared" and "launched" cannot drift apart.
//
// The flag names mirror the probe's argv (internal/adapters/ai_probe_copilot.go),
// because both launch the same CLI family.

// AgentRunnerRunArgsMaxTokenBytes bounds one run argv token. A token is a single
// argv element, so an unbounded one would let a caller smuggle an arbitrary
// payload through the command line.
const AgentRunnerRunArgsMaxTokenBytes = 4096

const (
	// agentRunnerPromptFlagShort and agentRunnerPromptFlag name the prompt flag.
	// The run argv must carry one of them: a launch without a prompt is a launch
	// without an instruction, which would silently run the CLI with no task.
	agentRunnerPromptFlagShort = "-p"
	agentRunnerPromptFlag      = "--prompt"
	// agentRunnerDenyURLFlag, agentRunnerAvailableToolsFlag and
	// agentRunnerDenyToolFlag are the enforcement flags. Their presence in the
	// argv - not the enforcement record - is what constrains the child process.
	agentRunnerDenyURLFlag        = "--deny-url"
	agentRunnerAvailableToolsFlag = "--available-tools"
	agentRunnerDenyToolFlag       = "--deny-tool"
)

// ErrInvalidAgentRunnerRunArgs reports an unusable run argv declaration.
var ErrInvalidAgentRunnerRunArgs = errors.New("invalid AgentRunner run argv")

// The two prompt refusals are separate sentinels so a caller can restyle the
// message for its own surface (the CLI layer keeps its usage-error phrasing)
// without re-implementing the rule. Both are wrapped together with
// ErrInvalidAgentRunnerRunArgs, so errors.Is finds either one.
var (
	// ErrAgentRunnerRunArgsPromptMissing reports an argv that declares no
	// -p/--prompt at all: a launch with no instruction.
	ErrAgentRunnerRunArgsPromptMissing = errors.New("run argv declares no prompt flag")
	// ErrAgentRunnerRunArgsPromptValue reports a prompt flag whose following
	// token is absent, empty or itself a flag.
	ErrAgentRunnerRunArgsPromptValue = errors.New("run argv prompt value is unusable")
)

// AgentRunnerDenyURLHTTPS and AgentRunnerDenyURLHTTP are the closed set of
// --deny-url values: the two URL families a verified network control must cover.
const (
	AgentRunnerDenyURLHTTPS = "https://*"
	AgentRunnerDenyURLHTTP  = "http://*"
)

// AgentRunnerToolWildcard is the CLI's "every tool" member of the
// --available-tools / --deny-tool value class.
const AgentRunnerToolWildcard = "*"

// AgentRunnerRunEnforcementUsage is what one run argv carries of the enforcement
// flags. It is the argv half of the matrix/argv comparison: the console reads it
// instead of re-implementing the scan, so the console and the tests can never
// disagree about what "the argv carries --deny-url" means.
type AgentRunnerRunEnforcementUsage struct {
	// DenyURLs counts the --deny-url occurrences, in both spellings
	// ("--deny-url value" and "--deny-url=value").
	DenyURLs int
	// HTTPSDenied reports a --deny-url https://* entry.
	HTTPSDenied bool
	// HTTPDenied reports a --deny-url http://* entry.
	HTTPDenied bool
	// AvailableTools reports whether --available-tools appears.
	AvailableTools bool
	// DenyTool reports whether --deny-tool appears.
	DenyTool bool
}

// agentRunnerRunArgsOptionLimit returns the index of the first "--" option
// terminator in a run argv, or len(args) when the argv carries none.
//
// "--" is the CLI's option terminator: every token after it is a positional
// argument. A prompt flag or an enforcement flag is only a flag while it is
// still inside the option region, so every declaration scan in this file stops
// at the terminator. Counting a "--deny-url" the child receives as positional
// data would make a declaration pass that enforces nothing (P109 S2 fix round 3,
// H1), and the same holds for a "-p" that never reaches the prompt option.
func agentRunnerRunArgsOptionLimit(args []string) int {
	for index, token := range args {
		if strings.TrimSpace(token) == "--" {
			return index
		}
	}
	return len(args)
}

// AgentRunnerRunEnforcementFlags parses one run argv for the enforcement flags
// and validates their values. The scan is literal and order-preserving: it never
// interprets, reorders or de-duplicates the argv, so what it reports is exactly
// what the child will see. Both spellings a CLI accepts are recognised, "--flag
// value" and "--flag=value", because the reconciliation has to count what the
// child will actually receive, not only the spelling this repository happens to
// prefer.
//
// The scan stops at the first "--" option terminator
// (agentRunnerRunArgsOptionLimit): tokens after it are positional arguments, so
// an enforcement flag spelled there declares nothing. A flag whose value would
// have to come from beyond the terminator is refused as valueless rather than
// satisfied by a positional token.
//
// Counting and validation are the same parse on purpose: a value class accepted
// here is the only one the callers (the CLI layer and the console
// reconciliation) will ever see, so neither side can accept a value the other
// refuses.
func AgentRunnerRunEnforcementFlags(args []string) (AgentRunnerRunEnforcementUsage, error) {
	var usage AgentRunnerRunEnforcementUsage
	// Only the option region is scanned: everything from "--" on is positional.
	limit := agentRunnerRunArgsOptionLimit(args)
	for index := 0; index < limit; index++ {
		name, value, inline := agentRunnerSplitRunArg(args[index])
		if name != agentRunnerDenyURLFlag && name != agentRunnerAvailableToolsFlag && name != agentRunnerDenyToolFlag {
			continue
		}
		if !inline {
			if index+1 >= limit {
				return usage, fmt.Errorf("%w: %s at token %d is not followed by a value", ErrInvalidAgentRunnerRunArgs, name, index)
			}
			index++
			value = args[index]
		}
		// The value is compared byte for byte: no trimming here. A whitespace
		// padded " https://*" is outside the class, because the child would
		// receive exactly those bytes. Trimming belongs to the CLI layer, which
		// trims the token while collecting it (that is a UI-surface decision),
		// not to the class predicate every caller shares.
		switch name {
		case agentRunnerDenyURLFlag:
			switch value {
			case AgentRunnerDenyURLHTTPS:
				usage.HTTPSDenied = true
			case AgentRunnerDenyURLHTTP:
				usage.HTTPDenied = true
			default:
				// The offending value is never printed: a denied URL is exactly the kind
				// of token that must not end up in a log line. The flag name, the token
				// index and the closed class are enough to reproduce the refusal.
				return usage, fmt.Errorf("%w: %s at token %d is outside its class (%s or %s)", ErrInvalidAgentRunnerRunArgs, name, index, AgentRunnerDenyURLHTTPS, AgentRunnerDenyURLHTTP)
			}
			usage.DenyURLs++
		case agentRunnerAvailableToolsFlag:
			if !agentRunnerToolValueToken(value) {
				return usage, fmt.Errorf("%w: %s at token %d is outside its class", ErrInvalidAgentRunnerRunArgs, name, index)
			}
			usage.AvailableTools = true
		case agentRunnerDenyToolFlag:
			if !agentRunnerToolValueToken(value) {
				return usage, fmt.Errorf("%w: %s at token %d is outside its class", ErrInvalidAgentRunnerRunArgs, name, index)
			}
			usage.DenyTool = true
		}
	}
	return usage, nil
}

// agentRunnerSplitRunArg splits one argv token into its flag name and inline
// value. A token without '=' is the separated spelling, so its value travels in
// the next token. A token that names no enforcement flag is data and is ignored
// by the caller.
//
// Only the name side is trimmed: the inline value is handed back exactly as it
// appears in the token, so the class predicates below judge the bytes the child
// would receive rather than a normalised copy of them.
func agentRunnerSplitRunArg(token string) (name, value string, inline bool) {
	if index := strings.IndexByte(token, '='); index >= 0 {
		return strings.TrimSpace(token[:index]), token[index+1:], true
	}
	return strings.TrimSpace(token), "", false
}

// agentRunnerToolValueToken reports whether one --available-tools / --deny-tool
// value stays inside its class. The class mirrors the probe's discipline for the
// same flags (copilotCLIProbeValidateFlagValue uses evidence.ValidID: a closed
// alphabet with no whitespace and no control characters) and additionally admits
// the CLI's documented "every tool" wildcard. It is never weaker than the probe:
// a value the probe refuses is refused here too, unless it is the wildcard.
func agentRunnerToolValueToken(value string) bool {
	if value == AgentRunnerToolWildcard {
		return true
	}
	return evidence.ValidID(value)
}

// ValidateAgentRunnerRunArgs fails closed on an unusable run argv: it must be
// non-empty, every token must be non-empty after trimming, no token may carry a
// control character, the prompt flag must appear at least once inside the option
// region and EVERY prompt instance there must be followed by a non-empty value
// that is not itself a flag, and every enforcement flag inside the option region
// must carry a value inside its closed class (AgentRunnerRunEnforcementFlags).
//
// The token shape checks (empty / oversized / control character) apply to EVERY
// token, positional ones included: a positional argument still reaches the child
// process, so its shape is judged even though its meaning is not. Only the two
// declaration rules stop at the "--" option terminator
// (agentRunnerRunArgsOptionLimit), because a flag spelled after it is not an
// option at all.
//
// This is the shared argv entry: the CLI surface and the assembly both call it,
// so a programmatic assembly cannot accept an argv the command line would refuse
// (in particular one that carries no instruction at all). The prompt value itself
// stays opaque here; only its shape is judged.
func ValidateAgentRunnerRunArgs(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("%w: run args are required", ErrInvalidAgentRunnerRunArgs)
	}
	for index, token := range args {
		if strings.TrimSpace(token) == "" {
			return fmt.Errorf("%w: token %d is empty", ErrInvalidAgentRunnerRunArgs, index)
		}
		if len(token) > AgentRunnerRunArgsMaxTokenBytes {
			return fmt.Errorf("%w: token %d exceeds %d bytes", ErrInvalidAgentRunnerRunArgs, index, AgentRunnerRunArgsMaxTokenBytes)
		}
		for _, char := range token {
			if unicode.IsControl(char) {
				return fmt.Errorf("%w: token %d contains a control character", ErrInvalidAgentRunnerRunArgs, index)
			}
		}
	}
	// The enforcement flags' value classes are owned by
	// AgentRunnerRunEnforcementFlags below, so this layer and the console
	// reconciliation share one parser instead of two spellings of the same rule.
	// That parse runs before the prompt rule so an out-of-class enforcement value
	// is reported as such even in an argv that also lacks a prompt.
	if _, err := AgentRunnerRunEnforcementFlags(args); err != nil {
		return err
	}
	return agentRunnerValidateRunArgsPrompt(args)
}

// agentRunnerValidateRunArgsPrompt applies the prompt rule to EVERY prompt
// instance inside the option region, not only the first one: a later "-p --flag"
// is as instruction-less as a leading one, and a caller that repeats the flag
// must not be able to hide an unusable instance behind a usable one. The value is
// trimmed only to judge its shape (empty / flag-like); it stays opaque otherwise.
//
// A "-p" after the "--" option terminator declares no prompt: the child receives
// it as positional data, so an argv whose only prompt spelling is positional is
// refused as prompt-less (P109 S2 fix round 3, H1).
func agentRunnerValidateRunArgsPrompt(args []string) error {
	declared := false
	limit := agentRunnerRunArgsOptionLimit(args)
	for index := 0; index < limit; index++ {
		name := strings.TrimSpace(args[index])
		if name != agentRunnerPromptFlagShort && name != agentRunnerPromptFlag {
			continue
		}
		declared = true
		if index+1 >= limit {
			return fmt.Errorf("%w: %w: %s at token %d is not followed by a prompt value", ErrInvalidAgentRunnerRunArgs, ErrAgentRunnerRunArgsPromptValue, name, index)
		}
		value := strings.TrimSpace(args[index+1])
		if value == "" {
			return fmt.Errorf("%w: %w: %s at token %d carries an empty prompt value", ErrInvalidAgentRunnerRunArgs, ErrAgentRunnerRunArgsPromptValue, name, index)
		}
		if strings.HasPrefix(value, "-") {
			// The flag-like value itself is never printed: it may carry an entire
			// instruction or secret. The flag name and the token index locate the
			// refusal; the shape of the defect classifies it.
			return fmt.Errorf("%w: %w: %s at token %d carries no prompt value (the next token looks like a flag)", ErrInvalidAgentRunnerRunArgs, ErrAgentRunnerRunArgsPromptValue, name, index)
		}
	}
	if !declared {
		return fmt.Errorf("%w: %w: the run argv must declare %s or %s with a prompt value in its option region (before \"--\")", ErrInvalidAgentRunnerRunArgs, ErrAgentRunnerRunArgsPromptMissing, agentRunnerPromptFlagShort, agentRunnerPromptFlag)
	}
	return nil
}
