//go:build windows

package adapters

// P133 S2-BYOK-ACL-ADMISSION: the elevated admission proof leg (test-only).
//
// This leg drives the real ACL provisioning scripts against a disposable real
// tree under tmp/P133-S2-BYOK-ACL-ADMISSION/real-tree, derives the production
// dedicated token from the proofrail/agent-runner credential, observes the
// provisioned domain with the identity-domain (:1) and four-slot (:2) entries,
// records the admission proof, exercises two refusal injections and the script's
// refusal-proof rejection, reverts with zero difference, checks the four residue
// classes and only then installs the formal admission state through
// Set-P133AdmissionState.ps1.
//
// The test never logs a credential secret, a password or a full argv. A
// non-elevated session SKIPS with a classified reason; it never reports green.

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/larsonzh/prfrail/internal/evidence"
	"github.com/larsonzh/prfrail/internal/guard"
)

const (
	skipReasonP133Elevation  = "the operator token is not an elevated local administrator, so the P133 admission proof leg cannot run"
	skipReasonP133Credential = "the production dedicated credential (proofrail/agent-runner) is unavailable"
	p133ElevatedOptInEnv     = "PROOFRAIL_P133_ELEVATED_ADMISSION"
	p133RealTreeMarkerName   = ".p133-real-tree-owner"
	p133RealTreeMarkerPrefix = "P133 S2-BYOK-ACL-ADMISSION real-tree owner\n"
	p133AdmissionSchemaVer   = 1
	// P146 R-1 write-door refusal sentences, verbatim from Set-P133AdmissionState.ps1.
	p133ElevationRefusal         = "P116 requires an elevated administrator token (TokenElevation); run this script from an elevated session"
	p133CredentialBindingRefusal = "the admission proof subjectAccount is not bound to the proofrail/agent-runner credential"
)

// p133AdmissionProofSlot is one of the fixed four observed slots in the proof
// schema shared with Set-P133AdmissionState.ps1.
type p133AdmissionProofSlot struct {
	Role         string `json:"role"`
	Path         string `json:"path"`
	Kind         string `json:"kind"`
	RightsProbed int    `json:"rightsProbed"`
	Granted      int    `json:"granted"`
}

// p133AdmissionProofBinding is the token binding of the observation that
// produced the proof.
type p133AdmissionProofBinding struct {
	Source             string `json:"source"`
	AccountMatchesSpec bool   `json:"accountMatchesSpec"`
	Elevated           bool   `json:"elevated"`
}

// p133AdmissionProofRecord is the exact admission proof schema shared with the
// Go validator and Set-P133AdmissionState.ps1. Refusal records use the same
// schema with refusal=true and refusal digests.
type p133AdmissionProofRecord struct {
	SchemaVersion        int                       `json:"schemaVersion"`
	TakenAtUtc           string                    `json:"takenAtUtc"`
	SubjectAccount       string                    `json:"subjectAccount"`
	SubjectSid           string                    `json:"subjectSid"`
	Kind                 string                    `json:"kind"`
	RunRoot              string                    `json:"runRoot"`
	IdentityDomainDigest string                    `json:"identityDomainDigest"`
	FourSlotDomainDigest string                    `json:"fourSlotDomainDigest"`
	SlotResults          []p133AdmissionProofSlot  `json:"slotResults"`
	TokenBinding         p133AdmissionProofBinding `json:"tokenBinding"`
	Refusal              bool                      `json:"refusal"`
}

// p133AdmissionWitness is the same-round witness schema shared with
// Set-P133AdmissionState.ps1. It binds the admission proof bytes to every
// elevated leg outcome that must have succeeded before the proof can be
// installed as machine state.
type p133AdmissionWitness struct {
	SchemaVersion            int    `json:"schemaVersion"`
	Kind                     string `json:"kind"`
	ProofSha256              string `json:"proofSha256"`
	Elevated                 bool   `json:"elevated"`
	ManagedTokenBound        bool   `json:"managedTokenBound"`
	IdentityDomainObserved   bool   `json:"identityDomainObserved"`
	FourSlotDomainObserved   bool   `json:"fourSlotDomainObserved"`
	RefusalInjectionsRefused bool   `json:"refusalInjectionsRefused"`
	ApplyIdempotent          bool   `json:"applyIdempotent"`
	RevertZeroDifference     bool   `json:"revertZeroDifference"`
	ResidueZero              bool   `json:"residueZero"`
}

// p133ResidueRecord records the four residue classes of the admission leg.
type p133ResidueRecord struct {
	SchemaVersion              int      `json:"schemaVersion"`
	TakenAtUtc                 string   `json:"takenAtUtc"`
	RealTreeExists             bool     `json:"realTreeExists"`
	RunRootExists              bool     `json:"runRootExists"`
	ExplicitDenyAcesForSubject int      `json:"explicitDenyAcesForSubject"`
	AcePathsChecked            []string `json:"acePathsChecked"`
	AccountsCreated            int      `json:"accountsCreated"`
	AccountMutations           int      `json:"accountMutations"`
	DedicatedAccountDeleted    bool     `json:"dedicatedAccountDeleted"`
	TestAccountsPresent        int      `json:"testAccountsPresent"`
	DedicatedAccountPresent    bool     `json:"dedicatedAccountPresent"`
	TemporaryFilesDeclared     []string `json:"temporaryFilesDeclared"`
	TemporaryFilesActual       []string `json:"temporaryFilesActual"`
}

// p133RunPowerShell runs one S2 ACL script in a child Windows PowerShell and
// returns its exit code and combined output. It never calls t.Fatal so it can be
// used from a cleanup path.
func p133RunPowerShell(scriptDir, script string, args []string) (int, string, error) {
	command := append([]string{"-NoProfile", "-ExecutionPolicy", "Bypass", "-File", filepath.Join(scriptDir, script)}, args...)
	output, err := exec.Command("powershell.exe", command...).CombinedOutput()
	if err == nil {
		return 0, string(output), nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode(), string(output), nil
	}
	return -1, string(output), err
}

// p133WriteJSONFile writes UTF-8 without BOM + LF JSON.
func p133WriteJSONFile(t *testing.T, path string, value any) {
	t.Helper()
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatalf("encode the P133 JSON artifact %q: %v", path, err)
	}
	raw = append(raw, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create the P133 output directory for %q: %v", path, err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("write the P133 JSON artifact %q: %v", path, err)
	}
}

// p133BytesSHA256Hex returns the lowercase hexadecimal SHA-256 of raw bytes,
// matching the witness binding checked by Set-P133AdmissionState.ps1.
func p133BytesSHA256Hex(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// p133FileSHA256Hex returns the lowercase hexadecimal SHA-256 of one file's
// bytes, matching the witness binding checked by Set-P133AdmissionState.ps1.
func p133FileSHA256Hex(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the P133 proof file %q for hashing: %v", path, err)
	}
	return p133BytesSHA256Hex(raw)
}

// p133NewRunOwnershipToken returns a fresh per-run token for the real-tree owner
// marker so one run never deletes a tree created by another.
func p133NewRunOwnershipToken(t *testing.T) string {
	t.Helper()
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		t.Fatalf("generate the P133 run ownership token: %v", err)
	}
	return hex.EncodeToString(random[:])
}

// p133AdmissionWitnessForDigest builds the witness record for one admission
// proof digest with every elevated leg outcome marked true. The digest comes
// straight from the caller - the producer hashes the exact bytes it writes - so
// a proof that changes on disk after capture can never be matched.
func p133AdmissionWitnessForDigest(digest string) p133AdmissionWitness {
	return p133AdmissionWitness{
		SchemaVersion:            1,
		Kind:                     "admission-proof-witness",
		ProofSha256:              digest,
		Elevated:                 true,
		ManagedTokenBound:        true,
		IdentityDomainObserved:   true,
		FourSlotDomainObserved:   true,
		RefusalInjectionsRefused: true,
		ApplyIdempotent:          true,
		RevertZeroDifference:     true,
		ResidueZero:              true,
	}
}

// p133WriteAdmissionWitnessDigest writes the matching witness for one proof
// digest without re-reading the proof file.
func p133WriteAdmissionWitnessDigest(t *testing.T, digest, witnessPath string) {
	t.Helper()
	p133WriteJSONFile(t, witnessPath, p133AdmissionWitnessForDigest(digest))
}

// p133AdmissionWitnessForProof builds the witness record for one admission
// proof file with every elevated leg outcome marked true. Contract tests use it
// when the proof file is the fixture under test.
func p133AdmissionWitnessForProof(t *testing.T, proofPath string) p133AdmissionWitness {
	t.Helper()
	return p133AdmissionWitnessForDigest(p133FileSHA256Hex(t, proofPath))
}

// p133WriteAdmissionWitness writes the matching witness for one proof file.
func p133WriteAdmissionWitness(t *testing.T, proofPath, witnessPath string) {
	t.Helper()
	p133WriteJSONFile(t, witnessPath, p133AdmissionWitnessForProof(t, proofPath))
}

// p133ProofRawJSON serializes one admission proof record without writing it so
// duplicate-key mutations can be applied to the exact fixture bytes.
func p133ProofRawJSON(t *testing.T, proof p133AdmissionProofRecord) []byte {
	t.Helper()
	raw, err := json.MarshalIndent(proof, "", "  ")
	if err != nil {
		t.Fatalf("encode the P133 proof fixture: %v", err)
	}
	return append(raw, '\n')
}

// p133WriteRawJSONFile writes UTF-8 without BOM + LF raw JSON bytes.
func p133WriteRawJSONFile(t *testing.T, path string, raw []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create the P133 JSON output directory for %q: %v", path, err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("write the P133 raw JSON fixture %q: %v", path, err)
	}
}

// p133WriteProofAndCaptureDigest writes one admission proof through the
// production byte path and returns the SHA-256 of the exact bytes written.
// The elevated leg captures its witness digest this way and the witness
// regression reuses the same helper, so a producer that hashes the file after
// writing (instead of the written bytes) or a broken capture path turns the
// regression red.
func p133WriteProofAndCaptureDigest(t *testing.T, proofPath string, proof p133AdmissionProofRecord) string {
	t.Helper()
	raw := p133ProofRawJSON(t, proof)
	p133WriteRawJSONFile(t, proofPath, raw)
	return p133BytesSHA256Hex(raw)
}

// p133LocalAccountSubjectMatching picks one existing local SAM user account
// that is not the current operator. An empty requiredName accepts any account;
// a non-empty requiredName restricts the search to that account
// (case-insensitive); a non-empty excludedName skips that account
// (case-insensitive). It never requires elevation and reports false when no
// suitable account is available.
func p133LocalAccountSubjectMatching(t *testing.T, requiredName, excludedName string) (string, string, bool) {
	t.Helper()
	script := strings.Join([]string{
		"$ErrorActionPreference = 'Stop'",
		"if (-not (Get-Command Get-LocalUser -ErrorAction SilentlyContinue)) { Write-Output ''; exit 0 }",
		"$operatorSid = [System.Security.Principal.WindowsIdentity]::GetCurrent().User.Value",
		"$wanted = [string]$env:P133_SUBJECT_NAME",
		"$excluded = [string]$env:P133_EXCLUDE_SUBJECT",
		"foreach ($user in @(Get-LocalUser -ErrorAction Stop)) {",
		"    if ($null -eq $user -or $null -eq $user.SID) { continue }",
		"    if (-not ($user.SID -is [System.Security.Principal.SecurityIdentifier])) { continue }",
		"    $sid = [string]$user.SID.Value",
		"    if ([string]::Equals($sid, $operatorSid, [System.StringComparison]::OrdinalIgnoreCase)) { continue }",
		"    if ($sid -eq 'S-1-1-0' -or $sid -eq 'S-1-5-18' -or $sid -eq 'S-1-5-32-544') { continue }",
		"    if ($sid -notmatch '^S-1-5-21-[0-9]+-[0-9]+-[0-9]+-[0-9]+\\z') { continue }",
		"    $name = [string]$user.Name",
		"    if ([string]::IsNullOrWhiteSpace($name)) { continue }",
		"    if (-not [string]::IsNullOrWhiteSpace($wanted) -and -not [string]::Equals($name, $wanted, [System.StringComparison]::OrdinalIgnoreCase)) { continue }",
		"    if (-not [string]::IsNullOrWhiteSpace($excluded) -and [string]::Equals($name, $excluded, [System.StringComparison]::OrdinalIgnoreCase)) { continue }",
		"    try { $resolved = (New-Object System.Security.Principal.NTAccount($name)).Translate([System.Security.Principal.SecurityIdentifier]) } catch { continue }",
		"    if (-not [string]::Equals([string]$resolved.Value, $sid, [System.StringComparison]::OrdinalIgnoreCase)) { continue }",
		"    Write-Output ([pscustomobject]@{ account = $name; sid = $sid } | ConvertTo-Json -Compress)",
		"    exit 0",
		"}",
		"Write-Output ''",
	}, "\n")
	command := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script)
	command.Env = append(os.Environ(),
		"P133_SUBJECT_NAME="+requiredName,
		"P133_EXCLUDE_SUBJECT="+excludedName,
	)
	output, err := command.CombinedOutput()
	if err != nil {
		return "", "", false
	}
	line := ""
	for _, candidate := range strings.Split(strings.ReplaceAll(string(output), "\r\n", "\n"), "\n") {
		if trimmed := strings.TrimSpace(candidate); trimmed != "" {
			line = trimmed
		}
	}
	if line == "" {
		return "", "", false
	}
	var parsed struct {
		Account string `json:"account"`
		SID     string `json:"sid"`
	}
	if json.Unmarshal([]byte(line), &parsed) != nil || parsed.Account == "" || parsed.SID == "" {
		return "", "", false
	}
	return parsed.Account, parsed.SID, true
}

// p133ContractLocalAccountSubject picks one existing local SAM user account that
// is not the current operator for non-elevated contract tests that need an
// otherwise valid admission proof. It never requires elevation and reports false
// when no suitable account is available.
func p133ContractLocalAccountSubject(t *testing.T) (string, string, bool) {
	t.Helper()
	return p133LocalAccountSubjectMatching(t, "", "")
}

// p133LocalAccountSubjectByName resolves the named local SAM user account when
// it is not the current operator and passes the same local-user checks the
// setter applies to admission proof subjects.
func p133LocalAccountSubjectByName(t *testing.T, accountName string) (string, string, bool) {
	t.Helper()
	if strings.TrimSpace(accountName) == "" || strings.ContainsAny(accountName, `\@`) {
		return "", "", false
	}
	return p133LocalAccountSubjectMatching(t, accountName, "")
}

// p133ProcCredEnumerateW enumerates the current user's Windows Credential
// Manager entries for the P146 binding probe. The probe only enumerates
// (CredEnumerateW); unlike CredRead it never touches a CredentialBlob.
var p133ProcCredEnumerateW = advapi32.NewProc("CredEnumerateW")

// p133CredentialUTF16PtrToString decodes one NUL-terminated UTF-16 string owned
// by a CredEnumerateW result. The pointer is only read, never mutated or freed
// here; CredFree releases the whole enumeration buffer afterwards.
func p133CredentialUTF16PtrToString(pointer *uint16) string {
	if pointer == nil {
		return ""
	}
	units := make([]uint16, 0, 64)
	for index := uintptr(0); index < 32768; index++ {
		value := *(*uint16)(unsafe.Add(unsafe.Pointer(pointer), index*2))
		if value == 0 {
			break
		}
		units = append(units, value)
	}
	return syscall.UTF16ToString(units)
}

// p133AgentRunnerCredentialUser enumerates the Windows Credential Manager
// entries with CredEnumerateW (never CredRead, never CredentialBlob) and returns
// the UserName of the generic entry whose target matches
// proofrail/agent-runner after an optional "LegacyGeneric:target=" prefix is
// removed (OrdinalIgnoreCase). It reports false when no such entry exists or
// the enumeration fails, matching the setter gate's fail-closed posture. The
// UserName is used only for local-account resolution and is never logged.
func p133AgentRunnerCredentialUser(t *testing.T) (string, bool) {
	t.Helper()
	var count uint32
	var credentials **windowsCredential
	result, _, _ := p133ProcCredEnumerateW.Call(
		0,
		0,
		uintptr(unsafe.Pointer(&count)),
		uintptr(unsafe.Pointer(&credentials)),
	)
	if result == 0 || credentials == nil || count == 0 {
		return "", false
	}
	defer procCredFree.Call(uintptr(unsafe.Pointer(credentials)))
	const legacyGenericTargetPrefix = "LegacyGeneric:target="
	for _, entry := range unsafe.Slice(credentials, int(count)) {
		if entry == nil {
			continue
		}
		if entry.Type != windowsCredentialTypeGeneric || entry.TargetName == nil {
			continue
		}
		target := p133CredentialUTF16PtrToString(entry.TargetName)
		if len(target) >= len(legacyGenericTargetPrefix) && strings.EqualFold(target[:len(legacyGenericTargetPrefix)], legacyGenericTargetPrefix) {
			target = target[len(legacyGenericTargetPrefix):]
		}
		if !strings.EqualFold(target, "proofrail/agent-runner") {
			continue
		}
		if entry.UserName == nil {
			return "", true
		}
		return p133CredentialUTF16PtrToString(entry.UserName), true
	}
	return "", false
}

// p133CredentialBoundLocalAccountSubject returns the local SAM user account the
// production credential entry (proofrail/agent-runner) is bound to, when that
// account is a usable non-operator local user. It reports false when the
// credential is absent, names no local non-operator account, or enumeration
// fails.
func p133CredentialBoundLocalAccountSubject(t *testing.T) (string, string, bool) {
	t.Helper()
	userName, present := p133AgentRunnerCredentialUser(t)
	if !present || strings.TrimSpace(userName) == "" {
		return "", "", false
	}
	return p133LocalAccountSubjectByName(t, userName)
}

