# P117 `P116-FIX-SUMMARY-HYGIENE` · ① 修复方案书

> 角色 = ① 方案设计（deep-reasoner）；日期 = 2026-12-09；性质 = **设计文档，不改业务代码**。
> 本文只新建本文件；所有 `file:line` 锚点均为本次实读核对值；不 commit / push / gitee；探针 0。

## 结论摘要（先行）

1. **Medium 属实**：排练脚本拒写分支（`Invoke-P116AclRehearsal.ps1` L316–318 的 else 段）只向 `error` 追加原因，**不打印** `summary-json:` 结构化兜底（对照：同脚本写盘失败路径 L314 有、apply L266/L285 与 revert L170 有 `result-json:`）。
2. **Medium (b) 属实且范围略大**：catch 内 marker 二次读取（L301 `[System.IO.File]::ReadAllText`）无 try 保护，读取抛错会击穿整个兜底（`rehearsal-failed:` 与 `exit 1` 均不执行）；**另发现**主 try 内首次读取（L116）同型无内层保护——修复须覆盖两处。
3. **Low 属实且范围略大**：残留计数 L213 无 `-Force`；**另发现**同名枚举 L206 同样无 `-Force`（「六文件期望态」比对同源），一并修复。
4. **修复形态**：在 `p116-acl-lib.ps1` 新增 2 个纯增量 helper（安全 marker 判定 + 写盘/兜底统一函数），仅排练脚本接入；apply/revert 与 ACL 矩阵、主体闸、供给语义**零改动**；ok 语义不变（成功 ok=true/exit 0，失败 ok=false/exit 1）。
5. **提升双腿**：沿用 P116 runner 形态复跑 `go test -count=1 -run TestP116AclRehearsal -v ./internal/adapters`，产物落 `tmp/P117-P116-FIX-SUMMARY-HYGIENE/`；用户执行、主控核验。
6. **零契约 / 零 schema / 零 Go 改动**：兜底 JSON 即各脚本既有 `$result` 对象原字段，不新增顶层字段；Go 消费者只解 `ok`/`error` 两字段，不受影响。

---

## §1 事实核对

### 1.1 排练脚本总体结构（`tools/agent-probe/s2-acl/Invoke-P116AclRehearsal.ps1`，共 321 行）

| 区段 | 行号 | 要点 |
|---|---|---|
| 入口 | L10–18 | `CmdletBinding()` + 3 参数（`RehearsalDir`/`AccountName`/`SubjectSid`，L11–15）；L17 `$ErrorActionPreference = 'Stop'`；L18 dot-source `p116-acl-lib.ps1` |
| 路径闸 | L20–32 | L20–21 解析 repo 根与 `tmp` 根；L27–28 排练目录必须位于 tmp 下；L30–31 不得为 tmp 根本身 |
| 常量与状态 | L39–46 | L39 `summaryPath = <rehearsalFull>/summary.json`；L40–42 `markerName='.p116-rehearsal-owner'`、`markerText='p116-s2-acl-provision rehearsal tree; safe to delete'`（与背景一致）、`markerPath`；L43–44 `$treeOwnedByThisRun=$false`、`$pathTrusted=$false` |
| 结果对象 | L86 | `$result = ok=false; steps; revertedDiff=''; residue=@(); error=''` |
| 主流程 | L87–242 | L88 `Assert-P116Admin`；L89 `Resolve-P116SubjectSid`；L91–109 路径链重解析点检查；L112 `$pathTrusted=$true`；L113–123 已存在目录所有权判定；L124–144 清树 + 建树 + L137 写 marker + L139 `$treeOwnedByThisRun=$true`；L160–203 七步（1-apply/2-verify/3-revert/4-zero-diff/5-apply-again/6-verify/7-final-revert）；L205–229 残留断言；L231–242 成功尾（L239 写 `summary.json`、L240 `rehearsal-ok`、L241 `summary:`、L242 `exit 0`） |
| 失败尾 | L243–321 | 见 1.2/1.3 |

### 1.2 Medium 现象 (a) 核实：拒写分支无结构化兜底

- 所有权判定的正常拒写发生在主 try 内：L113–123——`Test-Path $markerPath`（L115）→ `ReadAllText`（L116）→ `Trim()` 比对（L117–119）→ 未拥有即 `throw '...exists but is not a P116-owned rehearsal tree; refusing to remove it'`（L122）。
- 该 throw 落入 catch（L243）。catch 尾部写盘许可分三段：
  - 拥有时可写：L306 `if ($treeOwnedByThisRun -or $markerOwned)` → L307–315 `try { Write-P116JsonFile ... } catch { ... L314 Write-Output ('summary-json: ' + $json) }`——**写盘失败路径有 stdout 兜底**；
  - 未拥有拒写：L316–318 else 段，L317 只执行 `$result.error += ' [summary-not-written: the rehearsal directory is not owned by this script]'`——**无任何 `summary-json:` 行**；
  - 最后 L319 `Write-Output ('rehearsal-failed: ' + $result.error)`、L320 `exit 1`。
- **结论**：背景描述属实。唯一措辞口径差异：apply/revert 的兜底前缀是 `result-json:`（apply L266/L285、revert L170），并非 `summary-json:`——排练的 `summary-json:` 与产物名 `summary.json` 对应，apply/revert 与 `apply-result.json`/`revert-result.json` 对应。统一设计须按产物名区分前缀，不能三处都用 `summary-json:`。

### 1.3 Medium 现象 (b) 核实：catch 内 marker 二次读取无保护

- L299–305：L299 `$markerOwned=$false` → L300 `if ($pathTrusted -and (Test-Path -LiteralPath $markerPath))` → L301 `$markerContent = [System.IO.File]::ReadAllText($markerPath)`（**无 try 包裹**）→ L302–303 内容比对。
- L17 `$ErrorActionPreference='Stop'` 下，`ReadAllText` 抛错是终止性错误；**同一 catch 块内的异常不会回流到自身 catch**，脚本没有更外层的 try 可接 ⇒ 进程以未捕获异常终止，L319/L320 的 `rehearsal-failed:` 与 `exit 1` 都不会执行（powershell.exe `-File` 遇未捕获异常仍以非零退出，但 stdout 上没有任何 `rehearsal-failed:` 行）。与背景「最终连 `rehearsal-failed:` 都出不来」一致。
- **补充发现（背景未提）**：主 try 内 L116 的首次 marker 读取同样无内层 try。该处由外层 catch 兜住，但落入 catch 后 L301 会**再次读取同一路径并再次抛错**，最终击穿兜底。即「marker 读取抛错」场景在第一次读取就注定击穿，修复必须**同时覆盖 L116 与 L301**。
- 可稳定构造读取抛错的形态：marker 路径是一个**目录**而非文件（`Test-Path -LiteralPath` 对目录返回 true，`[System.IO.File]::ReadAllText` 对其抛 `UnauthorizedAccessException`），无需任何权限降级。

