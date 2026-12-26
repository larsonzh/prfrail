package adapters

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/larsonzh/prfrail/internal/evidence"
)

const replayStoreReadCollisionRetries = 16

var (
	// ErrInvalidAgentRunnerReplayStore reports invalid replay-store construction or usage.
	ErrInvalidAgentRunnerReplayStore = errors.New("invalid AgentRunner replay store")
	// ErrAgentRunnerReplayStoreConvergence reports bounded replay-store rereads that
	// could not truthfully classify the winner after a no-replace collision.
	ErrAgentRunnerReplayStoreConvergence = errors.New("AgentRunner replay store convergence failure")
	// ErrAgentRunnerReplayStoreCorruption reports fail-closed on-disk replay-store corruption.
	ErrAgentRunnerReplayStoreCorruption = errors.New("AgentRunner replay store corruption")
	// ErrAgentRunnerReplayStoreDurabilityUnproven reports a write that cannot
	// prove replay publication durability on the current store instance.
	ErrAgentRunnerReplayStoreDurabilityUnproven = errors.New("AgentRunner replay store publication durability unproven")
)

// PublishDurability describes whether replay publication can be proved durable on
// the current platform implementation after the required post-publish steps.
type PublishDurability string

const (
	// PublishDurabilityProven means the implementation can prove the published
	// directory entry reached the local durability boundary required by contract.
	PublishDurabilityProven PublishDurability = "proven"
	// PublishDurabilityUnproven means publication may be atomically visible but
	// the implementation cannot prove directory-entry durability.
	PublishDurabilityUnproven PublishDurability = "unproven"
)

// AgentRunnerReplayRecordClass names one publication record class of the replay
// store. The set is closed to five names (CONTRACTS.md, record-class coverage
// boundary): request-completion, launch-intent, launch-identity, terminal-intent
// and terminal-closure. C6 evidence covers three of the five (request-completion,
// launch-intent and terminal-intent); launch-identity and terminal-closure have
// no entry, are independently gated, and always refuse until their own evidence
// covers them. No class ever inherits another class's evidence.
type AgentRunnerReplayRecordClass string

const (
	// RecordClassRequestCompletion covers the R and C record files.
	RecordClassRequestCompletion AgentRunnerReplayRecordClass = "request-completion"
	// RecordClassLaunchIntent covers the pre-spawn launch-intent receipt.
	RecordClassLaunchIntent AgentRunnerReplayRecordClass = "launch-intent"
	// RecordClassLaunchIdentity covers the post-spawn process-identity record.
	RecordClassLaunchIdentity AgentRunnerReplayRecordClass = "launch-identity"
	// RecordClassTerminalIntent covers the terminal-intent record.
	RecordClassTerminalIntent AgentRunnerReplayRecordClass = "terminal-intent"
	// RecordClassTerminalClosure covers the terminal-closure record.
	RecordClassTerminalClosure AgentRunnerReplayRecordClass = "terminal-closure"
)

// publicationDurabilityEvidence is one evidence entry of the publication
// durability decision (CONTRACTS.md, publication-durability upgrade conditions).
// A verdict requires all three requirements on the SAME (platform, premise,
// record class) unit and no attributable counterexample.
type publicationDurabilityEvidence struct {
	Platform           string
	Premise            string
	RecordClass        AgentRunnerReplayRecordClass
	InjectionEvidence  bool
	DiscriminatingGate bool
	MechanismEvidence  bool
	Counterexample     bool
}

// publicationDurabilityProductionEvidence is the production evidence set.
//
// The shared declaration is deliberately EMPTY: the default Windows build and
// every Unix build leave it empty, so every (platform, premise, record class)
// resolves to unproven and RecordRequest stays fail-closed. Only the
// `windows && c6slot` build populates it, in
// agent_runner_replay_store_c6_evidence.go: exactly three entries for
// (platform "windows", premise ""), one per covered record class
// (request-completion derived from
// docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/, plus
// launch-intent and terminal-intent derived from
// docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/). The two
// remaining closed-set classes, launch-identity and terminal-closure, have no
// entry and never inherit the intent entries; no platform, premise or class may
// be extrapolated from another.
//
// There is deliberately no registration surface: the resolver is pure and tests
// exercise it through resolvePublicationDurability.
var publicationDurabilityProductionEvidence []publicationDurabilityEvidence

// PublicationDurabilityFor resolves the publication durability of one
// (platform, premise, record class) unit. It is proven ONLY when an evidence entry
// matching the unit satisfies all three requirements (reproducible
// injection/control evidence, discriminating gate, mechanism evidence) and no
// matching entry carries an attributable counterexample. The shared production
// evidence set is empty, so the default Windows build and every Unix build resolve
// unproven on every platform and class; only the windows && c6slot build carries
// the three entries described above. unresolved and disproven both behave as
// unproven at runtime (CONTRACTS.md B1).
func PublicationDurabilityFor(platform, premise string, recordClass AgentRunnerReplayRecordClass) PublishDurability {
	return resolvePublicationDurability(platform, premise, recordClass, publicationDurabilityProductionEvidence)
}

// resolvePublicationDurability is the pure resolver behind PublicationDurabilityFor.
// It carries no global state: a test passes its own evidence slice to exercise the
// falsifiable matrix directly.
func resolvePublicationDurability(platform, premise string, recordClass AgentRunnerReplayRecordClass, evidenceSet []publicationDurabilityEvidence) PublishDurability {
	for _, entry := range evidenceSet {
		if entry.Platform != platform || entry.Premise != premise || entry.RecordClass != recordClass {
			continue
		}
		if entry.Counterexample {
			return PublishDurabilityUnproven
		}
	}
	for _, entry := range evidenceSet {
		if entry.Platform != platform || entry.Premise != premise || entry.RecordClass != recordClass {
			continue
		}
		if entry.InjectionEvidence && entry.DiscriminatingGate && entry.MechanismEvidence {
			return PublishDurabilityProven
		}
	}
	return PublishDurabilityUnproven
}

var (
	replayStoreLoadRequestRecord    = loadRequestRecord
	replayStoreLoadCompletionRecord = loadCompletionRecord
	replayStoreLoadLaunchReceipt    = loadAgentRunnerLaunchReceipt
	replayStoreLoadLaunchIdentity   = loadAgentRunnerLaunchIdentity
	replayStoreLoadTerminalIntent   = loadAgentRunnerTerminalIntent
	replayStoreLoadTerminalClosure  = loadAgentRunnerTerminalClosure
	replayStoreLoadOwnershipRecord  = loadAgentRunnerReplayOwnership
	replayStoreSyncParentDirectory  = syncReplayStoreParentDirectory
)

