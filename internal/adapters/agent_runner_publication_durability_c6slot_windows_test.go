//go:build windows && c6slot

package adapters

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"sync"
	"testing"
)

// TestP134PublicationDurabilityWiringC6Slot pins the scheme X wiring, re-pinned
// by P141 to the record-class granularity: the windows && c6slot build carries
// exactly three production evidence entries in fixed order (request-completion,
// launch-intent, terminal-intent) for (windows, ""), and no other platform,
// premise or record class is covered (anti-extrapolation). launch-identity and
// terminal-closure stay unproven in every case.
func TestP134PublicationDurabilityWiringC6Slot(t *testing.T) {
	if got := len(publicationDurabilityProductionEvidence); got != 3 {
		t.Fatalf("c6slot production evidence set has %d entries, want exactly 3", got)
	}
	for index, recordClass := range []AgentRunnerReplayRecordClass{
		RecordClassRequestCompletion,
		RecordClassLaunchIntent,
		RecordClassTerminalIntent,
	} {
		want := publicationDurabilityEvidence{
			Platform:           "windows",
			Premise:            "",
			RecordClass:        recordClass,
			InjectionEvidence:  true,
			DiscriminatingGate: true,
			MechanismEvidence:  true,
			Counterexample:     false,
		}
		if got := publicationDurabilityProductionEvidence[index]; got != want {
			t.Fatalf("production evidence entry[%d] = %+v, want %+v", index, got, want)
		}
	}
	for _, recordClass := range []AgentRunnerReplayRecordClass{
		RecordClassRequestCompletion,
		RecordClassLaunchIntent,
		RecordClassTerminalIntent,
	} {
		if got := PublicationDurabilityFor("windows", "", recordClass); got != PublishDurabilityProven {
			t.Fatalf("PublicationDurabilityFor(windows, \"\", %q) = %s, want proven", recordClass, got)
		}
	}
	// launch-identity and terminal-closure have no evidence entry and never
	// inherit the intent entries.
	for _, recordClass := range []AgentRunnerReplayRecordClass{
		RecordClassLaunchIdentity,
		RecordClassTerminalClosure,
	} {
		if got := PublicationDurabilityFor("windows", "", recordClass); got != PublishDurabilityUnproven {
			t.Fatalf("PublicationDurabilityFor(windows, \"\", %q) = %s, want unproven", recordClass, got)
		}
	}
	// A different premise must not match any entry, and no entry covers another
	// platform.
	for _, recordClass := range []AgentRunnerReplayRecordClass{
		RecordClassRequestCompletion,
		RecordClassLaunchIntent,
		RecordClassLaunchIdentity,
		RecordClassTerminalIntent,
		RecordClassTerminalClosure,
	} {
		if got := PublicationDurabilityFor("windows", "other-premise", recordClass); got != PublishDurabilityUnproven {
			t.Fatalf("PublicationDurabilityFor(windows, other-premise, %q) = %s, want unproven", recordClass, got)
		}
		if got := PublicationDurabilityFor("linux", "local-unix-filesystem", recordClass); got != PublishDurabilityUnproven {
			t.Fatalf("PublicationDurabilityFor(linux, local-unix-filesystem, %q) = %s, want unproven", recordClass, got)
		}
	}
}