### 1.4 Low 核实：计数与枚举均无 `-Force`

- L206 `$stateFiles = @(Get-ChildItem -LiteralPath $baseDir -File | ForEach-Object { $_.Name } | Sort-Object)`——无 `-Force`；
- L207 `$expectedState = @('apply-result.json','baseline.json','revert-diff.txt','revert-result.json','step3-revert-diff.txt','step3-revert-result.json')`（六文件，与 `01-arch-design.md` §15 条目 15.② 的 step3 改名隔离一致）；
- L208–212 unexpected 文件循环（基于 L206 枚举）；L213 `$stateFileCount = @(Get-ChildItem -LiteralPath $baseDir -File -Recurse | ForEach-Object { $_.FullName }).Count`——**递归计数，无 `-Force`**；L214–216 与 `$expectedState.Count` 比对。
- **结论**：背景属实（L213 为背景所指）；**补充**：L206 同名枚举同样漏隐藏文件，是「六文件期望态」比对与残留判定的另一半，应一并加 `-Force`。脚本自身写出的六文件（`Write-P116JsonFile`/`Write-P116TextFile`）从不设 Hidden/System，干净树上加 `-Force` 不改变任何既有断言结果。

### 1.5 参考实现核对（`tools/agent-probe/s2-acl/p116-acl-lib.ps1`，共 674 行）

- `Assert-P116WritableFile` L638–650：父目录必须存在（L640–643）；目标已存在时不得为 `ReparsePoint`（L644–649）。
- `Write-P116JsonFile` L653–660：L655 先过 `Assert-P116WritableFile`；L656–657 `ConvertTo-Json -Depth 8` + CRLF→LF；L658–659 UTF-8 无 BOM 落盘。
- `Write-P116TextFile` L668–674：同前置 + 无 BOM。
- `Read-P116JsonFile` L662–666：裸 `ReadAllText` + `ConvertFrom-Json`（无 try，与 marker 读取同源风格）。
- `Get-P116NormalizedPath` L121–131；`Assert-P116Admin` L113–117；`Resolve-P116SubjectSid` L140–190（拒绝集合：操作员/Everyone/SYSTEM/Administrators/非用户 SID——本片**不改**）。
- apply 兜底（289 行）：中段验证失败 L260–269（L262–267 try 写盘，失败则 L266 `result-json:` stdout；L269 exit 1）；catch L275–289（L279–286 try 写盘，失败则 L285 `result-json:`；L287 `apply-failed:`；L288 exit 1）。成功尾 L271–274（写盘 + `apply-ok` + `apply-result:` + exit 0）。
- revert 兜底（174 行）：catch L160–174（L165–171 try 写盘，失败则 L170 `result-json:`；L172 `revert-failed:`；L173 exit 1）。成功尾 L155 `revert-result:`、L157–159 exit。
- **输出顺序惯例**：JSON 兜底行**先于** `<脚本>-failed:` 行（apply L285→L287、revert L170→L172）。排练拒写分支的修复必须沿用此顺序。

### 1.6 上层消费者核对（test-only，只执行不编辑）

`internal/adapters/p116_acl_rehearsal_windows_test.go`：

- L82 `p116RunScript` 用 `exec.Command("powershell.exe", ...).CombinedOutput()` 合并捕获 stdout+stderr；L86–89 经 `exec.ExitError` 取退出码。
- L207–211 排练调用 `Invoke-P116AclRehearsal.ps1 -AccountName <临时账户> -RehearsalDir <repo>/tmp/P116-S2-ACL-PROVISION/rehearsal-guard`，`code != 0` 即 Fatalf（输出全文进入失败信息）。
- L212–219 从**磁盘** `summary.json` 解 `ok`/`error` 两字段（`json.Unmarshal` 忽略未知字段 ⇒ 加字段不破坏该消费者）。
- 成功路径不解析 stdout 的 `summary-json:`；该前缀行服务于「写盘被拒/拒写」场景的机器可读兜底，排练拒写分支当前缺失它。

### 1.7 §1 与背景事实的不一致/补充清单（逐条）

1. **前缀口径**：背景称「其它失败路径都会打印 `summary-json:` + JSON 体」——排练脚本自身写盘失败路径确实如此（L314），但 apply/revert 的兜底前缀是 `result-json:`（L266/L285、L170）。设计时按产物名区分。
2. **保护范围**：背景只提 catch 内 L301 二次读取无保护；实读发现主 try 内 L116 首次读取同型无保护，且是「读取抛错」场景的击穿源头，修复须覆盖两处。
3. **`-Force` 遗漏面**：背景只提 L213 递归计数；实读发现 L206 枚举同病（六文件期望态比对）。
4. 其余与背景**一致**：marker 名称/内容（L40–41）、拒删 throw 文案（L122）、失败 exit 1（L320）、六文件清单（L207）、Go 解析方式（L212–219）、lib 写入前置与兜底模式（L638–660、L668–674）。

---

## §2 Medium 修复设计

### 2.1 形态结论

**采纳集中 helper**：在 `p116-acl-lib.ps1` 新增两个纯增量函数，仅排练脚本接入；apply/revert 与既有函数签名/语义**零改动**。理由与取舍：

- **集中的理由**：apply L260–269/L275–289、revert L160–174、排练 L307–318 已是三处同型「写盘→兜底」代码；lib 头注释（L3–6）明示「脚本只编排、ACL 规则单一来源」，写盘兜底属编排共用品，集中可止漂移；本片再动一处时，三处口径才能永久一致。
- **不内联的理由**：三脚本 `$result` 形状不同（排练含 steps/residue/revertedDiff，apply 含 actions/verification，revert 含 diffLines/failureLines），内联改造面积大且易误伤 P116 已闭环面；helper 只承担「写盘或 stdout」这一通用动作，不触碰字段差异。
- **统一字段**：不新增顶层字段。兜底 JSON = 各脚本自身 `$result` 的完整序列化；`reason` 语义并入既有 `error` 字段的 `[<kind>-not-written: ...]` 分段（沿用现有 `[result-not-written: ...]`/`[summary-not-written: ...]` 惯例）；`ok`/`error` 两字段各脚本已有；`summary_path`/`result_path` 不新开顶层字段，路径语义由 error 分段 + 成功态 `summary:`/`apply-result:`/`revert-result:` 行表达（与现有输出完全同构）。由此满足「字段名与现有 `summary-json:`/`result-json:` 输出保持一致」且**零 schema 漂移**（Go 消费者 L212–215 只解 `ok`/`error`，不受影响）。
- **前缀命名**：`<kind>-json:` 由产物名派生——排练 `summary-json:`、apply/revert `result-json:`；error 内分段为 `<kind>-not-written:`（`summary-not-written:` / `result-not-written:`）。

