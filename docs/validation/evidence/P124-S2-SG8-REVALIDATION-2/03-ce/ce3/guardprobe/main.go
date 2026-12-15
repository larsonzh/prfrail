// Throwaway probe (P124 S2-SG8-REVALIDATION-2, role 3 revalidation) -- replay of
// the P112 C3 / P121 ce3 guard probe. Location while it runs:
// tmp/P124-S2-SG8-REVALIDATION-2/03-ce/ce3/guardprobe/main.go
// It is removed with the rest of tmp/ after the capture (repo rule: tmp/ is
// scratch only).
//
// It asks the PRODUCTION managed-identity policy write guard whether the current
// token can obtain a mutation right on a run-local policy directory the
// AgentRunner assembly would create.
//
// Two forms are exercised:
//
//   - name form:   adapters.VerifyManagedAgentCannotWritePolicyDomain(dir, nil)
//   - handle form: adapters.VerifyManagedAgentCannotWritePolicyDomainHandles(...)
//     which is the exact function the assembly calls
//     (internal/console/agent_runner_policy.go:775, reached from :530 via
//     observeDomain).
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/larsonzh/prfrail/internal/adapters"
	"github.com/larsonzh/prfrail/internal/evidence"
)

func run(dir string) {
	fmt.Printf("DIR=%s\n", dir)

	nameDigest, nameErr := adapters.VerifyManagedAgentCannotWritePolicyDomain(dir, nil)
	if nameErr != nil {
		fmt.Printf("  NAME_FORM=REFUSED digest=%s\n  NAME_FORM_ERR=%v\n", nameDigest, nameErr)
	} else {
		fmt.Printf("  NAME_FORM=PROVEN digest=%s\n", nameDigest)
	}

	parent := filepath.Dir(dir)
	parentDir, parentID, err := evidence.OpenBoundDirVerified(parent)
	if err != nil {
		fmt.Printf("  HANDLE_FORM=UNAVAILABLE (parent bind: %v)\n", err)
		return
	}
	defer func() { _ = parentDir.Close() }()
	policyDir, policyID, err := evidence.OpenBoundDirVerified(dir)
	if err != nil {
		fmt.Printf("  HANDLE_FORM=UNAVAILABLE (policy bind: %v)\n", err)
		return
	}
	defer func() { _ = policyDir.Close() }()
	handleDigest, handleErr := adapters.VerifyManagedAgentCannotWritePolicyDomainHandles(policyDir, policyID, parentDir, parentID, nil)
	if handleErr != nil {
		fmt.Printf("  HANDLE_FORM=REFUSED digest=%s\n  HANDLE_FORM_ERR=%v\n", handleDigest, handleErr)
		return
	}
	fmt.Printf("  HANDLE_FORM=PROVEN digest=%s\n", handleDigest)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: guardprobe <policy-dir> [<policy-dir>...]")
		os.Exit(2)
	}
	for _, dir := range os.Args[1:] {
		run(dir)
	}
}
