# P127 input-list

All items are read-only references; disk text is authoritative, line numbers are locating hints only.

1. P126 report: `docs/validation/s2-identity-observation-durability-protocol{,_EN}.md` §7.3 (3 High + 2 suggestions) / §19 (project proposal)
2. P124 report: `docs/validation/s2-sg8-revalidation-2{,_EN}.md` §7 (three unlock-path gaps)
3. CONTRACTS current sections: `docs/CONTRACTS{,_EN}.md` :231 (identity observation domain integration tri-state), :235 (identity observation domain :1), :237 (ACL provisioning discipline), :239 (production selection surface boundary C1), :241 (replay store + C6 decision path), :243 (Windows durability tri-state + upgrade path), :247 (prebuild lifecycle)
4. Precedents: P120 identity evidence `docs/validation/s2-identity-evidence{,_EN}.md`; P111 argv implementation `docs/validation/s2-argv-evidence{,_EN}.md`; B3b conclusion ledger `docs/validation/t027-b3b-durability.md` §4
5. v107 snapshot `docs/t027/CHECKLIST_v107{,_EN}.md` §4/§6; ledger `docs/t027/REMAINING_SLICES{,_EN}.md` P126 section
6. ADR background `docs/ADR_REGISTER{,_EN}.md` (ADR-044/045/049/051/052)
7. Directive `docs/DELIVERY_DIRECTIVE.md` §2.2 / §2.4 / §5.2 / §7.5 / §7.7 / §12.1 / §13.1.8
8. Code anchor points (disk-verified): `internal/console/cli.go` (AgentCLI options, no Identity), `internal/console/agent_runner_policy.go` (observeDomain current wrapper; reverify managed write proof), `internal/adapters/agent_runner_policy_write_guard_windows.go` (`VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity`), `internal/adapters/agent_runner_replay_store_windows.go` (`replayStorePublicationDurability` = unproven), `internal/adapters/agent_runner_replay_store_c6_*.go`, `internal/console/p123_s2_identity_wiring_test.go`, `internal/adapters/agent_runner_policy_write_guard_identity_*_windows_test.go`
