//go:build !windows

package adapters

// PublicationDurabilityPremiseSatisfiedForRoot is the fail-closed non-Windows
// stub. Premise P is a Windows local fixed NTFS volume premise, so no root can
// satisfy it on another platform.
func PublicationDurabilityPremiseSatisfiedForRoot(string) bool {
	return false
}