// p133TryDecodeScriptOutput decodes the last JSON object line a P133 script
// prints without echoing the raw output on failure. Refusal diagnostics use it
// so an unexpected success response can never dump subject fields.
func p133TryDecodeScriptOutput(output string) (map[string]any, bool) {
	lines := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n")
	for index := len(lines) - 1; index >= 0; index-- {
		line := strings.TrimSpace(lines[index])
		if line == "" {
			continue
		}
		var decoded map[string]any
		if err := json.Unmarshal([]byte(line), &decoded); err == nil {
			return decoded, true
		}
	}
	return nil, false
}

// p133RequireSetRefusal asserts a -Set call exited 1 with the exact refusal
// sentence and did not create the state file. It carries the N-1 (elevation)
// and N-2 (credential binding) forgery-protection assertions. Failure
// diagnostics never dump the raw output or result map because a success
// response would carry the credential-bound subject account and SID.
func p133RequireSetRefusal(t *testing.T, code int, output, wantReason, statePath string) {
	t.Helper()
	if code != 1 {
		t.Fatalf("-Set must exit 1 with the expected refusal sentence, got exit code %d", code)
	}
	result, decoded := p133TryDecodeScriptOutput(output)
	if !decoded {
		t.Fatal("-Set refusal must print a JSON object result with the expected refusal sentence; no JSON object was decoded")
	}
	if reason, _ := result["error"].(string); reason != wantReason {
		t.Fatalf("-Set refusal must carry the exact expected refusal sentence (matched=%t, length=%d)", reason == wantReason, len(reason))
	}
	if okValue, isBool := result["ok"].(bool); !isBool || okValue {
		t.Fatalf("-Set refusal must report ok=false (ok=%t, isBool=%t)", okValue, isBool)
	}
	if _, statErr := os.Stat(statePath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a refused -Set must not create the state file (exists=%t, notExist=%t)", statErr == nil, errors.Is(statErr, os.ErrNotExist))
	}
}

// p133RequireSetRefusalPreservesState asserts a -Set call exited 1 with the
// exact refusal sentence and left an existing sentinel state file byte-for-byte
// unchanged. Failure diagnostics never dump the raw output or result map.
func p133RequireSetRefusalPreservesState(t *testing.T, code int, output, wantReason, statePath, sentinel string) {
	t.Helper()
	if code != 1 {
		t.Fatalf("-Set must exit 1 with the expected refusal sentence, got exit code %d", code)
	}
	result, decoded := p133TryDecodeScriptOutput(output)
	if !decoded {
		t.Fatal("-Set refusal must print a JSON object result with the expected refusal sentence; no JSON object was decoded")
	}
	if reason, _ := result["error"].(string); reason != wantReason {
		t.Fatalf("-Set refusal must carry the exact expected refusal sentence (matched=%t, length=%d)", reason == wantReason, len(reason))
	}
	if okValue, isBool := result["ok"].(bool); !isBool || okValue {
		t.Fatalf("-Set refusal must report ok=false (ok=%t, isBool=%t)", okValue, isBool)
	}
	after, readErr := os.ReadFile(statePath)
	if readErr != nil {
		t.Fatal("the sentinel state file must remain readable after the refused write")
	}
	if string(after) != sentinel {
		t.Fatal("a refused -Set must not rewrite an existing state file")
	}
}

// p133CopyFile copies one evidence file.
func p133CopyFile(t *testing.T, source, destination string) {
	t.Helper()
	raw, err := os.ReadFile(source)
	if err != nil {
		t.Fatalf("read the P133 evidence file %q: %v", source, err)
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		t.Fatalf("create the P133 evidence directory: %v", err)
	}
	if err := os.WriteFile(destination, raw, 0o600); err != nil {
		t.Fatalf("write the P133 evidence copy %q: %v", destination, err)
	}
}

// p133CredentialPresent probes whether the production dedicated credential
// (proofrail/agent-runner) exists without revealing its bytes. The blob is
// zeroed before CredFree (G-3 discipline) because it holds the logon secret.
func p133CredentialPresent(t *testing.T) (bool, error) {
	t.Helper()
	targetName, err := syscall.UTF16PtrFromString("proofrail/agent-runner")
	if err != nil {
		return false, err
	}
	var credential *windowsCredential
	result, _, callErr := procCredReadW.Call(
		uintptr(unsafe.Pointer(targetName)),
		windowsCredentialTypeGeneric,
		0,
		uintptr(unsafe.Pointer(&credential)),
	)
	if result == 0 {
		if errors.Is(callErr, windowsErrorNotFound) {
			return false, nil
		}
		t.Fatalf("probe the production dedicated credential (proofrail/agent-runner): %v", callErr)
		return false, nil
	}
	if credential != nil {
		if credential.CredentialBlob != nil && credential.CredentialBlobSize > 0 {
			clear(unsafe.Slice(credential.CredentialBlob, int(credential.CredentialBlobSize)))
		}
		procCredFree.Call(uintptr(unsafe.Pointer(credential)))
	}
	return true, nil
}

// p133RunPowerShellCommand runs one inline Windows PowerShell script and returns
// its exit code and combined output.
func p133RunPowerShellCommand(script string, env []string) (int, string, error) {
	command := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script)
	command.Env = append(os.Environ(), env...)
	output, err := command.CombinedOutput()
	if err == nil {
		return 0, string(output), nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode(), string(output), nil
	}
	return -1, string(output), err
}

// p133LongPathName resolves the long spelling of an existing Windows path with
// GetLongPathNameW (two-call contract). The CI Windows runner exposes its temp
// directory through an 8.3 short alias (RUNNER~1) while the PowerShell script
// reports the long spelling (runneradmin); status path assertions normalize
// both spellings with the same API before comparing them.
func p133LongPathName(t *testing.T, path string) string {
	t.Helper()
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("GetLongPathNameW")
	pointer, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatalf("encode the P133 path %q: %v", path, err)
	}
	buffer := make([]uint16, len(path)+1)
	written, _, callErr := proc.Call(
		uintptr(unsafe.Pointer(pointer)),
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(len(buffer)),
	)
	if written == 0 {
		t.Fatalf("resolve the P133 long path for %q: %v", path, callErr)
	}
	if int(written) >= len(buffer) {
		buffer = make([]uint16, int(written)+1)
		written, _, callErr = proc.Call(
			uintptr(unsafe.Pointer(pointer)),
			uintptr(unsafe.Pointer(&buffer[0])),
			uintptr(len(buffer)),
		)
		if written == 0 || int(written) >= len(buffer) {
			t.Fatalf("resolve the P133 long path for %q: %v", path, callErr)
		}
	}
	return syscall.UTF16ToString(buffer[:int(written)])
}

// p133EqualLongPath compares two Windows paths after normalizing both sides to
// the long spelling with GetLongPathNameW and cleaning separators; the
// case-insensitive comparison matches the existing status assertion.
func p133EqualLongPath(t *testing.T, left, right string) bool {
	t.Helper()
	if strings.TrimSpace(left) == "" || strings.TrimSpace(right) == "" {
		return false
	}
	return strings.EqualFold(
		filepath.Clean(p133LongPathName(t, left)),
		filepath.Clean(p133LongPathName(t, right)),
	)
}

// p133RunAdmissionStateStatus runs Set-P133AdmissionState.ps1 -Status with a
// UTF-8 stdout encoding so a non-ASCII state path survives the PowerShell 5.1
// console code page conversion. An empty statePath uses the script's default.
func p133RunAdmissionStateStatus(scriptDir, statePath string) (int, string, error) {
	script := strings.Join([]string{
		"$ErrorActionPreference = 'Stop'",
		"try { [Console]::OutputEncoding = [System.Text.Encoding]::UTF8 } catch { }",
		"& $env:P133_STATUS_SCRIPT -Status -StatePath $env:P133_STATUS_STATE",
	}, "\n")
	env := []string{
		"P133_STATUS_SCRIPT=" + filepath.Join(scriptDir, "Set-P133AdmissionState.ps1"),
		"P133_STATUS_STATE=" + statePath,
	}
	if strings.TrimSpace(statePath) == "" {
		script = strings.Join([]string{
			"$ErrorActionPreference = 'Stop'",
			"try { [Console]::OutputEncoding = [System.Text.Encoding]::UTF8 } catch { }",
			"& $env:P133_STATUS_SCRIPT -Status",
		}, "\n")
	}
	return p133RunPowerShellCommand(script, env)
}

// p133SlotProbeEnv validates the fixed four-slot vector shape and returns the
// environment entries shared by the read-only ACL probe scripts.
func p133SlotProbeEnv(t *testing.T, scriptDir string, slots []p133AdmissionProofSlot) []string {
	t.Helper()
	if len(slots) != 4 {
		t.Fatalf("the P133 slot probe requires exactly four slots, got %d", len(slots))
	}
	wantRoles := []string{"parent directory", "policy directory", "artifact", "anchor"}
	paths := make([]string, 4)
	for index, role := range wantRoles {
		if slots[index].Role != role {
			t.Fatalf("the P133 slot %d must be %q, got %q", index, role, slots[index].Role)
		}
		if strings.TrimSpace(slots[index].Path) == "" {
			t.Fatalf("the P133 slot %q carries an empty path", role)
		}
		paths[index] = slots[index].Path
	}
	return []string{
		"P133_ACL_LIB=" + filepath.Join(scriptDir, "p116-acl-lib.ps1"),
		"P133_SLOT_PARENT=" + paths[0],
		"P133_SLOT_POLICY=" + paths[1],
		"P133_SLOT_ARTIFACT=" + paths[2],
		"P133_SLOT_ANCHOR=" + paths[3],
	}
}

// p133AssertSlotDenyMatrix asserts the exact expected explicit deny set on all
// four provisioned slots with a read-only PowerShell lib call.
func p133AssertSlotDenyMatrix(t *testing.T, scriptDir, sid string, slots []p133AdmissionProofSlot) {
	t.Helper()
	env := append(p133SlotProbeEnv(t, scriptDir, slots), "P133_SLOT_SID="+sid)
	script := strings.Join([]string{
		"$ErrorActionPreference = 'Stop'",
		". $env:P133_ACL_LIB",
		"$sid = New-Object System.Security.Principal.SecurityIdentifier($env:P133_SLOT_SID)",
		"$checks = @(",
		"    @{ label = 'parent directory'; path = $env:P133_SLOT_PARENT; isDirectory = $true; inherited = $false },",
		"    @{ label = 'policy directory'; path = $env:P133_SLOT_POLICY; isDirectory = $true; inherited = $true },",
		"    @{ label = 'artifact'; path = $env:P133_SLOT_ARTIFACT; isDirectory = $false; inherited = $false },",
		"    @{ label = 'anchor'; path = $env:P133_SLOT_ANCHOR; isDirectory = $false; inherited = $false }",
		")",
		"$failed = @()",
		"foreach ($check in $checks) {",
		"    $ok = Test-P116OnlyExpectedDeny -Path $check.path -Sid $sid -IsDirectory $check.isDirectory -Inherited $check.inherited",
		"    if (-not $ok) { $failed = $failed + $check.label }",
		"}",
		"if ($failed.Count -gt 0) {",
		"    Write-Output ('P133_SLOT_DENY_MATRIX_FAILED=' + ($failed -join ','))",
		"    exit 1",
		"}",
		"Write-Output 'P133_SLOT_DENY_MATRIX_OK'",
	}, "\n")
	code, output, runErr := p133RunPowerShellCommand(script, env)
	if runErr != nil {
		t.Fatalf("run the P133 slot deny matrix: %v (%s)", runErr, strings.TrimSpace(output))
	}
	if code != 0 || !strings.Contains(output, "P133_SLOT_DENY_MATRIX_OK") {
		t.Fatalf("the P133 slot deny matrix failed (exit %d): %s", code, strings.TrimSpace(output))
	}
}

// p133SlotExplicitDaclSnapshot renders the explicit DACL of all four slots in
// fixed slot order so a second apply can be compared byte for byte.
func p133SlotExplicitDaclSnapshot(t *testing.T, scriptDir string, slots []p133AdmissionProofSlot) string {
	t.Helper()
	env := p133SlotProbeEnv(t, scriptDir, slots)
	script := strings.Join([]string{
		"$ErrorActionPreference = 'Stop'",
		". $env:P133_ACL_LIB",
		"$slots = @(",
		"    @{ label = 'parent directory'; path = $env:P133_SLOT_PARENT; isDirectory = $true },",
		"    @{ label = 'policy directory'; path = $env:P133_SLOT_POLICY; isDirectory = $true },",
		"    @{ label = 'artifact'; path = $env:P133_SLOT_ARTIFACT; isDirectory = $false },",
		"    @{ label = 'anchor'; path = $env:P133_SLOT_ANCHOR; isDirectory = $false }",
		")",
		"foreach ($slot in $slots) {",
		"    $sddl = Get-P116ExplicitDaclSddl -Path $slot.path -IsDirectory $slot.isDirectory",
		"    Write-Output ($slot.label + '|' + $slot.path + '|' + $sddl)",
		"}",
	}, "\n")
	code, output, runErr := p133RunPowerShellCommand(script, env)
	if runErr != nil || code != 0 {
		t.Fatalf("read the P133 slot explicit DACL snapshot (exit %d err=%v): %s", code, runErr, strings.TrimSpace(output))
	}
	snapshot := strings.TrimSpace(strings.ReplaceAll(output, "\r\n", "\n"))
	if snapshot == "" {
		t.Fatal("the P133 slot explicit DACL snapshot is empty")
	}
	return snapshot
}

// p133ListFiles lists every regular file under root as slash-separated relative
// paths in stable sorted order.
func p133ListFiles(t *testing.T, root string) []string {
	t.Helper()
	files := make([]string, 0)
	err := filepath.Walk(root, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(relative))
		return nil
	})
	if err != nil {
		t.Fatalf("list the P133 output directory %q: %v", root, err)
	}
	sort.Strings(files)
	return files
}

// p133CountExplicitDenyAces mechanically counts the explicit deny ACEs for one
// subject SID across the given paths with a read-only PowerShell Get-Acl query.
func p133CountExplicitDenyAces(t *testing.T, scriptDir, sid string, paths []string) int {
	t.Helper()
	script := strings.Join([]string{
		"$ErrorActionPreference = 'Stop'",
		". $env:P133_ACL_LIB",
		"$sid = $env:P133_RESIDUE_SID",
		"$total = 0",
		"foreach ($path in ($env:P133_RESIDUE_PATHS -split '\\|')) {",
		"    $acl = Get-Acl -LiteralPath $path",
		"    foreach ($rule in $acl.GetAccessRules($true, $false, [System.Security.Principal.SecurityIdentifier])) {",
		"        if ($rule.AccessControlType -eq [System.Security.AccessControl.AccessControlType]::Deny -and $rule.IdentityReference.Value -eq $sid) {",
		"            $total = $total + 1",
		"        }",
		"    }",
		"}",
		"Write-Output $total",
	}, "\n")
	command := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script)
	command.Env = append(os.Environ(),
		"P133_ACL_LIB="+filepath.Join(scriptDir, "p116-acl-lib.ps1"),
		"P133_RESIDUE_SID="+sid,
		"P133_RESIDUE_PATHS="+strings.Join(paths, "|"),
	)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("the mechanical ACL residue check failed: %v (%s)", err, strings.TrimSpace(string(output)))
	}
	lines := strings.Split(strings.ReplaceAll(string(output), "\r\n", "\n"), "\n")
	value := ""
	for index := len(lines) - 1; index >= 0; index-- {
		if strings.TrimSpace(lines[index]) != "" {
			value = strings.TrimSpace(lines[index])
			break
		}
	}
	count, convertErr := strconv.Atoi(value)
	if convertErr != nil {
		t.Fatalf("the mechanical ACL residue check returned %q: %v", strings.TrimSpace(string(output)), convertErr)
	}
	return count
}

// p133ReadLocalAccountResidue mechanically reads the local SAM account list with
// a read-only PowerShell Get-LocalUser query: it counts every pfrail_t_* test
// account and checks whether the real dedicated account still exists. An
// unavailable cmdlet or any other failure is a hard test failure (fail-closed),
// never a skip and never a fabricated zero.
func p133ReadLocalAccountResidue(t *testing.T, dedicatedAccount string) (int, bool) {
	t.Helper()
	script := strings.Join([]string{
		"$ErrorActionPreference = 'Stop'",
		"if (-not (Get-Command Get-LocalUser -ErrorAction SilentlyContinue)) { throw 'Get-LocalUser is unavailable' }",
		"$names = @(Get-LocalUser -ErrorAction Stop | ForEach-Object { [string]$_.Name })",
		"$testCount = @($names | Where-Object { $_ -like 'pfrail_t_*' }).Count",
		"$wanted = [string]$env:P133_DEDICATED_ACCOUNT",
		"$slash = $wanted.LastIndexOf('\\')",
		"if ($slash -ge 0) { $wanted = $wanted.Substring($slash + 1) }",
		"$dedicated = @($names | Where-Object { $_ -ieq $wanted }).Count",
		"Write-Output ([pscustomobject]@{ testAccounts = [int]$testCount; dedicatedPresent = ($dedicated -gt 0) } | ConvertTo-Json -Compress)",
	}, "\n")
	command := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script)
	command.Env = append(os.Environ(), "P133_DEDICATED_ACCOUNT="+dedicatedAccount)
	output, err := command.CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(strings.ReplaceAll(string(output), "\r\n", " "))
		if len(detail) > 200 {
			detail = detail[:200]
		}
		t.Fatalf("the mechanical account residue check failed: %v (%s)", err, detail)
	}
	line := ""
	for _, candidate := range strings.Split(strings.ReplaceAll(string(output), "\r\n", "\n"), "\n") {
		if trimmed := strings.TrimSpace(candidate); trimmed != "" {
			line = trimmed
		}
	}
	var parsed struct {
		TestAccounts     int  `json:"testAccounts"`
		DedicatedPresent bool `json:"dedicatedPresent"`
	}
	if line == "" || json.Unmarshal([]byte(line), &parsed) != nil {
		t.Fatalf("the mechanical account residue check returned no account summary: %q", line)
	}
	return parsed.TestAccounts, parsed.DedicatedPresent
}

