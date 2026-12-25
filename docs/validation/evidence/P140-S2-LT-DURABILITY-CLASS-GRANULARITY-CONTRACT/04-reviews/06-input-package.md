# P140 ⑥ 独立扫描输入包（r1）

- 切片：P140 `S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT`（协议修订类 docs-only · M · 中高风险 · 触契约语义）
- HEAD = origin/main = `886a206`；准则 v1.99（未改）；基线 SELFTEST 849/849；三作用域基线 `TOTAL_FAIL=0`（index/tree changed=0、ci changed=2）
- 变更集：8 个已跟踪文档修改 + 19 个未跟踪证据包件（`docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/`）

## 主控已落盘读数（只读材料；审查方不得声称执行命令）

- `git diff --numstat HEAD`：`docs/ADR_REGISTER.md` +1/-0、`docs/ADR_REGISTER_EN.md` +1/-0；`docs/CONTRACTS.md` +2/-2、`docs/CONTRACTS_EN.md` +2/-2；`docs/DEV_PLAN.md` +1/-0、`docs/DEV_PLAN_EN.md` +1/-0；`docs/t027/REMAINING_SLICES.md` +28/-0、`docs/t027/REMAINING_SLICES_EN.md` +28/-0。
- 改动行号：`docs/CONTRACTS.md` 第 245 行（记录类覆盖边界句）与第 310 行（附件 C 表头注记）；`docs/CONTRACTS_EN.md` 第 239 行与第 298 行。
- 单判据门禁检查（`--scope=tree`，`changed=26`）：
  - `G1-a table structure` PASS（no `||` on added rows）
  - `G2 placeholder residue` PASS（none）
  - `G3(a) symmetry` PASS（四对 CN/EN numstat 对称：ADR +1/-0、CONTRACTS +2/-2、DEV_PLAN +1/-0、REMAINING_SLICES +28/-0）
  - `G4a BOM+LF` PASS（26 file(s) OK，证据树 18 excluded）
  - `G4b CJK diff minus whitelist` PASS（`newCjk=509 unknown=[]`，whitelist=65）
  - `G6` 全部 PASS（G6-4 expiring literal：新增 64 行命中 0；G6-8 DR 集合无冲突）
  - 以上 `TOTAL_FAIL=0`。

## 只读输入清单

1. `00-briefing.md`（起跑消息）、`input-list.md`、`02-stop1/02-stop1-ruling.md`（用户停点 1 裁定）
2. `01-plan/01-proposal-r1.md`（① 修订方案书，第六 / 七章为草案全文）
3. `02-contract/contract-revision-record.md`、`02-contract/contracts.diff`（两处修订 + 守恒声明 + 哈希）
4. `03-verify/tester-report.md`（③ 契约事实核对，`TEST: DONE`，Low 3）
5. `04-reviews/05-pre-review-r1.md`（⑤ 预审 r1，`PRE-REVIEW: PASS`，Medium+ 0）
6. `04-reviews/06-input-changes.diff`（8 个已跟踪文件的完整 `git diff HEAD`）
7. 当前磁盘：`docs/CONTRACTS.md` / `docs/CONTRACTS_EN.md`、`docs/t027/REMAINING_SLICES.md` / `REMAINING_SLICES_EN.md` 的 P140 段、`docs/ADR_REGISTER.md` / `ADR_REGISTER_EN.md` 的 ADR-066 行、`docs/DEV_PLAN.md` / `DEV_PLAN_EN.md` 的 P140 行
8. 守恒对象结论：`docs/validation/p139-s2-lt-durability-slot-evidence.md` §1 / §2 / §7 / §8
9. 只读参照（解析器现状）：`internal/adapters/agent_runner_replay_store.go`、`agent_runner_replay_store_c6_evidence.go`、`agent_runner_replay_store_launches.go`、`agent_runner_replay_store_terminals.go`、`agent_runner_terminal_publisher.go`

## 约束

- 全部输入只读；审查方不得创建、修改或删除任何文件（含 `tmp/`）；不得声称执行过命令（数据来源只写「读取主控落盘的 `<路径>`」）。
- 报告以最终消息返回（主控转录落盘至 `04-reviews/06-independent-scan-r1.md`）。
- 输入消毒：无 IP / 用户名 / 主机名 / SSH 路径 / 凭据 / token。
