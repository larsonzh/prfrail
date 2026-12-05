### P112-RESUME ⑦ 交叉复核（r2 · 收窄读）结果

严格只读核验 r1 的 M-1..M-4 与 L-1..L-3 磁盘闭合路径，结论如下：

---

#### 逐条闭合判定

- **M-1（C2 替代证据误引 C3）**：**CLOSED**
  - 依据：
    1. [docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-probe-ledger-resume.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-probe-ledger-resume.md#L58) C2 行已收窄为「仅 C1-r2 host-auth 可用性 + P85 `p85_t8a_tester_test.go` 静态禁闭单测（BYOK 正向禁闭与注入未验证；『host-auth 全链』因 C3 未执行而不存在，本行已收窄）」。
    2. [docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c2-pass/00-byok-credential-recheck.txt](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c2-pass/00-byok-credential-recheck.txt#L11-L18) `VERDICT` 已同步收窄为 C1-r2 host-auth 可用性 + P85 静态禁闭单测，并明示 `BYOK positive confinement and injection are NOT verified by this slice`。
    3. 全证据包（51 文件）磁盘扫描 `host-auth 全链` / `C1/C3` / `full.*chain`：复跑新增件中仅上述第 1 处显式否定性说明，无任何误引残留（其余命中均位于冻结旧件 [docs/validation/evidence/P112-S2-SG8-VALIDATION/01-arch/01-arch-design.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/01-arch/01-arch-design.md#L110)、[docs/validation/evidence/P112-S2-SG8-VALIDATION/02-stop1-candidates.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-stop1-candidates.md#L41)、[docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-probe-ledger.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-probe-ledger.md#L30-L32)，未触动）。

- **M-2（账本缺累计合计行）**：**CLOSED**
  - 依据：[docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-probe-ledger-resume.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-probe-ledger-resume.md#L61)（§5 表末）已补「**复跑累计合计**」行：执行 1 次付费（C1-r2）+ 1 次零付费拒绝（首轮 C1）+ 1 次不可执行登记（C2）；付费 `1/8`、premium credits `1/190`（明示预算口径，真值以 `usage.json` / R-C 结算为准）、重试 `0`、permit 认领 `0`。数字与 [docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1-pass/availability.json](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1-pass/availability.json#L1)（`requestsUsed: 1`）、[docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/04-permit-absence-check.txt](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/04-permit-absence-check.txt#L2-L7)（`c3..c8/permit` 均 `EXISTS=False`）及 [docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/03-stop-report.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/03-stop-report.md#L39) 一致。

- **M-3（KL-4 漏记）**：**CLOSED**
  - 依据：两处均已落位且口径与冻结旧件一致（真实候选从未启动；P109 进程级竞态证据不受影响亦未被补强）：
    1. [docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/03-stop-report.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/03-stop-report.md#L34)（§3 表后）。
    2. [docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-probe-ledger-resume.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-probe-ledger-resume.md#L72)（§6）。

- **M-4（C8 R-3 未援引登记不完整）**：**CLOSED**
  - 依据：两处已同步显式声明 R-3 未援引且替代前提不成立：
    1. [docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/03-stop-report.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/03-stop-report.md#L30) C8 行写明「**C8 的 R-3 降级未援引**：R-3 原定替代前提 = C6/C7 + `agent_runner_native_a6_test.go`，而 C6/C7 同未执行 ⇒ 前提本身不成立；方向 2 引用既有单测仅作单元层背景证据，不构成 R-3 满足」。
    2. [docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-probe-ledger-resume.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-probe-ledger-resume.md#L71) §6 处置行同步登记「**C8 的 R-3 降级未援引**：其替代前提 C6/C7 同未执行 ⇒ 前提不成立」。

- **L-1（Getenv 计数失准 + 行号小偏）**：**CLOSED（附 1 条非阻断 Low 精度注记）**
  - 核心闭合依据：
    1. [docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/02-code-anchors.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/02-code-anchors.md#L43) 全部 4 处生产环境读取调用行号与语义经磁盘核对完全准确，且确无任何写守卫旁路开关：[internal/console/runtime_agent.go](internal/console/runtime_agent.go#L1958)（`os.Environ()` 冻结继承键集）、[internal/console/sandbox_preflight.go](internal/console/sandbox_preflight.go#L43)（`os.LookupEnv(sandboxEnforcementEnvVar)`，即 `PRFRAIL_SANDBOX_CHECK`）、[internal/adapters/agent_runner_pinned_cli.go](internal/adapters/agent_runner_pinned_cli.go#L1120)（`os.Environ()` 冻结封闭环境集）、[internal/adapters/ai_probe_copilot_executor.go](internal/adapters/ai_probe_copilot_executor.go#L1359)（白名单 `os.LookupEnv`）。
    2. 锚点文档 §1–§3 其余代码行号逐项与磁盘一致。
  - **Low 精度注记（不阻断）**：[docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/02-code-anchors.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/02-code-anchors.md#L43) 同句中存在轻微统计口径混用：
    - 生产侧 `4 处` / `3 处` 为三词原始文本 grep 计数（含注释命中：`internal/console` 实际调用 **2 处** + 注释 2 处 [internal/console/runtime_agent.go](internal/console/runtime_agent.go#L1922) 与 [internal/console/runtime_agent.go](internal/console/runtime_agent.go#L1953)；`internal/adapters` 实际调用 **2 处** + 注释 1 处 [internal/adapters/agent_runner_pinned_cli.go](internal/adapters/agent_runner_pinned_cli.go#L193)），正文未注明其余 2 / 1 处为注释；
    - 测试侧 `12 处/6 文件` 与 `25 处/10 文件` 为仅匹配 `Getenv(` 的计数（与句首「`Getenv(` / `LookupEnv(` / `Environ(`」口径不完全一致；三词合集在 `_test.go` 实测为 `internal/console` **17 处/6 文件**（12 `Getenv` + 5 `Environ`）、`internal/adapters` **33 处/12 文件**（25 `Getenv` + 7 代码 `Environ` + 1 注释 [internal/adapters/agent_runner_pinned_cli_env_snapshot_test.go](internal/adapters/agent_runner_pinned_cli_env_snapshot_test.go#L8)，代码项 32 处/11 文件））；
    - 另 [docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/03-stop-report.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/03-stop-report.md#L20) P-3 仍摘要为「`Getenv(` 命中全部在 `_test.go`」（对 `Getenv(` 单独字面成立，但口径窄于 §4 的三词全量扫描）。以上不影响「无生产旁路」实质结论，⑧a 引用时按实测细分口径表述即可。

- **L-2（bypassed 措辞）**：**CLOSED**
  - 依据：[docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/04-admin-install-dir-precheck.txt](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/04-admin-install-dir-precheck.txt#L33-L43) 已改为 `are RESOLVED by the admin-owned read-only placement (the judgment is satisfied, not bypassed)`，并补 `ERRATA (§13.1.20 commandErrata)` 指向 [docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/00-resume-probe.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/00-resume-probe.md#L48-L82) 第 5 节探针源码；全复跑证据件扫描 `bypass` 无正面误用残留。

- **L-3（方向 2 收口必补同步清单）**：**CLOSED**
  - 依据：
    1. [docs/validation/evidence/P112-S2-SG8-VALIDATION/06-direction2-ruling.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/06-direction2-ruling.md) 存在，UTF-8 with BOM + LF 合规；逐字收录用户 2026-12-05 方向 2 裁定全部五条及主控落地注记。
    2. [docs/validation/evidence/P112-S2-SG8-VALIDATION/07-c7-a6-errata.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/07-c7-a6-errata.md) 存在，UTF-8 with BOM + LF 合规；与 [docs/validation/evidence/P112-S2-SG8-VALIDATION/01-arch/01-arch-design.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/01-arch/01-arch-design.md#L50) 及 [docs/CONTRACTS.md](docs/CONTRACTS.md#L263) A6 终局映射字面口径核对一致（外部终止运行侧观测为非零自然退出 → `failed` 保留 `exitCode`；仅运行侧收到取消才落 `cancelled`）。
    3. [docs/validation/evidence/P112-S2-SG8-VALIDATION/freedom-list.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/freedom-list.md) 经 `git status --short` 与 `git diff --name-status` 验证无任何修改（无 `M`）。
    4. [docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/ai-install-source-proof.json](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/ai-install-source-proof.json) 存在、合法 JSON、UTF-8 without BOM + LF，与探针读数摘要一致；台账完成记录/「VM 实测」清理与 MANIFEST/SHA256SUMS 增量重建分别明确交由 ⑧b 与 ⑨ 履行。

---

#### 编码核验摘要（磁盘实测）

| 文件 | BOM | CR | 合规 |
|---|---|---|---|
| [02-probe-ledger-resume.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-probe-ledger-resume.md) / [03-stop-report.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/03-stop-report.md) / [02-code-anchors.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/02-code-anchors.md) / [06-direction2-ruling.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/06-direction2-ruling.md) / [07-c7-a6-errata.md](docs/validation/evidence/P112-S2-SG8-VALIDATION/07-c7-a6-errata.md) | `true`（要求 `true`） | `false` | PASS |
| [00-byok-credential-recheck.txt](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c2-pass/00-byok-credential-recheck.txt) / [04-admin-install-dir-precheck.txt](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/04-admin-install-dir-precheck.txt) / [ai-install-source-proof.json](docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/ai-install-source-proof.json) | `false`（要求 `false`） | `false` | PASS |

---

#### 总评

r1 全部 4 条 Medium（M-1..M-4）与 3 条 Low（L-1..L-3）均已闭合，零 Critical / High / Medium 残留（仅 L-1 附 1 条统计口径细分 Low 注记，不阻断进入 ⑧a）。

`CROSS-CHECK: PASS`