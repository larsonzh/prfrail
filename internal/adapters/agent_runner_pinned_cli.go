package adapters

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/larsonzh/prfrail/internal/chain"
	"github.com/larsonzh/prfrail/internal/evidence"
	"github.com/larsonzh/prfrail/internal/guard"
)

var (
	// A6 pinned CLI launcher errors.
	//
	// ErrAgentRunnerLaunchVersion reports a pinned CLI whose version does not
	// match the pin. Nothing is spawned in that case.
	ErrAgentRunnerLaunchVersion = errors.New("AgentRunner pinned CLI version mismatch")
	// ErrInvalidAgentRunnerLauncher reports an unusable launcher configuration.
	ErrInvalidAgentRunnerLauncher = errors.New("AgentRunner launcher invalid")
	// ErrAgentRunnerLaunchConflict reports a second launch while another one is
	// still live in the same run root. The durable identity mirror is unique per
	// run root, so a second launch would overwrite it and strip the live process of
	// the identity an operator stop needs.
	ErrAgentRunnerLaunchConflict = errors.New("AgentRunner launch conflict")
	// ErrAgentRunnerLaunchUnsettled reports a run whose own terminal
	// reconciliation did not finish inside the settle bound. Its process result is
	// then a placeholder rather than a fact, so the caller must degrade the outcome.
	ErrAgentRunnerLaunchUnsettled = errors.New("AgentRunner launch unsettled")
)

// redactedLaunchFailure reports a refused spawn without echoing what guard's OS
// error chain carries: the executable (argv[0]) on a resolution or exec failure,
// and the launch directory on a failed working-directory change. The text is a
// fixed classification, while Unwrap preserves the original chain, so errors.Is
// and errors.As observe exactly the error guard returned.
type redactedLaunchFailure struct {
	err error
}

// Error reports the fixed classification. The wrapped error is never printed.
func (failure redactedLaunchFailure) Error() string {
	return "the pinned executable could not be started"
}

// Unwrap returns the original guard error unchanged.
func (failure redactedLaunchFailure) Unwrap() error { return failure.err }

// agentRunnerEvidenceDirEnvVar tells the pinned CLI where its evidence artifacts
// belong. Redirecting them into the evidence directory keeps the isolated
// workspace a clean candidate output tree, so the manifest and diff only cover
// what the run actually produced.
const agentRunnerEvidenceDirEnvVar = "PROOFRAIL_EVIDENCE_DIR"

// AgentRunnerEvidenceDirEnvVar is the exported name of the evidence-directory
// environment variable. The assembly layer freezes the child environment key set
// of its spawn template (AgentRunnerFrozenSpawn.EnvKeys) and must include this key
// without duplicating the literal.
const AgentRunnerEvidenceDirEnvVar = agentRunnerEvidenceDirEnvVar

// agentRunnerLaunchSlotFreshness bounds how long a launch slot is treated as
// owned without proof. Inside the window a claimed slot may belong to a launch
// that is still publishing its identity, so it is never taken over; after it, an
// unexaminable or dead identity mirror proves the owner is gone and the slot may
// be reused.
const agentRunnerLaunchSlotFreshness = 10 * time.Second

// AgentRunnerFrozenSpawn is the spawn template the assembly freezes before any
// launch: the executable, the run argv, the closed set of child environment keys
// and the stop grace one launch must observe. The zero value means "not frozen"
// (the compatibility path every caller that does not pin a template keeps): when
// frozen, StartAgentRunnerProcess compares the effective spawn against it element
// by element and refuses a mismatch with zero artifacts.
//
// EnvKeys is the closed key set, not a value set: the values are resolved at
// spawn time (inherited environment or the request's own), and only their names
// are frozen.
type AgentRunnerFrozenSpawn struct {
	Executable string
	Args       []string
	EnvKeys    []string
	Grace      time.Duration
}

// frozen reports whether the template pins anything. A template that pins no
// executable, no argv and no env key is the zero value and keeps the pre-freeze
// spawn path byte for byte.
func (frozen AgentRunnerFrozenSpawn) frozen() bool {
	return strings.TrimSpace(frozen.Executable) != "" || len(frozen.Args) > 0 || len(frozen.EnvKeys) > 0
}

// AgentRunnerPinnedCLIConfig pins the offline CLI one launcher may run. A6 runs
// only the deterministic stub: the launcher refuses a request that names another
// executable, so a caller cannot bypass the pin.
type AgentRunnerPinnedCLIConfig struct {
	Executable   string
	Version      string
	VersionArgs  []string
	RunArgs      []string
	EnvAllow     []string
	CheckTimeout time.Duration
	Grace        time.Duration
	// FrozenSpawn is the assembly-frozen spawn template. The zero value keeps the
	// compatibility path (no reconciliation).
	FrozenSpawn AgentRunnerFrozenSpawn
	// IdentityLease is the run-level BORROWED managed identity lease
	// (CONTRACTS.md A4 single lease, P127 r2 finding 1). It is passed to guard
	// unconditionally: a current identity paired with a configured lease is
	// refused by guard (fail-closed) instead of the launch silently dropping the
	// lease. The launcher never closes it: the run assembly owns and closes the
	// lease. The lease is opaque and can only be produced by guard's derivation,
	// so its binding fields prove the same-source derivation.
	IdentityLease *guard.ManagedIdentityLease
}

// AgentRunnerPinnedCLILauncher implements chain.AgentRunnerLauncher for the
// offline slice: version precheck, single spawn, log artifacts, durable process
// identity and the stop entry. It never writes chain state or policy, and it
// returns an error only when nothing is left running.
type AgentRunnerPinnedCLILauncher struct {
	config   AgentRunnerPinnedCLIConfig
	store    *AgentRunnerReplayStore
	registry *agentRunnerProcessRegistry
}

var _ chain.AgentRunnerLauncher = (*AgentRunnerPinnedCLILauncher)(nil)

func NewAgentRunnerPinnedCLILauncher(config AgentRunnerPinnedCLIConfig, store *AgentRunnerReplayStore) (*AgentRunnerPinnedCLILauncher, error) {
	if strings.TrimSpace(config.Executable) == "" || strings.TrimSpace(config.Version) == "" {
		return nil, fmt.Errorf("%w: executable and version are required", ErrInvalidAgentRunnerLauncher)
	}
	if store == nil || strings.TrimSpace(store.RunRoot()) == "" {
		return nil, fmt.Errorf("%w: a replay store bound to a run root is required", ErrInvalidAgentRunnerLauncher)
	}
	if config.CheckTimeout <= 0 {
		config.CheckTimeout = 5 * time.Second
	}
	if config.Grace <= 0 {
		config.Grace = 2 * time.Second
	}
	return &AgentRunnerPinnedCLILauncher{config: config, store: store, registry: newAgentRunnerProcessRegistry()}, nil
}

