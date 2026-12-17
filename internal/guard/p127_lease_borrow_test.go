package guard

import (
	"testing"
	"time"
)

// TestManagedIdentityLeaseBorrowDrainsBeforeClose pins the shared-lease borrow
// ordering of M4 (P127 r6 finding 4) at the state level so it runs on every
// platform: a borrow in flight keeps the handle pinned and a close waits for it
// to drain instead of invalidating the handle mid-use.
func TestManagedIdentityLeaseBorrowDrainsBeforeClose(t *testing.T) {
	// No borrow in flight: close takes the handle immediately and only once.
	idle := &ManagedIdentityLease{state: &managedIdentityLeaseState{handle: 7}, kind: IdentityRestricted, derived: true}
	if got := takeManagedIdentityLeaseHandle(idle); got != 7 {
		t.Fatalf("a lease with no borrow must release its handle, got %d", got)
	}
	if got := takeManagedIdentityLeaseHandle(idle); got != 0 {
		t.Fatalf("a second close must be a no-op, got %d", got)
	}
	if _, _, ok := idle.borrowIdentityLeaseHandle(); ok {
		t.Fatal("a closed lease must refuse new borrows")
	}

	lease := &ManagedIdentityLease{state: &managedIdentityLeaseState{handle: 42}, kind: IdentityRestricted, derived: true}
	borrowed, release, ok := lease.borrowIdentityLeaseHandle()
	if !ok || borrowed != 42 {
		t.Fatalf("a live lease must admit a borrow and return its handle, got handle=%d ok=%v", borrowed, ok)
	}
	if handle := lease.Handle(); handle != 42 {
		t.Fatalf("Handle must report the borrowed handle while the lease is live, got %d", handle)
	}

	closed := make(chan uintptr, 1)
	go func() { closed <- takeManagedIdentityLeaseHandle(lease) }()

	// Wait until the close marked the shared state closed: Handle then reports 0
	// while the handle itself is still pinned by the borrow.
	deadline := time.Now().Add(2 * time.Second)
	for lease.Handle() != 0 {
		if time.Now().After(deadline) {
			release()
			t.Fatal("the close never marked the lease closed")
		}
		time.Sleep(time.Millisecond)
	}
	if _, _, ok := lease.borrowIdentityLeaseHandle(); ok {
		release()
		t.Fatal("a closing lease must refuse new borrows")
	}
	select {
	case got := <-closed:
		release()
		t.Fatalf("close completed while a borrow was in flight: handle %d", got)
	case <-time.After(50 * time.Millisecond):
	}

	release()
	select {
	case got := <-closed:
		if got != 42 {
			t.Fatalf("close must return the drained handle, got %d", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("close did not complete after the borrow drained")
	}
	// Releasing twice must not decrement another borrow or unblock wrongly.
	release()
	if handle := lease.Handle(); handle != 0 {
		t.Fatalf("a drained and closed lease must report no handle, got %d", handle)
	}
	if got := takeManagedIdentityLeaseHandle(lease); got != 0 {
		t.Fatalf("a close after a drained close must be a no-op, got %d", got)
	}
}
