**FINDINGS**

- **F-1（High）空/null DACL 未区分**。显式提取遇空字符串时统一返回 `D:`，没有保留 null-DACL 状态：[p116-acl-lib.ps1:219](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L219)、[p116-acl-lib.ps1:237](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L237)。本地 .NET 检查中 `D:NO_ACCESS_CONTROL` 的 Access 部分为空，随后同样会落到 `D:`。注入 null-DACL 后可能假绿。
  - 最小修法：独立判定并保存 null-vs-empty 状态；基线侧从 `baseline.objects[].sddl` 解析，当前侧读取实际 DACL；只放进裁决，不改 baseline schema 或 JSON 键。

- **F-2（Medium）槽内对象替换无身份证据**。裁决键仅为 `role|path`：[revert-policy-acl.ps1:132](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L132)，快照也只保存 role/path/kind/exists/sddl/dacl：[p116-acl-lib.ps1:465](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L465)。同类对象替换后若显式 DACL 与基线相同，只剩继承或所有者差异时，完整 SDDL 差异只进 `rawDiffLines`，不会影响 `ok`。
  - 最小修法：持久化对象身份（文件/目录 identity 或等价 birth identity）；若身份字段仍被禁止，则将此风险明确降为残余风险，不可宣称替换可检测。

- **F-3（Low）`rawDiffLines` 是差异标记，不是完整内容**。它只保存 `raw-sddl-differs`、`comparable-sddl-differs` 和 `snapshot|...`：[revert-policy-acl.ps1:163](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L163)，没有输出 baseline/current 实际 SDDL 或逐 ACE 对比。
  - 最小修法：为两种拼写保留紧凑旧/新字符串或结构化基线差异，继续沿用现有 `rawDiffLines` 键。

- **F-4（Low）失败行定位粒度不足**。显式差异只含 role 与继承 ACE 数，没有 slot path：[revert-policy-acl.ps1:159](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L159)。多个 artifact/anchor 槽时无法直接定位具体对象。
  - 最小修法：将 `$baseSlot.path` 加入差异行。

**逐项核实**

- 注入的显式 ACE 未恢复或被篡改会因严格 SDDL 字符串比较被捕获；保护位 `P` 已纳入：[p116-acl-lib.ps1:219](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L219)、[revert-policy-acl.ps1:157](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L157)。
- 存在性和对象缺失可判红：[revert-policy-acl.ps1:132](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L132)。
- `diffLines` 确认只含裁决差异；raw/comparable 与 `snapshot|` 只进 `rawDiffLines`：[revert-policy-acl.ps1:185](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L185)、[revert-policy-acl.ps1:195](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L195)。
- 步骤 5/6 断言仍兼容：只锚定 exit 0、`Ok=true`、空 `FailureLines`、空 `DiffLines`：[p116_acl_rehearsal_windows_test.go:345](internal/adapters/p116_acl_rehearsal_windows_test.go#L345)、[p116_acl_rehearsal_windows_test.go:389](internal/adapters/p116_acl_rehearsal_windows_test.go#L389)。

**边界与回归**

- 工作区 unstaged 唯一 diff：脚本，`61/9`；`apply/lib/internal/test/baseline schema` 均无 unstaged 修改。
- `Parser::ParseFile`：脚本与共享库均 0 错误。
- 非提升提升门：退出码 `1`；P116 Windows 测试明确 `SKIP`，未执行提升。
- `gofmt/build/vet/test ./...` 全绿；`go test -count=1 ./...` 为 `ok=15 FAIL=0`。
- `tree`/`ci` 均 `TOTAL_FAIL=0`；`index` 只有已知 `G5(f)`：`AM revert-policy-acl.ps1`。
- 未提升 probe；未 commit/push。

**结论：`ACCEPT-WITH-FIXES`**。需先闭合 F-1 和 F-2 的假绿风险，再进入提升承接。
