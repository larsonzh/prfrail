# P124 审查发现整改对照（⑤ / ⑥ / 盲审 / ⑦ r1）

本文件逐条记录审查发现、整改动作与证据路径，供 ⑧a 自查及 ⑦ r2 复审使用；审查方原始消息均逐字归档于 `04-reviews/`，未改写。

## 1 ⑦ 主读 r1（`GPT-6.2 Sol (copilot)` Max，`09-final-review-sol-r1.md`）

时点说明：本节为 r1 时点记录；其中脚本 SHA、范围证据与报告路径引用按 r1 时点保留，后续轮次整改见 §6–§8 与 ⑨ 成稿。

| 严重度 | 发现 | 整改与证据 |
|---|---|---|
| High | 报告 P1 写「按 P123 口径成立」与 P114「观测切换为受管身份」不符；须改为装配半面已证、P1 整体不成立 | 已改报告 §1/§3/§9：P1 **不成立**（装配半面在库；Step 6b 仍 current-only；生产无选择面 `cli.go:721`）；判定式仍 false；`06-report/report-draft-zh.md` |
| Medium | `run-elevated.ps1` 把清理枚举异常写成零残留；`cmdkey` 未查退出码；目录枚举静默忽略错误 | 已加 `cleanupErrors` / `rehearsalCaptured` / `rehearsalRelocationError` / `isolatedCleaned` / `isolatedRetained`；失败使 `ok=false` 并保留读数；r1 时点脚本 SHA256 `591202B704806E4C3A9F3240EE83B5AA1A923B13996708CD4E93519D12DF126D`（终态见 §8 `28037FEE...A300E4`）；Parser 0 错误；非提升复验 exit 2；证据 `05-gates/elevated-runner-hardening-check.txt` |
| Medium | `p116_acl_rehearsal_windows_test.go:207` 硬编码他片目录，排练会重建 P116 目录 | 本片零测试代码改动（不派 ②）：r2 指出事后搬移非隔离，已改为**运行前隔离**：`run-elevated.ps1` 把经核对的基线提交 `da971f2` 的 `git archive` 解到 `05-elevated/isolated-repo` 并在其中跑三条提升腿（硬编码路径落在 P124 内，真实 `tmp/P116-S2-ACL-PROVISION` 零触碰）；仅 guard 腿确认通过才搬移 `rehearsal-guard` 到 `05-elevated/rehearsal-guard` 并清理隔离副本；失败保留隔离副本原路径、`ok=false`、不覆盖既有证据；已存在 `isolated-repo`/`isolated-repo.zip`/`rehearsal-guard` 时 exit 5；源码区（`internal`/`tools`/go.mod/go.sum）与 HEAD 不一致时 exit 6 拒绝；README 已注明；提升腿按裁定由用户执行一次回传 |
| Medium | 「tracked 仅」缺 §11.3 范围实证（需改前文本 + 改后文本 + 统一 diff + 归一化前后 SHA256） | 生成 `05-gates/scope-evidence.md`（脚本 `05-gates/make-scope-evidence.js`）：双语台账 hunk 改前/改后文本、统一 diff、归一化（UTF-8 BOM + LF）与 raw SHA256；r1 时点 `git diff --name-only HEAD` 仅两条台账文件（Neon M-1 整改后 scope 覆盖 4 件）；review 时点快照，⑨ 成稿后刷新 |
| Medium | 「Go 1.27.0 本机 / go.mod 1.22 工具链语义，CI 对齐」与 CI `GO_VERSION=1.22.12` 不符 | 区分模块声明/本机/CI：`go.mod` go 1.22、本机 go1.27.0、CI 1.22.12；以离线缓存 `GOTOOLCHAIN=go1.22.12` 复跑验证（15 包 ok、Linux vet/build 绿、contracts 4/0）；证据 `05-gates/04-local-validation-go1.22.12.txt`、`04-local-validation-go1.27.0.txt`、`04b-go-toolchain-evidence.txt`；报告 §9/§10/§16 已更新 |
| Medium | 头部把盲审与 ⑦ 主读混写为 Sol；台账指定盲审为 `GPT-5.3-Codex` 常规档 | 头部及 §8/§10/§19 按授权分列：盲审 `GPT-5.3-Codex (copilot)` 常规档；⑦ 主读 `GPT-6.2 Sol (copilot)` Max；⑦ 交叉 `Gemini 4 Neon (copilot)` Extra High；实派以 transcript 机械读取为准 |
| Medium | `02-host-auth-credential-recheck.txt:12` 含 `User:`/`Target:` 账户标识，违反 §7.3 | 已把 `03-precheck/02-host-auth-credential-recheck.{raw,txt}` 与 `precheck.ps1` 改为只保留匹配计数（`MATCHES=3`），删除账户/目标串；报告 §14 记录；复扫无 `LegacyGeneric`/`User:` 账户行 |
| Medium | 原稿缺 §11.3 的流水线、异常、输入隔离、⑧a 自查、可证伪性、清洁、先例核对与五列派单表 | 已在 `report-draft-zh.md` 补入 §8 流水线、§9 异常与兜底、§11 审查结论摘要（含 ⑥ r2 sixstage 逐字围栏）、§12 ⑧a 自查、§13 A-NN、§14 输入隔离、§15 可证伪性、§16 门禁、§17 ⑧c 清洁、§18 成本、§19 五列派单表、§20 未执行事项、§21 先例禁用核对、§22 下一步、§23 提交/CI/artifacts |
| Low | 「grant 一个 right 即 REFUSED」实际是单条 `W` 授权，不是逐权实测；也不覆盖 dedicated ACL 供给面 | 报告 §1/§3/§5/§6 均限定为「对策略目录授单条 `Everyone (OI)(CI)W` ACE」，并声明该旁证仅覆盖 restricted 面、不覆盖 dedicated ACL 供给面 |
| Low | ④应写明 Step 6b 未执行，不记成运行失败 | 报告 §6 行④改为「Step 6b 未执行（未提交 run；结构性未达，不是运行失败）」；未把 ③–⑦ 写作运行失败或通过 |

