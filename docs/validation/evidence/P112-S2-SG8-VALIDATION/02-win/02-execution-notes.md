# P112 S2-SG8-VALIDATION · 02-win 执行注记（02-execution-notes）

- 切片：P112 `S2-SG8-VALIDATION` · 角色：② 执行者（`DeepSeek V4.1 Flash (deepseek)`，High 档）
- 执行环境：**Windows 本机**（用户裁定 b；VM 退役本片角色）· 日期：2026-12-05
- 依据：`01-arch/01-arch-design.md`（§1/§2/§3 口径、§9 裁定）· 上游历史件：`02-vm/**`（只读，未改动）
- **结论：C1 预检失败（`cli_unavailable`）⇒ 命中停止条件 ② 与 ③；C2–C8 未执行；付费 0/8、premium credits 0/190；生产代码零改动、无任何 git 写操作。**

## 1 执行总览

| 验收 | 编号 | 状态 | 终态读数 | 证据锚点 |
|---|---|---|---|---|
| 1 host-auth `ai check` | C1 | **已执行 ⇒ 拒绝** | `exit=1`、`errorClass=cli_unavailable`、`requestsUsed` 无（未 spawn、无 record） | `c1/01-stdout.txt`、`c1/03-out-record-absent.txt` |
| 2 BYOK `ai check` | C2 | 未执行（前置阻断 + 凭据不足） | 只读探查：BYOK 四键 `PRESENT=False`、无 `ProofRail/*` 凭据目标 | `c2/00-credential-probe.txt` |
| 3 正向 run | C3 | 未执行（依赖 C1 `available`） | 无 run-dir | — |
| 4 三态 | C4/C5 | 未执行（空态源 C3 不存在） | 无 | — |
| 5 `usage.json` / R-C 严格解码 | C10 | 未执行（依赖 C3 工件） | 无 | — |
| 6 enforcement 矩阵对照 | C9 | 未执行（依赖 C3 cmdline 快照） | 无 | — |
| 7 三负例 | C6/C7/C8 | 未执行 | 无 | — |
| KL-4 写模式 / 崩溃半写 | — | **未观测**（无真实候选运行） | 无 | — |
| 六事实与 pid 腿对账 | — | **无对象** | 无 | — |

## 2 验收 1（C1）逐项读数

**命令原文**（与真实 argv 一致，见 `c1/01-stdout.txt` 的 `COMMAND:` 行）：

```
"D:\LZProjects\prfrail\tmp\prfrail-p112.exe" ai check \
  --chain D:\LZProjects\prfrail\docs\validation\evidence\P112-S2-SG8-VALIDATION\02-win\chain-host.json \
  --channel agent-runner-cli \
  --copilot C:\Users\妙妙呜\AppData\Roaming\npm\node_modules\@github\copilot\node_modules\@github\copilot-win32-x64\copilot.exe \
  --max-requests 1 \
  --out D:\LZProjects\prfrail\docs\validation\evidence\P112-S2-SG8-VALIDATION\02-win\c1\availability.json \
  --workspace D:\LZProjects\prfrail\docs\validation\evidence\P112-S2-SG8-VALIDATION\02-win\c1\ws \
  --json
```

**读数**（`c1/01-stdout.txt`，stdout 原样）：

```json
{
  "command": "ai check",
  "ok": false,
  "exitCode": 1,
  "error": "AI probe receiver binding invalid: hash the probe executable: bound artifact exceeds its byte bound: copilot.exe is 144796448 bytes at the 67108864 byte bound",
  "errorClass": "cli_unavailable"
}
```

- `EXIT: 1`、`DURATION_MS` 见捕获件头部；stderr 为空。
- **未产生 `--out` 记录**：拒绝点位于 `internal/console/ai.go:60`（`validateAIProbeBinding` 的摘要计算），早于 availability record 的构造与落盘（`c1/03-out-record-absent.txt`：`RESULT=False`）。
- **未 spawn 任何子进程** ⇒ 无 provider 请求 ⇒ 付费请求 0、premium credits 0。
- 判定：C1 **不符合**方案书预期（`status=available requests=1`），**命中停止条件 ②**（C1 预检失败，裁定要求「失败即停并升级」）。

## 3 根因：产品对探针可执行文件的 64 MiB 上限（生产代码事实）

| 事实 | 位置 | 说明 |
|---|---|---|
| 上限常量 = 67,108,864 字节 | `internal/adapters/ai_probe_copilot_executor.go:29` | `copilotCLIExecutableMaxBytes = int64(64 << 20)` |
| 接收方绑定摘要被该上限截断 | `internal/adapters/ai_probe_copilot_executor.go:36-43`（`:41` 调用 `evidence.OpenBoundFile`） | 由 `internal/console/ai.go:60` 包装为 `ErrAIReceiverBinding` |
| 安装来源叶节点同样受该上限 | `internal/adapters/ai_install_proof.go:431` | 即便绑定通过，`VerifyAIInstallSource` 也会在打开阶段拒绝 |
| spawn 守卫同一上限 | `internal/guard/executable_binding.go:35` | `managedExecutableMaxBytes = int64(64 << 20)` |
| pinned CLI 实际大小 | `00-step0/01-pinned-cli-identity.txt` | **144,796,448 字节 = 2.16 × 上限** |

