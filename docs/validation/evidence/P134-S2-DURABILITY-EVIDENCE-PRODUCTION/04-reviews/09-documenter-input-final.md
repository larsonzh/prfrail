# P134 ⑧a 文档落地输入包（最终版 · prfrail-documenter · DeepSeek V4.1 Flash · 2026-12-22）

> 本文件取代旧 `09-documenter-input.md`（旧文件为 r4 前版本，已被 r4/r5/fix7/fix8 裁定覆盖，不得作为事实依据，也不得复制进证据包）。先读 `docs/validation/p133-s2-byok-acl-admission.md` 与 `_EN.md` 作为结构模板。

## 任务
为切片 P134 `S2-DURABILITY-EVIDENCE-PRODUCTION` 完成 ⑧a 文档回写与证据包归档（未 commit/push；停于 ⑩ 报「2 commit + 2 push」授权）。报告必须如实标注：**「⑦ r5 FINDINGS（2M+1L）经 fix8 闭合（② V4 Pro 整改（ADR-061）+ ③⑤ 复核、⑦ 未再读）；不宣称通过、不宣称解锁」**。

## 交付物（全部落盘、编码合规、双语逐行镜像）

1. **报告对**：`docs/validation/p134-s2-durability-evidence-production.md` / `_EN.md`（结构仿 P133 报告）：
   - §1 结论摘要（不宣称通过/解锁；② 生产仍 false；证据只代表前提 P）。
   - §2 停点 1 裁定转录（方案 X、关键决策 B：本片与当前生产构建不启用 c6slot、⑦ 锁定、a/b/c/d/e）。
   - §3 实现方案与落地：`agent_runner_replay_store_c6_evidence.go`（`windows && c6slot`，1 条 `{windows,"",request-completion}` 证据）；`agent_runner_replay_store_c6_enable.go`（初始 unproven/激活门/卷前提）；`agent_runner_replay_store_windows.go`（`replayStoreC6SlotBuild` 运行时标志）；默认构建 fail-closed；机械可验 `PublicationDurabilityFor("windows","",RecordClassRequestCompletion)==proven`（仅 c6slot 构建）；fix1–fix6 类级整扫；fix7（`New-P134Evidence.ps1` 删除 `-Replace` 与回滚重命名分支 → 仅干净 `-Out`、存在即拒绝、单写者纪律；M1 build tag 分文件显式 unproven 禁被测结果 `t.Skip`；M2 独立 kernel32 卷探针非固定 NTFS 显式 SKIP；L1 verifier 原始输出按声明清单逐件校验；L2 整数范围收紧 Int32 结构化失败）；fix8（M1 归档入口检查 `$args`/`UnboundArguments` 拒绝任何开关参数 + 静态 15 令牌零残留 + 全新目标 `-Replace`/未知开关反例；M2 残留扫描 `Get-P134RecursiveItems` 全树递归不跟随 reparse point + 嵌套 staging 反例；L1 verifier stdout/exit 读取 try/catch 结构化摘要 + FileShare.None 双反例）。
   - §4 本地验证与机械读数（最终）：
     * 双 shell `Test-P134Rig.ps1`：PS5.1 `checks=75 failures=0`、pwsh 7 `checks=75 failures=0`（日志 `04-build-fix8/10-rig-ps51.txt` / `11-rig-pwsh.txt`；历史 `01` 首次 3 失败为夹具 rounds 误用，已修正）。
     * 矩阵 `05-evidence-fix8` 50 轮：`verdict=proven`、`rounds=50`、`cells=10`、`roundsPerCell=5`、`allowedSetOk=true`、`decisionCellsMechanismOk=true`、`gateOk=true`、负 20/20、正 10/10、corruption=0、orphan=0、prebuildReopenOk=true、slotBytesUnchanged=true、stateInspectConsistent=true、journalChainOk=true、counterexamples=0；双 shell verdict PASS（`21/22`）。
     * clean `-Out` 归档：显式重命名旧 `05-evidence`→`05-evidence-fix7-final`，新建 `05-evidence`（309 文件，无 `replacedIdentity`）；双 shell verdict PASS（`23`–`25`）。
     * gofmt 空；`go build ./...`、`go vet`（默认/c6slot/`p134native,c6slot`）、`GOOS=linux go vet`（默认/c6slot）exit 0；定向测试双变体 PASS（最终全量 Go 测试读数由 ⑨ 回填）。
     * 三作用域门禁 `TOTAL_FAIL=0`（`30/31/32`）；SELFTEST `PASS 849/849`（`33`）；contracts `npm test` 4/4（`34`）；`git diff --cached --check` exit 0。
   - §5 门表零改动证明（`docs/validation/s1-exit{,_EN}.md` 零改动）+ 法则文本零改动声明：`docs/DELIVERY_DIRECTIVE{,_EN}.md` 仅记录态追加（OB-165 / OB-166 行 + 同类额度例外挂账 P134 r4/r5 行，共 +4 行/文件；v1.99 规则正文/版本不变）。
   - §6 审查链记录 + Section A–E：① V4 Pro、② Flash fix1–fix6 + fix7（协调者）+ fix8（② 临时升 V4 Pro，ADR-061）、③ r1/r2（fix7）/r3（fix8）、⑤ r1/r2（fix7）/r3（fix7）/r4（fix8）、⑥ MAI 2 读、盲审 1、⑦ Sol r1–r5、GLM batch1、可选 Neon 未派发（如实登记）、无 ⑦ 再读（用户裁定）。
     * r4 `FINAL REVIEW: FINDINGS`：r3 C1/H1 NOT CLOSED 以 2 HIGH 计 + 2 MEDIUM（M1/M2）+ 2 LOW（L1/L2）；r3 H2/M1–M4/LOW CLOSED。
     * fix7 后 r5 `FINAL REVIEW: FINDINGS`：C1/H1/M1/M2/L1/L2 全 CLOSED；新增 2 MEDIUM（M1 参数反例/静态符号；M2 残留扫描非递归）+ 1 LOW（读原始输出未捕获）。
     * fix8 后 ③ `PASS WITH FINDINGS`（0 C/H/M，4 LOW 非阻断）；⑤ `PRE-REVIEW: PASS WITH NOTES`（0 C/H/M，1 LOW 非阻断）；无 ⑦ 再读。
     * r1/r2/r3 历史：1C+2H+3M / 1C+2H+4M+1L / 1C+2H+4M+1L（均 closed/remediated 由后续 fix4/fix5/fix6）。
   - §7 残余、未覆盖与边界登记：GLM batch1 3 LOW；r5 2M+1L 经 fix8 闭合；③ 4 LOW / ⑤ 1 LOW 非阻断；已知限制：无 gcc 未跑 `go test -race`；原生 Go 测试改动 tags `p134native && windows && c6slot` 不进默认 CI；〇.5 用户腿未完成（BYOK secret 腿、提升态 ACL/准入证明腿、`Set-P133AdmissionState -Set`；正式准入状态未安装 ⇒ ② 仍 false）；证据只代表前提 P（进程级 kill、非断电、单主机 Windows 24H2/NTFS），不外推 launch/terminal/其它平台/文件系统/共享卷/提升态/长期保证；§7.5 修订片候选义务维持挂账（OB-165/OB-166，v1.98 窗口第 3/4 例）。
   - §8 计量与账目（六字段派单回执件 `06-dispatch-receipts/`；**R = 0、D = 2**：D-1 v114 未暂存改动（已 restore，blob `57e32e38cd093020e6ae1f6799feaa2f226749dc`）、D-2 %TEMP% 诊断残留 4 项（已取证清理）；额度口径披露：含成 2026-12-22 ② 临时升 V4 Pro（ADR-061）仅 fix8，升级非降级、不占 Copilot 预算）。
   - §9 机械读数与门禁（含「⑨ 回填槽」：三作用域/SELFTEST/G3/G4b/G7/G8/最终全量测试读数，先给当前读数并标注待 ⑨ 回填）。
   - §10 边界零触声明（CONTRACTS/schemas/fixtures 157/`tools/gates/**`/门表零改动；`DELIVERY_DIRECTIVE` 仅记录态追加；v114 未改；P124–P133 冻结；sessbridge 零改动；探针 0；临时件闭集 `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/`）。
   - §11 ⑧a 自查与例外登记（OB-165/OB-166 §1.7.4 五要素/§7.8.5 五字段/不得作先例；ADR-061 ② 临时升 V4 Pro（升级非降级、不占 Copilot 预算、不得作先例、fix8 后恢复白名单）；§7.5 修订片候选；D-1/D-2）。
   - §12 异常与兜底记录（D-1 v114 restore、D-2 %TEMP% 诊断残留取证清理、全量测试首轮 10m 超时观察→30m 隔离重跑 PASS、归档 `-Replace` 工作区 watcher 瞬态 access denied→fix6 重试 helper→fix7 删除 replace 面、IDE 告警清理、r5→fix8 闭合口径）。
   - §13 提交与 CI 回填槽（空/待用户授权，不写任何提交事实）。
   - §14 变更清单（`artifacts` 围栏，列全部暂存路径，repo 标记；最终以 `git diff --cached --name-only` 为准，当前 36 路径，⑧a 后新增报告/证据包/台账/DEV_PLAN）。
   - §15 派单记录（五列表；⑦ 含 r4/r5 + Neon 未派发、无再读；GLM batch1）。
   - 双语逐行镜像（行数/`**`/`|`/反引号数一致）； `.md` = UTF-8 BOM + LF；避免 G6-4「数字 + 行」措辞；避免表格裸竖线；G4b 新 CJK 字规避（unknown 改写规避，不扩 `tools/gates/cjk-newwords.txt`，若确需扩则停下报主控）。

