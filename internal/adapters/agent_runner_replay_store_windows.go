//go:build windows

package adapters

import "runtime"

// replayStorePublicationDurability resolves the R/C record-class durability
// through the evidence-driven resolver on Windows. The shared production
// evidence set is empty on the default Windows build, so the result is unproven
// there; the windows && c6slot build populates the request-completion entry in
// agent_runner_replay_store_c6_evidence.go.
func replayStorePublicationDurability() PublishDurability {
	return PublicationDurabilityFor(runtime.GOOS, "", RecordClassRequestCompletion)
}

// replayStoreLaunchIntentPublicationDurability resolves the launch-intent
// record-class durability on Windows. The default Windows build has no entry
// (unproven); the windows && c6slot build carries the P139 launch-intent entry.
func replayStoreLaunchIntentPublicationDurability() PublishDurability {
	return PublicationDurabilityFor(runtime.GOOS, "", RecordClassLaunchIntent)
}

// replayStoreLaunchIdentityPublicationDurability resolves the launch-identity
// record-class durability on Windows. No launch-identity evidence exists on any
// Windows build, so it is always unproven and never inherits launch-intent.
func replayStoreLaunchIdentityPublicationDurability() PublishDurability {
	return PublicationDurabilityFor(runtime.GOOS, "", RecordClassLaunchIdentity)
}

// replayStoreTerminalIntentPublicationDurability resolves the terminal-intent
// record-class durability on Windows. The default Windows build has no entry
// (unproven); the windows && c6slot build carries the P139 terminal-intent entry.
func replayStoreTerminalIntentPublicationDurability() PublishDurability {
	return PublicationDurabilityFor(runtime.GOOS, "", RecordClassTerminalIntent)
}

// replayStoreTerminalClosurePublicationDurability resolves the terminal-closure
// record-class durability on Windows. No terminal-closure evidence exists on
// any Windows build, so it is always unproven and never inherits terminal-intent.
func replayStoreTerminalClosurePublicationDurability() PublishDurability {
	return PublicationDurabilityFor(runtime.GOOS, "", RecordClassTerminalClosure)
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

// replayStoreInitialLaunchIntentPublicationDurability starts the c6slot build
// unproven until the store's own prebuild activates the intent gates; the
// default Windows build takes the resolver result (unproven, no entry).
func replayStoreInitialLaunchIntentPublicationDurability() PublishDurability {
	if replayStoreC6SlotBuild {
		return PublishDurabilityUnproven
	}
	return replayStoreLaunchIntentPublicationDurability()
}

// replayStoreInitialLaunchIdentityPublicationDurability starts the c6slot build
// unproven and takes the resolver result otherwise. Both Windows builds resolve
// unproven (no evidence entry), so this class is never lifted by activation.
func replayStoreInitialLaunchIdentityPublicationDurability() PublishDurability {
	if replayStoreC6SlotBuild {
		return PublishDurabilityUnproven
	}
	return replayStoreLaunchIdentityPublicationDurability()
}

// replayStoreInitialTerminalIntentPublicationDurability starts the c6slot build
// unproven until the store's own prebuild activates the intent gates; the
// default Windows build takes the resolver result (unproven, no entry).
func replayStoreInitialTerminalIntentPublicationDurability() PublishDurability {
	if replayStoreC6SlotBuild {
		return PublishDurabilityUnproven
	}
	return replayStoreTerminalIntentPublicationDurability()
}

// replayStoreInitialTerminalClosurePublicationDurability starts the c6slot build
// unproven and takes the resolver result otherwise. Both Windows builds resolve
// unproven (no evidence entry), so this class is never lifted by activation.
func replayStoreInitialTerminalClosurePublicationDurability() PublishDurability {
	if replayStoreC6SlotBuild {
		return PublishDurabilityUnproven
	}
	return replayStoreTerminalClosurePublicationDurability()
}
