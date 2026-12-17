//go:build windows

package adapters

import (
	"context"
	"errors"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/larsonzh/prfrail/internal/guard"
)

func p127Comspec() string {
	comspec := strings.TrimSpace(os.Getenv("ComSpec"))
	if comspec == "" {
		comspec = "cmd.exe"
	}
	return comspec
}

func p127LauncherForToken(t *testing.T, runRoot string, identityLease *guard.ManagedIdentityLease) *AgentRunnerPinnedCLILauncher {
	t.Helper()
	store := replayStoreForRunRoot(t, runRoot)
	const version = "p127-vtest"
	launcher, err := NewAgentRunnerPinnedCLILauncher(AgentRunnerPinnedCLIConfig{
		Executable:    p127Comspec(),
		Version:       version,
		VersionArgs:   []string{"/c", "echo", version},
		RunArgs:       []string{"/c", "echo", "p127-ok"},
		CheckTimeout:  10 * time.Second,
		Grace:         500 * time.Millisecond,
		IdentityLease: identityLease,
	}, store)
	if err != nil {
		t.Fatal(err)
	}
	return launcher
}

// TestP127PinnedCLILauncherIdentityLeasePassThroughWindows pins the two halves of
// the launcher contract: a current identity paired with a configured lease is
// passed through and refused fail-closed by guard (never silently dropped), and a
// non-current identity receives the config lease as-is (a closed lease is passed
// to guard and refuses the spawn instead of being silently dropped).
func TestP127PinnedCLILauncherIdentityLeasePassThroughWindows(t *testing.T) {
	lease, err := guard.DeriveManagedIdentityToken(guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted})
	if err != nil {
		t.Fatalf("derive the restricted lease: %v", err)
	}
	if lease == nil || lease.Handle() == 0 {
		t.Fatal("the restricted lease derivation returned no handle")
	}
	t.Cleanup(func() { guard.CloseManagedIdentityToken(lease) })

	t.Run("current identity passes the lease through and guard refuses", func(t *testing.T) {
		launcher := p127LauncherForToken(t, t.TempDir(), lease)
		launch := agentRunnerPinnedCLIRequest(t.TempDir())
		launch.Identity = guard.ProcessIdentitySpec{}
		result, startErr := launcher.StartAgentRunnerProcess(context.Background(), launch)
		if startErr == nil {
			_, _ = launcher.StopAgentRunnerProcess(context.Background(), result.LaunchID)
			t.Fatal("a current launch with a configured lease must be refused by guard, not silently dropped")
		}
		if !errors.Is(startErr, guard.ErrSpawnOwnership) {
			t.Fatalf("the refusal must wrap guard.ErrSpawnOwnership, got %v", startErr)
		}
		if result.LaunchID != "" || result.ProcessID != "" {
			t.Fatalf("a refused spawn must not return a launch result, got %+v", result)
		}
		if _, probeErr := syscall.Token(lease.Handle()).GetTokenUser(); probeErr != nil {
			t.Fatalf("the borrowed lease handle must stay open after the refusal: %v", probeErr)
		}
	})

	t.Run("restricted identity receives the borrowed lease", func(t *testing.T) {
		launcher := p127LauncherForToken(t, t.TempDir(), lease)
		launch := agentRunnerPinnedCLIRequest(t.TempDir())
		launch.Identity = guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}
		result, startErr := launcher.StartAgentRunnerProcess(context.Background(), launch)
		if startErr != nil {
			t.Fatalf("a restricted launch with a valid borrowed lease must start: %v", startErr)
		}
		const waitTimeout = 10 * time.Second
		waitCtx, cancelWait := context.WithTimeout(context.Background(), waitTimeout)
		watch, _, waitErr := launcher.WaitAgentRunnerProcess(waitCtx, result.LaunchID, launch.RequestID, waitTimeout)
		cancelWait()
		if waitErr != nil || watch.TimedOut || watch.Err != nil {
			t.Fatalf("the restricted launch must exit naturally: wait=%+v err=%v", watch, waitErr)
		}
		if _, stopErr := launcher.StopAgentRunnerProcess(context.Background(), result.LaunchID); stopErr != nil {
			t.Fatalf("retire the restricted launch: %v", stopErr)
		}
		if _, err := syscall.Token(lease.Handle()).GetTokenUser(); err != nil {
			t.Fatalf("the borrowed lease handle must stay open after the launcher returned: %v", err)
		}
	})

	t.Run("restricted identity receives a closed configured lease", func(t *testing.T) {
		closed, err := guard.DeriveManagedIdentityToken(guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted})
		if err != nil {
			t.Fatalf("derive the closed-lease fixture: %v", err)
		}
		guard.CloseManagedIdentityToken(closed)
		launcher := p127LauncherForToken(t, t.TempDir(), closed)
		launch := agentRunnerPinnedCLIRequest(t.TempDir())
		launch.Identity = guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted}
		result, startErr := launcher.StartAgentRunnerProcess(context.Background(), launch)
		if startErr == nil {
			_, _ = launcher.StopAgentRunnerProcess(context.Background(), result.LaunchID)
			t.Fatal("a closed configured lease must reach guard and refuse the spawn; the launcher dropped it")
		}
		if !errors.Is(startErr, guard.ErrSpawnOwnership) {
			t.Fatalf("the closed-lease refusal must wrap guard.ErrSpawnOwnership, got %v", startErr)
		}
		if result.LaunchID != "" || result.ProcessID != "" {
			t.Fatalf("a refused spawn must not return a launch result, got %+v", result)
		}
	})
}
