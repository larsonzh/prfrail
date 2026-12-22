//go:build windows && c6slot

package adapters

// P134 production evidence wiring (scheme X). This file is compiled only for
// windows && c6slot; the shared declaration
// publicationDurabilityProductionEvidence stays empty in every other build, so
// the default Windows build and every Unix build keep resolving every
// (platform, premise, record class) unit to unproven and keep refusing
// RecordRequest (fail-closed).
//
// The single evidence entry below covers the request-completion record class
// (R/C slot files) on Windows under premise P. Launch and terminal record
// classes have no entry and never inherit this one (CONTRACTS.md record-class
// coverage boundary).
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
// Boundary: does not cover power loss, physical hardware or firmware write-back,
// other platforms, other filesystems, SMB or shared volumes, elevated runs,
// launch/terminal record classes, or long-term guarantees.
//
// Evidence bundle: docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/

// p134EvidenceBundlePath is the repository-relative evidence bundle the
// production evidence entry is traceable to.
const p134EvidenceBundlePath = "docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/"

func init() {
	publicationDurabilityProductionEvidence = []publicationDurabilityEvidence{{
		Platform:           "windows",
		Premise:            "",
		RecordClass:        RecordClassRequestCompletion,
		InjectionEvidence:  true,
		DiscriminatingGate: true,
		MechanismEvidence:  true,
		Counterexample:     false,
	}}
}
