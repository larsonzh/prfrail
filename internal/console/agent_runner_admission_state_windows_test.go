//go:build windows

package console

// P133 S2-BYOK-ACL-ADMISSION: Windows tests of the admission state half. The
// seams (state path, read hook, account resolver, operator SID) are redirected to
// deterministic temp values so no test touches the machine's real
// %LOCALAPPDATA%\ProofRail\agent-runner-admission.json.

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"github.com/larsonzh/prfrail/internal/adapters"
	"github.com/larsonzh/prfrail/internal/guard"
)

// TestAgentRunnerAdmissionLocalAccountSIDTypeValidationWindows pins the pure
// SID_NAME_USE validation used by lookupLocalAccountSIDText: only SidTypeUser
// (1) is accepted, and every other account type is refused fail-closed without
// depending on a real OS account.
func TestAgentRunnerAdmissionLocalAccountSIDTypeValidationWindows(t *testing.T) {
	if err := agentRunnerAdmissionRequireUserSIDType(agentRunnerAdmissionSidTypeUser); err != nil {
		t.Fatalf("SidTypeUser (1) must be accepted, got %v", err)
	}
	for _, use := range []uint32{0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, ^uint32(0)} {
		if err := agentRunnerAdmissionRequireUserSIDType(use); err == nil {
			t.Fatalf("SID_NAME_USE %d must be refused fail-closed", use)
		}
	}
}

// isolateAgentRunnerAdmissionStateForTest redirects every Windows admission
// state seam to a missing temp path with a deterministic operator SID and a
// resolver that resolves nothing, then restores the previous seams via t.Cleanup.
func isolateAgentRunnerAdmissionStateForTest(t *testing.T) {
	t.Helper()
	previousPath := agentRunnerAdmissionStatePath
	previousRead := agentRunnerAdmissionStateReadFile
	previousResolve := agentRunnerAdmissionStateResolveAccountSID
	previousOperator := agentRunnerAdmissionStateCurrentOperatorSID
	previousLocalProof := agentRunnerAdmissionStateRequireLocalAccountSID
	missingPath := filepath.Join(t.TempDir(), "missing-admission-state.json")
	agentRunnerAdmissionStatePath = func() (string, error) { return missingPath, nil }
	agentRunnerAdmissionStateReadFile = os.ReadFile
	agentRunnerAdmissionStateResolveAccountSID = func(string) (string, error) {
		return "", errors.New("the isolated admission state has no account resolution")
	}
	agentRunnerAdmissionStateCurrentOperatorSID = func() (string, error) {
		return p133TestOperatorSID, nil
	}
	// The isolated fixtures carry synthetic SIDs, so the local SAM proof is
	// stubbed here; the live proof has its own Windows test.
	agentRunnerAdmissionStateRequireLocalAccountSID = func(string) error { return nil }
	t.Cleanup(func() {
		agentRunnerAdmissionStatePath = previousPath
		agentRunnerAdmissionStateReadFile = previousRead
		agentRunnerAdmissionStateResolveAccountSID = previousResolve
		agentRunnerAdmissionStateCurrentOperatorSID = previousOperator
		agentRunnerAdmissionStateRequireLocalAccountSID = previousLocalProof
	})
}

// p133InstallAdmissionStateSeams installs deterministic Windows seams for one
// test and returns a counter of state file reads.
func p133InstallAdmissionStateSeams(t *testing.T, statePath, operatorSID string, accounts map[string]string) *int {
	t.Helper()
	previousPath := agentRunnerAdmissionStatePath
	previousRead := agentRunnerAdmissionStateReadFile
	previousResolve := agentRunnerAdmissionStateResolveAccountSID
	previousOperator := agentRunnerAdmissionStateCurrentOperatorSID
	previousLocalProof := agentRunnerAdmissionStateRequireLocalAccountSID
	reads := 0
	agentRunnerAdmissionStatePath = func() (string, error) {
		if strings.TrimSpace(statePath) == "" {
			return "", errors.New("no admission state path in this test fixture")
		}
		return statePath, nil
	}
	agentRunnerAdmissionStateReadFile = func(name string) ([]byte, error) {
		reads++
		return os.ReadFile(name)
	}
	agentRunnerAdmissionStateResolveAccountSID = func(account string) (string, error) {
		sid, ok := accounts[strings.ToLower(strings.TrimSpace(account))]
		if !ok {
			return "", errors.New("unresolved account in this test fixture")
		}
		return sid, nil
	}
	agentRunnerAdmissionStateCurrentOperatorSID = func() (string, error) {
		if strings.TrimSpace(operatorSID) == "" {
			return "", errors.New("no operator SID in this test fixture")
		}
		return operatorSID, nil
	}
	// The table fixtures carry synthetic SIDs, so the local SAM proof is stubbed
	// here; the live proof has its own Windows test.
	agentRunnerAdmissionStateRequireLocalAccountSID = func(string) error { return nil }
	t.Cleanup(func() {
		agentRunnerAdmissionStatePath = previousPath
		agentRunnerAdmissionStateReadFile = previousRead
		agentRunnerAdmissionStateResolveAccountSID = previousResolve
		agentRunnerAdmissionStateCurrentOperatorSID = previousOperator
		agentRunnerAdmissionStateRequireLocalAccountSID = previousLocalProof
	})
	return &reads
}

func p133WriteAdmissionStateFixture(t *testing.T, state agentRunnerAdmissionState) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "agent-runner-admission.json")
	if err := os.WriteFile(path, p133AdmissionStateRaw(t, state), 0o600); err != nil {
		t.Fatalf("write the admission state fixture: %v", err)
	}
	return path
}

