//go:build windows

package guard

import (
	"context"
	"errors"
	"strings"
	"syscall"
	"testing"
	"time"
)

// identityTestDeriveLease derives one opaque lease and registers its close.
func identityTestDeriveLease(t *testing.T, spec ProcessIdentitySpec) *ManagedIdentityLease {
	t.Helper()
	lease, err := DeriveManagedIdentityToken(spec)
	if err != nil {
		t.Fatalf("derive the %q lease: %v", spec.Kind, err)
	}
	if lease == nil || lease.Handle() == 0 {
		t.Fatalf("the %q lease derivation returned no handle", spec.Kind)
	}
	t.Cleanup(func() { CloseManagedIdentityToken(lease) })
	return lease
}

func TestDeriveManagedIdentityTokenLeaseWindows(t *testing.T) {
	lease, err := DeriveManagedIdentityToken(ProcessIdentitySpec{Kind: IdentityRestricted})
	if err != nil {
		t.Fatalf("derive the restricted lease: %v", err)
	}
	if lease == nil || lease.Handle() == 0 {
		t.Fatal("the restricted lease derivation returned no handle")
	}
	if _, err := syscall.Token(lease.Handle()).GetTokenUser(); err != nil {
		t.Fatalf("the derived lease handle must be valid: %v", err)
	}
	CloseManagedIdentityToken(lease)
	if lease.Handle() != 0 {
		t.Fatal("a closed lease must carry no handle")
	}
	CloseManagedIdentityToken(lease)
	CloseManagedIdentityToken(nil)

	if current, err := DeriveManagedIdentityToken(ProcessIdentitySpec{}); current != nil || err != nil {
		t.Fatalf("zero identity lease = %v, err=%v; want nil, nil", current, err)
	}
	if current, err := DeriveManagedIdentityToken(ProcessIdentitySpec{Kind: IdentityCurrent}); current != nil || err != nil {
		t.Fatalf("current identity lease = %v, err=%v; want nil, nil", current, err)
	}
	if current, err := DeriveManagedIdentityToken(ProcessIdentitySpec{Kind: IdentityCurrent, DenyOnlySIDs: []string{"S-1-1-0"}}); current != nil || !errors.Is(err, ErrSpawnOwnership) {
		t.Fatalf("current identity with options lease = %v, err=%v; want refusal", current, err)
	}
	if failed, err := DeriveManagedIdentityToken(ProcessIdentitySpec{Kind: IdentityRestricted, RestrictedSIDs: []string{"S-1-5-11"}}); failed != nil || !errors.Is(err, ErrSpawnOwnership) {
		t.Fatalf("restricted SID outside the closed set lease = %v, err=%v; want refusal", failed, err)
	}
	if failed, err := DeriveManagedIdentityToken(ProcessIdentitySpec{Kind: IdentityDedicated, Account: identityTestRandomAccount(t)}); failed != nil || !errors.Is(err, ErrSpawnOwnership) {
		t.Fatalf("dedicated derivation failure lease = %v, err=%v; want refusal without fallback", failed, err)
	}
	if failed, err := DeriveManagedIdentityToken(ProcessIdentitySpec{Kind: IdentityAppContainer}); failed != nil || !errors.Is(err, ErrSpawnOwnership) {
		t.Fatalf("appcontainer lease = %v, err=%v; want refusal", failed, err)
	}
}

func TestStartManagedBorrowedIdentityTokenLeaseWindows(t *testing.T) {
	lease := identityTestDeriveLease(t, ProcessIdentitySpec{Kind: IdentityRestricted})
	for attempt := 1; attempt <= 2; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		var stdout strings.Builder
		result, runErr := RunManaged(ctx, ProcessSpec{
			Command:       identityTestCommand(),
			Args:          []string{"/c", "echo", "borrowed-ok"},
			Stdout:        &stdout,
			Identity:      ProcessIdentitySpec{Kind: IdentityRestricted},
			IdentityLease: lease,
		}, 5*time.Second)
		cancel()
		if runErr != nil {
			t.Fatalf("borrowed lease run %d: %v", attempt, runErr)
		}
		if !result.Started || result.ExitCode != 0 {
			t.Fatalf("borrowed lease run %d must start and exit 0, got %+v", attempt, result)
		}
		if !strings.Contains(stdout.String(), "borrowed-ok") {
			t.Fatalf("borrowed lease run %d must keep its stdout pipe, got %q", attempt, stdout.String())
		}
		if _, err := syscall.Token(lease.Handle()).GetTokenUser(); err != nil {
			t.Fatalf("the borrowed handle must stay open after run %d: %v", attempt, err)
		}
	}
}

