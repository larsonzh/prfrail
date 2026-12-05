# ⑥ 独立扫描 r1 回执（逐字归档 · MAI Code 2 Flash (copilot) · 2026-12-05）

**总评：FINDINGS**

核心结论证据基本真实，但发现 2 条 Low 级编码/措辞问题。

**逐项判定**

1. **C1-r2 读数一致性：PASS**
   - availability.json 与 01-stdout.txt 的状态、时间戳、请求数、证据摘要逐项一致。
   - 独立重算 `recordHash` = `sha256:e59f6efc...6051da`，与磁盘文件完全一致。
   - `ai verify` 对该记录验证通过，退出码 0。
   - 账目：C1-r2 为付费调用 1/8、premium 1/190；C2–C8 为 0；账目自洽。

2. **结构性阻断链：PASS**
   - permit 认领、run marker、replay、snapshot 的实际控制顺序与磁盘代码一致：runtime_agent.go L295 / L304 / L309 / L326。
   - Step 6b 为拒绝点：L376，Step 8 引擎：L465。
   - `managedWriteProof` 在生产代码中恒为空：L148，无 CLI 旗标或环境变量注入；只有生产守护函数调用：agent_runner_policy.go L768。
   - 探针直接调用 handle/name 两形态生产入口，没有测试接缝注入。
   - 实测摘要与源码位置一致；结论应表述为"Windows S1 同身份结构性 blocked"，不是 C3–C8 已实测通过。

3. **结论越界与裁定援引：PASS**
   - 未发现证据将 C4–C8 写成"设计缺口已关闭"或"已验证/已通过"。
   - C8 的 R-3 降级只写为待裁定替代，并未声称已满足。
   - 门表、CONTRACTS、schemas、`tools/gates/**` 无变更；git 只显示台账和 P112 新证据变动。

4. **安装证明交叉核对：PASS**
   - ai-install-source-proof.json 与 04-admin-install-dir-precheck.txt 的 `HASH`、`FILEID`、`ACLHASH` 一致。
   - 可执行体原始 SHA256 为 `D3F3BB7B…671EE2`；`97d1e41a…40f` 是规定域摘要，独立重算一致，不是冲突。
   - carrier 比 C1 probe 提前 24.643 秒落盘，时序合理。

5. **冻结件与门态：PASS**
   - 27 个冻结件逐字节重算，27/27 与 `SHA256SUMS.txt` 一致；MANIFEST 与 SHA 清单集合一致。
   - tree 门禁唯一失败为预期红项 `G8-b`：20 个新证据件尚未写入 MANIFEST/SHA256；G8-a/G8-d 均通过。

**Low 发现**

- **Low 1：新增 `.txt` 包含 CRLF，违反仓库 `.txt` 无 BOM + LF 硬规则。**
  - 04-admin-install-dir-precheck.txt：36 个 CRLF。
  - 00-byok-credential-recheck.txt：15 个 CRLF。
  - 修复建议：将两件转换为无 BOM、LF；不改内容。

- **Low 2：BYOK 键数量术语不统一。**
  - 部分证据写"四键"，实际探查为五个环境键名，并将 `WIRE_API` 视为可选。
  - 修复建议：统一为"四个必需键 + 可选 `WIRE_API`"或明确写"五键存在性探查"，避免数字歧义。