// TestAgentRunnerIdentitySelectionAdmissionStateValidWindows pins the valid-state
// path: prerequisite two turns true, prerequisite three stays false, and the
// non-current refusal names ONLY the missing publication durability prerequisite.
func TestAgentRunnerIdentitySelectionAdmissionStateValidWindows(t *testing.T) {
	statePath := p133WriteAdmissionStateFixture(t, p133ValidAdmissionState())
	accounts := map[string]string{
		p133TestSubjectAcct: p133TestSubjectSID,
		p133TestOtherAcct:   p133TestOtherSID,
	}
	reads := p133InstallAdmissionStateSeams(t, statePath, p133TestOperatorSID, accounts)
	spec := guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: p133TestSubjectAcct}
	before := spec

	if !agentRunnerManagedProvisioningAdmissionInEffect("windows", spec) {
		t.Fatal("a valid admission state for the selected subject must report admission in effect")
	}
	if *reads == 0 {
		t.Fatal("the non-current Windows evaluation must have read the admission state file")
	}
	if agentRunnerManagedProvisioningAdmissionInEffect("linux", spec) {
		t.Fatal("a non-Windows platform must never report admission in effect")
	}
	prerequisites := agentRunnerIdentitySelectionPrerequisitesFor("windows", spec)
	if !prerequisites.identityAwareObservationWired {
		t.Fatal("Windows prerequisite one must be true")
	}
	if !prerequisites.managedProvisioningAdmission {
		t.Fatal("prerequisite two must be true with a valid admission state")
	}
	wantPrerequisiteThree := agentRunnerRequestCompletionEvidenceProven("windows")
	if prerequisites.publicationDurabilityProven != wantPrerequisiteThree {
		t.Fatalf("prerequisite three = %t, want %t (P134 request-completion evidence on windows && c6slot only)", prerequisites.publicationDurabilityProven, wantPrerequisiteThree)
	}

	err := agentRunnerValidateIdentitySelection(spec, "windows")
	if wantPrerequisiteThree {
		// P134 scheme X: all three C1 prerequisites hold on the windows && c6slot
		// build, so the non-current selection gate opens.
		if err != nil {
			t.Fatalf("with all three prerequisites true the non-current selection must pass, got %v", err)
		}
		if !reflect.DeepEqual(spec, before) {
			t.Fatalf("a passing selection must not rewrite the spec: got %+v want %+v", spec, before)
		}
		return
	}
	if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
		t.Fatalf("a non-current selection must still be refused when only prerequisite three is missing, got %v", err)
	}
	message := err.Error()
	if !strings.Contains(message, "(platform x premise) publication durability not proven") {
		t.Fatalf("the refusal must name the missing publication durability, got %v", err)
	}
	for _, forbidden := range []string{
		"managed-identity ACL provisioning admission not proven",
		"step 6b identity-aware observation not wired",
	} {
		if strings.Contains(message, forbidden) {
			t.Fatalf("the refusal must not name %q when the prerequisite holds, got %v", forbidden, err)
		}
	}
	if !strings.Contains(message, "no run state was created") {
		t.Fatalf("the refusal must keep the no-run-state sentence, got %v", err)
	}
	if !reflect.DeepEqual(spec, before) {
		t.Fatalf("a refused selection must never rewrite the spec: got %+v want %+v", spec, before)
	}
}

