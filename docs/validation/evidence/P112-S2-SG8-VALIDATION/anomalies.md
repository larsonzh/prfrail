# anomalies — P112-RESUME `S2-SG8-VALIDATION` 异常与偏离台账（复跑新增件）

口径：本文件为复跑新增件（冻结 27 件与 MANIFEST/SHA256SUMS 不因本件而改，⑨ 重建时收录本件）。事实源 = 捕获件与本仓库历史。

## 记录保真度勘误（§13.1.20 commandErrata）

捕获件为**原始输出归档**，不得改写。以下两处捕获时写入的 `COMMAND:` 显示文案为语义摘要，与真实执行命令不一致，以本表为**权威更正**：

| 编号 | 位置 | 不一致事实 | 真实情况（权威） |
|---|---|---|---|
| E-1 | `02-win/00-resume-probe/04-admin-install-dir-precheck.txt:1` 的 `COMMAND:` 行；`index.json` 中 `adm-precheck` 的 `command` 字段 | 该行为语义摘要（`Get-FileHash + icacls + Get-Acl owner + verify-install-source.exe`），未列逐条真实命令 | 真实执行顺序：① `Get-FileHash -Algorithm SHA256 'C:\Program Files\prfrail-copilot\copilot.exe'`；② `(Get-Item 'C:\Program Files\prfrail-copilot\copilot.exe')` 取 `Length` / `VersionInfo.FileVersion` / `LastWriteTimeUtc`；③ `icacls 'C:\Program Files\prfrail-copilot'` 与 `icacls 'C:\Program Files\prfrail-copilot\copilot.exe'`；④ `(Get-Acl 'C:\Program Files\prfrail-copilot').Owner` 与 `(Get-Acl 'C:\Program Files\prfrail-copilot\copilot.exe').Owner` 两处；⑤ `Start-Process -FilePath 'D:\LZProjects\prfrail\tmp\P112-S2-SG8-VALIDATION\verify-install-source.exe' -ArgumentList '"C:\Program Files\prfrail-copilot\copilot.exe"' -RedirectStandardOutput 'D:\LZProjects\prfrail\tmp\P112-S2-SG8-VALIDATION\verify-pf-out.txt' -NoNewWindow -Wait`（探针源码见 `02-win/00-resume-probe/00-resume-probe.md` §5） |
| E-2 | `02-win/c2-pass/00-byok-credential-recheck.txt:1` 的 `COMMAND:` 行；`index.json` 中 `byok-recheck` 的 `command` 字段 | 该行为语义摘要（`process-env presence check + cmdkey scan`），未列逐条真实命令 | 真实执行顺序：① PowerShell 循环：`foreach($k in 'COPILOT_PROVIDER_TYPE','COPILOT_PROVIDER_BASE_URL','COPILOT_PROVIDER_API_KEY','COPILOT_PROVIDER_MODEL','COPILOT_PROVIDER_WIRE_API'){ '{0} PRESENT={1}' -f $k,(($null -ne [Environment]::GetEnvironmentVariable($k,'Process')) -and ([Environment]::GetEnvironmentVariable($k,'Process') -ne '')) }`；② `cmdkey /list | Select-String -Pattern 'ProofRail'`（计数 0）。未读取任何密钥值 |

处置口径：不改写两处载荷（保真），以本表勘误；报告（⑧a）引用时以本表 E-1 / E-2 为权威。
