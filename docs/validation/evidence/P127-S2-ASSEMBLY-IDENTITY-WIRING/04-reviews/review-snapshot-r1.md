# P127 review snapshot r1 (facts only)
## git status --porcelain -uall
 M docs/t027/REMAINING_SLICES.md
 M docs/t027/REMAINING_SLICES_EN.md
 M internal/adapters/agent_runner_launch_receipt_test.go
 M internal/adapters/agent_runner_pinned_cli.go
 M internal/adapters/agent_runner_policy_write_guard_identity_domain_windows_test.go
 M internal/adapters/agent_runner_policy_write_guard_windows.go
 M internal/adapters/agent_runner_replay_dispatcher_test.go
 M internal/adapters/agent_runner_replay_root_test.go
 M internal/adapters/agent_runner_replay_store.go
 M internal/adapters/agent_runner_replay_store_launches.go
 M internal/adapters/agent_runner_replay_store_terminals.go
 M internal/adapters/agent_runner_replay_store_terminals_test.go
 M internal/adapters/agent_runner_replay_store_test.go
 M internal/adapters/agent_runner_replay_store_unix.go
 M internal/adapters/agent_runner_replay_store_windows.go
 M internal/adapters/agent_runner_terminal_publisher.go
 M internal/adapters/agent_runner_terminal_publisher_test.go
 M internal/console/agent_runner_policy.go
 M internal/console/p85_f01_domain_tester_test.go
 M internal/console/p85_r4_m13_chain_tester_test.go
 M internal/console/p85_t2_frozen_policy_tester_test.go
 M internal/console/runtime_agent.go
 M internal/guard/process.go
 M internal/guard/process_linux.go
 M internal/guard/process_unsupported.go
 M internal/guard/process_windows.go
?? internal/adapters/agent_runner_publication_durability_windows_test.go
?? internal/adapters/p127_identity_token_lease_windows_test.go
?? internal/console/agent_runner_identity_observation.go
?? internal/console/agent_runner_identity_observation_linux.go
?? internal/console/agent_runner_identity_observation_other.go
?? internal/console/agent_runner_identity_observation_windows.go
?? internal/console/agent_runner_identity_selection.go
?? internal/console/agent_runner_identity_selection_test.go
?? internal/console/p127_s2_identity_wiring_test.go
?? internal/guard/p127_managed_token_lease_windows_test.go

## git diff --numstat
17	0	docs/t027/REMAINING_SLICES.md
17	0	docs/t027/REMAINING_SLICES_EN.md
5	5	internal/adapters/agent_runner_launch_receipt_test.go
20	1	internal/adapters/agent_runner_pinned_cli.go
103	0	internal/adapters/agent_runner_policy_write_guard_identity_domain_windows_test.go
61	3	internal/adapters/agent_runner_policy_write_guard_windows.go
4	2	internal/adapters/agent_runner_replay_dispatcher_test.go
2	0	internal/adapters/agent_runner_replay_root_test.go
105	9	internal/adapters/agent_runner_replay_store.go
2	2	internal/adapters/agent_runner_replay_store_launches.go
2	2	internal/adapters/agent_runner_replay_store_terminals.go
5	5	internal/adapters/agent_runner_replay_store_terminals_test.go
2	0	internal/adapters/agent_runner_replay_store_test.go
13	0	internal/adapters/agent_runner_replay_store_unix.go
18	1	internal/adapters/agent_runner_replay_store_windows.go
3	3	internal/adapters/agent_runner_terminal_publisher.go
4	4	internal/adapters/agent_runner_terminal_publisher_test.go
144	12	internal/console/agent_runner_policy.go
3	2	internal/console/p85_f01_domain_tester_test.go
2	1	internal/console/p85_r4_m13_chain_tester_test.go
3	2	internal/console/p85_t2_frozen_policy_tester_test.go
40	9	internal/console/runtime_agent.go
37	0	internal/guard/process.go
26	0	internal/guard/process_linux.go
25	0	internal/guard/process_unsupported.go
46	11	internal/guard/process_windows.go

## HEAD
86a49056b44eeb3df7ba86dd28df1d94aa5eebc2
## gate tree (latest)
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=36
TOTAL_FAIL=0
## local validation summary
EXIT=0
EXIT=0
ok  	github.com/larsonzh/prfrail/examples/whois-shadow	1.658s
ok  	github.com/larsonzh/prfrail/internal/adapters	54.545s
ok  	github.com/larsonzh/prfrail/internal/applier	2.343s
ok  	github.com/larsonzh/prfrail/internal/chain	5.161s
ok  	github.com/larsonzh/prfrail/internal/console	35.556s
ok  	github.com/larsonzh/prfrail/internal/evidence	7.228s
ok  	github.com/larsonzh/prfrail/internal/gates	8.588s
ok  	github.com/larsonzh/prfrail/internal/guard	15.156s
ok  	github.com/larsonzh/prfrail/internal/release	17.524s
ok  	github.com/larsonzh/prfrail/internal/repair	2.647s
ok  	github.com/larsonzh/prfrail/internal/snapshot	4.421s
ok  	github.com/larsonzh/prfrail/internal/taskdef	2.710s
ok  	github.com/larsonzh/prfrail/internal/tickets	7.166s
ok  	github.com/larsonzh/prfrail/tools/agent-probe/enforcement-proxy	3.637s
ok  	github.com/larsonzh/prfrail/tools/agent-stub	9.129s
EXIT=0
EXIT=0
EXIT=0
EXIT=0
== gate selftest ==
GATES SELFTEST (in-process; fixtures under tools/gates/testdata/)
ok   T51 the selftest ctx and lib/ctx agree on changedMarkdown (no local re-derivation drift)
SELFTEST: PASS 849/849
