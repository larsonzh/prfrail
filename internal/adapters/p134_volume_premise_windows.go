//go:build windows

package adapters

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

// This file measures the premise-P volume facts of an evidence path on Windows
// (P134 fix round 4, HIGH). Premise P requires the evidence to live on a local
// fixed disk formatted with NTFS; both the evidence producer (premise.json) and
// the c6slot activation gate (activateReplaySlotsLocked) read the measured facts
// through this file instead of repeating a fixed text claim.
//
// The probe uses only kernel32 through syscall: GetVolumePathNameW resolves the
// mount point of an existing path, GetDriveTypeW reports the drive class and
// GetVolumeInformationW reports the filesystem name. No new dependency is added.

const (
	p134DriveUnknown   = 0
	p134DriveNoRootDir = 1
	p134DriveRemovable = 2
	p134DriveFixed     = 3
	p134DriveRemote    = 4
	p134DriveCDROM     = 5
	p134DriveRAMDisk   = 6
)

// p134VolumePremise is the measured premise-P volume fact set persisted in
// premise.json and re-checked by the verifier.
type p134VolumePremise struct {
	VolumeRoot string `json:"volumeRoot"`
	DriveType  string `json:"driveType"`
	FileSystem string `json:"fileSystem"`
}

var (
	p134VolumeKernel32            = syscall.NewLazyDLL("kernel32.dll")
	p134ProcGetVolumePathNameW    = p134VolumeKernel32.NewProc("GetVolumePathNameW")
	p134ProcGetDriveTypeW         = p134VolumeKernel32.NewProc("GetDriveTypeW")
	p134ProcGetVolumeInformationW = p134VolumeKernel32.NewProc("GetVolumeInformationW")
)

func p134VolumeDriveTypeName(driveType uint32) string {
	switch driveType {
	case p134DriveFixed:
		return "fixed"
	case p134DriveRemovable:
		return "removable"
	case p134DriveRemote:
		return "remote"
	case p134DriveCDROM:
		return "cdrom"
	case p134DriveRAMDisk:
		return "ramdisk"
	case p134DriveNoRootDir:
		return "no-root"
	case p134DriveUnknown:
		return "unknown"
	default:
		return "unknown"
	}
}

// p134VolumePremiseSatisfied reports whether a measured volume satisfies
// premise P: local fixed drive with NTFS.
func p134VolumePremiseSatisfied(premise p134VolumePremise) bool {
	return premise.VolumeRoot != "" && premise.DriveType == "fixed" && strings.EqualFold(premise.FileSystem, "NTFS")
}

// PublicationDurabilityPremiseSatisfiedForRoot reports whether the volume of
// root can be confirmed side-effect-free to satisfy premise P (local fixed
// drive + NTFS) through the same kernel32 volume probe the c6slot activation
// gate uses. The probe resolves the nearest existing ancestor/root path. An
// empty, relative, missing-volume or unprobeable root returns false
// (fail-closed). It performs no write and no mutation.
func PublicationDurabilityPremiseSatisfiedForRoot(root string) bool {
	if strings.TrimSpace(root) == "" || !filepath.IsAbs(root) {
		return false
	}
	premise, err := probeP134VolumePremise(root)
	if err != nil {
		return false
	}
	return p134VolumePremiseSatisfied(premise)
}

// p134PremiseStat and p134PremiseLstat are the os.Stat/os.Lstat seams used by
// the nearest-existing-ancestor resolution. Tests swap them to exercise the
// whitelisted not-exist error class without depending on host permissions.
var (
	p134PremiseStat  = os.Stat
	p134PremiseLstat = os.Lstat
)

func p134PremiseNotExist(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || os.IsNotExist(err)
}