// TestP134C6SlotStoreDurabilityAndFirstDispatch pins the prebuild-bound store
// durability on the windows && c6slot build (P134 fix round 3, MEDIUM): a fresh
// store is unproven and refuses RecordRequest with zero writes (nothing was
// prebuilt, so it would take the ordinary JSONL path the evidence does not
// cover); after its own PrebuildReplaySlots succeeds the three covered record
// classes become proven (request-completion, plus launch-intent and
// terminal-intent from the P139 evidence), while launch-identity and
// terminal-closure stay unproven and the legacy launch/terminal aggregates stay
// unproven because their strict AND still includes identity / closure;
// RecordRequest returns first-dispatch for a fresh declared requestId.
func TestP134C6SlotStoreDurabilityAndFirstDispatch(t *testing.T) {
	store, err := newAgentRunnerReplayStoreAt(t.TempDir())
	if err != nil {
		t.Fatalf("construct replay store: %v", err)
	}
	if got := store.PublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store request-completion durability = %s, want unproven before prebuild", got)
	}
	if got := store.LaunchIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store launch-intent durability = %s, want unproven before prebuild", got)
	}
	if got := store.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store launch-identity durability = %s, want unproven before prebuild", got)
	}
	if got := store.TerminalIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store terminal-intent durability = %s, want unproven before prebuild", got)
	}
	if got := store.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store terminal-closure durability = %s, want unproven before prebuild", got)
	}
	requestID := "request-p134-c6slot"
	record := replayStoreRequestRecord(t, requestID)
	requestPath, err := store.requestPath(requestID)
	if err != nil {
		t.Fatal(err)
	}
	decision, err := store.RecordRequest(record)
	if !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("unprebuilt RecordRequest error = %v, want durability unproven", err)
	}
	if decision != "" {
		t.Fatalf("unprebuilt RecordRequest decision = %q, want empty", decision)
	}
	if _, statErr := os.Stat(requestPath); !errors.Is(statErr, fs.ErrNotExist) {
		t.Fatalf("an unproven unprebuilt store must not create the request slot/file, stat err = %v", statErr)
	}
	state, err := store.State(requestID)
	if err != nil || state != AgentRunnerReplayStateAbsent {
		t.Fatalf("state after refused unprebuilt write = %s err=%v, want absent", state, err)
	}
	if err := store.PrebuildReplaySlots([]string{requestID}); err != nil {
		t.Fatalf("prebuild replay slots: %v", err)
	}
	if !store.slotsActive {
		t.Fatal("a completed prebuild must activate the slot path for this store")
	}
	if got := store.PublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("prebuilt store request-completion durability = %s, want proven", got)
	}
	if got := store.LaunchIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("launch-intent durability after prebuild = %s, want proven", got)
	}
	if got := store.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch-identity durability after prebuild = %s, want unproven", got)
	}
	if got := store.TerminalIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("terminal-intent durability after prebuild = %s, want proven", got)
	}
	if got := store.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal-closure durability after prebuild = %s, want unproven", got)
	}
	// The legacy aggregates stay unproven (strict AND over intent + identity /
	// closure).
	if got := store.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch aggregate after prebuild = %s, want unproven", got)
	}
	if got := store.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal aggregate after prebuild = %s, want unproven", got)
	}
	decision, err = store.RecordRequest(record)
	if err != nil {
		t.Fatalf("RecordRequest: %v", err)
	}
	if decision != AgentRunnerReplayDecisionFirstDispatch {
		t.Fatalf("RecordRequest decision = %s, want first-dispatch", decision)
	}
	state, err = store.State(requestID)
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if state != AgentRunnerReplayStateDispatchedUnknown {
		t.Fatalf("State = %s, want dispatched-unknown", state)
	}
	if payload, found, readErr := readReplaySlot(requestPath); readErr != nil || !found {
		t.Fatalf("published request slot: found=%t err=%v", found, readErr)
	} else if want := c6Payload(t, record); string(payload) != string(want) {
		t.Fatal("published request slot payload differs from the canonical JSONL record")
	}
}

// TestP134C6SlotDurabilityStaysUnprovenWhenPrebuildFails pins the fail-closed
// half: a failed PrebuildReplaySlots leaves both the slot path and the
// store-level R/C durability claim unproven, so RecordRequest refuses with zero
// writes.
func TestP134C6SlotDurabilityStaysUnprovenWhenPrebuildFails(t *testing.T) {
	store, err := newAgentRunnerReplayStoreAt(t.TempDir())
	if err != nil {
		t.Fatalf("construct replay store: %v", err)
	}
	if got := store.PublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store request-completion durability = %s, want unproven", got)
	}
	if got := store.LaunchIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store launch-intent durability = %s, want unproven", got)
	}
	if got := store.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store launch-identity durability = %s, want unproven", got)
	}
	if got := store.TerminalIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store terminal-intent durability = %s, want unproven", got)
	}
	if got := store.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store terminal-closure durability = %s, want unproven", got)
	}
	original := slotCreateFn
	slotCreateFn = func(string, string) (*os.File, error) {
		return nil, errors.New("injected slot creation failure")
	}
	t.Cleanup(func() { slotCreateFn = original })
	requestID := "request-p134-c6slot-failed-prebuild"
	if err := store.PrebuildReplaySlots([]string{requestID}); err == nil {
		t.Fatal("a prebuild whose slot creation fails must fail")
	}
	if store.slotsActive {
		t.Fatal("a failed prebuild must leave the store off the slot path")
	}
	if got := store.PublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("durability after failed prebuild = %s, want unproven", got)
	}
	if got := store.LaunchIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch-intent durability after failed prebuild = %s, want unproven", got)
	}
	if got := store.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch-identity durability after failed prebuild = %s, want unproven", got)
	}
	if got := store.TerminalIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal-intent durability after failed prebuild = %s, want unproven", got)
	}
	if got := store.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal-closure durability after failed prebuild = %s, want unproven", got)
	}
	record := replayStoreRequestRecord(t, requestID)
	decision, err := store.RecordRequest(record)
	if !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("RecordRequest after failed prebuild error = %v, want durability unproven", err)
	}
	if decision != "" {
		t.Fatalf("RecordRequest after failed prebuild decision = %q, want empty", decision)
	}
	requestPath, pathErr := store.requestPath(requestID)
	if pathErr != nil {
		t.Fatal(pathErr)
	}
	if _, statErr := os.Stat(requestPath); !errors.Is(statErr, fs.ErrNotExist) {
		t.Fatalf("a failed prebuild must leave no request slot/file behind, stat err = %v", statErr)
	}
	state, stateErr := store.State(requestID)
	if stateErr != nil || state != AgentRunnerReplayStateAbsent {
		t.Fatalf("state after failed prebuild = %s err=%v, want absent", state, stateErr)
	}
}