// p133DecodeScriptOutput decodes the single-line JSON object a P133 script
// prints on stdout.
func p133DecodeScriptOutput(t *testing.T, output string) map[string]any {
	t.Helper()
	lines := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n")
	for index := len(lines) - 1; index >= 0; index-- {
		line := strings.TrimSpace(lines[index])
		if line == "" {
			continue
		}
		var decoded map[string]any
		if err := json.Unmarshal([]byte(line), &decoded); err == nil {
			return decoded
		}
	}
	t.Fatalf("the P133 script output carries no JSON object: %q", strings.TrimSpace(output))
	return nil
}

// p133RequireRefusalProofError asserts a -Set refusal carries the exact
// refusal-proof diagnostic (Sol r2 #7): the decoded error field must equal the
// dedicated sentence whole (case-sensitive), so an error that embeds any extra
// content is refused as well.
func p133RequireRefusalProofError(t *testing.T, output string) {
	t.Helper()
	const want = "a refusal proof is refusal evidence only; it can never be installed as admission state"
	result := p133DecodeScriptOutput(t, output)
	if reason, _ := result["error"].(string); reason != want {
		t.Fatalf("the refusal-proof rejection must carry the exact refusal-proof diagnostic %q, got %v", want, result)
	}
}

// TestP133AdmissionWitnessForDigestWindows pins the producer-side witness helper:
// ProofSha256 is taken directly from the supplied digest parameter (never from a
// proof file read) while all eight elevated leg outcomes stay true.
func TestP133AdmissionWitnessForDigestWindows(t *testing.T) {
	const digest = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	witness := p133AdmissionWitnessForDigest(digest)
	if witness.ProofSha256 != digest {
		t.Fatalf("the witness digest must come from the parameter, got %q want %q", witness.ProofSha256, digest)
	}
	if witness.SchemaVersion != p133AdmissionSchemaVer || witness.Kind != "admission-proof-witness" {
		t.Fatalf("unexpected witness header: %+v", witness)
	}
	for name, value := range map[string]bool{
		"elevated":                 witness.Elevated,
		"managedTokenBound":        witness.ManagedTokenBound,
		"identityDomainObserved":   witness.IdentityDomainObserved,
		"fourSlotDomainObserved":   witness.FourSlotDomainObserved,
		"refusalInjectionsRefused": witness.RefusalInjectionsRefused,
		"applyIdempotent":          witness.ApplyIdempotent,
		"revertZeroDifference":     witness.RevertZeroDifference,
		"residueZero":              witness.ResidueZero,
	} {
		if !value {
			t.Fatalf("the witness leg %q must be true", name)
		}
	}
}

