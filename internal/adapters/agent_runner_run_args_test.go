package adapters

// P109 S2-ENFORCEMENT-ASSEMBLY -- run argv value classes (F2 fix round).
//
// ValidateAgentRunnerRunArgs and AgentRunnerRunEnforcementFlags share ONE parse:
// these tests pin both spellings the CLI accepts, the closed value classes, and
// the per-family facts the console reconciliation reads. A value accepted here is
// the only one the console can ever see, which is the property that keeps
// "declared" and "launched" from drifting apart.

import (
	"errors"
	"strings"
	"testing"
)

// TestAgentRunnerRunArgsAcceptsBothEnforcementSpellings pins the two spellings a
// CLI accepts and that the parse reports both URL families plus both tool flags
// for each of them, including the mixed form.
func TestAgentRunnerRunArgsAcceptsBothEnforcementSpellings(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{
			name: "separated",
			args: []string{"-p", "prompt", "--available-tools", "*", "--deny-tool", "bash", "--deny-url", "https://*", "--deny-url", "http://*"},
		},
		{
			name: "inline",
			args: []string{"-p", "prompt", "--available-tools=*", "--deny-tool=bash", "--deny-url=https://*", "--deny-url=http://*"},
		},
		{
			name: "mixed",
			args: []string{"-p", "prompt", "--available-tools", "*", "--deny-tool=bash", "--deny-url=https://*", "--deny-url", "http://*"},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if err := ValidateAgentRunnerRunArgs(testCase.args); err != nil {
				t.Fatalf("the %s enforcement spelling must validate: %v", testCase.name, err)
			}
			usage, err := AgentRunnerRunEnforcementFlags(testCase.args)
			if err != nil {
				t.Fatalf("the %s spelling must parse: %v", testCase.name, err)
			}
			if usage.DenyURLs != 2 || !usage.HTTPSDenied || !usage.HTTPDenied {
				t.Fatalf("the parse must report one entry per url family, got %+v", usage)
			}
			if !usage.AvailableTools || !usage.DenyTool {
				t.Fatalf("the parse must report both tool flags, got %+v", usage)
			}
		})
	}
}

// TestAgentRunnerRunArgsRefusesEnforcementValuesOutsideTheirClass pins the closed
// value classes. Both layers (validation and the counting parse) must refuse the
// same values, because they are the same parse.
func TestAgentRunnerRunArgsRefusesEnforcementValuesOutsideTheirClass(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		wantText string
	}{
		{name: "deny-url separated value", args: []string{"--deny-url", "foo"}, wantText: "--deny-url"},
		{name: "deny-url inline value", args: []string{"--deny-url=ftp://*"}, wantText: "--deny-url"},
		{name: "deny-url separated value with a leading space", args: []string{"--deny-url", " https://*"}, wantText: "--deny-url"},
		{name: "deny-url inline value with a trailing space", args: []string{"--deny-url=https://* "}, wantText: "--deny-url"},
		{name: "deny-url without a value", args: []string{"--deny-url"}, wantText: "not followed by a value"},
		{name: "available-tools value with whitespace", args: []string{"--available-tools", "two tools"}, wantText: "--available-tools"},
		{name: "deny-tool inline value outside the id class", args: []string{"--deny-tool=bad/tool"}, wantText: "--deny-tool"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := ValidateAgentRunnerRunArgs(testCase.args)
			if !errors.Is(err, ErrInvalidAgentRunnerRunArgs) {
				t.Fatalf("an out-of-class value must be refused with the run-args sentinel, got %v", err)
			}
			if !strings.Contains(err.Error(), testCase.wantText) {
				t.Fatalf("the refusal must name %q, got %v", testCase.wantText, err)
			}
			if _, usageErr := AgentRunnerRunEnforcementFlags(testCase.args); !errors.Is(usageErr, ErrInvalidAgentRunnerRunArgs) {
				t.Fatalf("the counting parse must apply the same class, got %v", usageErr)
			}
		})
	}
}

