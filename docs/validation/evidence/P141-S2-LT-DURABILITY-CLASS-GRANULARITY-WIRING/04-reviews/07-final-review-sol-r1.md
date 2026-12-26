# P141 ⑦ 终审报告（r1）

发现 **1 项 High、2 项 Medium、3 项 Low**。未发现当前生产构建有绕过 closure 门入账的路径；阻断项是冻结契约与恢复规则不一致、c6slot console 回归，以及批准的 publisher 负例覆盖缺失。

| 编号 | 级别 | 位置 | 说明 | 建议 |
|---|---|---|---|---|
| H-1 | High | [CN 契约](docs/CONTRACTS.md#L263)、[EN 契约](docs/CONTRACTS_EN.md#L257)、[恢复门](internal/adapters/agent_runner_terminal_publisher.go#L317) | 新增句把「R/C 未证」写成结算前的无条件拒绝。但 Stop 1 采纳的规则是**仅 C 缺失时**要求 R/C proven；C 已存在且绑定匹配时，[旧测试](internal/adapters/agent_runner_terminal_publisher_test.go#L576) 明确要求结算一次并补 closure，本轮实跑通过。两份译本同样遗漏例外；此混合状态当前由测试设值构造，不是已发现的生产旁路。 | 交 Sol 裁定是否重开 A1，双语写明 C 缺失与 C 已存在的区别。不要为迎合措辞改变已裁定的恢复行为，也不要静默改冻结哈希。 |
| M-1 | Medium | [console 聚合探针](internal/console/runtime_agent_e2e_test.go#L530)、[旧拒绝用例](internal/console/runtime_agent_e2e_test.go#L824)、[P83 撤权用例](internal/console/p83_security_findings_test.go#L299) | 旧 AND 返回值守恒，但不能再推出零 spawn。c6slot 下旧拒绝用例实测进入 launcher，在版本预检失败，收到的不是耐久拒绝；即使用有效夹具，旧断言要求 L 槽未提交，也不符合已获准的 intent 发布。P83 仍被同一个探针跳过，未验证这条新可达路径上的撤权行为。 | `internal/console` 是本片冻结范围，先报 Sol 裁定。若获准调整测试，保留默认构建零 spawn 断言；另用合规离线夹具验证 c6slot 的撤权拒绝，以及成功启动后 identity 未证的停止、回收与不重启。不要靠新增 skip 消除失败。 |
| M-2 | Medium | [publisher 夹具](internal/adapters/agent_runner_terminal_publisher_test.go#L14)、[新终局反例](internal/adapters/agent_runner_terminal_publisher_test.go#L1075)、[恢复反例](internal/adapters/agent_runner_terminal_publisher_test.go#L1140) | 两条新串都有逐字断言，完整链也有「不调用 `Settle`」断言。但新终局反例使用手工提级的普通 store，不是 §6.2 要求的真实 c6slot 预建路径；恢复反例只覆盖 C 缺失。若误把 closure 检查移入「C 缺失」分支，现有新臂仍可通过。 | 在无手工提级的 c6slot store 上补新终局、恢复 T-only、恢复 T+C 三臂。逐字断言两条拒绝串，并核对零 `Settle`、槽字节和账本不变、无 closure 文件。 |
| L-1 | Low | [P139 证据注释](internal/adapters/agent_runner_replay_store_c6_evidence.go#L49)、[追溯测试](internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go#L597) | 注释把 632/2312 B 写成包含槽头；归档实测这两项是净载荷，总长分别是 648/2328 B。追溯测试在整文件搜 token，部分 P139 前提可以由 P134 注释代为命中。 | 分开标注净载荷与槽头，并在 P139 注释块内钉住非断电等边界。冻结证据包不动。 |
| L-2 | Low | [闭集注释](internal/adapters/agent_runner_replay_store.go#L44)、[证据表头](internal/adapters/agent_runner_replay_store_c6_evidence.go#L5)、[fix1 后的测试注释](internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go#L665) | `first three` 与列举顺序不符；表头把 Unix **证据解析器**无条目误写成 Unix **store** 拒绝 `RecordRequest`；端到端测试内仍称生产 L/T 在 H-1-A 下未证。代码与断言不受影响。 | 同步这三处注释，明确区分 resolver、store 和旧聚合；保留 P134 冻结注释及 native rig 原文。 |
| L-3 | Low | [resolver 矩阵](internal/adapters/agent_runner_publication_durability_windows_test.go#L46) | 跨类正证据不能放行别类、同类反例能压过正证据，均有断言；但没有断言**异类反例不能否决本类正证据**。现实现先精确匹配三元组，行为正确。 | 补一臂「L 正证据 + T 反例，L 仍 proven」，直接钉住反例的作用域。 |

**行为核对**
- 默认 Windows 证据集为空，五类均未证，四发布点拒绝串与 HEAD 相同。Unix 的五个 store 门均为 proven，旧 AND 仍为 proven；这不等于空证据 resolver 返回 proven。c6slot 只在本实例预建成功、卷满足 P 后提级 R/C 和两 intent；R/C 路径及条目不变，卷不符、未预建和失败重验不放行，identity/closure 无 Windows 生产提级路径。
- 四发布点先处理已有记录的无写重放，再以持锁粒度门拒绝新写。激活后 intent 走既有槽写入器，不因缺槽回落普通写入。零值 store 无放行；未见持锁重入。Publisher 新终局与恢复按 Intent → Closure → R/C 判定，完整链任一门未证就只读重放；C 已存在也不能跳过 closure。直接写 T 不会触碰账本。Stop 1 明确认可 c6slot 从 intent 拒绝转为 closure 拒绝的两条新串，完整链没有第三条新串。
- B7 两处改钉精确：P136 不把 intent 的 `windows, ""` 纳入恒未证，P134 钉住三条目和五类异前提反例。fix1 的降级反例及聚合正例均通过；除旧激活拒绝用例按裁定改钉，未见删除测试、放宽阈值或新增 skip。P83 是原有 skip 未随行为变化更新。
- CN/EN 各仅在两处段尾追加，五名闭集、R2 和附件 C 逐字不动；哈希仍为 `157e0337…` / `c12d31f5…`。ADR-067 记录了裁定；DEV_PLAN 和台账的进度字段仍是起跑口径，宜在 ⑧ 同步。准则、门表、schemas、fixtures、gates、console、sessbridge 和冻结 rig/证据包均无 diff；无 S-G1/S-G8、平台等级或 P135 提升腿解锁声明。

**独立读数**
- ⑦ 快照与 `git diff fd66f08` 逐字节一致：209,285 B，29 个已跟踪文件，`+1231/-283`；`git diff --check` 通过。HEAD 仍是 `fd66f08`，暂存 0，35 个未跟踪文件均属 P141 证据包。本轮未改文件、暂存或提交。
- Windows 默认聚焦：console、adapters 均通过。c6slot adapters 聚焦通过（2.678s）。c6slot console 的 `TestAgentRunnerAssemblyRefusesOnUnprovenDurability` 失败（退出码 1，版本预检退出 2）；`TestAgentRunnerDispatchRereadsRevocationAfterAssembly` 为 **SKIP**。
- `p136native c6slot`、`p139native c6slot` 分别通过仅编译检查；`GOOS=linux go vet` 对 adapters/console 通过。未执行 native 取证矩阵、Unix 运行或 race 验证。

FINAL REVIEW: FINDINGS
