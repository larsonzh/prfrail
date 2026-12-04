package console

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// flagEchoLine renders the diagnostic the flag package prints for a refused
// value: "invalid value %q for flag -name: <classification>".
func flagEchoLine(name, value, classification string) string {
	return fmt.Sprintf("invalid value %q for flag -%s: %s\n", value, name, classification)
}

func redactForTest(t *testing.T, withheld []string, text string) string {
	t.Helper()
	redactor := &flagValueRedactor{}
	for _, value := range withheld {
		redactor.withhold(value)
	}
	if _, err := redactor.Write([]byte(text)); err != nil {
		t.Fatal(err)
	}
	return redactor.String()
}

// TestFlagValueRedactorReplacesTheQuotedEcho pins P111 S2 N-01 (a): a value that
// carries a newline and quotes reaches the diagnostic only in the %q spelling the
// flag package prints, and exactly that spelling is replaced while the flag name
// and the refusal classification stay readable.
func TestFlagValueRedactorReplacesTheQuotedEcho(t *testing.T) {
	value := "bad\ntail \"quoted\" token"
	out := redactForTest(t, []string{value}, flagEchoLine("agent-run-args", value, "control character"))
	if strings.Contains(out, strconv.Quote(value)) {
		t.Fatalf("the quoted echo must be replaced, got %q", out)
	}
	if !strings.Contains(out, "<redacted>") {
		t.Fatalf("the redaction marker must be present, got %q", out)
	}
	if !strings.Contains(out, "for flag -agent-run-args: control character") {
		t.Fatalf("the flag name and classification must stay diagnosable, got %q", out)
	}
}

// TestFlagValueRedactorKeepsUnrelatedSpacesAndHelpText pins N-01 (b): a refused
// value of a single space must not turn every space of the diagnostic block -
// including the help text of other flags - into a marker.
func TestFlagValueRedactorKeepsUnrelatedSpacesAndHelpText(t *testing.T) {
	text := flagEchoLine("agent-env-allow", " ", "agent environment name is empty") +
		"  -chain string\n" +
		"    \tpath to chain config file\n" +
		"  -run-dir string\n" +
		"    \trun directory\n"
	want := strings.Replace(text, strconv.Quote(" "), "<redacted>", 1)
	out := redactForTest(t, []string{" "}, text)
	if out != want {
		t.Fatalf("only the quoted echo may change:\n got %q\nwant %q", out, want)
	}
	if got, wantSpaces := strings.Count(out, " "), strings.Count(want, " "); got != wantSpaces {
		t.Fatalf("the unrelated spaces must survive: got %d want %d", got, wantSpaces)
	}
}

// TestFlagValueRedactorNeverEmitsTheRawValue pins N-01 (c): after redaction the
// diagnostic no longer carries the refused value, in either spelling.
func TestFlagValueRedactorNeverEmitsTheRawValue(t *testing.T) {
	const value = "SECRET-SENTINEL-REDACTOR-TOKEN"
	out := redactForTest(t, []string{value}, flagEchoLine("agent-run-args", value, "exceeds the limit"))
	if strings.Contains(out, value) {
		t.Fatalf("the refused value must not appear, got %q", out)
	}
	if !strings.Contains(out, "<redacted>") {
		t.Fatalf("the redaction marker must be present, got %q", out)
	}
}

// TestFlagValueRedactorWithholdsNoBareValue pins the implementation rule behind
// N-01 directly: the value the redactor registers is the quoted echo only, so a
// bare occurrence elsewhere in the block is left untouched.
func TestFlagValueRedactorWithholdsNoBareValue(t *testing.T) {
	redactor := &flagValueRedactor{}
	redactor.withhold("a b")
	if len(redactor.withheld) != 1 {
		t.Fatalf("only the quoted spelling may be registered, got %#v", redactor.withheld)
	}
	if redactor.withheld[0] != strconv.Quote("a b") {
		t.Fatalf("the registered entry must be the quoted echo, got %q", redactor.withheld[0])
	}
}
