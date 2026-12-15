package adapters

// P123 S2-ASSEMBLY-IDENTITY-WIRING -- adapters carrier tests.
//
// The tests pin the dispatch and launcher halves of the identity wiring:
//
//   - T-D1/T-D2: the dispatcher copies the process identity into the launch
//     request (deep copy, zero stays zero);
//   - T-L1: a restricted-identity launch starts through the pinned CLI launcher
//     on Windows (B1, no elevation);
//   - T-L2: the launcher applies the launch identity at the guard boundary, so an
//     underivable dedicated identity is refused with guard.ErrSpawnOwnership
//     instead of falling back to the operator token (cross-platform).

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/larsonzh/prfrail/internal/guard"
)

// TestP123DispatcherCarriesIdentityIntoLaunch pins T-D1: the dispatcher copies
// Process.Identity into the launch request and the recorded launch keeps its own
// SID slices after the source is mutated.
func TestP123DispatcherCarriesIdentityIntoLaunch(t *testing.T) {
	dispatcher, _, launcher, request := replayDispatcherFixture(t)
	want := guard.ProcessIdentitySpec{
		Kind:           guard.IdentityRestricted,
		DenyOnlySIDs:   []string{"S-1-5-32-544"},
		RestrictedSIDs: []string{"S-1-1-0", "S-1-5-32-545"},
	}
	dispatcher.Process = AgentRunnerProcessConfig{
		Command: "agent-stub",
		Args:    []string{"--mode", "edit"},
		Identity: guard.ProcessIdentitySpec{
			Kind:           want.Kind,
			DenyOnlySIDs:   append([]string(nil), want.DenyOnlySIDs...),
			RestrictedSIDs: append([]string(nil), want.RestrictedSIDs...),
		},
	}
	if _, err := dispatcher.DispatchAgentRunner(context.Background(), request); err != nil {
		t.Fatalf("expected the dispatch to succeed, got %v", err)
	}
	if len(launcher.requests) != 1 {
		t.Fatalf("expected exactly one recorded launch, got %d", len(launcher.requests))
	}
	if !reflect.DeepEqual(launcher.requests[0].Identity, want) {
		t.Fatalf("the recorded launch identity = %+v, want %+v", launcher.requests[0].Identity, want)
	}
	// Mutating the dispatcher's source SID slices after dispatch must not reach the
	// recorded launch: the dispatcher deep-copied them at the launch hop.
	dispatcher.Process.Identity.DenyOnlySIDs[0] = "S-1-5-32-544-mutated"
	dispatcher.Process.Identity.RestrictedSIDs[0] = "S-1-1-0-mutated"
	if !reflect.DeepEqual(launcher.requests[0].Identity, want) {
		t.Fatalf("the recorded launch must not alias the dispatcher's SID slices, got %+v", launcher.requests[0].Identity)
	}
}

// TestP123DispatcherZeroIdentityLaunchesCurrent pins T-D2: the zero identity
// stays the operator's current identity through the dispatch path.
func TestP123DispatcherZeroIdentityLaunchesCurrent(t *testing.T) {
	dispatcher, _, launcher, request := replayDispatcherFixture(t)
	dispatcher.Process = AgentRunnerProcessConfig{Command: "agent-stub"}
	if _, err := dispatcher.DispatchAgentRunner(context.Background(), request); err != nil {
		t.Fatalf("expected the dispatch to succeed, got %v", err)
	}
	if len(launcher.requests) != 1 {
		t.Fatalf("expected exactly one recorded launch, got %d", len(launcher.requests))
	}
	if !reflect.DeepEqual(launcher.requests[0].Identity, guard.ProcessIdentitySpec{}) {
		t.Fatalf("a zero process identity must record a zero launch identity, got %+v", launcher.requests[0].Identity)
	}
}

// p123IdentityErrorChain concatenates the Error() text of err and every error it
// unwraps to, so a test can inspect the underlying refusal behind the redacted
// outer message.
func p123IdentityErrorChain(err error) string {
	var parts []string
	for current := err; current != nil; current = errors.Unwrap(current) {
		parts = append(parts, current.Error())
	}
	return strings.Join(parts, "\n")
}

// TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows pins T-L1: a
// restricted-identity launch starts through the pinned CLI launcher and keeps its
// stdout pipe. The no-file-write cmd.exe echo is used because a restricted token
// cannot rely on writing user temp files (P115).
//
// The echo output alone does NOT prove the token shape (an operator spawn echoes
// the same text): identity discrimination is pinned by
// TestP123PinnedCLILauncherAppliesTheLaunchIdentity and the P115 guard tests.
func TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the restricted-identity launcher spawn is exercised on Windows only")
	}
	comspec := strings.TrimSpace(os.Getenv("ComSpec"))
	if comspec == "" {
		comspec = "cmd.exe"
	}
	const (
		version = "p123-vtest"
		output  = "restricted-ok"
	)
	runRoot := t.TempDir()
	store := replayStoreForRunRoot(t, runRoot)
	launcher, err := NewAgentRunnerPinnedCLILauncher(AgentRunnerPinnedCLIConfig{
		Executable:   comspec,
		Version:      version,
		VersionArgs:  []string{"/c", "echo", version},
		RunArgs:      []string{"/c", "echo", output},
		CheckTimeout: 10 * time.Second,
		Grace:        500 * time.Millisecond,
	}, store)
	if err != nil {
		t.Fatal(err)
	}
	launch := agentRunnerPinnedCLIRequest(t.TempDir())
	launch.Identity = guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}
	result, err := launcher.StartAgentRunnerProcess(context.Background(), launch)
	if err != nil {
		t.Fatalf("a restricted-identity launch must start through the pinned CLI launcher: %v", err)
	}
	stopped := false
	t.Cleanup(func() {
		if !stopped {
			_, _ = launcher.StopAgentRunnerProcess(context.Background(), result.LaunchID)
		}
	})
	identity, err := decodeAgentRunnerProcessID(result.ProcessID)
	if err != nil {
		t.Fatal(err)
	}
	// Wait for the short-lived echo through the launcher's bounded managed wait:
	// it confirms the natural exit, drains the stdout copy and releases the native
	// process handles before the launch is retired and the log is read.
	const waitTimeout = 10 * time.Second
	waitCtx, cancelWait := context.WithTimeout(context.Background(), waitTimeout)
	watch, processResult, waitErr := launcher.WaitAgentRunnerProcess(waitCtx, result.LaunchID, launch.RequestID, waitTimeout)
	cancelWait()
	if waitErr != nil {
		t.Fatalf("waiting for the restricted-identity echo failed: %v", waitErr)
	}
	if watch.TimedOut {
		t.Fatalf("the restricted-identity echo hit the wait timeout: %+v", watch)
	}
	if watch.Err != nil {
		t.Fatalf("the restricted-identity echo must exit naturally, got watch error %v", watch.Err)
	}
	if !processResult.Started || processResult.ExitCode != 0 {
		t.Fatalf("the restricted-identity echo must exit naturally with code 0, got %+v", processResult)
	}
	if processResult.Termination != nil {
		t.Fatalf("a natural exit must not carry a termination proof, got %+v", processResult.Termination)
	}
	proof, stopErr := launcher.StopAgentRunnerProcess(context.Background(), result.LaunchID)
	if stopErr != nil {
		t.Fatalf("retiring the restricted-identity launch failed: %v", stopErr)
	}
	stopped = true
	if proof.Outcome != "stopped" {
		t.Fatalf("the launch must retire with a proven stop, got %+v", proof)
	}
	if launcher.registry.len() != 0 {
		t.Fatalf("a stopped launch must release its handle: %d", launcher.registry.len())
	}
	evidenceDir := agentRunnerPinnedCLIEvidenceDir(t, store)
	stdout, readErr := os.ReadFile(filepath.Join(evidenceDir, agentRunnerLogsDirectoryName, agentRunnerStdoutFileName))
	if readErr != nil {
		t.Fatalf("read the stdout log: %v", readErr)
	}
	if !strings.Contains(string(stdout), output) {
		t.Fatalf("the restricted-identity stdout log = %q, want it to contain %q", string(stdout), output)
	}
	if alive, aliveErr := guard.ProcessAlive(identity); aliveErr == nil && alive {
		t.Fatal("the process must be gone after the launch is retired")
	}
}

