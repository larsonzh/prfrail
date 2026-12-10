# P118 ⑤ 第 2 读（复审确认）

**ACCEPT**

**FINDINGS：NONE（无新增 Medium/High；无新假绿、无 P116/P117 已闭面回归）**

## 1. 文件未改动确认 ✓
- `git status --porcelain`：工作区未暂存列仅 `AM tools/agent-probe/s2-acl/revert-policy-acl.ps1`（即该文件 M）；其余条目均为 P117 收尾期已暂存内容（`docs/t027` 两件 M、P117 证据包 A），非本片新增。
- `git diff --numstat`：仍为 **61 / 9**，与第 1 读一致。

## 2. 四条 Low 复核（点到行号）
| 项 | 判定 | 行号证据 |
|---|---|---|
| F1 object-added 不可达 | **仍开**（成立） | 裁决循环只遍历 `$baseline.objects`：`object-missing` revert:139、`existence-changed` :144、`explicit-dacl-changed` :159，无 object-added 分支；Compare 的 object-added（lib:618-632）只经 `snapshot\|`（revert:183）进 rawDiffLines。存在性 + 显式 DACL（`P` 保护位 lib:233-234、`D:` 空拼写 lib:237-242）口径齐备 |
| F2 双 Get-Acl TOCTOU 仅影响注释 | **仍开**（成立） | 第一次 `Get-Acl` revert:153（inheritedCount 注解）+ 第二次 lib:227（显式实读）；漂移只污染 `inherited-aces=N` 注记，不参与裁决。双拼写齐备：`raw-sddl-differs` revert:173、`comparable-sddl-differs (informational)` :176、`snapshot\|` :183 |
| F3 PS5.1 单元素数组 JSON 形态 | **仍开**（登记口径维持；本次实测未复现） | revert:199-200 `.ToArray()`。PS 5.1.26100.9711 实测：单元素经 `.ToArray()` 在嵌套属性与顶层两条路径均输出数组形态（`{"diffLines":["x"]}`），机制未在现行代码路径复现，风险面收窄；旧坑类、非本片引入亦未修 |
| F4 继承面降级为已裁定口径 | **仍开**（属停点 1 a1 用户裁定，非缺陷） | 身份门全在：`Assert-P116Admin` revert:38、run-root 围栏 :58-70、Compare 的 runRoot/subject 抛错门 lib:582-586（revert:123 调用保留）；降级面仅完整 SDDL 差异进 rawDiffLines |

## 3. 机械读数复核 ✓
- PS5.1 `Parser::ParseFile`：revert 0 错误、lib 0 错误。
- 非提升运行：**exit 1** + 文案 `P116 requires an elevated administrator token (TokenElevation)…`（与 `nonElevated-revert.txt` 一致；提升门先于任何读盘/写盘）。
- `go build ./...` = 0、`go vet ./...` = 0；`go test -run TestP116AclRehearsalWindows -count=1` → `--- SKIP`（分类无漂移）。
- 门禁：tree **TOTAL_FAIL=0**、ci **TOTAL_FAIL=0**。
- **如实补报**：index 作用域 **TOTAL_FAIL=1**（G5(f) 索引卫生：`AM revert-policy-acl.ps1`）。第 1 读要求集仅列 tree/ci；该红 = 索引内 P117 时代旧版 + P118 未暂存改动的 AM 卫生态，第 1 读时即已存在（非本读新增）、非代码缺陷，⑧a 精确暂存后即消。
- `git diff --check` 空；`.ps1` 首三字节 `EF BB BF`（UTF-8 带 BOM）、CR=0（纯 LF）。

## 4. 假绿 / 回归排查 ✓
- 测试断言面（test:348-400）步骤 5/5b/6 只锚 exit 0；步骤 6 锚 `Ok && FailureLines==0 && DiffLines==0`，**不约束 rawDiffLines** ⇒ 信息性继承差异不会打红测试。
- 3b/5/5b 注入均为显式 ACE（`/remove:d` + `/grant`）落在显式面：未被恢复会被 `explicit-dacl-changed` 捕获，恢复循环（revert:85-96，单遍父先子后，未动）写回基线显式 DACL ⇒ 无假绿路径。
- P116 面（供给/拒绝矩阵/守卫腿）与 P117 面（marker 保护、`-Force`、summary-json 兜底）均在 lib 与 test 文件，本片未触（未暂存 diff 仅 revert 一文件）。
- 快照 `dacl`（lib:478）与裁决重读（revert:157）共用同一 `Get-P116ExplicitDaclSddl` 渲染源 ⇒ 同口径字符串比较成立。

本轮未做任何文件修改、未 commit/push、探针 0。