func TestStartManagedRefusesCurrentWithBorrowedTokenLeaseWindows(t *testing.T) {
	lease := identityTestDeriveLease(t, ProcessIdentitySpec{Kind: IdentityRestricted})
	hookRan := false
	process, err := StartManaged(context.Background(), ProcessSpec{
		Command:       identityTestCommand(),
		Args:          []string{"/c", "exit", "0"},
		Identity:      ProcessIdentitySpec{},
		IdentityLease: lease,
		OnSpawn: func(context.Context, ProcessIdentity) error {
			hookRan = true
			return nil
		},
	})
	if process != nil {
		t.Fatal("a current identity with a borrowed lease must not produce a process")
	}
	if !errors.Is(err, ErrSpawnOwnership) {
		t.Fatalf("the refusal must wrap ErrSpawnOwnership, got %v", err)
	}
	if !strings.Contains(err.Error(), "borrowed identity token lease") {
		t.Fatalf("the refusal must name the borrowed identity token lease, got %v", err)
	}
	if hookRan {
		t.Fatal("the spawn hook must not run when current plus a borrowed lease is refused")
	}
}

// TestStartManagedRefusesBorrowedTokenHandleForUnsupportedKindsWindows pins R2-1:
// a borrowed handle is accepted only for the closed set of managed kinds that can
// carry a lease (restricted, dedicated). appcontainer and unknown kinds must be
// refused fail-closed instead of falling through to CreateProcessAsUserW.
func TestStartManagedRefusesBorrowedTokenLeaseForUnsupportedKindsWindows(t *testing.T) {
	lease := identityTestDeriveLease(t, ProcessIdentitySpec{Kind: IdentityRestricted})
	for _, kind := range []IdentityKind{IdentityAppContainer, IdentityKind("service"), IdentityKind("unknown")} {
		hookRan := false
		process, startErr := StartManaged(context.Background(), ProcessSpec{
			Command:       identityTestCommand(),
			Args:          []string{"/c", "exit", "0"},
			Identity:      ProcessIdentitySpec{Kind: kind},
			IdentityLease: lease,
			OnSpawn: func(context.Context, ProcessIdentity) error {
				hookRan = true
				return nil
			},
		})
		if process != nil {
			t.Fatalf("kind %q with a borrowed lease must not produce a process", kind)
		}
		if !errors.Is(startErr, ErrSpawnOwnership) {
			t.Fatalf("kind %q with a borrowed lease must wrap ErrSpawnOwnership, got %v", kind, startErr)
		}
		if !strings.Contains(startErr.Error(), "borrowed identity token lease") {
			t.Fatalf("the refusal must name the borrowed identity token lease for kind %q, got %v", kind, startErr)
		}
		if hookRan {
			t.Fatalf("the spawn hook must not run when kind %q plus a borrowed lease is refused", kind)
		}
	}
}

// identityTestOperatorPrimaryToken opens a plain primary token of this process so
// a shape test can present a token that is NOT a derived restricted or dedicated
// lease (it has no restricting SIDs and is not a dedicated logon token).
func identityTestOperatorPrimaryToken(t *testing.T) syscall.Token {
	t.Helper()
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		t.Fatalf("obtain the process handle: %v", err)
	}
	var token syscall.Token
	if err := syscall.OpenProcessToken(process, syscall.TOKEN_QUERY|syscall.TOKEN_DUPLICATE, &token); err != nil {
		t.Fatalf("open the operator token: %v", err)
	}
	t.Cleanup(func() { _ = token.Close() })
	return token
}