// Publish stages of writeReplayRecordNoReplace, in execution order. They are the
// crash points an experiment can stop at: everything before the record is linked
// into place is invisible to a reader, and the two stages after it differ only in
// whether the parent-directory durability step ran.
const (
	replayStorePublishStageTempWritten  = "temp-written"
	replayStorePublishStageTempSynced   = "temp-synced"
	replayStorePublishStageTempClosed   = "temp-closed"
	replayStorePublishStageRecordLinked = "record-linked"
	replayStorePublishStageParentSynced = "parent-synced"
)

// replayStorePublishStageHook is a test seam for the publication-durability
// falsification prototype. It is nil in production: a timing-based kill cannot
// stop a publish at an exact stage, so crash-point experiments need a seam that
// can. It never changes behaviour while nil, and it may not carry decisions.
//
// Seam contract: it fires for every no-replace publication (requests,
// completions, launch receipts and identities, terminal intents and closures,
// and the ownership record - the last of which is published before the store is
// constructed, so not every call runs under the store lock), and a hook runs
// while its caller holds the store lock whenever that caller is a store method,
// so a hook must not call back into the store. A failed step fires no further
// stage: the stages before the failure have already fired.
var replayStorePublishStageHook func(stage string, path string)

func replayStorePublishStage(stage string, path string) {
	if replayStorePublishStageHook != nil {
		replayStorePublishStageHook(stage, path)
	}
}

// replayStorePublishPrimitiveHook is a test seam for the B3b durability
// candidate experiments: it replaces only the no-replace primitive that makes a
// published record visible (the step os.Link performs today). It is nil in
// production, and while it is nil the primitive is os.Link, byte for byte the
// behaviour the store has always had.
//
// Seam contract: it fires once per no-replace publication, after the record is
// written, synced and closed and before the parent-directory durability step. A
// replacement must keep the no-replace contract (an existing target has to
// surface as fs.ErrExist) and must leave the target holding exactly the bytes the
// store already wrote. It may not carry decisions and may not call back into the
// store.
var replayStorePublishPrimitiveHook func(temp string, path string) error

func replayStorePublishRecordNoReplace(temp string, path string) error {
	if replayStorePublishPrimitiveHook != nil {
		return replayStorePublishPrimitiveHook(temp, path)
	}
	return os.Link(temp, path)
}

// replayStoreParentSyncHook is the second B3b test seam: it replaces only the
// parent-directory durability step, the step syncReplayStoreParentDirectory
// performs on Unix and skips on Windows. It is nil in production, and while it is
// nil the behaviour is exactly the platform default.
//
// Seam contract: it fires once per no-replace publication, after the no-replace
// primitive published the record and after the record-linked stage, and it
// receives the directory holding the record. A failure aborts the publication:
// the caller drops its temp file and reports the error, while the already
// published record stays as visible as the primitive made it - visibility and
// durability are separate facts. It may not carry decisions and may not call back
// into the store.
//
// It is deliberately separate from replayStoreSyncParentDirectory, which existing
// tests replace to model the platform primitives, and it is deliberately not
// wired into the bootstrap path: bootstrap is not a publication, and on a platform
// whose durability is unproven the bootstrap durability step does not run at all.
var replayStoreParentSyncHook func(directory string) error

func replayStoreSyncParent(directory string) error {
	if replayStoreParentSyncHook != nil {
		return replayStoreParentSyncHook(directory)
	}
	return replayStoreSyncParentDirectory(directory)
}

// replayStorePrebuildSlotsFn is the C6 prebuilt-slot seam (CONTRACTS.md §7
// 「C6 判定路径」, ADR-013). The shared layer only declares it: the single
// assignment lives in agent_runner_replay_store_c6_enable.go, which is built
// only for windows && c6slot. On Unix and on every unactivated build the seam is
// therefore statically nil, which is what makes PrebuildReplaySlots a no-op
// there without a second code path.
//
// Seam contract: it is called once per run, before the first dispatch, with the
// full declared requestId set (never a batch, never a subset). It takes store.mu
// itself, so it must not be called while the store lock is held, and a failure
// is fail-closed for the whole run.
var replayStorePrebuildSlotsFn func(store *AgentRunnerReplayStore, requestIDs []string) error

// replayStoreSlotEnabled reports whether this build carries the C6 slot
// implementation at all. It is the build capability bit, not a scheduling
// decision. The shared layer only declares it, exactly like the prebuild seam
// above: the single assignment lives in agent_runner_replay_store_c6_enable.go,
// which is built only for windows && c6slot, so Unix and every unactivated build
// keep it false and take the ordinary record path.
//
// Carrying the implementation is not enough to put a store on the slot path
// (CONTRACTS.md §7 「A2 激活语义」): the decision is this capability bit, the
// store's own slotsActive bit and the relevant hook being installed, and
// slotsActive is only set when that store's PrebuildReplaySlots completed.
var replayStoreSlotEnabled bool

// The five hooks below are the C6 slot primitives behind the R/C publication
// and read points and the L/T intent publication and read points
// (CONTRACTS.md §7 「C6 判定路径」, ADR-013). The shared layer only declares
// them; the Windows C6 implementation assigns them at package initialization,
// and every consumer first checks the build capability bit and the store
// activation bit, so an unactivated build and an unprebuilt store both keep
// their existing path. Identity and closure records never migrate into the slot
// container.
//
// Seam contract: the publish hook receives the canonical JSONL payload the
// ordinary publication would have written and must publish it into an existing
// slot without creating, replacing or truncating a slot that already committed a
// payload. The read hooks return the record the slot carries with the same
// absent/corruption classification the plain record readers use. All five run
// while the caller holds the store lock and may not carry decisions or call back
// into the store.
var (
	replayStoreSlotPublishHook        func(path string, payload []byte) error
	replayStoreSlotReadRequestHook    func(path, requestID string) (AgentRunnerRequestRecord, bool, error)
	replayStoreSlotReadCompletionHook func(path, requestID string) (AgentRunnerCompletionRecord, bool, error)
	replayStoreSlotReadLaunchHook     func(path, requestID string) (AgentRunnerLaunchReceiptRecord, bool, error)
	replayStoreSlotReadTerminalHook   func(path, requestID string) (AgentRunnerTerminalIntentRecord, bool, error)
)

// AgentRunnerReplayState describes replay-state visibility for one requestId.
type AgentRunnerReplayState string