## 2 ⑤ 预审（`DeepSeek V4 Pro (deepseek)`）

| 轮次 | 发现 | 处置 |
|---|---|---|
| r1 | INFO：缺「推翻条件核查 + 协议先行子片立项建议」章节 | 报告 §6（四推翻条件逐项）与 §7（缺口三项 + 候选名/范围/退出）已固化 |
| r2 | LOW：§6 「S1 两形态REFUSED」缺空格 | 已改为「S1 两形态 REFUSED」 |
| r2 | LOW：`01-plan/01-revalidation-plan.md` F1 仍写 `runtime_agent.go:1661` | 已统一为 `:1660`（同函数声明行），并在计划表注明 ⑤ r2 校准 |

## 3 ⑥ 独立扫描（`MAI Code 2 Flash (copilot)`）

| 轮次 | 发现 | 处置 |
|---|---|---|
| r1 | MEDIUM：双语台账状态/停点 1 行仍为「待裁定」 | 已同步 `docs/t027/REMAINING_SLICES{,_EN}.md` 为停点 1 已裁定（a1+a4）并复验镜像 G3(a) PASS；r2 PASS |
| r2 | UNCOVERED：提升腿回传产物未出现 | 报告反例①②/§9/§20 均按 pending 如实标注，不写 PASS |

## 4 盲审（`GPT-5.3-Codex (copilot)` 常规档，不附清单）