// TestP134C6SlotDurabilityActivatedOnReopenVerification pins that the reopen
// verification branch of PrebuildReplaySlots also lifts this store's claim to
// proven, and that the reopened store then publishes its first dispatch into
// the prebuilt slot.
func TestP134C6SlotDurabilityActivatedOnReopenVerification(t *testing.T) {
	root := t.TempDir()
	requestID := "request-p134-reopen"
	first, err := newAgentRunnerReplayStoreAt(root)
	if err != nil {
		t.Fatalf("construct first store: %v", err)
	}
	if err := first.PrebuildReplaySlots([]string{requestID}); err != nil {
		t.Fatalf("first prebuild: %v", err)
	}
	if got := first.PublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("first store durability = %s, want proven", got)
	}
	if got := first.LaunchIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("first store launch-intent durability = %s, want proven", got)
	}
	if got := first.TerminalIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("first store terminal-intent durability = %s, want proven", got)
	}
	if got := first.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("first store launch-identity durability = %s, want unproven", got)
	}
	if got := first.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("first store terminal-closure durability = %s, want unproven", got)
	}

	reopened, err := newAgentRunnerReplayStoreAt(root)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	if got := reopened.PublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("reopened store durability before prebuild = %s, want unproven", got)
	}
	if got := reopened.LaunchIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("reopened store launch-intent durability before prebuild = %s, want unproven", got)
	}
	if got := reopened.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("reopened store launch-identity durability before prebuild = %s, want unproven", got)
	}
	if got := reopened.TerminalIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("reopened store terminal-intent durability before prebuild = %s, want unproven", got)
	}
	if got := reopened.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("reopened store terminal-closure durability before prebuild = %s, want unproven", got)
	}
	if err := reopened.PrebuildReplaySlots([]string{requestID}); err != nil {
		t.Fatalf("reopen prebuild verification: %v", err)
	}
	if !reopened.slotsActive {
		t.Fatal("a successful reopen prebuild verification must activate the slot path")
	}
	if got := reopened.PublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("reopened store durability after prebuild = %s, want proven", got)
	}
	if got := reopened.LaunchIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("reopened store launch-intent durability after prebuild = %s, want proven", got)
	}
	if got := reopened.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("reopened store launch-identity durability after prebuild = %s, want unproven", got)
	}
	if got := reopened.TerminalIntentPublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("reopened store terminal-intent durability after prebuild = %s, want proven", got)
	}
	if got := reopened.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("reopened store terminal-closure durability after prebuild = %s, want unproven", got)
	}
	record := replayStoreRequestRecord(t, requestID)
	decision, err := reopened.RecordRequest(record)
	if err != nil || decision != AgentRunnerReplayDecisionFirstDispatch {
		t.Fatalf("reopened RecordRequest = %s err=%v, want first-dispatch", decision, err)
	}
}

// TestP134VolumePremiseProbeReadsMeasuredVolume pins that the premise-P volume
// probe really measures the local volume facts through kernel32 on this host
// (P134 fix round 4, HIGH): volume root, drive type fixed and NTFS filesystem.
func TestP134VolumePremiseProbeReadsMeasuredVolume(t *testing.T) {
	premise, err := probeP134VolumePremise(t.TempDir())
	if err != nil {
		t.Fatalf("probe volume premise: %v", err)
	}
	if premise.VolumeRoot == "" {
		t.Fatal("volume premise must report a volume root")
	}
	if premise.DriveType != "fixed" {
		t.Fatalf("volume premise driveType = %q, want fixed", premise.DriveType)
	}
	if !strings.EqualFold(premise.FileSystem, "NTFS") {
		t.Fatalf("volume premise fileSystem = %q, want NTFS", premise.FileSystem)
	}
	if !p134VolumePremiseSatisfied(premise) {
		t.Fatalf("measured premise %+v must satisfy premise P", premise)
	}
}

