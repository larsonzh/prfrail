# P135 提升腿槽位载荷对账与转录件瑕疵登记（P142 停点 1 裁定 ⑤ 落盘）

- 切片：P142 `S2-SG8-REVALIDATION-3`（② 登记实施者落盘）
- 日期：2026-12-26
- 依据：`docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/02-stop1/02-stop1-ruling.md` 第 ⑤ 项（转录件瑕疵认可发现与处置 = 落槽位对账件 + 报告 §残余如实登记三处瑕疵；后经 ⑦ 交叉复核补记第四处顺序瑕疵）
- 数据基准：`tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集（只读引用；复制入库件位于本目录 `03-p135-elevated/`）

## 1. 槽位实测表（磁盘字节为准）

槽容器实测头 16 B：offset 0..8 = magic 字段 `PRSLOT1\0`（8 B，ASCII `PRSLOT1` 后跟 NUL 终止），offset 8..16 = uint64 小端 payloadLen，offset 16.. = payload（规范 JSONL 记录；槽内末尾 LF 属 payload 最后一字节）。与 `internal/adapters/agent_runner_replay_store_c6_windows.go` 槽容器注释（offset 0..8 / 8..16 / 16..）一致。实测 payloadLen 与「字节数 − 16」逐槽相等。

| 槽位（`run-root/agent-runner-replay/...`） | 证据包路径 | 磁盘字节 | payloadLen | 类别 | SHA256（大写） |
|---|---|---:|---:|---|---|
| `requests/request.request-p135-real.jsonl` | `run-root/request.slot` | 1141 | 1125 | 有载荷（R） | `B2CD5DCC5535E1761B5CC2C770653A3173A6A0956C603952CB8FF5403B2FAFE1` |
| `launches/intent.request-p135-real.jsonl` | `run-root/launch-intent.slot` | 831 | 815 | 有载荷（launch-intent） | `1ED8F22FD898CC720E63C43D32F238FE7A49CBEC80405C2889FA2CD8D66DA6DE` |
| `completions/completion.request-p135-real.jsonl` | `run-root/completion.slot` | 16 | 0 | 空槽（C） | `A9B0B63E8010F12860BC0C1D7440692ED301A678B0B0323CDABEA8EB38615CC1` |
| `terminals/terminal-intent.request-p135-real.jsonl` | `run-root/terminal-intent.slot` | 16 | 0 | 空槽（terminal-intent） | `A9B0B63E8010F12860BC0C1D7440692ED301A678B0B0323CDABEA8EB38615CC1` |

- completion 与 terminal-intent 同为 16 B 空槽，SHA256 同为 `A9B0B63E8010F12860BC0C1D7440692ED301A678B0B0323CDABEA8EB38615CC1`。
- 槽位目录实况：`launches/` 仅有 `intent.request-p135-real.jsonl`，无 `identity.*`；`terminals/` 仅有 `terminal-intent.request-p135-real.jsonl`，无 `terminal-closure.*`；`completions/` 仅有 `completion.request-p135-real.jsonl`；`requests/` 仅有 `request.request-p135-real.jsonl`。

## 2. 终态工件读数（磁盘为准）

- `run-root/runs/` 四件：`events.jsonl`（45 B，含 `session-created` 与 `output` 两条记录）、`stub.pid`（5 B = `3060\n`，pid = 3060）、`stub-child.pid`（0 B 空）、`usage.json`（39 B = `{"calls":2,"tokens":123,"durationMs":5}`）。
- `run-root/runs/logs/`：`stdout.log` 与 `stderr.log` 均 23 B（内容均为 `proofrail-run-complete\n`）。
- `run-root/state-events.jsonl`：6153 B，11 条事件；末条 `agent-runner-event-11`（sequence 11）由 `RUNNING` 转 `FAILED`（reason code = `step-failed`）。
- `run-root/cost-ledger.json`：1781 B，与 `inputs/cost.json` 逐字节相同（同 SHA256 `3AABF62282D04F3B1BC025B064728595FF0519CBEBF78F8054FB65C558E9171F`）；summary = reservedAmountMicros 1000、settledAmountMicros 0、unknownReservedAmountMicros 1000、reservedCalls 2、settledCalls 0、reservedTokens 1000、settledTokens 0。
- `run-root/policy-anchor.json`：`identityWiring = "dedicated"`；`identityWriteProof = "sha256:2070d618cb8b73abc340eecefdb7d37bcb97b04c7cc90d07cf577abe187eb6ce"`（非空）；`managedWriteProofShape = "creation"`。
- `run-root/managed-process.identity.json`：44 B = `{"pid":3060,"startToken":"01dd95348223a6fc"}`。

## 3. 转录件四处瑕疵如实登记（引用以磁盘槽位表与终局 JSON 为准）

| 编号 | 转录件位置 | 瑕疵 | 处置 |
|---|---|---|---|
| (i) | 03 转录 §0 结论摘要「判据」行与 §11 终态核验「判定」行 | 声称「R+C+terminal-intent 落盘」与「R+C+terminal-intent 全落盘」，与磁盘不符：磁盘上仅 R 槽与 launch-intent 槽有 payload（1125 / 815），C 槽与 terminal-intent 槽均为 16 B 空槽（payloadLen = 0）。 | 不采信过度声称；以本对账件 §1 磁盘槽位表为准，据实为「R 与 launch-intent 落盘」。 |
| (ii) | 03 转录 §1 首轮失败 C2 | 首轮 C2 逐字终端输出缺失；转录件自述 `[占位] 该轮终端输出未在本会话转录中找到逐字回传，**待操作员从终端历史补录**`，仅保留摘要级事实。 | 如实登记为缺失，不补造逐字输出。 |
| (iii) | 03 转录 §12 未覆盖项与说明 | 说明「本归档不涉及仓库文件改动」。 | 如实登记归档当时口径；本片按停点 1 裁定将关键证据只读复制进本证据包，`tmp/P135-S2-REAL-DISPATCH-PILOT/` 原件零改动（见 §4）。 |
| (iv) | 03 转录 §0 与 §9 判定叙述 | 两处写作「spawn 成功 → launch receipt 落盘 → identity 发布无证据被拒 → 回收（stopped）」，与 `docs/CONTRACTS.md:257` 的前置不变式（spawn 前必须先发布 launch-intent）及真实执行序相反：真实顺序 = `RUNNING`（state-events sequence 8，`12:27:44.364Z`）→ `PrepareStepIntent` → R 槽发布（`agent_runner_replay_dispatcher.go:186`）→ 窄重确认（`:292`）→ `RecordLaunchReceipt` 发布 launch-intent（`:299`）→ spawn（`:306`）→ launch-identity 无证据拒绝 → 回收（stopped）→ `FAILED`（sequence 9，`12:27:44.880Z`）。 | 保留转录件原字节不变；执行序以 `docs/CONTRACTS.md:257` 与派发器代码为准并登记为第四处瑕疵；③ 报告与报告对 §残余同步校准。 |

- 终局 JSON 派生件：本目录 `final-error.json`（`derivedFrom = 03-real-dispatch-transcript-rerun-20261226.txt §9`；`error` 字符串逐字不改）。

## 4. 复制核对表与 tmp 工作集零改动复核

- 复制方式：按字节读取源文件并原样写出（不改 BOM、不改行尾、不改任何字节）。
- 复核方法：复制前逐件计算源文件 SHA256 与字节数，与步骤 0 锚点快照 `tmp/P142-S2-SG8-REVALIDATION-3/p135-sha256.txt` 比对；复制后逐件对目标件重算 SHA256 与源件比对；复制完成后再对步骤 0 锚点快照全部原件重算 SHA256 与字节数。
- 复核结果：复制前 34/34 原件匹配步骤 0 锚点；32 件复制件目标 SHA256 与源件逐件相等；复制后 34/34 原件仍匹配步骤 0 锚点（0 不符）。
- 结论：`tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集零改动（只读复用）。