const (
	// AgentRunnerReplayStateAbsent means neither request nor completion was found.
	AgentRunnerReplayStateAbsent AgentRunnerReplayState = "absent"
	// AgentRunnerReplayStateDispatchedUnknown means request exists but no terminal receipt exists yet.
	AgentRunnerReplayStateDispatchedUnknown AgentRunnerReplayState = "dispatched-unknown"
	// AgentRunnerReplayStateTerminalReceiptPresent means a terminal completion receipt exists.
	// Any completion status, including uncertain, only proves terminal-receipt presence and never implies task PASS.
	AgentRunnerReplayStateTerminalReceiptPresent AgentRunnerReplayState = "terminal-receipt-present"
)

// AgentRunnerReplayDecision describes dispatch gating for a request write attempt.
type AgentRunnerReplayDecision string

const (
	// AgentRunnerReplayDecisionFirstDispatch means this call published the first request record.
	AgentRunnerReplayDecisionFirstDispatch AgentRunnerReplayDecision = "first-dispatch"
	// AgentRunnerReplayDecisionUnknownBlock means a request record exists without a terminal receipt.
	AgentRunnerReplayDecisionUnknownBlock AgentRunnerReplayDecision = "unknown-block"
	// AgentRunnerReplayDecisionTerminalReceiptPresent means a terminal receipt already exists for the request.
	// Any completion status, including uncertain, only proves terminal-receipt presence and never implies task PASS.
	AgentRunnerReplayDecisionTerminalReceiptPresent AgentRunnerReplayDecision = "terminal-receipt-present"
)

// AgentRunnerReplayStore persists request/completion replay records under one absolute root.
type AgentRunnerReplayStore struct {
	root                  string
	runID                 string
	runRoot               string
	publicationDurability PublishDurability
	// launchPublicationDurability is the launch-intent publication gate. The
	// historical field name is kept for the P136/P139 rig seam; it is no longer
	// an aggregate of the whole launch class.
	launchPublicationDurability PublishDurability
	// launchIdentityPublicationDurability is the launch-identity publication gate.
	// It has no C6 evidence entry and is never lifted by launch-intent proven.
	launchIdentityPublicationDurability PublishDurability
	// terminalPublicationDurability is the terminal-intent publication gate. The
	// historical field name is kept for the P136/P139 rig seam; it is no longer
	// an aggregate of the whole terminal class.
	terminalPublicationDurability PublishDurability
	// terminalClosurePublicationDurability is the terminal-closure publication
	// gate. It has no C6 evidence entry and is never lifted by terminal-intent
	// proven.
	terminalClosurePublicationDurability PublishDurability
	mu                                   sync.Mutex
	afterRequestReadLocked               func()
	// slotsActive records whether this store instance's own PrebuildReplaySlots
	// completed (first prebuild or reopen verification), which is what puts this
	// store - and only this store - on the C6 slot path (CONTRACTS.md §7
	// 「A2 激活语义」, ADR-013). It is guarded by mu, memory only, never
	// persisted, and never cleared during the run: a failed re-validation only
	// lowers the three covered claims (R/C plus both intent gates) to unproven
	// while reads stay on the slot path (a prebuilt but uncommitted slot reads
	// as absent), which the P134 downgrade regression test pins. It is rebuilt
	// by the same call on every run rather than recovered from disk.
	slotsActive bool
	// boundDirs holds the per-request evidence directory handles bound by
	// RunEvidenceDir (P42 Q2). The handle, not the path, is the evidence identity:
	// an ancestor renamed away after the bind cannot redirect a later read.
	// Access is guarded by mu; the handles live until CloseBoundDirs.
	boundDirs map[string]*BoundDir
}

// newAgentRunnerReplayStoreAt constructs a replay store at an exact absolute
// root. It is not a production entry point: production callers must use
// NewAgentRunnerReplayStoreForRun so the replay root is derived from a durable
// run root instead of an arbitrary caller-chosen path.
// Records are stored under requests/ and completions/ subdirectories.
func newAgentRunnerReplayStoreAt(root string) (*AgentRunnerReplayStore, error) {
	if strings.TrimSpace(root) == "" {
		return nil, fmt.Errorf("%w: empty replay root", ErrInvalidAgentRunnerReplayStore)
	}
	cleanRoot := filepath.Clean(root)
	if !filepath.IsAbs(cleanRoot) {
		return nil, fmt.Errorf("%w: replay root must be absolute", ErrInvalidAgentRunnerReplayStore)
	}
	store := &AgentRunnerReplayStore{
		root:                                 cleanRoot,
		publicationDurability:                replayStoreInitialPublicationDurability(),
		launchPublicationDurability:          replayStoreInitialLaunchIntentPublicationDurability(),
		launchIdentityPublicationDurability:  replayStoreInitialLaunchIdentityPublicationDurability(),
		terminalPublicationDurability:        replayStoreInitialTerminalIntentPublicationDurability(),
		terminalClosurePublicationDurability: replayStoreInitialTerminalClosurePublicationDurability(),
	}
	if store.publicationDurability == PublishDurabilityProven {
		if err := bootstrapReplayStoreRoot(cleanRoot); err != nil {
			return nil, fmt.Errorf("%w: replay root bootstrap: %w", ErrInvalidAgentRunnerReplayStore, err)
		}
	}
	return store, nil
}

// validateConstructed fails closed for nil stores and for zero-value stores
// whose root was never set, so read paths cannot silently operate on the
// process working directory. Write paths keep the contract-mandated ordering
// where the durability gate rejects zero-value stores first.
func (store *AgentRunnerReplayStore) validateConstructed() error {
	if store == nil {
		return fmt.Errorf("%w: nil replay store", ErrInvalidAgentRunnerReplayStore)
	}
	if strings.TrimSpace(store.root) == "" {
		return fmt.Errorf("%w: replay store root is unset", ErrInvalidAgentRunnerReplayStore)
	}
	return nil
}

// replayStoreRecordBound bounds one replay record read. Records are small JSONL
// documents, so the bound refuses a replaced artifact instead of reading it
// unbounded; it is never a truncation bound (a truncated record is a decode error,
// not a shorter record).
const replayStoreRecordBound int64 = 1 << 20