// StartAgentRunnerProcess prechecks the pinned version, spawns exactly one
// process, persists its identity mirror and returns the opaque process id. If the
// identity cannot be published the spawn is stopped again, so the caller never
// receives a result it cannot stop.
func (launcher *AgentRunnerPinnedCLILauncher) StartAgentRunnerProcess(ctx context.Context, launch chain.AgentRunnerLaunchRequest) (chain.AgentRunnerLaunchResult, error) {
	if launcher == nil {
		return chain.AgentRunnerLaunchResult{}, fmt.Errorf("%w: nil launcher", ErrInvalidAgentRunnerLauncher)
	}
	if err := ctx.Err(); err != nil {
		return chain.AgentRunnerLaunchResult{}, err
	}
	if !evidence.ValidID(launch.RequestID) {
		return chain.AgentRunnerLaunchResult{}, fmt.Errorf("%w: invalid requestId", ErrInvalidAgentRunnerLauncher)
	}
	if command := strings.TrimSpace(launch.Command); command != "" && command != launcher.config.Executable {
		// The request command is the executable component of the launched argv, so
		// the refusal states the mismatch without printing either path: an argv
		// literal must never reach an error text that a run log records.
		return chain.AgentRunnerLaunchResult{}, fmt.Errorf("%w: the request executable differs from the pinned executable", ErrInvalidAgentRunnerLauncher)
	}
	workspaceRoot := strings.TrimSpace(launch.WorkspaceRoot)
	if workspaceRoot == "" {
		workspaceRoot = strings.TrimSpace(launch.Dir)
	}
	if workspaceRoot == "" {
		return chain.AgentRunnerLaunchResult{}, fmt.Errorf("%w: a workspace root is required", ErrInvalidAgentRunnerLauncher)
	}
	launchID, err := agentRunnerLaunchID(launch.RequestID)
	if err != nil {
		return chain.AgentRunnerLaunchResult{}, err
	}
	// Exclusivity comes first: creating the log artifacts truncates them and writing
	// the mirror replaces the durable identity, so neither may happen while another
	// launch is still live in this run root. The slot is claimed atomically, so two
	// concurrent Starts cannot both pass a check and then both spawn.
	if liveID, live := launcher.registry.live(); live {
		if liveID == launchID {
			return chain.AgentRunnerLaunchResult{}, fmt.Errorf("%w: launch %s", ErrAgentRunnerProcessDuplicate, launchID)
		}
		return chain.AgentRunnerLaunchResult{}, fmt.Errorf("%w: launch %s is still live", ErrAgentRunnerLaunchConflict, liveID)
	}
	// The run's grace comes from the request when it names one, so a caller can
	// tighten the stop bound without a second configuration path.
	grace := launcher.config.Grace
	if launch.Grace > 0 {
		grace = launch.Grace
	}
	// The effective child environment is snapshotted exactly once, here, and the
	// same slice feeds both the frozen-template reconciliation and the spawn. Two
	// reads (one for each) would leave a window in which a key that entered
	// os.Environ() between them could escape the frozen closed set and still reach
	// the child, which is exactly what the template exists to prevent.
	effectiveEnv := launcher.childEnv(launch.Env)
	// The frozen template is reconciled before anything observable happens: no
	// version precheck process, no launch slot, no log artifact and no spawn. A
	// mismatch therefore leaves the run root exactly as it was and the slot free
	// for the next launch (design section 2.6).
	if err := launcher.reconcileFrozenSpawn(launch, grace, effectiveEnv); err != nil {
		return chain.AgentRunnerLaunchResult{}, err
	}
	if err := launcher.checkPinnedVersion(ctx); err != nil {
		return chain.AgentRunnerLaunchResult{}, err
	}
	// The slot is claimed only now, after the precheck: the claim has to cover the
	// window between taking the run root and publishing the identity, and that window
	// must not include the precheck's own budget, which a caller may configure far
	// beyond the freshness of a claimed slot.
	//
	// A crashed start leaves a durable starting marker behind. Recovering it before
	// the slot is claimed is what lets the slot that start left behind be released
	// immediately, instead of blocking this launch until the freshness window has
	// passed (design section 2 Q3).
	if _, err := launcher.RecoverStarting(ctx); err != nil {
		return chain.AgentRunnerLaunchResult{}, err
	}
	slotToken, err := launcher.claimLaunchSlot(launchID)
	if err != nil {
		return chain.AgentRunnerLaunchResult{}, err
	}
	// Every failure below must release the slot again, otherwise a refused launch
	// would lock the run root for the rest of the process.
	claimed := true
	defer func() {
		if claimed {
			launcher.releaseLaunchSlot(slotToken)
		}
	}()
	evidenceDir, err := launcher.store.RunEvidenceDir(launch.RequestID)
	if err != nil {
		return chain.AgentRunnerLaunchResult{}, err
	}
	logsDirectory := filepath.Join(evidenceDir, agentRunnerLogsDirectoryName)
	if err := os.MkdirAll(logsDirectory, 0o755); err != nil {
		return chain.AgentRunnerLaunchResult{}, fmt.Errorf("%w: create %s: %v", ErrInvalidAgentRunnerLauncher, logsDirectory, err)
	}
	stdout, err := os.Create(filepath.Join(logsDirectory, agentRunnerStdoutFileName))
	if err != nil {
		return chain.AgentRunnerLaunchResult{}, fmt.Errorf("%w: create stdout log: %v", ErrInvalidAgentRunnerLauncher, err)
	}
	stderr, err := os.Create(filepath.Join(logsDirectory, agentRunnerStderrFileName))
	if err != nil {
		_ = stdout.Close()
		return chain.AgentRunnerLaunchResult{}, fmt.Errorf("%w: create stderr log: %v", ErrInvalidAgentRunnerLauncher, err)
	}
	args := launch.Args
	if len(args) == 0 {
		args = launcher.config.RunArgs
	}
	// The effective argv is derived exactly once, here: the same slice is handed to
	// the spawn below and summarized for the redacted report, so the recorded
	// summary can never describe an argv other than the spawned one.
	spawnArgvDigest, spawnArgvTokenCount, spawnArgvBytes, err := newAgentRunnerLaunchArgvSummary(launcher.config.Executable, args)
	if err != nil {
		_ = stdout.Close()
		_ = stderr.Close()
		return chain.AgentRunnerLaunchResult{}, err
	}
	// The spawn is registered in its starting phase from inside the OnSpawn hook:
	// guard calls it after the process exists with a complete identity and before
	// it may run, which is the only moment where a durable marker can honestly say
	// "a start is in flight" (design section 2 Q1).
	var startingHandle *agentRunnerProcessHandle
	onSpawn := func(hookCtx context.Context, identity guard.ProcessIdentity) error {
		if hookErr := hookCtx.Err(); hookErr != nil {
			return hookErr
		}
		if _, identityErr := agentRunnerProcessID(identity); identityErr != nil {
			return identityErr
		}
		claim, markerErr := writeAgentRunnerStartingMarker(launcher.store.RunRoot(), newAgentRunnerStartingMarker(launchID, launch.RequestID, identity))
		if markerErr != nil {
			return markerErr
		}
		handle := &agentRunnerProcessHandle{
			launchID:       launchID,
			requestID:      launch.RequestID,
			phase:          agentRunnerProcessStarting,
			identity:       identity,
			grace:          grace,
			startingMarker: claim,
			slotToken:      slotToken,
		}
		if registerErr := launcher.registry.register(handle); registerErr != nil {
			// The hook owns the durable record it wrote, so it is removed again before
			// the guard rolls the spawn back.
			_ = claim.release()
			return registerErr
		}
		startingHandle = handle
		return nil
	}
	// A4: the run-level lease is passed through unchanged. A configured lease
	// paired with a current identity is refused by guard (fail-closed) instead of
	// being silently dropped here; an unconfigured lease stays nil.
	identityLease := launcher.config.IdentityLease
	process, err := guard.StartManaged(ctx, guard.ProcessSpec{
		Command: launcher.config.Executable,
		Args:    append([]string(nil), args...),
		Dir:     launch.Dir,
		// The same snapshot the reconciliation judged: the child cannot see an env
		// key the frozen template never declared.
		Env:     append(append([]string(nil), effectiveEnv...), agentRunnerEvidenceDirEnvVar+"="+evidenceDir),
		Stdout:  stdout,
		Stderr:  stderr,
		OnSpawn: onSpawn,
		// The launch identity is carried through every hop and applied unchanged;
		// guard owns validation and never falls back to the operator token.
		Identity:      copyAgentRunnerProcessIdentity(launch.Identity),
		IdentityLease: identityLease,
	})
	if err != nil {
		// guard guarantees nothing is running when it returns an error.
		launcher.discardStartingLaunch(launchID)
		_ = stdout.Close()
		_ = stderr.Close()
		// The start error is an OS error chain whose text names the executable
		// (argv[0]) and, for a failed working-directory change, the launch
		// directory. The failure is reported with a fixed classification instead;
		// Unwrap keeps errors.Is / errors.As exactly as guard left them.
		return chain.AgentRunnerLaunchResult{}, redactedLaunchFailure{err: err}
	}
	processID, err := agentRunnerProcessID(process.Identity())
	if err != nil {
		proof, stopErr := stopSpawnedProcess(process, grace)
		launcher.discardStartingLaunch(launchID)
		_ = stdout.Close()
		_ = stderr.Close()
		return chain.AgentRunnerLaunchResult{}, fmt.Errorf("%w: %v (%s)", ErrAgentRunnerLaunchIdentityUnproven, err, describeAgentRunnerSpawnStop(proof, stopErr))
	}
	if err := agentRunnerIdentityMirrorWriter(launcher.store.RunRoot(), process.Identity()); err != nil {
		// Without the durable identity an operator stop cannot find the process, so
		// the spawn is stopped again instead of being reported as started.
		proof, stopErr := stopSpawnedProcess(process, grace)
		launcher.discardStartingLaunch(launchID)
		_ = stdout.Close()
		_ = stderr.Close()
		return chain.AgentRunnerLaunchResult{}, fmt.Errorf("%w: %v (%s)", ErrAgentRunnerLaunchIdentityUnproven, err, describeAgentRunnerSpawnStop(proof, stopErr))
	}
	startedAt := time.Now().UTC()
	handle := startingHandle
	if handle == nil {
		// The hook always publishes the starting handle, so a launch without one has
		// no provable spawn phase and must not be reported as started.
		proof, stopErr := stopSpawnedProcess(process, grace)
		_ = stdout.Close()
		_ = stderr.Close()
		return chain.AgentRunnerLaunchResult{}, fmt.Errorf("%w: the starting phase was not published (%s)", ErrAgentRunnerProcessIdentity, describeAgentRunnerSpawnStop(proof, stopErr))
	}
	handle.process = process
	handle.startedAt = startedAt
	handle.logs = []*os.File{stdout, stderr}
	// The process is resumed and its durable identity is published, so the launch
	// may leave the starting phase.
	if advanceErr := launcher.registry.advance(launchID, agentRunnerProcessRunning); advanceErr != nil {
		proof, stopErr := stopSpawnedProcess(process, grace)
		launcher.discardStartingLaunch(launchID)
		handle.closeLogs()
		return chain.AgentRunnerLaunchResult{}, fmt.Errorf("%w: %v (%s)", advanceErr, stopErr, describeAgentRunnerSpawnStop(proof, stopErr))
	}
	handle.closeStartingMarker()
	// The launch owns the slot until it is retired, so the deferred release must not
	// fire for a successful start.
	claimed = false
	// The summary is reported as a complete, presence-carrying triple: this
	// launcher always derives all three values from the effective argv it spawned,
	// so none of the pointers is left nil on the success path.
	return chain.AgentRunnerLaunchResult{
		LaunchID:            launchID,
		ProcessID:           processID,
		StartedAt:           startedAt,
		SpawnArgvDigest:     &spawnArgvDigest,
		SpawnArgvTokenCount: &spawnArgvTokenCount,
		SpawnArgvBytes:      &spawnArgvBytes,
	}, nil
}

