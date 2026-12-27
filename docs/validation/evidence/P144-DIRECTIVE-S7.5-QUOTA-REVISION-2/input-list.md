# input-list（P144 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | v120 快照 | `docs/t027/CHECKLIST_v120{,_EN}.md` §二/§四/§六 | P143/P142 事实包；队列与待裁定（下一项 = 待用户点名新方向：S-G1 重估候选 / §7.5 修订片挂账候选；P143 已由点名闭环）；v120 冻结只读 |
| 2 | 准则（CN 权威 + EN 镜像） | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §7.5 / §1.7.4 (i)(ii)(v) / §12.4 同类额度例外处置记录块 / §0.3 变更日志 / 附录 C / §7.7 / §11.1 / §11.2 / §13.1 | §7.5 v1.98 现状 + 修订触发段义务（本片立项依据）；临时授权五要素与窗口口径；挂账块 4 例唯一真值源；版本包与留痕体例；盲审窗口口径；治理片权威台账边界（DEV_PLAN 冲突判定） |
| 3 | P129 报告对（v1.98 修订先例） | `docs/validation/p129-directive-s7.5-quota-recalibration{,_EN}.md` + ADR-055 / ADR-056 | §7.5 额度分层修订先例（R-1–R-10 落点、验收断言形态、升版 MINOR、守恒与六形状、§12.4 挂账销项形态、盲审先例与 ADR-056 归类） |
| 4 | P133 报告对 | `docs/validation/p133-s2-byok-acl-admission{,_EN}.md` + ADR-060 | v1.98 归零后新窗口第 1/2 例（⑦ r4 / r5 额度外收窄复审）实证输入 |
| 5 | P134 报告对 | `docs/validation/p134-s2-durability-evidence-production{,_EN}.md` + OB-165 / OB-166 | 新窗口第 3/4 例（⑦ r4 / r5 额度例外）实证输入；第 3 例达 §1.7.4 ⑤ 阈值 ⇒ 本片义务触发 |
| 6 | ADR 登记 | `docs/ADR_REGISTER{,_EN}.md`（ADR max 69；下一可用 = ADR-070；体例 ADR-052 / ADR-055 / ADR-060 / ADR-064 / ADR-066 / ADR-067 / ADR-068 / ADR-069） | ADR-070 顺延预告（本片立项 + 停点 1 裁定 + ② 升级条款如触发）与登记体例 |
| 7 | 门表 | `docs/validation/s1-exit{,_EN}.md` | 零改动声明（本片不改门表），00-step0 基线 SHA256 记录只读参照 |
| 8 | DEV_PLAN | `docs/DEV_PLAN{,_EN}.md` P1.9 | 只读核对（起跑消息要求 P1.9 P144 行与准则 §1.8.2 / §11.2 冲突 ⇒ COD-1 登记、步骤 0 不写，列停点 1 候选 c） |
| 9 | 台账 | `docs/t027/REMAINING_SLICES{,_EN}.md` | P143 段体例 + 完成记录；P144 段新增落点；已知缺陷 DR-23 观察中口径 |
| 10 | P143 报告对 | `docs/validation/p143-s2-sg1-reassessment{,_EN}.md` | 最新事实包（S-G1 维持「不通过」建议、ADR-069）；行数锚 377→378 漂移登记对照 |
| 11 | P142 报告对 | `docs/validation/p142-s2-sg8-revalidation-3{,_EN}.md` | S-G8 事实包照录（判定式 false、环境前置登记案 B、OB-167） |
| 12 | P141 / P140 报告对 | `docs/validation/p141-s2-lt-durability-class-granularity-wiring{,_EN}.md` / `docs/validation/p140-s2-lt-durability-class-granularity-contract{,_EN}.md` | 事实包照录（L/T 记录类粒度、c6slot 三条目、intent proven 仅 windows × 前提 P） |
| 13 | 步骤 0 基线读数 | `docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/00-step0/`（`selftest-baseline.txt`、`gate-baseline-{tree,index,ci}.txt`、`baseline-summary.md`） | SELFTEST 849/849 与三作用域 `TOTAL_FAIL=0` 基线留痕 |
| 14 | 准则基线 SHA256 | `docs/DELIVERY_DIRECTIVE{,_EN}.md`（CN `6d50b106…ee49` / EN `c43125f9…b427`，全文见 00-step0/baseline-summary.md） | 本片修订前准则字节基线（改前 / 改后哈希对留痕） |
| 15 | 判据本体基线 | `tools/gates/**`（`gate.js`、`selftest.js`、`lib/criteria/**`、白名单文件） | `tools/gates/**` 判据本体零改动声明（SHA256 基线核对；判据引用额度数值 ⇒ 停报） |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- v120 及更早快照、P125–P143 报告对与证据包冻结，不追改、不回写（含 P136 rig、P139/P140/P141/P142/P143 证据）。
- 门表 `docs/validation/s1-exit{,_EN}.md`、CONTRACTS 对 v1.99、INSTALLATION、schemas 与 fixtures（157）只读（本片零改动声明）。
- `tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集只读复用，不属本片临时件、⑧c 不清除。
- `tools/gates/cjk-newwords.txt` 按需，unknown 即停报、绝不扩白名单。
