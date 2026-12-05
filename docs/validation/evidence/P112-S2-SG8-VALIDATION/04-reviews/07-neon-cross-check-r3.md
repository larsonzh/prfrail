# ⑦ 交叉复核 r3 回执（逐字归档 · Gemini 4 Neon (copilot) Extra High · 2026-12-05 · M-5/M-7 闭合核验）

### 角色 ⑦ 交叉复核（r3 · P112-RESUME · M-5 / M-7）

总评：**`CROSS-CHECK: FINDINGS`**（M-5 **CLOSED**，M-7 **NOT-CLOSED**）。以下均按磁盘实测核验，未修改任何文件。

---

#### 1. M-5（§13.1.20 勘误与派生索引逐字一致）—— **CLOSED**（附 2 项非阻塞小瑕疵建议顺带收口）

- **依据（① anomalies.md）**：存在（2367 B，UTF-8 with BOM + LF）E-1 勘误条目与 E-2 勘误条目。
- **依据（② index.json）**：为合法 JSON（`JSON.parse` 通过，共 10 条），10/10 条 `bytes` 与 `sha256` 均与磁盘文件一致。
  - `adm-precheck` 的 faithfulCommands 与 04-admin-install-dir-precheck.txt ERRATA 命令主体**逐字符完全一致**（0 字符差异，无 `...` 占位，无省略重定向路径）。
  - `byok-recheck` 的 faithfulCommands 与 00-byok-credential-recheck.txt ERRATA 命令主体**逐字符完全一致**（0 字符差异，无 `...` 占位）。
- **非阻塞小瑕疵（建议随 M-7 返修一并收口）**：
  1. 两处 `faithfulCommands` 均从捕获件 ERRATA 段第 2 行起切，截掉了首行末尾的 `The actual\n`，导致首句残缺为 `"commands, in order, were:"`（建议补全 `"The actual "`、直接保留整段 ERRATA 或自 `"(1) "` 起提）。
  2. anomalies.md E-1 本身仍残留两处 `...`（`④ (Get-Acl ...).Owner` 与 `-RedirectStandardOutput '...\verify-pf-out.txt'`），与捕获件 ERRATA 段及 index.json 口径不完全对齐；既以 anomalies.md 为权威更正，建议同步消除该两处 `...`。

#### 2. M-7（冻结复算命令↔输出逐字对应）—— **NOT-CLOSED**

- **核验结果**：
  - `COMMAND (verbatim)` 与 `SCRIPT (verbatim)`：去掉 2 空格缩进后与磁盘 frozen-recheck.ps1（691 B，UTF-8 with BOM + LF，去 BOM 后）**逐字符一致**。
  - **致命失败（`--- stdout (verbatim) ---`）**：输出段（33119 B，共 479 行）中 **`OK <prefix> <path>` 为 0 行、`BAD` 为 0 行**；实际内容是 **27 轮 PowerShell 运行报错的 GBK→UTF-8 乱码**（含 `U+FFFD` 替换符）：
    - 每轮均在第 7 行触发 `CommandNotFoundException`（`Get-FileHash` 无法识别为 cmdlet）⇒ `$h` 为 `$null` ⇒ 落入 `else` 分支后第 11 行触发 `InvokeMethodOnNull`（`$h.Substring(0, 16)`）；共 27 次 `InvokeMethodOnNull`、54 处 `CommandNotFoundException` 字样。
    - 实测根因：在 `pwsh` 7 会话下调用 Windows PowerShell 5.1（`powershell -NoProfile ...`）会继承 `pwsh` 的 `PSModulePath`，导致 `Microsoft.PowerShell.Utility`（`Get-FileHash`）无法自动加载；且构建完成后仅检查了前 14 行（停在 `SCRIPT` 段，未查看第 20 行起输出），导致报错输出被原样写入证据件。
  - **基线独立核实**：直接对磁盘逐文件重算 SHA256SUMS.txt 全部 27 行，结果 **27/27 OK、0 BAD**（27 件冻结内容本身完好，仅复算脚本运行与原始捕获失败）。
  - **附带编码告警**：05-frozen-integrity-recheck.txt 当前含 CRLF（`hasCR=true`），不符合 UTF-8 without BOM + LF 规范。

- **M-7 闭合所需动作**：
  1. 修复 frozen-recheck.ps1 或其调用命令（二选一：① 改用 `[System.Security.Cryptography.SHA256]::Create()` 摆脱对 `Get-FileHash` / `PSModulePath` 的跨版本依赖；或 ② 改由 `pwsh -NoProfile -File ...` 执行并同步更新 `COMMAND (verbatim)` 与 `index.json` 的 `frozen-recheck.command`）。
  2. 重新运行并重建 05-frozen-integrity-raw.txt，机械断言：① `SCRIPT (verbatim)` 去缩进后与 frozen-recheck.ps1 去 BOM 逐字一致；② `--- stdout (verbatim) ---` 恰为 27 行 `^OK [0-9a-f]{16} <path>$`（与 SHA256SUMS.txt 27 行一一对应且顺序/前缀匹配）、0 报错、0 `U+FFFD`、UTF-8 without BOM + LF；③ 清理 tmp 残留输出。

---

### 结论
- **M-5**：**CLOSED**（建议顺带修 2 项非阻塞小瑕疵）
- **M-7**：**NOT-CLOSED**（05-frozen-integrity-raw.txt 无 27 行 `OK` 输出，全为 27 轮 `Get-FileHash` `CommandNotFoundException` + `InvokeMethodOnNull` GBK 乱码）
- **总评**：**`CROSS-CHECK: FINDINGS`**
