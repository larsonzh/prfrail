## Section A 扫描范围与方法

基于基线 `HEAD=b660943e4e19e48782f31918b234ff02da76feb3`，只读复核共享输入包、三份裁定材料、差异快照、③ 报告、关键派生件、生产装配代码、台账、门表及双语登记原文；逐锚核对 P114 判定式、三锚证据、暂存范围、编码保真与硬边界。

## Section B 发现表

| # | SEVERITY | 位置 | 说明 |
|---|---|---|---|
| 1 | Low | docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/01-plan/01-proposal-r1.md:183；docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/slot-payloadlen-reconciliation.md:52 | 方案书复制清单将 `probe/main.go` 写作目标名 `probe-main.go`，实际入库名为 `probe-main.raw.txt`；对账件和③报告已说明字节保真，但该源→目标更名尚缺少报告对单一锚点，⑧a 的清单若未保留映射仍可能造成重检歧义。 |

## Section C 核验细节

- 判定式 `P1=true ∧ P2=false ∧ P3=false` 经三锚复核成立：旗标声明、装配流和真实 argv 在位；anchor 字段与真实 `dedicated:pfrail-agent` 一致；P2 因 launch-identity 未达成且 S1 同身份摘要未满足而假；P3 因七项仍有不可执行、未通过、部分或未执行项而假。
- ⑥统一裁定成立：门在真实 C2 argv 上运行并放行，`enforcement.json/capability.json` 的记录源为 `gen` 离线声明；因此只记为部分，不判通过，不改变 P3=false。
- 推翻条件④首命中成立，报告口径必须维持 blocked；门表无独立解锁证据，未见解锁宣称或门表修改。
- 案 B 文本落点、OB-167、ADR-068 和台账 P142段均与裁定转录对应；CN/EN numstat 分别对称，OB 状态闭集合法，未宣称其他特权已闭环。
- 槽位 payloadLen 与字节数逐槽相符；completion/terminal-intent 均为16字节空槽；三处转录瑕疵和终局 JSON 均已保真登记。
- 暂存快照未显示生产代码、门禁、schema、fixtures、冻结报告对、CONTRACTS或门表改动；P135工作集原件复核口径为34/34相等。

## Section D 可证伪性

- 若三锚中的任一锚失配、真实摘要无法绑定 dedicated身份，或P135 evidence可被证明不是该run的原始产物，P1结论应反转。
- 若 launch-identity发布成功、S1同身份实证补齐且P3七项全部可执行通过，P2/P3可能反转，但任一因子反转不足以推翻当前整体 false。
- 若后续真实矩阵探针取代离线声明并证明⑥通过，只改变P3的⑥子项和 P3整体可重评面，不单独改变当前P2=false。
- L-1可通过⑧a清单明确源→目标映射并与方案书目标名一致而闭合。

## Section E 未验证部分与推翻条件

- 本轮未重跑P135提升腿、未执行VM或代理探针、未改生产代码，未提交或推送。
- MANIFEST与SHA256SUMS尚按既定阶段预告在⑧a补齐，当前G8-a红态属未闭合阶段，不作为本轮额定缺陷。
- P142报告对和其最终双语镜像尚未落盘；⑧a前不得作已归档完成声明。
- 当前证据的编码与SHA256逐项以③及对账件机读结果为依据，本轮未额外启动终端重算字节；若源件重命名后哈希或字节数变化，L-1将升级为保真问题。

INDEPENDENT SCAN: FINDINGS