// TestAgentRunnerIdentitySelectionAdmissionStateSubjectBindingWindows pins the
// P133 stop-1 added binding rule: the state subjectAccount/subjectSid must agree
// with this selection's spec.Account through the SID resolution chain, and every
// forbidden/mismatched/unresolvable identity is refused fail-closed.
func TestAgentRunnerIdentitySelectionAdmissionStateSubjectBindingWindows(t *testing.T) {
	baseState := p133ValidAdmissionState()
	baseAccounts := map[string]string{
		p133TestSubjectAcct: p133TestSubjectSID,
		p133TestOtherAcct:   p133TestOtherSID,
	}

	cases := []struct {
		name        string
		state       agentRunnerAdmissionState
		spec        guard.ProcessIdentitySpec
		accounts    map[string]string
		operatorSID string
		wantError   string
	}{
		{
			name:        "selected account resolves to a different SID than the state subject",
			state:       baseState,
			spec:        guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: p133TestOtherAcct},
			accounts:    baseAccounts,
			operatorSID: p133TestOperatorSID,
		},
		{
			name: "state subjectAccount resolves to a different SID",
			state: func() agentRunnerAdmissionState {
				state := baseState
				state.SubjectAccount = p133TestSubjectAcct
				return state
			}(),
			spec: guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: p133TestOtherAcct},
			accounts: map[string]string{
				p133TestSubjectAcct: p133TestOtherSID,
				p133TestOtherAcct:   p133TestSubjectSID,
			},
			operatorSID: p133TestOperatorSID,
		},
		{
			name: "state subjectAccount cannot be resolved",
			state: func() agentRunnerAdmissionState {
				state := baseState
				state.SubjectAccount = "pfrail_absent"
				return state
			}(),
			spec:        guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: p133TestSubjectAcct},
			accounts:    baseAccounts,
			operatorSID: p133TestOperatorSID,
		},
		{
			name:        "selected account is empty",
			state:       baseState,
			spec:        guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated},
			accounts:    baseAccounts,
			operatorSID: p133TestOperatorSID,
			wantError:   "must name a non-empty local account short name",
		},
		{
			name:        "selected account cannot be resolved",
			state:       baseState,
			spec:        guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: "pfrail_absent"},
			accounts:    baseAccounts,
			operatorSID: p133TestOperatorSID,
		},
		{
			name: "subject SID equals the operator SID",
			state: func() agentRunnerAdmissionState {
				state := baseState
				state.SubjectSid = p133TestOperatorSID
				return state
			}(),
			spec: guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: p133TestSubjectAcct},
			accounts: map[string]string{
				p133TestSubjectAcct: p133TestOperatorSID,
			},
			operatorSID: p133TestOperatorSID,
		},
		{
			name: "subject SID is Everyone",
			state: func() agentRunnerAdmissionState {
				state := baseState
				state.SubjectSid = "S-1-1-0"
				return state
			}(),
			spec: guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: p133TestSubjectAcct},
			accounts: map[string]string{
				p133TestSubjectAcct: "S-1-1-0",
			},
			operatorSID: p133TestOperatorSID,
		},
		{
			name: "subject SID is SYSTEM",
			state: func() agentRunnerAdmissionState {
				state := baseState
				state.SubjectSid = "S-1-5-18"
				return state
			}(),
			spec: guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: p133TestSubjectAcct},
			accounts: map[string]string{
				p133TestSubjectAcct: "S-1-5-18",
			},
			operatorSID: p133TestOperatorSID,
		},
		{
			name: "subject SID is Administrators",
			state: func() agentRunnerAdmissionState {
				state := baseState
				state.SubjectSid = "S-1-5-32-544"
				return state
			}(),
			spec: guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: p133TestSubjectAcct},
			accounts: map[string]string{
				p133TestSubjectAcct: "S-1-5-32-544",
			},
			operatorSID: p133TestOperatorSID,
		},
		{
			name:        "restricted kind cannot reuse a valid dedicated admission state",
			state:       baseState,
			spec:        guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted, RestrictedSIDs: []string{"S-1-1-0"}},
			accounts:    baseAccounts,
			operatorSID: p133TestOperatorSID,
		},
		{
			name: "R7 rotation mismatch: old state subject vs new selected account",
			state: func() agentRunnerAdmissionState {
				state := baseState
				state.SubjectAccount = "pfrail_old"
				state.SubjectSid = p133TestSubjectSID
				return state
			}(),
			spec: guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: "pfrail_new"},
			accounts: map[string]string{
				"pfrail_old": p133TestSubjectSID,
				"pfrail_new": p133TestOtherSID,
			},
			operatorSID: p133TestOperatorSID,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			statePath := p133WriteAdmissionStateFixture(t, testCase.state)
			p133InstallAdmissionStateSeams(t, statePath, testCase.operatorSID, testCase.accounts)
			if agentRunnerManagedProvisioningAdmissionInEffect("windows", testCase.spec) {
				t.Fatalf("a mismatched admission state must be refused (fail-closed): %s", testCase.name)
			}
			prerequisites := agentRunnerIdentitySelectionPrerequisitesFor("windows", testCase.spec)
			if prerequisites.managedProvisioningAdmission {
				t.Fatalf("prerequisite two must be false for %s", testCase.name)
			}
			err := agentRunnerValidateIdentitySelection(testCase.spec, "windows")
			if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
				t.Fatalf("the C1 gate must refuse %s, got %v", testCase.name, err)
			}
			message := err.Error()
			if testCase.wantError != "" {
				if !strings.Contains(message, testCase.wantError) {
					t.Fatalf("the C1 refusal for %s must name %q, got %v", testCase.name, testCase.wantError, err)
				}
				return
			}
			wantTokens := []string{
				"managed-identity ACL provisioning admission not proven",
				"no run state was created",
			}
			if !agentRunnerRequestCompletionEvidenceProven("windows") {
				wantTokens = append(wantTokens, "(platform x premise) publication durability not proven")
			}
			for _, want := range wantTokens {
				if !strings.Contains(message, want) {
					t.Fatalf("the C1 refusal for %s must name %q, got %v", testCase.name, want, err)
				}
			}
			if agentRunnerRequestCompletionEvidenceProven("windows") && strings.Contains(message, "publication durability not proven") {
				t.Fatalf("the C1 refusal for %s must not name publication durability when prerequisite three holds, got %v", testCase.name, err)
			}
		})
	}
}

// TestAgentRunnerIdentitySelectionAdmissionStateFailClosedWindows pins missing,
// unreadable and malformed state inputs: every one is false and the gate keeps
// naming both missing prerequisites two and three.
func TestAgentRunnerIdentitySelectionAdmissionStateFailClosedWindows(t *testing.T) {
	spec := guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: p133TestSubjectAcct}
	accounts := map[string]string{p133TestSubjectAcct: p133TestSubjectSID}

	cases := []struct {
		name  string
		setup func(t *testing.T)
	}{
		{
			name: "missing state file",
			setup: func(t *testing.T) {
				missing := filepath.Join(t.TempDir(), "missing-state.json")
				p133InstallAdmissionStateSeams(t, missing, p133TestOperatorSID, accounts)
			},
		},
		{
			name: "empty state file",
			setup: func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "empty-state.json")
				if err := os.WriteFile(path, nil, 0o600); err != nil {
					t.Fatalf("write the empty state fixture: %v", err)
				}
				p133InstallAdmissionStateSeams(t, path, p133TestOperatorSID, accounts)
			},
		},
		{
			name: "malformed state file",
			setup: func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "malformed-state.json")
				if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
					t.Fatalf("write the malformed state fixture: %v", err)
				}
				p133InstallAdmissionStateSeams(t, path, p133TestOperatorSID, accounts)
			},
		},
		{
			name: "state path unavailable",
			setup: func(t *testing.T) {
				p133InstallAdmissionStateSeams(t, "", p133TestOperatorSID, accounts)
			},
		},
		{
			name: "state path is a directory",
			setup: func(t *testing.T) {
				p133InstallAdmissionStateSeams(t, t.TempDir(), p133TestOperatorSID, accounts)
			},
		},
		{
			name: "operator SID unavailable",
			setup: func(t *testing.T) {
				path := p133WriteAdmissionStateFixture(t, p133ValidAdmissionState())
				p133InstallAdmissionStateSeams(t, path, "", accounts)
			},
		},
		{
			name: "refusal proof states are always refused",
			setup: func(t *testing.T) {
				state := p133ValidAdmissionState()
				state.Refusal = p133TestBoolPtr(true)
				path := p133WriteAdmissionStateFixture(t, state)
				p133InstallAdmissionStateSeams(t, path, p133TestOperatorSID, accounts)
			},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			isolateAgentRunnerAdmissionStateForTest(t)
			testCase.setup(t)
			if agentRunnerManagedProvisioningAdmissionInEffect("windows", spec) {
				t.Fatalf("the fail-closed case %q must report admission false", testCase.name)
			}
			err := agentRunnerValidateIdentitySelection(spec, "windows")
			if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
				t.Fatalf("the fail-closed case %q must be refused, got %v", testCase.name, err)
			}
			message := err.Error()
			wantTokens := []string{
				"managed-identity ACL provisioning admission not proven",
				"no run state was created",
			}
			if !agentRunnerRequestCompletionEvidenceProven("windows") {
				wantTokens = append(wantTokens, "(platform x premise) publication durability not proven")
			}
			for _, want := range wantTokens {
				if !strings.Contains(message, want) {
					t.Fatalf("the fail-closed case %q must name %q, got %v", testCase.name, want, err)
				}
			}
			if agentRunnerRequestCompletionEvidenceProven("windows") && strings.Contains(message, "publication durability not proven") {
				t.Fatalf("the fail-closed case %q must not name publication durability when prerequisite three holds, got %v", testCase.name, err)
			}
		})
	}
}

