package console

// P133 S2-BYOK-ACL-ADMISSION: platform-neutral tests of the pure admission state
// validator. The validator has no OS dependency, so this file runs on every
// platform and pins the fail-closed schema rules.

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const (
	p133TestOperatorSID  = "S-1-5-21-1111111111-2222222222-3333333333-1001"
	p133TestSubjectSID   = "S-1-5-21-1111111111-2222222222-3333333333-2002"
	p133TestOtherSID     = "S-1-5-21-1111111111-2222222222-3333333333-3003"
	p133TestSubjectAcct  = "pfrail_ded"
	p133TestOtherAcct    = "pfrail_other"
	p133TestIdentityHash = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	p133TestFourSlotHash = "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func p133TestIntPtr(value int) *int    { return &value }
func p133TestBoolPtr(value bool) *bool { return &value }

func p133ValidAdmissionState() agentRunnerAdmissionState {
	return agentRunnerAdmissionState{
		SchemaVersion:        agentRunnerAdmissionStateSchemaVersion,
		TakenAtUtc:           "2026-12-20T10:00:00Z",
		SubjectAccount:       p133TestSubjectAcct,
		SubjectSid:           p133TestSubjectSID,
		Kind:                 agentRunnerAdmissionStateKindDedicated,
		RunRoot:              `D:\real-tree\run-root`,
		IdentityDomainDigest: p133TestIdentityHash,
		FourSlotDomainDigest: p133TestFourSlotHash,
		SlotResults: []agentRunnerAdmissionSlotResult{
			{Role: agentRunnerAdmissionSlotParentDirectory, Path: `D:\real-tree\run-root`, Kind: agentRunnerAdmissionSlotKindDirectory, RightsProbed: p133TestIntPtr(7), Granted: p133TestIntPtr(0)},
			{Role: agentRunnerAdmissionSlotPolicyDirectory, Path: `D:\real-tree\run-root\agent-runner-policy`, Kind: agentRunnerAdmissionSlotKindDirectory, RightsProbed: p133TestIntPtr(7), Granted: p133TestIntPtr(0)},
			{Role: agentRunnerAdmissionSlotArtifact, Path: `D:\real-tree\run-root\agent-runner-policy\t.s.1.policy.json`, Kind: agentRunnerAdmissionSlotKindFile, RightsProbed: p133TestIntPtr(7), Granted: p133TestIntPtr(0)},
			{Role: agentRunnerAdmissionSlotAnchor, Path: `D:\real-tree\run-root\agent-runner-policy\t.s.1.anchor.json`, Kind: agentRunnerAdmissionSlotKindFile, RightsProbed: p133TestIntPtr(7), Granted: p133TestIntPtr(0)},
		},
		TokenBinding: agentRunnerAdmissionTokenBinding{
			Source:             agentRunnerAdmissionStateTokenSource,
			AccountMatchesSpec: p133TestBoolPtr(true),
			Elevated:           p133TestBoolPtr(true),
		},
		Refusal: p133TestBoolPtr(false),
	}
}

func p133AdmissionStateDeps() agentRunnerAdmissionStateValidation {
	return agentRunnerAdmissionStateValidation{
		selectedAccount:        p133TestSubjectAcct,
		currentOperatorSID:     p133TestOperatorSID,
		resolveAccountSID:      p133AdmissionStateResolveAccount,
		requireLocalAccountSID: func(string) error { return nil },
	}
}

func p133AdmissionStateResolveAccount(account string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(account)) {
	case p133TestSubjectAcct:
		return p133TestSubjectSID, nil
	case p133TestOtherAcct:
		return p133TestOtherSID, nil
	}
	return "", errors.New("unresolved account")
}

func p133AdmissionStateRaw(t *testing.T, state agentRunnerAdmissionState) []byte {
	t.Helper()
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		t.Fatalf("encode the admission state fixture: %v", err)
	}
	return append(raw, '\n')
}

func p133AdmissionStateMap(t *testing.T, state agentRunnerAdmissionState) map[string]any {
	t.Helper()
	raw, err := json.Marshal(state)
	if err != nil {
		t.Fatalf("encode the admission state fixture: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("decode the admission state fixture into a map: %v", err)
	}
	return decoded
}

func p133AdmissionMapRaw(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode the mutated admission state fixture: %v", err)
	}
	return append(raw, '\n')
}

