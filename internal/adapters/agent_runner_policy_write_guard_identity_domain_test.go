//go:build linux || windows

package adapters

// P120 S2-IDENTITY-EVIDENCE: the identity-observation domain is additive. This
// test pins its bytes and pins that it is a DIFFERENT domain from the four-slot
// one, so an identity digest can never be compared as equal to a four-slot digest
// (and vice versa) by accident.

import "testing"

// TestManagedPolicyIdentityWriteProofDomainIsAdditive pins fact (a) of the P120
// implementation contract on both observing halves (linux and windows): the
// constant exists, its bytes are exactly the agreed domain string, and it differs
// from the frozen four-slot domain.
func TestManagedPolicyIdentityWriteProofDomainIsAdditive(t *testing.T) {
	const want = "proofrail:agent-runner-policy-write-guard-identity:1\n"
	if managedAgentPolicyIdentityWriteProofDomain != want {
		t.Fatalf("identity domain bytes = %q, want %q", managedAgentPolicyIdentityWriteProofDomain, want)
	}
	if managedAgentPolicyIdentityWriteProofDomain == managedAgentPolicyWriteProofDomain {
		t.Fatalf("identity domain must not equal the four-slot domain %q", managedAgentPolicyWriteProofDomain)
	}
	// The four-slot domain keeps its bytes and version: this slice is additive and
	// does not upgrade :2 to :3.
	const wantFourSlot = "proofrail:agent-runner-policy-write-guard:2\n"
	if managedAgentPolicyWriteProofDomain != wantFourSlot {
		t.Fatalf("four-slot domain bytes = %q, want %q", managedAgentPolicyWriteProofDomain, wantFourSlot)
	}
}