// CloseBoundDirs releases every per-request evidence directory handle this store
// bound. The handles exist for the life of the store because the binding is what
// makes a later read follow the directory object instead of the path; a run
// close therefore owes this call, and a store that is never closed holds them
// until the process exits (registered as the P42 lifetime boundary).
func (store *AgentRunnerReplayStore) CloseBoundDirs() {
	if store == nil {
		return
	}
	store.mu.Lock()
	bound := store.boundDirs
	store.boundDirs = nil
	store.mu.Unlock()
	for _, dir := range bound {
		_ = dir.Close()
	}
}

// readBoundEvidence reads one artifact of a request's evidence directory through
// the directory handle RunEvidenceDir bound, so a replaced ancestor cannot
// redirect it. rel is relative to the per-request evidence directory; the open
// resolves `<requestId>/<rel>` against the bound evidence base directory. A
// request without a bound directory is refused instead of falling back to the
// path: a fallback would be exactly the re-resolution this seam exists to remove.
//
// The log and event class may exceed its bound and degrade here (truncated), so
// callers of the record and pid class must treat truncated as a refusal.
func (store *AgentRunnerReplayStore) readBoundEvidence(requestID, rel string, bound int64) ([]byte, bool, error) {
	if store == nil {
		return nil, false, fmt.Errorf("%w: nil replay store", ErrInvalidAgentRunnerReplayStore)
	}
	if !evidence.ValidID(requestID) {
		return nil, false, fmt.Errorf("%w: invalid requestId", ErrInvalidAgentRunnerReplayStore)
	}
	store.mu.Lock()
	dir := store.boundDirs[requestID]
	store.mu.Unlock()
	if dir == nil {
		return nil, false, fmt.Errorf("%w: no bound evidence directory for requestId %s", ErrInvalidAgentRunnerReplayStore, requestID)
	}
	relative := requestID + "/" + rel
	file, err := openBoundDirFile(dir, relative, bound, true)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = file.Close() }()
	return file.ReadAll()
}

// publicationDurabilityLocked reports the R/C durability claim while the caller
// holds store.mu. Every state transition of publicationDurability (initial
// value, prebuild activation, prebuild downgrade) happens under that lock, so
// decision points that already hold the lock must read it through this helper.
func (store *AgentRunnerReplayStore) publicationDurabilityLocked() PublishDurability {
	if store == nil || store.publicationDurability != PublishDurabilityProven {
		return PublishDurabilityUnproven
	}
	return PublishDurabilityProven
}

// launchIntentPublicationDurabilityLocked reports the launch-intent durability
// claim while the caller holds store.mu. Production write gates that already
// hold the lock must use this helper (never an exporter that re-acquires mu).
func (store *AgentRunnerReplayStore) launchIntentPublicationDurabilityLocked() PublishDurability {
	if store == nil || store.launchPublicationDurability != PublishDurabilityProven {
		return PublishDurabilityUnproven
	}
	return PublishDurabilityProven
}

// launchIdentityPublicationDurabilityLocked reports the launch-identity
// durability claim while the caller holds store.mu.
func (store *AgentRunnerReplayStore) launchIdentityPublicationDurabilityLocked() PublishDurability {
	if store == nil || store.launchIdentityPublicationDurability != PublishDurabilityProven {
		return PublishDurabilityUnproven
	}
	return PublishDurabilityProven
}

// terminalIntentPublicationDurabilityLocked reports the terminal-intent
// durability claim while the caller holds store.mu.
func (store *AgentRunnerReplayStore) terminalIntentPublicationDurabilityLocked() PublishDurability {
	if store == nil || store.terminalPublicationDurability != PublishDurabilityProven {
		return PublishDurabilityUnproven
	}
	return PublishDurabilityProven
}

// terminalClosurePublicationDurabilityLocked reports the terminal-closure
// durability claim while the caller holds store.mu.
func (store *AgentRunnerReplayStore) terminalClosurePublicationDurabilityLocked() PublishDurability {
	if store == nil || store.terminalClosurePublicationDurability != PublishDurabilityProven {
		return PublishDurabilityUnproven
	}
	return PublishDurabilityProven
}