// TestP133AdmissionStateScriptContractWindows pins the file-operations-only
// contract of Set-P133AdmissionState.ps1 without elevation: the missing-state
// -Status and -Clear exit codes, invalid argument refusals, the -Clear inverse,
// the refusal-proof rejection and the lowercase-z takenAtUtc time refusal (no
// create and no rewrite). It always passes -StatePath to a temp path so the
// formal %LOCALAPPDATA% admission state is never touched, and it never claims
// ACL provisioning or admission proof.
func TestP133AdmissionStateScriptContractWindows(t *testing.T) {
	scriptDir := p116ScriptDir(t)
	setScript := filepath.Join(scriptDir, "Set-P133AdmissionState.ps1")
	if _, statErr := os.Stat(setScript); statErr != nil {
		t.Fatalf("the P133 admission state script is missing: %v", statErr)
	}
	statePath := filepath.Join(t.TempDir(), "contract-state.json")

	// P146 R-1: the write door is elevation-gated (TokenElevation) and bound
	// to the production credential (proofrail/agent-runner). The four -Set
	// success subcases below are conditionalized on the measured facts: when
	// the gate cannot pass they become exact refusal assertions (N-1 when not
	// elevated, N-2 when elevated without a matching credential), and the
	// success assertions run only in the elevated + bound-credential branch
	// (N-3 / N-4).
	elevated := identityTestHasElevatedAdmin(t)
	boundAccount, boundSID, boundOK := p133CredentialBoundLocalAccountSubject(t)
	installAllowed := elevated && boundOK
	wantRefusal := p133CredentialBindingRefusal
	if !elevated {
		wantRefusal = p133ElevationRefusal
	}
	t.Logf("P146 admission write gate: elevated=%t credentialBound=%t installAllowed=%t", elevated, boundOK, installAllowed)

	// Missing state: -Status exits 1 with exists=false.
	code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Status", "-StatePath", statePath})
	if runErr != nil {
		t.Fatalf("run -Status on a missing state: %v", runErr)
	}
	if code != 1 {
		t.Fatalf("missing-state -Status must exit 1, got %d: %s", code, strings.TrimSpace(output))
	}
	status := p133DecodeScriptOutput(t, output)
	if status["exists"] != false {
		t.Fatalf("missing-state -Status must report exists=false, got %v", status)
	}

	// Missing state: -Clear is an idempotent success with cleared=false.
	code, output, runErr = p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Clear", "-StatePath", statePath})
	if runErr != nil {
		t.Fatalf("run -Clear on a missing state: %v", runErr)
	}
	if code != 0 {
		t.Fatalf("missing-state -Clear must exit 0, got %d: %s", code, strings.TrimSpace(output))
	}
	cleared := p133DecodeScriptOutput(t, output)
	if cleared["cleared"] != false {
		t.Fatalf("missing-state -Clear must report cleared=false, got %v", cleared)
	}

	// Existing (deliberately invalid) state: -Status reports exists=true and
	// valid=false and exits 1; -Clear removes it and reports cleared=true.
	if err := os.WriteFile(statePath, []byte("not-a-proof\n"), 0o600); err != nil {
		t.Fatalf("write the invalid state fixture: %v", err)
	}
	code, output, runErr = p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Status", "-StatePath", statePath})
	if runErr != nil {
		t.Fatalf("run -Status on an invalid state: %v", runErr)
	}
	if code != 1 {
		t.Fatalf("invalid-state -Status must exit 1, got %d: %s", code, strings.TrimSpace(output))
	}
	status = p133DecodeScriptOutput(t, output)
	if status["exists"] != true || status["valid"] != false {
		t.Fatalf("invalid-state -Status must report exists=true valid=false, got %v", status)
	}
	code, output, runErr = p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Clear", "-StatePath", statePath})
	if runErr != nil {
		t.Fatalf("run -Clear on an existing state: %v", runErr)
	}
	if code != 0 {
		t.Fatalf("existing-state -Clear must exit 0, got %d: %s", code, strings.TrimSpace(output))
	}
	cleared = p133DecodeScriptOutput(t, output)
	if cleared["cleared"] != true {
		t.Fatalf("existing-state -Clear must report cleared=true, got %v", cleared)
	}
	if _, statErr := os.Stat(statePath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("existing-state -Clear must remove the file, stat error = %v", statErr)
	}

	// Invalid argument combinations and a missing -ProofPath exit 1.
	for _, args := range [][]string{
		{},
		{"-Set", "-Clear", "-StatePath", statePath},
		{"-Status", "-ProofPath", statePath, "-StatePath", statePath},
		{"-Status", "-WitnessPath", statePath, "-StatePath", statePath},
		{"-Clear", "-WitnessPath", statePath, "-StatePath", statePath},
		{"-Set", "-StatePath", statePath},
	} {
		code, output, runErr = p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", args)
		if runErr != nil {
			t.Fatalf("run with invalid arguments %v: %v (%s)", args, runErr, strings.TrimSpace(output))
		}
		if code == 0 {
			t.Fatalf("invalid arguments %v must exit non-zero: %s", args, strings.TrimSpace(output))
		}
	}

	// A refusal proof is refused before any state is produced.
	refusalProof := p133AdmissionProofRecord{
		SchemaVersion:        p133AdmissionSchemaVer,
		TakenAtUtc:           time.Now().UTC().Format(time.RFC3339),
		SubjectAccount:       "pfrail_absent_subject",
		SubjectSid:           "S-1-5-21-1111111111-2222222222-3333333333-2002",
		Kind:                 "dedicated",
		RunRoot:              `D:\p133\run-root`,
		IdentityDomainDigest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		FourSlotDomainDigest: "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		SlotResults: []p133AdmissionProofSlot{
			{Role: "parent directory", Path: `D:\p133\run-root`, Kind: "dir", RightsProbed: 7, Granted: 0},
			{Role: "policy directory", Path: `D:\p133\run-root\agent-runner-policy`, Kind: "dir", RightsProbed: 7, Granted: 0},
			{Role: "artifact", Path: `D:\p133\run-root\agent-runner-policy\t.s.1.policy.json`, Kind: "file", RightsProbed: 7, Granted: 0},
			{Role: "anchor", Path: `D:\p133\run-root\agent-runner-policy\t.s.1.anchor.json`, Kind: "file", RightsProbed: 7, Granted: 0},
		},
		TokenBinding: p133AdmissionProofBinding{Source: "proofrail/agent-runner", AccountMatchesSpec: true, Elevated: true},
		Refusal:      true,
	}
	refusalPath := filepath.Join(t.TempDir(), "refusal-proof.json")
	p133WriteJSONFile(t, refusalPath, refusalProof)
	refusalWitnessPath := filepath.Join(t.TempDir(), "refusal-witness.json")
	p133WriteAdmissionWitness(t, refusalPath, refusalWitnessPath)
	code, output, runErr = p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", refusalPath, "-WitnessPath", refusalWitnessPath, "-StatePath", statePath})
	if runErr != nil {
		t.Fatalf("run -Set with a refusal proof: %v (%s)", runErr, strings.TrimSpace(output))
	}
	if code == 0 {
		t.Fatalf("a refusal proof must be refused by -Set, exit 0: %s", strings.TrimSpace(output))
	}
	p133RequireRefusalProofError(t, output)
	if _, statErr := os.Stat(statePath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a refused -Set must not create the state file, stat error = %v", statErr)
	}

	// A proof whose takenAtUtc ends in a lowercase "z" is refused by the time
	// field validation, which the script runs before any subject resolution. It
	// must neither create a state file nor rewrite an existing one. The proof
	// file written below carries a trailing LF.
	lowerZProof := refusalProof
	lowerZProof.TakenAtUtc = "2026-12-20T10:00:00z"
	lowerZProof.Refusal = false
	lowerZPath := filepath.Join(t.TempDir(), "lower-z-proof.json")
	p133WriteJSONFile(t, lowerZPath, lowerZProof)
	lowerZWitnessPath := filepath.Join(t.TempDir(), "lower-z-witness.json")
	p133WriteAdmissionWitness(t, lowerZPath, lowerZWitnessPath)
	code, output, runErr = p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", lowerZPath, "-WitnessPath", lowerZWitnessPath, "-StatePath", statePath})
	if runErr != nil {
		t.Fatalf("run -Set with a lowercase-z proof: %v (%s)", runErr, strings.TrimSpace(output))
	}
	if code == 0 {
		t.Fatalf("a lowercase-z proof must be refused by -Set, exit 0: %s", strings.TrimSpace(output))
	}
	lowerZResult := p133DecodeScriptOutput(t, output)
	if reason, _ := lowerZResult["error"].(string); !strings.Contains(reason, "takenAtUtc") {
		t.Fatalf("the lowercase-z proof must be refused by the takenAtUtc validation, got %v", lowerZResult)
	}
	if _, statErr := os.Stat(statePath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a refused lowercase-z -Set must not create the state file, stat error = %v", statErr)
	}
	const sentinelStateContent = "sentinel-not-a-valid-state\n"
	if err := os.WriteFile(statePath, []byte(sentinelStateContent), 0o600); err != nil {
		t.Fatalf("write the sentinel state fixture: %v", err)
	}
	code, output, runErr = p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", lowerZPath, "-WitnessPath", lowerZWitnessPath, "-StatePath", statePath})
	if runErr != nil {
		t.Fatalf("run -Set with a lowercase-z proof over an existing state: %v (%s)", runErr, strings.TrimSpace(output))
	}
	if code == 0 {
		t.Fatalf("a lowercase-z proof over an existing state must be refused by -Set, exit 0: %s", strings.TrimSpace(output))
	}
	afterState, readErr := os.ReadFile(statePath)
	if readErr != nil {
		t.Fatalf("read the sentinel state after the refused write: %v", readErr)
	}
	if string(afterState) != sentinelStateContent {
		t.Fatal("a refused lowercase-z -Set must not rewrite an existing state file")
	}

	// P133 r1 ⑥ Medium: a proof whose subjectSid is not a local account SID is
	// refused by -Set and never creates a state file.
	nonLocalProof := refusalProof
	nonLocalProof.TakenAtUtc = time.Now().UTC().Format(time.RFC3339)
	nonLocalProof.Refusal = false
	nonLocalProof.SubjectSid = "S-1-5-21-1-2-3-1001"
	nonLocalPath := filepath.Join(t.TempDir(), "non-local-sid-proof.json")
	p133WriteJSONFile(t, nonLocalPath, nonLocalProof)
	nonLocalWitnessPath := filepath.Join(t.TempDir(), "non-local-sid-witness.json")
	p133WriteAdmissionWitness(t, nonLocalPath, nonLocalWitnessPath)
	nonLocalState := filepath.Join(t.TempDir(), "non-local-state.json")
	code, output, runErr = p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", nonLocalPath, "-WitnessPath", nonLocalWitnessPath, "-StatePath", nonLocalState})
	if runErr != nil {
		t.Fatalf("run -Set with a non-local SID proof: %v (%s)", runErr, strings.TrimSpace(output))
	}
	if code == 0 {
		t.Fatalf("a non-local SID proof must be refused by -Set, exit 0: %s", strings.TrimSpace(output))
	}
	nonLocalResult := p133DecodeScriptOutput(t, output)
	if reason, _ := nonLocalResult["error"].(string); !strings.Contains(reason, "SID") {
		t.Fatalf("the non-local SID proof refusal must name the subject SID, got %v", nonLocalResult)
	}
	if _, statErr := os.Stat(nonLocalState); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a refused non-local SID -Set must not create the state file, stat error = %v", statErr)
	}

	// P133 r1 blind review Major/Medium: -Set binds the proof bytes to a
	// same-round witness and refuses duplicate JSON keys at every object scope.
	t.Run("missing witness is refused", func(t *testing.T) {
		missingState := filepath.Join(t.TempDir(), "missing-witness-state.json")
		code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", refusalPath, "-StatePath", missingState})
		if runErr != nil {
			t.Fatalf("run -Set without a witness: %v (%s)", runErr, strings.TrimSpace(output))
		}
		if code == 0 {
			t.Fatalf("-Set without -WitnessPath must exit non-zero: %s", strings.TrimSpace(output))
		}
		result := p133DecodeScriptOutput(t, output)
		if reason, _ := result["error"].(string); !strings.Contains(reason, "WitnessPath") {
			t.Fatalf("the missing-witness refusal must name -WitnessPath, got %v", result)
		}
		if _, statErr := os.Stat(missingState); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("-Set without -WitnessPath must not create the state file, stat error = %v", statErr)
		}
	})

	t.Run("absent witness file is refused", func(t *testing.T) {
		absentState := filepath.Join(t.TempDir(), "absent-witness-state.json")
		absentWitness := filepath.Join(t.TempDir(), "does-not-exist-witness.json")
		code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", refusalPath, "-WitnessPath", absentWitness, "-StatePath", absentState})
		if runErr != nil {
			t.Fatalf("run -Set with an absent witness: %v (%s)", runErr, strings.TrimSpace(output))
		}
		if code == 0 {
			t.Fatalf("-Set with an absent witness must exit non-zero: %s", strings.TrimSpace(output))
		}
		result := p133DecodeScriptOutput(t, output)
		if reason, _ := result["error"].(string); !strings.Contains(reason, "witness file does not exist") {
			t.Fatalf("the absent-witness refusal must name the missing witness file, got %v", result)
		}
		if _, statErr := os.Stat(absentState); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("-Set with an absent witness must not create the state file, stat error = %v", statErr)
		}
	})

	t.Run("witness false flag is refused", func(t *testing.T) {
		falseWitness := p133AdmissionWitnessForProof(t, refusalPath)
		falseWitness.ResidueZero = false
		falseWitnessPath := filepath.Join(t.TempDir(), "false-flag-witness.json")
		p133WriteJSONFile(t, falseWitnessPath, falseWitness)
		falseState := filepath.Join(t.TempDir(), "false-flag-state.json")
		code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", refusalPath, "-WitnessPath", falseWitnessPath, "-StatePath", falseState})
		if runErr != nil {
			t.Fatalf("run -Set with a false witness flag: %v (%s)", runErr, strings.TrimSpace(output))
		}
		if code == 0 {
			t.Fatalf("-Set with a false witness flag must exit non-zero: %s", strings.TrimSpace(output))
		}
		result := p133DecodeScriptOutput(t, output)
		if reason, _ := result["error"].(string); !strings.Contains(reason, "residueZero") {
			t.Fatalf("the false-flag witness refusal must name residueZero, got %v", result)
		}
		if _, statErr := os.Stat(falseState); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("-Set with a false witness flag must not create the state file, stat error = %v", statErr)
		}
	})

	t.Run("duplicate proof keys are refused", func(t *testing.T) {
		baseRaw := p133ProofRawJSON(t, refusalProof)
		cases := []struct {
			name        string
			anchor      string
			replacement string
		}{
			{
				name:        "top-level duplicate kind",
				anchor:      "\"kind\": \"dedicated\",",
				replacement: "\"kind\": \"dedicated\",\n  \"kind\": \"dedicated\",",
			},
			{
				name:        "nested duplicate tokenBinding source",
				anchor:      "\"tokenBinding\": {",
				replacement: "\"tokenBinding\": {\n    \"source\": \"proofrail/agent-runner\",",
			},
			{
				name:        "case variant duplicate kind",
				anchor:      "\"kind\": \"dedicated\",",
				replacement: "\"kind\": \"dedicated\",\n  \"Kind\": \"dedicated\",",
			},
			{
				name:        "unicode long-s duplicate subjectSid",
				anchor:      "\"subjectSid\": \"S-1-5-21-1111111111-2222222222-3333333333-2002\",",
				replacement: "\"subjectSid\": \"S-1-5-21-1111111111-2222222222-3333333333-2002\",\n  \"ſubjectSid\": \"S-1-5-21-1111111111-2222222222-3333333333-2002\",",
			},
		}
		for _, testCase := range cases {
			t.Run(testCase.name, func(t *testing.T) {
				raw := string(baseRaw)
				if !strings.Contains(raw, testCase.anchor) {
					t.Fatalf("the refusal proof fixture must contain %q", testCase.anchor)
				}
				mutated := strings.Replace(raw, testCase.anchor, testCase.replacement, 1)
				if mutated == raw {
					t.Fatalf("the duplicate mutation %q must rewrite the proof fixture", testCase.anchor)
				}
				proofPath := filepath.Join(t.TempDir(), "duplicate-proof.json")
				witnessPath := filepath.Join(t.TempDir(), "duplicate-witness.json")
				p133WriteRawJSONFile(t, proofPath, []byte(mutated))
				p133WriteAdmissionWitness(t, proofPath, witnessPath)
				duplicateState := filepath.Join(t.TempDir(), "duplicate-state.json")
				code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", proofPath, "-WitnessPath", witnessPath, "-StatePath", duplicateState})
				if runErr != nil {
					t.Fatalf("run -Set with a duplicate-key proof: %v (%s)", runErr, strings.TrimSpace(output))
				}
				if code == 0 {
					t.Fatalf("-Set with a duplicate-key proof must exit non-zero: %s", strings.TrimSpace(output))
				}
				result := p133DecodeScriptOutput(t, output)
				if reason, _ := result["error"].(string); !strings.Contains(reason, "duplicate") {
					t.Fatalf("the duplicate-key refusal must name duplicate, got %v", result)
				}
				if _, statErr := os.Stat(duplicateState); !errors.Is(statErr, os.ErrNotExist) {
					t.Fatalf("-Set with a duplicate-key proof must not create the state file, stat error = %v", statErr)
				}
			})
		}
	})

	t.Run("escaped string content reaches field validation", func(t *testing.T) {
		escapedProof := refusalProof
		escapedProof.RunRoot = "D:\\p133\\{\"quoted\"}\\root"
		escapedProof.TakenAtUtc = "2026-12-20T10:00:00z"
		escapedProofPath := filepath.Join(t.TempDir(), "escaped-proof.json")
		p133WriteJSONFile(t, escapedProofPath, escapedProof)
		escapedWitnessPath := filepath.Join(t.TempDir(), "escaped-witness.json")
		p133WriteAdmissionWitness(t, escapedProofPath, escapedWitnessPath)
		escapedState := filepath.Join(t.TempDir(), "escaped-state.json")
		code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", escapedProofPath, "-WitnessPath", escapedWitnessPath, "-StatePath", escapedState})
		if runErr != nil {
			t.Fatalf("run -Set with escaped string content: %v (%s)", runErr, strings.TrimSpace(output))
		}
		if code == 0 {
			t.Fatalf("-Set with an escaped invalid-timestamp proof must exit non-zero: %s", strings.TrimSpace(output))
		}
		result := p133DecodeScriptOutput(t, output)
		if reason, _ := result["error"].(string); !strings.Contains(reason, "takenAtUtc") {
			t.Fatalf("the escaped proof must reach the takenAtUtc validation instead of failing JSON scanning, got %v", result)
		}
		if _, statErr := os.Stat(escapedState); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("-Set with an escaped invalid proof must not create the state file, stat error = %v", statErr)
		}
	})

	// P133 r2 #4: the proof timestamp and path closed sets must match the Go
	// validator, so malformed timestamps and Windows-illegal path segments are
	// refused before any state is produced. (The lowercase-z timestamp is
	// already covered by the top-level contract case above.)
	t.Run("timestamp and path closed-set boundaries are refused", func(t *testing.T) {
		cases := []struct {
			name   string
			mutate func(*p133AdmissionProofRecord)
			want   string
		}{
			{
				name: "takenAtUtc eight fractional digits",
				mutate: func(p *p133AdmissionProofRecord) {
					p.TakenAtUtc = "2026-12-20T10:00:00.12345678Z"
				},
				want: "takenAtUtc",
			},
			{
				name: "takenAtUtc missing offset",
				mutate: func(p *p133AdmissionProofRecord) {
					p.TakenAtUtc = "2026-12-20T10:00:00"
				},
				want: "takenAtUtc",
			},
			{
				name: "takenAtUtc offset past plus fourteen hours",
				mutate: func(p *p133AdmissionProofRecord) {
					p.TakenAtUtc = "2026-12-20T10:00:00+14:01"
				},
				want: "takenAtUtc",
			},
			{
				name: "takenAtUtc offset plus fifteen hours",
				mutate: func(p *p133AdmissionProofRecord) {
					p.TakenAtUtc = "2026-12-20T10:00:00+15:00"
				},
				want: "takenAtUtc",
			},
			{
				name: "takenAtUtc offset minus fifteen hours",
				mutate: func(p *p133AdmissionProofRecord) {
					p.TakenAtUtc = "2026-12-20T10:00:00-15:00"
				},
				want: "takenAtUtc",
			},
			{
				name: "runRoot carries a question mark",
				mutate: func(p *p133AdmissionProofRecord) {
					p.RunRoot = `D:\p133\run?root`
					p.SlotResults[0].Path = `D:\p133\run?root`
				},
				want: "canonical Windows absolute path",
			},
			{
				name: "runRoot carries an asterisk",
				mutate: func(p *p133AdmissionProofRecord) {
					p.RunRoot = `D:\p133\run*root`
					p.SlotResults[0].Path = `D:\p133\run*root`
				},
				want: "canonical Windows absolute path",
			},
			{
				name: "runRoot carries a mid-segment colon",
				mutate: func(p *p133AdmissionProofRecord) {
					p.RunRoot = `D:\p133\run:root`
					p.SlotResults[0].Path = `D:\p133\run:root`
				},
				want: "canonical Windows absolute path",
			},
			{
				name: "runRoot segment ends with a space",
				mutate: func(p *p133AdmissionProofRecord) {
					p.RunRoot = `D:\p133\run-root `
					p.SlotResults[0].Path = `D:\p133\run-root `
				},
				want: "canonical Windows absolute path",
			},
			{
				name: "runRoot segment ends with a dot",
				mutate: func(p *p133AdmissionProofRecord) {
					p.RunRoot = `D:\p133\run-root.`
					p.SlotResults[0].Path = `D:\p133\run-root.`
				},
				want: "canonical Windows absolute path",
			},
			{
				name: "runRoot uses a reserved device name",
				mutate: func(p *p133AdmissionProofRecord) {
					p.RunRoot = `D:\p133\CON`
					p.SlotResults[0].Path = `D:\p133\CON`
				},
				want: "canonical Windows absolute path",
			},
			{
				name: "slot path uses a reserved device name with extension",
				mutate: func(p *p133AdmissionProofRecord) {
					p.SlotResults[3].Path = `D:\p133\run-root\agent-runner-policy\NUL.json`
				},
				want: "canonical Windows absolute path",
			},
		}
		for _, testCase := range cases {
			t.Run(testCase.name, func(t *testing.T) {
				proof := refusalProof
				proof.SlotResults = append([]p133AdmissionProofSlot(nil), refusalProof.SlotResults...)
				proof.TakenAtUtc = "2026-12-20T10:00:00.1234567Z"
				proof.Refusal = false
				testCase.mutate(&proof)
				proofPath := filepath.Join(t.TempDir(), "closed-set-proof.json")
				witnessPath := filepath.Join(t.TempDir(), "closed-set-witness.json")
				p133WriteJSONFile(t, proofPath, proof)
				p133WriteAdmissionWitness(t, proofPath, witnessPath)
				statePath := filepath.Join(t.TempDir(), "closed-set-state.json")
				code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", proofPath, "-WitnessPath", witnessPath, "-StatePath", statePath})
				if runErr != nil {
					t.Fatalf("run -Set with a closed-set counterexample: %v (%s)", runErr, strings.TrimSpace(output))
				}
				if code == 0 {
					t.Fatalf("-Set with a closed-set counterexample must exit non-zero: %s", strings.TrimSpace(output))
				}
				result := p133DecodeScriptOutput(t, output)
				if reason, _ := result["error"].(string); !strings.Contains(reason, testCase.want) {
					t.Fatalf("the closed-set refusal must name %q, got %v", testCase.want, result)
				}
				if _, statErr := os.Stat(statePath); !errors.Is(statErr, os.ErrNotExist) {
					t.Fatalf("-Set with a closed-set counterexample must not create the state file, stat error = %v", statErr)
				}
			})
		}
	})

	t.Run("witness hash mismatch is refused", func(t *testing.T) {
		subjectAccount, subjectSID, subjectOK := boundAccount, boundSID, boundOK
		if !subjectOK {
			subjectAccount, subjectSID, subjectOK = p133ContractLocalAccountSubject(t)
		}
		if !subjectOK {
			t.Skip("no non-operator local SAM account is available for a valid admission proof fixture")
		}
		validProof := p133AdmissionProofRecord{
			SchemaVersion:  p133AdmissionSchemaVer,
			TakenAtUtc:     time.Now().UTC().Format(time.RFC3339),
			SubjectAccount: subjectAccount,
			// Lowercase SID exercises the case-insensitive comparison against
			// the uppercase SID rendered by Get-LocalUser.
			SubjectSid:           strings.ToLower(subjectSID),
			Kind:                 "dedicated",
			RunRoot:              `D:\p133\run-root`,
			IdentityDomainDigest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			FourSlotDomainDigest: "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
			SlotResults: []p133AdmissionProofSlot{
				{Role: "parent directory", Path: `D:\p133\run-root`, Kind: "dir", RightsProbed: 7, Granted: 0},
				{Role: "policy directory", Path: `D:\p133\run-root\agent-runner-policy`, Kind: "dir", RightsProbed: 7, Granted: 0},
				{Role: "artifact", Path: `D:\p133\run-root\agent-runner-policy\t.s.1.policy.json`, Kind: "file", RightsProbed: 7, Granted: 0},
				{Role: "anchor", Path: `D:\p133\run-root\agent-runner-policy\t.s.1.anchor.json`, Kind: "file", RightsProbed: 7, Granted: 0},
			},
			TokenBinding: p133AdmissionProofBinding{Source: "proofrail/agent-runner", AccountMatchesSpec: true, Elevated: true},
			Refusal:      false,
		}
		validProofPath := filepath.Join(t.TempDir(), "valid-proof.json")
		p133WriteJSONFile(t, validProofPath, validProof)
		validWitnessPath := filepath.Join(t.TempDir(), "valid-witness.json")
		p133WriteAdmissionWitness(t, validProofPath, validWitnessPath)
		validState := filepath.Join(t.TempDir(), "valid-state.json")
		code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", validProofPath, "-WitnessPath", validWitnessPath, "-StatePath", validState})
		if runErr != nil {
			t.Fatalf("run -Set with a valid proof and matching witness: %v (%s)", runErr, strings.TrimSpace(output))
		}
		if installAllowed {
			// N-3: elevated + credential-bound subject installs the state.
			if code != 0 {
				t.Fatalf("a valid proof with a matching witness must be installed (exit %d): %s", code, strings.TrimSpace(output))
			}
			setResult := p133DecodeScriptOutput(t, output)
			if setResult["written"] != true {
				t.Fatalf("the valid admission write must report written=true, got %v", setResult)
			}
			if _, statErr := os.Stat(validState); statErr != nil {
				t.Fatalf("the valid admission state file must exist after -Set: %v", statErr)
			}
		} else {
			// N-1 non-elevated or N-2 elevated without a matching credential:
			// the valid proof plus the all-true witness must be refused with the
			// exact gate refusal and must not create the state file.
			p133RequireSetRefusal(t, code, output, wantRefusal, validState)
		}
		// P133 fix12: -Set never creates the parent directory. A state path
		// whose parent is missing must be refused before any directory or file
		// exists anywhere along the path.
		absentParent := filepath.Join(t.TempDir(), "absent-parent")
		missingParentState := filepath.Join(absentParent, "nested", "admission-state.json")
		code, output, runErr = p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", validProofPath, "-WitnessPath", validWitnessPath, "-StatePath", missingParentState})
		if runErr != nil {
			t.Fatalf("run -Set with a missing parent directory: %v (%s)", runErr, strings.TrimSpace(output))
		}
		if code == 0 {
			t.Fatalf("-Set with a missing parent directory must exit non-zero: %s", strings.TrimSpace(output))
		}
		missingParentResult := p133DecodeScriptOutput(t, output)
		if reason, _ := missingParentResult["error"].(string); !strings.Contains(reason, "parent directory") {
			t.Fatalf("the missing-parent refusal must name the parent directory, got %v", missingParentResult)
		}
		if _, statErr := os.Stat(absentParent); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("-Set with a missing parent directory must not create any directory, stat error = %v", statErr)
		}
		if _, statErr := os.Stat(missingParentState); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("-Set with a missing parent directory must not create the state file, stat error = %v", statErr)
		}
		// P133 r2 #8: a second -Set over the existing state passes a DIFFERENT
		// valid proof (different takenAtUtc and digests, same subject and
		// four-slot paths) plus its matching witness, exercises the atomic
		// File.Replace path, leaves no temporary file behind, and the installed
		// state must carry the second proof's values (not the first proof's).
		secondProof := validProof
		secondProof.TakenAtUtc = "2026-12-20T11:22:33.1234567Z"
		if secondProof.TakenAtUtc == validProof.TakenAtUtc {
			t.Fatal("the second proof timestamp must differ from the first proof timestamp")
		}
		secondProof.IdentityDomainDigest = "sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
		secondProof.FourSlotDomainDigest = "sha256:dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"
		secondProofPath := filepath.Join(t.TempDir(), "second-proof.json")
		p133WriteJSONFile(t, secondProofPath, secondProof)
		secondWitnessPath := filepath.Join(t.TempDir(), "second-witness.json")
		p133WriteAdmissionWitness(t, secondProofPath, secondWitnessPath)
		if installAllowed {
			// N-4: elevated + credential-bound subject replaces the existing
			// state atomically, leaves no temp file behind and installs the
			// second proof's values.
			code, output, runErr = p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", secondProofPath, "-WitnessPath", secondWitnessPath, "-StatePath", validState})
			if runErr != nil {
				t.Fatalf("run a second -Set over an existing state: %v (%s)", runErr, strings.TrimSpace(output))
			}
			if code != 0 {
				t.Fatalf("a second -Set over an existing state must succeed (exit %d): %s", code, strings.TrimSpace(output))
			}
			replaceResult := p133DecodeScriptOutput(t, output)
			if replaceResult["written"] != true {
				t.Fatalf("the second -Set must report written=true, got %v", replaceResult)
			}
			if residue, globErr := filepath.Glob(filepath.Join(filepath.Dir(validState), ".agent-runner-admission.*.tmp")); globErr != nil || len(residue) != 0 {
				t.Fatalf("a successful -Set over an existing state must leave no temp file, got %v (err=%v)", residue, globErr)
			}
			installedRaw, readErr := os.ReadFile(validState)
			if readErr != nil {
				t.Fatalf("read the installed admission state after the second -Set: %v", readErr)
			}
			var installedProof p133AdmissionProofRecord
			if err := json.Unmarshal(installedRaw, &installedProof); err != nil {
				t.Fatalf("decode the installed admission state after the second -Set: %v", err)
			}
			if installedProof.TakenAtUtc != secondProof.TakenAtUtc {
				t.Fatalf("the installed state takenAtUtc = %q, want the second proof value %q", installedProof.TakenAtUtc, secondProof.TakenAtUtc)
			}
			if installedProof.IdentityDomainDigest != secondProof.IdentityDomainDigest {
				t.Fatalf("the installed state identityDomainDigest = %q, want the second proof value %q", installedProof.IdentityDomainDigest, secondProof.IdentityDomainDigest)
			}
			if installedProof.FourSlotDomainDigest != secondProof.FourSlotDomainDigest {
				t.Fatalf("the installed state fourSlotDomainDigest = %q, want the second proof value %q", installedProof.FourSlotDomainDigest, secondProof.FourSlotDomainDigest)
			}
			statusCode, statusOutput, statusErr := p133RunAdmissionStateStatus(scriptDir, validState)
			if statusErr != nil || statusCode != 0 {
				t.Fatalf("-Status on the valid state must succeed (exit %d err=%v): %s", statusCode, statusErr, strings.TrimSpace(statusOutput))
			}
			statusResult := p133DecodeScriptOutput(t, statusOutput)
			if statusResult["exists"] != true || statusResult["valid"] != true {
				t.Fatalf("the valid state must read back as exists=true and valid=true, got %v", statusResult)
			}
			if got, _ := statusResult["subjectAccount"].(string); got != validProof.SubjectAccount {
				t.Fatalf("the status subjectAccount = %v, want %q", statusResult["subjectAccount"], validProof.SubjectAccount)
			}
			if got, _ := statusResult["subjectSid"].(string); got != validProof.SubjectSid {
				t.Fatalf("the status subjectSid = %v, want %q", statusResult["subjectSid"], validProof.SubjectSid)
			}
			if got, _ := statusResult["kind"].(string); got != "dedicated" {
				t.Fatalf("the status kind = %v, want dedicated", statusResult["kind"])
			}
			expectedStatusPath := validState
			if absolute, absErr := filepath.Abs(validState); absErr == nil {
				expectedStatusPath = absolute
			}
			if gotPath, ok := statusResult["statePath"].(string); !ok || !p133EqualLongPath(t, gotPath, expectedStatusPath) {
				t.Fatalf("the status statePath = %v, want %q", statusResult["statePath"], expectedStatusPath)
			}
		} else {
			// N-1/N-2: an existing sentinel state must survive the refused
			// replace request byte for byte.
			const sentinelStateContent = "sentinel-not-a-valid-state\n"
			if err := os.WriteFile(validState, []byte(sentinelStateContent), 0o600); err != nil {
				t.Fatalf("write the sentinel state fixture: %v", err)
			}
			sentinelCode, sentinelOutput, sentinelErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", secondProofPath, "-WitnessPath", secondWitnessPath, "-StatePath", validState})
			if sentinelErr != nil {
				t.Fatalf("run the second -Set over a sentinel state: %v (%s)", sentinelErr, strings.TrimSpace(sentinelOutput))
			}
			p133RequireSetRefusalPreservesState(t, sentinelCode, sentinelOutput, wantRefusal, validState, sentinelStateContent)
		}

		// P133 r3 #4: the timestamp closed set accepts the ±14:00 offset
		// boundaries and the path relation uses the ASCII-only fold: a
		// non-ASCII path that matches exactly (with ASCII-only case variants)
		// is accepted while a non-ASCII case variant is refused by the
		// relation subtest below.
		acceptedOffsetProofs := []struct {
			name    string
			takenAt string
			runRoot string
			slots   []p133AdmissionProofSlot
		}{
			{
				name:    "offset plus fourteen with a non-ASCII path",
				takenAt: "2026-12-20T13:14:15+14:00",
				runRoot: `D:\Ä\run-root`,
				slots: []p133AdmissionProofSlot{
					{Role: "parent directory", Path: `d:\Ä\RUN-ROOT`, Kind: "dir", RightsProbed: 7, Granted: 0},
					{Role: "policy directory", Path: `D:\Ä\Run-Root\Agent-Runner-Policy`, Kind: "dir", RightsProbed: 7, Granted: 0},
					{Role: "artifact", Path: `d:\Ä\RUN-ROOT\AGENT-RUNNER-POLICY\T.S.1.POLICY.JSON`, Kind: "file", RightsProbed: 7, Granted: 0},
					{Role: "anchor", Path: `D:\Ä\run-root\agent-runner-policy\t.s.1.ANCHOR.json`, Kind: "file", RightsProbed: 7, Granted: 0},
				},
			},
			{
				name:    "offset minus fourteen",
				takenAt: "2026-12-20T13:14:15-14:00",
				runRoot: validProof.RunRoot,
				slots:   validProof.SlotResults,
			},
		}
		for _, accepted := range acceptedOffsetProofs {
			offsetProof := validProof
			offsetProof.TakenAtUtc = accepted.takenAt
			offsetProof.RunRoot = accepted.runRoot
			offsetProof.SlotResults = accepted.slots
			offsetProofPath := filepath.Join(t.TempDir(), "offset-proof.json")
			offsetDigest := p133WriteProofAndCaptureDigest(t, offsetProofPath, offsetProof)
			offsetWitnessPath := filepath.Join(t.TempDir(), "offset-witness.json")
			p133WriteAdmissionWitnessDigest(t, offsetDigest, offsetWitnessPath)
			offsetState := filepath.Join(t.TempDir(), "offset-state.json")
			offsetCode, offsetOutput, offsetErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", offsetProofPath, "-WitnessPath", offsetWitnessPath, "-StatePath", offsetState})
			if offsetErr != nil {
				t.Fatalf("%s: run -Set with an offset proof: %v (%s)", accepted.name, offsetErr, strings.TrimSpace(offsetOutput))
			}
			if installAllowed {
				if offsetCode != 0 {
					t.Fatalf("%s: -Set must accept the proof (exit %d): %s", accepted.name, offsetCode, strings.TrimSpace(offsetOutput))
				}
				offsetSetResult := p133DecodeScriptOutput(t, offsetOutput)
				if offsetSetResult["written"] != true {
					t.Fatalf("%s: the accepted proof must report written=true, got %v", accepted.name, offsetSetResult)
				}
				offsetStatusCode, offsetStatusOutput, offsetStatusErr := p133RunAdmissionStateStatus(scriptDir, offsetState)
				if offsetStatusErr != nil || offsetStatusCode != 0 {
					t.Fatalf("%s: -Status on the accepted state must succeed (exit %d err=%v): %s", accepted.name, offsetStatusCode, offsetStatusErr, strings.TrimSpace(offsetStatusOutput))
				}
				offsetStatusResult := p133DecodeScriptOutput(t, offsetStatusOutput)
				if offsetStatusResult["exists"] != true || offsetStatusResult["valid"] != true {
					t.Fatalf("%s: the accepted state must read back exists=true valid=true, got %v", accepted.name, offsetStatusResult)
				}
			} else {
				p133RequireSetRefusal(t, offsetCode, offsetOutput, wantRefusal, offsetState)
			}
		}

		if installAllowed {
			// N-2 with the credential present: a valid proof whose subject is a
			// different local non-operator account must still be refused by the
			// credential binding gate with no state created. It runs as its own
			// subtest so a skip for a missing alternate account never skips the
			// remaining assertions of this parent subtest.
			t.Run("unbound credential subject is refused", func(t *testing.T) {
				altAccount, altSID, altOK := p133LocalAccountSubjectMatching(t, "", subjectAccount)
				if !altOK {
					t.Skipf("N-2 unbound-subject variant skipped: no alternate non-operator local SAM account is available")
				}
				altProof := validProof
				altProof.TakenAtUtc = time.Now().UTC().Format(time.RFC3339)
				altProof.SubjectAccount = altAccount
				altProof.SubjectSid = strings.ToLower(altSID)
				altProofPath := filepath.Join(t.TempDir(), "unbound-proof.json")
				p133WriteJSONFile(t, altProofPath, altProof)
				altWitnessPath := filepath.Join(t.TempDir(), "unbound-witness.json")
				p133WriteAdmissionWitness(t, altProofPath, altWitnessPath)
				altState := filepath.Join(t.TempDir(), "unbound-state.json")
				altCode, altOutput, altErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", altProofPath, "-WitnessPath", altWitnessPath, "-StatePath", altState})
				if altErr != nil {
					t.Fatalf("run -Set with an unbound local subject: %v (%s)", altErr, strings.TrimSpace(altOutput))
				}
				p133RequireSetRefusal(t, altCode, altOutput, p133CredentialBindingRefusal, altState)
			})
		}

		mismatchWitness := p133AdmissionWitnessForProof(t, validProofPath)
		mismatchWitness.ProofSha256 = strings.Repeat("0", 64)
		mismatchWitnessPath := filepath.Join(t.TempDir(), "mismatch-witness.json")
		p133WriteJSONFile(t, mismatchWitnessPath, mismatchWitness)
		mismatchState := filepath.Join(t.TempDir(), "mismatch-state.json")
		code, output, runErr = p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", validProofPath, "-WitnessPath", mismatchWitnessPath, "-StatePath", mismatchState})
		if runErr != nil {
			t.Fatalf("run -Set with a mismatched witness digest: %v (%s)", runErr, strings.TrimSpace(output))
		}
		if code == 0 {
			t.Fatalf("-Set with a mismatched witness digest must exit non-zero: %s", strings.TrimSpace(output))
		}
		mismatchResult := p133DecodeScriptOutput(t, output)
		if reason, _ := mismatchResult["error"].(string); !strings.Contains(reason, "proofSha256") {
			t.Fatalf("the digest mismatch refusal must name proofSha256, got %v", mismatchResult)
		}
		if _, statErr := os.Stat(mismatchState); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("-Set with a mismatched witness digest must not create the state file, stat error = %v", statErr)
		}

		// P133 r2 #1 install-side regression reusing the real producer path: a
		// witness captured for proof A through p133WriteProofAndCaptureDigest
		// must not authorize an install after the same proof path is overwritten
		// with proof B (valid JSON, different timestamp/digests).
		t.Run("witness for proof A refuses proof B", func(t *testing.T) {
			proofPath := filepath.Join(t.TempDir(), "captured-proof.json")
			digestA := p133WriteProofAndCaptureDigest(t, proofPath, validProof)

			// P133 fix12 (r4 #4 / r2 #1): overwrite the same proof path with proof B
			// immediately after the digest capture and BEFORE the witness is
			// written. The witness binds captured digest A while the install reads
			// proof B, pinning the Step 3 -> Step 7 replacement window: a witness
			// producer that re-reads the proof path after capture turns this red.
			changedProof := validProof
			changedProof.TakenAtUtc = "2026-12-20T12:34:56.7654321Z"
			changedProof.IdentityDomainDigest = "sha256:eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
			changedProof.FourSlotDomainDigest = "sha256:ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"
			p133WriteRawJSONFile(t, proofPath, p133ProofRawJSON(t, changedProof))

			witnessPath := filepath.Join(t.TempDir(), "captured-witness.json")
			p133WriteAdmissionWitnessDigest(t, digestA, witnessPath)

			changedState := filepath.Join(t.TempDir(), "changed-proof-state.json")
			code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", proofPath, "-WitnessPath", witnessPath, "-StatePath", changedState})
			if runErr != nil {
				t.Fatalf("run -Set with a witness bound to a different proof: %v (%s)", runErr, strings.TrimSpace(output))
			}
			if code == 0 {
				t.Fatalf("-Set with a witness bound to a different proof must exit non-zero: %s", strings.TrimSpace(output))
			}
			changedResult := p133DecodeScriptOutput(t, output)
			if reason, _ := changedResult["error"].(string); !strings.Contains(reason, "proofSha256") {
				t.Fatalf("the witness/proof mismatch refusal must name proofSha256, got %v", changedResult)
			}
			if _, statErr := os.Stat(changedState); !errors.Is(statErr, os.ErrNotExist) {
				t.Fatalf("-Set with a witness bound to a different proof must not create the state file, stat error = %v", statErr)
			}
		})

		// A directory junction parent must be refused before creating the state
		// inside the junction target.
		junctionBase := t.TempDir()
		junctionTarget := filepath.Join(junctionBase, "target")
		if err := os.MkdirAll(junctionTarget, 0o755); err != nil {
			t.Fatalf("create the junction target directory: %v", err)
		}
		junctionParent := filepath.Join(junctionBase, "junction-parent")
		if junctionOutput, junctionErr := exec.Command("cmd", "/c", "mklink", "/J", junctionParent, junctionTarget).CombinedOutput(); junctionErr != nil {
			t.Skipf("the environment cannot create a directory junction (mklink /J): %v: %s", junctionErr, strings.TrimSpace(string(junctionOutput)))
		}
		junctionState := filepath.Join(junctionParent, "agent-runner-admission.json")
		code, output, runErr = p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", validProofPath, "-WitnessPath", validWitnessPath, "-StatePath", junctionState})
		if runErr != nil {
			t.Fatalf("run -Set under a junction parent: %v (%s)", runErr, strings.TrimSpace(output))
		}
		if code == 0 {
			t.Fatalf("-Set under a junction parent must be refused, exit 0: %s", strings.TrimSpace(output))
		}
		junctionResult := p133DecodeScriptOutput(t, output)
		if reason, _ := junctionResult["error"].(string); !strings.Contains(reason, "reparse point") {
			t.Fatalf("the junction-parent -Set refusal must name the reparse point, got %v", junctionResult)
		}
		if _, statErr := os.Stat(filepath.Join(junctionTarget, "agent-runner-admission.json")); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("-Set under a junction parent must not create state in the junction target, stat error = %v", statErr)
		}
		if residue, globErr := filepath.Glob(filepath.Join(junctionTarget, ".agent-runner-admission.*.tmp")); globErr != nil || len(residue) != 0 {
			t.Fatalf("-Set under a junction parent must not leave temp files in the junction target, got %v (err=%v)", residue, globErr)
		}

		// P133 r2: a junction as a deeper ancestor (beyond the old three-level
		// window) must also be refused before creating state in the target.
		deepBase := t.TempDir()
		deepTarget := filepath.Join(deepBase, "deep-real")
		deepTargetParent := filepath.Join(deepTarget, "level1", "level2", "level3", "ProofRail")
		if err := os.MkdirAll(deepTargetParent, 0o755); err != nil {
			t.Fatalf("create the deep junction target directory: %v", err)
		}
		deepJunction := filepath.Join(deepBase, "deep-junction")
		if deepOutput, deepErr := exec.Command("cmd", "/c", "mklink", "/J", deepJunction, deepTarget).CombinedOutput(); deepErr != nil {
			t.Skipf("the environment cannot create the deep directory junction (mklink /J): %v: %s", deepErr, strings.TrimSpace(string(deepOutput)))
		}
		deepJunctionState := filepath.Join(deepJunction, "level1", "level2", "level3", "ProofRail", "agent-runner-admission.json")
		code, output, runErr = p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", validProofPath, "-WitnessPath", validWitnessPath, "-StatePath", deepJunctionState})
		if runErr != nil {
			t.Fatalf("run -Set under a deep junction ancestor: %v (%s)", runErr, strings.TrimSpace(output))
		}
		if code == 0 {
			t.Fatalf("-Set under a deep junction ancestor must be refused, exit 0: %s", strings.TrimSpace(output))
		}
		deepJunctionResult := p133DecodeScriptOutput(t, output)
		if reason, _ := deepJunctionResult["error"].(string); !strings.Contains(reason, "reparse point") {
			t.Fatalf("the deep-junction-ancestor -Set refusal must name the reparse point, got %v", deepJunctionResult)
		}
		if _, statErr := os.Stat(filepath.Join(deepTarget, "level1", "level2", "level3", "ProofRail", "agent-runner-admission.json")); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("-Set under a deep junction ancestor must not create state in the junction target, stat error = %v", statErr)
		}
	})

	// P133 r1 L-P3: -Clear refuses a state file under a reparse-point parent
	// directory (a real junction) before deleting anything.
	t.Run("clear refuses a junction parent", func(t *testing.T) {
		base := t.TempDir()
		realParent := filepath.Join(base, "real-proofrail")
		if err := os.MkdirAll(realParent, 0o755); err != nil {
			t.Fatalf("create the real state parent: %v", err)
		}
		linkParent := filepath.Join(base, "junction-proofrail")
		if output, err := exec.Command("cmd", "/c", "mklink", "/J", linkParent, realParent).CombinedOutput(); err != nil {
			t.Skipf("the environment cannot create a directory junction (mklink /J): %v: %s", err, strings.TrimSpace(string(output)))
		}
		junctionState := filepath.Join(linkParent, "contract-state.json")
		if err := os.WriteFile(junctionState, []byte("not-a-proof\n"), 0o600); err != nil {
			t.Fatalf("write the junction state fixture: %v", err)
		}
		code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Clear", "-StatePath", junctionState})
		if runErr != nil {
			t.Fatalf("run -Clear under a junction parent: %v (%s)", runErr, strings.TrimSpace(output))
		}
		if code == 0 {
			t.Fatalf("-Clear under a junction parent must be refused, exit 0: %s", strings.TrimSpace(output))
		}
		cleared := p133DecodeScriptOutput(t, output)
		if reason, _ := cleared["error"].(string); !strings.Contains(reason, "reparse point") {
			t.Fatalf("the junction-parent -Clear refusal must name the reparse point, got %v", cleared)
		}
		if _, statErr := os.Stat(junctionState); statErr != nil {
			t.Fatalf("-Clear under a junction parent must not delete the state file, stat error = %v", statErr)
		}
	})

	t.Run("junction ancestors are refused for status and clear", func(t *testing.T) {
		base := t.TempDir()

		realParent := filepath.Join(base, "real-parent")
		if err := os.MkdirAll(realParent, 0o755); err != nil {
			t.Fatalf("create the real parent directory: %v", err)
		}
		parentJunction := filepath.Join(base, "parent-junction")
		if output, err := exec.Command("cmd", "/c", "mklink", "/J", parentJunction, realParent).CombinedOutput(); err != nil {
			t.Skipf("the environment cannot create a directory junction (mklink /J): %v: %s", err, strings.TrimSpace(string(output)))
		}
		parentState := filepath.Join(parentJunction, "state.json")
		if err := os.WriteFile(parentState, []byte("not-a-proof\n"), 0o600); err != nil {
			t.Fatalf("write the junction-parent state fixture: %v", err)
		}
		for _, action := range []string{"-Status", "-Clear"} {
			code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{action, "-StatePath", parentState})
			if runErr != nil {
				t.Fatalf("run %s under a junction parent: %v (%s)", action, runErr, strings.TrimSpace(output))
			}
			if code == 0 {
				t.Fatalf("%s under a junction parent must be refused, exit 0: %s", action, strings.TrimSpace(output))
			}
			result := p133DecodeScriptOutput(t, output)
			if reason, _ := result["error"].(string); !strings.Contains(reason, "reparse point") {
				t.Fatalf("the junction-parent %s refusal must name the reparse point, got %v", action, result)
			}
		}
		if _, statErr := os.Stat(parentState); statErr != nil {
			t.Fatalf("a refused status/clear under a junction parent must not remove the state file, stat error = %v", statErr)
		}

		realGrand := filepath.Join(base, "real-grand")
		realGrandProofRail := filepath.Join(realGrand, "ProofRail")
		if err := os.MkdirAll(realGrandProofRail, 0o755); err != nil {
			t.Fatalf("create the real grandparent ProofRail directory: %v", err)
		}
		grandStateFile := filepath.Join(realGrandProofRail, "state.json")
		if err := os.WriteFile(grandStateFile, []byte("not-a-proof\n"), 0o600); err != nil {
			t.Fatalf("write the junction-grandparent state fixture: %v", err)
		}
		grandJunction := filepath.Join(base, "grand-junction")
		if output, err := exec.Command("cmd", "/c", "mklink", "/J", grandJunction, realGrand).CombinedOutput(); err != nil {
			t.Skipf("the environment cannot create a second directory junction (mklink /J): %v: %s", err, strings.TrimSpace(string(output)))
		}
		grandState := filepath.Join(grandJunction, "ProofRail", "state.json")
		for _, action := range []string{"-Status", "-Clear"} {
			code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{action, "-StatePath", grandState})
			if runErr != nil {
				t.Fatalf("run %s under a junction grandparent: %v (%s)", action, runErr, strings.TrimSpace(output))
			}
			if code == 0 {
				t.Fatalf("%s under a junction grandparent must be refused, exit 0: %s", action, strings.TrimSpace(output))
			}
			result := p133DecodeScriptOutput(t, output)
			if reason, _ := result["error"].(string); !strings.Contains(reason, "reparse point") {
				t.Fatalf("the junction-grandparent %s refusal must name the reparse point, got %v", action, result)
			}
		}
		if _, statErr := os.Stat(grandStateFile); statErr != nil {
			t.Fatalf("a refused status/clear under a junction grandparent must not remove the state file, stat error = %v", statErr)
		}

		// P133 r2: a junction as a deeper ancestor (beyond the old three-level
		// window) must also be refused for -Status and -Clear.
		realDeep := filepath.Join(base, "real-deep")
		realDeepProofRail := filepath.Join(realDeep, "level1", "level2", "level3", "ProofRail")
		if err := os.MkdirAll(realDeepProofRail, 0o755); err != nil {
			t.Fatalf("create the real deep ProofRail directory: %v", err)
		}
		deepStateFile := filepath.Join(realDeepProofRail, "state.json")
		if err := os.WriteFile(deepStateFile, []byte("not-a-proof\n"), 0o600); err != nil {
			t.Fatalf("write the deep-junction-ancestor state fixture: %v", err)
		}
		deepJunction := filepath.Join(base, "deep-junction")
		if output, err := exec.Command("cmd", "/c", "mklink", "/J", deepJunction, realDeep).CombinedOutput(); err != nil {
			t.Skipf("the environment cannot create a third directory junction (mklink /J): %v: %s", err, strings.TrimSpace(string(output)))
		}
		deepState := filepath.Join(deepJunction, "level1", "level2", "level3", "ProofRail", "state.json")
		for _, action := range []string{"-Status", "-Clear"} {
			code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{action, "-StatePath", deepState})
			if runErr != nil {
				t.Fatalf("run %s under a deep junction ancestor: %v (%s)", action, runErr, strings.TrimSpace(output))
			}
			if code == 0 {
				t.Fatalf("%s under a deep junction ancestor must be refused, exit 0: %s", action, strings.TrimSpace(output))
			}
			result := p133DecodeScriptOutput(t, output)
			if reason, _ := result["error"].(string); !strings.Contains(reason, "reparse point") {
				t.Fatalf("the deep-junction-ancestor %s refusal must name the reparse point, got %v", action, result)
			}
		}
		if _, statErr := os.Stat(deepStateFile); statErr != nil {
			t.Fatalf("a refused status/clear under a deep junction ancestor must not remove the state file, stat error = %v", statErr)
		}
	})

	t.Run("clear refuses a directory target", func(t *testing.T) {
		dirState := filepath.Join(t.TempDir(), "state-directory")
		if err := os.MkdirAll(dirState, 0o755); err != nil {
			t.Fatalf("create the directory state target: %v", err)
		}
		code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Clear", "-StatePath", dirState})
		if runErr != nil {
			t.Fatalf("run -Clear against a directory target: %v (%s)", runErr, strings.TrimSpace(output))
		}
		if code == 0 {
			t.Fatalf("-Clear against a directory target must be refused, exit 0: %s", strings.TrimSpace(output))
		}
		result := p133DecodeScriptOutput(t, output)
		if reason, _ := result["error"].(string); !strings.Contains(reason, "regular file") {
			t.Fatalf("the directory-target -Clear refusal must name the regular file, got %v", result)
		}
		if info, statErr := os.Stat(dirState); statErr != nil || !info.IsDir() {
			t.Fatalf("-Clear against a directory target must keep the directory, stat error = %v", statErr)
		}
	})

	t.Run("top-level array proof is refused", func(t *testing.T) {
		objectJSON := strings.TrimSpace(string(p133ProofRawJSON(t, refusalProof)))
		cases := []struct {
			name string
			raw  string
		}{
			{name: "empty array", raw: "[]\n"},
			{name: "single-element object array", raw: "[" + objectJSON + "]\n"},
		}
		for _, testCase := range cases {
			t.Run(testCase.name, func(t *testing.T) {
				arrayPath := filepath.Join(t.TempDir(), "array-proof.json")
				witnessPath := filepath.Join(t.TempDir(), "array-witness.json")
				p133WriteRawJSONFile(t, arrayPath, []byte(testCase.raw))
				p133WriteAdmissionWitness(t, arrayPath, witnessPath)
				arrayState := filepath.Join(t.TempDir(), "array-state.json")
				code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", arrayPath, "-WitnessPath", witnessPath, "-StatePath", arrayState})
				if runErr != nil {
					t.Fatalf("run -Set with a top-level array proof: %v (%s)", runErr, strings.TrimSpace(output))
				}
				if code == 0 {
					t.Fatalf("-Set with a top-level array proof must exit non-zero: %s", strings.TrimSpace(output))
				}
				result := p133DecodeScriptOutput(t, output)
				if reason, _ := result["error"].(string); !strings.Contains(reason, "top-level JSON object") {
					t.Fatalf("the top-level array refusal must name the top-level JSON object, got %v", result)
				}
				if _, statErr := os.Stat(arrayState); !errors.Is(statErr, os.ErrNotExist) {
					t.Fatalf("-Set with a top-level array proof must not create the state file, stat error = %v", statErr)
				}
			})
		}
	})

	t.Run("slot path relation is validated", func(t *testing.T) {
		cases := []struct {
			name   string
			mutate func(*p133AdmissionProofRecord)
			want   string
		}{
			{name: "parent differs from runRoot", mutate: func(p *p133AdmissionProofRecord) {
				p.SlotResults[0].Path = `D:\p133\other-root`
			}, want: "parent directory"},
			{name: "policy not direct child of runRoot", mutate: func(p *p133AdmissionProofRecord) {
				p.SlotResults[1].Path = `D:\p133\other\agent-runner-policy`
			}, want: "policy directory"},
			{name: "artifact not direct child of policy", mutate: func(p *p133AdmissionProofRecord) {
				p.SlotResults[2].Path = `D:\p133\run-root\t.s.1.policy.json`
			}, want: "artifact"},
			{name: "dotdot slot path", mutate: func(p *p133AdmissionProofRecord) {
				p.SlotResults[3].Path = `D:\p133\run-root\agent-runner-policy\..\t.s.1.anchor.json`
			}, want: "canonical Windows absolute path"},
			{name: "non-ASCII case variant parent path", mutate: func(p *p133AdmissionProofRecord) {
				p.RunRoot = `D:\Ä\run-root`
				p.SlotResults[0].Path = `D:\ä\run-root`
				p.SlotResults[1].Path = `D:\Ä\run-root\agent-runner-policy`
				p.SlotResults[2].Path = `D:\Ä\run-root\agent-runner-policy\t.s.1.policy.json`
				p.SlotResults[3].Path = `D:\Ä\run-root\agent-runner-policy\t.s.1.anchor.json`
			}, want: "parent directory"},
			// P133 fix12: precomposed U+00C9 and decomposed U+0045 U+0301 are
			// distinct under the ASCII-only fold, so a parent/runRoot pair that
			// differs only by Unicode normalization must be refused.
			{name: "precomposed and decomposed non-ASCII parent path", mutate: func(p *p133AdmissionProofRecord) {
				p.RunRoot = "D:\\\u00C9\\run-root"
				p.SlotResults[0].Path = "D:\\E\u0301\\run-root"
				p.SlotResults[1].Path = "D:\\E\u0301\\run-root\\agent-runner-policy"
				p.SlotResults[2].Path = "D:\\E\u0301\\run-root\\agent-runner-policy\\t.s.1.policy.json"
				p.SlotResults[3].Path = "D:\\E\u0301\\run-root\\agent-runner-policy\\t.s.1.anchor.json"
			}, want: "parent directory"},
		}
		for _, testCase := range cases {
			t.Run(testCase.name, func(t *testing.T) {
				proof := refusalProof
				proof.SlotResults = append([]p133AdmissionProofSlot(nil), refusalProof.SlotResults...)
				proof.TakenAtUtc = time.Now().UTC().Format(time.RFC3339)
				proof.Refusal = false
				testCase.mutate(&proof)
				proofPath := filepath.Join(t.TempDir(), "relation-proof.json")
				witnessPath := filepath.Join(t.TempDir(), "relation-witness.json")
				p133WriteJSONFile(t, proofPath, proof)
				p133WriteAdmissionWitness(t, proofPath, witnessPath)
				statePath := filepath.Join(t.TempDir(), "relation-state.json")
				code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", proofPath, "-WitnessPath", witnessPath, "-StatePath", statePath})
				if runErr != nil {
					t.Fatalf("run -Set with a slot-relation counterexample: %v (%s)", runErr, strings.TrimSpace(output))
				}
				if code == 0 {
					t.Fatalf("-Set with a slot-relation counterexample must exit non-zero: %s", strings.TrimSpace(output))
				}
				result := p133DecodeScriptOutput(t, output)
				if reason, _ := result["error"].(string); !strings.Contains(reason, testCase.want) {
					t.Fatalf("the slot-relation refusal must name %q, got %v", testCase.want, result)
				}
				if _, statErr := os.Stat(statePath); !errors.Is(statErr, os.ErrNotExist) {
					t.Fatalf("-Set with a slot-relation counterexample must not create the state file, stat error = %v", statErr)
				}
			})
		}
	})
}