// StopAgentRunnerProcess stops one launch through its durable identity, which is
// the same mechanism the operator stop path uses. A process that already exited
// is reported as already-stopped instead of failing on a stale handle, and a live
// one is stopped by the reviewed platform stop. It always retires the launch, so
// the log artifacts are closed by the time the caller reads them.
func (launcher *AgentRunnerPinnedCLILauncher) StopAgentRunnerProcess(ctx context.Context, launchID string) (guard.TerminationEvidence, error) {
	if launcher == nil {
		return guard.TerminationEvidence{}, fmt.Errorf("%w: nil launcher", ErrInvalidAgentRunnerLauncher)
	}
	identity, err := launcher.stopIdentity(launchID)
	if err != nil {
		// The launch is retired even when the identity cannot be resolved: leaving the
		// handle behind would keep the run root claimed with no way to release it.
		launcher.releaseLaunch(launchID)
		return guard.TerminationEvidence{}, err
	}
	if err := launcher.registry.advance(launchID, agentRunnerProcessStopping); err != nil && !errors.Is(err, ErrAgentRunnerProcessMissing) {
		return guard.TerminationEvidence{}, err
	}
	// The launch may have been started with a tighter grace than the configuration,
	// and the operator path must not be more patient than the run it is stopping.
	proof, stopErr := guard.StopProcessIdentity(ctx, identity, launcher.stopGrace(launchID))
	launcher.releaseLaunch(launchID)
	return proof, stopErr
}

