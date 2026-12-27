本轮为 P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2` 的 ⑦ 终审 r4（`independent-reviewer`，Sol Max 第 4 读），仅复核 R3 三项闭合路径、② 整改 diff 及其回归。按[停点裁定](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/07-r3-ruling.md#L22)，第 4 读仍在治理片 `1+4` 字面内，不构成额度例外、不占 OB 号；如实标注「低于字面、系用户 2026-12-28 裁定、不得作先例」。全程只读，未修改文件、暂存、提交或推送。

**R3 裁决**
| 项 | 裁决（CLOSED/OPEN） | 磁盘证据锚点与理由 |
|---|---|---|
| R3-01 | OPEN | [⑥ r3 原行](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/06-independent-scan-r3.md#L29)仍在。实测白名单从 65 项置空后，G4b 仍为 `PASS newCjk=481 unknown=[]`，覆盖缺口成立。用实际判据在内存中构造 `龘` 样本，复现了 PASS→FAIL→PASS；但[落盘反例](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-integration/g4b-guard-counterexample.txt#L39)的第三态不能由所载步骤推出，见 R4-01。 |
| R3-02 | CLOSED | [V-4 表项](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/05-input-package.md#L42)与[核实口径](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/05-input-package.md#L75)均可执行。固定 `HEAD=d2683e6` 枚举 17 条夹具路径，原始 blob 与工作树逐路径 SHA256 为 `17/17` 全等；目录 porcelain 为空，含未跟踪检查。[契约测试 4/4](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-integration/local-validation.txt#L42)已单列，不替代字节核对。 |
| R3-03 | CLOSED | [中文起跑条件](docs/t027/REMAINING_SLICES.md#L3755)和[英文起跑条件](docs/t027/REMAINING_SLICES_EN.md#L3742)均明确四例仅为本次销项，全窗按 §1.7.4 (ii) 合并 §12.4 台账与 ADR 并去重。仅在内存中去除各自注记，即可回推到 r3 的两侧 SHA256，确认历史行其余字节未改。 |

**新发现**
| 编号 | 严重度（High/Medium/Low） | 位置 | 描述 | 建议修复 |
|---|---|---|---|---|
| R4-01 | Medium | [缓存说明](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-integration/g4b-guard-counterexample.txt#L12)、[第三态](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-integration/g4b-guard-counterexample.txt#L39) | 第二态已命中同键缓存，并将该未跟踪路径计入 `changed=2`。只撤回 `docs/probe.md` 不会移除缓存，第三态应为 `hit`、`changed=1`，记录却是 `miss`、`changed=0`。`EXIT=0/1/0` 与守卫行为相符，但不能补足这一步。 | 补录实际缓存操作及基线语料内容；没有可追溯记录时，重新取证完整三态。 |
| R4-02 | Low | [diff 字节数](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/02-directive/directive-revision-record.md#L34)、[ADR 短哈希](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/02-directive/directive-revision-record.md#L62) | 四文件 diff 实为 `74972` 字节，非 `73510`。中文 ADR 完整 SHA256 正确，但补充节的尾码写成 `cad0`，实际为 `ad0a`。 | 同步两处读数；不需要改动三份 diff。 |
| R4-03 | Low | [r4 输入的②回执引用](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/07-r4-input.md#L28) | 以证据包为根无法解引用该路径。[实际回执](tmp/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/06-dispatch-receipts/02-remediation.json#L2)仅在临时目录；其角色和模型相符，但清理临时目录后，证据包将无法凭此引用核对派单。 | 明确当前路径为临时位置，封包前归档实件并更新引用。 |

**机械核对**
- `git diff --numstat HEAD`：ADR、准则、台账三对分别为 CN/EN 各 `+1/-0`、`+23/-4`、`+26/-0`。Porcelain 仅六个未暂存修改和证据包；门禁本体 `101/101` 路径字节全等，门表及 CONTRACTS `4/4` 哈希全等，Go、INSTALLATION、schemas 无差异，sessbridge 干净。
- 改后 SHA256（CN / EN，首尾缩写）：ADR `8da6169e…ad0a` / `912c3670…edfc`；准则 `75fb5af0…5a11` / `5b8734e0…5794`；台账 `abc2a3a2…f7bf` / `24db30cd…bc4b`。两份四文件 diff（各 `74972` 字节）和六文件 diff（`110361` 字节）均与对应 `git diff HEAD` 逐字节一致。
- [ADR-070 中文](docs/ADR_REGISTER.md#L81)与[英文](docs/ADR_REGISTER_EN.md#L82)均补齐②升级的四要素、整改后回退 Flash 和不得作先例，并登记⑦第 4 读不构成额度例外、不占 OB 号。两侧回推均匹配 r3 哈希，准则对本轮未变。
- Info：G3、G4a、G4b 独立复算与[原始门禁](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/07-input-gates-r4.txt#L6)一致；G4b 三作用域 `newCjk=481/0/139`，均 `unknown=[]`。tree 的 `49→51` 仅差本轮日志及输入摘要两个证据文件。原始退出码 `1/1/0` 与 tree 仅 G8-a、index 仅 G5(f)、ci 无失败相符；本地 ci 比较 `HEAD^1..HEAD`，不证明未提交的 P144 通过。

**未覆盖**
未重建已清理的 probe，未重跑全量门禁、SELFTEST、Go 或契约测试；`849/849` 与 `4/4` 为落盘读数。未重审全文，不覆盖最终报告对、封包及后续交叉复核。仍有 Medium，按停点裁定停报用户，不进入后续环节，不追加轮次。

FINAL REVIEW: FINDINGS
