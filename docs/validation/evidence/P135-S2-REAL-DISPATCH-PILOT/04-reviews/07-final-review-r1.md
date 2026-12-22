# P135 ⑦ 终审 r1 原文（Sol Max，逐字归档）

**P135 ⑦ 终审 r1**
只读审查 A1 差异、新增测试、停点裁定、③至⑥及盲审证据，并核对 ADR-062、P1.9 和双语台账。A1 未发现 C1 绕过或静默降级；既有调用的字节守恒、盲审整改和证据计数仍有未闭合项。

| 严重度 | 发现 | 处置 |
|---|---|---|
| High | **③ 放行依据不完整。** [Medium 裁定](docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/02-stop1/02-medium-ruling.md#L5)要求 SID 组合与 〇.5 记录一致；[③ r2](docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/03-preimpl/03-precheck-r2.md#L12)明确说历史记录没有枚举 SID。用户转录证明当前账户在授予列表，不能证明两次组合一致。 | 补原始对照，或由用户明确裁定现有转录足以放行。在此之前，不把该比对记为通过。 |
| High | **D=0 不能确认。** [③ r1](docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/03-preimpl/03-precheck-r1.md#L39)记载的单 main 包构建未带 `-o`，按原样会在仓库根生成可执行文件；“产物已清理”不能证明符合 [§5.1](docs/DELIVERY_DIRECTIVE.md#L569)。 | 核对原命令、输出路径和自愈取证。若命令记录无误，须计 D；自愈证据不成立则按 §5.1 停报裁决。 |
| Medium | **无旗标调用并非逐字节守恒。** 例如 `prfrail run --json unexpected` 仍返回用法错误，但[旧错误分支](internal/console/cli.go#L356)会把[新版用法文本](internal/console/cli.go#L526)写入 [JSON `usage` 字段](internal/console/cli.go#L990)。这不只是显式帮助页变化。[缺省测试](internal/console/cli_agent_identity_test.go#L140)只断言 noop 成功，抓不到该差异。 | 保留既有错误输出，或取得明确的输出例外裁定，并加字节级回归断言。 |
| Medium | **盲审的边界整改未闭合。** 台账的[中文授权字段](docs/t027/REMAINING_SLICES.md#L3465)仍写“不改准则 v1.99”，[英文对应字段](docs/t027/REMAINING_SLICES_EN.md#L3452)已注明 §12.4 例外。双语风险行及 [中文 ADR-062](docs/ADR_REGISTER.md#L73)、[英文 ADR-062](docs/ADR_REGISTER_EN.md#L74)也仍有无条件的“准则零改动”表述。 | 全部统一为“规则语义和版本零改动，仅 §12.4 记录态追加”。 |
| Medium | **R=0 只能作为起跑基线。** [台账状态](docs/t027/REMAINING_SLICES.md#L3462)仍显示 R=0，但 ③ 已发生一次阻断后的补证复验。 | 按 [§9.2](docs/DELIVERY_DIRECTIVE.md#L1007)逐次记账，分别核算盲审后返工与主控兜底，不把两者重复计数；核对本片 R≥2 停报线。 |
| Medium | **台账缺少逐字硬边界句。** [台账](docs/t027/REMAINING_SLICES.md#L3471)只有“试点通过 ≠ S-G8 解锁”， narrower than the [停点裁定](docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/02-stop1/02-stop1-ruling.md#L20)要求的范围。 | 台账和 ⑧a 报告写入原句：「试点通过不代表 S2 其余门禁（S-G8 等）通过」，英文对应镜像。 |
| Medium | **证据编码未过仓规。** [Medium 裁定](docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/02-stop1/02-medium-ruling.md)无 BOM 且为 CRLF；九份派单 JSON 回执为 CRLF。 | 只归一编码和行尾，不改裁定文字或 JSON 值；重验后再封存摘要。 |
| Low | [运行时注释](internal/console/runtime_agent.go#L69)仍称 CLI 不设置身份；解析器对账户前后空白及额外冒号沿用 C1 形状校验，未发现准入绕过。 | 登记残余，保留零改动边界；注释与短名语法另行获准处理。 |

**已核实**
- A1 只选择 `dedicated:<account>` 或无账户的 `restricted`；缺省保持零值 `current`。无消费者和 supervised 路径拒绝显式选择；有效选择走[既有 C1 调用点](internal/console/runtime_agent.go#L220)。若删除 `Identity: inputs.agentIdentity`，则[接线测试](internal/console/cli_agent_identity_test.go#L243)收不到 C1 拒绝哨兵，必然失败。本轮未实际改代码做变异。
- 基线 `9af1840`：生产差异仅 [CLI](internal/console/cli.go) `+79/-3`，另有新增测试。门禁、guard、adapters、调用点、契约、门表、冻结件和文档等 1,743 个受保护文件逐字节一致；夹具 157；sessbridge 工作树干净。
- [准则 §12.4](docs/DELIVERY_DIRECTIVE.md#L1342)双语各只新增五行；v1.99 和判据正文未变，P131–P134 的盲审结论与历史报告相符。DEV_PLAN 的[中文](docs/DEV_PLAN.md#L238)和[英文](docs/DEV_PLAN_EN.md#L239)均已纠正停点时态。ADR-062 记载了 ADR-053 前提变化和 ADR-052 冲突消解。
- `gofmt -l internal cmd` 无输出，`go build ./...`、`go vet ./...` 均通过；指定身份测试 `ok`（1.672s），默认 Windows 发布耐久 `unproven` 的独立测试也通过。

未发现 S-G1/S-G8 解锁声明。本轮证据不证明提升派发、ACL 回滚、正式试点达标或真实付费；本地可审计结算不等于持久化账本或真实付费。未改动工作树，未执行提升腿。

FINAL REVIEW: FINDINGS