// TestAgentRunnerRunArgsSingleFamilyIsCountedButNotCovered pins the boundary
// between the two layers: the adapters layer only counts entries per family
// (two https://* entries are two entries of one family), while the requirement
// that BOTH families are covered belongs to the console reconciliation, which
// reads these facts.
func TestAgentRunnerRunArgsSingleFamilyIsCountedButNotCovered(t *testing.T) {
	usage, err := AgentRunnerRunEnforcementFlags([]string{"--deny-url", "https://*", "--deny-url=https://*"})
	if err != nil {
		t.Fatalf("a repeated single family is still a valid value class: %v", err)
	}
	if usage.DenyURLs != 2 || !usage.HTTPSDenied || usage.HTTPDenied {
		t.Fatalf("two entries of one family must be counted as that family only, got %+v", usage)
	}
}

// TestAgentRunnerRunArgsRequiresAPrompt pins the shared prompt rule (M2): the
// public entry every caller uses - the CLI and a programmatic assembly alike -
// refuses an argv that carries no usable instruction, and classifies the refusal
// so a surface can restyle the message.
func TestAgentRunnerRunArgsRequiresAPrompt(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantIs  error
		wantTxt string
	}{
		{
			name:    "no prompt flag at all",
			args:    []string{"-mode", "run"},
			wantIs:  ErrAgentRunnerRunArgsPromptMissing,
			wantTxt: "-p or --prompt",
		},
		{
			name:    "prompt flag in its last position",
			args:    []string{"-mode", "run", "-p"},
			wantIs:  ErrAgentRunnerRunArgsPromptValue,
			wantTxt: "not followed by a prompt value",
		},
		{
			name:    "prompt value is another flag",
			args:    []string{"-p", "--mode"},
			wantIs:  ErrAgentRunnerRunArgsPromptValue,
			wantTxt: "carries no prompt value",
		},
		{
			name:    "prompt value is a lone dash",
			args:    []string{"--prompt", "-"},
			wantIs:  ErrAgentRunnerRunArgsPromptValue,
			wantTxt: "carries no prompt value",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := ValidateAgentRunnerRunArgs(testCase.args)
			if !errors.Is(err, ErrInvalidAgentRunnerRunArgs) {
				t.Fatalf("an unusable prompt must be refused with the run-args sentinel, got %v", err)
			}
			if !errors.Is(err, testCase.wantIs) {
				t.Fatalf("the refusal must classify as %v, got %v", testCase.wantIs, err)
			}
			if !strings.Contains(err.Error(), testCase.wantTxt) {
				t.Fatalf("the refusal must contain %q, got %v", testCase.wantTxt, err)
			}
		})
	}
	if err := ValidateAgentRunnerRunArgs([]string{"-p", "prompt"}); err != nil {
		t.Fatalf("a prompt-carrying argv must pass: %v", err)
	}
	if err := ValidateAgentRunnerRunArgs([]string{"--prompt", "prompt"}); err != nil {
		t.Fatalf("the long prompt spelling must pass: %v", err)
	}
}

// TestAgentRunnerRunArgsValidatesEveryPromptInstance pins L1: a repeated prompt
// flag is judged instance by instance, so a usable first instance cannot hide an
// unusable later one.
func TestAgentRunnerRunArgsValidatesEveryPromptInstance(t *testing.T) {
	err := ValidateAgentRunnerRunArgs([]string{"-p", "a", "-p", "-bad"})
	if !errors.Is(err, ErrAgentRunnerRunArgsPromptValue) {
		t.Fatalf("a later prompt instance without a value must be refused, got %v", err)
	}
	if !strings.Contains(err.Error(), "token 2") {
		t.Fatalf("the refusal must name the offending instance, got %v", err)
	}
	if err := ValidateAgentRunnerRunArgs([]string{"-p", "a", "--prompt", "b"}); err != nil {
		t.Fatalf("two usable prompt instances must pass: %v", err)
	}
}

