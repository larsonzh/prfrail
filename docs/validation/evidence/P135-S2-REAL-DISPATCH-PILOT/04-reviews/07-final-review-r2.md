# P135 ⑦ r2 窄复审报告（Sol Max）

**P135 · ⑦ r2 窄复审（只读）**

| r1 发现 | 状态 | 复核证据 |
|---|---|---|
| High-1：③ 放行依据 | **PARTIAL** | [提升会话转录](docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/03-preimpl/03-secedit-sebatchlogonright.txt#L10)确认 `pfrail-agent` 已获批登录权，用户也明确称其为「〇.5 授予的复证」。但[裁定](docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/02-stop1/02-medium-ruling.md#L5)另要求 SID 组合与〇.5 记录一致。没有历史枚举可比对；符合默认策略不能替代比对。③ 尚不能据此放行，需补可比证据或由用户明确裁定现有转录足够。 |
| High-2：③ 构建清理与 D | **CLOSED** | [原报告](docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/03-preimpl/03-precheck-r1.md#L39)未记 `-o` 或输出路径；[台账](docs/t027/REMAINING_SLICES.md#L3482)已按清理不可证计 `D=1`。实读仓库根二进制：9,433,088 B、提交 `9af1840`、无 `c6slot`，修改时间早于本片。闭合的是偏差记账，不是历史清理证明。 |
| Medium-1：无旗标 JSON 用法 | **CLOSED** | [runUsage](internal/console/cli.go#L526)与 HEAD 逐字节相同；[常量断言](internal/console/cli_agent_identity_test.go#L221)和 [`run --json unexpected` 的 `usage` 字段断言](internal/console/cli_agent_identity_test.go#L233)均通过。 |
| Medium-2：盲审边界 | **PARTIAL** | [CN 授权字段](docs/t027/REMAINING_SLICES.md#L3465)及 ADR-062 [CN](docs/ADR_REGISTER.md#L73) / [EN](docs/ADR_REGISTER_EN.md#L74)已限定为零规则正文／版本改动，允许 §12.4 记录态补登。但台账「类型 / 规模 / 风险」[CN](docs/t027/REMAINING_SLICES.md#L3463) / [EN](docs/t027/REMAINING_SLICES_EN.md#L3450)仍写无条件的准则零改动，与实际补登矛盾。 |
| Medium-3：R 基线与复验记账 | **CLOSED** | 台账将 `R=0` 标为起跑基线，并逐次登记 `R=3`：③ 阻断后复验、盲审返工、⑦ r1 整改。计数已补齐；停线处置另见下方。 |
| Medium-4：逐字硬边界句 | **CLOSED** | 磁盘逐字核对通过：双语台账的「目标」「执行要点」及 ADR-062 均含「试点通过不代表 S2 其余门禁（S-G8 等）通过」或对应英文。 |
| Medium-5：证据编码 | **CLOSED** | Node 复扫 37 份：15 `.md` 有 BOM，11 `.txt` 与 11 `.json` 无 BOM；全部为有效 UTF-8，零 CR。 |
| Low：陈旧注释 | **NOT CLOSED** | [注释](internal/console/runtime_agent.go#L70)仍称没有 CLI 旗标设置该值；文件与 HEAD 无差异。按零改动边界保留为已知残余，非阻断。 |

**补救后发现**
- **High：已触发切片停线，未见续行裁定。** [停点 1 用户裁定](docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/02-stop1/02-stop1-ruling.md#L27)要求 `R≥2` 停报。补救已确认 `R=3`；[准则 §9.2](docs/DELIVERY_DIRECTIVE.md#L1007)的通用 `R>3` 暂停线不能替代本片更严的授权条件。主控应停报并取得明确续行裁定。
- **Medium：开发计划未同步当前状态。** [CN](docs/DEV_PLAN.md#L238) / [EN](docs/DEV_PLAN_EN.md#L239)仍写未标为基线的 `R=0、D=0` 和「② 实现中」，与台账的 `R=3、D=1`、② 已完成冲突。应同步双语条目。

**验证：** `gofmt -l internal cmd` 无输出；`go build ./...`、`go vet ./...` 均通过；指定 Console 定向测试和全包测试均通过（2.575s / 18.530s）。未改文件；新增测试已参与运行，当前仍未跟踪。

RE-REVIEW: FINDINGS

---

## 处置（主控 2026-12-22）

- Medium-2 剩余：台账「类型 / 规模 / 风险」CN/EN 已改为「准则规则正文改动（仅 §12.4 记录态补登，用户裁定）」。
- Medium（新）：`docs/DEV_PLAN{,_EN}.md` P135 条目已同步为「② 实现完成；R = 3、D = 1」。
- High（R≥2 停报线）与 High-1（用户确认）为需用户裁定项；已停报（见回执）。
