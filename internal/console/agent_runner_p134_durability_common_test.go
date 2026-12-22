package console

import "github.com/larsonzh/prfrail/internal/adapters"

// agentRunnerRequestCompletionEvidenceProven reports the build-variant
// production evidence state used by the console tests (P134 scheme X). It
// queries the adapters resolver instead of mirroring its answer: only the
// windows && c6slot build carries the request-completion evidence entry, so
// every other build resolves unproven (fail-closed).
func agentRunnerRequestCompletionEvidenceProven(platform string) bool {
	return adapters.PublicationDurabilityFor(platform, "", adapters.RecordClassRequestCompletion) == adapters.PublishDurabilityProven
}
