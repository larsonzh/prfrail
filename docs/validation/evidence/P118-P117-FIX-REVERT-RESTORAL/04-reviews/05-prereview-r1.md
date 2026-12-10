# P118 `P117-FIX-REVERT-RESTORAL` ⑤ 预审第 1 读——审查报告

审查对象：`tools/agent-probe/s2-acl/revert-policy-acl.ps1`（本片唯一改动，工作区 61+/9-，未暂存）。
依据：方案书 `tmp/P118-P117-FIX-REVERT-RESTORAL/01-fix-design.md` + 用户停点 1 裁定 a1 + a2（H-1）。
引用约定：`revert:行号` = 改动后 revert 脚本；`lib:行号` = `p116-acl-lib.ps1`（本片未改）。

---

## 一、逐条核实

### 1. 判定口径 ✅ 成立
- 新裁决循环（`revert:130-161`）逐槽比较**存在性 + 显式 DACL 字符串全等**：`object-missing`（139）/`existence-changed`（144）/`explicit-dacl-changed`（159）。
- `Get-P116ExplicitDaclSddl`（`lib:219-242`）确实把两者带进比较：
  - **保护位 P**：`lib:233-234` `AreAccessRulesProtected` ⇒ `SetAccessRuleProtection($true,$false)` ⇒ 渲染 SDDL 带 `P`；
  - **`D:` 空拼写**：`lib:241` 空渲染返回 `'D:'`；
  - 显式口径：`lib:230` `GetAccessRules($true,$false,…)` 只取显式 ACE。
- 基线侧同源渲染：`lib:478` `slot.dacl = Get-P116ExplicitDaclSddl …`（apply 基线记录与 revert 重读用同一函数，双侧口径自洽）。
- **不会再因继承 ACE 差异误判**：显式 DACL 不含 ID ACE，`revert:157` 重读 vs `$baseSlot.dacl` 全等判绿。

### 2. 降级完整性 ✅ 成立
- raw 拼写：`revert:173` `raw-sddl-differs`（不剥 AI，保留）。
- AI 归一化拼写：`revert:176` `comparable-sddl-differs (informational)`（本片新增）。
- 原始差异：`revert:183` `snapshot|` 前缀把 `Compare-P116Snapshot` 返回值（`lib:612-616` 的 `sddl-changed` 等）合并进 `rawDifferences`。
- `diffLines` 只含裁决差异：`revert:199` `$differences.ToArray()`（仅 139/144/159 三种）。✅

### 3. 身份门 ✅ 仍生效、未绕过
- 调用点保留：`revert:123` `Compare-P116Snapshot -Baseline $baseline -Current $current`；函数内身份门 `lib:582`（run-root 不等 ⇒ throw）、`lib:585`（subjectSid 不等 ⇒ throw）⇒ 抛错走 catch（216）⇒ exit 1。未被绕过。
- 另有前置信卫：run-root 比对（`revert:45-48`）、槽路径逃逸校验（`revert:65-80`）、subject 解析比对（`revert:51-57`）均未动。
- 注：新显式裁决循环自身不做身份校验，但身份门在 `revert:123` 先执行、且 `revert:134-161` 仅在同构快照（112-118 由 baseline 路径构造）上运行——不存在跨树对比路径。

### 4. ok 语义与产物格式 ✅ 不变
- 成功：`revert:187` `restoral: zero-difference`，写盘 `revert:190`（`$diffText + "`n"`），exit 0（211）。
- 失败：`revert:189` failureLines 逐行 `<role>: <reason>` join，exit 1（209）；catch 路径 `revert-failed:` + exit 1（216-226）。
- JSON 键（ok/subjectSid/runRoot/baselinePath/diffLines/rawDiffLines/failureLines/steps/error）不变（`revert:193-204`）。Go 侧 `p116RevertResult`（`p116_acl_rehearsal_windows_test.go:56-62`）只声明 ok/diffLines/failureLines/error，多余键 `rawDiffLines` 被 `json.Unmarshal` 忽略；成功路径三数组均为空数组 ⇒ 可解，且测试 `:399-400` `len(DiffLines)==0` 满足。

### 5. 幂等与副作用 ✅ 无新增写
- 新增代码只有 Get-Acl **读**（计数 1 次 + 渲染 1 次，`revert:152-157`），无任何额外 ACL 写；恢复仍单遍、每槽一次 `Invoke-P116RestoreDacl`（97）。幂等：二次 revert 写同显式 DACL ⇒ 重物化同继承集 ⇒ 显式裁决仍零差异（R1 缓解成立）。
- `inherited-aces=-1` **不掩盖**：152-156 的 try/catch 只包计数；157 行渲染用的 Get-Acl 无保护，失败即抛 ⇒ catch ⇒ exit 1（fail-closed）。计数与渲染是两次独立 Get-Acl，中间 TOCTOU 与既有威胁模型一致（见 F2）。
- control 槽：`revert:83` 恢复循环继续跳过（不写），但裁决循环（134-161）**无** control 特判 ⇒ 参与显式判定（`Get-P116ExplicitDaclSddl` 比对）。与方案书「跳过恢复但参与判定」一致，且属 fail-closed（外部动 control ACL 会被检出）。