// RecoverStarting reclaims the remains of a spawn whose host died in the starting
// phase (design section 2 Q3, section 4 I3/I5).
//
// The scanning rule is the durable marker plus its exclusive lock, never a clock:
// a held lock means the host that wrote the marker is still alive, so the scan
// refuses; a free lock means the host is gone, because the kernel drops the lock
// when the process dies. What then happens to the process depends on the platform
// anchor (see reclaimStartingProcess):
//
//   - Windows: the job created with the process killed the whole suspended tree
//     together with the host, so there is nothing left to stop;
//   - Linux: an orphan of the crashed host may still be running, so it is adopted
//     through its persisted identity and stopped.
//
// A marker whose pid now names a different process (start-token mismatch) is a
// reused pid: nothing is killed and the identity mirror is kept, so an operator
// stop can still see it - fail closed. The launch slot the crashed start left
// behind is released with the same rename-away protocol a normal release uses, so
// the next launch does not have to wait out the freshness window.
//
// Recovery is idempotent: once the marker is gone a second scan is a no-op.
func (launcher *AgentRunnerPinnedCLILauncher) RecoverStarting(ctx context.Context) (reclaimed bool, err error) {
	if launcher == nil || launcher.store == nil {
		return false, fmt.Errorf("%w: nil launcher", ErrInvalidAgentRunnerLauncher)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	path := startingMarkerPath(launcher.store.RunRoot())
	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// No start was in flight here, which is also the state after a recovery.
			return false, nil
		}
		return false, fmt.Errorf("%w: open the starting marker %s: %v", ErrAgentRunnerLaunchConflict, path, err)
	}
	locked, lockErr := tryLockStartingMarker(file)
	if lockErr != nil {
		_ = file.Close()
		return false, fmt.Errorf("%w: lock the starting marker %s: %v", ErrAgentRunnerLaunchConflict, path, lockErr)
	}
	if !locked {
		// The host that wrote the marker holds its lock, so the marker is current and
		// must be left alone (design section 5 risk 4).
		//
		// This refusal and "no marker at all" cannot be told apart by the caller: both
		// are (false, nil). The reviewed contract pins that signature, so the ambiguity
		// is registered here instead of being papered over with a new sentinel
		// (P41 review F-5, deliberately not changed).
		_ = file.Close()
		return false, nil
	}
	// A free lock proves only that no other host holds a lock on the inode this
	// descriptor names, not that the inode is still the published marker: a competing
	// scan can unlink the path after this open and before the lock is taken, leaving
	// this scan the exclusive lock on an orphaned inode that no longer exists at path.
	// Re-checking the path closes that window, because a marker that is gone has no
	// record left to reclaim (DR13-FIX D2).
	if _, statErr := os.Stat(path); statErr != nil {
		unlockStartingMarker(file)
		_ = file.Close()
		if errors.Is(statErr, os.ErrNotExist) {
			// The locked inode is no longer the marker at path, so this scan owns
			// nothing: the refusal is the same (false, nil) an absent marker reports.
			return false, nil
		}
		return false, fmt.Errorf("%w: inspect the starting marker %s: %v", ErrAgentRunnerLaunchConflict, path, statErr)
	}
	marker, decodeErr := decodeAgentRunnerStartingMarker(file)
	// Ownership gate (DR13-FIX D1). A free lock proves only that no host holds the
	// lock on this inode, never that the process the marker names is gone. A launch
	// this launcher still has registered keeps a live handle - the process was spawned
	// by this very process and only its marker lock was already released by
	// closeStartingMarker - so reclaiming it would kill a child of our own, delete the
	// marker of an in-flight start and steal the launch slot the handle still owns.
	//
	// The invariant is therefore: while the registry holds a handle for
	// marker.LaunchID, RecoverStarting never reclaims that launch - no kill, no marker
	// removal, no slot reclaim. Cross-process crash recovery is unaffected: the
	// registry dies with its host process, so an orphan marker left by a crashed host
	// is never owned here and falls through to the normal liveness decision below.
	if decodeErr == nil {
		if handle, owned := launcher.registry.lookup(marker.LaunchID); owned && handle != nil {
			unlockStartingMarker(file)
			_ = file.Close()
			// A refusal, not a decision: it reports the same (false, nil) as "another
			// host holds the lock" and "no marker" (P41 review F-5, not widened).
			return false, nil
		}
	}
	// Everything that needs the marker's contents happens while the lock is held, so
	// two concurrent scans cannot both act on the same record. The lock is dropped
	// before the cleanup decision, which is exactly why the cleanup re-opens the path
	// and re-proves the record under the lock before removing anything
	// (clearAgentRunnerStartingMarker, review F-1).
	identity := marker.Identity
	usable := decodeErr == nil && identity.PID > 0 && strings.TrimSpace(identity.StartToken) != ""
	alive := false
	reused := false
	if usable {
		aliveState, aliveErr := guard.ProcessAlive(identity)
		if aliveErr != nil {
			// Liveness cannot be decided, so nothing may be killed: fail closed and
			// keep the mirror for the operator stop.
			usable = false
		} else {
			alive = aliveState
			if !alive {
				// A pid that is now held by a different process must never be
				// confused with the dead host's child.
				if current, inspectErr := guard.InspectProcess(identity.PID); inspectErr == nil && current.StartToken != identity.StartToken {
					reused = true
				}
			}
		}
	}
	processReclaimed := false
	var reclaimErr error
	if usable && !reused {
		processReclaimed, reclaimErr = reclaimStartingProcess(ctx, identity, launcher.config.Grace, alive)
	}
	unlockStartingMarker(file)
	_ = file.Close()
	if reclaimErr != nil {
		// The marker stays: the next scan retries, and a launch must not proceed over
		// an orphan it cannot stop.
		return false, fmt.Errorf("%w: reclaim the starting process %d: %v", ErrAgentRunnerLaunchConflict, identity.PID, reclaimErr)
	}
	// decoded records whether the record this scan acted on was readable at all. An
	// unreadable marker has no launch id to match, so it releases the slot through the
	// corrupt-marker path (review F-4) and is only ever cleared while it is still
	// unreadable (review F-1).
	decoded := decodeErr == nil
	if !usable || reused || !processReclaimed {
		// Fail closed: nothing was proven gone, so nothing is killed and the identity
		// mirror stays readable for the operator stop. The marker and the slot it left
		// behind are cleared anyway, so the run root is not blocked forever by a record
		// that can no longer prove anything.
		launcher.reclaimLaunchSlot(marker.LaunchID)
		clearAgentRunnerStartingMarker(path, marker, decoded)
		return false, nil
	}
	launcher.reclaimLaunchSlot(marker.LaunchID)
	removeAgentRunnerProcessIdentityMirror(launcher.store.RunRoot(), identity)
	clearAgentRunnerStartingMarker(path, marker, decoded)
	return true, nil
}

