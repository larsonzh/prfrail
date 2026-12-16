## Section A
INDEPENDENT SCAN: FINDINGS

## Section B
Medium | [docs/CONTRACTS.md:239](docs/CONTRACTS.md#L239) | 任一非 `current` 选择以两条前置同时成立为生效边界：该平台 Step 6b 身份感知观测已接入且该（平台 × 前提）发布耐久等级为 `proven`；任一前置不满足即拒绝该选择。 | 在 C1 中显式纳入受管身份 ACL 供给及 A5 的 `REFUSED` 判定前置，或将 Step 6b 接入前置定义为已包含 A5；中英同步。
Medium | [docs/CONTRACTS_EN.md:233](docs/CONTRACTS_EN.md#L233) | Any non-`current` selection takes effect only when two prerequisites hold together: the platform's Step 6b identity-aware observation is wired and the (platform × premise) publication-durability tier is `proven`; if either fails, the selection is refused. | Add the managed-identity ACL-provisioning and A5 `REFUSED` prerequisite to C1 explicitly, or define the Step 6b wiring prerequisite as including A5; mirror the CN change.

## Section C
输入包为 P126 post-④ / pre-⑥ 快照，2026-12-16。

- 快照中的契约改动为 CN/EN 各 `+7/-5`，两侧 numstat 对称；SHA256 分别为 `ade96b69...ade9c44` 和 `4144b6c8...47b41e5e9`，与修订记录一致。`--scope=tree` 与 `--scope=ci` 均报告 `TOTAL_FAIL=0`；本地 `gofmt`、`go build`、`go vet`、`go test`、npm contracts 与 gate selftest 均为绿。
- A1–A5、B1–B2、C1 的修订点均出现在当前契约原文中；`:233` 四槽域、`:228` VM 等价口径、`:245`/`:247` C6 判定路径均未被新增句删除或改写。
- 中英新增句基本逐句对应：同域、四槽域、wiring、REFUSED、fail-closed、unproven、first-dispatch 和平台等价措辞未发现语义漂移。
- 发现的缺口来自 A2 与 C1 的交叉：A2 明确说接入生效边界由“生产选择面边界句 + 受管身份供给纪律句”共同界定；C1 却只列出 Step 6b 接入与发布耐久 proven 两个前置，未将 A5 的受管 ACL 供给与身份域 REFUSED 判定纳入选择面放行条件。修订后仍可能满足 C1 的字面两前置，却未证明受管身份供给纪律已生效。

## Section D
`UNCOVERED: 未覆盖生产实现的可执行接线，因此无法证实未来的选择面是否真的读取并执行 C1 三项前置。`
`UNCOVERED: 未覆盖真实 Windows 断电耐久实验、AT-23 和提升腿；本片仍属协议先行，不得据快照宣称机制 proven。`
`UNCOVERED: 未覆盖⑧产出的报告对、证据包、台账完成回填、DEV_PLAN、OB-162/①例外块及 ADR-052 最终落盘状态。`
删除 C1 对受管供给的约束不会触发当前 G1–G9；删除 A1/A3 时点句也不会被现有六形状或异常字门禁发现，双语和守恒口径主要依赖人工逐句核对。
真实门禁缺口的反证是：在保持 numstat、G3、G4 与现行 gate 自证通过的情况下，C1 仍可只列两项前置；单凭快照门禁无法判定其语义漏洞已修复。

## Section E
我无法验证生产选择面的实际调用点、受管 ACL 供给是否已落地，以及真实候选能否满足 Step 6b 与 B1 的前置证据。
若修订后 C1 明确包含 A5 供给/REFUSED 前置，或等价地把 Step 6b 接入前置定义为包含 A5，并同步双语、重新跑三作用域门禁且保持 numstat 对称与守恒句零改动，即可将本结论改为 PASS。
若修复后仍允许非 `current` 在 ACL 供给未完成或尚未由身份域判定 REFUSED 时生效，将推翻该 PASS。
INDEPENDENT SCAN: FINDINGS
