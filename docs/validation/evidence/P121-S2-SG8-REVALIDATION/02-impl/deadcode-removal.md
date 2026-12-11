# P121 · S2-SG8-REVALIDATION · ② 实现者交付（死代码删除）

- 切片：`P121-S2-SG8-REVALIDATION`
- 角色：② prfrail-implementer（`DeepSeek V4.1 Flash`）
- 依据：P115 遗留件；全包零调用；用户 2026-12-11 裁定必改
- 纪律：未改动其它文件；未执行任何 git 写操作；未运行网络探针

## §1 改动范围声明（§11.3 形态）

| 序 | 文件（仓库相对路径） | 操作 | 区间（改前行号） | 内容 |
|----|----------------------|------|------------------|------|
| 1 | `internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go` | 删除 | 227–244 | 文档注释 4 行 + `func identityTestSealDirectory` 全函数（14 行） |
| 2 | 同上 | 删除 | 245 | 该函数与下一段注释之间的 1 个空行 |

合计删除 **19 行**（999 LF → 980 LF），**0 行新增、0 处修改**；字节数 47875 → 46969（−906 bytes）。
仓库内无第二处改动；`docs/**` 正文、`schemas/**`、fixtures 均未触碰（本删除不涉及协议语义）。

## §2 固化 hunk

### §2.1 改前文本块（HEAD 版本，行 224–246）

```
	return policy, policyID, parent, parentID
}

// identityTestSealDirectory removes inheritance and leaves only Administrators and
// SYSTEM full control plus a read-only grant for the OPERATOR SID. The operator has
// to keep read access because the observation opens every component of the name
// chain, but it must not hold ONE mutation right on the object.
func identityTestSealDirectory(t *testing.T, path, callerSID string) {
	t.Helper()
	identityTestRunICACLS(t, path,
		"/inheritance:r",
		"/grant:r",
		"*"+identityTestBuiltinAdministratorsSS+":(OI)(CI)F",
		"*"+identityTestBuiltinSystemSID+":(OI)(CI)F",
		"*"+callerSID+":(OI)(CI)RX",
	)
	// The inheritance state is restored before t.TempDir's own cleanup runs (LIFO),
	// so the temporary directory stays removable. T-4: a failed reset is reported,
	// never swallowed - a swallowed failure leaves an unremovable tree behind.
	t.Cleanup(func() { identityTestCleanupResetACL(t, path) })
}

// identityTestSealDirectoryForDedicatedSubject seals one level of a probe tree so a
```

### §2.2 改后文本块（行 224–227）

```
	return policy, policyID, parent, parentID
}

// identityTestSealDirectoryForDedicatedSubject seals one level of a probe tree so a
```

### §2.3 统一差异（`git diff --no-index --unified=4`，pre=HEAD blob，post=改后磁盘）

差异仅含删除行，`+` 行数为 0；`index 6298a15..24767fa`。

```diff
--- pre.go
+++ post.go
@@ -223,27 +223,8 @@ func identityTestBoundDomain(t *testing.T, directory string) (*evidence.BoundDir
 	t.Cleanup(func() { _ = parent.Close() })
 	return policy, policyID, parent, parentID
 }
 
-// identityTestSealDirectory removes inheritance and leaves only Administrators and
-// SYSTEM full control plus a read-only grant for the OPERATOR SID. The operator has
-// to keep read access because the observation opens every component of the name
-// chain, but it must not hold ONE mutation right on the object.
-func identityTestSealDirectory(t *testing.T, path, callerSID string) {
-	t.Helper()
-	identityTestRunICACLS(t, path,
-		"/inheritance:r",
-		"/grant:r",
-		"*"+identityTestBuiltinAdministratorsSS+":(OI)(CI)F",
-		"*"+identityTestBuiltinSystemSID+":(OI)(CI)F",
-		"*"+callerSID+":(OI)(CI)RX",
-	)
-	// The inheritance state is restored before t.TempDir's own cleanup runs (LIFO),
-	// so the temporary directory stays removable. T-4: a failed reset is reported,
-	// never swallowed - a swallowed failure leaves an unremovable tree behind.
-	t.Cleanup(func() { identityTestCleanupResetACL(t, path) })
-}
-
 // identityTestSealDirectoryForDedicatedSubject seals one level of a probe tree so a
 // DEDICATED account can read but not write it: Administrators and SYSTEM keep full
 // control, Everyone keeps read, and the OPERATOR keeps full control by name (it
 // owns the tree and has to be able to reset the ACL at cleanup). The account is a
```

