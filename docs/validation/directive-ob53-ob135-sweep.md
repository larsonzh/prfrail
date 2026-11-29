# P101 — OB-53 / OB-135 治理合并清账（治理片）

> 切片：`DIRECTIVE-OB53-OB135-SWEEP`（P101）；分级 `[SLICE]`；规模 M；类型治理片（三合一清账）。日期：2026-11-29。起跑 HEAD = `c994087`；准则 v1.85 → **v1.86**（MINOR，本片升版）。主控 = `DeepSeek V4.1 Flash (deepseek)` High。本报告为 CN 权威版，`_EN` 为严格同位镜像。
> 事实源：`docs/DELIVERY_DIRECTIVE.md` §2.4 / §5.1 / §5.2 / §7.5 / §12.4、`docs/CONTRACTS.md`、`internal/adapters/ai_probe_copilot_executor.go`、`docs/t027/REMAINING_SLICES.md`。
> 编码：UTF-8 with BOM + LF。R = 0、D = 1（临时件）；探针 0。

## 1. 变更概要

- 四项裁定一次落地：a 成本上限重估数值零改动；b `model: "auto"` 禁令采 C 收窄版；c OB-135 排除域不放宽；d 准则升 MINOR v1.86。
- 行为面：`internal/adapters/ai_probe_copilot_executor.go` 的 `case "--model"` 在字符类校验前拒绝 `auto`（`strings.TrimSpace` + `strings.EqualFold`），host-auth 的 `auto` 一并被禁，属**行为语义变更**。
- 文档面：§2.4 禁令句（含执行边界）、`docs/CONTRACTS.md` 契约先行一句 + `_EN` 镜像、OB-53 / OB-135 处置列翻「已处置」、§0.3 新行、附录 C.0bg、台账 P101 段。
- 测试面：新增值级与 launch-spec 级两条 Go 测试；变异可证伪实验成立（删除守卫后目标测试转红，复原后 SHA256 相同并转绿）。
- 步骤 0：台账 P101 段由「⬜ 未立项」翻「🔄 执行中」；§12.4 登记 OB-149（顺延第 27 次独立登记位）；证据包建立。
- 零改动面：§5.1 正文、§7.5 数值、§5.2 矩阵、§2.2 名单、§6.3 判据本体、G5-b 闭集、`chain.schema.json`、`tools/gates/**`、`ci.yml`。

## 2. 执行流水线

| 环节 | 角色 / 载体 | 状态 | 备注 |
|---|---|---|---|
| 步骤 0 | 主控 | 完成 | 台账 P101 段翻「执行中」；OB-149 登记；证据包建立 |
| ① 设计 | `deep-reasoner` + `DeepSeek V4 Pro` | 完成 | 方案书 6,688 字符；四项裁定候选 |
| ② 实现 | `prfrail-implementer` + `DeepSeek V4.1 Flash` | 完成 | 准则 / 契约 / 台账 / executor / 测试 |
| ③ 验证 | `prfrail-tester` + `DeepSeek V4.1 Flash` | 完成 | `TEST: PASS`（Low 4） |
| ④ 门禁 | 主控 | 完成 | 三作用域 `TOTAL_FAIL=0`；`SELFTEST: PASS 810/810` |
| ⑤ 预审 | `deep-reasoner` + `DeepSeek V4 Pro` | 完成 | `PRE-REVIEW: PASS WITH FIXES`（Low 6，0 Medium+） |
| ⑥ 扫描 r1 | `independent-reviewer` + `MAI Code 2 Flash` | 完成 | `INDEPENDENT SCAN: FINDINGS`（Medium 2） |
| ⑥ 扫描 r2 | `independent-reviewer` + `MAI Code 2 Flash` | 完成 | `INDEPENDENT SCAN: PASS`（0 发现） |
| ⑦ 终审 r1 | `independent-reviewer` + `GPT-5.3-Codex` | 完成 | `FINAL REVIEW: PASS`（0 发现） |
| ⑧a 报告 | `prfrail-documenter` + `DeepSeek V4.1 Flash` | 完成 | 本报告对 |

## 3. 四项裁定落地

### 3.1 a：成本上限重估（数值零改动）

- 判定：接受「无需修订数值」，不动任何单价与上限。
- §7.5 上下文档位计价注记沿用 P98 按 operator UI 实读 2026-11-28 的修正结果；本片无新读数，不估数。
- 「成本梯度提示」行保留，注记「无新读数、待下次读数按 §1.7.2 修订」；引用标签按实读落在 §7.5 分档判定规则段内。
- OB-53 处置列翻「已处置（P101）」，四要素齐备。