// reclaimLaunchSlot releases the launch slot a crashed start left behind, using the
// rename-away protocol of the normal release: whichever of a release and a reclaim
// renames the slot wins, and only a slot that still names this launch is removed, so
// a reclaim can never delete a slot another launch has just created.
//
// An empty launch id is the corrupt-marker case (review F-4): the record named no
// launch, so the slot cannot be matched by owner. It is still released - otherwise
// the slot keeps the run root blocked for the whole freshness window - but only
// while the durable identity mirror does not name a live process, which is the same
// proof every other reuse of the slot requires.
func (launcher *AgentRunnerPinnedCLILauncher) reclaimLaunchSlot(launchID string) {
	slot := filepath.Join(launcher.store.RunRoot(), managedProcessLaunchSlotFileName)
	staging := slot + ".reclaiming"
	if err := os.Rename(slot, staging); err != nil {
		// Missing, or another release already took it: nothing of ours to remove.
		return
	}
	owner, err := os.ReadFile(staging)
	if err != nil {
		// The owner cannot be examined, so ownership cannot be proven: put it back.
		_ = os.Rename(staging, slot)
		return
	}
	fields := strings.Fields(string(owner))
	if len(fields) == 0 {
		// A slot that names nobody proves nothing about who owns the run root: put it
		// back untouched.
		_ = os.Rename(staging, slot)
		return
	}
	if strings.TrimSpace(launchID) == "" {
		// Corrupt marker: no owner to compare against, so the identity mirror - the
		// durable record of the last launch - decides whether the slot may go.
		if refuseErr := launcher.refuseLiveMirrorProcess(); refuseErr != nil {
			_ = os.Rename(staging, slot)
			return
		}
		_ = os.Remove(staging)
		return
	}
	if fields[0] != launchID {
		// Another launch owns the slot now: put it back untouched.
		_ = os.Rename(staging, slot)
		return
	}
	_ = os.Remove(staging)
}

// startingMarkerClearAttempts bounds how often the cleanup path re-opens the marker
// to take its host lock again. A concurrent scan holds that lock only for the
// bounded decision on the record, so a few attempts cover the overlap; after them
// the marker is left to the next scan, which sees the same evidence.
const startingMarkerClearAttempts = 3

// startingMarkerClearRetryDelay is the pause between those attempts.
const startingMarkerClearRetryDelay = 5 * time.Millisecond

// clearAgentRunnerStartingMarker removes the marker this scan decided on - and only
// that marker (review F-1).
//
// The host lock is dropped before the cleanup, so another host may rename a fresh
// marker into place in between. Removing the path blindly would then destroy the
// marker of a live start (design section 5 risk 4). The path is therefore re-opened,
// the host lock is taken again, and the record is decoded and compared while the
// lock is held: a lock that stays held, or content that no longer matches what this
// scan acted on, means the path holds someone else's record and nothing is removed.
//
// decoded records whether the scanned record was readable. An unreadable marker has
// no content to compare, so it is only cleared while it is still unreadable: a
// record that decodes now was published after the scan and belongs to a new start.
//
// It reports whether the name was removed; a failure is left to the next scan, which
// sees the same evidence and tries again.
func clearAgentRunnerStartingMarker(path string, scanned agentRunnerStartingMarker, decoded bool) bool {
	for attempt := 0; attempt < startingMarkerClearAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(startingMarkerClearRetryDelay)
		}
		file, err := openStartingMarkerForClear(path)
		if err != nil {
			// Already gone, or unreadable: nothing this scan may remove.
			return false
		}
		locked, lockErr := tryLockStartingMarker(file)
		if lockErr != nil {
			_ = file.Close()
			return false
		}
		if !locked {
			// Held by a live host or by a concurrent scan: retry, then leave it be.
			_ = file.Close()
			continue
		}
		current, decodeErr := decodeAgentRunnerStartingMarker(file)
		var matches bool
		if decoded {
			// The record must still be the one this scan decided on.
			matches = decodeErr == nil && current == scanned
		} else {
			// The record must still be unreadable: a record that decodes now was
			// published after the scan and belongs to a new start.
			matches = decodeErr != nil
		}
		if !matches {
			unlockStartingMarker(file)
			_ = file.Close()
			return false
		}
		// The name is removed while the lock is still held, so the removal can only
		// reach the record that was just proven to be this scan's.
		removed := os.Remove(path) == nil
		unlockStartingMarker(file)
		_ = file.Close()
		return removed
	}
	return false
}

// removeAgentRunnerProcessIdentityMirror drops the durable identity of a recovered
// start, but never one that names a different process: that mirror belongs to a
// launch this recovery has no business touching.
func removeAgentRunnerProcessIdentityMirror(runRoot string, identity guard.ProcessIdentity) {
	mirrored, err := loadAgentRunnerProcessIdentityMirror(runRoot)
	if err == nil && mirrored != identity {
		return
	}
	_ = os.Remove(filepath.Join(runRoot, managedProcessIdentityFileName))
}

// refuseLiveMirrorProcess refuses a launch while the durable identity mirror names
// a process that is still running. The mirror is the only identity that survives a
// restart, so this is what keeps one run root to one live launch across processes;
// a mirror naming a dead process is stale and may be replaced.
func (launcher *AgentRunnerPinnedCLILauncher) refuseLiveMirrorProcess() error {
	path := filepath.Join(launcher.store.RunRoot(), managedProcessIdentityFileName)
	// P42 boundary: this existence probe still resolves the path before the mirror
	// read below. The mirror lives in the run root, not in a bound evidence
	// directory, and the slice's replacement list covers postflight artifacts only;
	// the probe decides "nothing was ever published" and any swap it could hide ends
	// in the mirror's own shape and liveness checks. Registered for the follow-up
	// read-path sweep (design section 6).
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// No launch has ever published an identity here, so nothing can be running.
			return nil
		}
		// A mirror that cannot be examined is not proof that nothing is running, so the
		// launch is refused rather than risking a second process in one run root.
		return fmt.Errorf("%w: unreadable identity mirror %s: %v", ErrAgentRunnerLaunchConflict, path, err)
	}
	identity, err := loadAgentRunnerProcessIdentityMirror(launcher.store.RunRoot())
	if err != nil {
		return fmt.Errorf("%w: unreadable identity mirror %s: %v", ErrAgentRunnerLaunchConflict, path, err)
	}
	alive, err := guard.ProcessAlive(identity)
	if err != nil {
		return fmt.Errorf("%w: cannot verify the mirrored process: %v", ErrAgentRunnerLaunchConflict, err)
	}
	if alive {
		return fmt.Errorf("%w: the mirrored process %d is still running", ErrAgentRunnerLaunchConflict, identity.PID)
	}
	return nil
}

// stopIdentity resolves which process one launch id may stop. Stopping has exactly one
// mechanism - the guard's identity stop - with two entry points: the owner of a live
// handle stops through its own identity, and a launcher that holds nothing (a restart
// or an operator side) stops through the persisted identity. No third path exists.
// A foreign or stale launch id may never reach a stranger's process.
func (launcher *AgentRunnerPinnedCLILauncher) stopIdentity(launchID string) (guard.ProcessIdentity, error) {
	if handle, found := launcher.registry.lookup(launchID); found {
		if handle.process != nil {
			return handle.process.Identity(), nil
		}
		if handle.hasSpawnIdentity() {
			// A launch that is still starting has no guard handle yet, but it already
			// carries the captured identity - the same identity its durable marker
			// names - so a stop can reach the process while it is still suspended.
			return handle.identity, nil
		}
	}
	if liveID, live := launcher.registry.live(); live && liveID != launchID {
		return guard.ProcessIdentity{}, fmt.Errorf("%w: this launcher holds %s, not %s", ErrAgentRunnerLaunchConflict, liveID, launchID)
	}
	if err := launcher.refuseForeignSlot(launchID); err != nil {
		return guard.ProcessIdentity{}, err
	}
	return loadAgentRunnerProcessIdentityMirror(launcher.store.RunRoot())
}