字节核对：pre.go 与 HEAD blob 逐字节一致（SHA256 = 改前 SHA256），故上表行号即改前行号。

## §3 改前 / 改后 SHA256

口径：`docs/CODING_CONVENTIONS.md` §1（`.go` = UTF-8 **without BOM** + LF）。
归一化 = 去 BOM（无）+ CRLF→LF（实测 0 个 CR），故**归一化哈希等于原始字节哈希**（等价已实测，见下）。
算法：SHA-256；路径：`internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go`。

| 阶段 | SHA256（完整） | 字节数 | BOM | CR 数 | LF 数 |
|------|----------------|--------|-----|-------|-------|
| 改前 | `281DDD24B8C3E8DE9A7B27ADE9B7F485015DF01120648A30894FD28BA12EB237` | 47875 | False | 0 | 999 |
| 改后 | `9B41DF1C99D40A63129FBDAB596A21A8A9A7E177744052784655FC03DA39A355` | 46969 | False | 0 | 980 |

前缀对照：改前 `281DDD24B8C3E8DE` / 改后 `9B41DF1C99D40A63`。

## §4 验证结果照录（Windows 本机，Go 1.22+ 工具链）

1. `gofmt -l internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go`
   → 输出为空：`GOFMT_OUTPUT=[]`
2. `go build ./...` → `BUILD_EXIT=0`；`go vet ./...` → `VET_EXIT=0`
3. `go test ./...` → `TEST_EXIT=0`，`OK_PKG_COUNT=15`，`FAIL_COUNT=0`；各包摘要：
   - `ok internal/adapters 46.533s`（本文件所在包）
   - `ok internal/console 18.075s`、`ok internal/release 8.548s`
   - `ok examples/whois-shadow`、`ok internal/applier`、`ok internal/chain`、`ok internal/evidence`、
     `ok internal/gates`、`ok internal/guard`、`ok internal/repair`、`ok internal/snapshot`、
     `ok internal/taskdef`、`ok internal/tickets`、`ok tools/agent-probe/enforcement-proxy`、`ok tools/agent-stub`
   - `no test files`：`cmd/prfrail`、`cmd/prfrail-release`、`tools/agent-probe/supervisor`、`tools/b4-e2e`
4. 对向 GOOS 复核（§13.1.6）：`$env:GOOS='linux'; go vet ./...; Remove-Item Env:\GOOS`
   → `LINUX_VET_EXIT=0`（`_windows_test.go` 构建约束排除，linux 面不编译该文件，零波及）
5. 零调用残留：`\bidentityTestSealDirectory\b`（词边界，排除 `...ForDedicatedSubject` / `...ForManagedSubject`）
   → `RESIDUE_COUNT=0`（`internal/adapters/*.go`）、`REPO_WIDE_RESIDUE=0`（递归全部 `.go`）

## §5 保留面核对（改后行号）

| 保留对象 | 改后行号 | 首行引用 | 仍被使用 |
|----------|----------|----------|----------|
| `identityTestSealDirectoryForDedicatedSubject` | 232 | `func identityTestSealDirectoryForDedicatedSubject(t *testing.T, path, operatorSID string) {` | 是（A1 测试调用） |
| `identityTestRunICACLS` | 199 | `func identityTestRunICACLS(t *testing.T, args ...string) {` | 是（多处共用） |
| `identityTestCleanupResetACL` | 273 | `func identityTestCleanupResetACL(t *testing.T, path string) {` | 是（多处共用） |
| `identityTestBuiltinAdministratorsSS` | 56 | `identityTestBuiltinAdministratorsSS = "S-1-5-32-544"` | 是（保留函数引用） |
| `identityTestBuiltinSystemSID` | 57 | `identityTestBuiltinSystemSID        = "S-1-5-18"` | 是（238 / 386 / 932 行引用） |

文件其余字节逐一不变：仅上述 19 行删除，语义面（A1 密封路径、观察、拒绝断言）未改动。

IMPLEMENT: DONE
