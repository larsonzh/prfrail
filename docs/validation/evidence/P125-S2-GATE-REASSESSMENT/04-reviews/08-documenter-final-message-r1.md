# P125 S2-GATE-REASSESSMENT · ⑧ 文档角色定稿最终消息

- 角色：`prfrail-documenter`（⑧ 文档角色）· 模型：`DeepSeek V4.1 Flash (deepseek)`
- 日期：2026-12-16
- 只读声明：本次核对为只读，未修改、新建或删除任何文件，未执行任何 git 写操作。
- 探针：0

## 一、逐项核对表

| # | 核对项 | 实测结果 | 判定 |
|---|---|---|---|
| 1.1 | 报告对双语六形状 | 切分计数 348、LF 计数 347；标题行号 33 项逐项一致（首项 12，末项 331）；`**` 126；`|` 486；空行 82；反引号 452；CN/EN 逐项相等 | 合规 |
| 1.2 | 报告对编码 | 两份均 UTF-8 with BOM，LF，CR=0 | 合规 |
| 1.3 | 禁止措辞（G2/G6-4） | 排除 `sixstage`、`artifacts` 围栏后，对 `待回填`、`尚未提交`、`待同轮授权`、`pending the push`、数字+行、TODO、TBD 扫描，CN/EN 均 0 命中 | 合规 |
| 1.4 | 建议句标注 | §1 表头统一限定，S-G1、S-G8 两款内联标注；§4.5 三行逐行标注，并附总结句；§4.6 四个子条逐条标注；§5 表头加三行逐行标注；CN/EN 一致 | 合规 |
| 1.5 | §9 时点口径 | 表头与各行均为 ④ 时点实读，并写明 ⑨ 重跑写入 `05-gates/09-gate-readings.txt`；该证据件为 ⑨ 重跑版；两处一致 | 合规 |
| 1.6 | §11 ⑧a 自查（准则 §11.3） | 四条齐全：① 成本表机械审计（有，§8）；② 已处置 file:line（无，附原因与 §10 证据）；③ 旧口径 grep（有，证据路径 `05-gates/old-phrasing-grep.txt`）；④ ⑥、⑦ 的 Info、Low 项对照（有，路径 `04-reviews/findings-index.md`，含盲审隔离与输入说明） | 合规 |
| 1.7 | §14 结论列 / DOCS 回执范围 | 派单表五列齐全，结论列已填实际结论词；② 偏移标为不适用；末尾收敛为「⑧ 文档角色回执（仅限 ⑧ 角色）：DOCS: DONE」 | 合规 |
| 2.1 | SHA256SUMS 覆盖与复算 | 载荷 28 件（不含 MANIFEST.md、SHA256SUMS.txt），校验文件 28 条；逐件复算 SHA256，失配 0，缺列 0，多列 0 | 合规 |
| 2.2 | MANIFEST 覆盖 | 条目 28 条，路径与字节数逐件与磁盘一致（差异 0） | 合规 |
| 2.3 | §13 artifacts 对账 | 36 条（文档 6 + 证据包 30），无重复；证据包 30 件与磁盘一一覆盖（缺 0、多 0） | 合规 |
| 2.4 | 分目录归档 | `04-reviews/` 12 件、`05-gates/` 6 件、`06-glm/` 3 件，均在列表内；唯一未落盘的是本次 ⑧ 定稿最终消息（主控归档后需同轮回写 MANIFEST、SHA256SUMS、artifacts） | 待归档闭合 |
| 3.1 | 台账 P125 段 | CN/EN 各一处 `### P125`（无重复），状态 ✅ 完成 / ✅ closed，含完成记录；段内逐行计数 19/19；暂存 numstat 19/19 对称；编码 BOM+LF | 除发现项 F1 外合规 |
| 3.2 | DEV_PLAN P1.9 | CN/EN 各有 1 条 P125 条目（L231 / L232），暂存 numstat 1/1 对称；编码 BOM+LF | 合规 |
| 4.1 | 门表读数 | `s1-exit.md` SHA256 `0786414927BE…5E20A4FC`、10221 字节、LF 计数 76；`s1-exit_EN.md` SHA256 `6CF72DCA8DC4…B4339C8A`、11792 字节、LF 计数 76；CR=0；与 §6.1 和 `05-gates/08-gate-table-zero-change.txt` 一致 | 合规 |
| 4.2 | 门表 diff | 对上述两路径 `git diff` 与 `git diff --cached` 输出均为空；`git diff --name-only` 及暂存同名列表均不含两路径 | 合规 |

