package console

import (
	"errors"
	"fmt"
	"strings"

	"github.com/larsonzh/prfrail/internal/adapters"
	"github.com/larsonzh/prfrail/internal/guard"
)

// ErrAgentRunnerIdentitySelectionRefused is the identifiable sentinel of the
// production identity selection boundary (CONTRACTS.md, C1). Any non-current
// selection is returned with this error when at least one prerequisite is
// missing; the gate never silently downgrades to current.
var ErrAgentRunnerIdentitySelectionRefused = errors.New("AgentRunner identity selection refused")

// agentRunnerIdentitySpecIsCurrent reports whether the identity spec selects the
// operator's current identity (zero kind or explicit current).
func agentRunnerIdentitySpecIsCurrent(spec guard.ProcessIdentitySpec) bool {
	return spec.Kind == "" || spec.Kind == guard.IdentityCurrent
}

// agentRunnerStep6bIdentityAwareObservationWired reports whether Step 6b
// identity-aware observation is wired on the platform. Windows is wired by the
// identity-domain integration; Linux only observes current and therefore refuses
// non-current selection, and every other platform has no observation
// implementation (CONTRACTS.md, identity observation domain).
func agentRunnerStep6bIdentityAwareObservationWired(platform string) bool {
	return platform == "windows"
}

// agentRunnerManagedProvisioningAdmissionInEffect reports whether the
// machine-level managed-identity ACL provisioning admission evidence authorizes
// the selected managed subject on this platform.
//
// P133 (C1-a' + subject binding): on Windows the admission state file is a
// machine-level record that the ACL provisioning discipline is in effect AND that
// an identity-domain (:1) observation with the same bound managed token proved
// every applicable mutation right is denied (CONTRACTS.md A5). It is NOT a
// per-run tree provisioning assertion: per-run re-provisioning/re-observation and
// the production selection enablement shape remain A3/later re-ruling work. The
// state is read and strictly validated only on Windows and only for a non-current
// selection; every missing, invalid or subject-mismatched state is false
// (fail-closed) and no path, SID or content is leaked. Non-Windows platforms are
// structurally false and never read a state file.
func agentRunnerManagedProvisioningAdmissionInEffect(platform string, spec guard.ProcessIdentitySpec) bool {
	if platform != "windows" {
		return false
	}
	return agentRunnerAdmissionStateAuthorizes(spec)
}

// agentRunnerIdentitySelectionPrerequisites is the evaluated C1 prerequisite set
// for one platform.
type agentRunnerIdentitySelectionPrerequisites struct {
	identityAwareObservationWired bool
	managedProvisioningAdmission  bool
	publicationDurabilityProven   bool
}

// agentRunnerIdentitySelectionPrerequisitesFor evaluates the three C1
// prerequisites for one platform and one identity spec. Prerequisite three
// resolves the (platform x premise) publication durability of the
// request/completion record class; the production evidence set is empty except
// the windows && c6slot build, where the P134 request-completion evidence entry
// resolves request-completion proven (launch and terminal stay unproven, no
// extrapolation), so it is false everywhere else.
func agentRunnerIdentitySelectionPrerequisitesFor(platform string, spec guard.ProcessIdentitySpec) agentRunnerIdentitySelectionPrerequisites {
	return agentRunnerIdentitySelectionPrerequisites{
		identityAwareObservationWired: agentRunnerStep6bIdentityAwareObservationWired(platform),
		managedProvisioningAdmission:  agentRunnerManagedProvisioningAdmissionInEffect(platform, spec),
		publicationDurabilityProven:   adapters.PublicationDurabilityFor(platform, "", adapters.RecordClassRequestCompletion) == adapters.PublishDurabilityProven,
	}
}

// agentRunnerIdentitySelectionPrerequisitesForRoot is the root-aware evaluator
// used by production. Prerequisite three is true only when the resolver reports
// the (platform x premise) request-completion evidence proven AND, on Windows,
// the actual target volume of runRoot is verified side-effect-free to satisfy
// premise P (local fixed NTFS) through the adapters volume probe. A missing,
// invalid or non-premise root stays fail-closed (false). Non-Windows platforms
// keep the resolver answer unchanged (the resolver already returns unproven
// there).
func agentRunnerIdentitySelectionPrerequisitesForRoot(platform string, spec guard.ProcessIdentitySpec, runRoot string) agentRunnerIdentitySelectionPrerequisites {
	prerequisites := agentRunnerIdentitySelectionPrerequisitesFor(platform, spec)
	if prerequisites.publicationDurabilityProven && platform == "windows" {
		prerequisites.publicationDurabilityProven = adapters.PublicationDurabilityPremiseSatisfiedForRoot(runRoot)
	}
	return prerequisites
}

