## Section A

INDEPENDENT SCAN: PASS

P139（S2-LT-DURABILITY-SLOT-EVIDENCE）⑥ 独立扫描 r1：未发现 Medium+ 阻断项；Medium+ 数量 = **0**（Critical 0 / High 0 / Medium 0；Low 1 / Info 1）。

## Section B

### 发现清单（Medium+ 数量 = 0）

**I-1 · Low** — `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/06-independent-scan-r1.json:1-9`
- 证据：文件 413 字节，实测 `CR=8 / LF=8`（CRLF，UTF-8 无 BOM）。
- 影响：违反仓库硬规则「所有 `.json` = UTF-8 无 BOM + LF」；G4a 豁免 evidence tree，门禁不会报，但冻结进最终 pack 后会与 fix2 已闭合的 R-1 先例不一致，且影响 MANIFEST/SHA 重建。
- 必需处置：⑨ 重建 `MANIFEST.md`/`SHA256SUMS.txt` 之前归一为无 BOM + LF（不得改 JSON 值）；归一后复扫。本扫描未改动该文件。

**I-2 · Info** — 证据归档来源与旧格式 verifier 日志
- 证据：`tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/integration-evidence` 逐文件哈希与 `integration-matrix` **157/157 相同**，与 `integration-matrix2` 为 54 相同 / 103 不同；`04-integration/archived-verdict.txt`、`matrix-verdict-ps51.txt`、`matrix-verdict-pwsh.txt` 为 fix2 前输出格式（无 `counterexamples=` 字段）。用当前最终版 `Get-P139Verdict.ps1` 重跑归档包（PS 5.1 与 pwsh 各一次）均 exit 0、`counterexamples=0`、`VERDICT proven`。
- 影响：⑧a/⑨ 若直接引用旧日志或把 `integration-matrix2` 当作归档来源，会产生引用不一致。
- 必需处置：⑧a 明确哪一份矩阵是最终 pack 规范件；⑨ 在最终打包后用最终版 verifier 重跑并归档最终格式日志。

### 已核实要点

1. **H-1-A 边界 — PASS**
   - `internal/adapters/agent_runner_replay_store_c6_evidence.go` 零 diff，仍恰好 1 条 `RecordClassRequestCompletion`（R/C）条目；默认构建与 c6slot 钉住测试均 PASS（`ok 0.727s` / `ok 0.711s`），生产 L/T 保持 unproven。
   - 受保护面零 diff：`CONTRACTS{,_EN}`、`DELIVERY_DIRECTIVE{,_EN}`、`s1-exit{,_EN}`、`schemas/`、fixtures、`tools/gates/**`、`tools/p136-rig/`、P134/P136/P137/P138 证据包、`p83_security_findings_test.go`、生产 store 代码全部零 diff；`git status -uall` 仅 7 个允许的已跟踪修改 + 34 个允许的新增件；`sessbridge` 工作区干净。
   - 禁止句式检查：仅见禁止/裁定语句（「不宣称 S-G1/S-G8 解锁」「禁止断电安全」等），无生产 L/T proven、无提升腿解除、无门表解锁宣称。
   - 提升腿未解除、未代执行：无生产/gate 改动，`premise.json` 明确 `powerLossCovered=false`、`injection=process-kill`。

