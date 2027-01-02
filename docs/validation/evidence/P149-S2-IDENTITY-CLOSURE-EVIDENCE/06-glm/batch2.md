# P149 GLM 批量辅助 batch2 报告 —— 报告对双语镜像比对（只读）

- 切片：`S2-IDENTITY-CLOSURE-EVIDENCE`（P149）· 角色：`deep-reasoner` + `GLM-5.3-Flash (glm)` · batch2 · 日期 2027-01-02
- 输入：任务书 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-glm/batch2-task.md`；CN 报告 `docs/validation/p149-s2-identity-closure-evidence.md`；EN 镜像 `docs/validation/p149-s2-identity-closure-evidence_EN.md`；证据包磁盘只读列举；交叉参考 `docs/ADR_REGISTER{,_EN}.md`、`docs/t027/REMAINING_SLICES{,_EN}.md`
- 约束遵守：全程只读——未修改/创建/删除任何文件，未执行任何命令/测试/构建，未 commit/push；仅使用文件读取、内容检索（rg 通道）与文件名列举；以磁盘为准
- 范围：双语镜像比对 + 任务书第 2–5 项检查；不重审证据实现

## 1 章节结构与标题顺序（任务 1）

- 两份报告均 **558 行**（尾读 552–558 至 EOF；与 G3-a「报告对 +558/-0」一致），行号逐节对齐。
- 骨架一一对应：头注 5 条 bullet + 总注 blockquote + §1…§15 共 15 个编号二级节；子节 3.1/3.2/3.3、6.1、7.1/7.2、9.1/9.2、§13 派单表两侧对应，顺序一致，无缺节/多节/错位；标题语义等价（「停于 ⑩ 报授权」↔ "stopped at ⑩ for authorisation" 等）。

## 2 表格比对（任务 1）

- 两侧各 **7 张表**，行列数一一对应：§1（2×8）、§3.1（5×5）、§6（4×10）、§7.1（5×27）、§9.1（4×10）、§9.2（3×9）、§13（5×13）；空槽两侧均 `—`；无空单元格、无行列漂移。

## 3 数字 / 哈希 / 路径 / 标识符 / 结论句（任务 1）

逐项核对 CN↔EN 一致，含：基线 `23b158e`、v1.100、SELFTEST 849/849、步骤 0 `TOTAL_FAIL=0`（index 0/tree 0/ci 2）、schemas 38、fixtures 17；证据读数 25/25、15+10、neg 10/10、pos 5/5、mech 5/5、corruption=0、orphans=0、journalBindings=50、totalRounds=50、discriminationGate=true、premiseSatisfied=true、`VERDICT proven`、50 互异 PID、`killed=true`、`exitCode=1`；载荷 390 B/`80e573c7…2a10`、519 B/`a2a83c10…1ca`（全 64 hex 逐字符一致）、三条记录 hash、≠ P139 632/2312；文件度量 5324/236260、269/11295、2447/133257、351/16480、1946/121458；`files=159 bytes=133944`；250 件/payload 248；premise 19 字段及字段名全集；复算 4 行/374 B；自测 5236 B/`79979b37…d285`、`CHECKS: 121/121`（历史 107→117→121）；fix3 111/115→115/115、6/10→10/10；D-1 三件 64/19185/4694 B、`TEMP_HITS 3→0`、`TMP_FILES 1657→1657`；门禁 G4b 618/65/60、G6-4 1118、G3-a +1/-0/+29/-1/+558/-0、G8 251 paths、G9 264 OK、contracts 4/4、G7 38 项 PASS + G7-b 唯一 FAIL；计量探针 0、R=0、D=1（低于 D=3、不得作先例）、⑥ 2/3、⑦ 1+4+Neon 1、ADR 74→75、回执 01–19/OB-161 六字段；五切点令牌序列、`TestP141C6SlotIntentGatesProvenIdentityClosureRefuse`、`TestP149MechanismDegradeFlushNotExecuted`、`Assert-P149SourceRegularLeaf`、`static-new-evidence-round-leaf-reparse-guard`、`runtime_agent.go:148→:181`、P150/P151/P152 链节名、v128 §13.3.2「每 2 片」；结论句式（前提 P 全限定、45.1% 加粗、`powerLossCovered=false`）两侧限定词一一对应。

## 4 编码与行尾（任务 2）

- **CR=0 确证**：rg 通道检索 `\r` 于两文件均零命中（CRLF 与孤立 CR 一并排除）→ 纯 LF。
- **BOM 通道限制**：`\x{FEFF}` 与字节序列 `(?-u)\xEF\xBB\xBF` 在两报告及对照件 `docs/CODING_CONVENTIONS.md`（规范应 BOM+LF）均零命中，证明检索后端剥离 BOM，本通道无法判定 BOM 存在性（通道限制，非违规认定）；BOM 判定以主控磁盘字节级检查（派发前终端对 8 个 root `.md` 的 bom+CR 断言）与 ⑧a 门禁读数（§9.2 pack `.md` 全 BOM+LF；G3-a PASS）为准；两报告自述口径一致。

## 5 sixstage 围栏（任务 3）

- §6.1 两侧均含 ```sixstage``` 围栏，结构一致：`## Section A`→`B`→`C`→`D`→`E` 顺序、开闭闭合；原文中文逐字转录（含 Section B「无」、锚 `[New-P149Evidence.ps1:200/238/125/219/262/296]`、`[Test-P149Rig.ps1:1476/1565/1410]`、r2 期读数 `109/109`）；结论行 `INDEPENDENT SCAN: PASS` 于 Section A 与围栏末行各保留一处；两侧围栏内容一致；G7-f 归一口径注记两侧对应。