// TestAgentRunnerRunArgsTerminatorEndsTheOptionScan pins H1 (P109 S2 fix round
// 3): "--" is the CLI's option terminator, so every token after it is positional
// data the child never sees as a flag. A declaration spelled there declares
// nothing, and both scans stop at the terminator - a declaration that passes
// while the launch enforces nothing is exactly the "declared vs launched" drift
// this file exists to prevent.
func TestAgentRunnerRunArgsTerminatorEndsTheOptionScan(t *testing.T) {
	// 1. A "-p" after the terminator is not a prompt declaration.
	err := ValidateAgentRunnerRunArgs([]string{"-mode", "run", "--", "-p", "t027-prompt"})
	if !errors.Is(err, ErrInvalidAgentRunnerRunArgs) || !errors.Is(err, ErrAgentRunnerRunArgsPromptMissing) {
		t.Fatalf("a prompt declared only after -- must be refused as prompt-less, got %v", err)
	}

	// 2. Enforcement flags after the terminator are counted nowhere, and a flag
	// whose value would have to come from beyond the terminator is valueless.
	positional := []string{"-p", "prompt", "--", "--available-tools", "*", "--deny-tool", "*", "--deny-url=https://*", "--deny-url", "http://*"}
	usage, err := AgentRunnerRunEnforcementFlags(positional)
	if err != nil {
		t.Fatalf("positional tokens are not parsed for enforcement values: %v", err)
	}
	if usage != (AgentRunnerRunEnforcementUsage{}) {
		t.Fatalf("enforcement flags after -- must not be counted, got %+v", usage)
	}
	if err := ValidateAgentRunnerRunArgs(positional); err != nil {
		t.Fatalf("the same argv is otherwise usable: %v", err)
	}
	if _, err := AgentRunnerRunEnforcementFlags([]string{"-p", "prompt", "--deny-url", "--", "https://*"}); !errors.Is(err, ErrInvalidAgentRunnerRunArgs) {
		t.Fatalf("a value beyond the terminator must not satisfy --deny-url, got %v", err)
	}

	// 3. Declarations before the terminator are unaffected: positional data after
	// it neither hides nor removes them.
	declared := []string{"-p", "prompt", "--available-tools", "*", "--deny-tool", "*", "--deny-url=https://*", "--deny-url", "http://*", "--", "positional-data"}
	usage, err = AgentRunnerRunEnforcementFlags(declared)
	if err != nil {
		t.Fatalf("the option-region flags must parse: %v", err)
	}
	if usage.DenyURLs != 2 || !usage.HTTPSDenied || !usage.HTTPDenied || !usage.AvailableTools || !usage.DenyTool {
		t.Fatalf("the option-region declarations must be fully counted, got %+v", usage)
	}
	if err := ValidateAgentRunnerRunArgs(declared); err != nil {
		t.Fatalf("an argv with positional data after -- must validate: %v", err)
	}
}

// TestAgentRunnerRunArgsRefusalsNeverEchoValues pins the redaction rule of the
// refusal text (H2): a denied URL, a tool name and a prompt value are all tokens
// that may carry a secret or an entire instruction, so the refusal must name the
// flag, the token index and the defect class and never repeat the value.
func TestAgentRunnerRunArgsRefusalsNeverEchoValues(t *testing.T) {
	const sentinel = "SECRET-SENTINEL-RUN-ARG"
	cases := map[string][]string{
		"deny-url separated": {"-p", "prompt", "--deny-url", sentinel},
		"deny-url inline":    {"-p", "prompt", "--deny-url=" + sentinel},
		"available-tools":    {"-p", "prompt", "--available-tools", sentinel},
		"deny-tool inline":   {"-p", "prompt", "--deny-tool=" + sentinel},
		"prompt value":       {"-p", "--" + sentinel},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			err := ValidateAgentRunnerRunArgs(args)
			if !errors.Is(err, ErrInvalidAgentRunnerRunArgs) {
				t.Fatalf("a sentinel-bearing argv must be refused, got %v", err)
			}
			if strings.Contains(err.Error(), sentinel) {
				t.Fatalf("the refusal must not echo the offending value: %v", err)
			}
		})
	}
}