// agentRunnerValidateIdentitySelectionWithPrerequisites evaluates the C1 gate
// against an explicit prerequisite set. current (zero value) always passes. A
// non-current selection is refused when any prerequisite is missing; the error
// names every missing prerequisite in a fixed order and never carries argv,
// secrets or paths.
func agentRunnerValidateIdentitySelectionWithPrerequisites(spec guard.ProcessIdentitySpec, prerequisites agentRunnerIdentitySelectionPrerequisites) error {
	if agentRunnerIdentitySpecIsCurrent(spec) {
		// R2-3: the current identity carries no identity options. A current/empty
		// kind that names an account or a SID list is malformed and is refused at
		// the C1 gate instead of being classified as ordinary current and rejected
		// only later by the guard.
		if strings.TrimSpace(spec.Account) != "" || len(spec.DenyOnlySIDs) > 0 || len(spec.RestrictedSIDs) > 0 {
			return fmt.Errorf("%w: the %q identity must not carry an account or SID options (refused at assembly; no run state was created)",
				ErrAgentRunnerIdentitySelectionRefused, spec.Kind)
		}
		return nil
	}
	// C1 kind closed set (P127 r1 finding 6): only restricted and dedicated are
	// selectable managed kinds in S2. The appcontainer kind is named in the contract
	// but stays fail-closed/unobservable, and any unknown kind is refused here -
	// independently of the other prerequisites - so the gate never admits a kind
	// the platform observation cannot bind.
	switch spec.Kind {
	case guard.IdentityRestricted, guard.IdentityDedicated:
	default:
		return fmt.Errorf("%w: identity %q is not a supported managed identity kind in S2 (refused at assembly; no run state was created)",
			ErrAgentRunnerIdentitySelectionRefused, spec.Kind)
	}
	// C1 malformed kind option sets (P133 r1 L-P1): each managed kind carries a
	// closed option vocabulary. A dedicated identity names an account and must
	// not carry restricted/deny-only SID options; a restricted identity derives
	// from the operator and must not carry an account binding. Both are refused
	// here - independently of the prerequisite set - so the gate never admits a
	// malformed selection to the guard lease derivation.
	if spec.Kind == guard.IdentityDedicated && (len(spec.RestrictedSIDs) > 0 || len(spec.DenyOnlySIDs) > 0) {
		return fmt.Errorf("%w: the %q identity must not carry restricted or deny-only SID options (refused at assembly; no run state was created)",
			ErrAgentRunnerIdentitySelectionRefused, spec.Kind)
	}
	if spec.Kind == guard.IdentityRestricted && strings.TrimSpace(spec.Account) != "" {
		return fmt.Errorf("%w: the %q identity must not carry an account binding (refused at assembly; no run state was created)",
			ErrAgentRunnerIdentitySelectionRefused, spec.Kind)
	}
	// C1 dedicated account shape (P133 r1 ⑥ Medium): a dedicated identity names a
	// single local account by its short name. An empty account or an account that
	// carries a domain separator or a UPN suffix would be resolved by the guard
	// lease derivation to a different (or no) subject, so both are refused here -
	// independently of the prerequisite set - before any run state exists.
	if spec.Kind == guard.IdentityDedicated {
		account := strings.TrimSpace(spec.Account)
		if account == "" {
			return fmt.Errorf("%w: the %q identity must name a non-empty local account short name (refused at assembly; no run state was created)",
				ErrAgentRunnerIdentitySelectionRefused, spec.Kind)
		}
		if strings.ContainsAny(account, "\\@") {
			return fmt.Errorf("%w: the %q identity must be a local account short name (no domain separator or UPN suffix) (refused at assembly; no run state was created)",
				ErrAgentRunnerIdentitySelectionRefused, spec.Kind)
		}
	}
	missing := make([]string, 0, 3)
	if !prerequisites.identityAwareObservationWired {
		missing = append(missing, "step 6b identity-aware observation not wired for this platform")
	}
	if !prerequisites.managedProvisioningAdmission {
		missing = append(missing, "managed-identity ACL provisioning admission not proven")
	}
	if !prerequisites.publicationDurabilityProven {
		missing = append(missing, "(platform x premise) publication durability not proven")
	}
	if len(missing) > 0 {
		return fmt.Errorf("%w: identity %q cannot be selected: %s (refused at assembly; no run state was created)",
			ErrAgentRunnerIdentitySelectionRefused, spec.Kind, strings.Join(missing, "; "))
	}
	return nil
}

// agentRunnerValidateIdentitySelection evaluates the production identity
// selection gate. The zero/current identity always passes; a non-current
// selection requires all three C1 prerequisites and is refused fail-closed when
// any is missing. The gate never rewrites the caller's identity spec, so a
// refusal can never silently downgrade to current.
//
// P133 current short-circuit: the current (zero value) identity must not read the
// admission state file and must not evaluate the prerequisite set at all. The
// R2-3 rule (a current/empty kind that carries an account or SID options is
// malformed and refused) lives in the with-prerequisites evaluator and keeps its
// exact behaviour with the empty prerequisite set.
func agentRunnerValidateIdentitySelection(spec guard.ProcessIdentitySpec, platform string) error {
	if agentRunnerIdentitySpecIsCurrent(spec) {
		return agentRunnerValidateIdentitySelectionWithPrerequisites(spec, agentRunnerIdentitySelectionPrerequisites{})
	}
	return agentRunnerValidateIdentitySelectionWithPrerequisites(spec, agentRunnerIdentitySelectionPrerequisitesFor(platform, spec))
}

// agentRunnerValidateIdentitySelectionForRoot is the production root-aware
// identity selection gate. The zero/current identity always passes; a
// non-current selection uses the root-aware prerequisite set, so on Windows
// prerequisite three also requires the actual run root volume to satisfy
// premise P. Refusals keep the same ErrAgentRunnerIdentitySelectionRefused
// sentinel and never rewrite the caller's spec.
func agentRunnerValidateIdentitySelectionForRoot(spec guard.ProcessIdentitySpec, platform string, runRoot string) error {
	if agentRunnerIdentitySpecIsCurrent(spec) {
		return agentRunnerValidateIdentitySelectionWithPrerequisites(spec, agentRunnerIdentitySelectionPrerequisites{})
	}
	return agentRunnerValidateIdentitySelectionWithPrerequisites(spec, agentRunnerIdentitySelectionPrerequisitesForRoot(platform, spec, runRoot))
}
