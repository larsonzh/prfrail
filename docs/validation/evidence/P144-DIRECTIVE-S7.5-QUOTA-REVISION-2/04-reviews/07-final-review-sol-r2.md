# P144 ⑦ 终审 r2

**不放行，须停报用户。** 隔离验证足以证明 P144 未引入 Go 格式问题，但不能把原工作树的 §6.1 格式门禁判为通过。⑥ r2 的可证伪性审计和 V-3 的验收路径也尚未闭合。

本轮为 `independent-reviewer` / `GPT-6.2 Sol (copilot)` Max 第 2 读、首次复审。P144 预设为 1 终审 + 2 复审，低于治理片行 `1+4` 字面，系用户 2026-12-27 裁定，不得作先例。全程只读，未改文件、暂存、提交或推送。

**r1 逐项裁决**

| 编号 | 裁决 | 磁盘证据与理由 |
|---|---|---|
| H-01 | CLOSED | [无效登记](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/06-independent-scan-r1-invalid-note.md#L4)保留 r1 原文，实测 SHA256 为 `a773997a715190d914e9bc3cd2e3b08dc09fd152f5f2c1d42fe65d840c9d7930`。r2 [Section B](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/06-independent-scan-r2.md#L7)为「无」，[末行](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/06-independent-scan-r2.md#L40)为 `PASS`，原 G7-f 严重度矛盾已消除。r1 原文应作为无效历史证据保留，不作有效围栏转录。 |
| M-01 | OPEN | [隔离原始读数](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-integration/gofmt-isolated.txt#L4)与本轮复测一致：跟踪源码格式干净，但 `gofmt -l .` 仍有两条输出。技术归因成立，硬门未闭合。 |
| M-02 | OPEN | [盲态输入](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/06-input-r2.md#L6)及[当前门禁读数](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/06-input-gates-r2.txt#L6)已就位，Section E 有推翻条件。但 [Section D](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/06-independent-scan-r2.md#L27)没有逐条说明移除哪项守卫会让哪些检查变红、哪些仍绿，也没有列未覆盖不变量，不满足[§7.2.2-D](docs/DELIVERY_DIRECTIVE.md#L825)。此外，[⑦ r1 派单](tmp/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/06-dispatch-receipts/07-final-review-sol-r1.json)明确附前序结论；⑥ 重发及本次复审不能追认 ⑦ r1 满足[首读硬隔离](docs/DELIVERY_DIRECTIVE.md#L845)。 |
| M-03 | CLOSED | [校准段 CN](docs/DELIVERY_DIRECTIVE.md#L871) / [EN](docs/DELIVERY_DIRECTIVE_EN.md#L871)及 [C.0bl 实证 CN](docs/DELIVERY_DIRECTIVE.md#L2796) / [EN](docs/DELIVERY_DIRECTIVE_EN.md#L2796)均限定为挂账样本，仅以其中 Medium+ 闭合路径佐证，不再把整轮视为同型。`1+4`、四条销项及归零不改史均保留。触发段另有 R2-02。 |
| M-04 | OPEN | [V-10](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/05-input-package.md#L48)已改为双侧存在性与内容断言，不再依赖 G6-7；但 [V-3 所指的 §7](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/05-input-package.md#L74)不能按文执行，见 R2-01。 |
| L-01 | CLOSED | [⑬ CN](docs/DELIVERY_DIRECTIVE.md#L1349) / [EN](docs/DELIVERY_DIRECTIVE_EN.md#L1349)改为类别判定，不再声称实得轮数。[P136 实录](docs/validation/p136-s2-launch-terminal-durability.md#L118)仍为 3 次（授权 1、越界 2）；不改变 P144 为窗口第一个非必抽片、`1 < 4` 不抽的结论。 |
| L-02 | CLOSED | [编码补记](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/05-input-package.md#L76)对应的现行文件实测为 9,887 B、UTF-8 BOM、CR=0、LF=76，SHA256 `050b2e07f792b8bcbfa783f7654c19f374d382adc88cd6b333a40fc48bcf5a98`。当前编码已修；历史哈希的证据归因另见 R2-03。 |

**新增发现**

| 编号 | 严重度（High/Medium/Low） | 位置 | 描述 | 建议修复 |
|---|---|---|---|---|
| R2-01 | Medium | [输入包 §7](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/05-input-package.md#L74)、[实际基线](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/02-directive/pre-change-sha256.txt#L1) | 补记指向不存在的 `00-step0/pre-change-sha256.txt`。实际基线没有 `tools/gates/**` 逐路径记录，也包含本片应变更的准则和 ADR；仅更正目录仍不能执行 V-3 的零改动断言。 | V-3 从固定基线枚举 101 个门禁路径，逐项比较基线与交付字节 SHA256，另核新增、删除及未跟踪路径；V-4 单列门表、契约、安装、schema 和 fixtures 的保护范围。 |
| R2-02 | Medium | [触发段 CN](docs/DELIVERY_DIRECTIVE.md#L873) / [EN](docs/DELIVERY_DIRECTIVE_EN.md#L873)、[⑤ r2](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/05-pre-review-r2.md#L27) | 触发段仍写「新窗口 4 例」，EN 为 `the 4 cases of the new window`；⑤ r2 又将挂账块称为计数真值源。按 [§1.7.4(ii)](docs/DELIVERY_DIRECTIVE.md#L288)，台账与 ADR 须合并去重。[ADR-063 ⑤](docs/ADR_REGISTER.md#L74)和 [ADR-064](docs/ADR_REGISTER.md#L75)各有不在本次四条销项内的登记，四条挂账不能作为全窗总数。 | 双语将触发链限定为「本次挂账的四例」，区分销项范围与全窗计数；不改 `1+4`、四条销项、归零规则或历史登记。 |
| R2-03 | Low | [L-02 处置登记](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/07-r1-findings-disposition.md#L14)、[⑥ r1 I-01](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/06-independent-scan-r1.md#L7) | 「与 I-01 读数一致」的归因范围过宽。I-01 只记了 BOM、CR 和 LF，未记 8,544 B 或历史 SHA256。 | 将一致性限定为编码形态及换行计数；旧字节数与哈希保留为回推读数，不称已获独立印证。 |

**隔离与停报**

486 个跟踪 Go 文件格式输出为空，SHA256 逐路径与 `d2683e6` 一致，无未跟踪的非忽略 Go 文件。全树命令退出 0，但仍只列 P135 的两个 gitignored 冻结文件。因此，隔离在**交付源码格式及本片归因**上等价，在**当前工作树全树判定**上不等价。[P143 参照](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/05-input-package.md#L74)证明范围命令曾被采用，不构成 P144 豁免；[§6.1](docs/DELIVERY_DIRECTIVE.md#L665)和[执行器](tools/gates/gate.js#L115)均要求全树输出为空，[停点 1 裁定](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/02-stop1/02-stop1-ruling.md#L23)未授权替换。按[起跑停止条件 ②](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/00-briefing.md#L52)，停报用户确认正式取证口径。建议保留 P135 原状，在经确认的同字节隔离工作树真跑原门禁；当前 base 仍记红，不自行开启下一读。

**守恒与未覆盖**

- 准则六形状实测全等：按 LF 切分含末尾空项为 `2869 / 6814 / 4981 / 643 / 7826`，166 个标题位置相同。准则、ADR、台账三对分别为 `+23/-4`、`+1/-0`、`+26/-0`；四份前后哈希及三份 diff 与[修订记录](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/02-directive/directive-revision-record.md#L19)相符。100 条新增行未发现未转义表格拼接；受保护路径无 diff，666 个 Go 及保护路径字节与基线一致，其中含 101 个门禁文件。sessbridge 工作树无变更。
- [阶段门禁记录](docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/04-reviews/06-input-gates-r2.txt#L9)支持 G1/G2/G3、G4b `unknown=[]`、G6-4 零命中及 SELFTEST `849/849`。tree 仅 G8-a、index 仅 G5(f) 为阶段态；本地 ci 的 `changed=4` 对应 P143 回填，不能作为 P144 的 CI 通过证据。
- 未重跑全量门禁、构建、vet、两套 Go 测试或契约测试。未核验尚未落盘的报告对、MANIFEST/SHA256SUMS、⑨ 终稿日志与 A12 正反例、Neon 交叉及 ⑧b/⑧c。A12 应明确验证：双语等形移除第 3/4 次复审的前轮 Medium+ 前提时，G1-b/G3 仍可绿，但对应反例必须红；并独立验证归零不删除历史登记。

FINAL REVIEW: FINDINGS
