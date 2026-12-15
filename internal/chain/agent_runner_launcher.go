package chain

import (
	"context"
	"time"

	"github.com/larsonzh/prfrail/internal/guard"
)

// AgentRunnerLauncher owns the process start port on the dispatch path.
// The port contract is strict: an implementation returns an error only when no
// process was spawned, and returns a result only when the process was spawned
// and its identity is populated. Callers may replay Start after an error (the
// process was never started) but must never treat a returned result as
// retryable.
type AgentRunnerLauncher interface {
	StartAgentRunnerProcess(ctx context.Context, launch AgentRunnerLaunchRequest) (AgentRunnerLaunchResult, error)
}

// AgentRunnerLaunchRequest carries the immutable launch identity a launcher may
// rely on, plus the additive process parameters A6 introduced: what to run
// (Command/Args/Env), where to run it (Dir, and WorkspaceRoot for the manifest
// capture), and how much grace it gets when it has to be stopped (Grace). The run
// bound is not part of a launch: the caller that waits owns the timeout, so a
// launcher cannot silently disagree with it. Extending these fields never changes
// replay/receipt semantics: a launcher must still return an error only when no
// process was spawned.
type AgentRunnerLaunchRequest struct {
	RequestID string
	RunID     string
	AdapterID string
	// Process parameters (additive, A6).
	Command       string
	Args          []string
	Dir           string
	Env           []string
	Grace         time.Duration
	WorkspaceRoot string
	// Identity is the OS identity the launcher creates the process under. The
	// zero value means the operator's current identity ("current"); it is an
	// additive field and never changes replay or receipt semantics.
	Identity guard.ProcessIdentitySpec
}

// AgentRunnerLaunchResult reports a spawned process. LaunchID must equal the
// launch-intent launchId; ProcessID is an opaque platform process identity.
//
// The SpawnArgv* fields are an additive report of the redacted argv the launcher
// actually spawned (digest, token count, total token bytes). They are pointers so
// presence is explicit: nil means the launcher did not report that field at all
// (a pre-summary or non-production launcher), while a reported empty argv is a
// digest next to two zero counts. A caller must not treat an absent report as a
// launch failure, and must not invent a value for an absent field: the report is
// copied by presence, so a partial report reaches the record validation and is
// refused there rather than being silently completed or dropped.
type AgentRunnerLaunchResult struct {
	LaunchID  string
	ProcessID string
	StartedAt time.Time
	// Spawn argv summary (additive, presence-carrying).
	SpawnArgvDigest     *string
	SpawnArgvTokenCount *int
	SpawnArgvBytes      *int
}