// refuseForeignSlot refuses to stop through the mirror unless the request is the one
// the run root currently owns. Without a handle the mirror is the only identity
// available, so ownership has to come from the slot the live launch recorded. A slot
// that cannot be read, or that names nobody, is not proof that nothing runs: a live
// launch always holds its slot, so both fail closed instead of falling through to the
// durable identity.
func (launcher *AgentRunnerPinnedCLILauncher) refuseForeignSlot(launchID string) error {
	slot := filepath.Join(launcher.store.RunRoot(), managedProcessLaunchSlotFileName)
	owner, err := os.ReadFile(slot)
	switch {
	case err == nil:
		fields := strings.Fields(string(owner))
		if len(fields) == 0 {
			return fmt.Errorf("%w: the launch slot %s names no owner", ErrAgentRunnerLaunchConflict, slot)
		}
		if fields[0] != launchID {
			return fmt.Errorf("%w: the run root is owned by %s, not %s", ErrAgentRunnerLaunchConflict, fields[0], launchID)
		}
		return nil
	case errors.Is(err, os.ErrNotExist):
		// No slot at all: the request may only fall back to the mirror when that mirror
		// does not name a live process, because a live launch always holds its slot. An
		// unreadable mirror refuses here too, the same rule the launch path applies.
		return launcher.refuseLiveMirrorProcess()
	default:
		return fmt.Errorf("%w: the launch slot %s cannot be read: %v", ErrAgentRunnerLaunchConflict, slot, err)
	}
}

// releaseLaunch retires one launch: the handle is marked stopped, its log
// artifacts are closed, it is dropped and the launch slot it claimed is released,
// so neither stop path leaves live or claimed state behind.
func (launcher *AgentRunnerPinnedCLILauncher) releaseLaunch(launchID string) {
	if handle, found := launcher.registry.lookup(launchID); found {
		launcher.releaseLaunchSlot(handle.slotToken)
	}
	handle, found := launcher.registry.lookup(launchID)
	if !found {
		return
	}
	_ = launcher.registry.advance(launchID, agentRunnerProcessStopped)
	handle.closeLogs()
	handle.closeStartingMarker()
	launcher.registry.release(launchID)
}

// discardStartingLaunch rolls a launch that never reached the running phase back:
// the durable starting marker is removed and the starting registration dropped, so
// nothing of the failed spawn stays behind. A launch a concurrent stop already
// retired is left alone.
func (launcher *AgentRunnerPinnedCLILauncher) discardStartingLaunch(launchID string) {
	handle, found := launcher.registry.lookup(launchID)
	if !found {
		return
	}
	handle.closeStartingMarker()
	launcher.registry.release(launchID)
}

// claimLaunchSlot takes the durable launch slot of one run root atomically. An
// exclusive create is the only check-and-take that two concurrent Starts, two
// launcher instances or a restart cannot both win. An existing slot is only
// stolen when it is old enough that no launch could still be publishing its
// identity and the identity mirror proves the previous owner is gone; a live or
// unexaminable mirror is never overridden.
func (launcher *AgentRunnerPinnedCLILauncher) claimLaunchSlot(launchID string) (string, error) {
	slot := filepath.Join(launcher.store.RunRoot(), managedProcessLaunchSlotFileName)
	info, statErr := os.Stat(slot)
	switch {
	case errors.Is(statErr, os.ErrNotExist):
		// A free slot is not proof that nothing is running: the identity mirror is the
		// durable record of the last launch, and a live process in it blocks the slot
		// even when the slot file itself is gone.
		if err := launcher.refuseLiveMirrorProcess(); err != nil {
			return "", err
		}
		return launcher.createLaunchSlot(slot, launchID)
	case statErr != nil:
		return "", fmt.Errorf("%w: cannot examine the launch slot %s: %v", ErrAgentRunnerLaunchConflict, slot, statErr)
	case time.Since(info.ModTime()) < agentRunnerLaunchSlotFreshness:
		// A fresh slot may belong to a launch that is still starting: taking it would
		// let two processes run in one run root.
		return "", fmt.Errorf("%w: the launch slot %s was taken %v ago", ErrAgentRunnerLaunchConflict, slot, time.Since(info.ModTime()).Round(time.Millisecond))
	}
	if err := launcher.refuseLiveMirrorProcess(); err != nil {
		return "", err
	}
	if err := os.Remove(slot); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("%w: cannot clear the stale launch slot %s: %v", ErrAgentRunnerLaunchConflict, slot, err)
	}
	return launcher.createLaunchSlot(slot, launchID)
}

// createLaunchSlot performs the exclusive create that actually takes the slot. The
// slot records the launch and a token unique to this claim, so a later release can
// tell its own slot from one another launch has taken in the meantime - even when
// the same launch id is claimed again.
func (launcher *AgentRunnerPinnedCLILauncher) createLaunchSlot(slot, launchID string) (string, error) {
	file, err := os.OpenFile(slot, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			// Another launch won the race between the check and the create.
			return "", fmt.Errorf("%w: another launch claimed %s first", ErrAgentRunnerLaunchConflict, slot)
		}
		return "", fmt.Errorf("%w: cannot claim the launch slot %s: %v", ErrAgentRunnerLaunchConflict, slot, err)
	}
	token := launchID + "\n" + strconv.FormatInt(time.Now().UnixNano(), 36) + "\n"
	if _, err := file.WriteString(token); err != nil {
		_ = file.Close()
		_ = os.Remove(slot)
		return "", fmt.Errorf("%w: cannot record the slot owner in %s: %v", ErrAgentRunnerLaunchConflict, slot, err)
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(slot)
		return "", fmt.Errorf("%w: cannot close the launch slot %s: %v", ErrAgentRunnerLaunchConflict, slot, err)
	}
	return strings.TrimSpace(token), nil
}

// releaseLaunchSlot releases the slot this launch claimed. The slot is first renamed
// aside, which is atomic: whichever of a release and a reclaim renames it wins, so a
// late release can never delete a slot another launch has just created. Only a slot
// whose token still matches this claim is removed; anything else is put back.
func (launcher *AgentRunnerPinnedCLILauncher) releaseLaunchSlot(token string) {
	if strings.TrimSpace(token) == "" {
		return
	}
	slot := filepath.Join(launcher.store.RunRoot(), managedProcessLaunchSlotFileName)
	staging := slot + ".releasing"
	if err := os.Rename(slot, staging); err != nil {
		// Missing, or already taken over by another release: nothing of ours to remove.
		return
	}
	owner, err := os.ReadFile(staging)
	if err != nil || strings.TrimSpace(string(owner)) != token {
		// Another launch owns the slot now: put it back untouched.
		_ = os.Rename(staging, slot)
		return
	}
	_ = os.Remove(staging)
}

