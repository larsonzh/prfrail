//go:build windows

package adapters

import "runtime"

// replayStorePublicationDurability resolves the R/C record-class durability
// through the evidence-driven resolver on Windows. The production evidence set
// is empty, so the result is always unproven.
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
