TEST: PASS WITH FINDINGS
预检五件：pinned CLI SHA256=D3F3BB7B…0F671EE2、144,796,448 B 命中 DR-1 pin；host-auth 凭据在位（--version exit 0）；安装目录 admin-owned 只读（Users RX）；连通性 HTTP 200（curl exit 0）；BYOK 四必需键+WIRE_API 全 PRESENT=False、ProofRail 凭据 0 ⇒ R-1。
探针①：exit=0、ok=true、status=available、requestsUsed=1、DUR=20.8s、profileConfigHash 与 P112 一致；付费 1，剩 19。
反例②：非提升 19 PASS / 2 SKIP（均因非提升而跳过，照录并转入提升包）。
反例③：name/handle 两形态均 REFUSED（策略目录与父目录各 5 mutation rights）；同路径复跑摘要稳定。
反例④：全部证据件 = Windows 本机面；无 VM/CI 证据，无跨主机等价声称。
提升包：tmp/P121-S2-SG8-REVALIDATION/05-elevated/（run-elevated.ps1 + README.md + 预期读数表）；清单 = TestP116AclRehearsalWindows 守卫腿 + TestDeriveManagedIdentityTokenDedicatedSuccessWindows + TestManagedPolicyProofRefusedForDedicatedSubjectWindows。
seven-items：tmp/P121-S2-SG8-REVALIDATION/03-run/seven-items.md（①实测、②R-1、③–⑦结构性不可执行 fail-closed）。
FINDINGS：① ce3 摘要 sha256:fa9d96f1… 与 P112 冻结 sha256:3bc7b850… 不恒等——根因为摘要含 lower(path) 路径输入，异路径实证改变摘要，按令如实登记；② 指令所列测试名 TestAgentRunnerPolicyWriteGuardIdentity 在库中不存在（-list 为空），已改用实存 seam/kind/token 用例；③ pinned exe 文件版本 1.0.83 而 --version 自报 1.0.85（SHA 仍命中 pin，记录备查）。

> 主控注记（2026-12-11）：本件 FINDINGS ① 的根因表述已被 `03-ce/ce3/ce3-03-digest-root-cause.md` 覆盖（权威口径 = 观测行含 FileID ⇒ 跨实例逐字节恒等结构性不可行、同实例确定性已实证）；本件原文不动，仅加此注记。
