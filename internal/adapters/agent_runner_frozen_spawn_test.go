package adapters

// P109 S2-ENFORCEMENT-ASSEMBLY -- launcher carriers.
//
// The assembly freezes the spawn template (executable, argv, closed environment
// key set, stop grace) and the launcher reconciles every launch against it. These
// tests pin both directions: a matching template spawns exactly as before, and any
// mismatch refuses with zero artifacts. The last legs pin the child-report write
// mode under real multi-goroutine contention (the process-level half of KL-4).

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/larsonzh/prfrail/internal/chain"
)

// frozenEnvKeysOf derives the frozen key set of an environment entry list: the
// name before '=' for every entry, which is what the reconciliation compares.
func frozenEnvKeysOf(entries []string) []string {
	keys := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := entry
		if index := strings.IndexByte(entry, '='); index >= 0 {
			name = entry[:index]
		}
		keys = append(keys, name)
	}
	return keys
}

// frozenSpawnConfig is a helper config whose frozen template matches the spawn it
// resolves: the executable, its own argv, the inherited environment key set plus
// the evidence directory, and the configured grace.
func frozenSpawnConfig(envKeys []string) AgentRunnerPinnedCLIConfig {
	config := agentRunnerPinnedCLIConfigForMode("run")
	if envKeys == nil {
		envKeys = append(frozenEnvKeysOf(os.Environ()), agentRunnerEvidenceDirEnvVar)
	}
	config.FrozenSpawn = AgentRunnerFrozenSpawn{
		Executable: config.Executable,
		Args:       append([]string(nil), config.RunArgs...),
		EnvKeys:    envKeys,
		Grace:      config.Grace,
	}
	return config
}

// TestAgentRunnerPinnedCLIFrozenSpawnMatchesAndSpawns is A-pos3: a template that
// matches the effective spawn changes nothing - the launch starts, the child writes
// its artifacts and the launch can be retired.
func TestAgentRunnerPinnedCLIFrozenSpawnMatchesAndSpawns(t *testing.T) {
	runRoot := t.TempDir()
	store := replayStoreForRunRoot(t, runRoot)
	launcher, err := NewAgentRunnerPinnedCLILauncher(frozenSpawnConfig(nil), store)
	if err != nil {
		t.Fatalf("a consistent frozen template must construct: %v", err)
	}
	workspace := t.TempDir()
	result, err := launcher.StartAgentRunnerProcess(context.Background(), agentRunnerPinnedCLIRequest(workspace))
	if err != nil {
		t.Fatalf("a matching frozen template must spawn: %v", err)
	}
	// The launch is live: the frozen template changed nothing about the spawn.
	if _, err := launcher.StopAgentRunnerProcess(context.Background(), result.LaunchID); err != nil {
		t.Fatalf("retire the launch: %v", err)
	}
}

// TestAgentRunnerPinnedCLIFrozenSpawnMismatchLeavesTheRunRootClean is A-neg3: one
// token of difference refuses the launch, creates no log artifact, does not hold
// the slot and leaves the run root usable for the next launch.
func TestAgentRunnerPinnedCLIFrozenSpawnMismatchLeavesTheRunRootClean(t *testing.T) {
	runRoot := t.TempDir()
	store := replayStoreForRunRoot(t, runRoot)
	config := frozenSpawnConfig(nil)
	config.FrozenSpawn.Args = append(append([]string(nil), config.FrozenSpawn.Args...), "an-extra-token")
	launcher, err := NewAgentRunnerPinnedCLILauncher(config, store)
	if err != nil {
		t.Fatalf("the frozen template itself is well formed: %v", err)
	}

	_, err = launcher.StartAgentRunnerProcess(context.Background(), agentRunnerPinnedCLIRequest(t.TempDir()))
	if !errors.Is(err, ErrInvalidAgentRunnerLauncher) {
		t.Fatalf("a frozen argv mismatch must be refused by the launcher, got %v", err)
	}
	if !strings.Contains(err.Error(), "frozen spawn mismatch") {
		t.Fatalf("the refusal must name the frozen mismatch, got %v", err)
	}
	evidenceDir := agentRunnerPinnedCLIEvidenceDir(t, store)
	if _, statErr := os.Stat(filepath.Join(evidenceDir, agentRunnerLogsDirectoryName)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a refused launch must create no log artifact (stat err=%v)", statErr)
	}
	if _, statErr := os.Stat(filepath.Join(runRoot, managedProcessLaunchSlotFileName)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a refused launch must not hold the launch slot (stat err=%v)", statErr)
	}
	if _, statErr := os.Stat(filepath.Join(runRoot, managedProcessIdentityFileName)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a refused launch must not publish an identity mirror (stat err=%v)", statErr)
	}

	// The slot is still free: a correctly frozen launcher starts on the same root.
	goodLauncher, err := NewAgentRunnerPinnedCLILauncher(frozenSpawnConfig(nil), store)
	if err != nil {
		t.Fatal(err)
	}
	relaunched, err := goodLauncher.StartAgentRunnerProcess(context.Background(), agentRunnerPinnedCLIRequest(t.TempDir()))
	if err != nil {
		t.Fatalf("a refused launch must leave the run root reusable: %v", err)
	}
	if _, err := goodLauncher.StopAgentRunnerProcess(context.Background(), relaunched.LaunchID); err != nil {
		t.Fatalf("retire the relaunched process: %v", err)
	}
}

