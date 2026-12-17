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

// agentRunnerManagedProvisioningAdmissionInEffect reports whether managed-identity
// ACL provisioning admission is in effect. CONTRACTS.md (A5) requires that after
// ACL provisioning completes, an identity-domain observation with the same bound
// managed token prove every applicable mutation right is denied before it can
// serve as admission evidence. The provisioning and admission-evidence cycle is
// not implemented in this slice, so the prerequisite is structurally false
// (fail-closed) and no non-current identity is admitted.
func agentRunnerManagedProvisioningAdmissionInEffect() bool {
	return false
}

// agentRunnerIdentitySelectionPrerequisites is the evaluated C1 prerequisite set
// for one platform.
type agentRunnerIdentitySelectionPrerequisites struct {
	identityAwareObservationWired bool
	managedProvisioningAdmission  bool
	publicationDurabilityProven   bool
}

// agentRunnerIdentitySelectionPrerequisitesFor evaluates the three C1
// prerequisites for one platform. Prerequisite three resolves the (platform x
// premise) publication durability of the request/completion record class; the
// production evidence set is empty, so it is false.
func agentRunnerIdentitySelectionPrerequisitesFor(platform string) agentRunnerIdentitySelectionPrerequisites {
	return agentRunnerIdentitySelectionPrerequisites{
		identityAwareObservationWired: agentRunnerStep6bIdentityAwareObservationWired(platform),
		managedProvisioningAdmission:  agentRunnerManagedProvisioningAdmissionInEffect(),
		publicationDurabilityProven:   adapters.PublicationDurabilityFor(platform, "", adapters.RecordClassRequestCompletion) == adapters.PublishDurabilityProven,
	}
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
func agentRunnerValidateIdentitySelection(spec guard.ProcessIdentitySpec, platform string) error {
	return agentRunnerValidateIdentitySelectionWithPrerequisites(spec, agentRunnerIdentitySelectionPrerequisitesFor(platform))
}