2. **证据包** `docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/`：
   - `05-evidence/**`：从 `tmp/.../05-evidence` 复制最终 fix8 证据（309 文件；含 premise/rounds 50/journal/matrix/verifier 原始输出）。
   - `00-briefing.md`、`input-list.md`、`freedom-list.md`、`00-step0/`、`01-plan/`、`02-stop1/`、`03-verify/`（筛选关键）、`03-preimpl/`。
   - `04-reviews/`：输入包与结论（`03-verify-r1/r2/r3-input`+findings、`05-pre-review-r1..r4-input`+findings、`06-*`、`07-blind-input`、`07-input-r1..r5`、`07-r3/r4/r5-review-findings`、`08-glm-batch1-input/findings`、`09-documenter-input-final`、`07-r4.diff`/`07-r5.diff`/`08-fix8.diff` 与对应 numstat 按体积可控复制或说明省略）；新建 `findings-index.md`、`review-chain-index.md`。
   - `06-dispatch-receipts/**`（全部 json 回执，含 r4/r5、fix8、03 r3、05 r4）。
   - `08-ruling/**`（`02-stop-ruling-notes.md` + v114 违规/恢复证据 5 件；排除 `.js` 辅助脚本）。
   - `05-gates/**`：从 `04-build-fix8/`、`04-build-fix7/`、`04-build-fix6/`、`04-gates/` 精选最终验证日志（门禁 30/31/32、selftest 33、contracts 34、rig 10/11、matrix 20、verdict 21/22、archive 23、archive verdict 24/25、gofmt/build/vet 日志、pin 测试、gates final 等；⑨ 最终读数可先留槽由主控回填）。
   - `MANIFEST.md`（BOM+LF，清单表路径/字节/说明，除自身与 SHA256SUMS.txt 外全部载荷）+ `SHA256SUMS.txt`（无 BOM+LF，`<sha256>  <相对路径>` 覆盖同一载荷集，同轮生成自洽 G8-a/b/c/d）；不得出现 `.log`/`.tmp`/`.bak` 扩展名。

