## Section A
INDEPENDENT SCAN: FINDINGS

## Section B
MEDIUM | docs/t027/REMAINING_SLICES.md:3204 | “状态 | 🔄 进行中（2026-12-15 起跑；停点 1 待裁定；步骤 0 完成；R = 0、D = 0 基线） |” | 已采纳裁定后同步台账为 a1+a4，并补停点裁定摘要；同步 EN 镜像。
MEDIUM | docs/t027/REMAINING_SLICES_EN.md:3191 | “Status | 🔄 in progress (started 2026-12-15; stop point 1 pending ruling; step 0 done; R = 0, D = 0 baseline) |” | 与中文台账共同改为已裁定状态，并逐字镜像裁定摘要。

## Section C
- 停点 1 已明确采纳 a1+a4、零生产实现、零契约/门表，并要求三项缺口及不宣称解锁；裁定、方案和报告草稿在此处一致。
- ① 的输出支持 host-auth 可用性通过；② 五键均无及 `ProofRail MATCHES=0` 支持 R-1；③–⑦均无 run 产品，结构性归因成立且未冒充 PASS。
- CE1 证实 restricted 0 rights/nil ACCEPT、任一 mutation right REFUSED；CE2 支持 30 PASS/2 elevation-only SKIP；CE3 支持同实例确定性与拒因恒同；CE4 未发现跨平台等价声称。
- 代码锚点支持：无 CLI Identity、冻结先于引擎、Windows durability unproven、Linux 非 current拒绝、契约规定身份接入后续协议先行；因此 P2 不成立，判定式 false成立。
- 门禁落盘自洽：gofmt空、go build/vet/test 绿、Linux vet/build绿、npm contracts 4/4绿；未发现未执行项被写作通过。

## Section D
删掉 `RecordRequest` 的 durability 守卫、Linux 非 current拒绝、Step 6b freeze 或 P123 Identity深拷贝/传递断言，会使相应结构归因和回归测试失效；删掉同实例 digest 或 mutation-right断言会使反例③或守恒证据红。
未覆盖不变量包括真实 `prfrail run`、elevated 双腿、run级 usage/argv、Linux原生运行、跨实例摘要等值及提交后 CI。
UNCOVERED：提升腿、③–⑦和跨主机运行面仍未由本片实跑覆盖。

## Section E
无法验证基线 `HEAD=origin/main=da971f2`、实际提交/CI结论、提升腿回传、R/D后续审查链和 P112/P121 历史等值；报告中的审查链占位仍需 ⑧a回填。
若后续实跑证明 Step 6b 已身份化且真实 dispatch 成功，或③–⑦按实跑口径全部通过，当前 FINDINGS 应改为真实重评；台账状态修正后，本处仅余证据缺口，仍不得改写 P2/P3为通过。

INDEPENDENT SCAN: FINDINGS