# P101 DIRECTIVE-OB53-OB135-SWEEP — 实现报告（② 实现者）

- 仓库根：`d:\LZProjects\prfrail`
- 切片：P101 `DIRECTIVE-OB53-OB135-SWEEP`（治理片 `[SLICE]`，M 档）
- 执行日期：2026-11-29
- 范围纪律：严格按 ⑩ 派单的变更 1–8 执行，未扩范围；未执行 `git commit` / `git push`。
- 编码：`.md` = UTF-8 with BOM + LF；`.go` = UTF-8 without BOM + LF（机械核验见 §4.6）。

## 1. 改动清单（文件 / 落点 / numstat）

| # | 文件 | 落点 | 改动性质 | numstat（+ / -） |
|---|---|---|---|---|
| 1 | `docs/DELIVERY_DIRECTIVE.md` | 版本行 :3；§2.4 新增禁令段 :368（前空行 :367）；§0.3 新增 `| v1.86 |` 行 :133；OB-53 末列 :1176；OB-135 末列 :1258；附录 C 新增 C.0bg :2615–2628 | 修订 | 20 / 3 |
| 2 | `docs/DELIVERY_DIRECTIVE_EN.md` | 版本行 :3；§2.4 新增禁令段 :368；§0.3 新增 `| v1.86 |` 行 :133；OB-53 末列 :1176；OB-135 末列 :1258；附录 C 新增 C.0bg :2615–2628 | 修订（镜像） | 20 / 3 |
| 3 | `docs/CONTRACTS.md` | `:222` 段内，`计算独立配置摘要；` 之后紧接插入 | 修订（契约先行） | 1 / 1 |
| 4 | `docs/CONTRACTS_EN.md` | `:216` 段内，`proofrail:ai-provider-profile:1\n` 摘要句之后紧接插入 | 修订（镜像） | 1 / 1 |
| 5 | `internal/adapters/ai_probe_copilot_executor.go` | `:436–443`（注释 :436–438、`case "--model"` :439、守卫 :440–442） | 代码 | 6 / 0 |
| 6 | `internal/adapters/ai_probe_copilot_test.go` | `:5` 补 `errors` 导入；`:439–464` 新增两条测试 | 测试 | 25 / 0 |

CN/EN 对称性：`DELIVERY_DIRECTIVE{,_EN}.md` 均 20 / 3；`CONTRACTS{,_EN}.md` 均 1 / 1 —— 等量对称成立。

## 2. 覆盖情况（对照派单变更 1–8）

| 变更 | 落点 | 状态 |
|---|---|---|
| 1 §2.4 禁令句（CN + EN） | `docs/DELIVERY_DIRECTIVE.md:368`；`docs/DELIVERY_DIRECTIVE_EN.md:368` | 完成，逐字按派单文本 |
| 2 探针 argv 层 fail-closed | `internal/adapters/ai_probe_copilot_executor.go:439–443`（先拒 `auto`，再做既有字符类校验；注释英文） | 完成 |
| 3 变异可证伪测试 | `internal/adapters/ai_probe_copilot_test.go:442`（值级）、`:456`（launch-spec 级） | 完成 |
| 4 CONTRACTS 契约先行一句（CN + EN） | `docs/CONTRACTS.md:222`；`docs/CONTRACTS_EN.md:216` | 完成，段落未断行 |
| 5 OB-53 处置列 | `docs/DELIVERY_DIRECTIVE.md:1176`；`_EN:1176` | 完成，翻「已处置」 |
| 6 OB-135 处置列 | `docs/DELIVERY_DIRECTIVE.md:1258`；`_EN:1258` | 完成，裁定不放宽、翻「已处置」 |
| 7 版本包（头 + §0.3 行） | 两份准则 `:3` 与 `:133` | 完成，v1.85 → v1.86 |
| 8 附录 C 增 C.0bg | 两份准则 `:2615–2628`（块结构与 C.0bf 对齐）；不含任何费用 / Credits 数值 | 完成 |

实现要点（代码）：

```
case "--model":
    if strings.EqualFold(strings.TrimSpace(value), "auto") {
        return fmt.Errorf("%w: the probe model value must be pinned, auto is refused", ErrAIBYOKConfinement)
    }
    if !copilotCLIProbeModelToken(value) { ... }
```

