# P140 ⑦ r2 复审输入：r1 发现处置（Sol M-1 / L-1 / L-2；Neon N-1…N-8；③ F-2）

- 复审对象：P140 `S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT` 修订后当前工作区
- 日期：2026-12-26
- 说明：每条含「发现 → 整改 → 证据锚点」；当前磁盘为准。

## 一、⑦ r1 Sol 发现处置

| 编号 | 严重度 | 处置 | 证据 |
|---|---|---|---|
| M-1 | Medium | 已整改：ADR-066 CN/EN 明列 C6 覆盖三名（`request-completion`、`launch-intent`、`terminal-intent`），并补「`launch-identity` 与 `terminal-closure` 独立门控、恒拒直至各自证据覆盖」；ADR 内 P141 承接项补 terminal 侧对称耦合注记 | `docs/ADR_REGISTER.md:77`；`docs/ADR_REGISTER_EN.md:78` |
| L-1 | Low | 已整改：三处 EN 登记 `no table copy` → `table body unchanged`（历史 P137 / ADR-064 文本不改） | `docs/ADR_REGISTER_EN.md:78`、`docs/DEV_PLAN_EN.md:246`、`docs/t027/REMAINING_SLICES_EN.md:3635` |
| L-2 | Low | 已整改：EN `stopped at ⑩ pending authorization` → `will stop at ⑩ pending authorization` | `docs/t027/REMAINING_SLICES_EN.md:3616`、`docs/DEV_PLAN_EN.md:246` |

## 二、⑦ 交叉 Neon 发现处置

| 编号 | 严重度 | 处置 | 证据 |
|---|---|---|---|
| N-1 | Medium | 已整改：CONTRACTS_EN R2 兜底句 `the parser enumeration and gating keep their current wording verbatim` → `the resolver enumeration and gating keep their current implementation unchanged` | `docs/CONTRACTS_EN.md:239` |
| N-2 | Medium | 已整改：台账 P141 候选登记 CN/EN 追加 terminal 侧对称耦合义务（`terminal-intent`（C6 覆盖）与 `terminal-closure`（独立门控、恒拒直至各自证据覆盖）在 `AgentRunnerTerminalPublisher` 的 pre-settlement 门 / 完整链无写重放门 / 不完整链恢复门 / 不得记录无法闭合的结算不变式上的耦合）；ADR-066 补注；报告 §8 将登记为 P141 承接项 | `docs/t027/REMAINING_SLICES.md:3650`、`docs/t027/REMAINING_SLICES_EN.md:3637`、`docs/ADR_REGISTER.md:77`、`docs/ADR_REGISTER_EN.md:78` |
| N-3 | Medium | 已整改：CONTRACTS CN/EN 最小限定「`launch-identity`、`terminal-closure` 以及未来经协议修订新增的其它记录类」/ "`launch-identity`, `terminal-closure` and any other record class added by future protocol amendment" | `docs/CONTRACTS.md:245`、`docs/CONTRACTS_EN.md:239` |
| N-4 | Low | 已整改：CONTRACTS_EN 附件 C 注记改为 `this table does not apply to `launch-identity` or `terminal-closure` (…)` | `docs/CONTRACTS_EN.md:298` |
| N-5 | Low | 已整改：同 L-1（三处 EN `table body unchanged`） | 同 L-1 |
| N-6 | Low | 已整改：ADR-066 删除第二列重复「未触发」句；第四列改为「截至本轮未触发 / not triggered as of this round」 | `docs/ADR_REGISTER.md:77`、`docs/ADR_REGISTER_EN.md:78` |
| N-7 | Low | 已整改：修订记录 §1 行级锚点补全 CN `:245`/`:310`、EN `:239`/`:298` | `02-contract/contract-revision-record.md` §1 |
| N-8 | Info | 承接：⑨ 全量重跑三作用域门禁、SELFTEST 849、Go/Linux vet/test、npm contracts（157）并重建 MANIFEST/SHA256SUMS；报告不沿用 ⑥ 预检读数 | 待 ⑨（报告 §9 回填） |

## 三、③ F-2 处置

- F-2（Low，EN `never lifted by` 较 CN「不受…联动」略窄）：已随 N-3 同句改为 `are not coupled to L/T slot evidence`，与 CN「不受 L/T 槽证据联动」等价。证据：`docs/CONTRACTS_EN.md:239`。

## 四、整改后机械读数（主控落盘；审查方只读引用）

- `git diff --numstat HEAD`：`docs/CONTRACTS.md` +2/-2、`docs/CONTRACTS_EN.md` +2/-2；`docs/ADR_REGISTER.md` +1/-0、`ADR_REGISTER_EN.md` +1/-0；`docs/DEV_PLAN.md` +1/-0、`DEV_PLAN_EN.md` +1/-0；`docs/t027/REMAINING_SLICES.md` +28/-0、`REMAINING_SLICES_EN.md` +28/-0。
- CONTRACTS 改后 SHA256：CN `0ae2baea5e58bedc8e88344947d65ef5508b57dd06769a9402156a8e2762b6ea`；EN `2e4f6ac2205f3f510a23470c76895b7bfe61b8d361b3e78be29d6215c8c424ad`（`02-contract/contract-revision-record.md` §1 与 `02-contract/contracts.diff` 已同步重算）。
- 单判据门禁（`--scope=tree`，`changed=36`）：G1-a PASS、G2 PASS、G3(a) PASS（四对 numstat 对称）、G4a PASS（36 files OK，证据树 28 excluded）、G4b PASS（`newCjk=513 unknown=[]`）、G6 全部 PASS，`TOTAL_FAIL=0`。
- 受保护面仍零 diff：准则 v1.99、门表 `s1-exit`、`schemas/`、fixtures（157）、`tools/gates/**`、`internal/**`、P136/P139 冻结证据、B7 两件钉住测试。