// TestP134C6SlotDurabilityStaysUnprovenOnPremisePVolumeMismatch pins the
// premise-P volume gate (P134 fix round 4, HIGH): a store whose root volume
// cannot be confirmed as local fixed disk + NTFS stays unproven even though the
// prebuild activated the slot path, and RecordRequest refuses with zero writes.
func TestP134C6SlotDurabilityStaysUnprovenOnPremisePVolumeMismatch(t *testing.T) {
	cases := []struct {
		name    string
		premise p134VolumePremise
		probe   error
	}{
		{
			name:    "remote-ntfs",
			premise: p134VolumePremise{VolumeRoot: `Z:\`, DriveType: "remote", FileSystem: "NTFS"},
		},
		{
			name:    "fixed-exfat",
			premise: p134VolumePremise{VolumeRoot: `C:\`, DriveType: "fixed", FileSystem: "exFAT"},
		},
		{
			name:    "missing-volume-root",
			premise: p134VolumePremise{VolumeRoot: "", DriveType: "fixed", FileSystem: "NTFS"},
		},
		{
			name:  "probe-error",
			probe: errors.New("injected volume probe failure"),
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			original := replayStoreVolumePremiseProbe
			premise := testCase.premise
			probeErr := testCase.probe
			replayStoreVolumePremiseProbe = func(string) (p134VolumePremise, error) {
				return premise, probeErr
			}
			t.Cleanup(func() { replayStoreVolumePremiseProbe = original })

			store, err := newAgentRunnerReplayStoreAt(t.TempDir())
			if err != nil {
				t.Fatalf("construct replay store: %v", err)
			}
			requestID := "request-p134-volume"
			if err := store.PrebuildReplaySlots([]string{requestID}); err != nil {
				t.Fatalf("prebuild replay slots: %v", err)
			}
			if !store.slotsActive {
				t.Fatal("a completed prebuild must still activate the slot path on a non-premise volume")
			}
			if got := store.PublicationDurability(); got != PublishDurabilityUnproven {
				t.Fatalf("durability on a non-premise volume = %s, want unproven", got)
			}
			if got := store.LaunchIntentPublicationDurability(); got != PublishDurabilityUnproven {
				t.Fatalf("launch-intent durability on a non-premise volume = %s, want unproven", got)
			}
			if got := store.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
				t.Fatalf("launch-identity durability on a non-premise volume = %s, want unproven", got)
			}
			if got := store.TerminalIntentPublicationDurability(); got != PublishDurabilityUnproven {
				t.Fatalf("terminal-intent durability on a non-premise volume = %s, want unproven", got)
			}
			if got := store.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
				t.Fatalf("terminal-closure durability on a non-premise volume = %s, want unproven", got)
			}
			request := replayStoreRequestRecord(t, requestID)
			decision, err := store.RecordRequest(request)
			if !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
				t.Fatalf("RecordRequest error = %v, want durability unproven", err)
			}
			if decision != "" {
				t.Fatalf("RecordRequest decision = %q, want empty", decision)
			}
			requestPath, _ := c6SlotPaths(t, store, requestID)
			if payload, found, readErr := readReplaySlot(requestPath); readErr != nil || found || payload != nil {
				t.Fatalf("a refused dispatch must not commit R: found=%t err=%v", found, readErr)
			}
			if raw := c6ReadFile(t, requestPath); len(raw) != replaySlotHeaderSize {
				t.Fatalf("R slot must stay an uncommitted prebuilt header, size=%d want %d", len(raw), replaySlotHeaderSize)
			}
			if state, stateErr := store.State(requestID); stateErr != nil || state != AgentRunnerReplayStateAbsent {
				t.Fatalf("state after a refused dispatch = %s err=%v, want absent", state, stateErr)
			}
		})
	}
}

// TestP134C6SlotDurabilityReadsAndDowngradesAreLocked is the MEDIUM regression
// (P134 fix round 4): after activation, a failed reopen revalidation downgrades
// the store, and RecordRequest must refuse with zero first write. The test also
// runs the durability read concurrently with repeated downgrade attempts so
// `go test -race` proves the read and the state transition share store.mu.
func TestP134C6SlotDurabilityReadsAndDowngradesAreLocked(t *testing.T) {
	root := t.TempDir()
	requestID := "request-p134-revalidate"
	store, err := newAgentRunnerReplayStoreAt(root)
	if err != nil {
		t.Fatalf("construct replay store: %v", err)
	}
	if err := store.PrebuildReplaySlots([]string{requestID}); err != nil {
		t.Fatalf("initial prebuild: %v", err)
	}
	if got := store.PublicationDurability(); got != PublishDurabilityProven {
		t.Fatalf("durability after initial prebuild = %s, want proven", got)
	}
	requestPath, completionPath := c6SlotPaths(t, store, requestID)
	if err := os.Remove(completionPath); err != nil {
		t.Fatalf("remove declared completion slot: %v", err)
	}

	var waitGroup sync.WaitGroup
	waitGroup.Add(2)
	go func() {
		defer waitGroup.Done()
		for i := 0; i < 64; i++ {
			_ = store.PublicationDurability()
		}
	}()
	go func() {
		defer waitGroup.Done()
		for i := 0; i < 64; i++ {
			if err := store.PrebuildReplaySlots([]string{requestID}); err == nil {
				t.Errorf("reopen revalidation with a missing slot must fail")
			}
		}
	}()
	waitGroup.Wait()

	if got := store.PublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("durability after failed revalidation = %s, want unproven", got)
	}
	if got := store.LaunchIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch-intent durability after failed revalidation = %s, want unproven", got)
	}
	if got := store.TerminalIntentPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal-intent durability after failed revalidation = %s, want unproven", got)
	}
	if got := store.LaunchIdentityPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch-identity durability after failed revalidation = %s, want unproven", got)
	}
	if got := store.TerminalClosurePublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal-closure durability after failed revalidation = %s, want unproven", got)
	}
	request := replayStoreRequestRecord(t, requestID)
	decision, err := store.RecordRequest(request)
	if !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("RecordRequest after downgrade error = %v, want durability unproven", err)
	}
	if decision != "" {
		t.Fatalf("RecordRequest after downgrade decision = %q, want empty", decision)
	}
	if payload, found, readErr := readReplaySlot(requestPath); readErr != nil || found || payload != nil {
		t.Fatalf("a downgraded store must not commit R: found=%t err=%v", found, readErr)
	}
	if raw := c6ReadFile(t, requestPath); len(raw) != replaySlotHeaderSize {
		t.Fatalf("R slot must stay an uncommitted prebuilt header, size=%d want %d", len(raw), replaySlotHeaderSize)
	}
	if state, stateErr := store.State(requestID); stateErr != nil || state != AgentRunnerReplayStateAbsent {
		t.Fatalf("state after downgrade = %s err=%v, want absent", state, stateErr)
	}
}

// TestP134C6EvidenceSourceTraceability pins premise P and the evidence bundle
// path in the evidence source text itself, so deleting the comment references
// turns this test red (the evidence entry alone cannot carry traceability).
func TestP134C6EvidenceSourceTraceability(t *testing.T) {
	const bundlePath = "docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/"
	if p134EvidenceBundlePath != bundlePath {
		t.Fatalf("p134EvidenceBundlePath = %q, want %q", p134EvidenceBundlePath, bundlePath)
	}
	sourceBytes, err := os.ReadFile("agent_runner_replay_store_c6_evidence.go")
	if err != nil {
		t.Fatalf("read evidence source: %v", err)
	}
	source := string(sourceBytes)
	for _, needle := range []string{
		"//go:build windows && c6slot",
		bundlePath,
		"Premise P",
		"Windows host",
		"NTFS",
		"process kill",
		"page cache",
		"~1 KiB",
		"N=5",
		"NOT power loss",
		"PrebuildReplaySlots",
		"launch and terminal",
		"NOT covered",
	} {
		if !strings.Contains(source, needle) {
			t.Fatalf("evidence source is missing premise/evidence token %q", needle)
		}
	}
}

// TestP141C6SlotIntentGatesProvenIdentityClosureRefuse pins the P141
// record-class granularity on an activated c6slot store: prebuild proves the
// three covered classes (R/C, launch-intent, terminal-intent), so RecordRequest,
// RecordLaunchReceipt and RecordTerminalIntent publish, while launch-identity
// and terminal-closure stay independently gated and refuse with their exact
// refusal wording and zero writes.
func TestP141C6SlotIntentGatesProvenIdentityClosureRefuse(t *testing.T) {
	requestID := "request-p141-granularity"
	store := c6PrebuiltStore(t, requestID)
	request := replayStoreRequestRecord(t, requestID)
	if decision, err := store.RecordRequest(request); err != nil || decision != AgentRunnerReplayDecisionFirstDispatch {
		t.Fatalf("RecordRequest = decision=%q err=%v, want first-dispatch", decision, err)
	}
	receipt := launchReceiptRecordFor(t, request)
	if decision, err := store.RecordLaunchReceipt(receipt); err != nil || decision != AgentRunnerLaunchDecisionFirstLaunch {
		t.Fatalf("RecordLaunchReceipt = decision=%q err=%v, want first-launch", decision, err)
	}
	identityPath, err := store.launchIdentityPath(receipt.Receipt.LaunchID)
	if err != nil {
		t.Fatal(err)
	}
	identity := launchIdentityRecordFor(t, receipt)
	if replay, err := store.RecordLaunchIdentity(identity); replay || !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("RecordLaunchIdentity = replay=%t err=%v, want durability unproven", replay, err)
	} else if want := "AgentRunner replay store publication durability unproven: process identity publication"; err.Error() != want {
		t.Fatalf("identity refusal error = %q, want exact %q", err.Error(), want)
	}
	if _, statErr := os.Stat(identityPath); !errors.Is(statErr, fs.ErrNotExist) {
		t.Fatalf("a refused identity publication must not create an identity file, stat error = %v", statErr)
	}
	intent := terminalIntentRecordFor(t, request, "completion-p141")
	if decision, err := store.RecordTerminalIntent(intent); err != nil || decision != AgentRunnerTerminalIntentDecisionFirst {
		t.Fatalf("RecordTerminalIntent = decision=%q err=%v, want first-intent", decision, err)
	}
	closurePath, err := store.terminalClosurePath(requestID)
	if err != nil {
		t.Fatal(err)
	}
	closure := terminalClosureRecordFor(t, intent)
	if replay, err := store.RecordTerminalClosure(closure); replay || !errors.Is(err, ErrAgentRunnerReplayStoreDurabilityUnproven) {
		t.Fatalf("RecordTerminalClosure = replay=%t err=%v, want durability unproven", replay, err)
	} else if want := "AgentRunner replay store publication durability unproven: terminal closure publication"; err.Error() != want {
		t.Fatalf("closure refusal error = %q, want exact %q", err.Error(), want)
	}
	if _, statErr := os.Stat(closurePath); !errors.Is(statErr, fs.ErrNotExist) {
		t.Fatalf("a refused closure publication must not create a closure file, stat error = %v", statErr)
	}
}

// TestP141C6EvidenceP139SourceTraceability pins the P139 evidence bundle path and
// the premise-P tokens in the evidence source text itself, so deleting the
// comment references turns this test red.
func TestP141C6EvidenceP139SourceTraceability(t *testing.T) {
	const bundlePath = "docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/"
	if p139EvidenceBundlePath != bundlePath {
		t.Fatalf("p139EvidenceBundlePath = %q, want %q", p139EvidenceBundlePath, bundlePath)
	}
	sourceBytes, err := os.ReadFile("agent_runner_replay_store_c6_evidence.go")
	if err != nil {
		t.Fatalf("read evidence source: %v", err)
	}
	source := string(sourceBytes)
	// Scope the token assertions to the P139 premise block (from its marker up
	// to the following Boundary: line) so a token only present in the P134
	// comment block cannot satisfy them by compensation.
	start := strings.Index(source, "P139 premise P")
	if start < 0 {
		t.Fatal("evidence source is missing the P139 premise block marker")
	}
	endRelative := strings.Index(source[start:], "Boundary:")
	if endRelative < 0 {
		t.Fatal("evidence source is missing the Boundary: line after the P139 premise block")
	}
	p139Block := source[start : start+endRelative]
	for _, needle := range []string{
		bundlePath,
		"P139-S2-LT-DURABILITY-SLOT-EVIDENCE",
		"premise P",
		"Windows host",
		"NTFS",
		"process kill",
		"page cache",
		"NOT power loss",
		"N=5",
		"PrebuildReplaySlots",
		"632",
		"2312",
		"648",
		"2328",
		"16-byte",
		"NOT covered",
	} {
		if !strings.Contains(p139Block, needle) {
			t.Fatalf("P139 premise block is missing token %q", needle)
		}
	}
}