// PublicationDurability reports whether this platform-specific replay-store
// implementation can prove request/completion publication durability (the R/C
// record class).
//
// P134 fix round 4 (MEDIUM): the durability state is written under store.mu
// (prebuild activation/downgrade), so the read takes the same lock. A caller
// that decides a write must re-check the state after taking the lock instead of
// relying on an unlocked snapshot.
func (store *AgentRunnerReplayStore) PublicationDurability() PublishDurability {
	if store == nil {
		return PublishDurabilityUnproven
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.publicationDurabilityLocked()
}

// LaunchIntentPublicationDurability reports the launch-intent record-class
// durability of this store instance. It is the production gate for launch-intent
// publication and is tracked separately so no other class can make it proven by
// extrapolation.
func (store *AgentRunnerReplayStore) LaunchIntentPublicationDurability() PublishDurability {
	if store == nil {
		return PublishDurabilityUnproven
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.launchIntentPublicationDurabilityLocked()
}

// LaunchIdentityPublicationDurability reports the launch-identity record-class
// durability of this store instance. It is the production gate for process
// identity publication; a proven launch-intent never lifts it.
func (store *AgentRunnerReplayStore) LaunchIdentityPublicationDurability() PublishDurability {
	if store == nil {
		return PublishDurabilityUnproven
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.launchIdentityPublicationDurabilityLocked()
}

// TerminalIntentPublicationDurability reports the terminal-intent record-class
// durability of this store instance. It is the production gate for terminal
// intent publication and is tracked separately so no other class can make it
// proven by extrapolation.
func (store *AgentRunnerReplayStore) TerminalIntentPublicationDurability() PublishDurability {
	if store == nil {
		return PublishDurabilityUnproven
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.terminalIntentPublicationDurabilityLocked()
}

// TerminalClosurePublicationDurability reports the terminal-closure record-class
// durability of this store instance. It is the production gate for terminal
// closure publication; a proven terminal-intent never lifts it.
func (store *AgentRunnerReplayStore) TerminalClosurePublicationDurability() PublishDurability {
	if store == nil {
		return PublishDurabilityUnproven
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.terminalClosurePublicationDurabilityLocked()
}

// LaunchPublicationDurability is the legacy launch aggregate kept for existing
// probes and the frozen P136/P139 rig seam: proven only when BOTH launch-intent
// and launch-identity are proven (strict AND). Production gates use the
// granular accessors and locked helpers instead, never this aggregate.
func (store *AgentRunnerReplayStore) LaunchPublicationDurability() PublishDurability {
	if store == nil {
		return PublishDurabilityUnproven
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if store.launchIntentPublicationDurabilityLocked() != PublishDurabilityProven ||
		store.launchIdentityPublicationDurabilityLocked() != PublishDurabilityProven {
		return PublishDurabilityUnproven
	}
	return PublishDurabilityProven
}

// TerminalPublicationDurability is the legacy terminal aggregate kept for
// existing probes and the frozen P136/P139 rig seam: proven only when BOTH
// terminal-intent and terminal-closure are proven (strict AND). Production gates
// use the granular accessors and locked helpers instead, never this aggregate.
func (store *AgentRunnerReplayStore) TerminalPublicationDurability() PublishDurability {
	if store == nil {
		return PublishDurabilityUnproven
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if store.terminalIntentPublicationDurabilityLocked() != PublishDurabilityProven ||
		store.terminalClosurePublicationDurabilityLocked() != PublishDurabilityProven {
		return PublishDurabilityUnproven
	}
	return PublishDurabilityProven
}

// PrebuildReplaySlots prebuilds the four fixed slots of a run - the request and
// completion records plus the launch and terminal intents (CONTRACTS.md §7
// 「C6 判定路径」, ADR-013). The production assembly calls it
// once, after the store exists and before the first dispatch, with the full
// declared requestId set.
//
// The method is a seam reader and nothing else: while no C6 implementation is
// activated in this build the seam is nil, so it returns nil without touching
// the receiver - a nil receiver included - and without touching the filesystem.
// Every C6 validation of requestIDs therefore lives behind the seam, which is
// why the call site can stay shared by every platform and why the "err != nil
// means fail-closed" branch is unreachable on a build that never assigns the
// seam.
func (store *AgentRunnerReplayStore) PrebuildReplaySlots(requestIDs []string) error {
	if replayStorePrebuildSlotsFn == nil {
		return nil
	}
	return replayStorePrebuildSlotsFn(store, requestIDs)
}

// State returns the replay state visible for requestID.
// It fails closed if an orphan completion exists without a request record.
func (store *AgentRunnerReplayStore) State(requestID string) (AgentRunnerReplayState, error) {
	if err := store.validateConstructed(); err != nil {
		return "", err
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := store.verifyPathSafetyLocked(); err != nil {
		return "", err
	}

	request, foundRequest, completion, foundCompletion, err := store.loadConvergedRecordsLocked(requestID)
	if err != nil {
		return "", err
	}
	if !foundRequest {
		if foundCompletion {
			return "", store.orphanCompletionError(requestID)
		}
		return AgentRunnerReplayStateAbsent, nil
	}
	if !foundCompletion {
		return AgentRunnerReplayStateDispatchedUnknown, nil
	}
	if err := store.validatePersistedCompletionBinding(requestID, request, completion); err != nil {
		return "", err
	}
	return AgentRunnerReplayStateTerminalReceiptPresent, nil
}

// RecordRequest records one request and returns the replay decision for dispatch gating.
func (store *AgentRunnerReplayStore) RecordRequest(record AgentRunnerRequestRecord) (AgentRunnerReplayDecision, error) {
	if store == nil {
		return "", fmt.Errorf("%w: nil replay store", ErrInvalidAgentRunnerReplayStore)
	}
	if store.PublicationDurability() != PublishDurabilityProven {
		return "", fmt.Errorf("%w: request publication", ErrAgentRunnerReplayStoreDurabilityUnproven)
	}
	if err := ValidateAgentRunnerRequestRecord(record); err != nil {
		return "", err
	}
	if err := store.validateRecordRunBinding(record.Request.RunID, record.Request.RequestID); err != nil {
		return "", err
	}

	store.mu.Lock()
	defer store.mu.Unlock()
	// Re-check the durability claim under the same lock that guards the first
	// write decision (P134 fix round 4, MEDIUM). A concurrent prebuild
	// revalidation may have downgraded the store between the fast-path check
	// above and this lock, so the snapshot taken outside the lock can never
	// authorize a first write: an unproven store refuses with zero writes.
	if store.publicationDurabilityLocked() != PublishDurabilityProven {
		return "", fmt.Errorf("%w: request publication", ErrAgentRunnerReplayStoreDurabilityUnproven)
	}
	if err := store.verifyPathSafetyLocked(); err != nil {
		return "", err
	}

	_, foundRequest, _, foundCompletion, err := store.loadConvergedRecordsLocked(record.Request.RequestID)
	if err != nil {
		return "", err
	}
	if !foundRequest && foundCompletion {
		return "", store.orphanCompletionError(record.Request.RequestID)
	}

	request, inserted, err := store.ensureRequestLocked(record)
	if err != nil {
		return "", err
	}
	_, _, completion, foundCompletion, err := store.loadConvergedRecordsLocked(record.Request.RequestID)
	if err != nil {
		return "", err
	}
	if !foundCompletion {
		if inserted {
			return AgentRunnerReplayDecisionFirstDispatch, nil
		}
		return AgentRunnerReplayDecisionUnknownBlock, nil
	}
	if err := store.validatePersistedCompletionBinding(record.Request.RequestID, request, completion); err != nil {
		return "", err
	}
	return AgentRunnerReplayDecisionTerminalReceiptPresent, nil
}

// RecordCompletion records one terminal completion receipt.
// The returned bool is true only when the same completion record was already present (replay).
// The returned bool is false when this call published a new completion record.
func (store *AgentRunnerReplayStore) RecordCompletion(request AgentRunnerRequestRecord, completion AgentRunnerCompletionRecord) (bool, error) {
	if store == nil {
		return false, fmt.Errorf("%w: nil replay store", ErrInvalidAgentRunnerReplayStore)
	}
	if err := ValidateAgentRunnerRequestRecord(request); err != nil {
		return false, err
	}
	if err := ValidateAgentRunnerCompletionRecord(completion); err != nil {
		return false, err
	}
	if err := store.validateRecordRunBinding(request.Request.RunID, request.Request.RequestID); err != nil {
		return false, err
	}
	if err := store.validateRecordRunBinding(completion.Completion.RunID, completion.Completion.RequestID); err != nil {
		return false, err
	}

	store.mu.Lock()
	defer store.mu.Unlock()
	if err := store.verifyPathSafetyLocked(); err != nil {
		return false, err
	}

	requestID := request.Request.RequestID
	persisted, foundRequest, existing, foundCompletion, err := store.loadConvergedRecordsLocked(requestID)
	if err != nil {
		return false, err
	}

	// A terminal receipt that is already on disk is resolved without any write,
	// so a rejected or replayed completion can never consume the request identity.
	if foundCompletion {
		if !foundRequest {
			return false, store.orphanCompletionError(requestID)
		}
		if persisted.RecordHash != request.RecordHash {
			return false, fmt.Errorf("%w: requestId %s", ErrAgentRunnerRequestConflict, requestID)
		}
		if existing.RecordHash != completion.RecordHash {
			return false, fmt.Errorf("%w: requestId %s already completed", ErrAgentRunnerCompletionConflict, requestID)
		}
		if err := store.validatePersistedCompletionBinding(requestID, persisted, existing); err != nil {
			return false, err
		}
		return true, nil
	}
	if store.publicationDurabilityLocked() != PublishDurabilityProven {
		return false, fmt.Errorf("%w: completion publication", ErrAgentRunnerReplayStoreDurabilityUnproven)
	}

	// No terminal receipt exists yet. The binding must hold before the first
	// durable write, so no rejected completion leaves a request behind.
	if foundRequest {
		if persisted.RecordHash != request.RecordHash {
			return false, fmt.Errorf("%w: requestId %s", ErrAgentRunnerRequestConflict, requestID)
		}
		if err := ValidateAgentRunnerCompletionBinding(persisted, completion); err != nil {
			return false, err
		}
	} else if err := ValidateAgentRunnerCompletionBinding(request, completion); err != nil {
		return false, err
	}

	persistedRequest, _, err := store.ensureRequestLocked(request)
	if err != nil {
		return false, err
	}
	path, err := store.completionPath(requestID)
	if err != nil {
		return false, err
	}
	collided := false
	for attempt := 0; attempt < replayStoreReadCollisionRetries; attempt++ {
		if !collided {
			err = store.publishReplayRCNoReplace(path, completion)
			if err == nil {
				return false, nil
			}
			if !errors.Is(err, fs.ErrExist) {
				return false, err
			}
			// A no-replace collision proves the terminal slot is already owned.
			// Only re-reads follow; retrying the write could take over the slot
			// during a visibility gap and replace a different terminal receipt.
			collided = true
		}
		visible, found, loadErr := store.readCompletionRecordLocked(path, requestID)
		if loadErr != nil {
			return false, loadErr
		}
		if !found {
			runtime.Gosched()
			continue
		}
		if err := store.validatePersistedRunID(path, "completion", visible.Completion.RunID); err != nil {
			return false, err
		}
		if visible.RecordHash != completion.RecordHash {
			return false, fmt.Errorf("%w: requestId %s already completed", ErrAgentRunnerCompletionConflict, requestID)
		}
		if err := store.validatePersistedCompletionBinding(requestID, persistedRequest, visible); err != nil {
			return false, err
		}
		return true, nil
	}
	return false, fmt.Errorf("%w: completion winner not visible after no-replace collision for requestId %s", ErrAgentRunnerReplayStoreConvergence, requestID)
}

func bootstrapReplayStoreRoot(root string) error {
	info, err := os.Stat(root)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("replay root is not a directory: %s", root)
	}
	for _, name := range []string{"requests", "completions", "launches", "terminals"} {
		directory := filepath.Join(root, name)
		if err := os.Mkdir(directory, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
			return err
		}
		info, err := os.Stat(directory)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("replay store path is not a directory: %s", directory)
		}
		if err := replayStoreSyncParentDirectory(root); err != nil {
			return err
		}
	}
	return nil
}

func (store *AgentRunnerReplayStore) ensureRequestLocked(record AgentRunnerRequestRecord) (AgentRunnerRequestRecord, bool, error) {
	path, err := store.requestPath(record.Request.RequestID)
	if err != nil {
		return AgentRunnerRequestRecord{}, false, err
	}
	collided := false
	for attempt := 0; attempt < replayStoreReadCollisionRetries; attempt++ {
		if !collided {
			err = store.publishReplayRCNoReplace(path, record)
			if err == nil {
				return record, true, nil
			}
			if !errors.Is(err, fs.ErrExist) {
				return AgentRunnerRequestRecord{}, false, err
			}
			// The request slot is already owned. Only re-reads follow so a
			// visibility gap cannot replace the durable request record.
			collided = true
		}
		existing, found, loadErr := store.readRequestRecordLocked(path, record.Request.RequestID)
		if loadErr != nil {
			return AgentRunnerRequestRecord{}, false, loadErr
		}
		if !found {
			runtime.Gosched()
			continue
		}
		if err := store.validatePersistedRunID(path, "request", existing.Request.RunID); err != nil {
			return AgentRunnerRequestRecord{}, false, err
		}
		if existing.RecordHash != record.RecordHash {
			return AgentRunnerRequestRecord{}, false, fmt.Errorf("%w: requestId %s", ErrAgentRunnerRequestConflict, record.Request.RequestID)
		}
		return existing, false, nil
	}
	return AgentRunnerRequestRecord{}, false, fmt.Errorf("%w: request winner not visible after no-replace collision for requestId %s", ErrAgentRunnerReplayStoreConvergence, record.Request.RequestID)
}

// readRequestRecordLocked is the store-level request read entry point
// (CONTRACTS.md §7 「A2 激活语义」, ADR-013). The slot form is reached only when
// this build carries the slot implementation, this store's own prebuild
// completed, and the read hook is installed; every other case is the ordinary
// record reader unchanged. The caller holds store.mu.
func (store *AgentRunnerReplayStore) readRequestRecordLocked(path, requestID string) (AgentRunnerRequestRecord, bool, error) {
	if replayStoreSlotEnabled && store.slotsActive && replayStoreSlotReadRequestHook != nil {
		return replayStoreSlotReadRequestHook(path, requestID)
	}
	return replayStoreLoadRequestRecord(path, requestID)
}

// readCompletionRecordLocked is readRequestRecordLocked for the completion slot:
// same three conditions, same fallback to the ordinary reader. The caller holds
// store.mu.
func (store *AgentRunnerReplayStore) readCompletionRecordLocked(path, requestID string) (AgentRunnerCompletionRecord, bool, error) {
	if replayStoreSlotEnabled && store.slotsActive && replayStoreSlotReadCompletionHook != nil {
		return replayStoreSlotReadCompletionHook(path, requestID)
	}
	return replayStoreLoadCompletionRecord(path, requestID)
}

// readLaunchIntentLocked is readRequestRecordLocked for the launch-intent
// slot: same three conditions, same fallback to the ordinary reader (the
// replayStoreLoadLaunchReceipt seam variable keeps existing test patches
// working). The caller holds store.mu.
func (store *AgentRunnerReplayStore) readLaunchIntentLocked(path, requestID string) (AgentRunnerLaunchReceiptRecord, bool, error) {
	if replayStoreSlotEnabled && store.slotsActive && replayStoreSlotReadLaunchHook != nil {
		return replayStoreSlotReadLaunchHook(path, requestID)
	}
	return replayStoreLoadLaunchReceipt(path, requestID)
}

// readTerminalIntentLocked is readRequestRecordLocked for the terminal-intent
// slot: same three conditions, same fallback to the ordinary reader. The
// caller holds store.mu.
func (store *AgentRunnerReplayStore) readTerminalIntentLocked(path, requestID string) (AgentRunnerTerminalIntentRecord, bool, error) {
	if replayStoreSlotEnabled && store.slotsActive && replayStoreSlotReadTerminalHook != nil {
		return replayStoreSlotReadTerminalHook(path, requestID)
	}
	return replayStoreLoadTerminalIntent(path, requestID)
}

func (store *AgentRunnerReplayStore) loadRequestLocked(requestID string) (AgentRunnerRequestRecord, bool, error) {
	path, err := store.requestPath(requestID)
	if err != nil {
		return AgentRunnerRequestRecord{}, false, err
	}
	record, found, err := store.readRequestRecordLocked(path, requestID)
	if err != nil || !found {
		return record, found, err
	}
	if err := store.validatePersistedRunID(path, "request", record.Request.RunID); err != nil {
		return AgentRunnerRequestRecord{}, false, err
	}
	return record, true, nil
}

func (store *AgentRunnerReplayStore) loadCompletionLocked(requestID string) (AgentRunnerCompletionRecord, bool, error) {
	path, err := store.completionPath(requestID)
	if err != nil {
		return AgentRunnerCompletionRecord{}, false, err
	}
	record, found, err := store.readCompletionRecordLocked(path, requestID)
	if err != nil || !found {
		return record, found, err
	}
	if err := store.validatePersistedRunID(path, "completion", record.Completion.RunID); err != nil {
		return AgentRunnerCompletionRecord{}, false, err
	}
	return record, true, nil
}

func (store *AgentRunnerReplayStore) loadConvergedRecordsLocked(requestID string) (AgentRunnerRequestRecord, bool, AgentRunnerCompletionRecord, bool, error) {
	for attempt := 0; attempt < replayStoreReadCollisionRetries; attempt++ {
		request, foundRequest, err := store.loadRequestLocked(requestID)
		if err != nil {
			return AgentRunnerRequestRecord{}, false, AgentRunnerCompletionRecord{}, false, err
		}
		if store.afterRequestReadLocked != nil {
			hook := store.afterRequestReadLocked
			store.afterRequestReadLocked = nil
			hook()
		}
		completion, foundCompletion, err := store.loadCompletionLocked(requestID)
		if err != nil {
			return AgentRunnerRequestRecord{}, false, AgentRunnerCompletionRecord{}, false, err
		}
		if foundRequest || !foundCompletion {
			return request, foundRequest, completion, foundCompletion, nil
		}
		runtime.Gosched()
	}
	return AgentRunnerRequestRecord{}, false, AgentRunnerCompletionRecord{}, true, nil
}

func (store *AgentRunnerReplayStore) orphanCompletionError(requestID string) error {
	path, err := store.completionPath(requestID)
	if err != nil {
		return err
	}
	return replayStoreCorruption(path, fmt.Sprintf("orphan completion present for requestId %s", requestID), nil)
}

func (store *AgentRunnerReplayStore) validatePersistedCompletionBinding(requestID string, request AgentRunnerRequestRecord, completion AgentRunnerCompletionRecord) error {
	if err := ValidateAgentRunnerCompletionBinding(request, completion); err != nil {
		path, pathErr := store.completionPath(requestID)
		if pathErr != nil {
			return pathErr
		}
		return replayStoreCorruption(path, "request/completion binding mismatch on disk", err)
	}
	return nil
}

// verifyRecoveryCompletionBinding is the READ-ONLY B2 pre-settlement check
// (P127 r5 finding 4). Before a terminal recovery books a settlement on the
// strength of an already-present C, it proves that the persisted completion
// record is exactly the completion the terminal intent names and that it still
// binds the persisted request record. A missing, unreadable or mismatched C
// fails closed with no write.
func (store *AgentRunnerReplayStore) verifyRecoveryCompletionBinding(request AgentRunnerRequestRecord, expected AgentRunnerCompletionRecord) error {
	if store == nil {
		return fmt.Errorf("%w: nil replay store", ErrInvalidAgentRunnerReplayStore)
	}
	if err := ValidateAgentRunnerRequestRecord(request); err != nil {
		return err
	}
	if err := ValidateAgentRunnerCompletionRecord(expected); err != nil {
		return err
	}
	if err := ValidateAgentRunnerCompletionBinding(request, expected); err != nil {
		return err
	}
	requestID := request.Request.RequestID
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := store.verifyPathSafetyLocked(); err != nil {
		return err
	}
	persisted, foundRequest, completion, foundCompletion, err := store.loadConvergedRecordsLocked(requestID)
	if err != nil {
		return err
	}
	if !foundRequest {
		return fmt.Errorf("%w: terminal recovery requires the persisted request record for requestId %s", ErrAgentRunnerRequestConflict, requestID)
	}
	path, pathErr := store.completionPath(requestID)
	if pathErr != nil {
		return pathErr
	}
	if !foundCompletion {
		return replayStoreCorruption(path, "terminal recovery expected a persisted completion record but none was present", nil)
	}
	if persisted.RecordHash != request.RecordHash {
		return fmt.Errorf("%w: requestId %s", ErrAgentRunnerRequestConflict, requestID)
	}
	if completion.RecordHash != expected.RecordHash {
		return replayStoreCorruption(path, "persisted completion does not bind the terminal intent completion", nil)
	}
	return store.validatePersistedCompletionBinding(requestID, persisted, completion)
}

func (store *AgentRunnerReplayStore) requestPath(requestID string) (string, error) {
	return store.pathForRequestID(requestID, "requests", "request.")
}

func (store *AgentRunnerReplayStore) completionPath(requestID string) (string, error) {
	return store.pathForRequestID(requestID, "completions", "completion.")
}

func (store *AgentRunnerReplayStore) pathForRequestID(requestID, folder, prefix string) (string, error) {
	if !evidence.ValidID(requestID) {
		return "", fmt.Errorf("%w: invalid requestId", ErrInvalidAgentRunnerRequest)
	}
	filename := prefix + requestID + ".jsonl"
	root := filepath.Clean(store.root)
	path := filepath.Clean(filepath.Join(root, folder, filename))
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return "", err
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("%w: requestId escaped replay root", ErrInvalidAgentRunnerReplayStore)
	}
	return path, nil
}

// loadRequestRecord is the plain request record reader. The C6 slot decision is
// not taken here: it lives on the store (readRequestRecordLocked), so a store
// that was never activated keeps reading the ordinary record it always wrote
// (CONTRACTS.md §7 「A2 激活语义」).
func loadRequestRecord(path, requestID string) (AgentRunnerRequestRecord, bool, error) {
	// P42 C3: one open, and the bytes come from that handle. The previous
	// os.ReadFile resolved the path a second time, so an artifact swapped after a
	// deciding stat could be read instead of the record the decision covered.
	wire, err := readAgentRunnerArtifactBytes(path, replayStoreRecordBound)
	if errors.Is(err, fs.ErrNotExist) {
		return AgentRunnerRequestRecord{}, false, nil
	}
	if err != nil {
		return AgentRunnerRequestRecord{}, false, err
	}
	record, err := DecodeAgentRunnerRequestRecord(wire)
	if err != nil {
		return AgentRunnerRequestRecord{}, false, replayStoreCorruption(path, "request record decode failed", err)
	}
	if record.Request.RequestID != requestID {
		return AgentRunnerRequestRecord{}, false, replayStoreCorruption(path, fmt.Sprintf("requestId mismatch on disk (want %s, got %s)", requestID, record.Request.RequestID), nil)
	}
	return record, true, nil
}

// loadCompletionRecord is the plain completion record reader, for the same
// reason as loadRequestRecord: the slot decision belongs to the store, not to
// the free reader.
func loadCompletionRecord(path, requestID string) (AgentRunnerCompletionRecord, bool, error) {
	// P42 C3: same-handle read, exactly as loadRequestRecord.
	wire, err := readAgentRunnerArtifactBytes(path, replayStoreRecordBound)
	if errors.Is(err, fs.ErrNotExist) {
		return AgentRunnerCompletionRecord{}, false, nil
	}
	if err != nil {
		return AgentRunnerCompletionRecord{}, false, err
	}
	record, err := DecodeAgentRunnerCompletionRecord(wire)
	if err != nil {
		return AgentRunnerCompletionRecord{}, false, replayStoreCorruption(path, "completion record decode failed", err)
	}
	if record.Completion.RequestID != requestID {
		return AgentRunnerCompletionRecord{}, false, replayStoreCorruption(path, fmt.Sprintf("completion requestId mismatch on disk (want %s, got %s)", requestID, record.Completion.RequestID), nil)
	}
	return record, true, nil
}

// publishReplaySlotOrPlain is the shared publication body behind the R/C and
// L/T intent publication wrappers (CONTRACTS.md §7 「C6 判定路径」, ADR-013). The
// slot form is reached only when this build carries the slot implementation, this
// store's own prebuild completed, and the publish hook is installed
// (CONTRACTS.md §7 「A2 激活语义」); every other case calls
// writeReplayRecordNoReplace unchanged.
func (store *AgentRunnerReplayStore) publishReplaySlotOrPlain(path string, record any) error {
	if !replayStoreSlotEnabled || !store.slotsActive || replayStoreSlotPublishHook == nil {
		return writeReplayRecordNoReplace(path, record)
	}
	canonical, err := evidence.EncodeCanonical(record)
	if err != nil {
		return err
	}
	// The same payload writeReplayRecordNoReplace writes: canonical JSON plus the
	// JSONL newline. The slot container holds it byte for byte.
	payload := append(canonical, '\n')
	return replayStoreSlotPublishHook(path, payload)
}

// publishReplayRCNoReplace is the request/completion publication point. Only the
// two R/C publish points call it, and both hold store.mu.
func (store *AgentRunnerReplayStore) publishReplayRCNoReplace(path string, record any) error {
	return store.publishReplaySlotOrPlain(path, record)
}

// publishReplayLTNoReplace is the launch-intent/terminal-intent publication
// point. Only the two L/T intent publish points call it, and both hold store.mu.
// The slot container holds R/C records and L/T intents only: every other
// store-local record (ownership, launch identity, terminal closure, prebuild
// set) keeps calling writeReplayRecordNoReplace directly; migrating one of them
// into the container is not a local decision.
func (store *AgentRunnerReplayStore) publishReplayLTNoReplace(path string, record any) error {
	return store.publishReplaySlotOrPlain(path, record)
}

func writeReplayRecordNoReplace(path string, record any) error {
	canonical, err := evidence.EncodeCanonical(record)
	if err != nil {
		return err
	}
	payload := append(canonical, '\n')
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(directory, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	temp := file.Name()
	writeErr := error(nil)
	if _, err := file.Write(payload); err != nil {
		writeErr = err
	} else {
		replayStorePublishStage(replayStorePublishStageTempWritten, path)
		if err := file.Sync(); err != nil {
			writeErr = err
		} else {
			replayStorePublishStage(replayStorePublishStageTempSynced, path)
		}
	}
	closeErr := file.Close()
	if writeErr == nil {
		writeErr = closeErr
	}
	if writeErr != nil {
		_ = os.Remove(temp)
		return writeErr
	}
	replayStorePublishStage(replayStorePublishStageTempClosed, path)
	// Atomic no-replace visibility and durability are separate facts. The
	// no-replace primitive publishes visibility without replacement; only a
	// successful parent directory durability step may later justify a proven
	// durability claim.
	if err := replayStorePublishRecordNoReplace(temp, path); err != nil {
		_ = os.Remove(temp)
		if errors.Is(err, fs.ErrExist) {
			return fs.ErrExist
		}
		return err
	}
	replayStorePublishStage(replayStorePublishStageRecordLinked, path)
	if err := replayStoreSyncParent(directory); err != nil {
		_ = os.Remove(temp)
		return err
	}
	replayStorePublishStage(replayStorePublishStageParentSynced, path)
	_ = os.Remove(temp)
	return nil
}

func replayStoreCorruption(path, detail string, cause error) error {
	if cause == nil {
		return fmt.Errorf("%w: %s at %s", ErrAgentRunnerReplayStoreCorruption, detail, path)
	}
	return fmt.Errorf("%w: %s at %s: %w", ErrAgentRunnerReplayStoreCorruption, detail, path, cause)
}
