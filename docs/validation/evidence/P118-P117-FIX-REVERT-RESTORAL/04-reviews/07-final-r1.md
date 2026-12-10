FINDINGS
- NONE（本读未发现新的 Critical/High/Medium/Low 缺陷；仅确认一条已登记残余假绿路径，见第 2 条与第 7 条）

1. 判定口径与五态、throw 到 exit 1
- 已实现“存在性 → DACL 存在性 → 显式 DACL 全等”的裁决链：
  - 存在性差异进入裁决：见 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L159) 与 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L164)。
  - DACL 存在性判定函数：见 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L40)；空白拒绝为 IsNullOrWhiteSpace：见 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L45)；RawSecurityDescriptor 解析：见 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L49)；DiscretionaryAcl 非空即 present：见 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L53)；调用点见 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L175) 与 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L176)。
  - 显式 DACL 比较（非完整 SDDL）：见 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L189) 与 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L190)。
- 保护位 P 与 D: 空拼写已被显式 DACL 渲染链覆盖：
  - 显式 DACL 生成函数：见 [tools/agent-probe/s2-acl/p116-acl-lib.ps1](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L219)。
  - 保护位保留：见 [tools/agent-probe/s2-acl/p116-acl-lib.ps1](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L234)。
  - 空显式 DACL 强制 D:：见 [tools/agent-probe/s2-acl/p116-acl-lib.ps1](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L241)。
- throw 可达 exit 1：
  - 外层 catch 写失败并 exit 1：见 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L255) 与 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L256)。
  - 非失败路径 failureLines 非空也 exit 1：见 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L239) 与 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L240)。
- 五态运行态复核（按当前实现逻辑复刻函数体）：
  - O:BAG:SYD: → True
  - O:BAG:SY → False
  - O:BADX → throw
  - 空串 → throw
  - 纯空白 → throw
  结论与您给出的五态机械读数一致。

2. 假绿风险核查
- 注入显式 ACE 未恢复、显式被篡改、保护位翻转：会被显式 DACL 比较命中，差异落在 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L190)。
- 空 DACL 与 null DACL：由 presence parity 捕获，见 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L178)。
- 对象替换：仍是可复现残余风险（同路径重建且显式 DACL/保护位恰好相同时可能通过），已登记，见 [tmp/P118-P117-FIX-REVERT-RESTORAL/01-fix-design.md](tmp/P118-P117-FIX-REVERT-RESTORAL/01-fix-design.md#L355) 与 [tmp/P118-P117-FIX-REVERT-RESTORAL/01-fix-design.md](tmp/P118-P117-FIX-REVERT-RESTORAL/01-fix-design.md#L357)。

3. 降级完整性
- raw 拼写差异进入 rawDiffLines：见 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L204)。
- AI 归一化差异进入 rawDiffLines：见 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L207)。
- Compare-P116Snapshot 结果带 snapshot| 前缀进入 rawDiffLines：见 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L214)。
- diffLines 仅来自裁决 differences：见 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L230)。
- failureLines 仅由 restoreFailures + differences 组成，不含 rawDiffLines：见 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L216)。

4. 身份门是否仍生效
- Compare-P116Snapshot 的 run-root/subject 校验仍是 throw 门：见 [tools/agent-probe/s2-acl/p116-acl-lib.ps1](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L582) 与 [tools/agent-probe/s2-acl/p116-acl-lib.ps1](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L585)。
- revert 脚本自身还有 run-root、subject 与槽路径越界校验：见 [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L66)、[tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L74)、[tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L89)、[tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L97)。

5. 兼容性（ok 语义、diff 格式、JSON 键、Go 侧断言）
- Go 侧反序列化字段仍匹配：见 [internal/adapters/p116_acl_rehearsal_windows_test.go](internal/adapters/p116_acl_rehearsal_windows_test.go#L56)、[internal/adapters/p116_acl_rehearsal_windows_test.go](internal/adapters/p116_acl_rehearsal_windows_test.go#L58)、[internal/adapters/p116_acl_rehearsal_windows_test.go](internal/adapters/p116_acl_rehearsal_windows_test.go#L59)。
- 步骤 5 的 revert 成功断言位置不变：见 [internal/adapters/p116_acl_rehearsal_windows_test.go](internal/adapters/p116_acl_rehearsal_windows_test.go#L345) 与 [internal/adapters/p116_acl_rehearsal_windows_test.go](internal/adapters/p116_acl_rehearsal_windows_test.go#L350)。
- 步骤 6 最终断言仍要求 ok=true、failureLines 空、diffLines 空：见 [internal/adapters/p116_acl_rehearsal_windows_test.go](internal/adapters/p116_acl_rehearsal_windows_test.go#L389)、[internal/adapters/p116_acl_rehearsal_windows_test.go](internal/adapters/p116_acl_rehearsal_windows_test.go#L396)、[internal/adapters/p116_acl_rehearsal_windows_test.go](internal/adapters/p116_acl_rehearsal_windows_test.go#L399)、[internal/adapters/p116_acl_rehearsal_windows_test.go](internal/adapters/p116_acl_rehearsal_windows_test.go#L400)。
- rawDiffLines 是新增附加键，不影响上述 Go 结构体兼容。

6. 边界核验（只读）
- 本地执行结果：
  - git diff --numstat 显示 3 条工作区差异：  
    - [docs/t027/REMAINING_SLICES.md](docs/t027/REMAINING_SLICES.md) 为 1/1  
    - [docs/t027/REMAINING_SLICES_EN.md](docs/t027/REMAINING_SLICES_EN.md) 为 1/1  
    - [tools/agent-probe/s2-acl/revert-policy-acl.ps1](tools/agent-probe/s2-acl/revert-policy-acl.ps1) 为 92/9
- 说明：git status --porcelain 里还有一批已暂存的 P117 相关文件，这是仓库当前历史状态；就本次工作区 diff 量化而言，与你描述的“脚本 92/9 + 两件台账 1/1”一致。

7. 偏离登记（1 词 diff 未经 ⑥复扫）是否可接受
- 已登记：见 [tmp/P118-P117-FIX-REVERT-RESTORAL/01-fix-design.md](tmp/P118-P117-FIX-REVERT-RESTORAL/01-fix-design.md#L363) 与 [tmp/P118-P117-FIX-REVERT-RESTORAL/01-fix-design.md](tmp/P118-P117-FIX-REVERT-RESTORAL/01-fix-design.md#L372)。
- 本次第 1 读已覆盖：我对该 1 词改动对应的五态输入做了运行态复核，结果与目标一致，因此该偏离在当前证据链下可接受。

结论
- ACCEPT

是否存在可复现的假绿路径
- 是。依据：同路径对象替换且显式 DACL/保护位与基线一致时，当前判定不含对象身份校验，存在通过可能；该点已在方案书残余风险中如实登记，见 [tmp/P118-P117-FIX-REVERT-RESTORAL/01-fix-design.md](tmp/P118-P117-FIX-REVERT-RESTORAL/01-fix-design.md#L355)。
