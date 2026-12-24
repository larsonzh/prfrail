# P138 停点 1 五项候选（主控回执：推荐 + 风险标注；待用户真实裁定）

> 依据：起跑消息〇「停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）」；① 实现方案书 `01-plan/01-proposal-r1.md`（`deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 读）。本文件只给推荐与风险，不构成裁定；用户裁定前不得进入 ②。

## a 实现方案书 + ⑦ 锁定复核

**方案要点（出自 01-proposal-r1）**
- 接线点：`agent_runner_replay_store.go` 新增 L/T 两个槽读 hook（`replayStoreSlotReadLaunchHook` / `replayStoreSlotReadTerminalHook`）与 store 级读分派（三条件 = 构建位 + 本 store `slotsActive` + hook 非 nil）；抽公共槽发布体并新增 L/T 发布包装（payload = canonical JSON + `'\n'`，与既有记录逐字节一致）；`launches.go` 的 `RecordLaunchReceipt`（含碰撞环）、`LaunchReceipt`、`RecordLaunchIdentity`（仅 intent 读）与 `terminals.go` 的 `RecordTerminalIntent`（含碰撞环）、`TerminalIntent`、`RecordTerminalClosure`（仅 intent 读）改走分派；`agent_runner_terminal_publisher.go` 经 store 方法自然覆盖；identity/closure 写读保持普通 no-replace。
- 预建全集（F-4）：保持 `prebuild-set.jsonl` 既有 7 字段与 schemaVersion `"1"`，`requestIds` 派生每 ID 4 槽（固定序 R、C、L、T：`requests/request.*`、`completions/completion.*`、`launches/intent.*`、`terminals/terminal-intent.*`）；`firstReplayPrebuild` / `verifyReplayPrebuildSetSlots` 循环自然覆盖 L/T；空槽（payloadLen=0）与未提交中间态 absent 不判 corruption；旧版仅 R/C 的已存在 prebuild-set 重开时 L/T 槽缺失 ⇒ corruption fail-closed（契约「分配记录已持久化而槽缺失 = corruption」直接推论，不写迁移代码）。
- 读取分派与 F-7：仅 intent 精确路径走槽读；identity/closure 恒走普通加载器；无目录扫描/通配；槽头校验顺序沿用 magic → 长度类 → bound → 严格 JSON → record decode → requestId；空槽/中间态 absent，其余 corruption。
- 行为守恒：`PublicationDurabilityFor(windows,"",Launch/Terminal)` 恒 unproven（证据集零增填）；`activateReplaySlotsLocked` 不抬升 L/T durability；`RecordLaunchReceipt` / `RecordTerminalIntent` 门禁次序与拒绝串（`%w: launch receipt publication` / `%w: terminal intent publication`）逐字不变；默认构建走普通路径；P135 提升腿维持阻断。
- 钉住测试：保留 B7 反外推守恒既有 2 项 + 新增 L/T 槽接线正反例（形状/空槽 absent/二次写拒绝/预建含 L/T/缺 L/T 槽 corruption/创建失败 fail-closed/校验顺序/未证门禁拒绝且零写/F-7 双向混存隔离/默认构建 hook 为 nil）。
- F-3 / F-7：零契约改动；F-3 以实现三条件激活判定承载（L/T 激活后按槽头判定、未激活维持普通路径）；F-7 以类型化精确路径分派 + 双向负测落地。

**推荐**：采纳 ① 实现方案书（01-proposal-r1）作为 ② 执行依据；⑦ 维持起跑消息锁定授权（`GPT-6.2 Sol (copilot)` Max 深度档高风险 1+4 + `Gemini 4 Neon (copilot)` Extra High 交叉 1 双腿同环；第 2、3 次复审收窄输入，第 4 次只核第 3 次 Medium+ 闭合路径）。

**风险标注**
- **M-1（中，需在 a 中一并裁定处置口径）**：`agent_runner_native_p136_windows_test.go`（构建标签 `p136native && windows && c6slot`）的 helper 在 prebuild 激活 store 后手动抬升 L/T durability 调 `RecordLaunchReceipt` / `RecordTerminalIntent`，期望命中普通 no-replace 阶段 token；接线后该臂会改走槽路径并导致该具名测试失败。方案书建议：不改 P136 证据结论与 `tools/p136-rig`（冻结只读），仅最小改造该 helper（L/T 类不 prebuild，按 `c6UnprovenStore` 同型 seam 抬升 R durability，使 L/T 仍走 plain-link 路径），并登记「P136 装置继续测 plain-link 机制、生产 L/T 槽机制由 P139 取证」。备选 = 不改该测试并登记已知边界（则带 `p136native` 标签复跑会失败）。请用户在裁定中明确取哪条。
- **M-2（中低）**：旧版仅含 R/C 的 prebuild-set 跨版本重开 ⇒ L/T 槽缺失按 corruption fail-closed。推荐接受并登记（run 级 store-local 记录，跨二进制重开旧 run root 非正常生命周期；补建会违反「永不重建」）。备选 = 升 schemaVersion 并加显式 slots 字段（引入双版本与第二真值源）。
- **M-3（低）**：既有 `TestC6PrebuildSetRecordFieldsAreExact` 7 键断言保持不动；`TestC6PrebuildCreatesFullSetAndIsIdempotent` 等 2 槽断言需扩为 4 槽（配套钉住测试，允许改动）。
- **M-4（低）**：`agent_runner_launch_receipt_test.go` patch `replayStoreLoadLaunchReceipt` 变量；读分派在非激活时回落该变量，兼容不变。
- **成本**：⑦ 深水轮为最大消耗项；已按起跑消息预授权 Max 档，全档不加轮（② 升级条款为唯一例外且须 ADR 登记）。

**推荐**：采纳方案书 + 如上 M-1 / M-2 处置口径；⑦ 锁定复核维持不重开。

## b 双语守恒计划

- 本片产出 **报告对** `docs/validation/p138-s2-lt-durability-slot-wiring{,_EN}.md`（含 §12 回填槽）与台账/DEV_PLAN 双语镜像；CN/EN 严格同序同型（`##` 标题数、`**`/`|`/空行/反引号计数一致），`artifacts` 围栏逐字节相同，`sixstage` 围栏五段齐全且末行结论一致；`git diff --numstat` 双语对称；G3(a) 对称；G4b 新字改写规避、`unknown=[]`；G6-4 规避「数字 + 行」措辞；`.md` = UTF-8 with BOM + LF、`.json` = without BOM + LF。