// TestAgentRunnerIdentitySelectionCurrentShortCircuitsAdmissionReadWindows pins
// the P133 current short-circuit: current and current+options paths must return
// without reading the admission state file at all.
func TestAgentRunnerIdentitySelectionCurrentShortCircuitsAdmissionReadWindows(t *testing.T) {
	statePath := p133WriteAdmissionStateFixture(t, p133ValidAdmissionState())
	accounts := map[string]string{
		p133TestSubjectAcct: p133TestSubjectSID,
		p133TestOtherAcct:   p133TestOtherSID,
	}
	reads := p133InstallAdmissionStateSeams(t, statePath, p133TestOperatorSID, accounts)

	for _, spec := range []guard.ProcessIdentitySpec{
		{},
		{Kind: guard.IdentityCurrent},
	} {
		if err := agentRunnerValidateIdentitySelection(spec, "windows"); err != nil {
			t.Fatalf("the current identity %+v must pass, got %v", spec, err)
		}
	}
	if *reads != 0 {
		t.Fatalf("current identity paths must not read the admission state file, got %d reads", *reads)
	}

	for _, spec := range []guard.ProcessIdentitySpec{
		{Account: p133TestSubjectAcct},
		{Kind: guard.IdentityCurrent, Account: p133TestSubjectAcct},
		{DenyOnlySIDs: []string{"S-1-1-0"}},
		{Kind: guard.IdentityCurrent, RestrictedSIDs: []string{"S-1-5-11"}},
	} {
		err := agentRunnerValidateIdentitySelection(spec, "windows")
		if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
			t.Fatalf("current identity with options %+v must be refused, got %v", spec, err)
		}
		if !strings.Contains(err.Error(), "must not carry an account or SID options") {
			t.Fatalf("the R2-3 refusal must name the identity options, got %v", err)
		}
	}
	if *reads != 0 {
		t.Fatalf("R2-3 current+options paths must not read the admission state file, got %d reads", *reads)
	}

	// Positive control: the read hook is live and a non-current evaluation reads once.
	nonCurrent := guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: p133TestSubjectAcct}
	err := agentRunnerValidateIdentitySelection(nonCurrent, "windows")
	if agentRunnerRequestCompletionEvidenceProven("windows") {
		if err != nil {
			t.Fatalf("with all three C1 prerequisites true the non-current positive control must pass, got %v", err)
		}
	} else if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
		t.Fatalf("the non-current positive control must be refused on prerequisite three, got %v", err)
	}
	if *reads != 1 {
		t.Fatalf("a non-current evaluation must read the admission state exactly once, got %d", *reads)
	}
}

// TestAgentRunnerAdmissionStateMalformedSelectionZeroReadsWindows pins P133 r1
// L-P1: a non-dedicated kind, a dedicated selection carrying restricted or
// deny-only SID options, or a dedicated selection with an empty account must be
// refused before the admission state file is read at all.
func TestAgentRunnerAdmissionStateMalformedSelectionZeroReadsWindows(t *testing.T) {
	statePath := p133WriteAdmissionStateFixture(t, p133ValidAdmissionState())
	accounts := map[string]string{
		p133TestSubjectAcct: p133TestSubjectSID,
		p133TestOtherAcct:   p133TestOtherSID,
	}
	reads := p133InstallAdmissionStateSeams(t, statePath, p133TestOperatorSID, accounts)

	specs := []guard.ProcessIdentitySpec{
		{Kind: guard.IdentityCurrent, Account: p133TestSubjectAcct},
		{Kind: guard.IdentityRestricted, RestrictedSIDs: []string{"S-1-1-0"}},
		{Kind: guard.IdentityRestricted, Account: p133TestSubjectAcct},
		{Kind: guard.IdentityAppContainer},
		{Kind: guard.IdentityDedicated, Account: p133TestSubjectAcct, RestrictedSIDs: []string{"S-1-1-0"}},
		{Kind: guard.IdentityDedicated, Account: p133TestSubjectAcct, DenyOnlySIDs: []string{"S-1-1-0"}},
		{Kind: guard.IdentityDedicated},
		{Kind: guard.IdentityDedicated, Account: "   "},
	}
	for _, spec := range specs {
		if agentRunnerAdmissionStateAuthorizes(spec) {
			t.Fatalf("malformed admission selection %+v must not authorize", spec)
		}
	}
	if *reads != 0 {
		t.Fatalf("malformed admission selections must not read the state file, got %d reads", *reads)
	}

	// Positive control: the read hook is live and a well-formed dedicated
	// selection still reads the state file exactly once.
	valid := guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: p133TestSubjectAcct}
	if !agentRunnerAdmissionStateAuthorizes(valid) {
		t.Fatal("a well-formed dedicated admission selection must authorize")
	}
	if *reads != 1 {
		t.Fatalf("a well-formed dedicated selection must read the state file exactly once, got %d reads", *reads)
	}
}

