//go:build !windows

package adapters

import "os"

func replayStorePublicationDurability() PublishDurability {
	return PublishDurabilityProven
}

// replayStoreInitialPublicationDurability keeps the Unix constructor proven,
// byte for byte the existing platform default.
func replayStoreInitialPublicationDurability() PublishDurability {
	return replayStorePublicationDurability()
}

// replayStoreLaunchPublicationDurability keeps the local Unix filesystem premise
// instance proven for the launch record class (the same premise the R/C class
// already satisfies: new link created and parent directory fsync succeeded).
func replayStoreLaunchPublicationDurability() PublishDurability {
	return PublishDurabilityProven
}

// replayStoreTerminalPublicationDurability keeps the local Unix filesystem premise
// instance proven for the terminal record class.
func replayStoreTerminalPublicationDurability() PublishDurability {
	return PublishDurabilityProven
}

func syncReplayStoreParentDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return err
	}
	defer directory.Close()
	return directory.Sync()
}