### 3.2 b：`model: "auto"` 禁令（C 收窄版）

- 准则：§2.4 新增禁令句，链配置 `ai.profiles[].model` 不得取 `"auto"`；host-auth 路径同样适用，operators 一律显式 pin 模型，并明示**行为语义变更**。
- 代码：`case "--model"` 先以 `strings.EqualFold(strings.TrimSpace(value), "auto")` 拒绝，再做既有字符类校验；拒绝理由为模型值未 pin。
- 契约：`docs/CONTRACTS.md:222` 一句 + `_EN` 镜像（`docs/CONTRACTS_EN.md:216`），明示静态 profile 校验不拒绝该值、拒绝点在探针 argv 层。
- 测试：`TestCopilotCLIProbeRejectsAutoModel` 与 `TestCopilotCLIProbeLaunchSpecRejectsAutoModel` 两条。
- 边界：只落 argv 一层；静态校验与 `chain.schema.json` 未动。

### 3.3 c：OB-135 排除域（不放宽）

- 裁定：不放宽，排除域维持原文。
- §5.1 正文零改动，逐字节与 HEAD 相同。
- 处置列翻「已处置（P101，裁定不放宽）」，含四要素与「不得作为先例」。
- G9 不连带：两域无耦合，判据口径未动。

### 3.4 d：OB-149 / OB-150 与版本包

- 升版：v1.85 → v1.86（MINOR）；头部版本行 + §0.3 新行 + 附录 C.0bg。
- §0.3 新行七要素：禁令句 / argv fail-closed / CONTRACTS 同步 / OB-53 / OB-135 / 附录 C / OB-150。
- OB-149：第 27 次顺延独立登记位，「已裁决」（四要素）并注「不得作为先例」。
- OB-150：⑥ r1 的 M-2 越界面独立登记，状态「待议」（四要素）。
- 受影响在飞切片：P101。

## 4. 审查链

- ① `deep-reasoner` + `DeepSeek V4 Pro` 1 次：方案书 6,688 字符，四项候选交停点 1。
- ② `prfrail-implementer` + `DeepSeek V4.1 Flash` 1 次：裁定授权的变更全部落地，无功能偏离。
- ③ `prfrail-tester` + `DeepSeek V4.1 Flash` 1 次：`TEST: PASS`，Low 4；变异可证伪成立——删除守卫后 `TestCopilotCLIProbeRejectsAutoModel` 转红，复原后 SHA256 相同并转绿。
- ⑤ `deep-reasoner` + `DeepSeek V4 Pro` 1 次（1/1）：`PRE-REVIEW: PASS WITH FIXES`，Low 6，0 Medium+。
- ⑥ `independent-reviewer` + `MAI Code 2 Flash` 2/3：r1 `INDEPENDENT SCAN: FINDINGS`（Medium 2），M-1 以 §2.4「执行边界」句 + CONTRACTS 括注闭合、M-2 判越界并登记 OB-150；r2 `INDEPENDENT SCAN: PASS`（0 发现）。
- ⑦ `independent-reviewer` + `GPT-5.3-Codex` 1/4：r1 `FINAL REVIEW: PASS`，0 发现，未触发复审。
- 批量辅助：`GLM-5.3-Flash` 2 次串行；第 1 批双语结构与语义审计（发现 `06-scan-r2.txt` 带 BOM，已修复），第 2 批台账 / 版本 / 范围审计（7 项全 OK）。

## 5. 门禁读数

| 项 | 读数 | 命令 |
|---|---|---|
| SELFTEST | `PASS 810/810`（本片不改判据本体） | `node tools/gates/gate.js --selftest` |
| 三作用域 | index / tree / ci 均 `TOTAL_FAIL=0` | `gate.js --all --skip-base` 三式 |
| gofmt | `gofmt -l .` 无输出 | `gofmt -l .` |
| 构建与静态检查 | `go build ./...`、`go vet ./...` 退出码 0 | 同上 |
| 聚焦测试 | `go test ./internal/adapters/ -count=1` 与 `go test ./internal/console/ -count=1` 均 ok | 同上 |
| 双语增量对称 | 准则 22/3 与 22/3；契约 1/1 与 1/1；台账 22/0 与 22/0 | `git diff --numstat` |
| 编码与行尾 | 文档 BOM=True 且 CRLF=0；Go 文件 BOM=False 且 CRLF=0 | 片内字节核验（口径可复算） |
| 原生验证时点 | `SELFTEST: PASS 810/810`；index / tree / ci 三作用域 `TOTAL_FAIL=0`；`gofmt -l .` 空、`go build ./...` 与 `go vet ./...` 退出码 0；`go test ./internal/adapters/` 与 `./internal/console/` 均 ok | `gate.js --selftest` 与 `--all --skip-base` 三式 |