### 过程性事实（供主控参考）

- 当前 `git status` 有 5 个证据包文件处于已暂存后又修改的状态（`AM`）：`MANIFEST.md`、`SHA256SUMS.txt`、`05-gates/08-gate-table-zero-change.txt`、`05-gates/09-gate-readings.txt`、`05-gates/old-phrasing-grep.txt`。磁盘终态与校验文件一致，索引尚为旧版；提交前需重新暂存这 5 件。全仓库 `git diff` 非空，但门表两路径的 diff 为空，二者不冲突。
- `05-gates/old-phrasing-grep.txt` 记录报告对扫描计数全为 0；台账中存在历史行命中（属既有内容，非 P125 新增；门禁 ⑨ 读数为通过）。

## 二、发现清单

| # | 严重度 | 位置 | 问题 | 修法 |
|---|---|---|---|---|
| F1 | 中 | `docs/t027/REMAINING_SLICES.md` L3236；`docs/t027/REMAINING_SLICES_EN.md` L3223 | P125 完成记录写「⑦ 主读 … r1 → r2 → r3 见证据包 `04-reviews/`」，但证据包 `04-reviews/` 仅有 `07-final-review-sol-r1.md` 与 `07-final-review-sol-r2.md`，无 r3 件；`findings-index.md` 亦无 r3 行；报告 §7、§14 仅列 r1/r2 | 删除 CN/EN 台账中的「r3 见证据包 `04-reviews/`」表述，改为以 r1 → r2（`RE-REVIEW: FINDINGS`，见 `04-reviews/07-final-review-sol-r2.md`）收束；如确有 r3 原件，则归档并同步 MANIFEST、SHA256SUMS、findings-index、artifacts。修改后保持 CN/EN 逐行对称与 BOM+LF 编码 |
| F2 | 低 | `docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/findings-index.md` L27 | 表内出现空行，将表格截断：L28 起（③ L-2/L-4/L-5、⑦ r2 R2-01–R2-06、⑦ Neon F-1–F-7）分成无表头的孤立表块，Markdown 渲染与机械解析易受影响 | 删除 L27 空行（并清理 L44 末尾空行），恢复单表；随后同轮重算 `SHA256SUMS.txt` 与 `MANIFEST.md` 中该件字节数及报告对 §13（路径不变，无新增件） |
| F3 | 低 | `docs/validation/s2-gate-reassessment.md` L165；`docs/validation/s2-gate-reassessment_EN.md` L165 | §6.2 第 5 条写「定稿阶段 ⑧b 前机械复读确认无改动」，而 §6.1 与 `05-gates/08-gate-table-zero-change.txt` §6 均记为「定稿阶段 ⑨ 重跑门禁前复读」 | CN/EN 同一句改为「定稿阶段 ⑨ 重跑门禁前机械复读确认无改动」，与 §6.1 及取证件一致；修改后复核报告对六形状与 SHA256SUMS/MANIFEST/artifacts 同步 |
| F4 | 提示 | 证据包 5 件（`AM` 状态，见上） | 磁盘终态尚未重新暂存 | 提交前对上述 5 件精确 `git add`，再核对暂存 numstat 与外，确认仍为 36 项对称 |
| F5 | 跟进闭合项 | `04-reviews/findings-index.md` L40（⑦ Neon F-4）、L31（R2-01） | 仍标为 ⑧ 最终消息未落盘闭合 | 将本消息逐字归档为 `04-reviews/08-documenter-final-message.md`，同轮更新 findings-index 两行、MANIFEST、SHA256SUMS、报告对 §13 artifacts，并重算哈希 |

其余核对项未发现缺漏。结论闭集：存在上述发现（F1 须在提交前修正，F2/F3 为文档与取证件一致性修法）。

DOCS: FINDINGS