// TestP133AdmissionProofWindows is the elevated P133 admission proof leg.
func TestP133AdmissionProofWindows(t *testing.T) {
	if os.Getenv(p133ElevatedOptInEnv) != "1" {
		t.Skipf("the P133 elevated admission proof leg requires explicit opt-in: set %s=1 in an elevated session", p133ElevatedOptInEnv)
	}
	if !identityTestHasElevatedAdmin(t) {
		t.Skipf("%s: %s", skipReasonP133Elevation, skipReasonDedicatedAccount)
	}
	scriptDir := p116ScriptDir(t)

	// The credential probe is the only SKIP source once the leg is opted in and
	// elevated: a present credential must either derive a bound lease or fail.
	present, credentialErr := p133CredentialPresent(t)
	if credentialErr != nil {
		t.Fatalf("probe the production dedicated credential (proofrail/agent-runner): %v", credentialErr)
	}
	if !present {
		t.Skipf("%s: the credential target proofrail/agent-runner is not present", skipReasonP133Credential)
	}
	lease, err := guard.DeriveManagedIdentityToken(guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated})
	if err != nil {
		t.Fatalf("derive the production dedicated token although the credential is present: %v", err)
	}
	if lease == nil || lease.Handle() == 0 {
		guard.CloseManagedIdentityToken(lease)
		t.Fatalf("the production dedicated token derivation returned no lease handle")
	}
	defer guard.CloseManagedIdentityToken(lease)
	token := syscall.Token(lease.Handle())

	shape, err := managedPolicyReadSubjectTokenShape(token)
	if err != nil {
		t.Fatalf("read the derived dedicated subject token shape: %v", err)
	}
	if !shape.primary {
		t.Fatal("the derived dedicated subject token must be a primary token")
	}
	if len(shape.restrictingSIDs) != 0 {
		t.Fatalf("the derived dedicated subject token must carry no restricting SIDs, got %v", shape.restrictingSIDs)
	}
	if err := managedPolicyRequireLocalAccountSID(shape.userSID); err != nil {
		t.Fatalf("the derived dedicated subject must be a proven local account: %v", err)
	}
	operatorSID, err := installSourceCurrentUserSIDText()
	if err != nil {
		t.Fatalf("read the operator SID: %v", err)
	}
	if strings.EqualFold(shape.userSID, operatorSID) {
		t.Fatal("the derived dedicated subject must not be the current operator")
	}
	accountSID, err := syscall.StringToSid(shape.userSID)
	if err != nil {
		t.Fatalf("parse the derived dedicated subject SID: %v", err)
	}
	accountName, _, accountUse, err := managedPolicyLookupAccountSID(accountSID)
	if err != nil {
		t.Fatalf("resolve the derived dedicated account name: %v", err)
	}
	if accountUse != managedPolicySidTypeUser {
		t.Fatalf("the derived dedicated account type must be SidTypeUser, got %d", accountUse)
	}
	if strings.TrimSpace(accountName) == "" {
		t.Fatal("the derived dedicated account name is empty")
	}
	resolvedAccountSID, err := managedPolicyAccountSIDText(accountName)
	if err != nil {
		t.Fatalf("resolve the derived dedicated account SID: %v", err)
	}
	if !strings.EqualFold(resolvedAccountSID, shape.userSID) {
		t.Fatalf("the derived dedicated account name does not resolve back to the subject SID")
	}
	spec := guard.ProcessIdentitySpec{Kind: guard.IdentityDedicated, Account: accountName}

	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve the repository root: %v", err)
	}
	sliceDir := filepath.Join(repoRoot, "tmp", "P133-S2-BYOK-ACL-ADMISSION")
	realTree := filepath.Join(sliceDir, "real-tree")
	baseOutDir := filepath.Join(sliceDir, "04-admission")
	outDir := filepath.Join(baseOutDir, "run-"+time.Now().UTC().Format("20060102T150405.000000000Z"))
	runRoot := filepath.Join(realTree, "run-root")
	policyDirectory := filepath.Join(runRoot, "agent-runner-policy")
	workspace := filepath.Join(runRoot, "workspace")
	control := filepath.Join(runRoot, "agent-runner-replay")
	stateDir := filepath.Join(realTree, "state")
	artifactPath := filepath.Join(policyDirectory, "t.s.1.policy.json")
	anchorPath := filepath.Join(policyDirectory, "t.s.1.anchor.json")
	markerPath := filepath.Join(realTree, p133RealTreeMarkerName)

	runToken := p133NewRunOwnershipToken(t)
	markerContent := p133RealTreeMarkerPrefix + runToken + "\n"

	// preserveScene is declared before the owner marker write so a marker write
	// failure preserves the scene before any cleanup is registered.
	var provisioned bool
	var preserveScene bool
	var removedByTest bool

	// Create the real tree exclusively: an existing tree is never deleted or
	// rewritten, whatever its owner marker says. This run owns only the tree it
	// created, proven by the unique token in its owner marker.
	if err := os.MkdirAll(sliceDir, 0o755); err != nil {
		t.Fatalf("create the P133 slice directory %q: %v", sliceDir, err)
	}
	if err := os.Mkdir(realTree, 0o755); err != nil {
		if errors.Is(err, os.ErrExist) {
			t.Fatalf("refusing to start the P133 admission proof leg: the real tree %q already exists and is preserved for inspection", realTree)
		}
		t.Fatalf("create the P133 real tree %q: %v", realTree, err)
	}
	if err := os.WriteFile(markerPath, []byte(markerContent), 0o600); err != nil {
		// P133 fix12: a tree without the owner marker is not provably owned by
		// this run, so the marker write failure never deletes the scene. The
		// outermost cleanup is registered after this write, and preserveScene
		// also short-circuits it defensively.
		preserveScene = true
		t.Fatalf("write the P133 real-tree owner marker (the real tree %q is preserved for inspection): %v", realTree, err)
	}

	// realTreeOwnedByThisRun proves the real tree still belongs to this run: the
	// owner marker must equal markerContent byte for byte. Every scene-modifying
	// entry (apply, seal, ACL reset cleanup, failure-path revert, normal-path
	// revert, normal-path removal and the outermost cleanup) calls this
	// immediately before acting; a preserved scene or a tree already removed by
	// the test short-circuits before the marker is read. A read failure or any
	// content difference reports an error and returns false so the caller never
	// modifies a scene it does not own.
	realTreeOwnedByThisRun := func() bool {
		if preserveScene || removedByTest {
			return false
		}
		markerRaw, readErr := os.ReadFile(markerPath)
		if readErr != nil {
			t.Errorf("refusing to modify the P133 real tree %q: cannot read the owner marker: %v", realTree, readErr)
			return false
		}
		if string(markerRaw) != markerContent {
			t.Errorf("refusing to modify the P133 real tree %q: the owner marker does not match this run's content", realTree)
			return false
		}
		return true
	}

	// requireOwnedTree refuses a scene-modifying entry before it acts: a marker
	// mismatch preserves the scene and fails the test without executing the
	// modification. Every entry that can mutate the real tree calls this first.
	requireOwnedTree := func(action string) {
		if !realTreeOwnedByThisRun() {
			preserveScene = true
			t.Fatalf("refusing to %s on the P133 real tree %q: the owner marker is not owned by this run", action, realTree)
		}
	}

	// Registered first and runs last: after the revert and the seal-reset
	// cleanups, every non-preserved failure path leaves no real tree behind.
	// Removal requires the owner marker to match this run's content byte for
	// byte, so a scene that does not belong to this run is never touched. A
	// preserved scene or a tree already removed by the test is never touched
	// again.
	t.Cleanup(func() {
		if preserveScene || removedByTest {
			return
		}
		if _, statErr := os.Stat(realTree); errors.Is(statErr, os.ErrNotExist) {
			return
		}
		if !realTreeOwnedByThisRun() {
			preserveScene = true
			return
		}
		if err := os.RemoveAll(realTree); err != nil {
			t.Errorf("remove the P133 real tree %q at cleanup: %v", realTree, err)
		}
	})

	// Create the per-run output directory exclusively: an existing run directory
	// is preserved and never deleted or reused.
	if err := os.MkdirAll(baseOutDir, 0o755); err != nil {
		t.Fatalf("create the P133 admission base output directory %q: %v", baseOutDir, err)
	}
	if err := os.Mkdir(outDir, 0o755); err != nil {
		if errors.Is(err, os.ErrExist) {
			t.Fatalf("refusing to start the P133 admission proof leg: the per-run output directory %q already exists and is preserved for inspection", outDir)
		}
		t.Fatalf("create the P133 admission output directory %q: %v", outDir, err)
	}

	for _, dir := range []string{policyDirectory, workspace, control, stateDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("create the P133 real-tree directory %q: %v", dir, err)
		}
	}
	if err := os.WriteFile(artifactPath, []byte("{\"policy\":\"p133-admission\"}\n"), 0o600); err != nil {
		t.Fatalf("write the P133 artifact fixture: %v", err)
	}
	if err := os.WriteFile(anchorPath, []byte("{\"anchor\":\"p133-admission\"}\n"), 0o600); err != nil {
		t.Fatalf("write the P133 anchor fixture: %v", err)
	}

	// Seal the three tree levels so the dedicated subject cannot write anything
	// before provisioning. The local seal helper mirrors
	// identityTestSealDirectoryForDedicatedSubject, but its cleanup is guarded by
	// preserveScene: a failed revert that preserves the scene must keep the ACLs
	// untouched instead of letting icacls /reset erase the evidence. On every
	// non-preserved path the reset still runs while the directory exists.
	sealDirectoryForDedicatedSubject := func(t *testing.T, path, operatorSID string) {
		t.Helper()
		requireOwnedTree("seal the directory ACLs")
		identityTestRunICACLS(t, path,
			"/inheritance:r",
			"/grant:r",
			"*"+identityTestBuiltinAdministratorsSS+":(OI)(CI)F",
			"*"+identityTestBuiltinSystemSID+":(OI)(CI)F",
			"*"+identityTestRestrictedEveryoneSID+":(OI)(CI)RX",
			"*"+operatorSID+":(OI)(CI)F",
		)
		t.Cleanup(func() {
			if preserveScene || removedByTest {
				return
			}
			if _, statErr := os.Stat(path); errors.Is(statErr, os.ErrNotExist) {
				return
			}
			if !realTreeOwnedByThisRun() {
				preserveScene = true
				return
			}
			identityTestCleanupResetACL(t, path)
		})
	}
	sealDirectoryForDedicatedSubject(t, realTree, operatorSID)
	sealDirectoryForDedicatedSubject(t, runRoot, operatorSID)
	sealDirectoryForDedicatedSubject(t, policyDirectory, operatorSID)

	applyArgs := []string{"-RunRoot", runRoot, "-SubjectSid", shape.userSID, "-BaseDir", stateDir}
	revertArgs := []string{"-RunRoot", runRoot, "-SubjectSid", shape.userSID, "-BaseDir", stateDir}

	// Failure-path restore: if anything fails while the tree may still be
	// provisioned, restore the baseline; if the revert itself fails, keep the
	// scene and report it. A tree whose owner marker does not match this run is
	// never reverted and the scene is preserved untouched.
	t.Cleanup(func() {
		if removedByTest || !provisioned || preserveScene {
			return
		}
		if _, statErr := os.Stat(filepath.Join(stateDir, "baseline.json")); statErr != nil {
			return
		}
		if !realTreeOwnedByThisRun() {
			preserveScene = true
			return
		}
		code, output, runErr := p133RunPowerShell(scriptDir, "revert-policy-acl.ps1", revertArgs)
		if runErr != nil || code != 0 {
			preserveScene = true
			t.Errorf("the P133 automatic revert failed; the scene is preserved at %q (exit=%d err=%v): %s",
				realTree, code, runErr, strings.TrimSpace(output))
			return
		}
		// The deletion is left to the outermost cleanup after the seal resets.
		provisioned = false
	})

	runApply := func() {
		t.Helper()
		requireOwnedTree("run apply-policy-acl.ps1")
		provisioned = true
		code, output, runErr := p133RunPowerShell(scriptDir, "apply-policy-acl.ps1", applyArgs)
		if runErr != nil || code != 0 {
			t.Fatalf("apply-policy-acl.ps1 must succeed (exit %d err=%v): %s", code, runErr, strings.TrimSpace(output))
		}
		var result p116ApplyResult
		p116ReadJSON(t, filepath.Join(stateDir, "apply-result.json"), &result)
		if !result.Ok {
			t.Fatalf("apply reported failure: %s", result.Error)
		}
	}
	runRevert := func() {
		t.Helper()
		requireOwnedTree("run revert-policy-acl.ps1")
		code, output, runErr := p133RunPowerShell(scriptDir, "revert-policy-acl.ps1", revertArgs)
		if runErr != nil || code != 0 {
			preserveScene = true
			t.Fatalf("revert-policy-acl.ps1 must succeed and preserve zero difference (exit %d err=%v): %s",
				code, runErr, strings.TrimSpace(output))
		}
		provisioned = false
	}

	if len(installSourceDirectoryMutationRights) != 7 || len(installSourceFileMutationRights) != 7 {
		t.Fatalf("the mutation right tables must carry 7 rights each, got dir=%d file=%d",
			len(installSourceDirectoryMutationRights), len(installSourceFileMutationRights))
	}
	slotResults := []p133AdmissionProofSlot{
		{Role: "parent directory", Path: runRoot, Kind: "dir", RightsProbed: len(installSourceDirectoryMutationRights), Granted: 0},
		{Role: "policy directory", Path: policyDirectory, Kind: "dir", RightsProbed: len(installSourceDirectoryMutationRights), Granted: 0},
		{Role: "artifact", Path: artifactPath, Kind: "file", RightsProbed: len(installSourceFileMutationRights), Granted: 0},
		{Role: "anchor", Path: anchorPath, Kind: "file", RightsProbed: len(installSourceFileMutationRights), Granted: 0},
	}

	// Step 1: apply, then apply again for idempotence. The static four-slot deny
	// matrix is asserted after each apply and the explicit DACL snapshot must be
	// identical before and after the second apply.
	runApply()
	p133AssertSlotDenyMatrix(t, scriptDir, shape.userSID, slotResults)
	daclBefore := p133SlotExplicitDaclSnapshot(t, scriptDir, slotResults)
	runApply()
	p133AssertSlotDenyMatrix(t, scriptDir, shape.userSID, slotResults)
	daclAfter := p133SlotExplicitDaclSnapshot(t, scriptDir, slotResults)
	if daclBefore != daclAfter {
		t.Fatalf("the second apply must not change any explicit slot DACL:\nbefore:\n%s\nafter:\n%s", daclBefore, daclAfter)
	}
	var replayed p116ApplyResult
	p116ReadJSON(t, filepath.Join(stateDir, "apply-result.json"), &replayed)
	if !replayed.Ok {
		t.Fatalf("the second apply reported failure: %s", replayed.Error)
	}
	if len(replayed.Actions) == 0 {
		t.Fatal("the second apply must report its slot actions")
	}
	for _, action := range replayed.Actions {
		if action.Action != "unchanged" {
			t.Fatalf("the second apply must be a no-op; the %s slot was %s", action.Role, action.Action)
		}
	}
	// Keep the idempotent second-apply result as evidence before later applies
	// overwrite apply-result.json.
	p133CopyFile(t, filepath.Join(stateDir, "apply-result.json"), filepath.Join(outDir, "real-tree", "apply-result-idempotent.json"))

	// Step 2: bind the domain and observe it with the production dedicated token.
	policy, policyID, parent, parentID := identityTestBoundDomain(t, policyDirectory)
	artifact, err := evidence.OpenBoundDirFile(policy, filepath.Base(artifactPath), 1<<20)
	if err != nil {
		t.Fatalf("open the bound artifact through the policy directory: %v", err)
	}
	t.Cleanup(func() { _ = artifact.Close() })
	anchor, err := evidence.OpenBoundDirFile(policy, filepath.Base(anchorPath), 1<<20)
	if err != nil {
		t.Fatalf("open the bound anchor through the policy directory: %v", err)
	}
	t.Cleanup(func() { _ = anchor.Close() })
	files := []ManagedPolicyDomainBoundFile{
		{Path: artifactPath, Role: managedPolicyDomainArtifactRole, Bound: artifact},
		{Path: anchorPath, Role: managedPolicyDomainAnchorRole, Bound: anchor},
	}
	tokenHandle := syscall.Handle(token)

	identityDigest, identityErr := VerifyManagedIdentityWriteGuardHandles(policy, policyID, parent, parentID, files, spec, tokenHandle)
	if identityErr != nil {
		t.Fatalf("the :1 identity-domain observation must accept the provisioned domain, got %v", identityErr)
	}
	if !evidence.ValidHash(identityDigest) {
		t.Fatalf("the :1 observation must carry a valid hash digest, got %q", identityDigest)
	}
	fourSlotDigest, fourSlotErr := VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(policy, policyID, parent, parentID, files, spec, tokenHandle)
	if fourSlotErr != nil {
		t.Fatalf("the four-slot observation must accept the provisioned domain, got %v", fourSlotErr)
	}
	if !evidence.ValidHash(fourSlotDigest) {
		t.Fatalf("the four-slot observation must carry a valid hash digest, got %q", fourSlotDigest)
	}
	if identityDigest == fourSlotDigest {
		t.Fatal("the :1 identity-domain and :2 four-slot digests must never compare equal")
	}

	// Step 3: write the valid admission proof (UTF-8 without BOM + LF, no secrets).
	proof := p133AdmissionProofRecord{
		SchemaVersion:        p133AdmissionSchemaVer,
		TakenAtUtc:           time.Now().UTC().Format(time.RFC3339),
		SubjectAccount:       accountName,
		SubjectSid:           shape.userSID,
		Kind:                 "dedicated",
		RunRoot:              runRoot,
		IdentityDomainDigest: identityDigest,
		FourSlotDomainDigest: fourSlotDigest,
		SlotResults:          slotResults,
		TokenBinding:         p133AdmissionProofBinding{Source: "proofrail/agent-runner", AccountMatchesSpec: true, Elevated: true},
		Refusal:              false,
	}
	proofPath := filepath.Join(outDir, "admission-proof.json")
	proofDigest := p133WriteProofAndCaptureDigest(t, proofPath, proof)

	// Step 4: refusal legs. Every injection must turn both observations into
	// ErrManagedAgentPolicyWriteProof with non-empty valid digests; the refusal
	// record can never be installed as admission state.
	verifyRefusal := func(label, wantSlot string) (string, string) {
		t.Helper()
		refusedFourDigest, refusedFourErr := VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(policy, policyID, parent, parentID, files, spec, tokenHandle)
		if !errors.Is(refusedFourErr, ErrManagedAgentPolicyWriteProof) {
			t.Fatalf("%s: the four-slot observation must refuse with ErrManagedAgentPolicyWriteProof, got %v", label, refusedFourErr)
		}
		if refusedFourDigest == "" || !evidence.ValidHash(refusedFourDigest) {
			t.Fatalf("%s: the four-slot refusal must carry a valid non-empty digest, got %q", label, refusedFourDigest)
		}
		if wantSlot != "" {
			identityTestRequireMutationRefusal(t, refusedFourErr, wantSlot)
		}
		refusedIdentityDigest, refusedIdentityErr := VerifyManagedIdentityWriteGuardHandles(policy, policyID, parent, parentID, files, spec, tokenHandle)
		if !errors.Is(refusedIdentityErr, ErrManagedAgentPolicyWriteProof) {
			t.Fatalf("%s: the :1 identity-domain observation must refuse with ErrManagedAgentPolicyWriteProof, got %v", label, refusedIdentityErr)
		}
		if refusedIdentityDigest == "" || !evidence.ValidHash(refusedIdentityDigest) {
			t.Fatalf("%s: the :1 refusal must carry a valid non-empty digest, got %q", label, refusedIdentityDigest)
		}
		if wantSlot != "" {
			identityTestRequireMutationRefusal(t, refusedIdentityErr, wantSlot)
		}
		if refusedIdentityDigest == refusedFourDigest {
			t.Fatalf("%s: the :1 and :2 refusal digests must differ", label)
		}
		return refusedIdentityDigest, refusedFourDigest
	}
	requireScriptRejectsRefusalProof := func(refusalPath string) {
		t.Helper()
		witnessPath := filepath.Join(t.TempDir(), "refusal-witness.json")
		p133WriteAdmissionWitness(t, refusalPath, witnessPath)
		missingState := filepath.Join(t.TempDir(), "refused-state.json")
		code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", refusalPath, "-WitnessPath", witnessPath, "-StatePath", missingState})
		if runErr != nil {
			t.Fatalf("run Set-P133AdmissionState.ps1 against a refusal proof: %v", runErr)
		}
		if code == 0 {
			t.Fatalf("Set-P133AdmissionState.ps1 must reject the refusal proof, exit 0 output: %s", strings.TrimSpace(output))
		}
		p133RequireRefusalProofError(t, output)
		if _, statErr := os.Stat(missingState); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("a rejected refusal proof must not create the state file, stat error = %v", statErr)
		}
		sentinelState := filepath.Join(t.TempDir(), "existing-state.json")
		const sentinelContent = "sentinel-not-a-valid-state\n"
		if err := os.WriteFile(sentinelState, []byte(sentinelContent), 0o600); err != nil {
			t.Fatalf("write the sentinel state file: %v", err)
		}
		code, output, runErr = p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", refusalPath, "-WitnessPath", witnessPath, "-StatePath", sentinelState})
		if runErr != nil {
			t.Fatalf("run Set-P133AdmissionState.ps1 against a refusal proof and an existing state: %v", runErr)
		}
		if code == 0 {
			t.Fatalf("Set-P133AdmissionState.ps1 must reject the refusal proof over an existing state, exit 0 output: %s", strings.TrimSpace(output))
		}
		p133RequireRefusalProofError(t, output)
		after, readErr := os.ReadFile(sentinelState)
		if readErr != nil {
			t.Fatalf("read the sentinel state file after the rejected write: %v", readErr)
		}
		if string(after) != sentinelContent {
			t.Fatal("a rejected refusal proof must not rewrite an existing state file")
		}
	}
	writeRefusal := func(name, identityRefusalDigest, fourSlotRefusalDigest string) string {
		t.Helper()
		record := proof
		record.TakenAtUtc = time.Now().UTC().Format(time.RFC3339)
		record.IdentityDomainDigest = identityRefusalDigest
		record.FourSlotDomainDigest = fourSlotRefusalDigest
		record.Refusal = true
		path := filepath.Join(outDir, name)
		p133WriteJSONFile(t, path, record)
		return path
	}

	// Leg 1: the P116 3b competing-grant shape on all four slots.
	requireOwnedTree("inject the leg 1 competing grants")
	identityTestRunICACLS(t, runRoot, "/grant", "*"+shape.userSID+":(OI)(CI)M")
	identityTestRunICACLS(t, policyDirectory, "/grant", "*"+shape.userSID+":(OI)(CI)M")
	identityTestRunICACLS(t, artifactPath, "/grant", "*"+shape.userSID+":M")
	identityTestRunICACLS(t, anchorPath, "/grant", "*"+shape.userSID+":M")
	leg1IdentityDigest, leg1FourDigest := verifyRefusal("competing grant on four slots", "policy directory")
	leg1RefusalPath := writeRefusal("refusal-four-slot-grant.json", leg1IdentityDigest, leg1FourDigest)
	requireScriptRejectsRefusalProof(leg1RefusalPath)

	// Restore the baseline, then re-apply for leg 2.
	runRevert()
	runApply()

	// Leg 2: break the artifact inheritance, remove its deny and grant Modify so
	// the single variable (the artifact slot) is writable.
	requireOwnedTree("inject the leg 2 artifact mutation")
	identityTestRunICACLS(t, artifactPath, "/inheritance:r", "/remove:d", "*"+shape.userSID, "/grant", "*"+shape.userSID+":M")
	leg2IdentityDigest, leg2FourDigest := verifyRefusal("artifact deny removed", "artifact")
	leg2RefusalPath := writeRefusal("refusal-artifact-deny-removed.json", leg2IdentityDigest, leg2FourDigest)
	requireScriptRejectsRefusalProof(leg2RefusalPath)

	// Restore baseline, re-apply, then perform the final revert.
	runRevert()
	runApply()
	runRevert()

	// Step 5: the final revert must be the exact inverse.
	var finalRevert p116RevertResult
	p116ReadJSON(t, filepath.Join(stateDir, "revert-result.json"), &finalRevert)
	if !finalRevert.Ok || len(finalRevert.FailureLines) != 0 {
		t.Fatalf("the final revert must report zero difference, ok=%t failureLines=%v error=%s",
			finalRevert.Ok, finalRevert.FailureLines, finalRevert.Error)
	}
	if len(finalRevert.DiffLines) != 0 {
		t.Fatalf("the final revert must produce no diff line, got %v", finalRevert.DiffLines)
	}
	diffRaw, err := os.ReadFile(filepath.Join(stateDir, "revert-diff.txt"))
	if err != nil {
		t.Fatalf("read revert-diff.txt: %v", err)
	}
	diffLines := strings.Split(strings.ReplaceAll(string(diffRaw), "\r\n", "\n"), "\n")
	if len(diffLines) == 0 || diffLines[0] != "restoral: zero-difference" {
		t.Fatalf("the revert diff must start with restoral: zero-difference, got %q", string(diffRaw))
	}

	// Step 6: residue classes. ACE residue is checked mechanically before the
	// tree is removed; the account class is measured mechanically against the
	// local SAM; directory residue is asserted after the removal; temporary files
	// are compared to the declared output list.
	acePaths := []string{runRoot, policyDirectory, artifactPath, anchorPath, workspace, control}
	explicitDenyCount := p133CountExplicitDenyAces(t, scriptDir, shape.userSID, acePaths)
	if explicitDenyCount != 0 {
		t.Fatalf("after the exact revert the subject must carry zero explicit deny ACEs, got %d", explicitDenyCount)
	}
	testAccountsPresent, dedicatedAccountPresent := p133ReadLocalAccountResidue(t, accountName)
	if testAccountsPresent != 0 {
		t.Fatalf("the local account database must carry zero pfrail_t_* test accounts, got %d", testAccountsPresent)
	}
	if !dedicatedAccountPresent {
		t.Fatal("the real dedicated account must still exist after the admission proof leg")
	}

	copyDir := filepath.Join(outDir, "real-tree")
	if err := os.MkdirAll(copyDir, 0o755); err != nil {
		t.Fatalf("create the P133 evidence copy directory: %v", err)
	}
	for _, name := range []string{"baseline.json", "apply-result.json", "revert-result.json", "revert-diff.txt"} {
		p133CopyFile(t, filepath.Join(stateDir, name), filepath.Join(copyDir, name))
	}

	// Release the open bound handles before removing the real tree.
	_ = artifact.Close()
	_ = anchor.Close()
	_ = policy.Close()
	_ = parent.Close()

	if !realTreeOwnedByThisRun() {
		preserveScene = true
		t.Fatalf("refusing to remove the P133 real tree %q: the owner marker is not owned by this run", realTree)
	}
	if err := os.RemoveAll(realTree); err != nil {
		t.Fatalf("remove the P133 real tree %q: %v", realTree, err)
	}
	removedByTest = true
	if _, statErr := os.Stat(realTree); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("the P133 real tree must be absent after removal, stat error = %v", statErr)
	}
	if _, statErr := os.Stat(runRoot); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("the P133 run root must be absent after removal, stat error = %v", statErr)
	}

	// The outDir ledger and residue record complete here, before any witness is
	// created: a failure in this block must leave no consumable witness behind.
	declaredOutputs := []string{
		"admission-proof.json",
		"real-tree/apply-result-idempotent.json",
		"real-tree/apply-result.json",
		"real-tree/baseline.json",
		"real-tree/revert-diff.txt",
		"real-tree/revert-result.json",
		"refusal-artifact-deny-removed.json",
		"refusal-four-slot-grant.json",
		"residue.json",
	}
	sort.Strings(declaredOutputs)
	expectedBeforeResidue := make([]string, 0, len(declaredOutputs)-1)
	for _, name := range declaredOutputs {
		if name == "residue.json" {
			continue
		}
		expectedBeforeResidue = append(expectedBeforeResidue, name)
	}
	actualBeforeResidue := p133ListFiles(t, outDir)
	if strings.Join(actualBeforeResidue, "\n") != strings.Join(expectedBeforeResidue, "\n") {
		t.Fatalf("the P133 outputs before residue.json (%v) do not match the declared list (%v)", actualBeforeResidue, expectedBeforeResidue)
	}
	residue := p133ResidueRecord{
		SchemaVersion:              1,
		TakenAtUtc:                 time.Now().UTC().Format(time.RFC3339),
		RealTreeExists:             false,
		RunRootExists:              false,
		ExplicitDenyAcesForSubject: explicitDenyCount,
		AcePathsChecked:            acePaths,
		AccountsCreated:            0,
		AccountMutations:           0,
		DedicatedAccountDeleted:    !dedicatedAccountPresent,
		TestAccountsPresent:        testAccountsPresent,
		DedicatedAccountPresent:    dedicatedAccountPresent,
		TemporaryFilesDeclared:     declaredOutputs,
		TemporaryFilesActual:       declaredOutputs,
	}
	residuePath := filepath.Join(outDir, "residue.json")
	p133WriteJSONFile(t, residuePath, residue)
	actualAfterResidue := p133ListFiles(t, outDir)
	if strings.Join(actualAfterResidue, "\n") != strings.Join(declaredOutputs, "\n") {
		t.Fatalf("the actual P133 output list (%v) does not match the declared list (%v)", actualAfterResidue, declaredOutputs)
	}

	// P146 fix2 M-1: the formal elevated runner selects only this test, so the
	// credential-binding refusal (N-2b) and the second -Set replacement (N-4)
	// are exercised here on temporary state paths before the formal Step 7
	// install. Neither subtest touches the formal %LOCALAPPDATA% state, and a
	// missing alternate local account skips only the N-2b subtest.
	n2bPassed := t.Run("N-2b unbound subject is refused", func(t *testing.T) {
		altAccount, altSID, altOK := p133LocalAccountSubjectMatching(t, "", accountName)
		if altOK {
			if credentialUser, present := p133AgentRunnerCredentialUser(t); present && strings.EqualFold(strings.TrimSpace(credentialUser), altAccount) {
				altOK = false
			}
		}
		if !altOK {
			t.Skipf("N-2b unbound-subject variant skipped: no alternate non-operator local SAM account is available")
		}
		altProof := proof
		altProof.TakenAtUtc = time.Now().UTC().Format(time.RFC3339)
		altProof.SubjectAccount = altAccount
		altProof.SubjectSid = altSID
		altDir := t.TempDir()
		altProofPath := filepath.Join(altDir, "unbound-proof.json")
		altProofDigest := p133WriteProofAndCaptureDigest(t, altProofPath, altProof)
		altWitnessPath := filepath.Join(altDir, "unbound-witness.json")
		p133WriteAdmissionWitnessDigest(t, altProofDigest, altWitnessPath)
		altState := filepath.Join(altDir, "unbound-state.json")
		altCode, altOutput, altErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", altProofPath, "-WitnessPath", altWitnessPath, "-StatePath", altState})
		if altErr != nil {
			t.Fatalf("run -Set with an unbound local subject: %v", altErr)
		}
		p133RequireSetRefusal(t, altCode, altOutput, p133CredentialBindingRefusal, altState)
	})

	n4Passed := t.Run("N-4 second -Set replaces the temporary state", func(t *testing.T) {
		tempDir := t.TempDir()
		tempState := filepath.Join(tempDir, "admission-state.json")
		firstWitnessPath := filepath.Join(tempDir, "first-witness.json")
		p133WriteAdmissionWitnessDigest(t, proofDigest, firstWitnessPath)
		firstCode, firstOutput, firstErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", proofPath, "-WitnessPath", firstWitnessPath, "-StatePath", tempState})
		if firstErr != nil {
			t.Fatalf("run the first temporary -Set: %v", firstErr)
		}
		if firstCode != 0 {
			t.Fatalf("the first temporary -Set must succeed, got exit code %d", firstCode)
		}
		firstResult, firstDecoded := p133TryDecodeScriptOutput(firstOutput)
		if !firstDecoded {
			t.Fatal("the first temporary -Set must print a JSON result object")
		}
		if writtenValue, isBool := firstResult["written"].(bool); !isBool || !writtenValue {
			t.Fatalf("the first temporary -Set must report written=true (written=%t, isBool=%t)", writtenValue, isBool)
		}

		// P146 fix3 M-3: prove the first write actually landed on disk before
		// the second -Set, so a second write that merely creates a missing file
		// cannot satisfy the replacement assertions.
		firstRaw, firstReadErr := os.ReadFile(tempState)
		if firstReadErr != nil {
			t.Fatal("the first temporary -Set must leave a readable state file")
		}
		var firstInstalled p133AdmissionProofRecord
		if err := json.Unmarshal(firstRaw, &firstInstalled); err != nil {
			t.Fatal("the first temporary -Set must leave a decodable state file")
		}
		if firstInstalled.TakenAtUtc != proof.TakenAtUtc {
			t.Fatal("the first temporary -Set must persist the first proof takenAtUtc before the second write")
		}
		if firstInstalled.IdentityDomainDigest != proof.IdentityDomainDigest {
			t.Fatal("the first temporary -Set must persist the first proof identityDomainDigest before the second write")
		}
		if firstInstalled.FourSlotDomainDigest != proof.FourSlotDomainDigest {
			t.Fatal("the first temporary -Set must persist the first proof fourSlotDomainDigest before the second write")
		}

		secondProof := proof
		secondProof.TakenAtUtc = "2026-12-20T11:22:33.1234567Z"
		if secondProof.TakenAtUtc == proof.TakenAtUtc {
			t.Fatal("the second proof timestamp must differ from the first proof timestamp")
		}
		secondProof.IdentityDomainDigest = "sha256:1111111111111111111111111111111111111111111111111111111111111111"
		secondProof.FourSlotDomainDigest = "sha256:2222222222222222222222222222222222222222222222222222222222222222"
		if secondProof.IdentityDomainDigest == secondProof.FourSlotDomainDigest {
			t.Fatal("the second proof domain digests must differ")
		}
		secondProofPath := filepath.Join(tempDir, "second-proof.json")
		secondProofDigest := p133WriteProofAndCaptureDigest(t, secondProofPath, secondProof)
		secondWitnessPath := filepath.Join(tempDir, "second-witness.json")
		p133WriteAdmissionWitnessDigest(t, secondProofDigest, secondWitnessPath)
		secondCode, secondOutput, secondErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", secondProofPath, "-WitnessPath", secondWitnessPath, "-StatePath", tempState})
		if secondErr != nil {
			t.Fatalf("run the second temporary -Set: %v", secondErr)
		}
		if secondCode != 0 {
			t.Fatalf("the second temporary -Set must succeed, got exit code %d", secondCode)
		}
		secondResult, secondDecoded := p133TryDecodeScriptOutput(secondOutput)
		if !secondDecoded {
			t.Fatal("the second temporary -Set must print a JSON result object")
		}
		if writtenValue, isBool := secondResult["written"].(bool); !isBool || !writtenValue {
			t.Fatalf("the second temporary -Set must report written=true (written=%t, isBool=%t)", writtenValue, isBool)
		}
		if residue, globErr := filepath.Glob(filepath.Join(filepath.Dir(tempState), ".agent-runner-admission.*.tmp")); globErr != nil || len(residue) != 0 {
			t.Fatalf("the second temporary -Set must leave no temporary state file (count=%d, globError=%t)", len(residue), globErr != nil)
		}
		installedRaw, readErr := os.ReadFile(tempState)
		if readErr != nil {
			t.Fatalf("read the temporary installed admission state: %v", readErr)
		}
		var installedProof p133AdmissionProofRecord
		if err := json.Unmarshal(installedRaw, &installedProof); err != nil {
			t.Fatalf("decode the temporary installed admission state: %v", err)
		}
		if installedProof.TakenAtUtc != secondProof.TakenAtUtc {
			t.Fatal("the temporary installed state takenAtUtc must equal the second proof value")
		}
		if installedProof.IdentityDomainDigest != secondProof.IdentityDomainDigest {
			t.Fatal("the temporary installed state identityDomainDigest must equal the second proof value")
		}
		if installedProof.FourSlotDomainDigest != secondProof.FourSlotDomainDigest {
			t.Fatal("the temporary installed state fourSlotDomainDigest must equal the second proof value")
		}
		statusCode, statusOutput, statusErr := p133RunAdmissionStateStatus(scriptDir, tempState)
		if statusErr != nil {
			t.Fatalf("run -Status on the temporary state: %v", statusErr)
		}
		if statusCode != 0 {
			t.Fatalf("-Status on the temporary state must succeed, got exit code %d", statusCode)
		}
		statusResult, statusDecoded := p133TryDecodeScriptOutput(statusOutput)
		if !statusDecoded {
			t.Fatal("-Status on the temporary state must print a JSON result object")
		}
		if existsValue, isBool := statusResult["exists"].(bool); !isBool || !existsValue {
			t.Fatalf("-Status on the temporary state must report exists=true (exists=%t, isBool=%t)", existsValue, isBool)
		}
		if validValue, isBool := statusResult["valid"].(bool); !isBool || !validValue {
			t.Fatalf("-Status on the temporary state must report valid=true (valid=%t, isBool=%t)", validValue, isBool)
		}
	})

	// P146 fix3 M-2: a failed temporary-state guard subtest must block the
	// formal Step 7 install. t.Run returns true for a skipped subtest, so an
	// unavailable alternate account (N-2b skip) does not block Step 7.
	if !n2bPassed || !n4Passed {
		t.Fatalf("the formal admission state install is blocked because a temporary-state guard subtest failed (n2bPassed=%t, n4Passed=%t)", n2bPassed, n4Passed)
	}

	// Step 7: only after every check and ledger reconciliation above passed,
	// create the short-lived same-round witness outside outDir and install the
	// formal machine level admission state. The witness is removed as soon as the
	// -Set call returns (success or failure), so a refusal or crash earlier in
	// the leg can never leave a consumable witness. The installed state is
	// declarative persistent state and is intentionally NOT removed.
	setScript := filepath.Join(scriptDir, "Set-P133AdmissionState.ps1")
	if _, statErr := os.Stat(setScript); statErr != nil {
		t.Fatalf("the P133 admission state script is missing: %v", statErr)
	}
	witnessPath := filepath.Join(t.TempDir(), "admission-witness.json")
	p133WriteAdmissionWitnessDigest(t, proofDigest, witnessPath)
	defer func() { _ = os.Remove(witnessPath) }()
	code, output, runErr := p133RunPowerShell(scriptDir, "Set-P133AdmissionState.ps1", []string{"-Set", "-ProofPath", proofPath, "-WitnessPath", witnessPath})
	if removeErr := os.Remove(witnessPath); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
		t.Errorf("remove the temporary admission witness %q: %v", witnessPath, removeErr)
	}
	if runErr != nil || code != 0 {
		t.Fatalf("Set-P133AdmissionState.ps1 -Set must succeed (exit %d err=%v): %s", code, runErr, strings.TrimSpace(output))
	}
	setResult := p133DecodeScriptOutput(t, output)
	if setResult["written"] != true {
		t.Fatalf("the admission state write must report written=true, got %v", setResult)
	}
	code, statusOutput, runErr := p133RunAdmissionStateStatus(scriptDir, "")
	if runErr != nil || code != 0 {
		t.Fatalf("Set-P133AdmissionState.ps1 -Status must succeed after the write (exit %d err=%v): %s", code, runErr, strings.TrimSpace(statusOutput))
	}
	statusResult := p133DecodeScriptOutput(t, statusOutput)
	if statusResult["exists"] != true || statusResult["valid"] != true {
		t.Fatalf("the written admission state must read back as exists=true and valid=true, got %v", statusResult)
	}
	if got, _ := statusResult["subjectAccount"].(string); got != proof.SubjectAccount {
		t.Fatalf("the status subjectAccount = %v, want %q", statusResult["subjectAccount"], proof.SubjectAccount)
	}
	if got, _ := statusResult["subjectSid"].(string); got != proof.SubjectSid {
		t.Fatalf("the status subjectSid = %v, want %q", statusResult["subjectSid"], proof.SubjectSid)
	}
	if got, _ := statusResult["kind"].(string); got != "dedicated" {
		t.Fatalf("the status kind = %v, want dedicated", statusResult["kind"])
	}
	cacheDir, cacheErr := os.UserCacheDir()
	if cacheErr != nil {
		t.Fatalf("resolve the user cache directory: %v", cacheErr)
	}
	expectedStatePath := filepath.Join(cacheDir, "ProofRail", "agent-runner-admission.json")
	if _, statErr := os.Stat(expectedStatePath); statErr != nil {
		t.Fatalf("the formal admission state file %q must exist after -Set: %v", expectedStatePath, statErr)
	}
	if gotPath, ok := statusResult["statePath"].(string); !ok || !p133EqualLongPath(t, gotPath, expectedStatePath) {
		t.Fatalf("the status statePath = %v, want %q", statusResult["statePath"], expectedStatePath)
	}
}