2. **L/T 槽 50 轮 kill 证据 — PASS**
   - 新跑 `scan-matrix`：`Invoke-P139Matrix.ps1` exit 0（`go test ok 12.925s`）；`Get-P139Verdict.ps1` PS 5.1 与 pwsh 均 exit 0：`L/T 25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven`；`GATE discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true`；`VERDICT proven`。
   - 自写独立 Node 复算（新矩阵 + 归档包各一次）：`journal.jsonl` 50 行、`seq` 连续、`prev` 链与三件套 SHA-256 全部吻合；50 round 目录、L/T 各 25、每格 5；状态分布 L/T 各 `absent=15 / dispatched-unknown=10`；逐格与 CONTRACTS 附件 C 进程 kill 列完全一致；门负 20/20、正 10/10；机制 trace L/T 各 5/5 + 5/5；50 个 PID 互异；marker/journal/round/plan 绑定失败 0；corruption 0、orphan 0。
   - 实际字节核验：头 magic `5052534c4f543100`（`PRSLOT1\0`）+ LE uint64 payloadLen；样本尺寸 L：16 / 668（尾 652、plen 0）/ 676（尾 660、plen 0）/ 682（plen 666）/ 680（plen 664）；T：16 / 2358（尾 2342）/ 2370（尾 2354）/ 2379（plen 2363）/ 2376（plen 2360）。payload 为规范 JSON（尾部 LF）；L `receipt.requestId`（`agent-runner-launch-receipt`）、T `intent.requestId`（`agent-runner-terminal-intent`）全部等于派生值 `request-<roundId 小写>`；absent 态 payloadLen 均为 0（未提交尾不判 corruption）。
   - 可复现性：`premise.json` 哈希在 scan-matrix / integration-evidence / integration-matrix2 三者一致；两次独立运行的 50 个 `slot.bin` SHA-256 **50/50 相同**。
   - 归档包：`integration-evidence` 157 文件、50 round、0 `store` 目录、0 隐藏/临时项；与 `integration-matrix` 157/157 哈希一致；独立聚合读数与上述一致。

3. **独立 PS 复算器 — PASS**
   - `tools/p139-rig/Get-P139Verdict.ps1` 先由 `premise.json`、`plan.json`、round/marker/slot.bin、journal 独立复算并交叉核对 cut/reconcile，最后才比对 `matrix/verdict.json`（不回读 verdict 自证）。
   - 直接校验 `slot.bin`（magic/长度/严格 UTF-8/JSON 对象/类特定 requestId 绑定）；钉住派生 requestId（`:824-834`、槽绑定用派生值）；`disproven` 三态与 Go 同构且优先级一致（Go `:1082-1136`，PS `:1104-1109/:1197-1248/:1419-1437`）；`TestP139VerdictStateRules` PASS（`ok 1.761s`）。
   - 未发现绕过或信任可变字段：verdict 仅末段比对；void/越集/corruption/孤儿均 fail-closed；重复键与 `-DateKind` 兼容性限制已在脚本头 `:13-28` 登记（实测 PS 5.1 与 pwsh 对 `{"a":1,"a":2}` 均返回 `a=2`；PS 5.1 日期保持字符串）。

4. **⑤ r1 发现闭合 — PASS（残余均为报告/⑨义务）**
   - R-1：原 5 个违规文件已归一（全证据树 `.md` BOM+LF、`.json` 无 BOM+LF，仅新增 I-1 例外）。
   - R-3：PS 头注释已更正；`03-verify-r1.md` F-3 旧表述仍在 → ⑧a 按准确口径登记（不编辑冻结审查件）。
   - R-4 / R-5 / R-6 / R-7：均落地并有对应负例（`slot-requestid-derived-mismatch`、`attributable-counterexample-disproven`、隔离的 `slot-requestid-binding-mismatch`），双 shell `CHECKS: 50/50`。
   - R-2 / R-8 / R-9 / R-10：属合理 ⑧a/⑨ 义务，非代码阻断；R-8 双 shell 50/50 日志已在 `04-integration` 待打包；`contracts-157.txt` 已移除，`contracts.txt` 4/4；MANIFEST/SHA 仍为步骤 0 初步件（13 条，`freedom-list.md` 哈希过期，现 28 文件）待 ⑨ 重建。

5. **L-1 / F-4 / L-3 / M-2 — PASS**
   - L-1：diff 仅在 `c6RunCommitWindowReadRace`（`c6_lt_windows_test.go:887-1000`）：`proceedOnce` 单次释放、单 deferred 先回收 writer 再 reader 才恢复 `slotFlushFn`，回收超时保留接缝（fail-closed）；聚焦测试 PASS 且 `-count=3` PASS（`ok 3.457s`）。
   - F-4：`agent_runner_replay_store_c6_lt_active_windows_test.go` 覆盖同载荷 8 协程环、分叉载荷 6×2 环、terminal publisher 端到端、重开幂等；`-count=2` PASS（`ok 1.368s`）。
   - L-3：`p83_security_findings_test.go` 零 diff。M-2：`c6_enable.go` 零 diff，`TestC6Prebuild*` PASS（`ok 1.029s`）。

