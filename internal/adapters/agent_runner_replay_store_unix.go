//go:build !windows

package adapters

import "os"

// Every record class resolves proven on Unix: the local Unix filesystem premise
// instance (new link created and parent-directory fsync succeeded) is the same
// premise the R/C class already satisfies, so the five-name closed set is
// behavior-conserving with the pre-split class-level proven default.
func replayStorePublicationDurability() PublishDurability {
	return PublishDurabilityProven
}

func replayStoreLaunchIntentPublicationDurability() PublishDurability {
	return PublishDurabilityProven
}

func replayStoreLaunchIdentityPublicationDurability() PublishDurability {
	return PublishDurabilityProven
}

func replayStoreTerminalIntentPublicationDurability() PublishDurability {
	return PublishDurabilityProven
}

func replayStoreTerminalClosurePublicationDurability() PublishDurability {
	return PublishDurabilityProven
}

// replayStoreInitialPublicationDurability keeps the Unix constructor proven,
// byte for byte the existing platform default.
func replayStoreInitialPublicationDurability() PublishDurability {
	return replayStorePublicationDurability()
}

// replayStoreInitialLaunchIntentPublicationDurability keeps the Unix constructor
// proven for the launch-intent record class.
func replayStoreInitialLaunchIntentPublicationDurability() PublishDurability {
	return replayStoreLaunchIntentPublicationDurability()
}

// replayStoreInitialLaunchIdentityPublicationDurability keeps the Unix
// constructor proven for the launch-identity record class.
func replayStoreInitialLaunchIdentityPublicationDurability() PublishDurability {
	return replayStoreLaunchIdentityPublicationDurability()
}

// replayStoreInitialTerminalIntentPublicationDurability keeps the Unix
// constructor proven for the terminal-intent record class.
func replayStoreInitialTerminalIntentPublicationDurability() PublishDurability {
	return replayStoreTerminalIntentPublicationDurability()
}

// replayStoreInitialTerminalClosurePublicationDurability keeps the Unix
// constructor proven for the terminal-closure record class.
func replayStoreInitialTerminalClosurePublicationDurability() PublishDurability {
	return replayStoreTerminalClosurePublicationDurability()
}

func syncReplayStoreParentDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return err
	}
	defer directory.Close()
	return directory.Sync()
}
