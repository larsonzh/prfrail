# P103 证据包 MANIFEST

切片：`GATES-AGENTPROBE-HYGIENE`（P103）。日期：2026-11-30。

本包含 `MANIFEST.md` 与 `SHA256SUMS.txt` 两件元数据，其余为载荷；每次并入同轮更新（§13.1.12）。

## 归档条目清单

| 载荷 | 内容 |
|---|---|
| `00-briefing.md` | 起跑消息逐字原文（§13.1.10） |
| `input-list.md` | 审查输入清单（OB-93 逐件断言，含 LF 行数/字节） |
| `freedom-list.md` | 执行自由度清单（§1.7.3） |
| `01-arch/01-arch-design.md` | ① 方案书（探针修法二选一 + G1-a 列数比对设计 + 升版判定 + OB-152 复核；含主控可行性实测追加） |
| `02-stop1-candidates.md` | 停点 1 四件候选（主控回执原文） |
| `03-ruling-stop1.md` | 停点 1 用户裁定逐字原文（五项） |
| `04-reviews/05-pre-review-r1.txt` | ⑤ 预审第 1 轮逐字原文 |
| `04-reviews/05-pre-review-r2.txt` | ⑤ 预审第 2 轮逐字原文 |
| `04-reviews/06-scan-r1.txt` | ⑥ 独立扫描第 1 轮逐字原文 |
| `04-reviews/06-scan-r2.txt` | ⑥ 独立扫描第 2 轮逐字原文 |
| `04-reviews/06-scan-r3.txt` | ⑥ 独立扫描第 3 轮（机械收口）逐字原文 |
| `04-reviews/07-final-r1.txt` | ⑦ Sol 终审第 1 轮逐字原文 |
| `04-reviews/07-final-r2.txt` | ⑦ Sol 复审第 2 轮逐字原文 |
| `04-reviews/07-final-r3.txt` | ⑦ Sol 复审第 3 轮逐字原文 |
| `04-reviews/07-final-r4.txt` | ⑦ Sol 复审第 4 轮逐字原文 |
| `04-reviews/07-neon-cross.txt` | ⑦ Neon 交叉复核逐字原文 |
| `04-reviews/batch-1-glm.txt` | 批量辅助第 1 批（双语结构与机械计数） |
| `04-reviews/batch-2-glm.txt` | 批量辅助第 2 批（边界与证据链；含主控复核注记） |
| `05-ab/A-run.txt` | A/B 对照 A 面（旧 g1a.js × 当前树，`--all --skip-base --scope=tree` 全文） |
| `05-ab/B-run.txt` | A/B 对照 B 面（新 g1a.js × 同一工作树，同命令全文） |
| `05-ab/ab-compare.txt` | A/B 归一化口径与结论（归一化后逐字节相等；原始差异仅变更文件计数三行） |