- 更名与 CRLF 保真说明：`probe/main.go` 源件 5023 B 含 144 处 CRLF；目标名取 `probe-main.raw.txt`：命中 `.gitattributes` 既有 `docs/validation/evidence/**/*.raw.txt -text` 规则（避免 `eol=lf` 归一、字节往返一致），且避免 `.go` 后缀被 Go 工具链纳入；SHA256 与源件相等（`2E08FB5F0F9BA75269743A66E707D983775A868D9AAB9A3D7C19045AEAF732F6`）。
- 34→32 去重说明：步骤 0 快照 34 件原件中，`inputs/authorization.json` 与 `inputs/cost.json` 分别与 `run-root/authorization-ledger.jsonl`、`run-root/cost-ledger.json` 逐字节相同（同 SHA256），故不重复复制入包（包内 `inputs/` 无此二件）。
- 机器态残留披露：`acl-state-rerun6` 未执行 revert（目录内仅 `baseline.json` 与 `apply-result.json` 两件），致 `acl-state-rerun7` 基线捕获时 `run-root` 已含 `pfrail-agent` 显式 deny ACE（`acl-baseline.json` 的 run-root `dacl` 首个 ACE 即该 deny ACE `(D;;DCLCDTCRSDWDWO;;;S-1-5-21-1534623497-3210060989-2537542992-1026)`，原文以 `D:` 前缀起）、`acl-apply-result.json` actions 记 run-root `unchanged`，其 `restoral: zero-difference` 仅相对 `rerun7` 基线成立；本片不补跑 revert（tmp 工作集零改动），登记为 P135 工作集后续清理的连带处置项；不推翻 Step 6b 通过、不改判定式结论。