// stopGrace resolves the grace bound one launch is stopped with inside this
// process: the launch's own grace when it named one, otherwise the configured
// value. It is deliberately not persisted - the operator stop path keeps its own
// bound - so this only tightens the stop this launcher performs.
func (launcher *AgentRunnerPinnedCLILauncher) stopGrace(launchID string) time.Duration {
	if handle, found := launcher.registry.lookup(launchID); found && handle.grace > 0 {
		return handle.grace
	}
	return launcher.config.Grace
}

// WaitAgentRunnerProcess waits for one live launch under a watchdog. The watchdog
// only bounds the wait: stopping is still owned by the caller's context and the
// guard handle, so a timeout becomes a provable stop instead of an abandon.
func (launcher *AgentRunnerPinnedCLILauncher) WaitAgentRunnerProcess(ctx context.Context, launchID, requestID string, timeout time.Duration) (AgentRunnerWatchResult, guard.ProcessResult, error) {
	if launcher == nil {
		return AgentRunnerWatchResult{}, guard.ProcessResult{}, fmt.Errorf("%w: nil launcher", ErrInvalidAgentRunnerLauncher)
	}
	handle, found := launcher.registry.lookup(launchID)
	if !found {
		return AgentRunnerWatchResult{}, guard.ProcessResult{}, fmt.Errorf("%w: launch %s", ErrAgentRunnerProcessMissing, launchID)
	}
	manager := AgentRunnerTimeoutManager{Timeout: timeout}
	grace := handle.grace
	if grace <= 0 {
		grace = launcher.config.Grace
	}
	// The run side reconciles its own terminal state - the stop proof, the tree
	// verification, the exit status - and the watchdog may decide before that
	// finishes. Reading the process result at that moment would read a placeholder,
	// so the launcher waits for the reconciliation, bounded by the settle bound.
	var result guard.ProcessResult
	done := make(chan guard.ProcessResult, 1)
	callerLive := ctx.Err() == nil
	watch, err := manager.RunWithWatchdog(ctx, requestID, func(childCtx context.Context) error {
		res, runErr := handle.process.Run(childCtx, grace, handle.startedAt)
		done <- res
		return runErr
	})
	if err != nil {
		return AgentRunnerWatchResult{}, result, err
	}
	select {
	case result = <-done:
		return watch, result, nil
	default:
	}
	if !callerLive {
		// The caller was already done, so the watchdog never started the run: there
		// is no reconciliation to wait for.
		return watch, result, nil
	}
	select {
	case result = <-done:
		return watch, result, nil
	case <-time.After(agentRunnerSettleWait(grace)):
		// An unsettled run is not a clean exit: the caller must degrade the outcome
		// instead of trusting a zero-valued process result. The placeholder stop
		// proof keeps it out of the natural-exit branch of the status mapping.
		watch.Err = fmt.Errorf("%w: %v", ErrAgentRunnerLaunchUnsettled, watch.Err)
		unsettled := guard.TerminationEvidence{Outcome: "unknown"}
		return watch, guard.ProcessResult{
			ExitCode:    -1,
			Started:     true,
			StartedAt:   handle.startedAt,
			FinishedAt:  time.Now().UTC(),
			Termination: &unsettled,
		}, nil
	}
}

// agentRunnerSettleWait bounds how long the launcher waits for the run side to
// reconcile its terminal state after the watchdog has decided. It is derived from
// the grace period (which already bounds the stop) plus a small margin, and it is
// capped so a pathological grace cannot turn into a long wait.
func agentRunnerSettleWait(grace time.Duration) time.Duration {
	if grace <= 0 {
		grace = 2 * time.Second
	}
	wait := grace + 500*time.Millisecond
	if limit := 10 * time.Second; wait > limit {
		wait = limit
	}
	return wait
}

// agentRunnerPinnedVersionPrecheckFailure reports a failed version precheck in
// one neutral phrase (P111 S2 N-02). Whether the precheck never started or
// started without proof of completion cannot be decided from the outcome alone:
// the same sentinels and a Started result both appear in shapes that prove
// neither, so a classification asserting either fact would overstate the
// evidence. The operator learns that the precheck did not complete, and the
// stable ErrAgentRunnerLaunchVersion class stays recoverable with errors.Is.
//
// Neither the process result nor the wrapped error is echoed: the executable is
// argv content, so the wrapped OS error would repeat the command name and its
// search path.
//
// This remains the single classification point of the precheck outcome; the
// parameters are kept so a future split can be reintroduced here and nowhere
// else.
func agentRunnerPinnedVersionPrecheckFailure(_ guard.ProcessResult, _ error) error {
	return fmt.Errorf("%w: the version precheck did not complete", ErrAgentRunnerLaunchVersion)
}

// checkPinnedVersion runs the precheck through the reviewed process boundary and
// refuses to spawn the run on any mismatch. The precheck spawn is contained by
// the same mechanism as the run itself, so an unanswered precheck cannot leak a
// process either.
func (launcher *AgentRunnerPinnedCLILauncher) checkPinnedVersion(ctx context.Context) error {
	checkCtx, cancel := context.WithTimeout(ctx, launcher.config.CheckTimeout)
	defer cancel()
	args := launcher.config.VersionArgs
	if len(args) == 0 {
		args = []string{"--print-version"}
	}
	var stdout bytes.Buffer
	result, err := guard.RunManaged(checkCtx, guard.ProcessSpec{
		Command: launcher.config.Executable,
		Args:    append([]string(nil), args...),
		Stdout:  &stdout,
	}, launcher.config.Grace)
	if err != nil {
		return agentRunnerPinnedVersionPrecheckFailure(result, err)
	}
	if result.ExitCode != 0 {
		return fmt.Errorf("%w: the version precheck exited with %d", ErrAgentRunnerLaunchVersion, result.ExitCode)
	}
	if reported := strings.TrimSpace(stdout.String()); reported != launcher.config.Version {
		// The reported version is arbitrary process output: it is classified, never
		// echoed, exactly like the argv it was read from.
		return fmt.Errorf("%w: the pinned executable reported an unexpected version", ErrAgentRunnerLaunchVersion)
	}
	return nil
}

// agentRunnerSpawnDigest reports one side of the frozen-spawn reconciliation as
// the redacted launch-argv digest of {executable, args}. It goes through the
// package's single derivation point, so the refusal names exactly the value a
// launch receipt would record; a canonical encoding failure degrades to a fixed
// marker rather than to a plaintext fallback.
func agentRunnerSpawnDigest(executable string, args []string) string {
	digest, _, _, err := newAgentRunnerLaunchArgvSummary(executable, args)
	if err != nil {
		return "unavailable"
	}
	return digest
}

