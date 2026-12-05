# C7 验收文字与 A6 终局口径勘误（07-c7-a6-errata · 2026-12-05 · ⑦ 主读 High 发现）

> 本件登记冻结方案书 `01-arch/01-arch-design.md` §3.2（C7 外部 stop 负例）与 `docs/CONTRACTS.md` A6 终局映射的口径张力勘误。冻结件不改，本件为勘误记录（§13.1.20 anomalies 同义）。

## 勘误内容

- **原引用（冻结方案书 §3.2）**：外部 stop 后终局「`cancelled`（先归档停机证据）或按『非零自然退出优先』落 `failed`……两类均属非 completed 闭集，实际分类以收据为准」——把 cancelled 与 failed 并列接受。
- **A6 字面口径（`docs/CONTRACTS.md` A6）**：纯外部终止被运行侧观测为**非零自然退出** ⇒ 判 `failed` 并保留 `exitCode`；**仅当运行侧实际收到取消**（取消通道/信号被观测到）才走 `cancelled`。两者不可并列接受。
- **处置**：C7 未执行（结构性阻断），未发生实际误判。本片报告（⑧a）引用 C7 口径时必须按 A6 字面：「外部终止 ⇒ 运行侧观测为非零自然退出 → `failed`（保留 `exitCode`）；运行侧收到取消 → `cancelled`」；不得再引用冻结方案的并列表述。
- **不影响**：闭集断言不变（终局 ∈ {failed, cancelled, uncertain}，`completed` 恒不可达）；A6 判据本体与门表零改动。