| 源（`tmp/P135-S2-REAL-DISPATCH-PILOT/`） | 目标（`03-p135-elevated/`） | 字节 | 原件 SHA256（大写） | 复制后核对 |
|---|---|---:|---|---|
| `03-real-dispatch-transcript-rerun-20261226.txt` | `03-transcript-20261226.txt` | 30752 | `4CCF8B691961961D5D568A8BB0E4E12F2CDA262F3E4EB7C4EDA134FBF7C37CE1` | 相等 |
| `02-real-dispatch-transcript-rerun-20261224.txt` | `02-transcript-20261224.txt` | 9435 | `1069F5398E07E5161DD25C83E6E51D2032157EB6C46B08A85E362DABA13D7695` | 相等 |
| `probe/main.go` | `probe-main.raw.txt` | 5023 | `2E08FB5F0F9BA75269743A66E707D983775A868D9AAB9A3D7C19045AEAF732F6` | 相等 |
| `acl-state-rerun7/apply-result.json` | `acl-apply-result.json` | 2566 | `D2E3A7FB8C5340D6582D45D1512B2BCFF4CD270CB160C712259D4EA9DAC77C12` | 相等 |
| `acl-state-rerun7/revert-result.json` | `acl-revert-result.json` | 1845 | `7F54C4E80EF83472F0D7E52C586DED5FF39420867755C1D4542871281A14F697` | 相等 |
| `acl-state-rerun7/revert-diff.txt` | `acl-revert-diff.txt` | 26 | `F3777C06E6C0E1B381AB796D46B8A1E5D8BC5014E98659F73CB14E3D8567C706` | 相等 |
| `acl-state-rerun7/baseline.json` | `acl-baseline.json` | 2388 | `9A4546451D9BA4E8F689015C1BADD8018FBFF8EC5DAC027A015281E0007CC574` | 相等 |
| `inputs/chain.json` | `inputs/chain.json` | 1093 | `E0984BB8D6DFD438B3FF84FEA8115AED5EDAC2F82E338ACD02E7C9458E680C42` | 相等 |
| `inputs/enforcement.json` | `inputs/enforcement.json` | 1314 | `43B9B423305749A10A744F9AAD9572CB1E631A2AA1012E283E9BD8FC02DE5F29` | 相等 |
| `inputs/availability.json` | `inputs/availability.json` | 572 | `BBDFA6A0D83ECB0C4D559C2516080E86DDD6F147A20AD7504E5370F09331CA47` | 相等 |
| `inputs/capability.json` | `inputs/capability.json` | 2994 | `1935AA84A4EC9B37CD66C8C22A4A11EA8139A4C519DB58D05221B824DA35883D` | 相等 |
| `inputs/request.json` | `inputs/request.json` | 1298 | `32F6FACBF46A032E163E90F50260C8D88A148B054D0DC05B2AFC1194518BEDCE` | 相等 |
| `inputs/probe-permit6.marker` | `inputs/probe-permit6.marker` | 153 | `A91B7550973AA64C033BBDA990686A22E839FFFD94D0C7F0E93F7C3BFB6896E0` | 相等 |
| `real-tree/run-root/events/state-events.jsonl` | `run-root/state-events.jsonl` | 6153 | `0913F7DDB56147BBB5DF0043F3D6F7C4DD5507811BBD0E3186C02269D042B97F` | 相等 |
| `real-tree/run-root/agent-runner-policy/task-dispatch.code-dispatch.1.anchor.json` | `run-root/policy-anchor.json` | 533 | `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333` | 相等 |
| `real-tree/run-root/agent-runner-policy/task-dispatch.code-dispatch.1.policy.json` | `run-root/policy-body.json` | 387 | `0E82DFF2EF47500DD43F40D5D47CD20DB5B860D480840336DBD82429BBEE4F03` | 相等 |
| `real-tree/run-root/managed-process.identity.json` | `run-root/managed-process.identity.json` | 44 | `D4E8705B52A62F485BE3D2454549C5BFAE9E946F0DA5ECA3B655455B4A3E02F2` | 相等 |
| `real-tree/run-root/agent-runner-replay/ownership.json` | `run-root/ownership.json` | 316 | `4CEA65E498419B7941BE86E8808CF93988633BC55E34B6DB7045952098679409` | 相等 |
| `real-tree/run-root/agent-runner-replay/prebuild-set.jsonl` | `run-root/prebuild-set.jsonl` | 264 | `3C55FDBC1A59281B2E3847A56C04B7992B3774E858B87FE9755D144CDEB98497` | 相等 |
| `real-tree/run-root/agent-runner-replay/requests/request.request-p135-real.jsonl` | `run-root/request.slot` | 1141 | `B2CD5DCC5535E1761B5CC2C770653A3173A6A0956C603952CB8FF5403B2FAFE1` | 相等 |
| `real-tree/run-root/agent-runner-replay/launches/intent.request-p135-real.jsonl` | `run-root/launch-intent.slot` | 831 | `1ED8F22FD898CC720E63C43D32F238FE7A49CBEC80405C2889FA2CD8D66DA6DE` | 相等 |
| `real-tree/run-root/agent-runner-replay/completions/completion.request-p135-real.jsonl` | `run-root/completion.slot` | 16 | `A9B0B63E8010F12860BC0C1D7440692ED301A678B0B0323CDABEA8EB38615CC1` | 相等 |
| `real-tree/run-root/agent-runner-replay/terminals/terminal-intent.request-p135-real.jsonl` | `run-root/terminal-intent.slot` | 16 | `A9B0B63E8010F12860BC0C1D7440692ED301A678B0B0323CDABEA8EB38615CC1` | 相等 |
| `real-tree/run-root/agent-runner-replay/runs/request-p135-real/usage.json` | `run-root/runs/usage.json` | 39 | `4D51D872AAF586199A7D77DC5B623D83C2C58D36E94D62A2872984D1BF9AF953` | 相等 |
| `real-tree/run-root/agent-runner-replay/runs/request-p135-real/events.jsonl` | `run-root/runs/events.jsonl` | 45 | `4FAFB99CD4A2B5D910B7998711EF3F1FAA7357D4A5944FE288083F0A9DD5DEC1` | 相等 |
| `real-tree/run-root/agent-runner-replay/runs/request-p135-real/stub.pid` | `run-root/runs/stub.pid` | 5 | `B12CBA1EB93E77EBDB23D36D57E8B008F9527C1A3D8FFF88D2338A7CC4C62B9E` | 相等 |
| `real-tree/run-root/agent-runner-replay/runs/request-p135-real/stub-child.pid` | `run-root/runs/stub-child.pid` | 0 | `E3B0C44298FC1C149AFBF4C8996FB92427AE41E4649B934CA495991B7852B855` | 相等 |
| `real-tree/run-root/agent-runner-replay/runs/request-p135-real/logs/stdout.log` | `run-root/runs/logs/stdout.log` | 23 | `4FB6D740CB144AA9A1263080025622FC1A4AD50EDAABA6C2EC74F73846E417B2` | 相等 |
| `real-tree/run-root/agent-runner-replay/runs/request-p135-real/logs/stderr.log` | `run-root/runs/logs/stderr.log` | 23 | `4FB6D740CB144AA9A1263080025622FC1A4AD50EDAABA6C2EC74F73846E417B2` | 相等 |
| `real-tree/run-root/cost-ledger.json` | `run-root/cost-ledger.json` | 1781 | `3AABF62282D04F3B1BC025B064728595FF0519CBEBF78F8054FB65C558E9171F` | 相等 |
| `real-tree/run-root/authorization-ledger.jsonl` | `run-root/authorization-ledger.jsonl` | 923 | `E50CB9B93FE5A4E33A1A485439CE1D86EBAA77D2092EA41002930F6085C38292` | 相等 |
| `real-tree/run-root/leases/ws-f3088aa7eb83abe49bb0c420.lease.json` | `run-root/lease.json` | 414 | `99F676AD67901E28D31A358A9BA4074C52157FD476DE392D4BC95D2010F698EC` | 相等 |

（本表为本片永久对账依据；复制后核对 = 目标 SHA256 与源件相等。② 过程机读底稿 `tmp/P142-S2-SG8-REVALIDATION-3/stop1-copy-report.json` 将于 ⑧c 清除，其 probe 目标记为改名前的过渡名 `probe-main.go.txt`，以本表 `probe-main.raw.txt` 为准。）