func TestAgentRunnerAdmissionStateValidateAcceptsValidRecord(t *testing.T) {
	state := p133ValidAdmissionState()
	if err := agentRunnerAdmissionStateValidate(p133AdmissionStateRaw(t, state), p133AdmissionStateDeps()); err != nil {
		t.Fatalf("the valid admission state must be accepted, got %v", err)
	}

	// SID spelling is compared case-insensitively.
	lower := state
	lower.SubjectSid = strings.ToLower(state.SubjectSid)
	if err := agentRunnerAdmissionStateValidate(p133AdmissionStateRaw(t, lower), p133AdmissionStateDeps()); err != nil {
		t.Fatalf("a lowercase subject SID spelling must still be accepted, got %v", err)
	}

	// Slot order is a set of four roles, not a positional schema.
	reordered := state
	reordered.SlotResults = []agentRunnerAdmissionSlotResult{
		state.SlotResults[3], state.SlotResults[0], state.SlotResults[2], state.SlotResults[1],
	}
	if err := agentRunnerAdmissionStateValidate(p133AdmissionStateRaw(t, reordered), p133AdmissionStateDeps()); err != nil {
		t.Fatalf("a reordered four-slot vector must still be accepted, got %v", err)
	}

	// A fractional RFC3339 timestamp is accepted.
	fractional := state
	fractional.TakenAtUtc = "2026-12-20T10:00:00.1234567Z"
	if err := agentRunnerAdmissionStateValidate(p133AdmissionStateRaw(t, fractional), p133AdmissionStateDeps()); err != nil {
		t.Fatalf("a fractional RFC3339 timestamp must be accepted, got %v", err)
	}

	// Path relation normalization accepts forward slashes and case variants.
	normalized := state
	normalized.RunRoot = `d:/REAL-TREE/Run-Root/`
	normalized.SlotResults = append([]agentRunnerAdmissionSlotResult(nil), state.SlotResults...)
	normalized.SlotResults[0].Path = `d:/real-tree/run-root`
	normalized.SlotResults[1].Path = `D:/REAL-TREE/run-root/Agent-Runner-Policy`
	normalized.SlotResults[2].Path = `d:\real-tree\RUN-ROOT\AGENT-RUNNER-POLICY\T.S.1.POLICY.JSON`
	normalized.SlotResults[3].Path = `d:\real-tree\run-root\agent-runner-policy\t.s.1.ANCHOR.json`
	if err := agentRunnerAdmissionStateValidate(p133AdmissionStateRaw(t, normalized), p133AdmissionStateDeps()); err != nil {
		t.Fatalf("normalized case/separator path variants must still be accepted, got %v", err)
	}

	// A UNC run root with its matching four-slot paths is accepted.
	uncState := state
	uncState.RunRoot = `\\FileServer\Share\run-root`
	uncState.SlotResults = append([]agentRunnerAdmissionSlotResult(nil), state.SlotResults...)
	uncState.SlotResults[0].Path = `\\fileserver\share\RUN-ROOT`
	uncState.SlotResults[1].Path = `\\fileserver\share\run-root\agent-runner-policy`
	uncState.SlotResults[2].Path = `\\fileserver\share\run-root\agent-runner-policy\t.s.1.policy.json`
	uncState.SlotResults[3].Path = `\\fileserver\share\run-root\agent-runner-policy\t.s.1.anchor.json`
	if err := agentRunnerAdmissionStateValidate(p133AdmissionStateRaw(t, uncState), p133AdmissionStateDeps()); err != nil {
		t.Fatalf("a UNC run root with matching slot paths must be accepted, got %v", err)
	}
}