// TestAgentRunnerAdmissionStateReadRejectsReparseWindows pins P133 r1 L-P2: the
// production bounded reader refuses a state file under a reparse-point
// ancestor (a real directory junction), and still reads an ordinary file under
// ordinary directories.
func TestAgentRunnerAdmissionStateReadRejectsReparseWindows(t *testing.T) {
	base := t.TempDir()
	realDir := filepath.Join(base, "real")
	proofRail := filepath.Join(realDir, "ProofRail")
	if err := os.MkdirAll(proofRail, 0o755); err != nil {
		t.Fatalf("create the regular state parent: %v", err)
	}
	statePath := filepath.Join(proofRail, "agent-runner-admission.json")
	valid := p133AdmissionStateRaw(t, p133ValidAdmissionState())
	if err := os.WriteFile(statePath, valid, 0o600); err != nil {
		t.Fatalf("write the regular state fixture: %v", err)
	}
	raw, err := readAgentRunnerAdmissionStateFileBounded(statePath)
	if err != nil {
		t.Fatalf("the production reader must read an ordinary state file, got %v", err)
	}
	if string(raw) != string(valid) {
		t.Fatalf("the production reader returned %d bytes, want %d", len(raw), len(valid))
	}

	// A junction as the grandparent (%LOCALAPPDATA% shape) pointing at a
	// directory that contains a valid state file must be refused.
	link := filepath.Join(base, "junction")
	if output, err := exec.Command("cmd", "/c", "mklink", "/J", link, realDir).CombinedOutput(); err != nil {
		t.Skipf("the environment cannot create a directory junction (mklink /J): %v: %s", err, strings.TrimSpace(string(output)))
	}
	junctionStatePath := filepath.Join(link, "ProofRail", "agent-runner-admission.json")
	if _, err := os.Stat(junctionStatePath); err != nil {
		t.Fatalf("the junction must resolve the regular state fixture: %v", err)
	}
	if _, err := readAgentRunnerAdmissionStateFileBounded(junctionStatePath); err == nil {
		t.Fatal("the production reader must reject a state file under a junction grandparent")
	}

	// A junction as the immediate parent (ProofRail shape) must also be refused.
	parentJunction := filepath.Join(realDir, "ProofRailLink")
	if output, err := exec.Command("cmd", "/c", "mklink", "/J", parentJunction, proofRail).CombinedOutput(); err != nil {
		t.Skipf("the environment cannot create a second directory junction (mklink /J): %v: %s", err, strings.TrimSpace(string(output)))
	}
	parentJunctionState := filepath.Join(parentJunction, "agent-runner-admission.json")
	if _, err := readAgentRunnerAdmissionStateFileBounded(parentJunctionState); err == nil {
		t.Fatal("the production reader must reject a state file whose immediate parent is a junction")
	}

	// P133 r2: a junction as a deeper ancestor (beyond the old three-component
	// window) must also be refused: every existing ancestor up to the volume root
	// is checked.
	deepReal := filepath.Join(base, "deep-real", "level1", "level2", "level3", "ProofRail")
	if err := os.MkdirAll(deepReal, 0o755); err != nil {
		t.Fatalf("create the deep regular state parent: %v", err)
	}
	deepStateFile := filepath.Join(deepReal, "agent-runner-admission.json")
	if err := os.WriteFile(deepStateFile, valid, 0o600); err != nil {
		t.Fatalf("write the deep regular state fixture: %v", err)
	}
	deepJunction := filepath.Join(base, "deep-junction")
	if output, err := exec.Command("cmd", "/c", "mklink", "/J", deepJunction, filepath.Join(base, "deep-real")).CombinedOutput(); err != nil {
		t.Skipf("the environment cannot create a third directory junction (mklink /J): %v: %s", err, strings.TrimSpace(string(output)))
	}
	deepJunctionState := filepath.Join(deepJunction, "level1", "level2", "level3", "ProofRail", "agent-runner-admission.json")
	if _, err := readAgentRunnerAdmissionStateFileBounded(deepJunctionState); err == nil {
		t.Fatal("the production reader must reject a state file under a junction ancestor four or more levels up")
	}

	// The opened handle's final path comparison is case-insensitive: a
	// case-variant ordinary path still reads and matches.
	if rawUpper, err := readAgentRunnerAdmissionStateFileBounded(strings.ToUpper(statePath)); err != nil {
		t.Fatalf("the production reader must accept a case-variant ordinary path, got %v", err)
	} else if string(rawUpper) != string(valid) {
		t.Fatalf("the case-variant read returned %d bytes, want %d", len(rawUpper), len(valid))
	}

	// The opened handle must be a regular file: a directory is refused.
	if _, err := readAgentRunnerAdmissionStateFileBounded(t.TempDir()); err == nil {
		t.Fatal("the production reader must reject a directory path")
	}
}