- 拒绝口径：大小写与首尾空白不敏感（`auto` / `AUTO` / ` Auto `）。
- `" Auto "` 在旧实现下已因字符类（含空白）被拒，新守卫使其以「未 pin」这一更准确的原因被拒；`deepseek-flash` 等既有合法值不受影响（测试覆盖）。
- 顺序：先 `auto` 守卫、后字符类，符合派单要求。

## 3. 验证（原始末行 + 退出码）

### 3.1 `gofmt -l .`
```
（无输出）
```
退出码：`EXIT=0`（工具输出 "Command produced no output"）。

### 3.2 `go build ./...`
```
EXIT=0
```

### 3.3 `go vet ./...`
```
EXIT=0
```

### 3.4 `go test ./internal/adapters/ -run 'CopilotCLIProbe|P85T8A' -count=1`
```
ok      github.com/larsonzh/prfrail/internal/adapters	2.148s
EXIT=0
```

新增测试实际执行的证明（`-v` 过滤）：
```
=== RUN   TestCopilotCLIProbeRejectsAutoModel
--- PASS: TestCopilotCLIProbeRejectsAutoModel (0.00s)
=== RUN   TestCopilotCLIProbeLaunchSpecRejectsAutoModel
--- PASS: TestCopilotCLIProbeLaunchSpecRejectsAutoModel (0.00s)
ok      github.com/larsonzh/prfrail/internal/adapters	2.423s
```

### 3.5 `git diff --numstat`
```
1       1       docs/CONTRACTS.md
1       1       docs/CONTRACTS_EN.md
20      3       docs/DELIVERY_DIRECTIVE.md
20      3       docs/DELIVERY_DIRECTIVE_EN.md
6       0       internal/adapters/ai_probe_copilot_executor.go
25      0       internal/adapters/ai_probe_copilot_test.go
```
CN/EN 对等量对称（20/3、20/3、1/1、1/1）。

### 3.6 编码与行尾核验（逐文件字节检查）
```
docs/CONTRACTS.md                    BOM=True   CRLF=0
docs/CONTRACTS_EN.md                 BOM=True   CRLF=0
docs/DELIVERY_DIRECTIVE.md           BOM=True   CRLF=0
docs/DELIVERY_DIRECTIVE_EN.md        BOM=True   CRLF=0
internal/adapters/ai_probe_copilot_executor.go   BOM=False  CRLF=0
internal/adapters/ai_probe_copilot_test.go       BOM=False  CRLF=0
```

### 3.7 工作区范围核验（`git status --porcelain`）
改动仅限本片 6 个目标文件（另有切片前序阶段已暂存的证据包与 `docs/t027/REMAINING_SLICES{,_EN}.md`，非本次 ② 改动）。

## 4. 偏离项与不确定点

1. **无功能偏离**：变更 1–8 全部按派单文本落地，无未覆盖项。
2. **launch-spec 级测试的参数选择（需说明，非偏离）**：派单示例写作 `copilotCLIProbeLaunchSpec(executable, workdir, "", "auto", 1, 1<<20)`，但真实签名第三参数 `authMode` 会先校验闭集（`secret` / `host`），传 `""` 会先撞「认证模式未声明」而测不到 `auto` 守卫。故按派单「用真实签名与既有夹具参数」的要求，采用既有夹具（`C:\bin\copilot.exe`、`C:\probe`、`authMode="host"`、`defaultCopilotCLIOutputBytes`），使错误只能来自 `--model` 守卫；断言仍为 `errors.Is(err, ErrAIBYOKConfinement)`。该用例已实跑 PASS。
3. **C.0bg「审查」行**：仅写「按该片 ⑩ 回执与报告为准」，不列举具体模型与读数（避免与 §2.2 名单重复，且读数归本片报告）；按派单硬要求未写任何费用金额或 Credits 数值。
4. **未自行运行 `tools/gates` 自检**：派单未要求；`SELFTEST 810 不变` 的表述按派单原文写入版本行，本片未改 `tools/gates/**`，故计数不变的前提成立。

## 5. 未做清单

- 未 `git commit`、未 `git push`（含 origin 与 gitee）。
- 未改 `ci.yml`、`tools/gates/**`、`schemas/chain.schema.json`、fixtures、`docs/t027/REMAINING_SLICES{,_EN}.md`。
- 未改 §2.2 模型矩阵、§5.2 矩阵、§7.5 数值、§6.3 判据本体、G5-b 闭集、§5.1 正文。
- 未新增 ADR；未跑全量 `go test ./...`（派单只要求聚焦集）。

IMPLEMENT: DONE