// TestAgentRunnerPinnedCLIFrozenSpawnRefusesAnUndeclaredEnvKey pins the closed-set
// half of the template: an inherited key the template never froze is refused, and
// so is a template that forgets the evidence directory.
func TestAgentRunnerPinnedCLIFrozenSpawnRefusesAnUndeclaredEnvKey(t *testing.T) {
	t.Run("inherited key not frozen", func(t *testing.T) {
		runRoot := t.TempDir()
		store := replayStoreForRunRoot(t, runRoot)
		config := frozenSpawnConfig([]string{agentRunnerEvidenceDirEnvVar})
		launcher, err := NewAgentRunnerPinnedCLILauncher(config, store)
		if err != nil {
			t.Fatal(err)
		}
		_, err = launcher.StartAgentRunnerProcess(context.Background(), agentRunnerPinnedCLIRequest(t.TempDir()))
		if !errors.Is(err, ErrInvalidAgentRunnerLauncher) || !strings.Contains(err.Error(), "env key") {
			t.Fatalf("an unfrozen inherited key must be refused, got %v", err)
		}
	})
	t.Run("evidence directory not frozen", func(t *testing.T) {
		runRoot := t.TempDir()
		store := replayStoreForRunRoot(t, runRoot)
		config := frozenSpawnConfig(frozenEnvKeysOf(os.Environ()))
		launcher, err := NewAgentRunnerPinnedCLILauncher(config, store)
		if err != nil {
			t.Fatal(err)
		}
		_, err = launcher.StartAgentRunnerProcess(context.Background(), agentRunnerPinnedCLIRequest(t.TempDir()))
		if !errors.Is(err, ErrInvalidAgentRunnerLauncher) || !strings.Contains(err.Error(), agentRunnerEvidenceDirEnvVar) {
			t.Fatalf("a template without the evidence directory must be refused, got %v", err)
		}
	})
}

// TestAgentRunnerPinnedCLIChildEnvKeepsTheEvidenceDir is A-pos4: with a declared
// allowlist the child sees only the allowed keys, and the evidence directory the
// launcher appends still reaches it - the run could not publish otherwise.
func TestAgentRunnerPinnedCLIChildEnvKeepsTheEvidenceDir(t *testing.T) {
	runRoot := t.TempDir()
	store := replayStoreForRunRoot(t, runRoot)
	config := agentRunnerPinnedCLIConfigForMode("exit")
	config.EnvAllow = []string{"path"}
	config.FrozenSpawn = AgentRunnerFrozenSpawn{
		Executable: config.Executable,
		Args:       append([]string(nil), config.RunArgs...),
		EnvKeys:    []string{"PATH", agentRunnerEvidenceDirEnvVar},
		Grace:      config.Grace,
	}
	launcher, err := NewAgentRunnerPinnedCLILauncher(config, store)
	if err != nil {
		t.Fatal(err)
	}
	request := agentRunnerPinnedCLIRequest(t.TempDir())
	request.Env = []string{"PATH=" + os.Getenv("PATH"), "PROOFRAIL_SECRET=leak"}
	filtered := launcher.childEnv(request.Env)
	if len(filtered) != 1 || filtered[0] != "PATH="+os.Getenv("PATH") {
		t.Fatalf("the allowlist must drop the undeclared key: %v", filtered)
	}
	result, err := launcher.StartAgentRunnerProcess(context.Background(), request)
	if err != nil {
		t.Fatalf("an allowlisted launch must spawn: %v", err)
	}
	evidenceDir := agentRunnerPinnedCLIEvidenceDir(t, store)
	// The helper only finds this directory through PROOFRAIL_EVIDENCE_DIR, so the
	// artifact proves the appended key survived the allowlist.
	waitForAgentRunnerArtifact(t, filepath.Join(evidenceDir, "stub.pid"))
	// The helper already exited, so the launch is only retired (which closes the
	// log artifacts and releases the slot); no platform stop is attempted.
	launcher.releaseLaunch(result.LaunchID)
}