// identityTestAssertBorrowedRefused runs one spawn against a mismatched borrowed
// lease and asserts the fail-closed contract: no process, an ErrSpawnOwnership
// refusal naming the expected text, the OnSpawn hook never runs and the borrowed
// handle stays valid (guard never closes a lease it does not own).
func identityTestAssertBorrowedRefused(t *testing.T, lease *ManagedIdentityLease, spec ProcessIdentitySpec, wantText string) {
	t.Helper()
	hookRan := false
	process, err := StartManaged(context.Background(), ProcessSpec{
		Command:       identityTestCommand(),
		Args:          []string{"/c", "exit", "0"},
		Identity:      spec,
		IdentityLease: lease,
		OnSpawn: func(context.Context, ProcessIdentity) error {
			hookRan = true
			return nil
		},
	})
	if process != nil {
		t.Fatalf("a mismatched borrowed lease for kind %q must not produce a process", spec.Kind)
	}
	if !errors.Is(err, ErrSpawnOwnership) {
		t.Fatalf("a mismatched borrowed lease for kind %q must wrap ErrSpawnOwnership, got %v", spec.Kind, err)
	}
	if wantText != "" && !strings.Contains(err.Error(), wantText) {
		t.Fatalf("the refusal for kind %q must name %q, got %v", spec.Kind, wantText, err)
	}
	if hookRan {
		t.Fatalf("the spawn hook must not run when the borrowed lease for kind %q is refused", spec.Kind)
	}
	if _, probeErr := syscall.Token(lease.Handle()).GetTokenUser(); probeErr != nil {
		t.Fatalf("the borrowed handle must stay valid after the %q refusal: %v", spec.Kind, probeErr)
	}
}

