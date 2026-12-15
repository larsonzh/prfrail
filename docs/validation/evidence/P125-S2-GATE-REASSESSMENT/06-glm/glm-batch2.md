# P125 S2-GATE-REASSESSMENT · GLM 批量辅助 2（报告对双语镜像比对）

- 角色/模型：GLM 批量辅助 2 = `deep-reasoner` + `GLM-5.3-Flash (glm)`（不占 Copilot 预算）
- 日期：2026-12-16 · 工作区：`d:\LZProjects\prfrail`
- 对象：`docs/validation/s2-gate-reassessment.md`（CN）↔ `docs/validation/s2-gate-reassessment_EN.md`（EN）
- 方法：终端机械统计（`[regex]` 全文计数 + 围栏提取 + 差集比对）+ 两侧全文对读（`read_file` 全量）
- 探针：0（纯只读比对，无外部调用）
- 只读声明：本轮未修改任何文件、未提交、未推送；工作区零写入

## 一、核对表（核对项 / 方法 / 实测 / 结论）

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| LF 计数 | 全文 regex 计数 `\n` | CN=327 · EN=327 | 相等 ✅ |
| 标题序列（行号+级别） | 逐行扫描 `^#{1,6}\s` | 两侧完全一致：H1 L1；H2 L12/26/40/74/138/148/173/195/200/204/215/221/231/245/258/270/277/281/309（19 个）；H3 L44/54/62/68/78/88/100/109/120/130/152/159/167/311（14 个）；合计 34 个标题 | 序列逐项相等 ✅ |
| `**` 总数 | 全文 regex 计数 | CN=126 · EN=126 | 相等 ✅ |
| `|` 总数 | 全文 regex 计数 | CN=480 · EN=480 | 相等 ✅ |
| 空段计数 | 非空白字符数为零的段 | CN=80 · EN=80 | 相等 ✅ |
| 反引号总数 | 全文 regex 计数 | CN=442 · EN=442 | 相等 ✅ |
| 非空段计数（附加） | `(?m)^.+$` 计数 | CN=248 · EN=248 | 相等 ✅ |
| artifacts 围栏 | 提取 ```artifacts 内容逐字节比对 + 逐行格式校验 | 两侧各 1 个围栏、内容逐字节一致、各 21 条目、每行均为 `<路径>`+TAB+`repo`，违规条目=0 | 完全合规 ✅ |
| sixstage 围栏（§7） | 提取 ```sixstage 内容逐字节比对 | 两侧各 1 个围栏、逐字节一致（均为 ⑥ 独立扫描 r1 中文原文逐字转录，符合「围栏内不改写」）| 一致 ✅ |
| 数字/哈希锚点集合对称性 | 双侧抽取锚点集合取差集（`sha256:`、64 位十六进制、`fbfa79f`、`849/849`、各 4–5 位数字串） | 仅存于 CN：0 项；仅存于 EN：0 项（差集双空） | 完全对称 ✅ |
| EN 禁令措辞（7 式） | regex 全文扫描 | 见下表 | 见下 ✅ |

## 二、语义镜像逐节抽查（§1–§14）

