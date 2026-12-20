以下为 P132 `S2-REAL-DISPATCH-STARTUP` 切片 ① 架构方案书（评估类 docs-only · 低风险 · 探针 0 · 零实现）。行号锚均为定位提示，以磁盘原文为准。

## 方案要点

### 子项 1 生产选择面启用范围

**设计结论**：本片对 `cli.go` 零改动，启用面整体移交 A2/A3。现状实读：`cli.go:721-722` 仅构造 `AgentRunnerCLIOptions{Executable: …}`，无 `Identity` 字段 ⇒ 生产构造保持零值 `current`（ADR-053 a-i；P131 §5.1「装配路径真实使用」子面仍假）。已落地的 C1 门禁 + 管道（`internal/console/agent_runner_identity_selection.go:16` 哨兵、`runtime_agent.go:220` 调用点）即全部启用边界：非 current 选择按三前置（Step 6b 身份感知观测已接入 / ACL 供给纪律生效且准入经身份观测域证明 / 该（平台 × 前提）发布耐久 `proven`）逐项评估、固定顺序拼缺失清单、返回 `ErrAgentRunnerIdentitySelectionRefused`，拒绝先于 Step 0、零足迹、不静默降级、绝不回落 current（P127 §3.1）。本机三前置 真/假/假 ⇒ 任何非 current 恒拒。**命令面/旗标面本片不新增**：ADR-052 ③ 明写不引入 CLI 旗标设计；ADR-053 a-i 选「无旗标」的前提是本机三前置恒假（恒拒绝旗标误导 UX）——该前提在 A2 落地 ②、A3 落地 ③ 后可能改变，启用面形态须在 A2/A3 停点 1 重新裁定，本片只钉边界与验收断言。

**证据锚点**：P127 §3.1/§3.2 C1；`agent_runner_identity_selection.go`、`runtime_agent.go:220`、`cli.go:721-722`；CONTRACTS C1（CN `:239` / EN `:233`）；ADR-052/053；P131 §5.1/§5.6；`agent_runner_identity_selection_test.go`（current 恒过 / 非 current 恒拒 / 缺失前置命名用例）。

**风险**：启用面形态延后 ⇒ A2/A3 起跑须重开 ADR-053 相关面（再裁定不自动成立）；若未来走旗标，须先消解与 ADR-052 ③ 的登记冲突。

### 子项 2 BYOK 供给执行方案

**设计结论**：选型继承 P114 停点 1 裁定 a（A 主：A1 专用本地账户优先、A2 备选；B1 承担 host-auth 腿与加固层；C 仅 Linux 对照；BYOK secret 腿先行）。执行顺序三段式：**① ACL 供给 → ② 准入证明 → ③ 解除 P127 三前置之②**。① = 四槽 deny 矩阵实际施加（成对 apply/revert + 基线）；② = guard 逐槽逐权观测 + `:1` 身份观测域摘要封存，A5 判据 = 目标 SID + 同一绑定受管令牌 + 适用 mutation rights 均被拒绝（因发现 mutation right 判 `REFUSED` 仅作拒绝证据，不作准入证据，CONTRACTS A5 CN `:237`）；③ = ② 结构式转真（以准入证明落盘为准）。注意：③ 解除后 C1 三前置 = 真/真/假 ⇒ 门禁仍拒非 current（前置③ 耐久 `proven` 仍假），② 是必要非充分步骤，不得宣称解锁。P116 资产复用口径四条：**(a)** icacls 合并改写根因——`/grant *SID:M` 对同 SID 显式 deny 为合并改写（目录 `0xD0146→0xC0040`、文件 `0xD0116→0xC0000`）⇒ deny 不假定在被授权改 ACL 主体前存活，enforcement 点 = guard 冻结观测（P117 §2/§7）；**(b)** 四槽 deny 矩阵 + 继承纪律——run root deny 本层无 `(OI)(CI)`、策略目录带 `(OI)(CI)`、制品/锚显式施加、workspace 显式 allow `(OI)(CI)M`，deny 权利集逐项对应 `installSource*MutationRights`（文件 7 权/目录 7 权），不含 traverse/read（P116 01-arch-design §2.1/§2.2）；**(c)** P117/P118 的 DACL 存在性对等判定——revert/verify 以「存在性 + DACL 存在性对等（`RawSecurityDescriptor.DiscretionaryAcl`）+ 显式 DACL」为准、完整描述符差异降级 `rawDiffLines`，不比对完整 SDDL 文本恒等（v112 §三 P118 行）；**(d)** 成对纪律 + 幂等（两次 apply 逐字节同）+ 精确逆（`restoral: zero-difference`）+ 残留零四类（目录/ACE/账户/临时文件）（P116 §5）。验证面：排练树先行 → 实树供给 → 供给错误注入 ⇒ guard 拒；四槽观测 0 rights + digest 非空；BYOK 腿 = 五键 `PRESENT=True` + `ProofRail` `MATCHES>0`（对照 P124 §4 ② 现状全 False/0）；提升腿引用 P124 回传终态口径不重测（2026-12-17：ok=true、三腿 exit 0/0/0、guardA1Pass=7、残留零，P131 §5.5）。