func TestAgentRunnerAdmissionStateValidateRejectsInvalidRecords(t *testing.T) {
	mutatedState := func(mutate func(*agentRunnerAdmissionState)) func(*testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
		return func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			t.Helper()
			state := p133ValidAdmissionState()
			mutate(&state)
			return p133AdmissionStateRaw(t, state), p133AdmissionStateDeps()
		}
	}
	mutatedDeps := func(mutate func(*agentRunnerAdmissionStateValidation)) func(*testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
		return func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			t.Helper()
			deps := p133AdmissionStateDeps()
			mutate(&deps)
			return p133AdmissionStateRaw(t, p133ValidAdmissionState()), deps
		}
	}
	mutatedMap := func(mutate func(map[string]any)) func(*testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
		return func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			t.Helper()
			decoded := p133AdmissionStateMap(t, p133ValidAdmissionState())
			mutate(decoded)
			return p133AdmissionMapRaw(t, decoded), p133AdmissionStateDeps()
		}
	}
	mutatedSlotMap := func(mutate func(map[string]any)) func(*testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
		return func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			t.Helper()
			decoded := p133AdmissionStateMap(t, p133ValidAdmissionState())
			slots, ok := decoded["slotResults"].([]any)
			if !ok || len(slots) == 0 {
				t.Fatal("the fixture slotResults must decode as a non-empty array")
			}
			slot, ok := slots[0].(map[string]any)
			if !ok {
				t.Fatal("the fixture slot must decode as an object")
			}
			mutate(slot)
			return p133AdmissionMapRaw(t, decoded), p133AdmissionStateDeps()
		}
	}
	mutatedTokenMap := func(mutate func(map[string]any)) func(*testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
		return func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			t.Helper()
			decoded := p133AdmissionStateMap(t, p133ValidAdmissionState())
			binding, ok := decoded["tokenBinding"].(map[string]any)
			if !ok {
				t.Fatal("the fixture tokenBinding must decode as an object")
			}
			mutate(binding)
			return p133AdmissionMapRaw(t, decoded), p133AdmissionStateDeps()
		}
	}
	validRaw := func(t *testing.T) []byte {
		t.Helper()
		return p133AdmissionStateRaw(t, p133ValidAdmissionState())
	}
	rewriteRaw := func(t *testing.T, anchor, replacement string) []byte {
		t.Helper()
		raw := string(validRaw(t))
		if !strings.Contains(raw, anchor) {
			t.Fatalf("the valid admission state fixture must contain %q", anchor)
		}
		mutated := strings.Replace(raw, anchor, replacement, 1)
		if mutated == raw {
			t.Fatalf("the key mutation %q must rewrite the fixture", anchor)
		}
		return []byte(mutated)
	}
	duplicateKeyRaw := func(t *testing.T, anchor, replacement string) []byte {
		t.Helper()
		return rewriteRaw(t, anchor, replacement)
	}

	cases := []struct {
		name      string
		build     func(*testing.T) ([]byte, agentRunnerAdmissionStateValidation)
		wantError string
	}{
		{name: "empty bytes", build: func(*testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return nil, p133AdmissionStateDeps()
		}},
		{name: "invalid utf8", build: func(*testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return []byte{0xff, 0xfe, 0xfd}, p133AdmissionStateDeps()
		}},
		{name: "bom prefix", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return append([]byte{0xEF, 0xBB, 0xBF}, validRaw(t)...), p133AdmissionStateDeps()
		}},
		{name: "truncated json", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			raw := validRaw(t)
			return raw[:len(raw)/2], p133AdmissionStateDeps()
		}},
		{name: "invalid json", build: func(*testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return []byte("{not-json"), p133AdmissionStateDeps()
		}},
		{name: "top-level array", build: func(*testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return []byte("[]\n"), p133AdmissionStateDeps()
		}},
		{name: "trailing value", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			raw := validRaw(t)
			return append(raw, raw...), p133AdmissionStateDeps()
		}},
		{name: "oversized record", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			raw := validRaw(t)
			padding := bytes.Repeat([]byte(" "), agentRunnerAdmissionStateByteBound+1)
			return append(raw, padding...), p133AdmissionStateDeps()
		}},
		{name: "schema version zero", build: mutatedState(func(s *agentRunnerAdmissionState) { s.SchemaVersion = 0 })},
		{name: "schema version two", build: mutatedState(func(s *agentRunnerAdmissionState) { s.SchemaVersion = 2 })},
		{name: "schema version string", build: mutatedMap(func(m map[string]any) { m["schemaVersion"] = "1" })},
		{name: "takenAtUtc empty", build: mutatedState(func(s *agentRunnerAdmissionState) { s.TakenAtUtc = "" })},
		{name: "takenAtUtc invalid", build: mutatedState(func(s *agentRunnerAdmissionState) { s.TakenAtUtc = "2026-12-20 10:00:00" })},
		{name: "kind restricted", build: mutatedState(func(s *agentRunnerAdmissionState) { s.Kind = "restricted" })},
		{name: "kind empty", build: mutatedState(func(s *agentRunnerAdmissionState) { s.Kind = "" })},
		{name: "runRoot empty", build: mutatedState(func(s *agentRunnerAdmissionState) { s.RunRoot = "  " })},
		{name: "identity digest malformed", build: mutatedState(func(s *agentRunnerAdmissionState) { s.IdentityDomainDigest = "sha256:xyz" })},
		{name: "four slot digest malformed", build: mutatedState(func(s *agentRunnerAdmissionState) { s.FourSlotDomainDigest = strings.Repeat("b", 64) })},
		{name: "identity digest uppercase", build: mutatedState(func(s *agentRunnerAdmissionState) { s.IdentityDomainDigest = strings.ToUpper(s.IdentityDomainDigest) })},
		{name: "digests equal", build: mutatedState(func(s *agentRunnerAdmissionState) { s.FourSlotDomainDigest = s.IdentityDomainDigest })},
		{name: "refusal true", build: mutatedState(func(s *agentRunnerAdmissionState) { s.Refusal = p133TestBoolPtr(true) })},
		{name: "refusal missing", build: mutatedMap(func(m map[string]any) { delete(m, "refusal") })},
		{name: "refusal null", build: mutatedMap(func(m map[string]any) { m["refusal"] = nil })},
		{name: "subjectAccount empty", build: mutatedState(func(s *agentRunnerAdmissionState) { s.SubjectAccount = " " })},
		{name: "subjectAccount missing", build: mutatedMap(func(m map[string]any) { delete(m, "subjectAccount") })},
		{name: "subjectAccount unresolved", build: mutatedState(func(s *agentRunnerAdmissionState) { s.SubjectAccount = "pfrail_absent" })},
		{name: "subjectSid empty", build: mutatedState(func(s *agentRunnerAdmissionState) { s.SubjectSid = "" })},
		{name: "subjectSid malformed", build: mutatedState(func(s *agentRunnerAdmissionState) { s.SubjectSid = "S-1-5-21-1-2-3" })},
		{name: "subjectSid builtin everyone", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			state := p133ValidAdmissionState()
			state.SubjectSid = "S-1-1-0"
			deps := p133AdmissionStateDeps()
			deps.resolveAccountSID = func(string) (string, error) { return "S-1-1-0", nil }
			return p133AdmissionStateRaw(t, state), deps
		}},
		{name: "subjectSid operator", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			state := p133ValidAdmissionState()
			state.SubjectSid = p133TestOperatorSID
			deps := p133AdmissionStateDeps()
			deps.resolveAccountSID = func(string) (string, error) { return p133TestOperatorSID, nil }
			return p133AdmissionStateRaw(t, state), deps
		}},
		{name: "subjectSid builtin system", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			state := p133ValidAdmissionState()
			state.SubjectSid = "S-1-5-18"
			deps := p133AdmissionStateDeps()
			deps.resolveAccountSID = func(string) (string, error) { return "S-1-5-18", nil }
			return p133AdmissionStateRaw(t, state), deps
		}},
		{name: "subjectSid builtin administrators", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			state := p133ValidAdmissionState()
			state.SubjectSid = "S-1-5-32-544"
			deps := p133AdmissionStateDeps()
			deps.resolveAccountSID = func(string) (string, error) { return "S-1-5-32-544", nil }
			return p133AdmissionStateRaw(t, state), deps
		}},
		{name: "selected account empty", build: mutatedDeps(func(d *agentRunnerAdmissionStateValidation) { d.selectedAccount = "" })},
		{name: "selected account unresolved", build: mutatedDeps(func(d *agentRunnerAdmissionStateValidation) { d.selectedAccount = "pfrail_absent" })},
		{name: "selected account different sid", build: mutatedDeps(func(d *agentRunnerAdmissionStateValidation) { d.selectedAccount = p133TestOtherAcct })},
		{name: "operator sid unavailable", build: mutatedDeps(func(d *agentRunnerAdmissionStateValidation) { d.currentOperatorSID = "" })},
		{name: "resolver unavailable", build: mutatedDeps(func(d *agentRunnerAdmissionStateValidation) { d.resolveAccountSID = nil })},
		{name: "local account proof unavailable", build: mutatedDeps(func(d *agentRunnerAdmissionStateValidation) { d.requireLocalAccountSID = nil }), wantError: "local account"},
		{name: "local account proof refuses subject sid", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			t.Helper()
			deps := p133AdmissionStateDeps()
			deps.requireLocalAccountSID = func(string) error {
				return errors.New("the SID is not in the local account domain")
			}
			return p133AdmissionStateRaw(t, p133ValidAdmissionState()), deps
		}, wantError: "local account"},
		{name: "slotResults missing", build: mutatedMap(func(m map[string]any) { delete(m, "slotResults") })},
		{name: "slotResults null", build: mutatedMap(func(m map[string]any) { m["slotResults"] = nil })},
		{name: "slotResults three", build: mutatedState(func(s *agentRunnerAdmissionState) { s.SlotResults = s.SlotResults[:3] })},
		{name: "slotResults five", build: mutatedState(func(s *agentRunnerAdmissionState) {
			s.SlotResults = append(s.SlotResults, s.SlotResults[0])
		})},
		{name: "slotResults unknown role", build: mutatedState(func(s *agentRunnerAdmissionState) { s.SlotResults[0].Role = "workspace" })},
		{name: "slotResults duplicate role", build: mutatedState(func(s *agentRunnerAdmissionState) { s.SlotResults[1].Role = s.SlotResults[0].Role })},
		{name: "slot kind wrong", build: mutatedState(func(s *agentRunnerAdmissionState) { s.SlotResults[2].Kind = agentRunnerAdmissionSlotKindDirectory })},
		{name: "slot path empty", build: mutatedState(func(s *agentRunnerAdmissionState) { s.SlotResults[0].Path = "  " })},
		{name: "slot rightsProbed six", build: mutatedState(func(s *agentRunnerAdmissionState) { s.SlotResults[0].RightsProbed = p133TestIntPtr(6) })},
		{name: "slot rightsProbed nil", build: mutatedState(func(s *agentRunnerAdmissionState) { s.SlotResults[0].RightsProbed = nil })},
		{name: "slot granted one", build: mutatedState(func(s *agentRunnerAdmissionState) { s.SlotResults[0].Granted = p133TestIntPtr(1) })},
		{name: "slot granted nil", build: mutatedState(func(s *agentRunnerAdmissionState) { s.SlotResults[0].Granted = nil })},
		{name: "slot parent path differs from runRoot", build: mutatedState(func(s *agentRunnerAdmissionState) {
			s.SlotResults[0].Path = `D:\other-tree\run-root`
		})},
		{name: "runRoot relative", build: mutatedState(func(s *agentRunnerAdmissionState) {
			s.RunRoot = `real-tree\run-root`
		})},
		{name: "slot policy path relative", build: mutatedState(func(s *agentRunnerAdmissionState) {
			s.SlotResults[1].Path = `agent-runner-policy`
		})},
		{name: "slot artifact path with dotdot segment", build: mutatedState(func(s *agentRunnerAdmissionState) {
			s.SlotResults[2].Path = `D:\real-tree\run-root\agent-runner-policy\..\t.s.1.policy.json`
		})},
		{name: "slot anchor path with NUL", build: mutatedState(func(s *agentRunnerAdmissionState) {
			s.SlotResults[3].Path = "D:\\real-tree\\run-root\\agent-runner-policy\\t.s.1.anchor\u0000.json"
		})},
		{name: "slot policy not under runRoot", build: mutatedState(func(s *agentRunnerAdmissionState) {
			s.SlotResults[1].Path = `D:\real-tree\other\agent-runner-policy`
		})},
		{name: "slot policy equals runRoot", build: mutatedState(func(s *agentRunnerAdmissionState) {
			s.SlotResults[1].Path = `D:\real-tree\run-root`
		})},
		{name: "slot artifact not under policy", build: mutatedState(func(s *agentRunnerAdmissionState) {
			s.SlotResults[2].Path = `D:\real-tree\run-root\t.s.1.policy.json`
		})},
		{name: "slot anchor not directly under policy", build: mutatedState(func(s *agentRunnerAdmissionState) {
			s.SlotResults[3].Path = `D:\real-tree\run-root\agent-runner-policy\sub\t.s.1.anchor.json`
		})},
		{name: "slot artifact equals anchor", build: mutatedState(func(s *agentRunnerAdmissionState) {
			s.SlotResults[3].Path = s.SlotResults[2].Path
		})},
		{name: "top-level kind key uppercase", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return rewriteRaw(t, `"kind": "dedicated",`, `"KIND": "dedicated",`), p133AdmissionStateDeps()
		}},
		{name: "top-level refusal key capitalized", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return rewriteRaw(t, `"refusal": false`, `"Refusal": false`), p133AdmissionStateDeps()
		}},
		{name: "top-level subjectSid key long-s", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return rewriteRaw(t, `"subjectSid": `, `"ſubjectSid": `), p133AdmissionStateDeps()
		}},
		{name: "top-level kind key kelvin sign", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return rewriteRaw(t, `"kind": "dedicated",`, `"Kind": "dedicated",`), p133AdmissionStateDeps()
		}},
		{name: "tokenBinding source key uppercase", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return rewriteRaw(t, `"source": "proofrail/agent-runner",`, `"Source": "proofrail/agent-runner",`), p133AdmissionStateDeps()
		}},
		{name: "slot role key capitalized", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return rewriteRaw(t, `"role": "parent directory",`, `"Role": "parent directory",`), p133AdmissionStateDeps()
		}},
		{name: "tokenBinding value is an array", build: mutatedMap(func(m map[string]any) { m["tokenBinding"] = []any{} })},
		{name: "slotResults value is an object", build: mutatedMap(func(m map[string]any) { m["slotResults"] = map[string]any{} })},
		{name: "scalar field value is an object", build: mutatedMap(func(m map[string]any) { m["kind"] = map[string]any{"name": "dedicated"} })},
		{name: "slot granted missing", build: mutatedSlotMap(func(m map[string]any) { delete(m, "granted") })},
		{name: "slot rightsProbed missing", build: mutatedSlotMap(func(m map[string]any) { delete(m, "rightsProbed") })},
		{name: "slot unknown field", build: mutatedSlotMap(func(m map[string]any) { m["extra"] = true })},
		{name: "slot rightsProbed string", build: mutatedSlotMap(func(m map[string]any) { m["rightsProbed"] = "7" })},
		{name: "tokenBinding missing", build: mutatedMap(func(m map[string]any) { delete(m, "tokenBinding") })},
		{name: "tokenBinding null", build: mutatedMap(func(m map[string]any) { m["tokenBinding"] = nil })},
		{name: "token source wrong", build: mutatedState(func(s *agentRunnerAdmissionState) { s.TokenBinding.Source = "other" })},
		{name: "token source empty", build: mutatedState(func(s *agentRunnerAdmissionState) { s.TokenBinding.Source = "" })},
		{name: "accountMatchesSpec false", build: mutatedState(func(s *agentRunnerAdmissionState) { s.TokenBinding.AccountMatchesSpec = p133TestBoolPtr(false) })},
		{name: "accountMatchesSpec nil", build: mutatedState(func(s *agentRunnerAdmissionState) { s.TokenBinding.AccountMatchesSpec = nil })},
		{name: "elevated false", build: mutatedState(func(s *agentRunnerAdmissionState) { s.TokenBinding.Elevated = p133TestBoolPtr(false) })},
		{name: "elevated nil", build: mutatedState(func(s *agentRunnerAdmissionState) { s.TokenBinding.Elevated = nil })},
		{name: "elevated missing", build: mutatedTokenMap(func(m map[string]any) { delete(m, "elevated") })},
		{name: "accountMatchesSpec missing", build: mutatedTokenMap(func(m map[string]any) { delete(m, "accountMatchesSpec") })},
		{name: "token unknown field", build: mutatedTokenMap(func(m map[string]any) { m["extra"] = true })},
		{name: "unknown top-level field", build: mutatedMap(func(m map[string]any) { m["extra"] = true })},
		{name: "duplicate top-level schemaVersion key", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return duplicateKeyRaw(t,
				"\"schemaVersion\": 1,",
				"\"schemaVersion\": 1,\n  \"schemaVersion\": 1,"), p133AdmissionStateDeps()
		}},
		{name: "duplicate tokenBinding elevated key", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return duplicateKeyRaw(t,
				"\"tokenBinding\": {",
				"\"tokenBinding\": {\n    \"elevated\": true,"), p133AdmissionStateDeps()
		}},
		{name: "duplicate slot role key", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return duplicateKeyRaw(t,
				"\"role\": \"parent directory\",",
				"\"role\": \"parent directory\",\n      \"role\": \"parent directory\","), p133AdmissionStateDeps()
		}},
		{name: "case variant duplicate top-level kind key", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return duplicateKeyRaw(t,
				"\"kind\": \"dedicated\",",
				"\"kind\": \"dedicated\",\n  \"Kind\": \"dedicated\","), p133AdmissionStateDeps()
		}},
		{name: "case variant duplicate tokenBinding source key", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return duplicateKeyRaw(t,
				"\"tokenBinding\": {",
				"\"tokenBinding\": {\n    \"Source\": \"proofrail/agent-runner\","), p133AdmissionStateDeps()
		}},
		{name: "case variant duplicate slot role key", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return duplicateKeyRaw(t,
				"\"role\": \"parent directory\",",
				"\"role\": \"parent directory\",\n      \"Role\": \"parent directory\","), p133AdmissionStateDeps()
		}},
		{name: "unicode simple-fold duplicate subjectSid key", build: func(t *testing.T) ([]byte, agentRunnerAdmissionStateValidation) {
			return duplicateKeyRaw(t,
				"\"subjectSid\": \"S-1-5-21-1111111111-2222222222-3333333333-2002\",",
				"\"subjectSid\": \"S-1-5-21-1111111111-2222222222-3333333333-2002\",\n  \"ſubjectSid\": \"S-1-5-21-1111111111-2222222222-3333333333-2002\","), p133AdmissionStateDeps()
		}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			raw, deps := testCase.build(t)
			err := agentRunnerAdmissionStateValidate(raw, deps)
			if err == nil {
				t.Fatalf("the invalid admission state (%s) must be rejected", testCase.name)
			}
			if testCase.wantError != "" && !strings.Contains(err.Error(), testCase.wantError) {
				t.Fatalf("the refusal for %s must name %q, got %v", testCase.name, testCase.wantError, err)
			}
		})
	}
}

