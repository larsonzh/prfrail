# P115 证据包 MANIFEST

切片：`S2-MANAGED-IDENTITY`（P115）。日期：2026-12-08。

本包含 `MANIFEST.md` 与 `SHA256SUMS.txt` 两件元数据，其余为载荷；哈希以归档字节为准（G8-b）。

## 归档条目清单

| 载荷 | 内容 |
|---|---|
| `00-briefing.md` | 起跑消息原文逐字转录（切片标识、停点 1 候选、模型轮次、边界与回执格式） |
| `01-arch-design.md` | ① 架构方案书（三候选与推荐、guard API、观测切换、测试夹具、§11 停点 1 裁定转录） |
| `02-implementer-report.md` | ② 首轮实现回执（交付面、门禁读数、两类 skip、三项实测偏离） |
| `02-stop1-candidates.md` | 停点 1 五项候选回执（推荐与风险标注、步骤 0 锚点核对） |
| `02b-fix-report.md` | ② 整改轮回执（F-1 至 F-4 关闭、测试缝与断言锚） |
| `02c-fix3-report.md` | ② 合并整改轮回执（G-1 至 G-8、T-1 至 T-5 关闭与门禁读数） |
| `02d-fix4-report.md` | ② FIX-4 回执（R2-1 至 R2-6 关闭、跨平台缝与断言） |
| `02e-fix5-report.md` | ② FIX-5 回执（R3-1 至 R3-4 关闭、绑定收紧与发版次序） |
| `02f-a1-fix-report.md` | ② A1 夹具修复轮回执（1326 诊断二分、NetUserAdd 替代、方案书 §12、卫生删除） |
| `03-precheck.md` | ② 前本机预检清单实测（令牌形态、特权面、密码策略、凭据 API） |
| `03-tester-report.md` | ③ 测试轮回执（六项覆盖、变异表、F-1 至 F-5） |
| `03b-tester-retest.md` | ③ 复验轮回执（M3 / M4 证伪与覆盖矩阵、聚焦门禁） |
| `03c-a1-retest.md` | ③ A1 修复复测回执（闸可证伪变异、密码单一来源静态证明、skip 真因） |
| `04-reviews/05-pre-review-r1.md` | ⑤ 预审第 1 读逐字原文（裁定对齐与六面核验） |
| `04-reviews/05-pre-review-r2.md` | ⑤ 预审第 2 读逐字原文（r1 项清零表） |
| `04-reviews/05-pre-review-r3.md` | ⑤ 额度例外 +1 收窄读逐字原文（A1 夹具修复增量） |
| `04-reviews/06-blind-review.md` | 盲审逐字原文（一个 Medium 与一个 Low） |
| `04-reviews/06-independent-scan-r1.md` | ⑥ 独立扫描 r1 逐字原文（四个 Medium） |
| `04-reviews/06-independent-scan-r2.md` | ⑥ 独立扫描 r2 逐字原文（M-6.1 至 M-6.4 闭合，结论 PASS） |
| `04-reviews/06-independent-scan-r3.md` | ⑥ 独立扫描 r3 逐字原文（清理注册序 Medium，已闭合） |
| `04-reviews/07-final-review-r1.md` | ⑦ 主读 Sol r1 逐字原文（1 High + 6 Medium + 1 Low） |
| `04-reviews/07-final-review-r2.md` | ⑦ 主读 Sol r2 逐字原文（两个 Medium） |
| `04-reviews/07-final-review-r3.md` | ⑦ 主读 Sol r3 逐字原文（两个 Medium） |
| `04-reviews/07-final-review-r4.md` | ⑦ 主读 Sol r4 逐字原文（无残留发现，结论 PASS） |
| `04-reviews/07-final-review-r5.md` | ⑦ 主读额度例外 +1 收窄读逐字原文（A1 夹具修复增量闭合，结论 PASS） |
| `04-reviews/07-neon-cross-check-r1.md` | ⑦ 交叉 Neon r1 逐字原文（4 High + 5 Medium + 5 Low） |
| `freedom-list.md` | 执行自由度清单（F-0 路径占位与 F-2 API 形状偏离登记） |
| `input-list.md` | 审查输入清单（必读件与现状代码锚点） |
| `a1-elevated/guard-dedicated-success.txt` | 提升补跑（2026-12-09）：guard A1 成功面输出（PASS、无 SKIP） |
| `a1-elevated/guard-exit.txt` | 提升补跑：guard 腿退出码 |
| `a1-elevated/adapters-a1-neg.txt` | 提升补跑：adapters A1 守恒反例输出（PASS、无 SKIP） |
| `a1-elevated/adapters-exit.txt` | 提升补跑：adapters 腿退出码 |

## 编码与行尾

- 本包内 `.md` 为 UTF-8 **with BOM** + LF；`SHA256SUMS.txt` 为 UTF-8 **without BOM** + LF。
- 哈希以归档字节为准；⑧a 之后不再改写，任何更正走新增文件并在报告对登记。
