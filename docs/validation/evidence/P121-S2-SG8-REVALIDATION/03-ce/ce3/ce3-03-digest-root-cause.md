# ce3-03 digest root cause（P121 S2-SG8-REVALIDATION · 主控机械复核补充件）

> 主控对 ③ FINDING #1（ce3 摘要与 P112 冻结值不恒等）的根因复核。性质 = 机械捕获 + 实读归因，无判断性改写；③ 的 ce3-01 原文保持不动。

## 实测序列（全部零探针、零网络、同一 guardprobe 二进制）

| 试验 | 目录实例 | 路径 | name/handle digest |
|---|---|---|---|
| P112 冻结件 | P112 原始实例（已于 P112 ⑧c 删除） | `tmp\P112-S2-SG8-VALIDATION\guardprobe-run\agent-runner-policy` | `sha256:3bc7b850…7fe5eb` |
| ③ 首跑 | 本片实例 A | `tmp\P121-S2-SG8-REVALIDATION\03-ce\ce3\guardprobe-run\agent-runner-policy` | `sha256:fa9d96f1…` |
| ③ 同实例复跑 | 实例 A（未重建） | 同上 | `sha256:fa9d96f1…`（稳定） |
| 主控同路径重建 | 本片实例 B（P112 同路径名重建） | `tmp\P112-S2-SG8-VALIDATION\guardprobe-run\agent-runner-policy` | `sha256:e16b1f11…` |
| 主控同实例复跑 | 实例 B（未重建） | 同上 | `sha256:e16b1f11…`（稳定） |

## 根因（实读 `internal/adapters/agent_runner_policy_write_guard_windows.go`）

- 摘要 = `evidence.Digest(domain, join(每槽观测行, "\n"))`（:654）；观测行 = `lower(slot.path) + "\n" + "id:" + 对象 FileID + "granted:" + "denied:" + "dacl:" + DACL 描述符 + "trustee:" + 主体 SID`（:848 起）。
- 观测行的 `id:` 字段 = `evidence.FileIDAt(slot.path)`（:807 / :836 两次调用，:848 入观测行）——**内核分配的文件标识，随目录实例创建而分配、随实例删除而失效**。
- 因此：P112 冻结摘要 `3bc7b850…` 绑定 P112 的**原目录实例**（该实例已删除）⇒ **逐字节复现结构性不可行**（任何重建实例都拿到新 FileID；同路径名、同操作员、同 DACL 亦然，主控「同路径重建」试验实测证实）。
- 摘要在**同一实例**上确定性（两次复跑逐字节恒等）⇒ 摘要算法对其全部输入（路径 / FileID / 权限读数 / DACL / 主体）确定。

## 反例③ 判定口径（如实登记，不虚报）

- **成立面**（实测）：同布局重建目录上，操作员令牌 name/handle 两形态均 `REFUSED`、均报「policy 目录与父目录各 5 项 mutation rights」、摘要按实例确定性——S1 同身份恒拒状态未变。
- **不可复现面**（如实登记）：与 P112 冻结摘要的**逐字节恒等**不可复现（原因如上）；该恒等判据在「原实例已删除」前提下结构性不可测。
- 处置：报告与 ⑤⑥⑦ 输入包将如实携带本根因；**「跨实例摘要口径修正」列为子片 5 重评候选议题**（本片不改契约与准则）= 摘要恒等判据应表述为「同一目录实例上的确定性 + 拒因（5 rights）恒同」，或改以「拒因诊断文本」为跨实例对照锚。

## 命令与残留

- 试验命令逐字见 `ce3-02-samelayout.raw` / `ce3-02b-sameinstance.raw` 的 `CAPTURE` 行（主控执行，cmd /c 字节落盘）。
- 临时重建目录 `tmp\P112-S2-SG8-VALIDATION\` 已在本件落盘后删除（`Test-Path` = False）；冻结证据包零触碰。