## 6. 审查结论原文

- 本栏为 ⑥ 第 2 轮的 Section A–E 与结论行逐字原文；⑤ 与 ⑦ 结论行分别为 `PRE-REVIEW: PASS WITH FIXES` 与 `FINAL REVIEW: PASS`，全文见 `04-reviews/` 同名归档。

```sixstage
## Section A
INDEPENDENT SCAN: PASS
范围说明：本轮只复审第 1 轮 M-1/M-2 的闭合路径及本轮新增文本，不重审全片。

## Section B
1. M-1 | PASS | 新增执行边界准确描述代码事实：`ValidateAIProviderProfile` 仍不拒绝归一化后的 `"auto"`，拒绝点确在探针 argv 层；CN/EN 文本与 `docs/CONTRACTS{,_EN}.md:222/216` 的静态校验不拒绝、probe argv fail-closed 描述一致，未发现新的自相矛盾。
2. M-2 | PASS | 独立 PS probe runner 的 `auto` 默认值与 `-Run` 真实调用面确实越出停点 1 裁定 C 的授权范围；本片未改该面，且已在独立的 `§12.4 / OB-150` 条目登记现象与待议四要素，依据可回溯至第 1 轮 r1 扫描原文与裁定 C，因此不构成「本片应修未修」。
新发现：0 条；最高严重度：无。

## Section C
- M-1 代码事实核验：`internal/adapters/ai_provider.go:47-53` 的静态校验未增加 `model == auto`/归一化拒绝；`internal/adapters/ai_probe_copilot_executor.go:434-444` 则用 `strings.TrimSpace` + `strings.EqualFold` 在 `--model` 值类中拒绝 `auto`；对应值级及 launch-spec 测试位于 `internal/adapters/ai_probe_copilot_test.go:440-461`。执行边界句与该分层事实逐字一致。
- CONTRACTS 一致性核验：CN/EN 均同时说明链配置不得取 `"auto"`、host-auth 同样适用、operators 须显式 pin 模型、探针 argv 层 fail-closed，并明确静态 profile 校验不拒绝该值；这不是与正则实现或双语语义的新矛盾，而是停点 1 裁定 C 对一层执行边界的收窄描述。
- M-2 事实核验：`Invoke-AgentProbe.ps1:79,85` 的 github 分支默认 `model = 'auto'`，`Invoke-CandidateProbe.ps1:44,75,167` 默认 `-Model 'auto'` 且只在 `-Run` 后派发真实进程；均不经过本片新增的 Go `copilotCLIProbeValidateFlagValue`。因此 r1 M-2 现象成立，且本轮 OB-150 对该旁路面的现象描述准确。
- 独立登记核验：`docs/DELIVERY_DIRECTIVE.md:1273` 与 `_EN` 的 OB-150 为独立台账行，不是只写在 §0.3/附录 C；处置列含裁决人/日期/理由/依据四要素，并明确待议；依据同时指向 P101 的 ⑥ r1 原文与停点 1 裁定 C。`§0.3 v1.86` 的第 ⑦ 要素亦 CN/EN 镜像。
- 结构核验：CN/EN 的 v1.86 版本行与 OB-150 行均为完整四列行（机械管道计数均为 5）；C.0bg CN/EN 均为完整两列表；未发现未转义管道导致的列数缺口或双语语义分叉。
- 零改动核验：完整 diff 的受保护区未出现 §5.1/§7.5 正文编辑 hunk；本片只在台账处置、§2.4/版本/附录及 Go guard/test 中落笔，且完整 diff 未包含独立 PS scripts 的修改；§5.1 正文与 §7.5 数值保持零改动。

## Section D
- 新发现计数：0 条；最高严重度：无。
- 无 Medium+，无需在本轮给出可执行修法；M-2 的后续修法不属于本片停点 1 裁定 C 授权范围，继续按独立 OB 路径评估即可。

## Section E
- 未运行真实 CLI / 未执行 `-Run`，未核验运营商或真实模型路由；未运行 CI 或全量回归；未自行运行 mutation 或新增测试，只核读了 diff、实现代码和现有测试声明。
- 未核验远端双腿或 operator UI 实读，结论以仓库文本、diff 与代码事实为准。
- 未执行 commit/push；本轮只读并只新增本指定 r2 扫描报告。

INDEPENDENT SCAN: PASS
```