// TestAgentRunnerAdmissionStateTakenAtUtcClosedSet pins the P133 r2 timestamp
// closed set shared with Set-P133AdmissionState.ps1: uppercase Z or a numeric
// offset, at most seven fractional digits, and a real calendar/clock time.
func TestAgentRunnerAdmissionStateTakenAtUtcClosedSet(t *testing.T) {
	valid := []string{
		"2026-12-20T10:00:00Z",
		"2026-12-20T10:00:00+08:00",
		"2026-12-20T10:00:00-05:30",
		"2026-12-20T10:00:00.1Z",
		"2026-12-20T10:00:00.1234567Z",
		"2026-12-20T10:00:00.1234567+08:00",
		"2024-02-29T23:59:59.9999999-11:00",
		"2026-12-20T10:00:00+13:59",
		"2026-12-20T10:00:00-13:59",
		"2026-12-20T10:00:00+14:00",
		"2026-12-20T10:00:00-14:00",
	}
	for _, timestamp := range valid {
		state := p133ValidAdmissionState()
		state.TakenAtUtc = timestamp
		if err := agentRunnerAdmissionStateValidate(p133AdmissionStateRaw(t, state), p133AdmissionStateDeps()); err != nil {
			t.Fatalf("a valid RFC3339 timestamp %q must be accepted, got %v", timestamp, err)
		}
	}
	invalid := []string{
		"2026-12-20T10:00:00z",
		"2026-12-20T10:00:00.12345678Z",
		"2026-12-20T10:00:00.123456789Z",
		"2026-12-20T10:00:00",
		"2026-12-20T10:00:00+0800",
		"2026-12-20T10:00:00.Z",
		"2026-12-20T10:00:00+14:01",
		"2026-12-20T10:00:00-14:01",
		"2026-12-20T10:00:00+15:00",
		"2026-12-20T10:00:00-15:00",
		"2026-02-30T10:00:00Z",
		"2026-13-01T10:00:00Z",
		"2026-12-20T24:00:00Z",
	}
	for _, timestamp := range invalid {
		state := p133ValidAdmissionState()
		state.TakenAtUtc = timestamp
		if err := agentRunnerAdmissionStateValidate(p133AdmissionStateRaw(t, state), p133AdmissionStateDeps()); err == nil {
			t.Fatalf("the invalid timestamp %q must be rejected", timestamp)
		}
	}
}