// TestAgentRunnerPinnedCLIChildEnvDropsUndeclaredKeys is A-neg4: a key outside the
// allowlist never reaches the child environment.
func TestAgentRunnerPinnedCLIChildEnvDropsUndeclaredKeys(t *testing.T) {
	launcher, err := NewAgentRunnerPinnedCLILauncher(agentRunnerPinnedCLIConfigForMode("exit"), replayStoreForRunRoot(t, t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	launcher.config.EnvAllow = []string{"PATH"}
	env := launcher.childEnv([]string{"PATH=one", "PROOFRAIL_SECRET=leak", "UNRELATED=two"})
	if len(env) != 1 || env[0] != "PATH=one" {
		t.Fatalf("the overflow keys must be filtered out, got %v", env)
	}
}

// TestAgentRunnerChildReportExclusiveCreateRaceKeepsWholeFacts is the process-level
// KL-4 leg: the prfrail-side writer (exclusive create) races one simulated CLI
// writer per round. Whatever the interleaving, the final report is either the whole
// candidate list or the whole empty fact - never a truncated or half-written mix -
// and a pre-existing list is never truncated by the prfrail side.
func TestAgentRunnerChildReportExclusiveCreateRaceKeepsWholeFacts(t *testing.T) {
	candidate := []byte("4242\n4243\n")
	modes := []struct {
		name string
		flag int
	}{
		{name: "truncate", flag: os.O_WRONLY | os.O_CREATE | os.O_TRUNC},
		{name: "append", flag: os.O_WRONLY | os.O_CREATE | os.O_APPEND},
		{name: "exclusive", flag: os.O_WRONLY | os.O_CREATE | os.O_EXCL},
	}
	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			for round := 0; round < 20; round++ {
				dir := t.TempDir()
				report := filepath.Join(dir, agentRunnerChildPIDReportFileName)
				start := make(chan struct{})
				errs := make(chan error, 8)
				var wait sync.WaitGroup
				for index := 0; index < 4; index++ {
					wait.Add(1)
					go func() {
						defer wait.Done()
						<-start
						if err := writeEmptyAgentRunnerChildPIDReport(dir); err != nil {
							errs <- err
						}
					}()
				}
				wait.Add(1)
				go func() {
					defer wait.Done()
					<-start
					file, err := os.OpenFile(report, mode.flag, 0o600)
					if err != nil {
						// The exclusive-create competitor lost the race: the prfrail
						// side wrote the empty fact first, which is the documented
						// outcome, not a failure.
						if errors.Is(err, os.ErrExist) {
							return
						}
						errs <- err
						return
					}
					defer file.Close()
					if _, err := file.Write(candidate); err != nil {
						errs <- fmt.Errorf("write candidate: %w", err)
					}
				}()
				close(start)
				wait.Wait()
				close(errs)
				for err := range errs {
					t.Fatalf("round %d: %v", round, err)
				}
				raw, err := os.ReadFile(report)
				if err != nil {
					t.Fatalf("round %d: read the report: %v", round, err)
				}
				if len(raw) != 0 && !bytes.Equal(raw, candidate) {
					t.Fatalf("round %d: the report must hold the whole candidate list or nothing, got %q (%d bytes)", round, raw, len(raw))
				}
			}
		})
	}

	// Structural leg: the prfrail-side writer never truncates an existing list,
	// which is what makes the race above safe even when the CLI wrote first.
	dir := t.TempDir()
	report := filepath.Join(dir, agentRunnerChildPIDReportFileName)
	if err := os.WriteFile(report, candidate, 0o600); err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 8; index++ {
		if err := writeEmptyAgentRunnerChildPIDReport(dir); err != nil {
			t.Fatalf("the constant write point must never fail on an existing report: %v", err)
		}
	}
	raw, err := os.ReadFile(report)
	if err != nil || !bytes.Equal(raw, candidate) {
		t.Fatalf("the prfrail writer must never truncate an existing pid list: %q err=%v", raw, err)
	}
}