| 发现 | 处置 |
|---|---|
| Low #1：`03-run/chain-host.json` 内 p121 标识漂移 | 不重跑探针（余 19 不自行动用）；`03-run/README.md` 记录成因、影响与不重跑理由；报告 §9 登记 |
| Low #2：`gate-readings-index.txt` 预暂存失败与基线通过并存，时序未解释 | 报告 §16 明确时点：该快照为 index scope `changed=0` + G5(f) 未暂存修改所致，早于 ⑨ 精确暂存；最终以 ⑨ 复跑读数为准 |

## 5 ③ 测试报告 FINDINGS（`03-run/03-tester-report.md`）

| 编号 | 发现 | 处置 |
|---|---|---|
| 1–3 | 提升腿待执行；P2/P3 结构性不可执行；run 未提交 | 报告如实保留（§4/§5/§20） |
| 4 | 捕获时 `gofmt -l .` 列出 tmp 探针（CRLF 前态） | 已归一化并重跑（gofmt 空），③ 报告主控注记保留；不涉及生产代码 |
| 5 | pinned CLI 元数据 1.0.83 vs `--version` 1.0.85 | 报告 §9/§10 如实登记；SHA256/大小命中 pin |
| 6 | `02-stderr.txt` 包装 661 B vs raw 0 B | 报告 §9/§20 登记；`03-run/README.md` 说明 |
| 7 | `03-precheck/03` 与 `04` 重复 `-Section install` | 报告 §9 登记；不影响 admin-owned 只读结论 |

## 6 ⑦ 主读 r2（`RE-REVIEW: FINDINGS`）整改

| 严重度 | 发现 | 整改与证据 |
|---|---|---|
| Medium | P116 隔离 NOT CLOSED：仅检查旧子目录、事后搬移不等于运行前隔离；且可能删除既有 P116 父目录 | 已改为运行前隔离：`run-elevated.ps1` 以 `git archive HEAD` 解出 `05-elevated/isolated-repo` 并在其中执行三条提升腿；硬编码 `tmp/P116-S2-ACL-PROVISION/rehearsal-guard` 落在隔离副本内，真实工作区该路径零触碰、不删除任何既有父目录；`isolated-repo`/`isolated-repo.zip`/`rehearsal-guard` 已存在时 exit 5 不覆盖；无测试代码改动 |
| Medium | r2 新增：搬移不区分 guard 成败；失败需保留原路径（`Invoke-P116AclRehearsal.ps1:278` 保留原树、`revert-policy-acl.ps1:66` 校验原绝对路径） | 仅 `$guardOk`（exit 0 + PASS 且无 SKIP）才搬移 `rehearsal-guard` 到 `05-elevated/rehearsal-guard`；失败时保留整个隔离副本（`isolatedRetained=true`、`ok=false`），不搬移、不覆盖；搬移失败记 `rehearsalRelocationError` 并保留隔离副本；`ok` 还要求 `isolatedCleaned=true` 且 `isolatedRetained=false` |
| Medium | r2 新增：`make-scope-evidence.js` 路径/哈希用 HEAD vs worktree，hunk/numstat 用索引 vs worktree，⑨ 暂存后 hunk 会消失 | 已统一基线：review 模式统一 HEAD vs worktree（`git diff HEAD -- numstat/-U3`）；新增 `--staged` 模式（⑨ 用）：清单/哈希/diff/numstat 统一 HEAD vs index，新文件以整文件索引 SHA256 记录（§11.3 新文件例外）；输出 `scope-evidence-final.md`；详见 `05-gates/make-scope-evidence.js`、`scope-evidence.md` |
| Low | 报告 §14「`cmdkey` 仅计数」应限定 host-auth；BYOK 分支有命中时仍输出原行 | `precheck.ps1` 的 BYOK 分支已改为仅输出 `MATCHES=N`，不转录命中行；报告 §14 改为两分支均计数 |

## 7 ⑦ 主读 r3（`RE-REVIEW: FINDINGS`）整改