// TestAgentRunnerAdmissionStatePathClosedSet pins the P133 r2 Windows path
// segment rules shared with Set-P133AdmissionState.ps1.
func TestAgentRunnerAdmissionStatePathClosedSet(t *testing.T) {
	valid := []string{
		`D:\p133\run-root`,
		`D:/p133/run-root/`,
		`C:\`,
		`\\FileServer\Share\p133\run-root`,
		`\\server\share`,
	}
	for _, path := range valid {
		if normalized, ok := agentRunnerAdmissionStateNormalizeWindowsPath(path); !ok {
			t.Fatalf("the canonical Windows path %q must be accepted, got %q", path, normalized)
		}
	}

	invalid := []string{
		`D:\p133\run?root`,
		`D:\p133\run*root`,
		`D:\p133\run:root`,
		`D:\p133\run-root `,
		`D:\p133\run-root.`,
		`D:\p133\CON`,
		`D:\p133\nul`,
		`D:\p133\NUL.json`,
		`D:\p133\CON.txt`,
		`D:\p133\PRN`,
		`D:\p133\AUX`,
		`D:\p133\COM1`,
		`D:\p133\lpt9.txt`,
		`D:\p133\sub\COM9`,
		`D:\p133\..\escape`,
		`D:\p133\.\here`,
		`D:\p133\\double`,
		`D:\p133\a<b`,
		`D:\p133\a>b`,
		`D:\p133\a"b`,
		`D:\p133\a|b`,
		"D:\\p133\\a\u0001b",
		`\\server\share\CON`,
		`\\CON\share\p133`,
		`\\server\sha?re\p133`,
		`D:relative`,
		`relative\path`,
		`\rooted-without-drive`,
	}
	for _, path := range invalid {
		if normalized, ok := agentRunnerAdmissionStateNormalizeWindowsPath(path); ok {
			t.Fatalf("the invalid Windows path %q must be rejected, got %q", path, normalized)
		}
	}
}