// TestAgentRunnerPinnedCLIConcurrentStartLeavesNoLoserArtifacts is the slot leg of
// KL-4: one winner spawns, every loser sees only an exclusivity sentinel, and no
// loser leaves a log artifact or an identity mirror of its own.
func TestAgentRunnerPinnedCLIConcurrentStartLeavesNoLoserArtifacts(t *testing.T) {
	runRoot := t.TempDir()
	store := replayStoreForRunRoot(t, runRoot)
	launcher, err := NewAgentRunnerPinnedCLILauncher(agentRunnerPinnedCLIConfigForMode("run"), store)
	if err != nil {
		t.Fatal(err)
	}
	workspace := t.TempDir()
	const contenders = 4
	type outcome struct {
		requestID string
		result    chain.AgentRunnerLaunchResult
		err       error
	}
	start := make(chan struct{})
	outcomes := make(chan outcome, contenders)
	for index := 0; index < contenders; index++ {
		requestID := fmt.Sprintf("request-%02d", index)
		request := agentRunnerPinnedCLIRequest(workspace)
		request.RequestID = requestID
		go func() {
			<-start
			result, startErr := launcher.StartAgentRunnerProcess(context.Background(), request)
			outcomes <- outcome{requestID: requestID, result: result, err: startErr}
		}()
	}
	close(start)
	winners := make([]outcome, 0, 1)
	losers := make([]outcome, 0, contenders-1)
	for index := 0; index < contenders; index++ {
		got := <-outcomes
		if got.err != nil {
			losers = append(losers, got)
			continue
		}
		winners = append(winners, got)
	}
	if len(winners) != 1 {
		t.Fatalf("exactly one contender may win the slot, got %d", len(winners))
	}
	for _, loser := range losers {
		if !errors.Is(loser.err, ErrAgentRunnerLaunchConflict) && !errors.Is(loser.err, ErrAgentRunnerProcessDuplicate) {
			t.Fatalf("a loser may only see the exclusivity sentinels, got %v", loser.err)
		}
		evidenceDir, err := store.RunEvidenceDir(loser.requestID)
		if err != nil {
			t.Fatalf("resolve the loser evidence directory: %v", err)
		}
		if _, statErr := os.Stat(filepath.Join(evidenceDir, agentRunnerLogsDirectoryName)); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("a losing contender must leave no log artifact (stat err=%v)", statErr)
		}
	}
	mirror, err := loadAgentRunnerProcessIdentityMirror(runRoot)
	if err != nil {
		t.Fatalf("the winner must publish its identity mirror: %v", err)
	}
	winnerIdentity, err := decodeAgentRunnerProcessID(winners[0].result.ProcessID)
	if err != nil {
		t.Fatalf("decode the winner process id: %v", err)
	}
	if mirror != winnerIdentity {
		t.Fatalf("the mirror must name the winner process %+v, got %+v", winnerIdentity, mirror)
	}
	if _, err := launcher.StopAgentRunnerProcess(context.Background(), winners[0].result.LaunchID); err != nil {
		t.Fatalf("retire the winning launch: %v", err)
	}
}

