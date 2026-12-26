# P142 ⑦ 终审报告（r1）

只读复核后，判定式仍为 **false：P1 真、P2 假、P3 假**。Step 6b 已通过，七项中的 ② R-1 仍不可执行，足以确认推翻条件④在本系列复验中首命中：**断言推翻，S-G8 维持 blocked，不宣称解锁 S-G1 或 S-G8**。事实结论不变，但守恒判据和登记范围存在须整改的问题，本轮不放行。

| 编号 | 级别 | 位置 | 说明 | 建议 |
|---|---|---|---|---|
| H-1 | High | [③ 守恒反例](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-verify/03-fact-check-report.md#L60)、[P114 原判据](docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md#L69)、[CONTRACTS](docs/CONTRACTS.md#L235) | 把本次成功派发写成原「零 dispatch」子句失效，改变了守恒判据。本次是受保护域观测通过后的派发，不是授予 mutation right 后的派发。缺特权拒绝和 spawn 后 identity 发布拒绝也不能代替该负例。 | 保留「受保护域任一 mutation right 获授 ⇒ REFUSED、零 dispatch」；区分历史 restricted 负例、本次 dedicated 正向派发、未新增的同条件负例。不改契约或原始方案。 |
| H-2 | High | [OB-167 中文](docs/DELIVERY_DIRECTIVE.md#L1319)、[OB-167 英文](docs/DELIVERY_DIRECTIVE_EN.md#L1319) | 两版均另点名 `SeIncreaseQuotaPrivilege`。虽明确它只是既有观测、并非第二项闭环，仍超出本轮「OB-167 只写 `SeAssignPrimaryTokenPrivilege`」的字面硬边界。 | 双语删除该旁注，保留四要素、闭集状态及其余特权不作闭环宣称；原始观测留在转录件。 |
| M-1 | Medium | [③ 条件④](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-verify/03-fact-check-report.md#L64)、[P114 四条件](docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md#L70) | 将「未通过」与「不可执行」并列为条件④的依据；P114 原文只取不可执行。③ 的复核表也只记录了④。 | 用 ② R-1 作为④的充分依据，把其余结果留在 P3；在报告对补齐①至③各自未命中的依据。 |
| M-2 | Medium | [③ 端到端项](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-verify/03-fact-check-report.md#L35)、[C2 可执行文件](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/03-transcript-20261226.txt#L443) | C2 是生产装配路径对离线 `agent-stub.exe` 的真实派发，不是 P108 所要求的真实 host-auth 候选端到端。未显式区分二者，容易把机制实证误读为候选实测。 | 保留③不通过，明确本次 stub 运行止于 launch-identity 拒绝，真实 host-auth 候选未验，未到达 terminal-closure。 |
| M-3 | Medium | [③ Step 6b](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-verify/03-fact-check-report.md#L29)、[引擎](internal/chain/engine.go#L427)、[发布顺序](internal/adapters/agent_runner_replay_dispatcher.go#L306)、[转录 §9](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/03-transcript-20261226.txt#L460) | ③ 把整段 `PENDING→RUNNING→FAILED` 放在 spawn 后；转录又写成先 spawn 后 receipt。代码顺序是先 `RUNNING`，再发布 launch-intent，随后 spawn；identity 拒绝并回收后才转 `FAILED`。 | 修正③及派生说明，在⑧a 残余披露转录顺序错误，保留原件字节。 |
| M-4 | Medium | [中文台账状态](docs/t027/REMAINING_SLICES.md#L3687)、[英文台账状态](docs/t027/REMAINING_SLICES_EN.md#L3674) | DEV_PLAN 已写停点 1 已裁定、进行中，但台账当前状态仍写待用户裁定，同段又已有裁定原文。 | 先同步为已裁定、进行中；⑧b 再按实况登记完成态，不提前标完成。 |
| L-1 | Low | [③ 对比门佐证](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-verify/03-fact-check-report.md#L51) | 「若门拒绝，run-root 无任何产物」过强。转录 §8 明写 C2 前已预置目录和两个账本。 | 改为不认领本轮 permit、不产生本轮新派发工件。⑥「部分，不判通过」不变。 |
| L-2 | Low | [执行自由度 F-11](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/freedom-list.md#L17) | 起跑件仍将按 OB-37 登记写成合规做法。它是历史材料，但未注明该口径已被停点 1 替代。 | 保留起跑原文，在归档说明指向裁定与 ADR-068，不把旧口径带入最终回执。 |
| L-3 | Low | [⑥ r2 哈希说明](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/06-independent-scan-r2.md#L12) | 正确哈希之前仍留有以 `CBV?` 结尾的误串，并称期望与实测均为该值。③ 的 A2 已修正，此处是另一处转述错误。 | 归档时注明勘误，只把正确的 64 字符值用于核对。 |
| L-4 | Low | [输入包测试读数](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/05-input-package.md#L75) | 默认和 `c6slot` 两份实际输出各有 15 个 `ok`、4 个 `[no test files]`，不是所记的 5 个无测试包。 | 最终报告按日志记数；不改变测试包均通过的结论。 |

**行为/一致性核对**
- **P1 真。** 亲读 [旗标声明](internal/console/cli.go#L350)、[装配透传](internal/console/cli.go#L806)、[租约与派生](internal/console/runtime_agent.go#L323)、[C2 argv](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/03-transcript-20261226.txt#L453) 和 [冻结锚](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/policy-anchor.json#L1)。`dedicated`、身份观测摘要、`creation` 和实际选择相符。删除身份透传会使 [装配测试](internal/console/cli_agent_identity_test.go#L259) 的 C1 拒绝断言失效。
- **P2 假。** ACL apply 五项校验为真，revert 为 `zero-difference`。受保护域零获授、返回 nil 由冻结代码与已落锚推得，不是独立的新逐权读数。permit 已认领，R 与 launch-intent 有载荷，PID 为 `3060`，但未发布 launch-identity，且没有新的 S1 同身份复测。`managed-process.identity.json` 不能替代 replay 身份发布记录。
- **P3 假。** ①沿用 P124 的可用性读数；② R-1 不可执行；③本次 stub 链以 FAILED 终局，真实 host-auth 未验；④仅看到空和非空，未做三态注入；⑤可解码但未结算；⑥部分；⑦无负例注入，回收不算注入。⑥ 的 [对比门](internal/console/runtime_agent.go#L276) 先于认领，C2 实际 argv 与声明相符；[生成器](tmp/P135-S2-REAL-DISPATCH-PILOT/gen/main.go#L225) 用离线声明填入矩阵，不能证明真实候选的控制效果。方案书「未执行」与③「部分」的差异已披露。
- **四反例、四条件。** 反例①按原条件保留，历史 restricted 负例不冒充本次 dedicated 实测；②现有拒绝和不回落证据成立；③沿用 P124 同实例确定性、拒因恒同，不把跨实例摘要当作应恒等；④无 Windows/Linux 等价外推。推翻条件①未见回落操作员令牌，②未见以操作员令牌观测却返回 nil，③未见 ACL 供给后归因不可复现的 REFUSED；④由 Step 6b 与 R-1 首命中。[中](docs/validation/s1-exit.md#L52)、[英](docs/validation/s1-exit_EN.md#L52)门表均为既有 `BLOCKED`，无独立 S-G8 门表项；即使三因子全真也仅可重评。
- **整改与收口。** 案 B 的中英 §1.2 与草案一致。ADR-068 与台账两处额度句已按 M 档 `1+2` 修正，不构成额度例外、不按 OB-37 登记、不得作先例；DEV_PLAN 原问题和③ A2 哈希原问题已闭合。⑤与⑥ r1 的同一 Low 可按原计划交⑧a：在双语残余和清单显式写明 [原 probe](tmp/P135-S2-REAL-DISPATCH-PILOT/probe/main.go) → [保真复制件](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/probe-main.raw.txt)，并引用 [既有 `-text` 规则](.gitattributes#L8)。对账件已登记裁定指定的三处瑕疵；⑧a 仍须在报告对重述并补齐清单和校验表。

**独立读数**
- 本地 `main` 与 `origin/main` 跟踪引用均为 `b660943`。[整改后快照](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-input-changes.diff) 有 60 个文件头，其中 P135 子包有 34 件；未见门表、契约、生产代码、门禁实现、Schema、fixtures 或冻结件路径。中英准则版本仍为 `v1.99`，各仅增加 OB 登记。快照不是实时索引；后置门禁日志记录 `changed=61`，⑨应以最终暂存集复核。
- A2 原件与复制件的文本相同，摘要前缀 `sha256:2070d618`、尾段 `187eb6ce`；旧快照的期望 SHA256 多写了 `2A`，现行期望与实测文本同为 `6B601A2A…A2333`。permit 时间为 `12:27:44.2401589Z`，首个状态事件为 `12:27:44.355Z`，末三条分别为 step、task、chain 的 `FAILED`。[终局派生件](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/final-error.json#L7) 的四字段与转录 §9 逐字段一致。
- [后置门禁日志](tmp/P142-S2-SG8-REVALIDATION-3/gate-after-blindfix.txt) 显示五对 numstat 对称：ADR、OB、DEV_PLAN 各 `+1/-0`，INSTALLATION `+3/-0`，台账 `+26/-0`；`unknown=[]`，G6-4、G6-6 通过，唯一失败为待归档的 G8-a，G8-b/c 尚未验证。G4a 排除了证据树，不代表证据包已通过字节检查。两份 Go 测试日志未见失败，SELFTEST 留存 `849/849`；构建、vet 和 contracts 结果以④记录为准，本轮未重跑。
- 只读工具不能打开二进制槽位；`1125 / 815 / 0 / 0`、CRLF、原件 SHA256 和所选 34 件 tmp 原件不变，均引用③的机读与[对账表](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/slot-payloadlen-reconciliation.md#L11)，不是本轮字节重算，也不外推为整个 tmp 目录的独立取证。本轮未修改、提交、推送或重跑探针及提升腿，未操作 gitee。

FINAL REVIEW: FINDINGS
