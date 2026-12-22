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

// TestP134PublicationDurabilityWiringC6Slot pins the scheme X wiring: the
// windows && c6slot build carries exactly one production evidence entry for
// (windows, "", request-completion), and no other platform, premise or record
// class is covered (anti-extrapolation).
func TestP134PublicationDurabilityWiringC6Slot(t *testing.T) {
	if got := len(publicationDurabilityProductionEvidence); got != 1 {
		t.Fatalf("c6slot production evidence set has %d entries, want exactly 1", got)
	}
	want := publicationDurabilityEvidence{
		Platform:           "windows",
		Premise:            "",
		RecordClass:        RecordClassRequestCompletion,
		InjectionEvidence:  true,
		DiscriminatingGate: true,
		MechanismEvidence:  true,
		Counterexample:     false,
	}
	if got := publicationDurabilityProductionEvidence[0]; got != want {
		t.Fatalf("production evidence entry = %+v, want %+v", got, want)
	}
	if got := PublicationDurabilityFor("windows", "", RecordClassRequestCompletion); got != PublishDurabilityProven {
		t.Fatalf("PublicationDurabilityFor(windows, \"\", request-completion) = %s, want proven", got)
	}
	// A different premise must not match the entry.
	if got := PublicationDurabilityFor("windows", "other-premise", RecordClassRequestCompletion); got != PublishDurabilityUnproven {
		t.Fatalf("other premise resolved to %s, want unproven", got)
	}
	// The R/C evidence never covers launch or terminal.
	for _, recordClass := range []AgentRunnerReplayRecordClass{RecordClassLaunch, RecordClassTerminal} {
		if got := PublicationDurabilityFor("windows", "", recordClass); got != PublishDurabilityUnproven {
			t.Fatalf("windows record class %q resolved to %s, want unproven", recordClass, got)
		}
	}
	// The R/C evidence never covers another platform.
	if got := PublicationDurabilityFor("linux", "local-unix-filesystem", RecordClassRequestCompletion); got != PublishDurabilityUnproven {
		t.Fatalf("linux request-completion resolved to %s, want unproven", got)
	}
}

// TestP134C6SlotStoreDurabilityAndFirstDispatch pins the prebuild-bound store
// durability on the windows && c6slot build (P134 fix round 3, MEDIUM): a fresh
// store is unproven and refuses RecordRequest with zero writes (nothing was
// prebuilt, so it would take the ordinary JSONL path the evidence does not
// cover); after its own PrebuildReplaySlots succeeds the store becomes proven
// (R/C only; launch/terminal stay unproven) and RecordRequest returns
// first-dispatch for a fresh declared requestId.
func TestP134C6SlotStoreDurabilityAndFirstDispatch(t *testing.T) {
	store, err := newAgentRunnerReplayStoreAt(t.TempDir())
	if err != nil {
		t.Fatalf("construct replay store: %v", err)
	}
	if got := store.PublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("fresh store request-completion durability = %s, want unproven before prebuild", got)
	}
	if got := store.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch durability = %s, want unproven", got)
	}
	if got := store.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal durability = %s, want unproven", got)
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
	if got := store.LaunchPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("launch durability after prebuild = %s, want unproven", got)
	}
	if got := store.TerminalPublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("terminal durability after prebuild = %s, want unproven", got)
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

	reopened, err := newAgentRunnerReplayStoreAt(root)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	if got := reopened.PublicationDurability(); got != PublishDurabilityUnproven {
		t.Fatalf("reopened store durability before prebuild = %s, want unproven", got)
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