// TestP123PinnedCLILauncherAppliesTheLaunchIdentity pins T-L2: the launcher hands
// the launch identity to guard at the spawn boundary. A dedicated identity naming
// a qualified account is refused by the platform identity derivation itself with
// guard.ErrSpawnOwnership (through the existing redacted wrapper), before any
// credential is read or any process is created, with no fallback to the operator
// token.
//
// Discrimination: if the launcher dropped launch.Identity, the child would start
// under the operator token and this test would fail. If a process-creation failure
// or the OnSpawn hook were mistaken for an identity refusal, the unwrapped-chain
// assertions would fail instead of accepting the shared sentinel. The version
// precheck stays on the current identity and succeeds on both Windows and Linux.
func TestP123PinnedCLILauncherAppliesTheLaunchIdentity(t *testing.T) {
	if runtime.GOOS != "windows" && runtime.GOOS != "linux" {
		t.Skipf("the dedicated identity refusal is pinned on Windows and Linux only, not %s", runtime.GOOS)
	}
	runRoot := t.TempDir()
	store := replayStoreForRunRoot(t, runRoot)
	launcher, err := NewAgentRunnerPinnedCLILauncher(agentRunnerPinnedCLIConfig(""), store)
	if err != nil {
		t.Fatal(err)
	}
	launch := agentRunnerPinnedCLIRequest(t.TempDir())
	launch.Identity = guard.ProcessIdentitySpec{
		Kind: guard.IdentityDedicated,
		// A qualified account is refused by deriveDedicatedToken before any
		// credential access on Windows (local short-name rule), and the whole
		// dedicated kind is refused on Linux as unsupported.
		Account: `p123-probe\qualified`,
	}
	result, err := launcher.StartAgentRunnerProcess(context.Background(), launch)
	if err == nil {
		// The launcher dropped the identity and fell back to the operator token.
		_, _ = launcher.StopAgentRunnerProcess(context.Background(), result.LaunchID)
		t.Fatal("a dedicated identity that cannot be derived must never launch under the operator token")
	}
	if !errors.Is(err, guard.ErrSpawnOwnership) {
		t.Fatalf("the refused spawn must keep errors.Is(guard.ErrSpawnOwnership), got %v", err)
	}
	const wantRedacted = "the pinned executable could not be started"
	if err.Error() != wantRedacted {
		t.Fatalf("the refusal must stay redacted to %q, got %q", wantRedacted, err.Error())
	}
	// The shared sentinel alone cannot tell an identity-derivation refusal apart
	// from an OnSpawn failure after an operator-token process was created. The
	// whole unwrapped chain must carry the platform identity refusal and never the
	// OnSpawn hook wrapper.
	chainText := p123IdentityErrorChain(err)
	if strings.Contains(chainText, "on spawn hook:") {
		t.Fatalf("the refusal must come from identity derivation, not the OnSpawn hook: %s", chainText)
	}
	switch runtime.GOOS {
	case "windows":
		if !strings.Contains(chainText, "must be a local short name") {
			t.Fatalf("the Windows refusal must be the local short-name identity refusal, got chain: %s", chainText)
		}
	case "linux":
		if !strings.Contains(chainText, "unsupported on this platform") || !strings.Contains(chainText, string(guard.IdentityDedicated)) {
			t.Fatalf("the Linux refusal must be the unsupported dedicated identity refusal, got chain: %s", chainText)
		}
	}
	if result.LaunchID != "" || result.ProcessID != "" {
		t.Fatalf("a refused spawn must not return a launch result, got %+v", result)
	}
	if launcher.registry.len() != 0 {
		t.Fatalf("a refused spawn must not register a handle, got %d", launcher.registry.len())
	}
	if _, live := launcher.registry.live(); live {
		t.Fatal("a refused spawn must not leave a live launch")
	}
	if _, statErr := os.Stat(filepath.Join(store.RunRoot(), managedProcessIdentityFileName)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a refused spawn must not publish a process identity mirror: %v", statErr)
	}
}