**证据锚点**：P114 §2/§3；P116 01-arch-design §2/§3/§5 与证据包（`diag-sddl.txt` 等）；P117 §2/§7；CONTRACTS A5 CN `:237`；P124 §4 ②；P131 §5.5。

**风险**：A1 账户创建/凭据轮换归 P115 纪律与 c2 夹具，不并入 ACL 成对（P116 §3.1）；本机非提升令牌四特权全缺 ⇒ 提升腿须用户本人执行；deny 主体仅 dedicated SID（restricted 不施加，防连坐操作员，P116 §3.2）。

### 子项 3 真实 dispatch 试点口径

**设计结论**：候选定义——「一个可计量的真实 dispatch」= 受管身份下、单 requestId 端到端闭环且全链证据可解：**① permit 认领**（`Unused→Claimed`，线性化点 = 标记文件 `O_CREATE|O_EXCL`+Sync，CONTRACTS `:184`；Sandbox 检查先于 permit 认领，拒绝不耗额度，`:352-354`）；**② R 发布**（`RecordRequest` 返 `first-dispatch`，launch-intent→identity 二文件协议，无 intent ⇒ 从未 spawn）；**③ completed**（terminal-intent → 结算 → C → terminal-closure 链 + 六枚冻结事实 manifest/diff/log/usage/process-stop/pid-reports 互异、可经 `evidence[2..7]` 重建，`usage.json` 严格 JSON 解码 `UsageComplete=true`，任一缺口 ⇒ uncertain 不得 completed，CONTRACTS A5/A6 `:267-269`）；**④ 计费记录**（`usage.json` 严格解码 + 结算条目内嵌 R/C recordHash 可审计，`ai check` 计量不替代 run 级契约，P125 §3.3）。回滚面：ACL 成对 apply/revert + 基线零差异；回退态 = S1 现拒绝态（安全不降、可用性不变，P122 §6）；run 目录按 requestId 隔离 + 残留零四类；R/C 重放规则（R 终局永不 launch）。**结构性发现**：试点正向面在 Windows 本机受 C1 前置③ 结构式阻断（`PublicationDurabilityFor` 空生产证据集 ⇒ 恒 `unproven`，`agent_runner_replay_store.go:382/:386-387`、`_windows.go:5-8`）；B1 升级前置 (ii)/(iii) 又要求 (平台 × 前提) 真实证据 + 允许集可逐轮复算 + 无反例（P126 §3.2 B1）——证据生产方式已有 A7 先例形态（前提 P：进程级崩溃、无断电、单主机 NTFS，kill 矩阵 + 允许集，`t027-windows-publication-durability.md` §2/§4/§5），但「谁在何时以何切片生产该证据并接入解析器」从未立项 ⇒ 试点起跑前必须先破此环（候选：A2 含耐久证据生产子任务 / 独立协议前片 / 用户另裁平台）。`[PILOT]` 双轨仅作候选建议：若用户点名，建议 A2 或 A3 单轨 `[PILOT]`（ADR-051 双轨① + §12.1 五项指标；P114 路线图试点候选 = 子片 1/4）；本片非试点、无顺延。

**证据锚点**：CONTRACTS `:184`/`:267-269`/`:352-354`；P127 §3.1 Gap 3；P126 §3.2 B1；`t027-windows-publication-durability.md`；P122 §4；ADR-051；P107 OB-156（试点测量无效先例）。

**风险**：试点正向面受耐久前置③ 阻断（最高风险）；「试点测量无效」风险有 P107 先例；试点口径定案前不得写死为可执行承诺。

## A2/A3 交接面

