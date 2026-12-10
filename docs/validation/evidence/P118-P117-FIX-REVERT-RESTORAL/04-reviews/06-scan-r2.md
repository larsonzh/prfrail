# ⑥ 独立扫描 · 第 2 读（复审）回执

> 归档说明：本文件为回执正文重录。会话记录中该条被 GBK 管道损坏（乱码不可复原），主控按收到的回执原文重录，未改写结论与证据。

**结论**：`ACCEPT-WITH-FIXES`

**FINDINGS**

- **[High] F-1 未闭合**：当前仍用全 SDDL 的 `-match 'D:'` 判断存在性，见 [revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L157-L159)。三态实测：
  - null DACL：`DiscretionaryAcl=null`
  - `D:` 空 DACL：`DiscretionaryAcl` 非空且 ACE=0
  - 正常 DACL：`DiscretionaryAcl` 非空且 ACE>0
  owner/group 的 RID 文本本身不会产生 `D:` 误匹配，但全 SDDL 子串扫描仍不是段级判定；SACL、条件 ACE 或资源属性文本可能含 `D:`，从而造成假绿或假红。最小修法：用 `RawSecurityDescriptor` 的 `DiscretionaryAcl` 做存在性判定；解析失败立即 fail-closed，且不改 baseline。
- **[Low] F-2 仍有文档残余**：代码按 role/path 键匹配，未引入对象身份，见 [revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L133-L137)。方案已有祖先漂移风险 R6，但未明确登记「同路径替换且显式 DACL 相同无法检出」。最小修法：在方案/报告补一条残余风险句。

**逐条闭合**

- **F-1**：未闭合，保留 High。
- **F-2**：降级为 Low 残余风险；边界接受，需补充精确风险措辞。
- **F-3**：闭合为 Low。`rawDiffLines` 确实只存标记，见 [revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L174-L193)。
- **F-4**：闭合。行已包含 `path` 与继承 ACE 数，见 [revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L170)。现有测试仍只锚 exit 0、空两个数组，见 [p116_acl_rehearsal_windows_test.go](internal/adapters/p116_acl_rehearsal_windows_test.go#L396-L400)，不会破断言。

`continue` 位于 [revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L159)，存在性差异已经形成失败，跳过显式 DACL 比较合理，不会造成假绿；现有唯一新假绿风险来自 F-1 的子串匹配。

**边界核验**

- `git diff --numstat` 中本轮工作区差异仅该脚本：`72` 行新增、`9` 行删除。
- 完整 `git status` 另含既有 P117 已暂存变更；脚本状态为 `AM`。
- `index` 的 `G5(f)` 因脚本未暂存而红，属已知态；`tree`/`ci` 均 `TOTAL_FAIL=0`。
- PowerShell Parser：`PARSE_OK`，零错误。
- 非提升执行证据：exit 1、`revert-failed: P116 requires an elevated administrator token`。
- `go build ./...`、`go vet ./...`、`go test ./...` 均 exit 0；测试 `ok=15 FAIL=0`。
- 未改文件、未 commit/push、探针 0。
