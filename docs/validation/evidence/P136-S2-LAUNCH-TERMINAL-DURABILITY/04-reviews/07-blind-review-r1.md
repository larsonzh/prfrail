# P136 盲审 r1（independent-reviewer · GPT-5.3-Codex 常规档 · 停点 1 必抽，不附清单）

1. High | `docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/MANIFEST.md:34`、`SHA256SUMS.txt:23`、`06-dispatch-receipts/06-scan-r1.json:1`、`06-dispatch-receipts/07-blind-review-r1.json:1` | 证据包清单与哈希链未覆盖已存在的 06/07 派单回执件，导致关键审查回执不在完整性保护范围内，存在“可被增删而不触发校验”的审计缺口。| 重新生成 MANIFEST 与 SHA256SUMS，确保目录内全部归档文件都被列入；并在校验脚本中增加“目录文件集合必须与清单一致（无遗漏、无幽灵文件）”的硬失败检查。
2. Medium | `MANIFEST.md:6`、`tmp/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-evidence-raw/matrix/verdict.json:4`、`…:12`、`premise.json:37` | 支撑 D 裁定的核心原始矩阵证据位于 tmp 路径，未进入当前归档清单；这会在临时目录清理后削弱复算可得性与长期可证伪性。| 将 05-evidence-raw 及其复算输出纳入正式证据包并入哈希链，或提供可重复再生脚本与固定输入快照并把再生日志入档。

BLIND REVIEW: PASS WITH FIXES