6. **编码/风格/Git 范围 — PASS（除 I-1）**
   - `gofmt -l` 三文件为空；3 个 Go 文件无 BOM + LF，新增代码无 CJK（`c6_lt_windows_test.go:5` 的 CJK 为未改动的既有行）；4 个 `.ps1` 均 BOM + LF + 纯英文；6 个修改文档 BOM+LF，numstat 逐对对称（1/1、1/1、28/28）；`git diff --check` exit 0；无 commit/push/gitee。

## Section C

实际执行命令与读数（独立运行）：
- `git status --porcelain -uall` / `git diff --numstat` / `git diff --check` / 受保护路径与 sessbridge status：仅允许文件；受保护零 diff；sessbridge 空；diff --check exit 0。
- `gofmt -l`（3 个 Go 文件）→ 空。
- `go test -count=1 -tags "c6slot" -timeout 20m -run 'TestC6LTActive|TestC6LTSlotReadNeverReportsCorruptionDuringCommitWindow|TestC6PrebuildSetRecordFieldsAreExact' ./internal/adapters` → `ok 1.941s`。
- `go test -count=1 -tags "p139native c6slot" -run '^TestP139VerdictStateRules$' ./internal/adapters` → `ok 1.761s`。
- `go test` 耐久钉住（默认 / c6slot）→ `ok 0.727s` / `ok 0.711s`；`TestC6Prebuild*` → `ok 1.029s`；L-1 `-count=3` → `ok 3.457s`；F-4 `-count=2` → `ok 1.368s`。
- `Test-P139Rig.ps1`：PS 5.1 → `CHECKS: 50/50` exit 0；pwsh 7.7.1 → `CHECKS: 50/50` exit 0。
- 新 50 轮矩阵：`Invoke-P139Matrix.ps1 -Out tmp\...\scan-matrix` → exit 0、`go test ok 12.925s`；`Get-P139Verdict.ps1` PS 5.1 & pwsh → 均 exit 0、`VERDICT proven`（读数见 B-2）。
- 归档包复验：`Get-P139Verdict.ps1` PS 5.1 & pwsh → 均 exit 0、`VERDICT proven`、`counterexamples=0`。
- Node 独立聚合（scan-matrix 与 integration-evidence）：journal 链/哈希、50 轮/25/25/5 格、允许集、门 20/20 与 10/10、机制 5/5、50 唯一 PID、槽字节与绑定、跨运行 slot SHA 50/50 一致、归档 157/157 哈希一致。
- 版本：`go1.27.0 windows/amd64`、Windows PowerShell `5.1.26100.9711`、pwsh `7.7.1`。
- 清理：`scan-matrix` 已删除（`SCAN_MATRIX_EXISTS=False`）；无残留 `adapters.test` 进程。

已检查日志（未重跑长套件，读数取自 ④/fix2 日志）：`04-integration/` 全部 21 件——`go-test-default-all.txt`（15 包全 `ok`，adapters `401.092s`）、`go-test-c6slot-adapters.txt`（`ok 336.029s`）、`go-test-p136native.txt`（`ok 7.785s`）、`go-test-p139-verdict-rules.txt`（`ok 1.975s`）、`matrix-invoke.txt`/`matrix2-invoke.txt`（exitCode=0，`ok 10.276s`/`8.829s`）、`matrix2-verdict-ps51/pwsh.txt`、`archived-verdict.txt`、`new-evidence.txt`（`files=157 bytes=155302`）、`contracts.txt`（4/4 pass）、`rig-selftest-ps51/pwsh-fix2.txt`（50/50）、`selftest.txt`（`SELFTEST: PASS 849/849`）；`build.txt`/`vet*.txt`/`gofmt.txt` 均 0 字节。