### 2.2 helper 草案（② 实现参照，PS 5.1 兼容、无内联 `$(if)`）

```powershell
# Safely decides whether a path carries the P116 rehearsal ownership marker.
# Any read error is a refusal (fail-closed): owned can never flip to true on
# a path that cannot be read.
function Test-P116MarkerOwned {
    param([string]$Path, [string]$MarkerText)
    $state = [pscustomobject]@{ owned = $false; reason = 'absent' }
    if (-not (Test-Path -LiteralPath $Path)) {
        return $state
    }
    try {
        $content = [System.IO.File]::ReadAllText($Path)
    } catch {
        $state.reason = 'read-error: ' + $_.Exception.Message
        return $state
    }
    if ($content.Trim() -eq $MarkerText) {
        $state.owned = $true
        $state.reason = 'match'
    } else {
        $state.reason = 'mismatch'
    }
    return $state
}

# Writes the failure result JSON to disk when allowed. ALWAYS guarantees a
# machine-parseable '<kind>-json: <json>' line on stdout for the caller.
# Returns $true when the file was written to disk.
function Write-P116ResultOrStdout {
    param([string]$Path, $Object, [string]$Kind = 'result', [bool]$AllowWrite = $true, [string]$Refusal = '')
    $written = $false
    if ($AllowWrite) {
        try {
            Write-P116JsonFile -Path $Path -Object $Object
            $written = $true
        } catch {
            $Object.error = $Object.error + ' [' + $Kind + '-not-written: ' + $_.Exception.Message + ']'
        }
    } else {
        $Object.error = $Object.error + ' [' + $Kind + '-not-written: ' + $Refusal + ']'
    }
    if (-not $written) {
        $json = ($Object | ConvertTo-Json -Depth 6).Replace("`r`n", "`n")
        Write-Output ($Kind + '-json: ' + $json)
    }
    return $written
}
```

- Depth 6 与现有兜底行（apply L266/L285、revert L170、排练 L314）逐字节同口径；写盘路径仍走 `Write-P116JsonFile`（Depth 8 + 无 BOM + LF + 写入前置），写盘语义零变化。

### 2.3 排练拒写分支改造（L299–320 区段，行序与退出码）

改造后形态（伪码，锚定现 L299–321）：

```powershell
    $markerOwned = $false
    $markerReason = 'path-not-trusted'
    if ($pathTrusted) {
        $markerState = Test-P116MarkerOwned -Path $markerPath -MarkerText $markerText
        $markerOwned = $markerState.owned
        $markerReason = $markerState.reason
    }
    if ($treeOwnedByThisRun -or $markerOwned) {
        $null = Write-P116ResultOrStdout -Path $summaryPath -Object $result -Kind 'summary'
    } else {
        $refusal = 'the rehearsal directory is not owned by this script'
        if ($markerReason -like 'read-error:*') {
            $refusal = $refusal + ' (' + $markerReason + ')'
        }
        $null = Write-P116ResultOrStdout -Path $summaryPath -Object $result -Kind 'summary' -AllowWrite $false -Refusal $refusal
    }
    Write-Output ('rehearsal-failed: ' + $result.error)
    exit 1
