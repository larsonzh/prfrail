# P142 ⑦ 终审报告（r2）

**本轮不放行。** H-2、M-2、M-3、M-4、L-1、L-4 已闭合。H-1、M-1 在③报告中已改正，但现行共享输入包和 r2 暂存快照仍保留相反口径。实际判定不变：P1 真、P2 假、P3 假；条件④由 Step 6b 通过且 ② R-1 不可执行首命中，断言推翻，**S-G8 维持 blocked，不宣称 S-G1 或 S-G8 解锁**。

| 编号 | 级别 | 位置 | 说明 | 建议 |
|---|---|---|---|---|
| H-1 | High | [共享输入包 §3](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/05-input-package.md#L34)、[r2 暂存文本](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-input-changes-r2.diff#L3544) | 仍写「零 dispatch」子句已失效，与 [P114 原判据](docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md#L69)及③更正冲突。P124 的 restricted 负例与 P135 的 dedicated 正向派发前提不同；本片未新增同条件负例。 | 同步共享输入包：任一受保护域 mutation right 获授即 `REFUSED`、零派发。保留方案书和停点原件，不把历史误述当现行判据。 |
| M-1 | Medium | [共享输入包条件④](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/05-input-package.md#L35)、[r2 暂存文本](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-input-changes-r2.diff#L3545) | 仍把「未通过」并列为触发依据，扩大了 [P114 条件④](docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md#L70)。③已正确收窄，结论本身不变。 | 只以 Step 6b 通过且 ② R-1 不可执行为依据。其余结果只归 P3；报告对补齐①至③各自未命中的依据。 |
| L-2 | Low | [起跑 F-11](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/freedom-list.md#L17) | 起跑口径已被停点 1 裁定替代。保留原件、用报告残余和归档说明勘误足够。 | 从归档入口指向[停点 1 裁定](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/02-stop1/02-stop1-ruling.md#L13)和 [ADR-068](docs/ADR_REGISTER.md#L79)，写明不属额度例外、不按 OB-37 登记、不得作先例。 |
| L-3 | Low | [⑥ r2 哈希说明](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/06-independent-scan-r2.md#L12) | `CBV?` 是转述误串，不是 A2 期望值或实测值。报告残余和归档说明足以收口，无需改历史原件。 | 核对只认 `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333`，并从归档说明链接到③的 A2 记录。 |
| L-5 | Low | [r2 新归档的 r1 回执](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-final-review-sol-r1.md#L7) | 聊天中的工作区相对链接原样入档后，从证据目录渲染时解析不到仓库根目录。 | 归档入口提供可解析的相对链接，保留原回执内容。 |

**行为/一致性核对**
- **H-2、M-4：** OB-167 [中](docs/DELIVERY_DIRECTIVE.md#L1319)、[英](docs/DELIVERY_DIRECTIVE_EN.md#L1319)都只登记 `SeAssignPrimaryTokenPrivilege`，保留四要素、登记状态和其余特权未实测声明。[中文台账](docs/t027/REMAINING_SLICES.md#L3687)与[英文台账](docs/t027/REMAINING_SLICES_EN.md#L3674)均为「已裁定、进行中」，未提前标完成。案 B §1.2 双语等价；ADR-068 与裁定一致。
- **M-2、M-3：** [C2 转录](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/03-transcript-20261226.txt#L443)与[状态事件](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/state-events.jsonl#L8)支持③的更正：离线 stub 不是 host-auth 候选。序列 8 在 `12:27:44.364Z` 先转 `RUNNING`，随后发布 launch-intent、spawn；身份发布被拒并回收后，序列 9 在 `12:27:44.880Z` 转 `FAILED`。未到达 terminal-closure，[费用账本](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/cost-ledger.json#L46)未结算。
- **L-1、L-4：** [③对比门说明](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-verify/03-fact-check-report.md#L48)已限定为不认领本轮 permit、不新建本轮标记或派发工件，不把预置目录和账本算入。P3 的⑥仍是**部分、不判通过**：实际 argv 通过对比门，矩阵仍是离线声明。[默认](tmp/P142-S2-SG8-REVALIDATION-3/04-local/test-default.txt)和 [c6slot](tmp/P142-S2-SG8-REVALIDATION-3/04-local/test-c6slot.txt)留存日志各有 15 个通过包、4 个无测试包，与输入包修正一致。
- **后续：** 先修正共享输入包，用剩余一次收窄复审核对 H-1、M-1。放行后，⑧a 补中英报告、证据清单与 SHA256 校验表，披露 L-2/L-3、转录瑕疵及顺序勘误、probe 更名与原字节保留、真实候选未验及终局未结算。⑨复核最终暂存集，⑧b 再按实况更新完成态。

**独立读数**
- [r2 快照](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-input-changes-r2.diff)有 62 个文件头，不含审查差异快照本身。五对登记文件增量对称：ADR、OB、DEV_PLAN 各 `+1/-0`，安装文档 `+3/-0`，台账 `+26/-0`。整改表格未见列数破损；准则正文未改，版本仍为 `v1.99`。快照未见门表、契约、生产代码、gate 实现、Schema、fixtures 或前序冻结件变更。
- 暂存文本可见整改证据文档的 BOM；A2 原件与复制件文本一致，SHA256 与③机读件及步骤 0 快照相符。只读复审未重算字节哈希或全面复验 LF；P135 的 34 件原件不变和 probe 的 CRLF 保真沿用③的核验，不外推至整个 tmp 目录。
- [留存门禁](tmp/P142-S2-SG8-REVALIDATION-3/gate-after-blindfix.txt)仅 G8-a 失败，清单与校验表当前确实缺失；G8-b/c 尚无通过证据，该日志也不是 r2 最终门禁。本轮未重跑测试或门禁、未新增探针、未重跑提升腿，未修改、提交、推送或操作 gitee。

FINAL REVIEW: FINDINGS
