定点回读完成：G6-7 不识别 `P144` 或 `ADR-070`，不能替代 V-10 的逐项验收。我会把需要原位整改的发现、留待 ⑨ 的证据，以及须由用户裁定的事项分别列出。**审查对象**
P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2`，⑦ 第 1 读。**候选 A 的主要条款已落盘，但当前不能放行**：⑥ 原文逐字转录会触发 G7-f，④ 格式输出也不符合基础门禁。本轮只读，未执行命令、修改文件、暂存、提交或推送。

本地 HEAD 为 `d2683e61e1921cb549ea24320cbc21be3c1e6e09`；起跑时 `origin/main` 同值见[基线摘要](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/00-step0/baseline-summary.md#L7)。按[六文件 diff](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/05-input-changes.diff)复算：准则 CN/EN 各 `+23/-4`，ADR 各 `+1/-0`，台账各 `+26/-0`；另有 P144 新证据文件。准则由 v1.99 升至 **v1.100 MINOR，2026-12-27**。

**逐项核验**
- **版本与规则**：[头部](docs/DELIVERY_DIRECTIVE.md#L3)、[§0.3 四栏日志](docs/DELIVERY_DIRECTIVE.md#L148)版本和日期一致；[§7.5](docs/DELIVERY_DIRECTIVE.md#L855)的 [M 档行](docs/DELIVERY_DIRECTIVE.md#L863)为「1（终审）+ 4（复审）」。第 2 次仍收窄输入，第 3、4 次分别以第 2、3 次仍余 Medium+ 为前提，只核前轮闭合路径，与 L 档同口径；在飞片不套用新额度。
- **四例与销项**：[P133 原报告](docs/validation/p133-s2-byok-acl-admission.md#L104)支持 r4 `4M+1L`、r5 `3M+1L` 加一项新类别残余；[P134 原报告](docs/validation/p134-s2-durability-evidence-production.md#L115)支持 r4 `2H+2M+2L`、r5 `2M+1L`。[第二例触发链](docs/DELIVERY_DIRECTIVE.md#L873)与[挂账块](docs/DELIVERY_DIRECTIVE.md#L1351)对应 ADR-060、OB-165、OB-166：第 3 例触发，四例保留不计数，自 v1.100 按 §7.5 整条归零。P136/P137/P139 只作记录态注记，不补登、不改史。轮次计数正确，样本范围表述见 M-03。
- **抽查、附录与 ADR**：[⑬ 判定](docs/DELIVERY_DIRECTIVE.md#L1349)符合[§7.7](docs/DELIVERY_DIRECTIVE.md#L902)：三触发语义不成立，P144 是自 P135 起第一个非必抽正式片，`1 < 4`，不抽；P136 实际轮数见 L-01。[C.0bl](docs/DELIVERY_DIRECTIVE.md#L2786)接在 C.0bk 后、C.1 前，九项字段齐全，明确无正文效力。[ADR-070 CN](docs/ADR_REGISTER.md#L81) / [EN](docs/ADR_REGISTER_EN.md#L82)四要素、硬边界及②未触发记录态齐全。
- **双语与边界**：[CN 台账](docs/t027/REMAINING_SLICES.md#L3740) / [EN 台账](docs/t027/REMAINING_SLICES_EN.md#L3727)已转正，并载明停点裁定。两侧定向核对未见单侧规则漂移；下列为两侧共有的问题。[六形状记录](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/02-directive/directive-revision-record.md#L22)为行数 `2869`、加粗 `6810`、竖线 `4981`、空行 `643`、反引号 `7826`，标题行号序列全等；整文件读数来自落盘复算，本轮未重算字节。六文件 diff 与③范围记录均未显示门表、CONTRACTS、INSTALLATION、schemas、fixtures、判据本体、生产代码、DEV_PLAN 或冻结件改动。COD-1 符合[§11.2 OB-12](docs/DELIVERY_DIRECTIVE.md#L1078)，亦与 [P129 先例](docs/validation/p129-directive-s7.5-quota-recalibration.md#L46)一致。
- **门禁**：按[§6.3](docs/DELIVERY_DIRECTIVE.md#L695)静态核对，G1-a／G1-b、G2、G3(a)／G3-b 未见新增行异常；G4a 六份受跟踪 Markdown、G4b `unknown=[]`／白名单 65 来自[③记录](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/03-verify/tester-report.md#L79)。G6-1 无完成态冲突、2 无实得成本冲突、3 无新 run 号、4 无有效命中、5 目标区节号可解析、6 无新增 OB 状态行、7 无适用的新声明 ID、8 无 DR 结构化登记。G7-g 有③派单，仍须正式报告落表；G7-f 见 H-01。G8-a 缺 MANIFEST／SHA256SUMS 属 ⑧a/⑨ 前预期，**未通过也不作越界发现**；G8-b/c/d 待验。G9 未见临时件入 diff；路径软扫描与 ⑧c 清洁仍待核验。

**验收断言**
| 断言 | 当前证据与 ⑨ 核对口径 |
|---|---|
| V-1、V-2 | V-1 可执行：双语表行与日志分别核对，G1-b 只证明版本日期。V-2 有起跑 `849/849`，终态仍须落盘 `--selftest` 原始结果。 |
| V-3、V-4 | V-3 方案要求比较当前文件与 HEAD；[审查包摘要](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/05-input-package.md#L41)弱化了比较，见 M-04。V-4 查受保护路径的完整变更清单及门表、CONTRACTS 四枚哈希；夹具 157 由[契约测试](tools/contracts/contracts.test.js#L89)断言。 |
| V-5、V-6、V-7 | 已有对称、六形状、`unknown=[]` 与 G6-4 预检依据；⑨ 须针对最终变更集保存 G3、G4b、G6 原始输出。 |
| V-8、V-9、V-10 | V-8/9 静态已见双语四例保留、销项与「不抽」；⑨ 应按块核对两侧正文，而非只 grep 标题。V-10 的 C.0bl、台账、ADR 在位，报告对待 ⑧a；G6-7 不能替代完整性断言。 |

**发现清单**
| 编号 | 严重度 | 位置 | 描述 | 建议修复 |
|---|---|---|---|---|
| H-01 | High | [⑥ Section B](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/06-independent-scan-r1.md#L4)、[结论](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/06-independent-scan-r1.md#L28)、[G7-f 判定](tools/gates/lib/criteria/g7.js#L958) | `I-01` 的 `Low` 单元格计作严重度行，块末却是 `INDEPENDENT SCAN: PASS`。把原文放入新报告的 `sixstage` 即命中「must be FINDINGS」。 | 保留原文，不由主控改写结论或删行来过门；按 §7.2.2 登记无效输出，由用户确认是否允许在既定额度内重发。不得冒用历史豁免。 |
| M-01 | Medium | [④ 原始输出](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-integration/local-validation.txt#L1)、[§6.1](docs/DELIVERY_DIRECTIVE.md#L665)、[执行器](tools/gates/gate.js#L115) | `gofmt -l .` 退出 0，但列出 P135 工作集的 `gen/main.go` 和 `probe/main.go`；实际判据要求 stdout 为空。`--skip-base` 全绿不能覆盖此红态。 | 停报环境冲突，保持 P135 冻结；请用户确认等价的隔离验证方式，取得空输出后方可登记格式通过。 |
| M-02 | Medium | [⑥ Section C](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/06-independent-scan-r1.md#L17)、[§7.1](docs/DELIVERY_DIRECTIVE.md#L797)、[§7.3](docs/DELIVERY_DIRECTIVE.md#L845) | ⑥ 明文采评⑤清单；本轮⑦派单也明确附读⑤⑥，不能宣称首读满足硬隔离。⑥ 的 D/E 未给可证伪反例、推翻 PASS 的条件；修订后原始门禁读数也未随当前输入就绪，不能用步骤 0 基线顶替。 | 如实登记输入偏差与证据来源。若获准补读，使用不带前序清单的材料和当前原始读数；⑨ 单列 A12，用独立正反例验证「前轮无 Medium+ 不得开第 3/4 次」及归零不改史。 |
| M-03 | Medium | [§7.5 校准段](docs/DELIVERY_DIRECTIVE.md#L871)、[C.0bl 实证](docs/DELIVERY_DIRECTIVE.md#L2796)、[P133 r5](docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-final-review-r5-sol.md#L3)、[P134 r5 闭合表](docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r5-review-findings.md#L10) | 「全部为」把四次历史读等同于新规的「只核前轮 Medium+」。P133 r5 实际还核 Low 和类级整扫，并另记新类别；P134 r5 明列 L1/L2 闭合。四例是本次挂账样本，不是按[§1.7.4(ii)](docs/DELIVERY_DIRECTIVE.md#L288)合并台账与 ADR 后的全窗总账。 | 双语限定为「本次挂账四例；仅以其中 Medium+ 闭合路径佐证新收窄形态」，仿 P129 区分整轮与有效样本。保留 `1+4`、四例销项及历史 ADR，不扩大裁定。 |
| M-04 | Medium | [方案书 §5](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/01-plan/01-proposal-r1.md#L267)、[V-3/V-10 摘要](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/05-input-package.md#L41)、[G6-7 ID 正则](tools/gates/lib/criteria/g6.js#L906) | V-3 用 `ls-tree HEAD` 对同一 HEAD 清单，不能证明当前字节；清单是 Git blob ID，不是 SHA256。V-10 的 numstat 不含未跟踪报告，G6-7 也不识别 P144 或 ADR-070。以摘要作验收会出现假绿。 | ⑨ 对基线和待交付字节逐路径复算 SHA256，另核对新增、删除及未跟踪路径；对 C.0bl、台账、ADR、报告双侧分别作存在性和内容断言，保存原始结果。 |
| L-01 | Low | [⑬ 判定](docs/DELIVERY_DIRECTIVE.md#L1349)、[P136 实录](docs/validation/p136-s2-launch-terminal-durability.md#L118) | 「P135–P143 均为必抽盲审 1 次」易被读成实得轮数。P136 实为 3 次（授权 1、越界 2），不影响 P144 不抽。 | 中英文均写「均属必抽类，不计入按比例分子」，报告另留 P136 实得数，不追改冻结报告。 |
| L-02 | Low | [I-01](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/06-independent-scan-r1.md#L7) | ⑥ 记录输入包无 BOM 且为 CRLF；未见修后字节证据。G4a 排除证据树，G8-c 不直接核载荷编码。 | 由主控复测；若仍命中，仅归一 BOM/LF，保留正文并记录原始、归档哈希。本轮无法独立确认当前字节。 |

**结论与残余**
③ F-01 已原位闭合；F-02/F-03 仍待原始读数和正式归档，不能计作已通过。⑤ P5R-I1 的枚举重叠不改变「整条」口径，I2 是步骤 0 时点记录，I3 的基线补录已披露但不能替代 M-04。④ 留存证据支持 build、vet、Go 测试及 npm 测试退出 0；未见 Linux vet、`c6slot`、修订后 SELFTEST 或终态三作用域读数。

**不放行，不代裁。** 维持候选 A 和既定⑦配额，不自动补读、加轮或启用②升级；不得动冻结 P135 工作集，也不得用新 `1+4` 补本片额度。格式环境冲突及超出现有授权的重发交用户裁定。关闭阻断项后，再凭 ⑨ 原始证据判定收口。

FINAL REVIEW: FINDINGS