产品自身的校验器在本机对 SYSTEM 归属路径判 `OK`（`C:\Windows\System32\cmd.exe`，`00-step0/02-install-source-verifier.txt`）⇒ 校验器可用、失败**仅**因字节上限。该上限与宿主、凭据、安装位置无关 ⇒ pinned 候选在**任何**宿主上都无法被探针绑定。

`internal/console/ai_test.go:486` 存在一条断言「一字节超出 64 MiB 上限即拒绝」的用例 ⇒ 该上限是**有意设计**，不是偶发缺陷；但它与「真实候选 = Copilot CLI 1.0.83（144.8 MB）」直接冲突，属产品级能力缺口。

## 4 次级阻断（若上限解除仍会命中）

`verifyInstallSourceImmutability`（`internal/adapters/ai_install_proof_windows.go:163`）要求本用户令牌在整条祖先链上对七项变更权全部被拒。实测：DACL 仅授 `Users:(OI)(CI)RX` 时，目录与叶节点仍 `0x00040000 (FILE_WRITE_DAC) GRANTED`（`00-step0/03-acl-capability-probe.txt`）——因为 Windows 对**对象所有者**隐式授予 `READ_CONTROL`/`WRITE_DAC`。故：

- 用户级安装（`%APPDATA%` / `%LOCALAPPDATA%`，本机 pin 均属此类）**不可能**通过；
- 可通行形态 = 管理员/SYSTEM 归属、对本用户只读的安装目录（如 `C:\Program Files\…`）；
- 本机当前为 Medium 令牌（`Administrators` 组 deny-only），无提权通道（不触发 UAC、不下载新二进制）。

该次级阻断**未被实际触发**（C1 已在上限处失败），但它是「修好上限后仍需一次管理员侧准备」的前置事实，必须随本件上行。

## 5 修正登记（F-1 裁定落点：文件名 / 旗标 / 行号引用逐一核验）

| # | 方案书/上游引用 | 实况 | 处置 |
|---|---|---|---|
| F-1 | §1 C1 命令形态未含 `--workspace` | `--workspace` 为可选旗标（`ai check --help`，`00-step0/04-cli-flags.txt`）；本次为隔离探针工作目录而显式给出 | **补充**，非矛盾；记入本件 |
| F-2 | §8.3 假定 pinned CLI 可在满足安装来源证明后探通 | 与 `copilotCLIExecutableMaxBytes = 64 MiB` 直接冲突；pinned CLI 为 144,796,448 字节 | **实质修正**：方案书未覆盖该前置；列为 High 风险 R-1 |
| F-3 | §1 验收读数期望 `--out` 记录（`Status=available`） | 拒绝发生在 record 构造前，**不产生任何 `--out` 文件** | **实质修正**：本片 C1 的权威读数是退出码 + `errorClass`，不是 record |
| F-4 | `02-vm/02-execution-notes.md` E-4「VM 实机 `--help` 读数缺失」 | 本机已补：`ai check`/`run`/`ai verify` 三份 `--help` 原始读数 | **闭合**（`00-step0/04-cli-flags.txt`） |
| F-5 | 行号引用抽查 | `internal/console/runtime_agent.go:46`（`1 << 20` 日志上界）✔；`internal/adapters/ai_probe_copilot.go:338`（`--max-ai-credits` 下限 30）✔；`internal/console/cli.go:492`（`runUsage`）✔；`internal/console/ai.go:291`（`ai check` usage）✔；`internal/adapters/agent_runner_run.go:109-113`（子 pid 报告恒定写点）✔；`internal/adapters/ai_probe_copilot_executor.go:88-93`（环境白名单首段）✔ | 全部**准确**，无需修正 |

## 6 三态与负例终局（无实测数据，如实登记）

- **三态互不推**：C4/C5 未执行（空态源 C3 不存在）⇒ 无 `PidReportsComplete` 读数，**不得**以设计预期代替实测。
- **负例闭集**：C6/C7/C8 未执行 ⇒ 无终态可判定；`{failed, cancelled, uncertain}` 闭集**未被验证也未被推翻**。
- **超时替代证据（R-3 预声明的降级条件）**：方案书 §9 R-3 的降级条件是「环境/预算不允许 ⇒ C6/C7 + `agent_runner_native_a6_test.go` TimedOut 单测替代」。本次是**更前置**的阻断（C1 即失败），故连 C6/C7 也无法执行；本次**不援引**该降级条件为「已满足」，只如实登记缺口。
- **KL-4**：真实候选未启动 ⇒ 写模式（KL-1 恒定写空）与崩溃半写均**无观测**；P109 既有的进程级竞态证据不受影响，也不被本片补强。

