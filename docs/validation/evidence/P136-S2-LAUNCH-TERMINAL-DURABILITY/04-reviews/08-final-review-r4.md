# P136 ⑦ r4 收窄终审（independent-reviewer · GPT-6.2 Sol）

范围：只核 ⑦ r3 停报裁决指定的收窄项（H1 / H3 / M1 / Low + ③ r4 全量绿读数与 P133 处置 + 证据包一致性）；不提范围外新议题。本轮为额度例外（⑦ 第 4 读），用户裁定 r4 后不再加轮。

| 项 | 判定 | 依据 |
|---|---|---|
| H1 | PASS | `tools/p136-rig/New-P136Evidence.ps1:465` 逐轮校验目录、非空记录与 marker 轮次绑定；`:511` 拒绝空 verdict / 空 verdict 字段；`tools/p136-rig/Test-P136Rig.ps1:1285` 两项负测（缺记录、空 verdict）均断言拒绝且不生成输出目录，双 shell 通过 |
| H3 | PASS | `internal/adapters/agent_runner_native_p136_windows_test.go:1756` 在有效轮与反例计数前跳过失败轮（只登记失败/无效轮）；`:2155` verdict 写入点在全部矩阵断言之后；`:2197` 失败轮带机制证据负测具名 PASS（`04-local/go-test-p136native-adapters-r4.txt:61`） |
| M1 | PASS | `tools/p136-rig/Get-P136Verdict.ps1:1489` marker PID 与轮记录 PID 比对，`:2171` 退出记录再比对并核摘要与退出确认（抽查 r001 三处均为 15520）；`Test-P136Rig.ps1:1120` 负测只改退出记录 PID、不动 marker 与摘要，双 shell 因绑定失配拒绝 |
| Low | PASS | `agent_runner_native_p136_windows_test.go:200` claimScope 由轮次与两倍轮次推导；`:88` 与 `tools/p136-rig/Invoke-P136Matrix.ps1:94` 均钉住 N=5；`-Rounds 6` 负测双 shell 通过 |
| ③ r4 全量与 P133 | PASS | `04-local/go-test-c6slot-adapters-fullcheck-r4.txt:2` 退出 0、包级 ok 251.291s；`03-verify/03-verify-r4.md:21` 与 `04-local/remediation-r4.txt:57` 均记 P133 未复现、未触发 DR-6（remediation 的 268.430s 为另一轮） |
| 证据包一致性 | **NOT CLOSED** | 当时盘上 455 个载荷文件（排除两份清单），MANIFEST 与 SHA256SUMS 各 454 条，均漏列 20 号派单回执（`06-dispatch-receipts/20-final-review-r4.json`）；按 G8-b 集合不自洽 |

## 独立复算读数

- 从 `07-evidence/verifier/invoke-matrix.stdout.txt:2` 复算：10 个单元、50 轮，两对照组各 10/10。
- normalize 跳过 `07-evidence`；双 shell 自检均 46/46 PASS；归档验证器日志均 PASS：`verdict=unresolved`、`counterexamples=0`、`visibilityAnomalies=0`、`gateOk=False`。
- `03-verify/03-verify-r4.md:32` 的 `TOTAL_FAIL=0` 为当时快照读数，不覆盖本次漏列。
- 红线：③ 记录已跟踪改动仅文档，未涉及生产 Go、契约、Schema 或门禁代码；本轮未改任何文件、未启动后台进程、未重跑全量哈希。

FINAL-REVIEW: FINDINGS (1)

**残余**：唯一残余为 20 号派单回执漏列（清单机械缺口）。按用户 2026-12-23 停报裁决（r3），⑦ r4 后不再加轮 ⇒ 残余以登记收口：主控在归档本报告后重建 MANIFEST/SHA256SUMS，漏列闭合；无代码与证据口径残余。