**推荐**：采纳。**风险**：低（仅文档镜像纪律，已有双语门禁覆盖）。

## c 波及面与文档同步清单

- 必改：生产代码 `internal/adapters/**`（槽发布函数族扩展 + 预建全集 + 读取分派；c6slot 构建面）+ 配套钉住测试（守恒 + 正反例；含 M-1 若采纳）；报告对 `docs/validation/p138-s2-lt-durability-slot-wiring{,_EN}.md`；证据包 `docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/`（`MANIFEST.md` + `SHA256SUMS.txt` 同轮）；台账 P138 段（步骤 0 已新增，待回填状态/完成记录）；`docs/DEV_PLAN{,_EN}.md` P1.9（步骤 0 已追加 P138 行，闭环时 `[ ]`→`[x]`）；`docs/ADR_REGISTER{,_EN}.md` 按需（ADR-065：仅 ② 升级条款触发时比照登记）；`tools/gates/cjk-newwords.txt` 按需（unknown 即停报）。
- 零改动声明：`docs/CONTRACTS{,_EN}.md`（P137 已修订，本片零契约改动）、准则（v1.99）、门表 s1-exit、schemas 与 fixtures（157）、`tools/gates/**` 判据本体、v117 及更早快照、P125–P137 报告对与证据包、README、INSTALLATION{,_EN}、OPERATIONS{,_EN}、ARCHITECTURE / BUSINESS_WORKFLOWS（若连带波及 ⇒ 停报）、SECURITY（若连带信任边界 ⇒ 停报）、sessbridge、`tmp/P135-S2-REAL-DISPATCH-PILOT/`（工作集只读）、`tools/p136-rig/`（冻结只读）。

**推荐**：采纳（更正 ① 方案书 §8c 的「DEV_PLAN P1.9 无新增」口径：步骤 0 已按起跑消息 §七追加 P138 行；本片报告对与台账/DEV_PLAN 均需双语同步）。**风险**：低。

## d 环境确认

- Windows 本机；不开 Ubuntu VM、不开网络代理（`GOOS=linux go vet ./...` 对向覆盖编译面，CI ubuntu 腿补真实测试）；探针 0；提升腿由用户本人执行（P135 先例，时点由用户定）。
- ⑨ 验证口径：三作用域 `TOTAL_FAIL=0` + `SELFTEST: PASS 849/849` + `gofmt -l` 空 + `go build ./...` + `go vet ./...` + `GOOS=linux go vet ./...` + `go test -count=1 ./...`（15 包全 `ok`）+ c6slot 构建面 `go vet -tags c6slot ./internal/adapters/...` 与 `go test -tags c6slot -count=1 ./internal/adapters/...`（受改动面聚焦/全包）+ `npm contracts`（157）+ 双语六形状 + numstat 对称 + G4b `unknown=[]`。若裁定 M-1 改造 P136 helper，另跑 `go test -tags "p136native windows c6slot" -run <聚焦>`（不重建 P136 冻结证据包）。

**推荐**：确认。**风险**：低（c6slot 标签下适配器包测试时长可能偏高，属既有基线）。

## e 轮次确认

- ① = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1（已用 1 读）；② = `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 必派；③ = `prfrail-tester` + `Flash` 必派 ≥1（G7-g）；⑤ = `deep-reasoner` + `V4 Pro` 1+1；⑥ = `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 必做；盲审 = 必抽 1 次（触「停机」触发词——发布/槽写入语义；⑦ 前、不附清单、另计 +1、Codex 常规档、不推进窗口）；⑦ = `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档高风险 1+4 + `Gemini 4 Neon (copilot)` Extra High 交叉 1（双腿同环，第 2/3 读收窄、第 4 读只核第 3 次 Medium+ 闭合路径）；⑧ = `prfrail-documenter` + `Flash` 实派；批量辅助 = `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3（按需实派、未派如实登记）；探针 0；全档不加轮（② 升级条款为唯一例外：仅当 ⑦ 复审额度用尽且残余问题缺口较大时，② 整改角色可由 Flash 临时升 `V4 Pro`，下不为例、须 ADR 登记、不得作先例）。

**推荐**：锁定（与起跑消息一致）。**风险**：⑦ 深水轮上限内须收敛；建议第 2/3 读即收窄输入以控成本。

---

**状态**：停点 1 真实停点；以上五项待用户裁定，裁定前不进入 ②。