// p134ExistingComponentsResolvable walks every existing component of path from
// the volume root down. A component that exists as an unresolvable reparse
// point (dangling junction or symlink) fails here instead of being skipped by
// walking up to its parent, which would let an unprobeable path under a fixed
// NTFS parent falsely satisfy premise P (P134 fix round 6, MEDIUM).
func p134ExistingComponentsResolvable(path string) error {
	volume := filepath.VolumeName(path)
	if volume == "" {
		return fmt.Errorf("volume premise path has no volume: %s", path)
	}
	root := volume + string(filepath.Separator)
	if _, err := p134PremiseLstat(root); err != nil {
		return fmt.Errorf("volume premise volume root is not probeable: %s: %w", root, err)
	}
	if _, err := p134PremiseStat(root); err != nil {
		return fmt.Errorf("volume premise volume root is not resolvable: %s: %w", root, err)
	}
	rest := strings.TrimPrefix(path, volume)
	parts := strings.FieldsFunc(rest, func(r rune) bool { return r == '\\' || r == '/' })
	current := root
	for _, part := range parts {
		current = filepath.Join(current, part)
		if _, err := p134PremiseLstat(current); err != nil {
			if p134PremiseNotExist(err) {
				// The first missing component means deeper components cannot exist.
				return nil
			}
			return fmt.Errorf("volume premise path component is not probeable: %s: %w", current, err)
		}
		if _, err := p134PremiseStat(current); err != nil {
			return fmt.Errorf("volume premise path component is not resolvable: %s: %w", current, err)
		}
	}
	return nil
}

func p134NearestExistingPath(path string) (string, error) {
	cleaned := filepath.Clean(path)
	if !filepath.IsAbs(cleaned) {
		return "", fmt.Errorf("volume premise path must be absolute: %s", path)
	}
	if err := p134ExistingComponentsResolvable(cleaned); err != nil {
		return "", err
	}
	current := cleaned
	for {
		_, err := p134PremiseStat(current)
		if err == nil {
			return current, nil
		}
		if !p134PremiseNotExist(err) {
			// Only a whitelisted not-exist error may walk up to the parent; a
			// permission error, invalid name, loop or unprobeable reparse point
			// fails closed.
			return "", fmt.Errorf("volume premise path is not probeable: %s: %w", current, err)
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", fmt.Errorf("volume premise path has no existing ancestor: %s", path)
		}
		current = parent
	}
}

// probeP134VolumePremise measures the volume root, drive type and filesystem of
// path's volume. It returns an error when the volume cannot be confirmed, which
// callers must treat as "premise P not satisfied".
func probeP134VolumePremise(path string) (p134VolumePremise, error) {
	if strings.TrimSpace(path) == "" {
		return p134VolumePremise{}, errors.New("volume premise path is empty")
	}
	existing, err := p134NearestExistingPath(path)
	if err != nil {
		return p134VolumePremise{}, err
	}
	existingPtr, err := syscall.UTF16PtrFromString(existing)
	if err != nil {
		return p134VolumePremise{}, err
	}
	volumeBuffer := make([]uint16, 1024)
	// GetVolumePathNameW returns BOOL, not a length: nonzero succeeded and the
	// null-terminated volume root is written into the buffer.
	succeeded, _, callErr := p134ProcGetVolumePathNameW.Call(
		uintptr(unsafe.Pointer(existingPtr)),
		uintptr(unsafe.Pointer(&volumeBuffer[0])),
		uintptr(len(volumeBuffer)),
	)
	if succeeded == 0 {
		if callErr == syscall.Errno(0) {
			return p134VolumePremise{}, errors.New("GetVolumePathNameW failed without reporting an error")
		}
		return p134VolumePremise{}, callErr
	}
	volumeRoot := syscall.UTF16ToString(volumeBuffer)
	if volumeRoot == "" {
		return p134VolumePremise{}, errors.New("GetVolumePathNameW returned an empty volume root")
	}
	rootPtr, err := syscall.UTF16PtrFromString(volumeRoot)
	if err != nil {
		return p134VolumePremise{}, err
	}
	driveTypeRaw, _, _ := p134ProcGetDriveTypeW.Call(uintptr(unsafe.Pointer(rootPtr)))
	fileSystemBuffer := make([]uint16, 1024)
	infoResult, _, infoErr := p134ProcGetVolumeInformationW.Call(
		uintptr(unsafe.Pointer(rootPtr)),
		0,
		0,
		0,
		0,
		0,
		uintptr(unsafe.Pointer(&fileSystemBuffer[0])),
		uintptr(len(fileSystemBuffer)),
	)
	if infoResult == 0 {
		if infoErr == syscall.Errno(0) {
			return p134VolumePremise{}, errors.New("GetVolumeInformationW failed without reporting an error")
		}
		return p134VolumePremise{}, infoErr
	}
	fileSystem := syscall.UTF16ToString(fileSystemBuffer)
	return p134VolumePremise{
		VolumeRoot: volumeRoot,
		DriveType:  p134VolumeDriveTypeName(uint32(driveTypeRaw)),
		FileSystem: fileSystem,
	}, nil
}