// TestAgentRunnerIdentitySelectionKeepsRunLevelLeaseUnreachableWithAdmissionStateWindows
// pins the valid-state counterpart of the run-level lease reachability test:
// prerequisite two is true, prerequisite three is still false, and the gate still
// refuses before Step 0 (zero footprint). Missing/invalid states are covered by
// the fail-closed test above.
func TestAgentRunnerIdentitySelectionKeepsRunLevelLeaseUnreachableWithAdmissionStateWindows(t *testing.T) {
	statePath := p133WriteAdmissionStateFixture(t, p133ValidAdmissionState())
	accounts := map[string]string{p133TestSubjectAcct: p133TestSubjectSID}
	p133InstallAdmissionStateSeams(t, statePath, p133TestOperatorSID, accounts)
	spec := guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: p133TestSubjectAcct}

	prerequisites := agentRunnerIdentitySelectionPrerequisitesFor("windows", spec)
	if !prerequisites.identityAwareObservationWired || !prerequisites.managedProvisioningAdmission {
		t.Fatalf("with a valid admission state prerequisites one and two must hold, got %+v", prerequisites)
	}
	wantPrerequisiteThree := agentRunnerRequestCompletionEvidenceProven("windows")
	if prerequisites.publicationDurabilityProven != wantPrerequisiteThree {
		t.Fatalf("prerequisite three = %t, want %t (P134 request-completion evidence on windows && c6slot only)", prerequisites.publicationDurabilityProven, wantPrerequisiteThree)
	}
	if err := agentRunnerValidateIdentitySelection(spec, "windows"); err != nil {
		if wantPrerequisiteThree {
			t.Fatalf("with all three prerequisites true the C1 gate must open, got %v", err)
		}
		if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
			t.Fatalf("a non-current identity must still be refused before the run-level lease derivation, got %v", err)
		}
	}
	if wantPrerequisiteThree {
		// On the windows && c6slot build the evidence entry satisfies prerequisite
		// three, so the gate no longer blocks before the lease derivation; the
		// default-build refusal path stays pinned by the branch above.
		return
	}

	runRoot := filepath.Join(t.TempDir(), "p133-must-not-exist")
	_, err := ExecuteAgentRunnerRun(context.Background(), AgentRunnerAssemblyOptions{
		RunID:   "run-p133-lease",
		RunRoot: runRoot,
		AgentCLI: AgentRunnerCLIOptions{
			Identity: spec,
		},
	})
	if !errors.Is(err, ErrAgentRunnerIdentitySelectionRefused) {
		t.Fatalf("the assembly must still refuse before Step 0 and the lease derivation, got %v", err)
	}
	if _, statErr := os.Stat(runRoot); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a refused selection must leave zero footprint, stat error = %v", statErr)
	}
}

// p133LookupAccountNameForSID resolves one SID text to its bare account name
// with a two-call LookupAccountSid contract. It is only a fallback for the
// production parsing-chain test when os/user.Current() does not expose the SID.
func p133LookupAccountNameForSID(t *testing.T, sidText string) string {
	t.Helper()
	sid, err := syscall.StringToSid(sidText)
	if err != nil {
		t.Fatalf("parse the operator SID for the account name fallback: %v", err)
	}
	var nameLen, domainLen, use uint32
	_ = syscall.LookupAccountSid(nil, sid, nil, &nameLen, nil, &domainLen, &use)
	if nameLen == 0 {
		t.Fatal("LookupAccountSid must report the operator account name length")
	}
	name := make([]uint16, nameLen)
	domain := make([]uint16, domainLen+1)
	if err := syscall.LookupAccountSid(nil, sid, &name[0], &nameLen, &domain[0], &domainLen, &use); err != nil {
		t.Fatalf("LookupAccountSid must resolve the operator account name: %v", err)
	}
	if use != agentRunnerAdmissionSidTypeUser {
		t.Fatalf("the operator account SID must resolve to SidTypeUser (1), got %d", use)
	}
	return syscall.UTF16ToString(name[:nameLen])
}