## 7 计量汇总

| 项 | 读数 |
|---|---|
| 已执行调用 | 1（C1，被预检拒绝，未 spawn） |
| **付费请求** | **0 / 8** |
| **premium credits** | **0 / 190**（上界未动用） |
| 重试 | 0 |
| provider `usage.json` / R-C 结算 | 无（无任何 provider 请求） |

C2–C8 的额度**未消耗、也未转用**；后续解锁后按原账继续（`02-probe-ledger.md`）。

## 8 停止条件判定

- **命中 ②**：C1 预检失败（`cli_unavailable`，退出码 1）。用户裁定原文：C1「失败即停并升级」。
- **命中 ③**：实测暴露**需改生产代码**的缺陷——探针可执行文件上限（64 MiB）小于 pinned 候选（144.8 MB），涉及 `ai_probe_copilot_executor.go:29`、`ai_install_proof.go:431`、`guard/executable_binding.go:35` 三处常量。按角色禁令**不自行修复**。
- 未命中 ①（额度未动用）、④（读数与方案书冲突仅 1 处且已归因）、⑤（pinned CLI 定位成功）。

## 9 风险登记（Medium+）

| # | 级别 | 内容 |
|---|---|---|
| R-1 | **High** | 产品 64 MiB 可执行文件上限使 pinned Copilot CLI（1.0.83，144,796,448 B）**在任何宿主上**都无法被探针绑定 ⇒ S-G8 受监督路径的 `available` 记录不可得；影响面超出本片（任何真实候选探针）。测试中该上限被显式断言（`internal/console/ai_test.go:486`），说明是设计选择而非笔误，需要一次产品决策（提高上限 / 改为分块流式摘要 / 上限参数化并纳入契约）。 |
| R-2 | Medium | 方案书假设拒绝时仍产出 `--out` 记录；实际不产出 ⇒ 证据形态与验收读数口径需修订（F-3）。 |
| R-3 | Medium | 用户级安装目录因「所有者隐式 `WRITE_DAC`」永不可通过安装来源判据；即使上限修复，仍需管理员侧准备一个不属于当前用户的只读安装目录（本机为 Medium 令牌，无提权通道）。 |
| R-4 | Medium | 本片无任何真实候选运行 ⇒ 六事实、pid 对账、三态、三负例、KL-4 全部保持**未验证**状态；不得据本片宣称 S-G8 判据已具备可执行证据。 |

## 10 证据工件清单

```text
02-win/00-step0/00-step0.md                    环境与前置事实（本件配套）
02-win/00-step0/01-pinned-cli-identity.txt     两处 pin 的 size/sha256/版本
02-win/00-step0/02-install-source-verifier.txt 产品校验器差分（pin 拒绝 / cmd.exe OK）
02-win/00-step0/03-acl-capability-probe.txt    ACL 逐权限探针（owner WRITE_DAC GRANTED）
02-win/00-step0/04-cli-flags.txt               ai check / run / ai verify --help 原文
02-win/chain-host.json                         C1 链配置（validate ok）
02-win/c1/01-stdout.txt                        C1 原始 stdout + COMMAND/EXIT/时戳
02-win/c1/02-stderr.txt                        C1 原始 stderr（空）
02-win/c1/03-out-record-absent.txt             --out 记录缺失的机械证据
02-win/c2/00-credential-probe.txt              BYOK 键名与凭据目标（只读、无密钥值）
02-win/02-probe-ledger.md                      探针账（先记账后执行）
02-win/02-execution-notes.md                   本件
02-win/replay.md                               构造件/复现步骤
02-vm/03-carrier-drift-impact.md               漂移 D=1 独立影响评估
```

## 11 建议的解锁选项（交用户裁定，② 不自行继续）

1. **（首选，产品侧）** 立项修复探针可执行文件上限：常量三处（`ai_probe_copilot_executor.go:29`、`ai_install_proof.go:431`、`guard/executable_binding.go:35`）改为可容纳真实候选（≥ 256 MiB）或改为流式摘要；同步修订 `docs/CONTRACTS.md` 的对应口径与 `ai_test.go:486` 断言。属**生产代码变更**，须新切片。
2. **（环境侧，与 1 并行）** 由用户以管理员身份一次性准备只读安装目录（如 `C:\Program Files\prfrail-pin\copilot.exe`，复制本机已 pin 的 1.0.83 二进制，**不下载新版本**），使安装来源判据对本用户成立。
3. 若裁定本片以「环境/产品阻塞」收口，则本片应记为 **BLOCKED**（七项验收均未取得实测），并由 ① 修订方案书环境与证据形态口径后另起验证片。

IMPLEMENT: BLOCKED — 停止条件 ②（C1 预检失败：`cli_unavailable`，pinned CLI 144,796,448 B 超出 64 MiB 绑定上限）+ 停止条件 ③（需改生产代码的缺陷，三处常量）；C2–C8 未执行，付费 0/8、premium 0/190，生产代码零改动，无 git 写操作。
