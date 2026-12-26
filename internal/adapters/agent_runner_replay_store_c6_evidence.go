//go:build windows && c6slot

package adapters

// P134/P139 production evidence wiring at record-class granularity. This file is
// compiled only for windows && c6slot; the shared declaration
// publicationDurabilityProductionEvidence stays empty in every other build.
// The default Windows build resolves all five record classes to unproven and
// keeps refusing RecordRequest (fail-closed). On Unix the shared evidence
// resolver is likewise empty, but the Unix store keeps its own
// local-filesystem-premise proven behaviour (conserved).
//
// The three entries below cover exactly three record classes on Windows under
// premise P: request-completion (R/C slot files, P134), launch-intent (L slot,
// P139) and terminal-intent (T slot, P139). The five-name closed set also has
// launch-identity and terminal-closure; neither has an entry, so both are
// independently gated and always refuse until their own evidence covers them.
// A launch-intent entry never lifts launch-identity, a terminal-intent entry
// never lifts terminal-closure, and no platform, premise or record class may be
// extrapolated from another. The legacy launch and terminal aggregate classes
// are NOT covered as aggregates; the two intent entries cover only their own
// record class.
//
// Premise P (frozen; the single authority for its measured values is
// docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/premise.json):
//
//   - host/platform: Windows host (single host), local NTFS volume on the local
//     storage stack; no VM, no network proxy, zero probes.
//   - build: windows && c6slot (C6 prebuilt slots active through
//     PrebuildReplaySlots).
//   - injection: process kill (TerminateProcess via os.Process.Kill); the OS
//     page cache is retained. This is NOT power loss.
//   - payload: record-level ~1 KiB (16-byte slot header plus canonical JSONL
//     record; exact measured bytes are frozen in premise.json).
//   - matrix: 10 cells (R/C record class x 5 slot stages) x N=5 rounds = 50
//     rounds.
//   - record class coverage: request-completion only; launch and terminal are
//     NOT covered.
//
// P139 premise P (launch-intent and terminal-intent; the single authority for
// its measured values is
// docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/):
//
//   - host/platform: Windows host, local fixed NTFS volume.
//   - build: windows && c6slot (C6 prebuilt slots active through
//     PrebuildReplaySlots, four slots R/C/L/T).
//   - injection: real child-process kill with the OS page cache retained; this
//     is NOT power loss.
//   - payload: launch-intent L net payload 632 B (slot total 648 B = 16-byte
//     slot header + 632 B); terminal-intent T net payload 2312 B (slot total
//     2328 B = 16-byte slot header + 2312 B); payloads are canonical JSONL
//     records.
//   - matrix: each class 25 rounds (5 stages x N=5).
//   - controls: negative 20/20 absent, positive 10/10 dispatched-unknown,
//     mechanism 5/5 + 5/5, corruption 0, orphans 0; 95% one-sided upper bound
//     ~45.1%.
//   - record class coverage: launch-intent and terminal-intent only;
//     launch-identity and terminal-closure are NOT covered.
//
// Boundary: does not cover power loss, physical hardware or firmware write-back,
// other platforms, other filesystems, SMB or shared volumes, elevated runs,
// launch-identity and terminal-closure record classes, or long-term guarantees.
//
// Evidence bundles:
// docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/
// docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/

// p134EvidenceBundlePath is the repository-relative evidence bundle the
// request-completion production evidence entry is traceable to.
const p134EvidenceBundlePath = "docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/"

// p139EvidenceBundlePath is the repository-relative evidence bundle the
// launch-intent and terminal-intent production evidence entries are traceable to.
const p139EvidenceBundlePath = "docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/"

func init() {
	publicationDurabilityProductionEvidence = []publicationDurabilityEvidence{
		{
			Platform:           "windows",
			Premise:            "",
			RecordClass:        RecordClassRequestCompletion,
			InjectionEvidence:  true,
			DiscriminatingGate: true,
			MechanismEvidence:  true,
			Counterexample:     false,
		},
		{
			Platform:           "windows",
			Premise:            "",
			RecordClass:        RecordClassLaunchIntent,
			InjectionEvidence:  true,
			DiscriminatingGate: true,
			MechanismEvidence:  true,
			Counterexample:     false,
		},
		{
			Platform:           "windows",
			Premise:            "",
			RecordClass:        RecordClassTerminalIntent,
			InjectionEvidence:  true,
			DiscriminatingGate: true,
			MechanismEvidence:  true,
			Counterexample:     false,
		},
	}
}
