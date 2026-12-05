# P113 FIX-AGENT-CLI-EXEC-BOUND freedom-list（§1.7.3 固定路径 · 2026-12-05）

> 本清单是执行自由度声明（主控在起跑时自报的授权边界），不属于对准则的变更；逐项标注 in-bounds / out-of-bounds 与出处。

| # | 自由度条目 | 出处 | 判定 |
|---|---|---|---|
| F-1 | 停点 1 为真实停点：上限方案 / 同步面 / 契约判定 / 档位 / 轮次五项交用户，主控不自行决定 | 起跑消息 〇 / 九 | in-bounds |
| F-2 | 探针额度 = 0（本片无真实候选调用） | 起跑消息 〇 | in-bounds |
| F-3 | 盲审 = 不抽：理由 = P112 已裁定抽 1 次盲审尚未执行、将随 P112 复跑履行（覆盖 §7.7 必抽 + 按比例抽查窗口义务）；本片为修复片、⑦ 已配 Sol 主读 + Neon 交叉复核；若 ① 判本片自身命中 §7.7 必抽触发词（所有权 / 停机 / 身份）⇒ 停点 1 交用户裁定 | 起跑消息 〇；§7.5 / §7.7 | in-bounds |
| F-4 | 修复必须保留 fail-closed 拒绝路径与防 DoS 语义；上限取值覆盖当前 144 MiB 并留增长余量（≥256 MiB 或参数化 + 默认值，① 定案） | 起跑消息 六；P112 二次 BLOCKED 裁定 | in-bounds |
| F-5 | 同步面 = 三处常量（`ai_probe_copilot_executor.go:29` / `ai_install_proof.go:431` / `guard/executable_binding.go:35`）+ `ai_test.go:486` 断言 + §13.1.2 回归测试（超限拒绝 + 正常绑定两向） | 起跑消息 〇 b / 六；§13.1.2 | in-bounds |
| F-6 | 不改 CONTRACTS / schemas（由 ① 论证契约先行判定并留痕） | 起跑消息 〇 c / 六；§1.4 | in-bounds |
| F-7 | 主控档位 = DeepSeek V4 Pro (deepseek) Max（§13.1.8 同轮授权升级，本片全程不降档） | 起跑消息 〇；§13.1.8 | in-bounds |
| F-8 | P112 挂起件（2 台账 M + 27 证据件 U）与台账 P112 段不动 | 起跑消息 〇·零 / 六 | in-bounds |
| F-9 | 只修上限与断言，不顺手改其他；DELIVERY_DIRECTIVE（v1.95）/ 门表 / CHECKLIST_v95 及更早不动 | 起跑消息 七 / 八 | in-bounds |
| F-10 | ⑩ 停于暂存、报授权（2 commit + 2 push 显式声明，仅 origin）；不 commit/push；不做 gitee | 起跑消息 三 / 九；Git 纪律 | in-bounds |
| F-11 | 台账 P113 段双语新增与完成记录；报告对 `docs/validation/fix-agent-cli-exec-bound{,_EN}.md`；证据包 `docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/` | 起跑消息 七 | in-bounds |

> 判定汇总：F-1..F-11 全部 in-bounds；无 out-of-bounds 项。本清单随片推进只增不改（⑧c 前）。