## 7. 成本与计量

- ① 1 次（`DeepSeek V4 Pro`）；② 1 次（`DeepSeek V4.1 Flash`）；③ 1 次（`DeepSeek V4.1 Flash`）；⑤ 1 次（1/1）；⑥ 2/3（`MAI Code 2 Flash`）；⑦ 1/4（`GPT-5.3-Codex`，首轮即 PASS）。
- 批量辅助 `GLM-5.3-Flash` 2 次（`glm-5.3-flash`，串行）。
- R = 0、D = 1（临时件）、探针 0；切片内临时件位于 `tmp/P101-DIRECTIVE-OB53-OB135-SWEEP/`。
- D = 1 的处置：用户 2026-11-29 裁定按自愈档接受（零残留经固定命令核验、无授权外文件、无仓库外可检索残留），缺口如实登记于 §8 登记 5；该裁定不得作先例。

## 8. 偏离与异常

- D = 1（临时件）、R = 0；登记 1–4 为登记性观察不计入 D，登记 5 计入 D。
- 登记 1（②）：方案书测试落点写作 `ai_probe_copilot_executor_test.go`，实读该文件不存在，落地于 `ai_probe_copilot_test.go`（同一包内，自由度 F-5）。
- 登记 2（⑥ r1）：M-2 的旁路面超出停点 1 裁定 C 的授权范围，按边界不改文件，登记 OB-150。
- 登记 3（批量辅助第 1 批）：证据包 `04-reviews/06-scan-r2.txt` 落盘时带 BOM，违反 `.txt` 无 BOM 约定；已按无 BOM 重写并复核。
- 登记 4（⑤）：Low 6 均为登记性观察，0 Medium+，无需本片整改。
- 登记 5（⑧a 角色自报，计入 D）：报告角色把检查脚本落在系统 TEMP（仓库外），违反 §5.1 位置闭集；自报与自删均成立，固定命令读数为 `$env:TEMP` 按切片 ID 命中 0、`tmp/` 顶层三件、递归 20 件全在本片目录、`git status --porcelain -uall` 26 条全在声明变更集（当次读数）。命令原文、建删连通性与逐路径回读不可得（自删先于主控记录），故不具备「仓库外同命令建删自愈子款」的适用前置；用户 2026-11-29 裁定按自愈档接受为 D = 1，同片第二次同类事件不再接受自愈、按非自愈档停片。事件记录见 `04-reviews/temp-incident-8a.md`。

## 9. 明确未执行事项

- 未改 §2.2 名单、§5.2 矩阵、§7.5 数值、§5.1 正文、§6.3 判据本体、G5-b 闭集、`chain.schema.json`、`ci.yml` 与 workflows、`tools/gates/**`。
- 未新增 ADR；未推进其余非终态 OB；未改 `CHECKLIST_v84{,_EN}`。
- 未运行真实 CLI、未执行独立 PS 探针的 `-Run`、未核验 operator UI 实读与远端双腿。
- 未执行 commit / push；未做 gitee。

## 10. 提交与 CI

- 提交：`fbd7812`（`feat: ban the auto model alias across directive, contract and probe argv (v1.86)`），改动文件 28 个、`+1523/−8`；仅推 `origin`（SSH），未推 gitee。
- CI：run `46262629280`（head `fbd7812`）双腿 `success`；两腿 `SELFTEST: PASS 810/810`、`GATE REPORT scope=ci changed=28`、`TOTAL_FAIL=0`（日志原文行）。
- 回填：本节由 CI 双绿后的 docs-only 提交补入（§11.2）；该回填提交自身的 CI run 只作观察记录，不再回填。

## 11. artifacts

```artifacts
docs/CONTRACTS.md	repo
docs/CONTRACTS_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/directive-ob53-ob135-sweep.md	repo
docs/validation/directive-ob53-ob135-sweep_EN.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/00-briefing.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/01-arch/01-arch-design.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/02-impl-report.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/03-ruling-stop1.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/03-test-report.txt	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/05-pre-review.txt	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/06-scan.txt	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/06-scan-r2.txt	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/07-final-r1.txt	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/07-final-r2.txt	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/batch-1-glm.txt	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/batch-2-glm.txt	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/pre-review-input-list.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/temp-incident-8a.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/freedom-list.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/input-list.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/MANIFEST.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/SHA256SUMS.txt	repo
internal/adapters/ai_probe_copilot_executor.go	repo
internal/adapters/ai_probe_copilot_test.go	repo
```
