# P117 Path-2 等价审计证据（2 行改动）

- 目的：⑦ +1 的 Medium 指「索引快照无法机械证明『仅两处改动』」——该测试文件在索引中是**新增文件**，`git diff --cached` 只能显示整文件新增。本文件按用户裁定的 **Path-2** 固化改动前后文本与哈希，作为等价审计证据。
- 口径：文本按 UTF-8 + LF 规范化后取 SHA256（仓库 `.go` 约定为无 BOM + LF）；「改前」= ⑥ +1 收窄整改后的版本（3b 已反转为 REFUSED，但 digest 检查仍为「非空」、且只锚 `policy directory`）。

## 1 文件级哈希

| 版本 | SHA256 |
|---|---|
| 改前（3b 反转后、2 行修法前） | `289e2b1875455f674688cf14832cc55eb2ce5f43bb295a9f6c12c2dbcdd48846` |
| 改后（当前，含 2 行修法） | `8b95c7244fd2abb6c53e365fb0c7fc9d5c7faa658aff44079dea36fa11f2fcf9` |

## 2 改动前后 hunk 文本（唯一变更区）

### 2.1 改前

```go
	if grantDigest == "" {
		t.Fatal("a refusal must still carry the observation digest")
	}
	identityTestRequireMutationRefusal(t, grantErr, "policy directory")
```

### 2.2 改后

```go
	if !evidence.ValidHash(grantDigest) {
		t.Fatalf("a refusal must still carry a valid observation digest, got %q", grantDigest)
	}
	identityTestRequireMutationRefusal(t, grantErr, "policy directory")
	identityTestRequireMutationRefusal(t, grantErr, "artifact")
	identityTestRequireMutationRefusal(t, grantErr, "anchor")
```

### 2.3 统一差异（unified）

```diff
 	identityTestRequireMutationRefusal(t, grantErr, "policy directory")
-	if grantDigest == "" {
-		t.Fatal("a refusal must still carry the observation digest")
-	}
-
-	identityTestRequireMutationRefusal(t, grantErr, "policy directory")
+	if !evidence.ValidHash(grantDigest) {
+		t.Fatalf("a refusal must still carry a valid observation digest, got %q", grantDigest)
+	}
+	identityTestRequireMutationRefusal(t, grantErr, "policy directory")
+	identityTestRequireMutationRefusal(t, grantErr, "artifact")
+	identityTestRequireMutationRefusal(t, grantErr, "anchor")
```

> 说明：diff 块保留上下文行以便人工比对；实际变更 = ① `grantDigest` 检查由非空升级为 `evidence.ValidHash`；② 追加 `artifact` / `anchor` 两条 mutation 拒绝断言。除此之外该文件无其它改动（可用上表两版哈希与本节文本自证）。
