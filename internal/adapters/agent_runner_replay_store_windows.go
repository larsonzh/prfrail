//go:build windows

package adapters

import "runtime"

// replayStorePublicationDurability resolves the R/C record-class durability
// through the evidence-driven resolver on Windows. The shared production
// evidence set is empty on the default Windows build, so the result is unproven
// there; the windows && c6slot build populates the single request-completion
// entry in agent_runner_replay_store_c6_evidence.go.
func replayStorePublicationDurability() PublishDurability {
	return PublicationDurabilityFor(runtime.GOOS, "", RecordClassRequestCompletion)
}

// replayStoreLaunchPublicationDurability resolves the launch record-class
// durability on Windows. No launch-class evidence exists, so it is unproven.
func replayStoreLaunchPublicationDurability() PublishDurability {
	return PublicationDurabilityFor(runtime.GOOS, "", RecordClassLaunch)
}

// replayStoreTerminalPublicationDurability resolves the terminal record-class
// durability on Windows. No terminal-class evidence exists, so it is unproven.
func replayStoreTerminalPublicationDurability() PublishDurability {
	return PublicationDurabilityFor(runtime.GOOS, "", RecordClassTerminal)
}

func syncReplayStoreParentDirectory(string) error {
	return nil
}

// replayStoreC6SlotBuild is set by the windows && c6slot evidence init. The
// c6slot build keeps every freshly constructed store unproven until its own
// PrebuildReplaySlots succeeds; the default Windows build leaves this false and
// keeps the resolver result unchanged.
var replayStoreC6SlotBuild bool

// replayStoreInitialPublicationDurability keeps the default Windows constructor
// unchanged (resolver result) while the c6slot build starts unproven until the
// prebuild activates the proven path.
func replayStoreInitialPublicationDurability() PublishDurability {
	if replayStoreC6SlotBuild {
		return PublishDurabilityUnproven
	}
	return replayStorePublicationDurability()
}
