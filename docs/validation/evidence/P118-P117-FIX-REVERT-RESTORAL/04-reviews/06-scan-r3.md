**FINDINGS**
- **H-1 / F-1 未闭合**：空字符串短路存在于 [revert-policy-acl.ps1 line42](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L42)。`Test-P116DaclPresent -Sddl ''` 当前返回 `false`，绕过 `RawSecurityDescriptor` 解析；空基线/当前 SDDL 若显式 DACL 相同，可能假绿。
- 非空异常 SDDL 确实抛错于 [revert-policy-acl.ps1 line45-L48](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L45)，外层 [catch](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L240) 最终 [exit 1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L253)。

实测三态：

- `O:BAG:SYD:` → `present=true`
- `O:BAG:SY` → `present=false`
- 正常 DACL → `present=true`
- 非空非法 SDDL → 解析 throw
- 空字符串 → 未抛错，返回 false；为剩余 High 缺口

**逐项闭合**
- F-1：**未闭合**，空 SDDL 未实现 fail-closed。
- F-2：**闭合**。[null/empty 注释](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L36) 已明确段级语义差异。
- F-3：**闭合**。helper 在 [line40](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L40) 定义，外层 try 于 [line54](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L54)，裁决调用于 [line172](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L172)，执行顺序正确。
- F-4：**闭合**。presence 差异会写入 [dacl-presence-changed 行](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L175)，`continue` 合理且避免冗余显式比较；[diffLines](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L227)、[failureLines](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L213) 均接入判定，[exit 1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L236) 生效。

**边界与回归**
- 非提升既有日志为 [exit 1](tmp/P118-P117-FIX-REVERT-RESTORAL/nonElevated-revert.txt#L1)。
- 两脚本 `Parser::ParseFile` 零错误。
- `go build ./...` 0、`go vet ./...` 0。
- tree/ci `TOTAL_FAIL=0`；ci `go test ./...`：15 包通过、0 FAIL。
- 本轮未暂存范围中，`git diff --numstat` 仅脚本：`89 9`。全工作区 porcelain 另含已知 P117 暂存集；G5(f) 未暂存态符合已知口径。
- 未改文件、未 commit/push、探针 0。

**结论：ACCEPT-WITH-FIXES**