| 节 | 抽查要点 | 结论 |
|---|---|---|
| 头部 L1–L10 | 切片性质/分级 [SLICE]/M/中高风险、日期 2026-12-15、主控与 ⑧ 载体 `DeepSeek V4.1 Flash (deepseek)` Max 全程一档、基线 `fbfa79f`/v1.96/849/849/`TOTAL_FAIL=0`/changed=0/ci changed=4、角色链全部模型与额度、环境、边界、全文口径总注 | 等价 ✅ |
| §1 结论摘要 | S-G1「建议维持『不通过』」= "Recommend maintaining \"not passed\""；S-G8 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false（承继 P124 §3）；缺口三项命名；`S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL` 建议态；UNCOVERED/pending；停点 1；收口「2 commit + 2 push、仅 origin SSH、绝不 gitee」 | 等价 ✅ |
| §2 停点 1 裁定转录 | a–e 五项全采逐项对应；EN "SELFTEST 849 and above"=「849 起」；「登记位第 33 次不变」= "registration position 33 unchanged"；盲审「触身份/⑦ 前/不附清单/另计 +1/常规档 Codex」全对应；执行裁定行（② 不派/③ G7-g/⑦ Sol Max 1+3 + Neon 同环/GLM ×3/⑧c 保留 tmp/P124/⑩ 报授权） | 等价 ✅ |
| §3 S-G1（含 3.1–3.4） | 依据链 5 条锚全对应（Q2=(a)、P76 §4、ADR-046、`CHECKLIST_v105.md` §四 层 1 行=EN "§4 tier-1 row"、AT-23 阶段 1 条件闭合、`runtime_agent.go:376`/`:465` 与 `:380`/`:499` 行号漂移如实并列、`agent_runner_policy.go:768/:775/:986/:987`、`cli.go:721`、`agent_runner_replay_store.go:382/:386-387`、`agent_runner_replay_store_windows.go:5-8`）；3.3 数字全对应（EXIT=0、ok=true、status=available、requestsUsed=1、DURATION_MS=19985、`sha256:a718e384…379a67c`、`251D87BE…FCEE`、597 B、探针 1/20 剩 19、五键 `PRESENT=False`、`ProofRail` MATCHES=0）；3.4 触发条件（permit 认领、R 发布、launch-intent→identity、六事实、三负例）与「当前基线仍未发生」结论对应 | 等价 ✅ |
| §4 S-G8（含 4.1–4.6） | 三因子全不成立；P2 细节（restricted-token 实测、单条 `Everyone (OI)(CI)W` ACE 即 REFUSED、非逐权枚举、`CONTRACTS.md:231`、`process_linux.go:63-69`）对应；4.2 七项口径 ①–⑦ 判定词逐项对应（通过/R-1/结构性不可执行 fail-closed）；4.3 四反例（2/2 PASS、`TestP116AclRehearsalWindows`、`TestManagedPolicyProofRefusedForDedicatedSubjectWindows`、30 PASS/2 SKIP、`TestStartManagedDedicatedNeverFallsBackWindows`、P123 7/7、`sha256:4185ae84…55694`、ce3-03 根因件 `agent_runner_policy_write_guard_windows.go:654/:807/:836/:848-849`、P124 裁定 b「同实例确定性 + 拒因恒同」、P112 冻结值 `sha256:3bc7b850…7fe5eb`、`CONTRACTS.md:228`）对应；4.4 四条推翻条件判定词（不适用/无触发证据×2/前提不成立）对应；4.5 缺口三项（P123 R-2、`CONTRACTS.md:235` 声明未接入、捆绑要求）对应；4.6 子片范围/退出判据/后续路径对应 | 等价 ✅ |
| §5 候选议题余项 | 三行议题（脚本手段判定/Flash 1214 ①⑤ 对照/反例③ 历史沿用）与「待用户裁定：立片或并入后续治理片」形态对应；来源引用（P122 §7 议题②③、v105 §四/§六 = EN "§4/§6"）对应 | 等价 ✅ |
| §6 门表零改动证明 | 6.1 两文件 SHA256（`07864149…E20A4FC`/`6CF72DCA…B4339C8A`）、字节 10221/11792、LF 计数 76×2 全一致；CN「LF 计数」=EN "LF count" 措辞合规；6.2 五件机械证据逐条对应；6.3 S-G1/S-G8 门表行判据句与依据链（P75 A2/ADR-045、P76 §6、P108 未改、P109 已装配、P110/P111 未改、P112 方向 2 收口、P121/P124 判定式 false、P122 重评建议、P123 接通 P1 装配半面）逐项对应 | 等价 ✅ |
| §7 审查链记录 | 表 10 行逐行对应（DESIGN: FINDINGS 已契期="already due"、实派 ≥1="dispatched ≥1"、常规档="standard tier"、Max 深度档="Max deep tier"、Extra High、GLM ×3 三用途标注、⑧ CN/EN 逐句镜像）；sixstage 围栏逐字节一致 | 等价 ✅ |
| §8 计量与账目 | 探针 0/额度 20 未动用/BYOK 不适用/审查额度串/R·D=0·0/环境/试点顺延（ADR-051 双轨①）/提交授权（仅 origin 绝不 gitee、本片未执行）全对应 | 等价 ✅ |
| §9 机械读数与门禁 | SELFTEST 849/849、⑨ 终值指针、步骤 0 基线（changed=0、ci changed=4）、G3(a) 六形状、G4b `unknown=[]`（改写规避、未扩白名单）、G7-b/f/g、G8-a/b、本地验证四命令全对应 | 等价 ✅ |
| §10 边界零触声明 | 9 条 bullet 逐条对应（v1.96、无新增 ADR/OB/DR、`tmp/P124-S2-SG8-REVALIDATION-2` 保留、sessbridge 零改动、临时件闭集 `tmp/P125-S2-GATE-REASSESSMENT/`） | 等价 ✅ |
| §11 ⑧a 自查 | 4 条全对应（证据形态固化、标注覆盖 §1/§3/§4/§5/§6.3、fail-closed、双语镜像核在 ⑧b） | 等价 ✅ |
| §12 提交与 CI | 「§11.2 回填槽」="backfill slot"；「由授权后的回填提交补入」="filled in by the backfill commit after authorization" | 等价 ✅ |
| §13 artifacts | 围栏逐字节一致、21 条目 TAB 格式合规；注释句对应 | 一致 ✅ |
| §14 派单记录 | 表 10 行逐行对应、「⑩ 回执机械读取后实填」="Filled after mechanical read at the ⑩ receipt"、尾注对应、`DOCS: DONE` 两侧均有 | 等价 ✅ |

