# ce3-03 摘要口径根因（P124 S2-SG8-REVALIDATION-2）

> 反例③口径（停点 1 裁定 b）：按「同实例确定性 + 拒因恒同」执行，并显式标注跨实例摘要逐字节恒等结构性不可行（P121 `ce3-03` 根因，候选议题③ 沿用）。

## 1 本片实测（同一 guardprobe 二进制、Windows 本机、零探针）

| 试验 | 目录实例 | 原始捕获 | name/handle digest |
|---|---|---|---|
| 实例 A 首跑 | `...\03-ce\ce3\guardprobe-run\agent-runner-policy` | `ce3-00-guard-precheck.raw` | `sha256:4185ae84b6c2851a963741a8c15af22d75c5d16c6d4a2d01ac9a058665e55694` |
| 实例 A 同实例复跑 | 同一实例（未重建） | `ce3-00b-guard-precheck-rerun.raw` | `sha256:4185ae84b6c2851a963741a8c15af22d75c5d16c6d4a2d01ac9a058665e55694`（逐字节恒等） |
| 实例 B 异路径新建 | `...\03-ce\ce3\guardprobe-run-alt\agent-runner-policy` | `ce3-00c-guard-precheck-altpath.raw` | `sha256:57e835cc6b82e2e8a39856d8796f1bd6e1c6b80db5051d77e7462ea81a9749db`（不同） |
| 历史冻结（P112） | 原实例已删除 | `docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/00-guard-precheck.txt` | `sha256:3bc7b850699ea4ac4d933070e38e37e0b103aa6231b0b0b27103ec42d67fe5eb` |

- 三组实测均 **REFUSED**：name 与 handle 两形态均报「the managed identity can obtain **5 mutation right(s)** on the policy directory」与「5 mutation right(s) on the parent directory」（拒因恒同）。
- 同实例确定性：实例 A 两次复跑摘要逐字节恒等。
- 跨实例差异：实例 B 摘要与实例 A 不同；P112 原实例已删除，逐字节复现 P112 冻结值结构性不可行。

## 2 根因（实读 `internal/adapters/agent_runner_policy_write_guard_windows.go`）

- 摘要 = `evidence.Digest(managedAgentPolicyWriteProofDomain, strings.Join(observed, "\n"))`（`:654`）。
- 观测行由 `evidence.FileIDAt(slot.path)` 取对象 FileID（`:807` / `:836`），并写入 `line := strings.ToLower(slot.path) + "\n" + "id:" + identity + "\n" + ...`（`:848-:849`）。
- 内核分配的 FileID 随目录实例创建而分配、随实例删除而失效 ⇒ 任何重建实例（含同路径重建，P121 已证）都得到新 FileID ⇒ **跨实例摘要逐字节恒等结构性不可行**；同一实例上的摘要是确定性的；拒因（5 rights）跨实例恒同。
- 结论口径：反例③**成立** = S1 同身份两形态仍 REFUSED、同实例确定性与拒因恒同；**显式标注** = 与 P112 冻结摘要的逐字节等值不作本片判据（候选议题③ 沿用，本片不改契约与准则）。
