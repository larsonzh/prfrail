# P135 `S2-REAL-DISPATCH-PILOT` — 提升腿执行指引（用户执行，UNCOVERED）

- 状态：**待用户本人执行**；本目录不构成通过记录，执行完成前不得把试点记为通过、不得宣称 S-G1 / S-G8 解锁。
- 执行人：用户本人（提升会话）；主控不得代执行、不得代裁。
- 环境：Windows 本机、提升 PowerShell 会话、探针 0、不开网络代理、不开 Ubuntu VM。
- 说明：本文件给出命令骨架与转录回执口径；**所有 `<OPERATOR_...>` 占位路径与取值由操作员按本机实际准备，不得编造**；占位符未替换前不得执行。

## 1 构建（显式 `-o`，绝不落仓库根）

```powershell
New-Item -ItemType Directory -Force -Path tmp\P135-S2-REAL-DISPATCH-PILOT\bin | Out-Null
go build -tags c6slot -o tmp\P135-S2-REAL-DISPATCH-PILOT\bin\prfrail-c6slot.exe ./cmd/prfrail
```

- 纪律：必须带显式 `-o` 指向 `tmp\P135-S2-REAL-DISPATCH-PILOT\bin\`（不得省略 `-o`、不得输出到仓库根）；构建后核对产物路径与大小。
- 建议把构建命令、exit code 与产物大小写入转录回执。

## 2 第二份 secedit 导出片段（与真实 dispatch 同一提升会话）

```powershell
secedit /export /cfg "$env:TEMP\P135-secpol-export-second.cfg"
Select-String -Path "$env:TEMP\P135-secpol-export-second.cfg" -Pattern "SeBatchLogonRight"
Remove-Item -LiteralPath "$env:TEMP\P135-secpol-export-second.cfg" -Force
```

- 只归档 `SeBatchLogonRight` 一行（完整策略文件导出后即删，不落盘）。
- 两份读数（`03-preimpl/03-secedit-sebatchlogonright.txt` 与本次新片段）均须含 `pfrail-agent`。
- 建议归档路径（由操作员落盘）：`docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/09-elevated/03-secedit-sebatchlogonright-second.txt`；落盘后须补入 `MANIFEST.md` 与 `SHA256SUMS.txt`（由主控在 ⑨ 收口时并入）。

## 3 受管身份真实 dispatch 调用骨架（c6slot 构建）

`runUsage` 当前文本（fix1 已回退、逐字节守恒）不显示新旗标；下列旗标表由操作员显式给出，其中 `--agent-identity` 必须显式传入：

```powershell
tmp\P135-S2-REAL-DISPATCH-PILOT\bin\prfrail-c6slot.exe run `
  --chain <OPERATOR_CHAIN_CONFIG> `
  --run-id <OPERATOR_RUN_ID> `
  --run-dir tmp\P135-S2-REAL-DISPATCH-PILOT\real-tree\run-root `
  --json `
  --request-record <OPERATOR_REQUEST_RECORD> `
  --capability-record <OPERATOR_CAPABILITY_RECORD> `
  --enforcement-record <OPERATOR_ENFORCEMENT_RECORD> `
  --availability-record <OPERATOR_AVAILABILITY_RECORD> `
  --agent-cli <OPERATOR_PINNED_AGENT_CLI> `
  --agent-version <OPERATOR_PINNED_AGENT_VERSION> `
  --agent-run-args <OPERATOR_ARG_TOKEN> `
  --agent-env-allow <OPERATOR_ENV_NAME> `
  --probe-permit <OPERATOR_PROBE_PERMIT> `
  --authorization-ledger <OPERATOR_AUTHORIZATION_LEDGER> `
  --cost-ledger <OPERATOR_COST_LEDGER> `
  --agent-identity dedicated:pfrail-agent
```

- 必需旗标取自当前 `runUsage`：`--chain`、`--run-id`、`--run-dir`、`--json`、`--progress`（按需）、`--request-record` 或 `--request-records`、`--capability-record`、`--enforcement-record`、`--availability-record`、`--agent-cli`、`--agent-version`、`--agent-run-args`、`--agent-env-allow`、`--probe-permit`、`--authorization-ledger`、`--cost-ledger`；另加本片新增的 `--agent-identity dedicated:pfrail-agent`。
- `--agent-env-allow` 与 `--agent-run-args` 可重复；`--probe-permit` 走一次性 permit 标记。
- 期望正面锚：permit Claimed 线性化、R first-dispatch、launch 双回执、terminal-intent、completed 六事实互异；转录中逐条对照（见 §5）。

## 4 ACL 成对 apply / revert（P116 唯一写入路径）

- 复用既有 `tools/agent-probe/s2-acl/p116-acl-lib.ps1` 纪律与四槽 deny 矩阵；施加与回滚成对执行：
  - apply：`tools/agent-probe/s2-acl/apply-policy-acl.ps1`（按该脚本既有参数与 `<OPERATOR_...>` 目标路径）；
  - revert：`tools/agent-probe/s2-acl/revert-policy-acl.ps1`（同一目标路径，成对回滚）。
- 回滚后须取证：基线零差异（restoral zero-difference）与残留零四类（四类残留读数均为零）。
- 回退态 = S1 现拒绝态（默认构建恒 fail-closed 守恒）。

## 5 转录回执口径（缺一不可）

- 每步捕获：**完整命令 + stdout + stderr + exit code**（逐字，不得改写）。
- 必须包含的锚点读数：
  - 构建：`-o` 路径、产物大小、exit code；
  - 第二份 secedit 片段：`SeBatchLogonRight` 行（含 `pfrail-agent`）；
  - 真实 run：`--- PASS` 锚点（按该次运行实际输出逐字记录）、六事实互异读数、usage 严格解码与结算审计面读数；
  - ACL：apply / revert 成对记录、restoral zero-difference 读数、残留零四类读数。
- 归档：转录回执落回证据包（建议路径 `09-elevated/` 下，由操作员命名并告主控），随后补入 `MANIFEST.md` 与 `SHA256SUMS.txt`。
- 纪律：**用户返回之前不得标记 PASS**；任何一步失败按实际读数如实归档、不得冒充通过；主控仅登记、不代裁。