3. **台账** `docs/t027/REMAINING_SLICES{,_EN}.md` P134 段：
   - 标题 `🔄 进行中` → `✅ 完成`；状态行同步完成；追加「完成记录（2026-12-22）：…」（含实现/审查链摘要、r5 → fix8 闭合口径、③ PASS WITH FINDINGS/⑤ PRE-REVIEW: PASS WITH NOTES、D=2、R=0、ADR-061、OB-165/OB-166、门表/契约/schemas/fixtures/gates 零改动、报告对与证据包落盘、停于 ⑩ 报「2 commit + 2 push」授权未提交/推送、收口注记待 ⑩）。
   - CN/EN 形状逐行一致。

4. **DEV_PLAN** `docs/DEV_PLAN{,_EN}.md` P1.9 追加 P134 条目（仿 P133 行，`- [x] S2-DURABILITY-EVIDENCE-PRODUCTION（P134）[Plan:P1.9]：…`；CN/EN 对应）。

5. **ADR**：`docs/ADR_REGISTER{,_EN}.md` 的 **ADR-061** 已由主控按用户 2026-12-22 裁定写入（② 临时升 V4 Pro 执行 fix8；不得作先例；ADR max 60→61）；请核对/保留，**不要另加 ADR-062**；报告 §11 与台账引用 ADR-061。

6. **OB-166 结论行**：`docs/DELIVERY_DIRECTIVE{,_EN}.md` 已回填为 `FINAL REVIEW: FINDINGS`（r4 六项全 CLOSED；2 MEDIUM + 1 LOW；fix8 闭合见 ADR-061 与报告）；不改规则正文/版本号（v1.99）。

7. **findings-index / review-chain-index**：证据包 `04-reviews/` 新建，汇总各轮发现去向与派单链，须与 `06-dispatch-receipts/` 一致。

## 约束与护栏
- 不改：`docs/CONTRACTS{,_EN}.md`、`docs/validation/s1-exit{,_EN}.md`、`schemas/`、fixtures（157）、`tools/gates/**`、`docs/t027/CHECKLIST_v114{,_EN}.md` 及更早快照、P124–P133 报告/证据包、sessbridge；不改 v114；不 commit/push；不 push gitee；探针 0。
- 只改：报告对、证据包、P134 台账段、DEV_PLAN P1.9 P134 条目（ADR-061/OB-166 仅核对保留；如发现缺字/编码问题按门禁规则修，不扩白名单）。
- 当前暂存树 36 路径；⑧a 新增文件/编辑后请报告变更清单与 `git status --porcelain=v1` 结果；不要执行 commit/stage（由主控 ⑨ 精确暂存），但可运行本地门禁检查辅助（若运行请附原始输出摘要）。
