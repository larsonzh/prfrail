//go:build linux

package guard

// S2 managed-identity test, Linux half. The identity derivation is Windows-only in
// S2, so every non-current kind must be refused with ErrSpawnOwnership before any
// child exists.

import (
	"context"
	"errors"
	"testing"
)

// TestStartRejectsManagedIdentityKindsLinux pins the fail-closed refusal: a
// restricted, dedicated, appcontainer or unknown kind is refused on Linux instead of
// silently running as the operator.
func TestStartRejectsManagedIdentityKindsLinux(t *testing.T) {
	for _, kind := range []IdentityKind{IdentityRestricted, IdentityDedicated, IdentityAppContainer, IdentityKind("bogus")} {
		process, err := preparePlatformProcess()
		if err != nil {
			t.Fatalf("prepare the platform process for kind %q: %v", kind, err)
		}
		command, startErr := process.start(&ProcessSpec{
			Command:  "true",
			Identity: ProcessIdentitySpec{Kind: kind},
		})
		if command != nil {
			t.Fatalf("kind %q produced a managed command", kind)
		}
		if !errors.Is(startErr, ErrSpawnOwnership) {
			t.Fatalf("kind %q must refuse with ErrSpawnOwnership, got %v", kind, startErr)
		}
	}
}

// TestStartRejectsCurrentIdentityOptionsLinux pins G-6's Linux half (R2-5): the
// current identity carries no identity options, so a spec that names an account or
// a SID list is refused with ErrSpawnOwnership instead of having its options
// silently ignored. The rule is the same helper the Windows derivation uses.
func TestStartRejectsCurrentIdentityOptionsLinux(t *testing.T) {
	for _, testCase := range []struct {
		name string
		spec ProcessIdentitySpec
	}{
		{name: "zero kind with an account", spec: ProcessIdentitySpec{Account: "someone"}},
		{name: "explicit current with deny-only SIDs", spec: ProcessIdentitySpec{Kind: IdentityCurrent, DenyOnlySIDs: []string{"S-1-1-0"}}},
		{name: "zero kind with restricting SIDs", spec: ProcessIdentitySpec{RestrictedSIDs: []string{"S-1-1-0"}}},
	} {
		process, err := preparePlatformProcess()
		if err != nil {
			t.Fatalf("prepare the platform process: %v", err)
		}
		command, startErr := process.start(&ProcessSpec{
			Command:  "true",
			Identity: testCase.spec,
		})
		if command != nil {
			t.Fatalf("%s produced a managed command", testCase.name)
		}
		if !errors.Is(startErr, ErrSpawnOwnership) {
			t.Fatalf("%s must refuse with ErrSpawnOwnership, got %v", testCase.name, startErr)
		}
	}
}

// TestStartManagedNonCurrentRefusesBeforeOnSpawnLinux pins the ordering: a refused
// identity produces no process at all, so the OnSpawn hook - which writes the
// durable starting marker - must never run.
func TestStartManagedNonCurrentRefusesBeforeOnSpawnLinux(t *testing.T) {
	hookRan := false
	process, err := StartManaged(context.Background(), ProcessSpec{
		Command:  "true",
		Identity: ProcessIdentitySpec{Kind: IdentityRestricted},
		OnSpawn: func(context.Context, ProcessIdentity) error {
			hookRan = true
			return nil
		},
	})
	if process != nil {
		t.Fatal("a refused identity must not produce a managed process")
	}
	if !errors.Is(err, ErrSpawnOwnership) {
		t.Fatalf("the refusal must wrap ErrSpawnOwnership, got %v", err)
	}
	if hookRan {
		t.Fatal("the spawn hook must not run when the identity cannot be derived")
	}
}