// TestAgentRunnerAdmissionStateFoldASCIIPath pins the ASCII-only path fold
// shared with Set-P133AdmissionState.ps1: ASCII case variants fold to the same
// key while non-ASCII case variants such as U+00C4/U+00E4 stay distinct on
// both sides of the validator.
func TestAgentRunnerAdmissionStateFoldASCIIPath(t *testing.T) {
	if agentRunnerAdmissionStateFoldASCIIPath(`D:\RUN`) != agentRunnerAdmissionStateFoldASCIIPath(`d:\run`) {
		t.Fatal("ASCII case variants of a path must fold to the same key")
	}
	if agentRunnerAdmissionStateFoldASCIIPath(`D:\Ä`) == agentRunnerAdmissionStateFoldASCIIPath(`D:\ä`) {
		t.Fatal("non-ASCII case variants must not fold to the same key")
	}

	// End-to-end: an ASCII case variant is accepted.
	asciiState := p133ValidAdmissionState()
	asciiState.RunRoot = `D:\REAL-TREE\Run-Root`
	if err := agentRunnerAdmissionStateValidate(p133AdmissionStateRaw(t, asciiState), p133AdmissionStateDeps()); err != nil {
		t.Fatalf("an ASCII case variant of the path relation must be accepted, got %v", err)
	}

	// End-to-end: a non-ASCII case variant is rejected because the two slots no
	// longer compare equal under the ASCII-only fold.
	nonASCIIState := p133ValidAdmissionState()
	nonASCIIState.RunRoot = `D:\real-tree\Ä-run`
	nonASCIIState.SlotResults = append([]agentRunnerAdmissionSlotResult(nil), asciiState.SlotResults...)
	nonASCIIState.SlotResults[0].Path = `D:\real-tree\ä-run`
	if err := agentRunnerAdmissionStateValidate(p133AdmissionStateRaw(t, nonASCIIState), p133AdmissionStateDeps()); err == nil {
		t.Fatal("a non-ASCII case variant of the path relation must be rejected")
	} else if !strings.Contains(err.Error(), "parent directory") {
		t.Fatalf("the non-ASCII case variant refusal must name the parent directory, got %v", err)
	}

	// P133 fix12: precomposed U+00C9 and decomposed U+0045 U+0301 are distinct
	// under the ASCII-only fold, so a parent/runRoot pair that differs only by
	// Unicode normalization must be rejected.
	precomposed := "D:\\\u00C9\\run-root"
	decomposed := "D:\\E\u0301\\run-root"
	if agentRunnerAdmissionStateFoldASCIIPath(precomposed) == agentRunnerAdmissionStateFoldASCIIPath(decomposed) {
		t.Fatal("precomposed and decomposed non-ASCII path segments must not fold to the same key")
	}
	decomposedState := p133ValidAdmissionState()
	decomposedState.RunRoot = precomposed
	decomposedState.SlotResults = append([]agentRunnerAdmissionSlotResult(nil), decomposedState.SlotResults...)
	decomposedState.SlotResults[0].Path = decomposed
	if err := agentRunnerAdmissionStateValidate(p133AdmissionStateRaw(t, decomposedState), p133AdmissionStateDeps()); err == nil {
		t.Fatal("a precomposed/decomposed path relation must be rejected")
	} else if !strings.Contains(err.Error(), "parent directory") {
		t.Fatalf("the precomposed/decomposed refusal must name the parent directory, got %v", err)
	}
}