// TestStartManagedAcceptsBorrowedTokenLeaseForMatchingKindWindows pins the
// accepting half of the borrowed-lease binding: a restricted lease derived for the
// declared restricted binding spawns with the handle as-is. It runs on a standard
// user too: the wrong Administrators deny-only heuristic is gone, so a derived
// restricted token without an Administrators group is accepted.
func TestStartManagedAcceptsBorrowedTokenLeaseForMatchingKindWindows(t *testing.T) {
	lease := identityTestDeriveLease(t, ProcessIdentitySpec{Kind: IdentityRestricted})
	if err := managedBorrowedLeaseMatchesSpec(ProcessIdentitySpec{Kind: IdentityRestricted}, lease, lease.Handle()); err != nil {
		t.Fatalf("a standard-user-derived restricted lease must match its own spec, got %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	var stdout strings.Builder
	result, runErr := RunManaged(ctx, ProcessSpec{
		Command:       identityTestCommand(),
		Args:          []string{"/c", "echo", "managed-borrowed-ok"},
		Stdout:        &stdout,
		Identity:      ProcessIdentitySpec{Kind: IdentityRestricted},
		IdentityLease: lease,
	}, 5*time.Second)
	cancel()
	if runErr != nil {
		t.Fatalf("a matching restricted lease must spawn, got %v", runErr)
	}
	if !result.Started || result.ExitCode != 0 {
		t.Fatalf("a matching restricted lease must start and exit 0, got %+v", result)
	}
	if !strings.Contains(stdout.String(), "managed-borrowed-ok") {
		t.Fatalf("a matching restricted lease must keep its stdout pipe, got %q", stdout.String())
	}
	if _, probeErr := syscall.Token(lease.Handle()).GetTokenUser(); probeErr != nil {
		t.Fatalf("the borrowed handle must stay open after the run: %v", probeErr)
	}
}

// TestStartManagedRefusesBorrowedLeaseBindingMismatchWindows pins finding 1 of
// the P127 r2 review (A4): same-source is proven by the opaque lease's binding
// fields; every declared/generated mismatch refuses fail-closed before OnSpawn.
func TestStartManagedRefusesBorrowedLeaseBindingMismatchWindows(t *testing.T) {
	restricted := identityTestDeriveLease(t, ProcessIdentitySpec{Kind: IdentityRestricted})

	t.Run("restricted lease with dedicated request", func(t *testing.T) {
		identityTestAssertBorrowedRefused(t, restricted, ProcessIdentitySpec{Kind: IdentityDedicated, Account: identityTestRandomAccount(t)}, "derived for")
	})
	t.Run("restricted lease with account-bound restricted request", func(t *testing.T) {
		identityTestAssertBorrowedRefused(t, restricted, ProcessIdentitySpec{Kind: IdentityRestricted, Account: "someone"}, "account binding")
	})
	t.Run("restricted lease with deny-only SID mismatch", func(t *testing.T) {
		identityTestAssertBorrowedRefused(t, restricted, ProcessIdentitySpec{Kind: IdentityRestricted, DenyOnlySIDs: []string{"S-1-5-11"}}, "deny-only SIDs")
	})
	t.Run("restricted lease with mismatched restricting SID list", func(t *testing.T) {
		tampered := *restricted
		tampered.restrictedSIDs = []string{managedRestrictedDenyAdministrators}
		err := managedBorrowedLeaseMatchesSpec(ProcessIdentitySpec{Kind: IdentityRestricted}, &tampered, tampered.Handle())
		if !errors.Is(err, ErrSpawnOwnership) || !strings.Contains(err.Error(), "restricting SIDs") {
			t.Fatalf("a restricted lease whose restricting SID list differs from the derived closed set must refuse, got %v", err)
		}
	})
	t.Run("fabricated lease literal is refused", func(t *testing.T) {
		operator := identityTestOperatorPrimaryToken(t)
		fabricated := &ManagedIdentityLease{state: &managedIdentityLeaseState{handle: uintptr(operator)}, kind: IdentityRestricted, restrictedSIDs: []string{managedRestrictedEveryone}}
		if err := managedBorrowedLeaseMatchesSpec(ProcessIdentitySpec{Kind: IdentityRestricted}, fabricated, fabricated.Handle()); !errors.Is(err, ErrSpawnOwnership) || !strings.Contains(err.Error(), "not produced by the identity derivation") {
			t.Fatalf("a lease literal not produced by DeriveManagedIdentityToken must refuse, got %v", err)
		}
	})
}

// TestManagedBorrowedDedicatedLeaseRefusesOperatorTokenWindows pins the dedicated
// half at package level (no stored dedicated credential exists on a non-elevated
// test host, so a real dedicated LogonUser token cannot be derived): an operator
// primary token placed in a dedicated lease is never accepted as a dedicated
// match - neither as a fabricated literal nor with an unresolvable account.
func TestManagedBorrowedDedicatedLeaseRefusesOperatorTokenWindows(t *testing.T) {
	operator := identityTestOperatorPrimaryToken(t)
	fabricated := &ManagedIdentityLease{state: &managedIdentityLeaseState{handle: uintptr(operator)}, kind: IdentityDedicated}
	if err := managedBorrowedLeaseMatchesSpec(ProcessIdentitySpec{Kind: IdentityDedicated}, fabricated, fabricated.Handle()); !errors.Is(err, ErrSpawnOwnership) {
		t.Fatalf("an operator token in a fabricated dedicated lease must refuse, got %v", err)
	}
	named := &ManagedIdentityLease{state: &managedIdentityLeaseState{handle: uintptr(operator)}, kind: IdentityDedicated, account: identityTestRandomAccount(t), derived: true}
	if err := managedBorrowedLeaseMatchesSpec(ProcessIdentitySpec{Kind: IdentityDedicated, Account: named.account}, named, named.Handle()); !errors.Is(err, ErrSpawnOwnership) {
		t.Fatalf("an operator token in a dedicated lease naming another account must refuse, got %v", err)
	}
	if err := managedBorrowedLeaseMatchesSpec(ProcessIdentitySpec{Kind: IdentityDedicated}, named, named.Handle()); !errors.Is(err, ErrSpawnOwnership) {
		t.Fatalf("an operator token in a dedicated lease with no declared account must refuse, got %v", err)
	}
	if lease, err := DeriveManagedIdentityToken(ProcessIdentitySpec{Kind: IdentityDedicated}); err == nil {
		CloseManagedIdentityToken(lease)
		t.Skip("a stored dedicated credential exists on this host; the derivation-failure face cannot be exercised")
	}
}

// TestCloseManagedIdentityTokenInvalidatesHandleWindows pins the close-timing
// assertion of finding F-2.3: the lease handle is usable while live and is
// actually invalid after CloseManagedIdentityToken. The probe is the token API
// itself (GetTokenUser), which answers ERROR_INVALID_HANDLE on a closed handle
// without opening any new handle in between, and closing nil is harmless.
func TestCloseManagedIdentityTokenInvalidatesHandleWindows(t *testing.T) {
	lease, err := DeriveManagedIdentityToken(ProcessIdentitySpec{Kind: IdentityRestricted})
	if err != nil {
		t.Fatalf("derive the restricted lease: %v", err)
	}
	if lease == nil || lease.Handle() == 0 {
		t.Fatal("the restricted lease derivation returned no handle")
	}
	raw := lease.Handle()
	if _, err := syscall.Token(raw).GetTokenUser(); err != nil {
		t.Fatalf("the fresh lease handle must be valid: %v", err)
	}
	CloseManagedIdentityToken(lease)
	if lease.Handle() != 0 {
		t.Fatal("a closed lease must clear its handle")
	}
	if _, err := syscall.Token(raw).GetTokenUser(); err == nil {
		t.Fatal("a closed lease handle must not be usable as a token any more")
	}
	// Closing an already-closed lease and nil must stay harmless.
	CloseManagedIdentityToken(lease)
	CloseManagedIdentityToken(nil)
}

// TestBorrowedIdentityTokenLeaseIsNotClosedBySpawnWindows pins the other half of
// finding F-2.3: the borrowed lease handed to a spawn belongs to the caller's
// run-level lease and must survive the spawn unchanged (guard only closes a
// handle it derived itself).
// TestManagedIdentityLeaseCopiesShareCloseStateWindows pins P127 r5 finding 2:
// copying a lease by value keeps one shared close state. Closing one copy zeroes
// the handle every copy observes, spawning with the copy is refused as
// ErrSpawnOwnership, and closing the copy again is a harmless no-op that cannot
// release a recycled handle.
func TestManagedIdentityLeaseCopiesShareCloseStateWindows(t *testing.T) {
	lease, err := DeriveManagedIdentityToken(ProcessIdentitySpec{Kind: IdentityRestricted})
	if err != nil {
		t.Fatalf("derive the restricted lease: %v", err)
	}
	if lease == nil || lease.Handle() == 0 {
		t.Fatal("the restricted lease derivation returned no handle")
	}
	raw := lease.Handle()
	copied := *lease
	if copied.Handle() != raw {
		t.Fatalf("a value copy must observe the same live handle: %d != %d", copied.Handle(), raw)
	}
	CloseManagedIdentityToken(lease)
	if lease.Handle() != 0 {
		t.Fatal("the closed lease must report no handle")
	}
	if copied.Handle() != 0 {
		t.Fatalf("a value copy must observe the shared closed state, got handle %d", copied.Handle())
	}

	process, startErr := StartManaged(context.Background(), ProcessSpec{
		Command:       identityTestCommand(),
		Args:          []string{"/c", "exit", "0"},
		Identity:      ProcessIdentitySpec{Kind: IdentityRestricted},
		IdentityLease: &copied,
	})
	if process != nil {
		t.Fatal("a closed lease copy must not produce a process")
	}
	if !errors.Is(startErr, ErrSpawnOwnership) {
		t.Fatalf("a closed lease copy must refuse the spawn with ErrSpawnOwnership, got %v", startErr)
	}

	// Open a fresh token handle after the lease was closed. On Windows the
	// allocator may hand back the same numeric value the closed lease held; the
	// second close through the copy must still be a no-op and must not close it.
	processHandle, err := syscall.GetCurrentProcess()
	if err != nil {
		t.Fatalf("obtain the process handle: %v", err)
	}
	var reused syscall.Token
	if err := syscall.OpenProcessToken(processHandle, syscall.TOKEN_QUERY, &reused); err != nil {
		t.Fatalf("open a fresh token handle: %v", err)
	}
	t.Cleanup(func() { _ = reused.Close() })
	CloseManagedIdentityToken(&copied)
	CloseManagedIdentityToken(&copied)
	CloseManagedIdentityToken(lease)
	if _, probeErr := reused.GetTokenUser(); probeErr != nil {
		t.Fatalf("a second close through a lease copy must not release a recycled handle: %v", probeErr)
	}
	if copied.Handle() != 0 || lease.Handle() != 0 {
		t.Fatal("every copy must stay closed after repeated closes")
	}
}

func TestBorrowedIdentityTokenLeaseIsNotClosedBySpawnWindows(t *testing.T) {
	lease := identityTestDeriveLease(t, ProcessIdentitySpec{Kind: IdentityRestricted})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	var stdout strings.Builder
	result, runErr := RunManaged(ctx, ProcessSpec{
		Command:       identityTestCommand(),
		Args:          []string{"/c", "echo", "lease-stays-open"},
		Stdout:        &stdout,
		Identity:      ProcessIdentitySpec{Kind: IdentityRestricted},
		IdentityLease: lease,
	}, 5*time.Second)
	cancel()
	if runErr != nil {
		t.Fatalf("borrowed lease spawn: %v", runErr)
	}
	if !result.Started || result.ExitCode != 0 {
		t.Fatalf("borrowed lease spawn must start and exit 0, got %+v", result)
	}
	if _, err := syscall.Token(lease.Handle()).GetTokenUser(); err != nil {
		t.Fatalf("the borrowed lease handle must stay valid after the spawn: %v", err)
	}
}

// TestCloseManagedIdentityTokenWaitsForBorrowedHandleWindows pins M4 (P127 r6
// finding 4): the spawn holds a borrow reference across validation and
// CreateProcessAsUserW, so a concurrent close on another copy of the lease drains
// after the borrow instead of closing or recycling the handle mid-use.
func TestCloseManagedIdentityTokenWaitsForBorrowedHandleWindows(t *testing.T) {
	lease, err := DeriveManagedIdentityToken(ProcessIdentitySpec{Kind: IdentityRestricted})
	if err != nil {
		t.Fatalf("derive the restricted lease: %v", err)
	}
	if lease == nil || lease.Handle() == 0 {
		t.Fatal("the restricted lease derivation returned no handle")
	}
	raw, release, ok := lease.borrowIdentityLeaseHandle()
	if !ok || raw == 0 {
		t.Fatal("a live lease must admit a borrow and hand out its handle")
	}
	if _, probeErr := syscall.Token(raw).GetTokenUser(); probeErr != nil {
		release()
		t.Fatalf("the borrowed handle must be usable: %v", probeErr)
	}
	closedCh := make(chan struct{})
	go func() {
		CloseManagedIdentityToken(lease)
		close(closedCh)
	}()
	// Wait until the concurrent close marked the shared state closed: Handle then
	// reports 0 even though the handle has not been released yet.
	deadline := time.Now().Add(2 * time.Second)
	for lease.Handle() != 0 {
		if time.Now().After(deadline) {
			release()
			t.Fatal("the concurrent close never marked the lease closed")
		}
		time.Sleep(time.Millisecond)
	}
	select {
	case <-closedCh:
		release()
		t.Fatal("the close must wait for the in-flight borrow to drain")
	case <-time.After(50 * time.Millisecond):
	}
	if _, probeErr := syscall.Token(raw).GetTokenUser(); probeErr != nil {
		release()
		t.Fatalf("the handle must stay valid until the borrow drains: %v", probeErr)
	}
	if _, _, lateOk := lease.borrowIdentityLeaseHandle(); lateOk {
		release()
		t.Fatal("a closing lease must refuse new borrows")
	}
	release()
	select {
	case <-closedCh:
	case <-time.After(2 * time.Second):
		t.Fatal("the close did not complete after the borrow drained")
	}
	if lease.Handle() != 0 {
		t.Fatal("the drained lease must stay closed")
	}
	if _, probeErr := syscall.Token(raw).GetTokenUser(); probeErr == nil {
		t.Fatal("the handle must be invalid after the drained close")
	}
}

// TestBorrowedLeaseValidationUsesBorrowedHandleAcrossConcurrentCloseWindows pins
// the P127 r7 finding (M4 false-refusal race): once a concurrent
// CloseManagedIdentityToken marks the lease closed, Handle() answers 0 while the
// borrowed handle stays valid until the borrow is released. Validation must use
// the borrowed handle value instead of re-reading Handle(), so an in-flight spawn
// is not falsely refused, the close still waits for the borrow to drain, and a
// spawn started after the close completes is refused.
func TestBorrowedLeaseValidationUsesBorrowedHandleAcrossConcurrentCloseWindows(t *testing.T) {
	lease, err := DeriveManagedIdentityToken(ProcessIdentitySpec{Kind: IdentityRestricted})
	if err != nil {
		t.Fatalf("derive the restricted lease: %v", err)
	}
	if lease == nil || lease.Handle() == 0 {
		t.Fatal("the restricted lease derivation returned no handle")
	}
	// Controlled interleaving: hold the borrow a spawn holds from validation
	// through CreateProcessAsUserW, then close the lease on another goroutine.
	borrowed, release, ok := lease.borrowIdentityLeaseHandle()
	if !ok || borrowed == 0 {
		t.Fatal("a live lease must admit a borrow and hand out its handle")
	}
	closedCh := make(chan struct{})
	go func() {
		CloseManagedIdentityToken(lease)
		close(closedCh)
	}()
	// Wait until the concurrent close marked the shared state closed: Handle then
	// answers 0 even though the borrow still pins the valid handle.
	deadline := time.Now().Add(2 * time.Second)
	for lease.Handle() != 0 {
		if time.Now().After(deadline) {
			release()
			t.Fatal("the concurrent close never marked the lease closed")
		}
		time.Sleep(time.Millisecond)
	}
	if _, probeErr := syscall.Token(borrowed).GetTokenUser(); probeErr != nil {
		release()
		t.Fatalf("the borrowed handle must stay valid while the borrow is in flight: %v", probeErr)
	}
	if matchErr := managedBorrowedLeaseMatchesSpec(ProcessIdentitySpec{Kind: IdentityRestricted}, lease, borrowed); matchErr != nil {
		release()
		t.Fatalf("validation must use the borrowed handle and must not re-read Handle(): %v", matchErr)
	}
	select {
	case <-closedCh:
		release()
		t.Fatal("the close must wait for the in-flight borrow to drain")
	case <-time.After(50 * time.Millisecond):
	}
	release()
	select {
	case <-closedCh:
	case <-time.After(2 * time.Second):
		t.Fatal("the close did not complete after the borrow drained")
	}
	if lease.Handle() != 0 {
		t.Fatal("the drained lease must stay closed")
	}
	if _, probeErr := syscall.Token(borrowed).GetTokenUser(); probeErr == nil {
		t.Fatal("the handle must be invalid after the drained close")
	}
	// A spawn started after the close is refused fail-closed.
	process, startErr := StartManaged(context.Background(), ProcessSpec{
		Command:       identityTestCommand(),
		Args:          []string{"/c", "exit", "0"},
		Identity:      ProcessIdentitySpec{Kind: IdentityRestricted},
		IdentityLease: lease,
	})
	if process != nil {
		t.Fatal("a spawn started after close must not produce a process")
	}
	if !errors.Is(startErr, ErrSpawnOwnership) {
		t.Fatalf("a spawn started after close must refuse with ErrSpawnOwnership, got %v", startErr)
	}
}
