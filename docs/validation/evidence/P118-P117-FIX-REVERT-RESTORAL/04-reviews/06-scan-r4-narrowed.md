# ⑥ 独立扫描 · 收窄追加读（+1）回执

> 归档说明：本文件为回执正文重录（会话记录中该条未在 transcript 中保留可用原文，主控按收到的回执原文重录，未改写结论与证据）。

**FINDINGS**

- **P118-F1（中）**：纯空格 SDDL 未被 [revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L45) 的 `IsNullOrEmpty` 拦住；实测 `"   "` 被解析为 null DACL，并返回 `False`，未 throw。应改为 `IsNullOrWhiteSpace`。

**逐条核实**

| 状态 | 实测 |
|---|---|
| `O:BAG:SYD:` | `present=True` |
| `O:BAG:SY` | `present=False` |
| `O:BADX` | throw；子进程外层 catch、`error` 字段捕获、exit 1 |
| 空串 `''` | throw；子进程外层 catch、`error` 字段捕获、exit 1 |
| 纯空格 | `present=False`，未 throw，需修复 |

外层路径成立：[revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L175-L176) 在 try 块内调用，catch 位于 [revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L243-L256)，会写入 `error` 后 exit 1。

空串误伤风险：扫描到的 P116/P117 真实基线均无空或 null `sddl`；各槽已存在且完整 SDDL 均非空。合法的空显式 DACL 使用 `dacl="D:"`，由快照逻辑在 [p116-acl-lib.ps1](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L465-L480) 独立处理，不是本函数误判来源。

**机械核验**

- Parser：0 错误。
- 非提升：exit 1，提升门文案命中。
- `go build ./...`：0；`go vet ./...`：0；`go test ./...`：0。
- tree / ci：`TOTAL_FAIL=0`。
- `git diff --numstat`：revert 脚本 `92/9`，两份台账各 `1/1`；未暂存 diff 中无 apply、lib、internal、schema。
- index G5(f)：脚本未暂存属已知态。
- 未运行探针、未 commit/push。

**结论：空串和非法 SDDL 已 fail-closed；纯空白缺口仍需修。**
**判定：ACCEPT-WITH-FIXES**