// TestAgentRunnerAdmissionProductionParsingChainWindows directly exercises the
// production account-resolution chain without elevation: the process token user
// SID matches os/user.Current(), LookupAccountNameW resolves the current
// operator account back to the same SID, and an admission state whose subject
// SID is the current operator SID is refused by both the pure validator and the
// Windows authorize chain. The test must pass non-elevated and never skips.
func TestAgentRunnerAdmissionProductionParsingChainWindows(t *testing.T) {
	current, err := user.Current()
	if err != nil {
		t.Fatalf("os/user.Current must resolve the current operator: %v", err)
	}
	operatorSID, err := currentOperatorUserSIDText()
	if err != nil || strings.TrimSpace(operatorSID) == "" {
		t.Fatalf("currentOperatorUserSIDText must return a non-empty process token user SID: %v", err)
	}
	username := strings.TrimSpace(current.Username)
	sidFromUser := strings.TrimSpace(current.Uid)
	if sidFromUser == "" {
		// Fallback: the token already supplied the SID; resolve its account name.
		username = p133LookupAccountNameForSID(t, operatorSID)
	} else if !strings.EqualFold(sidFromUser, operatorSID) {
		t.Fatalf("currentOperatorUserSIDText = %q does not match os/user.Current().Uid = %q", operatorSID, sidFromUser)
	}
	if username == "" {
		t.Fatal("the current operator account name is empty")
	}

	// LookupAccountNameW must resolve the operator account back to the same SID.
	// A domain-qualified name is tried first, then the short account name.
	candidates := []string{username}
	if slash := strings.LastIndex(username, `\`); slash >= 0 && slash+1 < len(username) {
		candidates = append(candidates, username[slash+1:])
	}
	resolvedSID := ""
	resolvedName := ""
	for _, candidate := range candidates {
		sid, resolveErr := lookupLocalAccountSIDText(candidate)
		if resolveErr == nil && strings.TrimSpace(sid) != "" {
			resolvedSID = sid
			resolvedName = candidate
			break
		}
	}
	if resolvedSID == "" {
		t.Fatalf("lookupLocalAccountSIDText must resolve the current operator account %q", username)
	}
	if !strings.EqualFold(resolvedSID, operatorSID) {
		t.Fatalf("lookupLocalAccountSIDText resolved the operator account to %q, want the token SID %q", resolvedSID, operatorSID)
	}
	username = resolvedName

	// The Windows authorize chain refuses a domain-qualified or UPN account for
	// its SHAPE before reading the state file, which would turn this test into a
	// false positive. Use the bare local short name so the refusal can only come
	// from the on-disk operator-SID rule.
	shortName := username
	if slash := strings.LastIndex(shortName, `\`); slash >= 0 && slash+1 < len(shortName) {
		shortName = shortName[slash+1:]
	}
	if strings.Contains(shortName, "@") || strings.TrimSpace(shortName) == "" {
		shortName = p133LookupAccountNameForSID(t, operatorSID)
		if slash := strings.LastIndex(shortName, `\`); slash >= 0 && slash+1 < len(shortName) {
			shortName = shortName[slash+1:]
		}
	}
	shortName = strings.TrimSpace(shortName)
	if shortName == "" || strings.ContainsAny(shortName, `\@`) {
		t.Fatalf("the operator local short account name %q must be non-empty and carry neither a domain separator nor a UPN suffix", shortName)
	}
	shortNameSID, shortResolveErr := lookupLocalAccountSIDText(shortName)
	if shortResolveErr != nil || !strings.EqualFold(strings.TrimSpace(shortNameSID), operatorSID) {
		t.Fatalf("lookupLocalAccountSIDText(%q) = %q (err=%v), want the process token SID %q", shortName, shortNameSID, shortResolveErr, operatorSID)
	}

	// An admission state whose subject SID is the current operator SID must be
	// refused by the pure validator with the dedicated operator-SID diagnostic.
	state := p133ValidAdmissionState()
	state.SubjectAccount = shortName
	state.SubjectSid = operatorSID
	raw := p133AdmissionStateRaw(t, state)
	deps := agentRunnerAdmissionStateValidation{
		selectedAccount:        shortName,
		currentOperatorSID:     operatorSID,
		resolveAccountSID:      lookupLocalAccountSIDText,
		requireLocalAccountSID: func(string) error { return nil },
	}
	const wantOperatorRefusal = "admission state: subjectSid names the current operator"
	if err := agentRunnerAdmissionStateValidate(raw, deps); err == nil {
		t.Fatal("an admission state whose subject SID is the current operator SID must be refused")
	} else if err.Error() != wantOperatorRefusal {
		t.Fatalf("the operator-SID refusal must be exactly %q, got %q", wantOperatorRefusal, err.Error())
	}
	// Control: changing ONLY the current operator SID (to another well-formed
	// SID) flips the same record and the same resolution chain to accepted. This
	// pins the refusal above to the operator-SID rule and nothing else.
	const controlOperatorSID = "S-1-5-21-1111111111-2222222222-3333333333-4242"
	if strings.EqualFold(controlOperatorSID, operatorSID) {
		t.Fatalf("the control operator SID %q must differ from the current operator SID", controlOperatorSID)
	}
	controlDeps := deps
	controlDeps.currentOperatorSID = controlOperatorSID
	if err := agentRunnerAdmissionStateValidate(raw, controlDeps); err != nil {
		t.Fatalf("the same record with a different current operator SID must be accepted, got %v", err)
	}

	statePath := filepath.Join(t.TempDir(), "operator-subject-admission-state.json")
	if err := os.WriteFile(statePath, raw, 0o600); err != nil {
		t.Fatalf("write the operator-subject admission state fixture: %v", err)
	}
	previousPath := agentRunnerAdmissionStatePath
	previousRead := agentRunnerAdmissionStateReadFile
	previousResolve := agentRunnerAdmissionStateResolveAccountSID
	previousOperator := agentRunnerAdmissionStateCurrentOperatorSID
	previousLocalProof := agentRunnerAdmissionStateRequireLocalAccountSID
	reads := 0
	var lastReadErr error
	lastReadLen := -1
	agentRunnerAdmissionStatePath = func() (string, error) { return statePath, nil }
	agentRunnerAdmissionStateReadFile = func(name string) ([]byte, error) {
		reads++
		data, readErr := readAgentRunnerAdmissionStateFileBounded(name)
		lastReadErr = readErr
		lastReadLen = len(data)
		return data, readErr
	}
	agentRunnerAdmissionStateResolveAccountSID = lookupLocalAccountSIDText
	agentRunnerAdmissionStateCurrentOperatorSID = currentOperatorUserSIDText
	// agentRunnerAdmissionStateRequireLocalAccountSID stays at its production
	// default (adapters.RequireLocalManagedAgentAccountSID): the local operator
	// SID must pass the real local SAM proof for the control below to authorize.
	t.Cleanup(func() {
		agentRunnerAdmissionStatePath = previousPath
		agentRunnerAdmissionStateReadFile = previousRead
		agentRunnerAdmissionStateResolveAccountSID = previousResolve
		agentRunnerAdmissionStateCurrentOperatorSID = previousOperator
		agentRunnerAdmissionStateRequireLocalAccountSID = previousLocalProof
	})
	spec := guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: shortName}
	if agentRunnerAdmissionStateAuthorizes(spec) {
		t.Fatal("the current operator SID must never authorize the admission state")
	}
	if reads != 1 {
		t.Fatalf("the operator-subject admission check must read the state file exactly once (proving the on-disk operator-SID refusal instead of the account-shape short circuit), got %d reads", reads)
	}
	if lastReadErr != nil {
		t.Fatalf("the operator-subject admission check must prove a successful bounded read, got error %v", lastReadErr)
	}
	if lastReadLen != len(raw) {
		t.Fatalf("the operator-subject admission check must read exactly %d bytes through the bounded reader, got %d", len(raw), lastReadLen)
	}

	// Control: switching ONLY the operator SID seam flips the same record and
	// the same production entry to accepted, again with exactly one successful
	// bounded read of the same state file.
	agentRunnerAdmissionStateCurrentOperatorSID = func() (string, error) { return controlOperatorSID, nil }
	reads = 0
	lastReadErr = nil
	lastReadLen = -1
	if !agentRunnerAdmissionStateAuthorizes(spec) {
		t.Fatal("the same record with a different current operator SID must authorize through the production entry")
	}
	if reads != 1 {
		t.Fatalf("the control admission check must read the state file exactly once, got %d reads", reads)
	}
	if lastReadErr != nil {
		t.Fatalf("the control admission check must prove a successful bounded read, got error %v", lastReadErr)
	}
	if lastReadLen != len(raw) {
		t.Fatalf("the control admission check must read exactly %d bytes through the bounded reader, got %d", len(raw), lastReadLen)
	}
}

// TestAgentRunnerAdmissionStateDedicatedAccountShapeZeroReadsWindows pins the
// P133 r1 ⑥ Medium dedicated account shape rule at the Windows authorizer: empty,
// whitespace, domain-qualified and UPN accounts are refused before the state file
// is resolved or read (zero reads), while a well-formed local short name still
// performs the single read (positive control).
func TestAgentRunnerAdmissionStateDedicatedAccountShapeZeroReadsWindows(t *testing.T) {
	statePath := p133WriteAdmissionStateFixture(t, p133ValidAdmissionState())
	accounts := map[string]string{p133TestSubjectAcct: p133TestSubjectSID}
	reads := p133InstallAdmissionStateSeams(t, statePath, p133TestOperatorSID, accounts)

	specs := []guard.ProcessIdentitySpec{
		{Kind: guard.IdentityDedicated},
		{Kind: guard.IdentityDedicated, Account: "   "},
		{Kind: guard.IdentityDedicated, Account: `CORP\pfrail_ded`},
		{Kind: guard.IdentityDedicated, Account: "pfrail_ded@example.com"},
	}
	for _, spec := range specs {
		if agentRunnerAdmissionStateAuthorizes(spec) {
			t.Fatalf("the malformed dedicated account selection %+v must not authorize", spec)
		}
	}
	if *reads != 0 {
		t.Fatalf("a malformed dedicated account selection must not read the state file, got %d reads", *reads)
	}

	valid := guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: p133TestSubjectAcct}
	if !agentRunnerAdmissionStateAuthorizes(valid) {
		t.Fatal("a well-formed dedicated admission selection must authorize in the positive control")
	}
	if *reads != 1 {
		t.Fatalf("a well-formed dedicated selection must read the state file exactly once, got %d", *reads)
	}
}

// TestAgentRunnerAdmissionLocalAccountProofWindows pins the P133 r1 ⑥ Medium
// local-SAM proof on the real host: adapters.RequireLocalManagedAgentAccountSID
// accepts a real local account SID and refuses a synthetic domain-shaped SID; the
// pure validator threaded with that proof accepts the real local SID and refuses
// the synthetic one.
func TestAgentRunnerAdmissionLocalAccountProofWindows(t *testing.T) {
	operatorSID, err := currentOperatorUserSIDText()
	if err != nil || strings.TrimSpace(operatorSID) == "" {
		t.Fatalf("currentOperatorUserSIDText must return the process token user SID: %v", err)
	}
	if err := adapters.RequireLocalManagedAgentAccountSID(operatorSID); err != nil {
		t.Skipf("the current operator %s is not a local account on this host, so the live local-account acceptance path cannot be exercised: %v", operatorSID, err)
	}

	fakeDomainSID := "S-1-5-21-1-2-3-1001"
	if strings.EqualFold(fakeDomainSID, operatorSID) {
		t.Fatal("the synthetic domain SID must not collide with the operator SID")
	}
	if err := adapters.RequireLocalManagedAgentAccountSID(fakeDomainSID); err == nil {
		t.Fatalf("the synthetic domain SID %q must be refused by the local account proof", fakeDomainSID)
	} else if !strings.Contains(err.Error(), "local account") {
		t.Fatalf("the synthetic SID refusal must name the local account domain, got %v", err)
	}

	// Find a real local account SID distinct from the operator. The built-in
	// Administrator (-500) and Guest (-501) RIDs always exist in the local SAM;
	// try them and skip when neither resolves on this host.
	ridIndex := strings.LastIndex(operatorSID, "-")
	if ridIndex <= 0 {
		t.Fatalf("the operator SID %q carries no relative identifier", operatorSID)
	}
	domainPrefix := operatorSID[:ridIndex]
	localSID := ""
	for _, rid := range []string{"-500", "-501"} {
		candidate := domainPrefix + rid
		if strings.EqualFold(candidate, operatorSID) {
			continue
		}
		if err := adapters.RequireLocalManagedAgentAccountSID(candidate); err == nil {
			localSID = candidate
			break
		}
	}
	if localSID == "" {
		t.Skip("no second local user account SID is available on this host to exercise the acceptance path")
	}

	localState := p133ValidAdmissionState()
	localState.SubjectSid = localSID
	localDeps := agentRunnerAdmissionStateValidation{
		selectedAccount:        p133TestSubjectAcct,
		currentOperatorSID:     p133TestOperatorSID,
		resolveAccountSID:      func(string) (string, error) { return localSID, nil },
		requireLocalAccountSID: adapters.RequireLocalManagedAgentAccountSID,
	}
	if err := agentRunnerAdmissionStateValidate(p133AdmissionStateRaw(t, localState), localDeps); err != nil {
		t.Fatalf("a real local account SID must pass the admission state validation, got %v", err)
	}

	fakeState := p133ValidAdmissionState()
	fakeState.SubjectSid = fakeDomainSID
	fakeDeps := agentRunnerAdmissionStateValidation{
		selectedAccount:        p133TestSubjectAcct,
		currentOperatorSID:     p133TestOperatorSID,
		resolveAccountSID:      func(string) (string, error) { return fakeDomainSID, nil },
		requireLocalAccountSID: adapters.RequireLocalManagedAgentAccountSID,
	}
	err = agentRunnerAdmissionStateValidate(p133AdmissionStateRaw(t, fakeState), fakeDeps)
	if err == nil {
		t.Fatalf("the synthetic domain SID %q must be refused by the admission state validation", fakeDomainSID)
	}
	if !strings.Contains(err.Error(), "local account") {
		t.Fatalf("the synthetic domain SID refusal must name the local account, got %v", err)
	}
}