## 三、EN 禁令措辞扫描明细

| 模式 | EN 正文命中 | EN 全文命中 | 说明 |
|---|---|---|---|
| `\d{2,}\s*行` | 0 | 1（L212，sixstage 围栏内） | 唯一命中为 ⑥ 原文逐字转录中的「数字 21 与『行』字紧邻」措辞；两侧围栏逐字节一致，属「围栏内不改写」既定形态，非 EN 正文措辞（见发现 F-1） |
| `\d{2,}\s*个?\s*文件` | 0 | 0 | — |
| `共\s*\d{2,}` | 0 | 0 | — |
| `待…回填` | 0 | 0 | EN 合规表达为 "backfill commit after authorization" |
| `尚未提交` | 0 | 0 | EN 合规表达为标题 "stopped at ⑩, not committed" |
| `待同轮授权` | 0 | 0 | — |
| `pending the push` | 0 | 0 | — |

## 四、发现清单

| 编号 | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| F-1 | Info（非 Medium+） | EN `s2-gate-reassessment_EN.md` L212（sixstage 围栏内） | 围栏内 ⑥ 原文逐字转录含「数字 21 与『行』字紧邻」的中文原措辞，机械扫描会命中 `\d{2,}\s*行` 模式。属「逐字转录、围栏内不改写」的既定形态：CN/EN 两侧围栏逐字节一致、与 CN 同位同文，非 EN 正文的翻译措辞，非漏译/误译，不构成禁令违规 | 无需处理；后续如有工具按禁令模式做全文件扫描，应将 sixstage 围栏（逐字转录原文）列为豁免区，避免误报 |
| — | — | — | 另备案：围栏内 ⑥ 原文的时点读数（其时形状读数 289/68/416 等）早于 ⑧a 定稿追加内容，与当前实测（327/80/442）不同；两侧一致保留原值，符合围栏不改写纪律，报告正文未引用该旧值，无被误读为现状的路径 | 无需处理 |

除此之外：未发现漏译、误译、数字/哈希/锚点不符或两侧语义不一致。

## 五、结论

机械形状六项全等、标题序列逐项相等、artifacts 围栏逐字节一致且 21 条目 TAB 格式零违规、sixstage 围栏逐字节一致、数字/哈希锚点差集双空、EN 正文禁令措辞零命中、§1–§14 逐节语义等价（含六处建议句标注、UNCOVERED/pending、fail-closed、S-G1/S-G8 结论与全部否定词）。

GLM-BATCH2: COMPLETE