- **A2（供给/准入实现片，候选名 `S2-BYOK-ACL-ADMISSION`）**：范围 = 复用 `p116-acl-lib.ps1` 唯一 ACL 写入路径、四槽 deny 实际施加、准入证明采集、BYOK 五键供给、P127 ② 转真；按停点 1 裁定决定是否含耐久证据生产子任务。验收断言候选：apply 幂等 / revert 精确逆（restoral zero-difference）/ 残留零四类 / 四槽观测 0 rights + `:1` 摘要封存 / 五键 PRESENT + MATCHES>0 / ② 结构式转真落盘。不实施、不代裁。
- **A3（真实 dispatch 与复验片，候选名 `S2-REAL-DISPATCH-PILOT`）**：范围 = 生产选择面启用（形态重裁）、受管身份真实 run、permit/R/launch/terminal/usage 全链证据、成对回滚；若试点挂 `[PILOT]` 指标。验收断言候选：permit Claimed 线性化、R `first-dispatch`、completed + 六事实互异、usage 严格解码 + 结算可审计、回滚残留零；产出 S-G1/S-G8 复验输入（P122 §4 触发条件：真实 dispatch + permit 认领 + completed 与计费记录）。
- 两片共同硬边界：准则 v1.99、CONTRACTS（除非协议先行）、schemas/fixtures 157、`tools/gates/**`、门表 `s1-exit{,_EN}.md` 零改动。

## 停点 1 建议

- **三子项推荐**：子项 1 = 零改动 + 边界定案 + 启用面延后 A2/A3；子项 2 = A1 主供给 + 三段顺序 + P116 四条复用口径；子项 3 = 条件式试点口径定案 + 耐久证据生产立项候选（试点单轨由用户点名）。
- **⑦ 档位两案倾向 = 案 A**（`GPT-5.3-Codex (copilot)` 常规档 1+1）。理由：本片 S 档 docs-only、零代码/契约/门禁/准则改动、不触 §7.2.1 ③ 语义；§7.5「S 档 / 文档型」行 = 1+1；Codex 在 S2 评估片位置有 P114/P116/P122/P125 连续实证；成本低于案 B（Codex 175/1400 vs Sol 200/1000 + Neon 300/1500 Credits/1M，§7.5 计价表）。案 B（Sol Max 1+4 + Neon 交叉 1）仅在用户裁定「试点口径与耐久证据生产须深度语义审」时启用，须同轮授权、档位启动前一次性设定、不得中途升档。
- **风险标注**：① 试点正向面受耐久前置③ 结构式阻断（若破环路径未裁定，本片结论停留建议态）；② 启用面形态延后 ⇒ A2/A3 重裁义务；③ 提升腿依赖用户执行（引 P124 终态、不重测）；④ 本片引用身份/所有权语义 ⇒ 盲审必抽大概率触发（§7.7，另计 +1，启动前判定并记录理由）；⑤ 停点 1 必须真实停点、绝不代裁（P131 D-1 = §1.7.5 首例教训）。

## 提请裁定与不确定项

1. 子项 1：是否采纳「`cli.go` 零改动、启用面移交 A2/A3 并届时重裁形态」（含 ADR-053 a-i 前提变化后的再裁定义务）。
2. 子项 2：三段式供给顺序与 P116 四条复用口径是否采纳；A1 提升腿执行人 = 用户（沿用 P117/P124 形态）确认；BYOK 五键供给时点 = secret 腿先行（P114 裁定 a）确认。
3. **子项 3（结构性，需裁定）**：「真实 dispatch」受 C1 前置③（Windows 耐久恒 `unproven`）阻断，破环路径三选一：a) A2 含耐久证据生产子任务（A7 先例形态）；b) 另立协议/评估前片；c) 用户另裁试点平台或口径。裁定前试点候选面只写「条件式定义」。
4. `[PILOT]` 双轨：是否由用户点名 A2 或 A3 之一为试点（本片仅候选建议；本片非试点、无顺延请确认）。
5. ⑦ 档位：案 A（Codex 常规 1+1，倾向）/ 案 B（Sol Max 1+4 + Neon 交叉 1）；盲审必抽判定与理由登记。
6. 提升腿口径：确认引用 P124 回传终态、不重测（探针 0、无提升腿）。
7. 若任一裁定触及准则 v1.99 / CONTRACTS / schemas / fixtures 157 / `tools/gates/**` 字面 ⇒ 本片立即报「需停报」，本方案书不构成任何门表更新或解锁声明。

DESIGN: FINDINGS
