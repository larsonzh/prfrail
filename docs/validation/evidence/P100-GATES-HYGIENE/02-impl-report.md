# P100 ② 实现报告（prfrail-implementer + DeepSeek V4.1 Flash，逐字归档）

## 1. 改动清单（文件 + 行级）

| 文件 | 改动 |
|---|---|
| `tools/gates/gate.js` | `listCriteria()` 内删除手工追加的 base 行，加 3 行 v1.85 注释（现 :211-222）。错误枚举表**同源**于此函数（`selectCriteria` 空集时 `error = 'unknown criterion id: …' + listCriteria()`，:295-297），故自动同步删 base 行；`selectCriteria` / `runBaseGates` / 缓存 / 退出码 / 导出门面**零改动** |
| `tools/gates/selftest.js` | 新增 T166–T169 块（:8352-8412，断言名 :8368/:8386/:8395/:8406）。T166 `--list` id 集 == `Object.keys(CRITERIA)` 且不含 base；T167 逐键 `GATE.main(['--check=<k>'])` 非 exit 2 且 stdout 含 `check=`；T168 `--check=base` exit 2 + `unknown criterion id: base` + 枚举表无 base 行；T169 错误枚举表 == **独立 CLI 路径**的 `--list` 输出（逐字节） |
| `docs/DELIVERY_DIRECTIVE.md` / `_EN.md` | 头部 v1.84→v1.85（:3）；§0.3 表尾新增 v1.85 行（:132）；OB-105 处置列「观察中/Observing」→「已处置/Resolved」+ 三因盲区注记 + 建议立片（:1225）；附注行 `-Force \| Measure-Object` 转义（:2330） |
| `docs/t027/REMAINING_SLICES.md` / `_EN.md` | DR-9 行 3 格→5 格（CN :2692 / EN :2679），仅插入切点 2 的 ` | | ` |

## 2. A/B 对照结论

- **配对基准**（唯一变量 = `gate.js`）：`after/`（已修复）vs `before-replay/`（冻结 HEAD 原码，**同一棵改后树**）。b1/b2/b3 + 18 份 b4 全部**逐字节相同**（sha 全等，exit code 全 0）。
- **唯一有意差异**：`--list` 19→18 行（1523→1430 字节，Δ93 = 被摘 base 行）；`--check=base` stderr 枚举表少 base 行，exit 2 双侧一致、stdout 均为空。
- 改前 `before/` 与 `after/` 的 16 行差异全部为树面驱动（changed=11→13、v1.84→v1.85、numstat、G6/G9 变更行细节），已由 before-replay ≡ after 反证与代码无关。
- 落盘：`tmp/P100-GATES-HYGIENE/ab/{ab-report.md,proof.md,before/,after/,before-replay/,gate-before/}`。

## 3. selftest 实测总数

`SELFTEST: PASS 810/810`（编号末尾实读 = T165，故顺延 T166–T169；806+4=810，与停点 1 一致）。

## 4. 三作用域读数

`--all --skip-base --scope=tree` → `TOTAL_FAIL=0`；`--scope=index` → `TOTAL_FAIL=0`；`--all --scope=tree`（含 base 四条）→ exit 0。

## 5. 机械证明（14 条全 PASS）

DR-9：删尽 `\|` 与全部空格后 CN 603/603、EN 1086/1086 字节相等；切点 1/2 在 HEAD 原行各出现 1 次；pipe 数 4→6；`c === h.replace(cut2, cut2+' | | ')`（空白归一）双侧 true。附注行：反转 `\|`→`|` 逐字节复原 HEAD（294/295、842/843）；escaped +1、live `\|` −1。

## 6. 编码自检

`gate.js` / `selftest.js`：无 BOM + LF；四个 `.md`：BOM + LF（`||` 已改写成 `\|\|`，故 G1-a 绿）。

## 7. 偏离项（均已在落盘件中说明）

1. **DR-9 切点 1 未插入**：方案书的切点 1 = `非既有缺陷包）` 之后，但该位置**已有** ` | `（格 1/格 2 分隔符）；再插会变成 6 格。实际仅执行切点 2，pipe 4→6 恰为 5 格，符合「五格重拆 + 内容逐字保全」的目标与机械证明。
2. **v1.85 行措辞三处被动调整**（首稿触发实测红，按绿线修正）：`DR-9 行` → `台账缺陷行`（G6-7 会要求 §12.4/附录 C 有对应行）；`OB-148 行` → `OB-148 登记`（G6-4 「148 行」= 过期行数字面）；`\|` 在反引号内写作 `\|\|`／`\|`（G1-a `||` 形态）。EN 逐句镜像同措辞。
3. **EN 状态词** `Disposed` → `Resolved`（G6-6 闭集；仓库既有 CN「已处置」↔ EN「Resolved」惯例）。
4. **新增第三组捕获 `before-replay`**：`--scope=tree` 判据依赖变更集，仅靠改前 `before/` 无法逐字节相同；故用「原码 × 同一棵树」隔离代码变量（ab-report §0/§2）。
5. **`git add` 六个改动文件（未 commit / 未 push）**：index 作用域首轮 G5(f) 报 `MM`（step 0 已暂存 doc、我又改动），属工作态而非缺陷。

IMPLEMENT: DONE