// reconcileFrozenSpawn compares the effective spawn of one launch against the
// assembly-frozen template. It is the run-side counterpart of the probe's frozen
// invocation: the template is built once at assembly time and copied in, so the
// window between "the assembly decided what to spawn" and "the process exists" no
// longer has a way to change the executable, the argv, the environment key set or
// the stop bound without being refused.
//
// effectiveEnv is the caller's single childEnv snapshot, taken once immediately
// before this call and reused verbatim for the spawn. This function must never
// read the environment itself: a second read would reconcile one view and spawn
// another, and any key that appeared in between would escape the closed set.
//
// The comparison is element by element and fail-closed. A frozen template that
// leaves Grace zero means "the launcher's own default", which is the same value
// the spawn then resolves, so a caller that does not tighten the bound does not
// have to duplicate the launcher's default.
func (launcher *AgentRunnerPinnedCLILauncher) reconcileFrozenSpawn(launch chain.AgentRunnerLaunchRequest, grace time.Duration, effectiveEnv []string) error {
	frozen := launcher.config.FrozenSpawn
	if !frozen.frozen() {
		return nil
	}
	if launcher.config.Executable != frozen.Executable {
		// The executable is the first element of the launched argv, so neither side
		// is printed: the refusal reports the two redacted summaries instead.
		return fmt.Errorf("%w: frozen spawn mismatch: executable digest %s, spawning digest %s",
			ErrInvalidAgentRunnerLauncher,
			agentRunnerSpawnDigest(frozen.Executable, nil),
			agentRunnerSpawnDigest(launcher.config.Executable, nil))
	}
	args := launch.Args
	if len(args) == 0 {
		args = launcher.config.RunArgs
	}
	if !slices.Equal(args, frozen.Args) {
		// An argv token is never printed. Both sides are reported by the same
		// redacted summary the launch receipt records, with the token and byte
		// counts that let an operator tell the two apart.
		frozenDigest, frozenTokens, frozenBytes, frozenErr := newAgentRunnerLaunchArgvSummary(frozen.Executable, frozen.Args)
		spawnDigest, spawnTokens, spawnBytes, spawnErr := newAgentRunnerLaunchArgvSummary(launcher.config.Executable, args)
		if frozenErr != nil || spawnErr != nil {
			return fmt.Errorf("%w: frozen spawn mismatch: argv digest unavailable", ErrInvalidAgentRunnerLauncher)
		}
		return fmt.Errorf("%w: frozen spawn mismatch: args digest %s (%d tokens, %d bytes), spawning digest %s (%d tokens, %d bytes)",
			ErrInvalidAgentRunnerLauncher, frozenDigest, frozenTokens, frozenBytes, spawnDigest, spawnTokens, spawnBytes)
	}
	frozenGrace := frozen.Grace
	if frozenGrace <= 0 {
		frozenGrace = launcher.config.Grace
	}
	if grace != frozenGrace {
		return fmt.Errorf("%w: frozen spawn mismatch: grace %s, spawning %s", ErrInvalidAgentRunnerLauncher, frozenGrace, grace)
	}
	// The frozen key set is a closed set: every key the child can see must have
	// been declared when the template was frozen, and the evidence directory the
	// launcher appends is part of that declaration rather than an exception to it.
	frozenKeys := make(map[string]struct{}, len(frozen.EnvKeys))
	for _, key := range frozen.EnvKeys {
		if name := strings.ToUpper(strings.TrimSpace(key)); name != "" {
			frozenKeys[name] = struct{}{}
		}
	}
	if _, ok := frozenKeys[strings.ToUpper(agentRunnerEvidenceDirEnvVar)]; !ok {
		return fmt.Errorf("%w: frozen spawn mismatch: %s is not a frozen env key", ErrInvalidAgentRunnerLauncher, agentRunnerEvidenceDirEnvVar)
	}
	for _, entry := range effectiveEnv {
		name := entry
		if index := strings.IndexByte(entry, '='); index >= 0 {
			name = entry[:index]
		}
		if strings.TrimSpace(name) == "" {
			// An entry that starts with '=' names no variable (Windows carries the
			// per-drive working directories that way), so it is neither declarable
			// nor an allowlist bypass: it passes through inheritance and is dropped
			// by any allowlist, exactly like before the template existed.
			continue
		}
		if _, ok := frozenKeys[strings.ToUpper(name)]; !ok {
			return fmt.Errorf("%w: frozen spawn mismatch: env key %q is not part of the frozen env keys", ErrInvalidAgentRunnerLauncher, name)
		}
	}
	return nil
}

// childEnv builds the child environment: the request's environment when it names
// one, otherwise the inherited one, always filtered by the allowlist when set.
// The evidence directory is appended by the caller and is never filtered out,
// because the run cannot publish its artifacts without it.
func (launcher *AgentRunnerPinnedCLILauncher) childEnv(requested []string) []string {
	env := requested
	if len(env) == 0 {
		env = os.Environ()
	}
	if len(launcher.config.EnvAllow) == 0 {
		return env
	}
	allowed := make(map[string]struct{}, len(launcher.config.EnvAllow))
	for _, name := range launcher.config.EnvAllow {
		allowed[strings.ToUpper(strings.TrimSpace(name))] = struct{}{}
	}
	filtered := make([]string, 0, len(env))
	for _, entry := range env {
		name := entry
		if index := strings.IndexByte(entry, '='); index >= 0 {
			name = entry[:index]
		}
		if _, ok := allowed[strings.ToUpper(name)]; ok {
			filtered = append(filtered, entry)
		}
	}
	return filtered
}

// stopSpawnedProcess stops a process the launcher already spawned, using a
// context that cannot be cancelled out from under the cleanup.
func stopSpawnedProcess(process *guard.ManagedProcess, grace time.Duration) (guard.TerminationEvidence, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(context.Background()), grace+time.Second)
	defer cancel()
	return process.Terminate(ctx, grace)
}

// describeAgentRunnerSpawnStop reports what happened to a spawn the launcher had
// to abandon, because an operator has to be able to tell "stopped" from
// "possibly still running".
func describeAgentRunnerSpawnStop(proof guard.TerminationEvidence, err error) string {
	if err != nil && proof.Outcome == "" {
		return "spawn stop failed: " + err.Error()
	}
	return "spawn stop outcome: " + proof.Outcome
}

// agentRunnerIdentityMirrorWriter publishes the durable process identity. It is a
// seam so a test can make the publication fail on every platform instead of relying
// on a platform-specific "cannot replace this file" fixture.
var agentRunnerIdentityMirrorWriter = writeAgentRunnerProcessIdentityMirror

// loadAgentRunnerProcessIdentityMirror reads the durable identity an operator
// stop would use. It fails closed on anything a stop would have to guess about.
func loadAgentRunnerProcessIdentityMirror(runRoot string) (guard.ProcessIdentity, error) {
	if strings.TrimSpace(runRoot) == "" {
		return guard.ProcessIdentity{}, fmt.Errorf("%w: empty run root", ErrAgentRunnerProcessIdentity)
	}
	data, err := os.ReadFile(filepath.Join(runRoot, managedProcessIdentityFileName))
	if err != nil {
		return guard.ProcessIdentity{}, fmt.Errorf("%w: %v", ErrAgentRunnerProcessIdentity, err)
	}
	return decodeAgentRunnerProcessID(string(data))
}