### 6. 边界 ✅ 未越界
- `git status --porcelain`：本片唯一工作区改动 = `revert-policy-acl.ps1`（M，未暂存；暂存区 25 项为 P117 交付遗留，非本片）；`git diff --numstat`（工作区）仅 `61 9 revert-policy-acl.ps1`。
- apply / lib / internal（含 `p116_acl_rehearsal_windows_test.go`）/ baseline schema：diff 为空。§8 判据 1/2/3/4 全部满足：`Invoke-P116RestoreDacl` 调用点保留且无新增参数（97）；恢复循环区段（82-100）无 diff；lib 的 deny/allow 规则区零改动。

### 7. 机械读数 ✅ 全绿
| 项 | 实测 | 判定 |
|---|---|---|
| PS5.1 `Parser::ParseFile`（lib + revert） | `LIB_ERR=0` / `REV_ERR=0` | ✅ |
| 非提升运行 | `REV_EXIT=1` + `revert-failed: P116 requires an elevated administrator token (TokenElevation)…`；`Assert-P116Admin`（38）先于 baseline 读取（41+）与任何写 | ✅ |
| `go build ./...` / `go vet ./...` | `BUILD=0` / `VET=0` | ✅ |
| `go test ./...` | 无 `FAIL` | ✅ |
| `TestP116AclRehearsalWindows`（非提升） | `--- SKIP`（分类正确） | ✅ |
| tree / ci 门禁 | 均 `TOTAL_FAIL=0` | ✅ |
| 编码 | 首 3 字节 `EF BB BF`、CR=0、`git diff --check` 空 | ✅ |

---

## 二、FINDINGS

- **[Low] F1 object-added 不再判失败**：新裁决循环只遍历 `$baseline.objects`（`revert:134`），无「current 有、baseline 无」检查；`Compare-P116Snapshot` 的 object-added 分支结果经 `revert:183` 仅进 `rawDiffLines`。**但构造层面不可达**：current 槽集由 baseline 路径同构构造（`revert:112-118`），槽集恒等；异常 baseline（如重复 workspace 槽）反触发 object-missing ⇒ fail-closed。修法：不需改码，可在 134 行附近注释登记该不可达性论证。
- **[Low] F2 计数与渲染两次 Get-Acl 间存在 TOCTOU**：`inherited-aces` 计数（152-156）与显式渲染（157）非原子；对象若在两次读间被替换，注释数与比较对象可能不一致——但不影响裁决（渲染失败即抛），与既有威胁模型一致，仅证据注释可能失准。
- **[Low] F3 ConvertTo-Json 单元素数组坑（失败路径 JSON 形态）**：PS5.1 下单元素数组字段（`diffLines`/`failureLines`/`rawDiffLines`，199-201）会序列化为非数组。影响面：失败路径 exit 1 时 Go 侧先 Fatalf 不读 JSON（`test:396`）；rehearsal 用 `@($revertResult.failureLines).Count` 包装（`Invoke-P116AclRehearsal.ps1:165`）fail-closed 正确。成功路径空数组输出 `[]`。旧代码同坑，本片无恶化。
- **[Low/确认] F4 继承面差异降级后的语义边界（口径变更固有后果，已声明）**：树外祖先（卷根等）在基线后、revert 前的 ACL 漂移不再判失败。兜底链完整：apply 前后 ancestor-no-deny 检查（本片未动）、守卫腿真实令牌有效权限验证（revert 前）、`rawDiffLines` 双拼写记录供人审（R6）。系用户已裁定口径（a1），非意外。

无 Medium/High。

---

## 三、结论

**ACCEPT**（4 项 Low 登记，不阻断；F1 有不可达性论证，F2/F3 无功能影响，F4 为已裁定口径）。

## 四、假绿风险问答

**新判定是否会漏掉真实回退失败（假绿）？——否，在「apply 可逆范围」内不漏。**

依据：
1. **显式面全覆盖**：apply 只写显式 ACE；其精确逆 = 显式 DACL 复位，被逐槽字符串全等验证（含 `P` 保护位、`D:` 空拼写）。任何恢复写失败 ⇒ Set-Acl 抛 ⇒ catch exit 1；静默部分失败 ⇒ `explicit-dacl-changed`；对象漂移 ⇒ `existence-changed`/`object-missing`。无一绿路径。
2. **传递闭包**：继承重物化的输入 = 父链显式状态，而每个父槽（run-root/policy-directory）自身也被同一显式+保护位裁决验证 ⇒ 父链显式态与基线时刻一致 ⇒ 子槽继承重物化输入一致。
3. **口径边界的唯一例外是设计意图而非漏检**：「完整 SDDL 字节复原」的证明被有意放弃（seal 前陈旧 ID ACE 不可复现，属 P118 根因）；该面差异全部保留在 `rawDiffLines` 双拼写中，且其有效权限后果由守卫腿（真实受限令牌、revert 前执行）与 ancestor 检查兜底。
4. 唯一残余暴露面 = 树外祖先在 revert 前被外部篡改（F4），不属于 revert 的可逆对象，rawDiffLines 会记录、供人审。

---

**其余说明**：本片未做第四次提升（§6 五项证据待用户执行后另核）；未 commit / push；探针 0；审查期间产生的临时目录 `tmp/P118-P117-FIX-REVERT-RESTORAL/rev-nonelev` 已删除并回读确认不存在。
