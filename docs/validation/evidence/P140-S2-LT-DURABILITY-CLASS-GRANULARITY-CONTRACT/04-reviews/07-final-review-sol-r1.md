FINAL REVIEW: FINDINGS

附件 C 表体、逐切点规则和 P139 冻结结论均未变，P141 候选也保留了停点 1 的追加句。最后我会把 ADR-066 的条件遗漏与不影响当前契约行为的英文登记问题分开列明。

P140 ⑦ 首轮：两处契约修订符合停点 1 裁定，未发现生产接线或门禁越界。**Medium+ 数量：1**（Critical 0 / High 0 / Medium 1）。阻断项在 ADR-066：登记遗漏了 identity/closure 拒绝的解除条件，契约正文无需改动。

| 编号 | 严重度 | 定位与证据（file:line + 逐字引用） | 是否必须修复？ | 建议 |
|---|---|---|---|---|
| M-1 | Medium | `docs/ADR_REGISTER.md:77`「identity/closure 独立门控恒拒」；`docs/ADR_REGISTER_EN.md:78`「identity/closure independently gated and always refused」。两侧都漏了契约 `:310` 的「直至各自证据覆盖」，把有条件的拒绝写成了无条件拒绝。 | 是 | 双语补齐解除条件。将同句的「前三个槽类」改为明确列名：`request-completion`、`launch-intent`、`terminal-intent`，避免按五名列表的顺序误读。 |
| L-1 | Low | `docs/ADR_REGISTER_EN.md:78`、台账英文 `:3635`、`docs/DEV_PLAN_EN.md:246` 均写「no table copy」。这不等同于裁定的「不改表体」：不复制仍允许原地改表。实际表体未改。 | 否，不单独阻断 | 同步登记时改为 `table body unchanged`；原有 `no new annex` 保留。 |
| L-2 | Low | 台账英文 `:3616` 和 `docs/DEV_PLAN_EN.md:246` 写「stopped at ⑩ pending authorization」，把计划中的停点写成已到达。 | 否，不单独阻断 | ⑩ 前用 `will stop at ⑩ pending authorization`。 |

**核查结果**
- **契约与守恒**：中文覆盖边界（`docs/CONTRACTS.md:245`）、英文覆盖边界（`docs/CONTRACTS_EN.md:239`）和附件 C 新句均与 ① 草案相符；英文 `An` 嵌回原段后沿用旧有小写 `an`。覆盖边界括注外文字、R1 解锁句、三要件、三态口径、B3b 分级及附件 C 表体和规则均未改，未新增附件。
- **语义与过渡**：「及其它记录类」是排除措辞，不授权第六名；两种语言均禁止以 L/T 槽证据解除 identity/closure 的发布拒绝，也不能据此给已满足前置的类新增拒绝。「经本修订扩展后」沿用旧措辞。现代码仍用三值枚举，L/T 各自与 identity/closure 共门，生产证据仍只有 R/C。R2 在接线前保留现状；独立发布门是 P141 的实现义务，不是当前行为。
- **冻结与越界**：全量 diff（`04-reviews/06-input-changes.diff`）仅列八个获准变更的跟踪文档。准则 v1.99、`s1-exit`、schemas、157 件 fixtures、`tools/gates/**`、`internal/**`、B7 两件钉住测试和 P136/P139 冻结件均零 diff。P139 原结论（`docs/validation/p139-s2-lt-durability-slot-evidence.md:19`）未改：H-1-A、三要件满足、生产 L/T 仍为 `unproven`、P135 提升腿继续阻断、identity/closure 未覆盖。无 S-G1/S-G8 解锁或 Windows 平台等级升级宣称。
- **登记与验证**：P141 候选（`docs/t027/REMAINING_SLICES.md:3650`）已逐字追加 spawn/identity 耦合义务，只登记、未启动。报告 §8 仍由 ⑧a 登记该耦合与两类独立门控义务。本轮未执行命令、未改文件。按主控落盘读数（`04-reviews/06-input-package.md:7`），四对 CN/EN numstat 分别对称为 `+2/-2`、`+1/-0`、`+1/-0`、`+28/-0`；G1-a、G2、G3-a、G4a、G4b、G6 的 tree 单判据均 `TOTAL_FAIL=0`，G4b 为 `newCjk=509 unknown=[]`。G4a 排除证据树，不据此认定证据包编码已验收。

FINAL REVIEW: FINDINGS