## 6 artifacts 围栏与磁盘一致性（任务 3）

- CN/EN §14 围栏路径序列与行数一致：**264 个条目** = 包内 250 + 包外 14（repo 根 ADR/DEV_PLAN/REMAINING 各 2、固定路径件 freedom-list、报告对 2、`internal/adapters/agent_runner_native_p149_windows_test.go`、`tools/p149-rig/` 四脚本）。
- 磁盘只读列举：证据包目录**恰 250 个文件**，与围栏包内部分一一对应（00-briefing 1、00-step0 4、01-plan 1、02-implement 30（12 md + 18 txt）、02-stop1 2、03-verify 10、04-reviews 18、05-evidence 159（journal 1 + matrix 5 + payload 2 + premise 1 + rounds 150）、06-dispatch-receipts 19、06-glm 2、MANIFEST/SHA256SUMS/freedom-list/input-list 4）；与 §5「250 件（payload 248）」、G8「251 paths」、G9「264 path(s) OK」自洽；两侧 rounds 命名序列（两类 × 五切点 × 1..5 × {marker,round,slot}）一致无缺漏。

## 7 禁用词 / 占位 / G6-4 风险字面（任务 4）

- `TODO`/`TBD`/`FIXME`/`待填`/`待补`：两文件零命中。
- `占位`：CN 第 238 行命中 1 处——「占位残留 none」，为 §9.2 G2 门禁读数引用（负断言「无占位残留」），非实际占位符；EN 对应行为 "placeholder residue none"；G2 本身以该文本在场判 PASS → 判定为非违规引用。
- G6-4 风险字面 `[0-9]+行|[0-9]+个?文件|共[0-9]+`：两文件零命中（通道有效性由同通道 `占位`/`ADR-075` 命中佐证）；围栏内外均无命中，强于门禁豁免口径。

## 8 关键口径保留（任务 5）

45.1% 统计边界（§1 加粗、§5 `1−0.05^(1/5)=0.4507`、§8-12、§15）、非断电/`TerminateProcess`（页缓存保留）+ `powerLossCovered=false`（§1 两 bullet、§8-11、§15）、只取证不接线/identity-closure 恒 `unproven`/不宣称解锁升级（标题、§1、§2 K-1-A、§7.2、§8-14、§15）、D=1（§1/§4/§11）、已知限制（§8 两侧均 15 条一一对应）、P150–P152 后续链节（§15 含 RA-2、`loadLaunchIdentitySlot` `launchId` 对齐、P143 §3.3）——**两侧均在、无删减**。

## 9 交叉登记位（数字对照）

- `ADR-075`：`docs/ADR_REGISTER.md:86` / `docs/ADR_REGISTER_EN.md:87` 双语在位，与「ADR max 74→75」一致。
- `REMAINING_SLICES.md:3850` 解锁链三注记（P148 第一环已启动 / P149 第二环已启动 / P149 第二环已完成；「未销项」）；`REMAINING_SLICES_EN.md:3837` 对应三注记（"first/second link started"、"second link completed (P149 …; not cancelled)"）；P149 段 CN:3882「✅ 完成」/ EN:3869「✅ Complete」，与报告 §3.2/A-10 引用一致。

## 10 发现

LOW | docs/validation/p149-s2-identity-closure-evidence_EN.md:97 | §5「store 排除口径」条目漏译 CN 限定语「对 `impl-matrix`」（CN:97 明确「③ 已对 `impl-matrix` 全部 50 个 store 逐轮核对」；EN 作 "③ checked all 50 stores…" 未点名矩阵；`impl-matrix` 全文 CN 9 处 / EN 8 处，唯一差异即此行），EN 单读可能把 ③ 的 50-store 核对误读为最终规范矩阵（实为 r1 前中间矩阵，见 EN:98/190/205/555） | 最小修复：EN:97 该句补一词，改为 "③ checked all 50 `impl-matrix` stores round by round against premise…"（不改任何数字与结论）

## 11 观察项（不构成发现）

- OBS-1：§5 首条目「步骤 0 三件套 + `00-step0/`（4）+ … + 元数据两件 = 250 件」的分解标签与 §14 围栏构成非一一对应（00-step0 的 4 件已含 gate 三件套；包内元数据实为 4 件，另 00-briefing.md 未在枚举点名）；总数 250/248 与磁盘列举及 G8/G9 读数一致，CN/EN 措辞一致 → 不构成镜像偏差；属证据实现口径，按任务书「不重审证据实现」不展开。
- OBS-2：BOM 存在性在本只读通道不可判定（对照件同为零命中，证明后端剥离 BOM）；由 §4 所述磁盘字节级证据承担，登记为通道限制。
- OBS-3：`占位` 唯一命中为门禁读数负断言引用（CN:238），非占位残留本体（见 §7）。

## 12 结论

镜像比对总体等价：章节/表格/数字/哈希/路径/标识符/结论句一一对应，sixstage 与 artifacts 围栏两侧一致且与磁盘集合吻合，CR=0 确证，关键口径两侧完整保留。唯一发现为 1 处 Low 漏译限定语（EN:97），不影响任何数字与结论，最小修复为一词补入，交主控裁定处置。

GLM-BATCH2: FINDINGS