| 严重度 | 发现 | 整改与证据 |
|---|---|---|
| Medium | r2 第 2 项未闭环：拒绝覆盖检查未含四份输出文件；重试会截断旧日志/摘要 | `run-elevated.ps1` 在执行前把 `elevated-guard-test.txt`、`elevated-a1-tests.txt`、`guard-a1.txt`、`elevated-summary.json` 与 `isolated-repo`/`isolated-repo.zip`/`rehearsal-guard` 一并纳入 exit 5 拒绝清单；README 明确重试前须归档旧输出 |
| Medium | ⑧c 计划删除整个 tmp 目录；若回滚失败，保留在 `isolated-repo` 的原路径恢复树会被删（`revert-policy-acl.ps1:66` 校验原绝对路径） | 报告 §17 新增保留优先规则：若 `isolatedRetained=true`、`rehearsalRelocationError` 非空或 `cleanupErrors` 非空，停止 ⑧c，不迁移、不删除 `isolated-repo` 及恢复树，保留原路径并回停点处理；README 同步 |
| Medium | 归档的是执行时 HEAD；干净但已推进的 HEAD 仍可 ok=true，摘要未记录归档提交 | `run-elevated.ps1` 增 `-BaselineCommit`（默认 `da971f2`）：解析完整 SHA、校验存在、为 HEAD 祖先、源码路径（`internal`/`tools`/`go.mod`/`go.sum`）与基线一致；`git archive $baselineFull`；摘要新增 `baselineCommitRequested`、`baselineCommitFull`、`headAtRun` |
| Low | `--staged` 对 `.txt`/`.json` 也加 BOM，与仓库编码约定不符 | `make-scope-evidence.js` 归一化改为按扩展名：`.md`/`.ps1` UTF-8 BOM+LF，`.txt`/`.json`/`.js`/`.go`/`.cmd` UTF-8 无 BOM+LF，`.raw` 原字节不改；用临时 git 索引实测 `--staged` 输出 HEAD vs index 快照正常且真实 index 保持 0 staged |

## 8 r4 / r5 与用户裁定 B 记录

- r4 三项整改：M1 README 与报告 §17 保留优先规则对齐；M2 `run-elevated.ps1` 要求解析结果严格等于 `da971f294fe15f30b6d263e84313f25f70528d78`（exit 6）；L1 README 增加证据包 `-File` 路径。
- r5（用户 2026-12-15 裁定 A 授权额度外收窄复审，新窗口第 1 例）：`RE-REVIEW: FINDINGS`；M1/M2/L1 三项 CLOSED；新增 2 Medium（README 旧日志备份/解除阻塞表述冲突；单代码块含两命令）。
- 用户 2026-12-15 裁定 B：主控亲修 README 两项文本、免 r6 复审、独立性降低（不得作先例；freedom-list F-13）、由 Neon 交叉 1 读复核覆盖；⑦ 主读终态结论保持 r5 `RE-REVIEW: FINDINGS` 原文不改写；`run-elevated.ps1` 零改动（SHA256 `28037FEE01B913F9E14E16E27AA65175CB2BB01ECB8602831725074444A300E4`）。
- Neon 交叉 1 读（`04-reviews/18-neon-cross-review.md`）：`CROSS-REVIEW: FINDINGS`（3 Medium + 4 Low）；按用户 2026-12-15 裁定全量修复、免追加读、独立性降低（不得作先例；freedom-list F-14；OB-159 五字段双语登记）。
- 顾问独立复核（GLM 批 3，`04-reviews/20-advisor-glm-batch3.md`）：`ADVISOR REVIEW: FINDINGS`（Medium 1 + Low 1）；Medium（本节 L10「最终」标签与 L12 r1 时点描述）已随本回填修正，Low（§19 机械头与 stdout 时序漂移）由 ⑧b 刷新 §19 表与机械头关闭。
- 机械证据：`05-gates/r5-readme-fix-check.txt`（PASS）、`05-gates/elevated-runner-hardening-check.txt`（README 前后 SHA + diff + runner hash 不变）。