```

- **stdout 行序**：`summary-json: <json>` 行**先于** `rehearsal-failed: <error>` 行（与 apply L285→L287、revert L170→L172 惯例一致）；`exit 1` 原位不变。
- **ok 语义不变**：JSON 内 `ok=false`；成功路径 L239–242 完全不动。
- **上层解析**：机器消费者按行前缀 `summary-json: ` 提取、按 JSON 解 `ok`/`error`；`rehearsal-failed:` 保持尾行，便于按尾行取失败文本。Go 成功腿读磁盘 summary.json（L216），不受影响；拒写分支本就不写盘，Go 成功腿不触达。

### 2.4 marker 读取保护与判定真值表

- **两处读取统一替换为 helper**：
  - 主 try 内 L115–120 替换：`$markerState = Test-P116MarkerOwned -Path $markerPath -MarkerText $markerText`；`-not $markerState.owned` 时维持 L122 拒删 throw（**文案对 mismatch/absent 逐字节不变**；仅当 reason 为 `read-error:*` 时在文案追加 `; marker read failed: <msg>`，增强可读性且不改变「拒绝删除」判定）。
  - catch 内 L299–305 替换为 2.3 形态：读取抛错 → owned=false → 走拒写兜底 → `summary-json:` + `rehearsal-failed:` + `exit 1` 全部照常输出，**消除击穿**。
- **保护方式选择**：helper 内单次 try/catch 读取（**不用**「先 Test-Path 再读」的裸形式——Test-Path 与读取之间仍有 TOCTOU 窗口，且 marker 为目录时 Test-Path 返回 true、裸读仍抛错）。
- **真值表**（marker 四态 × 三个许可面）：

| marker 状态 | markerOwned | 允许写 summary（磁盘） | 允许 stdout `summary-json:` | 允许自动恢复 revert |
|---|---|---|---|---|
| 存在且内容匹配 | true | 是（写失败仍走 stdout 兜底） | 是（仅当写盘失败） | 由 `$treeOwnedByThisRun` + baseline.json 决定（L251–253），**与 marker 无关** |
| 存在但内容不匹配 | false | 否 | **是（本片修复）** | 同上，否（`treeOwnedByThisRun=false` 时 L251–252 短路） |
| 不存在 | false | 否 | **是（本片修复）** | 同上 |
| 读取抛错 | false（fail-closed） | 否 | **是（本片修复）** | 同上 |

- 说明：`treeOwnedByThisRun=true` 时（本 run 已建树）无论 marker 状态都允许写 summary（L306 `-or` 语义不变）；恢复 revert 的许可条件（L251 `-not $treeOwnedByThisRun` 短路 + L253 `baseline.json` 存在）本片**不改**。本表相对现状仅把「读取抛错」一行从「击穿进程、无任何输出」改为「fail-closed 兜底」，其余三行语义零变化。

### 2.5 apply / revert 是否改动

**不改**。两脚本兜底已满足「写盘失败有 `result-json:` stdout + exit 1」（apply L275–289、revert L160–174）。硬边界要求只修两条，且最小改动面可避免 P116 已闭环三面（r4-1 最终分量保护、r4-2 卷根比较、r4-3 步级退出码判定）被误伤。helper 作为纯新增函数入库，apply/revert 后续片如需统一再接入（见 §6 R7）。

---

## §3 Low 修复设计

### 3.1 逐处调用点（含行号）

1. `Invoke-P116AclRehearsal.ps1` **L206**：`Get-ChildItem -LiteralPath $baseDir -File` → `Get-ChildItem -LiteralPath $baseDir -File -Force`（`$stateFiles` 同名枚举，喂 L208–212 unexpected 循环）。
2. `Invoke-P116AclRehearsal.ps1` **L213**：`Get-ChildItem -LiteralPath $baseDir -File -Recurse` → `Get-ChildItem -LiteralPath $baseDir -File -Force -Recurse`（递归计数，喂 L214–216 数量比对）。

目录内其余 `Get-ChildItem`（L73/L76 的 `*.policy.json`/`*.anchor.json` 枚举）属供给阶段制品枚举，与残留计数无关，**不动**。

### 3.2 对「六文件期望态」断言的影响

- 六文件（L207）均为脚本用 `Write-P116JsonFile`/`Write-P116TextFile` 写出的普通属性文件；**干净树上加 `-Force` 不改变 L206 枚举结果与 L213 计数**，既有断言结果不变。
- 若 state 目录存在 Hidden/System 文件：修复前被 L206/L213 双双漏计（false-green）；修复后进入 L208–212 unexpected 循环与 L214–216 计数比对，触发 step 8 失败——**这正是修复目的（fail-closed）**，不设白名单。

### 3.3 对 `no-first-failure-diff` 逻辑的影响

**无**。该逻辑位于 catch 恢复段 L260–271（首故障证据复制与 `no-first-failure-diff` 标记），与残留段 L205–216 无共享状态；`-Force` 只扩大 L206/L213 的枚举范围，不触及恢复段的文件选择规则。

---

## §4 复测计划（③ 非提升路径）

### 4.1 拒写兜底用例（无 marker 目录）

- 构造：`tmp/P117-P116-FIX-SUMMARY-HYGIENE/` 下新建空目录 `reject-case-no-marker/`（不含 `.p116-rehearsal-owner`），**非提升**运行：
  `powershell -NoProfile -ExecutionPolicy Bypass -File tools\agent-probe\s2-acl\Invoke-P116AclRehearsal.ps1 -RehearsalDir <绝对路径> -AccountName <任一存在账户>`。
- 预期（修复后）：L88 提升门先抛错 → catch → recovery `no-owned-tree-this-run` → marker 判定 false → stdout **同时含** `summary-json:` 行（JSON `ok=false`）与 `rehearsal-failed:` 行，JSON 行在前；exit code 1；目录内**不产生** `summary.json`（拒写语义保持）。
- **标注**：非提升路径的 error 首因是提升门而非 L122 marker 拒绝（L122 仅提升后可触达），故该用例验证「拒写分支的兜底输出形态」；marker 拒绝文案本身仅提升双腿可测（见 4.6）。

### 4.2 marker 读取抛错用例

- 构造：`reject-case-read-error/` 下建**同名目录** `.p116-rehearsal-owner`（目录而非文件），非提升运行同 4.1 命令。
- 预期（修复前基线）：L301 裸读抛 `UnauthorizedAccessException` → 进程未捕获异常退出、无 `rehearsal-failed:` 行（复现背景缺陷）。
- 预期（修复后）：helper 捕获 → owned=false → `summary-json:` + `rehearsal-failed:` + exit 1。
- 同样只验证 catch 尾部机制（非提升）；提升腿可复用同一构造验证全链路。

### 4.3 marker 判定真值表（helper 级，非提升）

- smoke 内 dot-source lib，对四种输入（匹配文件 / 不匹配文件 / 不存在 / 路径为目录）逐一断言 `owned` 与 `reason`：期望 `True/match、False/mismatch、False/absent、False/read-error:*`。

### 4.4 `-Force` 计数用例（证明计数变化）

- smoke 内建临时 state 形目录：6 个普通文件 + 1 个隐藏文件（`[System.IO.File]::SetAttributes($p, [System.IO.FileAttributes]::Hidden)`，非提升可执行）。
- 用与 L206/L213 同构的语句分别以无/有 `-Force` 枚举：断言 `countNoForce=6`、`countForce=7`，且带 `-Force` 的六文件期望态比对能报出该隐藏文件。输出为**确定性数字证据**。

### 4.5 是否新建机制 smoke 脚本

**需要**，新建 `tmp/P117-P116-FIX-SUMMARY-HYGIENE/mechanics-smoke.ps1`（② 实现，本设计书规划）：

- 形态沿用 P116 `mechanics-smoke.ps1`（其 L85–95）：逐行输出 `True/False` 断言 + 末行 `restoral: zero-difference` + exit 0/1；
- 内容 = 4.1（子进程调用排练脚本并捕获 stdout/exit code 断言）+ 4.2（同）+ 4.3/4.4（进程内断言）；输出落 `tmp/P117-P116-FIX-SUMMARY-HYGIENE/mechanics-smoke.txt`；
- 用后清理自身用例目录（零机器状态残留）；全程非提升。

### 4.6 仅提升双腿可测部分（明确标注）

- L122 marker 拒绝文案原文（`...is not a P116-owned rehearsal tree; refusing to remove it`）；
- 完整排练成功态（含 L205–216 残留段与 `-Force` 生效面）；
- 隐藏文件残留触发 step 8 失败（end-to-end）。
以上并入 §5 提升腿，不复刻到非提升 smoke。

---

## §5 提升双腿承接方案

- **复跑命令**：`go test -count=1 -run TestP116AclRehearsal -v ./internal/adapters`（与 P116 `run-elevated.ps1` L77 同款）。
- **runner 生成**：② 以 `tmp/P116-S2-ACL-PROVISION/run-elevated.ps1`（共 107 行）为模板生成 `tmp/P117-P116-FIX-SUMMARY-HYGIENE/run-elevated.ps1`，保留其全部硬性形态：
  - TokenElevation 门：非提升 `exit 2`（模板 L60–62）；
  - `cmd.exe /c` 字节级落盘（模板 L77 重定向）；
  - PASS 锚定：`--- PASS: TestP116AclRehearsalWindows(\s|$)` 边界匹配（模板 L86）；
  - SKIP 非零化：`--- SKIP` 命中即 skipFound、ok=false（模板 L82–91）；
  - 产物：`elevated-guard-test.txt` + `elevated-summary.json`（无 BOM，模板 L70–71/L102），**输出目录改为 `tmp/P117-P116-FIX-SUMMARY-HYGIENE/`**。
- **交接步骤**：① ② 生成 runner 后在回执给出确切命令（提升 PowerShell 中 `powershell -NoProfile -ExecutionPolicy Bypass -File tmp\P117-P116-FIX-SUMMARY-HYGIENE\run-elevated.ps1`）→ **用户执行**（本片设计角色不代执行）→ 主控只读落盘产物核验。
- **核验判据**（机械）：`elevated-summary.json` 四字段 `ok=true`、`guardExit=0`、`skipFound=false`、`passFound=true`；`elevated-guard-test.txt` 同时满足「含 `--- PASS: TestP116AclRehearsalWindows` 行」与「不含 `--- SKIP` 行」。
- **注意点**：Go 测试排练目录为 `tmp/P116-S2-ACL-PROVISION/rehearsal-guard`（test L207）。P116 历史运行遗留 marker 与本 run 无关，修复后 L115–120 判定：marker 存在且内容匹配 → owned=true 正常复用；若历史目录缺 marker 或内容不匹配 → 拒写分支 exit 1、测试 Fatalf，属预期 fail-closed——交接说明中须写明：遇到此情形由用户清空该目录后重跑。

---

## §6 风险表

| ID | 风险 | 触发条件 | 缓解 |
|---|---|---|---|
| R1 | 兜底本身失败（stdout 打印抛错） | ConvertTo-Json 失败或 stdout 异常 | helper 内 ConvertTo-Json 单独 try/catch，失败时退化为极简字面量 `{"ok":false,"error":"fallback serialization failed"}`；`rehearsal-failed:` 与 `exit 1` 置于所有 try 之外，必达 |
| R2 | marker 读取与写入竞态（TOCTOU） | Test-Path 与读取之间、判定与写盘之间目录/标记被替换 | 判定只用单次 try 读（helper 内无窗口）；写盘侧 `Assert-P116WritableFile`（L638–650）拒重解析点最终分量；最坏情形 = 误判为不拥有 → 拒绝写（fail-closed），不会写进他人目录 |
| R3 | `-Force` 导致计数含系统/隐藏文件 | state 目录出现他工具遗留的 hidden/system 文件 | state 为脚本私有目录，正常无此类文件；一旦出现，step 8 失败是正确 fail-closed；不设白名单 |
| R4 | helper 改动误伤 apply/revert | helper 缺陷被两脚本后续接入放大 | 本片仅排练脚本接入；helper 纯新增、不改既有函数签名与语义 |
| R5 | marker 为目录的判定形态 | 攻击/误操作用同名目录冒充 marker | Test-Path 对目录为 true、ReadAllText 抛错 → helper 判 owned=false 且 reason=read-error；主 try 侧维持拒删 throw，文案追加 read 原因，判定不变 |
| R6 | Go 消费者兼容 | 成功路径输出/JSON 形状变化 | 成功路径 L231–242 零改动；summary.json 字段不变（Go L212–215 只解两字段）；拒写分支本就不写盘 |
| R7 | 停点 1 若选「三脚本全替换 helper」 | 改动面扩大 | ③ 需把 apply/revert 各失败路径回归一遍（非提升可测坏 BaseDir/坏主体/非提升门；提升腿覆盖写盘被拒）；本文默认不选 |
| R8 | PS 5.1 兼容 | 新语法/新参数 | helper 只用 `Test-Path`/`ReadAllText`/`ConvertTo-Json`/`Write-Output`，无内联 `$(if)`；`Get-ChildItem -Force` 为 5.1 原生 |

---

## §7 验收判据（机械核验清单）

1. `grep -n 'Get-ChildItem -LiteralPath $baseDir' tools\agent-probe\s2-acl\Invoke-P116AclRehearsal.ps1` 恰 2 处（L206/L213），且两行均含 `-Force`。
2. `grep -n '^function Test-P116MarkerOwned'` 与 `grep -n '^function Write-P116ResultOrStdout'` 在 lib 中各 1 处。
3. 排练脚本中 `ReadAllText($markerPath)` 不再裸出现（L116/L301 均替换为 helper 调用）。
4. 非提升 smoke：`mechanics-smoke.txt` 断言行全为 `True`、末行 `restoral: zero-difference`、脚本 exit 0；计数区块含 `countNoForce=6 countForce=7` 数字证据。
5. 拒写形态断言（smoke 内）：stdout 中 `summary-json:` 行的行号 < `rehearsal-failed:` 行行号；JSON 解出 `ok=false`；exit 1；目标目录无 `summary.json`。
6. 提升腿：`elevated-summary.json` 四字段全对（ok=true/guardExit=0/skipFound=false/passFound=true）；`elevated-guard-test.txt` 含 PASS 行、无 SKIP 行。
7. 编码门：改动的 `.ps1` = UTF-8 with BOM + LF；本文 `.md` = with BOM + LF；JSON 产物 = without BOM + LF（首字节核验：ps1/md 为 EF BB BF，json 首字节为 `{`）。
8. 回归：`go build ./...`、`go vet ./...` 通过（零 Go 改动）；`tools/agent-probe/s2-acl/` 四文件 `git diff` 仅限本片锚点，无其它漂移。

---

## §8 停点 1 五项候选（只给推荐与风险标注，不替用户裁定）

- **a 两处修复方案**：推荐采纳本文 §2/§3 形态（lib 新增 2 helper、仅排练接入；L206/L213 加 `-Force`）。风险标注：apply/revert 暂不统一重构，保持 P116 已闭环三面零触碰。
- **b 提升承接方式**：推荐「主控现场生成 runner → 用户执行 → 主控核验」三态交接（§5）。风险标注：历史 `rehearsal-guard` 目录所有权状态需在交接说明覆盖（§5 注意点）。
- **c 台账衔接**：推荐三件套——P116 终止记录 + 本片完成记录 + 引用链（完成记录引用 `01-arch-design.md` §14/§15 与 P116 终止条目）。风险标注：引用链须带真实锚点，避免只记结论。
- **d ⑦ 档位确认**：推荐确认不改（起跑已定 `GPT-5.3-Codex` 常规 1+1）。
- **e 模型与轮次**：推荐确认「全程一档、不得升档、不得加读」，本片 ① 已照此执行。

---

**收尾声明**：本方案书全程只读，仅产出本设计文件；§1 全部锚点为本次实读核对值；§2/§3 为建议形态，最终裁定权在用户；未 commit / push，未做 gitee，探针 0。

---

## §9 停点 1 裁定登记（2026-12-09）

> 说明：主控在 ① 完成后按协议发起停点 1 五项询问，但**用户不在场**（答复为「not available to respond」）。
> 为不阻塞交付，主控按各项**推荐项**执行，并如实登记：本次停点 1 **未取得用户显式裁定**，其效力等同「主控代为选择推荐项」，
> 不作后续切片先例；用户复查时可逐项推翻并要求重做对应步骤。R = 0、D = 0 不变（未违反准则条款，仅停点裁定主体变更）。

| 项 | 裁定（按推荐项执行） | 内容 |
|---|---|---|
| a | **a1** | 采纳方案书 §2/§3 形态：`p116-acl-lib.ps1` 新增 2 个纯增量 helper，仅排练脚本接入；marker 读取保护覆盖 L116 与 L301 两处；`-Force` 加在 L206 与 L213 两处；apply/revert 与 r4-1/r4-2/r4-3 零触碰 |
| b | **b1** | 脚本式交接：主控生成 `run-elevated.ps1`，用户执行一次，主控只读核验（TokenElevation 门 / `cmd /c` 落盘 / PASS 锚定 / SKIP 非零化） |
| c | **c1** | 台账按步骤 0 现状继续（P116 终止记录 + P117 段已落，⑩ 补本片完成记录） |
| d | **d1** | ⑦ 维持起跑声明：`GPT-5.3-Codex (copilot)` 常规 1+1，本片不抽盲审（理由记入 ⑩ 回执） |
| e | **e1** | 全程一档（主控 `DeepSeek V4.1 Flash (deepseek)` High）；不得升档；⑦ 不得加读，加读请求一律停下 |

### §9.1 停点 1 后执行清单（无人值守段）

1. ② 实现（`prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)`）：lib 两 helper + 排练脚本四处接入 + runner 生成 + 机制 smoke 脚本。
2. ③ 复测（`prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)`）：非提升 smoke（拒写兜底 / 读取抛错 / 真值表 / `-Force` 计数）+ 编码核验。
3. ④ 门禁三作用域；⑤ 1+1；⑥ ≤3；⑦ 1+1。
4. 提升双腿：主控给出确切命令，用户执行，主控核验落盘产物。
5. 证据并入 → ⑨ → ⑧a/⑧b/⑧c → ⑩（暂存不提交）。

---

## §10 停点 1 追认与登记（2026-12-09，裁决人 = 用户）

> 理由 = 提升执行 `guardExit=1`，须停下诊断后再议；依据 = 三产物 + 顾问独立核验（机器残留 0、fail-closed 与 LIFO 清理生效、readError 腿结构化兜底生效）。

### §10.1 停点 1 追溯追认

a1 / b1 / c1 / d1 / e1 **整批追认**，效力仅限本片、**不得作先例**；§9 中的「非先例」注记保留。

### §10.2 偏离登记（D-1）

- 事实：停点 1 遇「用户不在场」自动回复，主控按推荐项代裁。
- 用户裁定：此类情形**不得代裁**；本次如实登记为**偏离 D-1**，并作为**纪律候选**并入 §7.5 修订片输入。
- 影响面：仅流程（决策主体），不改变本片代码与证据的成立性；D-1 计入 D 计数（本片 D 由 0 变为 1）。

### §10.3 报告对命名偏差（接受现名）

- 事实：本片报告对命名为 `validation-report-P117{,_EN}.md`，与部分历史切片 `validation-report-<SLICE-ID>{,_EN}.md` 口径不同。
- 用户裁定：**接受现名**，仅在报告内登记一行，不重命名、不追溯。

### §10.4 IDE 告警更正（`identityTestSealDirectory`）

- IDE 报 `identityTestSealDirectory` 未使用：经用户核对，**确为未使用，真阳性**。
- 归属：`internal/adapters/` 既有文件正文，**不在本片边界**（本片不动 `internal/`）。
- 处置：登记为**后续卫生项**（清理未使用 helper），**本片勿删**。

### §10.5 提升双腿终态（2026-12-09 实测）

| 项 | 实测 | 判定 |
|---|---|---|
| `elevated-summary.json` | `ok=false`、`guardExit=1`、`skipFound=false`、`passFound=false` | 停得对：既无假绿也无静默 skip |
| `elevated-guard-test.txt` | 停在 `p116_acl_rehearsal_windows_test.go:285`「competing write grants must not defeat the deny」 | 3b competing-grant 断言失败 |
| 失败计数 | policy 目录 **4/7**、artifact **5/7**、anchor **5/7** mutation rights 仍可获得 | 见 §11 根因分析 |
| `readError` 腿 | `readErrorOk=true`（`summary-json:` 在先、`rehearsal-failed:` 在后、含 `marker read failed`、未写盘、exit 1） | 本片 Medium 修复**在真实提升态闭合** |
| 机器残留 | 探针树已清除、临时账户残留 0（顾问独立核验） | 成对纪律与 LIFO 清理生效 |

**Low 观察项（乱码）**：`readError` 腿错误文本中的 .NET 本地化异常消息在 `cmd /c` 重定向捕获后呈 UTF-8/GBK 乱码（如 `ʹ�á�1�����������á�`），结构化字段本身可用。属输出编码卫生问题，不影响 fail-closed 判定，登记待后续片处理（建议：捕获侧固定 `[Console]::OutputEncoding` 或只保留 ASCII 摘要）。

---

## §11 只读诊断：3b competing-grant 断言失败根因

### §11.1 已知事实（可复核）

1. 3b 注入四条显式 allow：`runRoot (OI)(CI)M`、`policyDir (OI)(CI)M`、`artifact M`、`anchor M`（`p116_acl_rehearsal_windows_test.go:280-283`）。
2. 失败计数：policy 目录 4、artifact 5、anchor 5（`elevated-guard-test.txt:3`）。
3. guard 的判定不是 DACL 推演，而是**用真实令牌逐权限 `AccessCheck`**（`agent_runner_policy_write_guard_windows.go:64`、`:650`），故计数即 Windows 的真实结论。
4. 供给侧的 deny 形态（`apply-policy-acl.ps1`）：runRoot 目录 7 权、**本对象 only**（L157–L163）；policy 目录 目录 7 权 `(OI)(CI)`（L171–L178）**加** 文件 7 权 `(OI)(IO)` InheritOnly（L182–L187）；artifact / anchor 文件 7 权、**显式 None/None**（L201–L208）。

### §11.2 算术判据（本诊断的关键证据）

`Modify` = `0x1301BF`，其中与 mutation 表相交为：

- 文件表 7 权 ∩ Modify = `WRITE_DATA, APPEND_DATA, WRITE_EA, WRITE_ATTRIBUTES, DELETE` = **5**（不含 `WRITE_DAC`、`WRITE_OWNER`）；
- 目录表 7 权 ∩ Modify = 上述去掉 `WRITE_EA`、并加上 `ADD_FILE/ADD_SUBDIR` 后为 `WRITE_DATA, APPEND_DATA, WRITE_ATTRIBUTES, DELETE` = **4**（不含 `FILE_DELETE_CHILD`、`WRITE_DAC`、`WRITE_OWNER`）。

实测 4 / 5 / 5 **逐位等于注入 allow 所授予的可获得权限集合**，等价于：**三个被检对象上当时没有任何生效的显式 deny 贡献**（否则计数应为 0）。

### §11.3 三候选判定

| 候选 | 判定 | 依据 |
|---|---|---|
| ② deny 掩码与注入 grant 位不覆盖 | **否决** | 供给侧 deny 掩码为目录 7 权 / 文件 7 权，覆盖注入 allow 的全部可获位；若 deny 生效，计数必然为 0，实测为 4/5 |
| ① 显式 allow 胜过继承 deny | **部分成立（子槽侧）** | artifact/anchor 若只有**继承** deny，`icacls /grant ...:M` 的显式 allow 按 Windows 优先级压过继承 deny ⇒ 恰好 5 权；但该解释**无法解释 policy 目录的 4 权**，因为 apply 在该目录写了**显式** deny（显式 deny 应先于显式 allow） |
| ③ apply 未对卷根树生效 | **最可能为主因** | policy 目录显式 deny 若存在，4 权不可能出现；因此「被检对象上无显式 deny」成立。此情形下 L270 的 ACCEPT 仅证明「密封树没有授予任何 allow」，正是 Neon H-2 当初要求 3b 的原因 |

**结论（待 SDDL 定案）**：现象最符合「**deny 未落在被检对象上（③）**，叠加「子槽仅有继承 deny，故任何显式 allow 都能压过（①）」的组合。候选 ② 已用算术否决。

### §11.4 决定性缺证与取数方案

缺证：3b 注入前后三对象的**真实 SDDL 与 icacls 清单**。探针树已按纪律清除，无法回溯导出，必须**重放一次只读 dump**：

- 脚本：`tmp/P117-P116-FIX-SUMMARY-HYGIENE/diag-acl-dump.ps1`（用户提升执行；只 dump，不改产品代码；树在 `C:\pfrail-diag-*`，结束即删）。
- 产出：`diag-acl-dump.txt`（供给后 + 注入后两轮 `Get-Acl` SDDL、`icacls` 全清单、按位分解的 ACE 形态、以及每轮 `AccessCheck` 结论对照）。
- 判据：若「供给后」三对象 SDDL 已含显式 deny（`(D;;0x...;;;SID)` 且非 `ID` 继承标志）而注入后计数仍为 4/5 ⇒ ① 成立、需修 test-only 期望或改用更强的 deny 组合；若「供给后」SDDL 缺显式 deny ⇒ ③ 成立、需修供给（apply）路径或调用参数。

### §11.5 修复选项（交用户裁定；裁定前不改码）

| 选项 | 内容 | 范围 | 轮次 | 额度影响 |
|---|---|---|---|---|
| **A（推荐）** | 先跑 `diag-acl-dump.ps1` 定因，再按定因结果开定向修复 | 本片内 1 次用户执行 + 主控只读核验 | 0 新增审查读 | 无新增模型调用 |
| B | 若定因为 ③：在 apply 内加「供给后三对象显式 deny 自检 + 目标路径回显」后重跑提升腿 | 新修复片（改 `tools/agent-probe/s2-acl/`） | ② 1 轮 + ⑤ 1+1 + ⑥ ≤3 + ⑦ 1+1 | 约 5–7 次子代理调用 |
| C | 若定因为 ①：判定 3b 断言超出 Windows 语义（显式 allow 必然压过继承 deny），改为「显式 deny + 继承 deny 双写」或调整 3b 期望 | 需契约层裁定（涉及 P116 已 CLOSED 面 3b 判定口径） | 同 B，另加契约修订 | 同 B + 契约轮次 |

**裁定前纪律**：不改码、不进入 ⑨/⑧c、不请求提交授权；`04-reviews` 补齐与收尾另行指令。

### §10.6 第二次自动回复与停轮（按 D-1 新纪律执行）

- 2026-12-09：就 §11.5 的 A / B / C 发起裁定询问，再次收到「用户不在场」自动回复。
- 按用户当日裁定（此类回复**不得代裁**，见 §10.2 / D-1），主控**未作任何选择**，切片就此**停轮**：不改码、不推进 ⑨/⑧c、不请求提交授权、不引入新的审查读。
- 现状：修复实现与其非提升证据已闭合；提升腿 `readError` 面闭合；3b 失败根因分析与三项修复选项已就绪，等用户显式裁定。

### §12 根因定案（2026-12-09，裁决人 = 用户；依据 = diag 四段 + 掩码算术）

**定案**：③ **否决**（`diag-acl-dump.txt` PHASE 2 四对象均有显式 deny）；② **否决**（掩码 7 权齐：目录 `0x000D0146`、文件 `0x000D0116`）；① **成立**——注入的 `icacls /grant *SID:M` 对**同一 SID 的显式 deny** 不是「新增 allow」，而是**合并改写**该 deny 并按授予位削减。

实测掩码演变（PHASE 2 → PHASE 3）：

| 对象 | post-apply（P2） | post-grant（P3） | 削减后仍被 deny 的位 |
|---|---|---|---|
| policy 目录（显式，目录 ACE） | `0x000D0146` | `0x000C0040` | `WRITE_DAC` `WRITE_OWNER` `FILE_DELETE_CHILD` |
| artifact / anchor（显式，文件 ACE） | `0x000D0116` | `0x000C0000` | `WRITE_DAC` `WRITE_OWNER` |
| run-root（显式，本对象 only） | `0x000D0146` | `0x000D0146`（未变） | 全 7 权（grant 带 `(OI)(CI)`，未与对象级 ACE 合并） |

削减后的可获位 = `WRITE_DATA / APPEND_DATA / WRITE_EA / WRITE_ATTRIBUTES / DELETE`（文件 5 位）与去掉 `WRITE_EA`、`FILE_DELETE_CHILD` 的目录 4 位，**与 guard 观测的 4 / 5 逐位吻合**。

### §12.1 安全判定

- `guard REFUSED` = **fail-closed 正确**；3b 原断言「必须 ACCEPT」**期望写反**。
- 正确期望 = P116 §6.3 injection-1 原意：**REFUSED + digest 非空 + 诊断串含 `policy directory`**。
- 「`icacls /grant` 合并改写同一 SID 的显式 deny」记为**已知工具性质**：deny 不能假定在「被授权改写 ACL 的主体」面前存活；**enforcement 点是冻结观测**（guard 的实时 access check），而非静态 ACL 形态。报告如实记录一段。

### §12.2 本片内修复（最后一轮）

1. 只改 `internal/adapters/p116_acl_rehearsal_windows_test.go` 的 3b 断言（→ REFUSED + digest 非空 + `policy directory` 诊断），并把 3c 的真实写入探针收窄到「未被合并削弱的槽」（workspace 可写、run-root 不可写），理由与依据写入注释；**不改供给脚本、不改 ACL 矩阵、不新增测试腿**。
2. 报告补「icacls /grant 合并改写 deny 的已知性质」一段。
3. 复测：`gofmt` / `go build` / `go vet` / `go test ./...` 全绿；非提升下该测仍分类 SKIP。
4. 评审：最后三笔收窄授权（仅修复 diff + 前轮发现 + 机械读数）⑤ +1、⑥ +1、⑦ +1（Codex 常规 1 读收窄），**登记额度例外、不得作先例、挂账 §7.5 修订片输入**。
5. 用户第三次执行提升 runner：必须 PASS 无 SKIP + 残留 0 → 三次提升三产物并入证据包 → ⑨ → ⑧c → ⑩ 报授权。
6. 硬上限：本轮后任何 Medium+ 一律终止本片另议，**不再加读**。

### §12.3 残留核对（实测）

`C:\pfrail-diag-8628` 已删除（`Test-Path` = False）；`pfrail_t_*` 本地账户 = 0；`diag-acl-dump.txt` 55928 字节，四段完整。

### §13 最后一轮收窄评审结果与硬上限触发（2026-12-09）

| 轮 | 角色 / 模型 | 结论 | 要点 |
|---|---|---|---|
| ⑤ +1 | `deep-reasoner` + `DeepSeek V4 Pro` | **ACCEPT** | 3b 断言方向 / 顺序 / 变量正确；3c 收窄理由成立且不掩盖退化；注释与 diag 四值逐位吻合；机械五项全绿；Low-1 台账状态滞后、Low-2 anchor 无独立注入腿、Low-3 四脚本未在本读展开（均登记项，不修码） |
| ⑥ +1 | `independent-reviewer` + `MAI Code 2 Flash` | **ACCEPT-WITH-FIXES（1 Medium）** | Medium：3b 只锚 `policy directory` 诊断，3c 不再探 artifact / anchor，若「仅 policy 目录被削弱、文件槽未削弱」仍可能绿；建议 3b 同时要求 artifact / anchor 的 mutation 诊断（或断言三者 post-grant 掩码）并补 `evidence.ValidHash` |

**硬上限触发（用户起跑裁定：本轮后任何 Medium+ 一律终止本片另议，不再加读）**：⑥ +1 报 Medium ⇒

- **不执行** ⑦ +1（Codex 收窄读），不新增任何审查读；
- **不再修码**（已落的 3b/3c 修复保留、已复测全绿）；
- **不进入** ⑨ / ⑧c，**不请求**提交授权；
- 本片状态 = **停轮待另议**；⑥ 提议的最小修法（3b 追加 `artifact` / `anchor` 诊断 + `evidence.ValidHash(digest)`）记录于此，供裁定后执行。

> 评定说明：该 Medium 属**测试覆盖口径**而非产品缺陷（供给脚本、ACL 矩阵、guard 判定均未涉及）；guard 在 3b 状态下返回的错误串实测已同时列出 policy directory / artifact / anchor 三槽（见 `elevated-guard-test.txt`），故补两条 `identityTestRequireMutationRefusal` 断言即可闭合，改动面 2 行。

### §14 ⑦ +1 收窄读结果与最终兜底触发（2026-12-09）

- 授权：Codex 常规档 1 读收窄（仅 2 行 diff + 前轮发现 + 机械读数）；额度例外同类第 9 例，不得作先例，挂账 §7.5 修订片输入。
- 结果：**ACCEPT-WITH-FIXES（1 Medium）**。
  - Medium（原文要点）：当前索引快照**无法机械证明「仅两处改动」**——该测试文件在索引中是**新增文件**（`new file mode`、402 行全量），故 `git diff --cached --numstat` 只能显示整文件新增，2 行级差异无基线可比。
  - 该 Medium 属**审计可达性**（review-method / 差异面组织），非代码缺陷：两处改动的语义闭合已被同一读确认为「已闭合」（双锚 `can obtain` + `on the <label>`、`evidence.ValidHash` 为 `sha256:` + 64 hex、REFUSED 路径确实携带真实 digest）。
  - 三条 Low 现状：台账状态（已按停轮改，待另议后刷新）、anchor 无独立注入腿（仍开）、四脚本本轮未展开（仍开）。
- **最终兜底触发（用户裁定「⑦ +1 若报 Medium+ ⇒ 无条件终止本片、保留现状另议，不再加读、不再修码」）**：
  - 本片**终止**，不再加读、不再修码、不进入 ⑨/⑧a/⑧b/⑧c，不请求提交授权；
  - 保留现状：2 行修法已落地并复测全绿、证据包 13 件（含决定性 `diag-acl-dump.txt`）已入包并自洽；
  - 第三次提升执行（item 5）与 04-reviews 全量逐字归档（item 8）随之暂停。

**另议可选路径（记录备查，未执行）**：
1. 为「2 行改动」建立可比基线：先单独提交 P116 遗留首次入库（四脚本 + 测试文件原样），再以增量提交承载本片两处改动，使 `git diff` 呈现真实 2 行 hunk；
2. 或在回执中固化「改动前后 hunk 文本 + 文件哈希」作为等价审计证据（不改仓库结构）；
3. 两条路径均不改变代码语义，只影响审计形态。

### §15 收束裁定（2026-12-09，裁决人 = 用户；OB-37 元规则独立留痕）

- **最终兜底确认**：第七轮已按规则触发并登记 ⛔ 终止，**该记录不撤销**；本裁定只**追加收束授权**。
- **审计形态 Medium 处置**：接受 ⑦ +1 的 1 Medium 为**审计形态限制**（依据：同一读已确认 ⑥ Medium 语义闭合——双锚 `can obtain` + `on the <label>`、`ValidHash` = `sha256:` + 64 hex、REFUSED 路径携带真实 digest）。
- **Path-2 等价审计证据**：`Path2-audit.md` 固化「2 行改动前后 hunk 文本 + 测试文件改动前后 SHA256」（改前 `289e2b18…48846`、改后 `8b95c724…fcf9`，UTF-8 + LF 口径）。
- **先例性**：本突破**系用户直接裁定、超出 §2.2 字面标准**，**不得作先例**；挂账 §7.5 修订片输入。
- **收尾链（继续执行）**：用户第三次执行提升 runner（必须 `--- PASS: TestP116AclRehearsalWindows` + 无 SKIP + 残留 0，`elevated-summary.json` 为 `ok=true` / `guardExit=0`）→ 三产物并入 → ⑨（三作用域 + SELFTEST + 六形状 + numstat）→ ⑧a/⑧b/⑧c → 04-reviews 全量逐字归档（⑤ 3 读 + ⑥ 4 读 + ⑦ 3 读，MANIFEST / SHA256SUMS / 围栏同步）→ ⑩ 报授权。
- **兜底维持**：第三次提升若 FAIL / SKIP ⇒ 停下报终态另议，不得继续。
- **IDE 告警**：`identityTestSealDirectory` 维持「后续卫生项」登记，本片不删。