**未重跑**：全仓默认 `go test ./...`、c6slot 全包（336s）、`p136native` 矩阵、`GOOS=linux go vet`、npm contracts、三作用域门禁 / SELFTEST 849、Race 腿（本机无 cgo）、`New-P139Evidence.ps1` 重新归档。

## Section D

**UNCOVERED**
- 上述未重跑的长套件、CI ubuntu 腿与 Race 腿（以 ④ 日志与后续 ⑨ 为准）。
- 提升腿按裁定未执行（由用户本人执行）；⑧a 报告对尚未生成；盲审、⑦ Sol 1+4 + Neon 交叉、⑧ 尚未派发；GLM ×3 的实派/未派状态尚未在任何报告登记（起跑要求「未派如实登记」）；P140 未启动。

**剩余非阻断注记 / 报告义务**
1. R-2（⑧a）：`premise.json` 未冻结实测 payload 字节数，亦无「N=5 单侧统计边界」文字。实测值可直接引用：L 已提交 666B（header-written）/664B（header-synced）、T 2363B/2360B；未提交尾 L 652/660B（文件 668/676B）、T 2342/2354B（文件 2358/2370B）；created 16B；不得沿用 P136 的 629B/2300B。
2. R-3 残余（⑧a）：`03-verify-r1.md` F-3 的「两者均 fail-closed corruption」表述不准确；⑧a 须按准确口径登记（PS `ConvertFrom-Json` 接受重复键，Go `evidence.Canonicalize` 拒绝；Go 为严格权威；当前真实 payload 无重复键，无现状影响）。冻结审查件不追改。
3. R-6（⑧a）：注明支持矩阵 = PS 5.1 或 pwsh ≥7.5；pwsh 7.0–7.4 会 fail-closed 误拒时间戳字符串。
4. R-8（⑨）：把 `rig-selftest-{ps51,pwsh}-fix2.txt` 50/50 与最终 `Get-P139Verdict` 双 shell 输出打入 pack。
5. R-9（⑧a）：引用 `contracts.txt`（4/4）与 `tools/contracts/contracts.test.js:89` 的 157 断言，不得引用已删除的 `contracts-157.txt`。
6. R-10（⑨）：重建 `MANIFEST.md`/`SHA256SUMS.txt`，覆盖 pack 全部 payload；当前 13 条、`freedom-list.md` 哈希过期、证据树 28 文件；不得宣称证据包已定稿。
7. I-1（⑨）：归一 `06-dispatch-receipts/06-independent-scan-r1.json` 为无 BOM + LF 后再计算哈希。
8. I-2（⑧a/⑨）：明确规范矩阵件（当前归档 = `integration-matrix`；`integration-matrix2` 为 fix2 后复跑），并用最终版 verifier 重生成/归档最终格式日志，避免引用旧格式 `archived-verdict.txt`。
9. ⑧a 报告口径（H-1-A）：必须采用「证据满足 (a)(b)(c)，但生产解析器接线因 CONTRACTS 记录类覆盖边界冲突暂缓，生产 L/T 保持 `unproven`」；禁止断电安全/永久/长期/跨前提普遍性措辞；禁止暗示 S-G1/S-G8 解锁；明确 `dispatched-unknown` ≠ replay-store `unknown-block`；L/T/R/C 三类互不外推，P136 五十轮 plain-link 证据（R4）不外推 L/T；提升腿维持阻断、本片不代执行。
10. 已登记的可信度/parity 边界（非本片改动项）：PS/Go 槽分类仅做「严格 JSON + 类特定 requestId 绑定」原始校验，完整记录 schema/kind 由生成期 helper 复用生产 decoder 兜底；两复算器均未强制 PID 互异（实测 50/50 互异）；PS 重复键限制见上。

## Section E

只读声明：本次扫描未创建、修改或删除任何仓库文件；未执行 `git add/commit/push`；未触碰 `d:\LZProjects\sessbridge`。仅按指令在 `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/scan-matrix` 生成一次 50 轮矩阵临时输出并已完整删除（确认不存在）。

INDEPENDENT SCAN: PASS