// TestAgentRunnerPinnedCLIFrozenSpawnMismatchNeverPrintsTheArgv is the P111 F-1
// leg: the frozen argv mismatch is wrapped into a step error and reaches the run
// log, so the refusal may name the mismatch and the redacted summaries but never
// an argv token. The stable prefix and the summary shape stay asserted so the
// redaction cannot be reached by deleting the diagnosis.
func TestAgentRunnerPinnedCLIFrozenSpawnMismatchNeverPrintsTheArgv(t *testing.T) {
	runRoot := t.TempDir()
	store := replayStoreForRunRoot(t, runRoot)
	launcher, err := NewAgentRunnerPinnedCLILauncher(frozenSpawnConfig(nil), store)
	if err != nil {
		t.Fatalf("the frozen template itself is well formed: %v", err)
	}
	request := agentRunnerPinnedCLIRequest(t.TempDir())
	request.Args = []string{"--spawn-mode", agentRunnerLaunchArgvSentinelToken}

	_, err = launcher.StartAgentRunnerProcess(context.Background(), request)
	if !errors.Is(err, ErrInvalidAgentRunnerLauncher) {
		t.Fatalf("an argv mismatch must be refused by the launcher, got %v", err)
	}
	if !strings.Contains(err.Error(), "frozen spawn mismatch") {
		t.Fatalf("the refusal must keep naming the frozen mismatch, got %v", err)
	}
	if !strings.Contains(err.Error(), "args digest") || !strings.Contains(err.Error(), "tokens") || !strings.Contains(err.Error(), "bytes") {
		t.Fatalf("the refusal must report both redacted summaries with their counts, got %v", err)
	}
	if strings.Contains(err.Error(), agentRunnerLaunchArgvSentinelToken) {
		t.Fatalf("the refusal must never carry an argv token: %v", err)
	}
}

// TestAgentRunnerPinnedCLIFrozenSpawnMismatchNeverPrintsTheExecutable pins the
// executable half: the executable is the first argv element, so the disagreement
// is reported as two digests rather than as two paths.
func TestAgentRunnerPinnedCLIFrozenSpawnMismatchNeverPrintsTheExecutable(t *testing.T) {
	runRoot := t.TempDir()
	store := replayStoreForRunRoot(t, runRoot)
	config := frozenSpawnConfig(nil)
	config.FrozenSpawn.Executable = filepath.Join(t.TempDir(), "SECRET-SENTINEL-EXECUTABLE")
	launcher, err := NewAgentRunnerPinnedCLILauncher(config, store)
	if err != nil {
		t.Fatalf("the frozen template itself is well formed: %v", err)
	}

	_, err = launcher.StartAgentRunnerProcess(context.Background(), agentRunnerPinnedCLIRequest(t.TempDir()))
	if !errors.Is(err, ErrInvalidAgentRunnerLauncher) {
		t.Fatalf("an executable mismatch must be refused by the launcher, got %v", err)
	}
	if !strings.Contains(err.Error(), "frozen spawn mismatch") || !strings.Contains(err.Error(), "executable digest") {
		t.Fatalf("the refusal must keep naming the executable mismatch by digest, got %v", err)
	}
	if strings.Contains(err.Error(), "SECRET-SENTINEL-EXECUTABLE") {
		t.Fatalf("the refusal must never carry the frozen executable path: %v", err)
	}
	if strings.Contains(err.Error(), config.Executable) {
		t.Fatalf("the refusal must never carry the spawning executable path: %v", err)
	}
}

// TestAgentRunnerPinnedCLIFrozenSpawnMismatchNeverPrintsTheEnvValue pins the
// environment half: an undeclared key is named by key (it is not a secret), and
// its value never appears in the refusal.
func TestAgentRunnerPinnedCLIFrozenSpawnMismatchNeverPrintsTheEnvValue(t *testing.T) {
	const (
		key           = "PROOFRAIL_UNFROZEN_SENTINEL"
		valueSentinel = "SECRET-SENTINEL-ENV-VALUE"
	)
	runRoot := t.TempDir()
	store := replayStoreForRunRoot(t, runRoot)
	launcher, err := NewAgentRunnerPinnedCLILauncher(frozenSpawnConfig(nil), store)
	if err != nil {
		t.Fatalf("the frozen template itself is well formed: %v", err)
	}
	request := agentRunnerPinnedCLIRequest(t.TempDir())
	request.Env = []string{key + "=" + valueSentinel}

	_, err = launcher.StartAgentRunnerProcess(context.Background(), request)
	if !errors.Is(err, ErrInvalidAgentRunnerLauncher) {
		t.Fatalf("an undeclared env key must be refused by the launcher, got %v", err)
	}
	if !strings.Contains(err.Error(), "env key") || !strings.Contains(err.Error(), key) {
		t.Fatalf("the refusal must name the undeclared key by name, got %v", err)
	}
	if strings.Contains(err.Error(), valueSentinel) {
		t.Fatalf("the refusal must never carry an env value: %v", err)
	}
}
