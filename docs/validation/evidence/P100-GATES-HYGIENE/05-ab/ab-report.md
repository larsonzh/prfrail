# P100 `GATES-HYGIENE` A/B 对照报告

## 0. 方法与捕获次序

- **配对基准（主证据）**：改动前先把整棵 `tools/gates/` 冻到 `tmp/P100-GATES-HYGIENE/ab/gate-before/`（HEAD v1.84 原码，字节拷贝）。
  最终态工作区（13 个变更路径、索引 13 个）上各跑一遍：
  - `after/` = 现役 `tools/gates/gate.js`（已修复）；
  - `before-replay/` = 冻结原码的 `gate.js`（同树、同输入）。
  两者**唯一变量 = `gate.js` 的 `listCriteria()`**，因此逐字节比对直接证明「判定输出零漂移」。
- **改前基线（次证据）**：`before/` = 改动前的工作区快照（11 个变更路径、原码），用于登记「改前改后」的树面差异来源。
- 捕获驱动 `ab/capture.js` 以 `execFileSync('node', ['tools/gates/gate.js', ...], {encoding:'utf8'})` 直取 stdout/stderr/exit code，**不经 PowerShell 转码**。

## 1. 逐组结论（after vs before-replay，同树同输入）

| 组 | 相同/差异 | 差异面说明 |
|---|---|---|
| b1 `--all --scope=tree` | 相同 | 逐字节相同（sha 4b879820a82695f8），exit 0 / 0 |
| b2 `--all --skip-base --scope=tree` | 相同 | 逐字节相同（c47b21a54a519080），exit 0 / 0 |
| b3 `--all --skip-base --scope=index` | 相同 | 逐字节相同（88970006e886b790），exit 0 / 0 |
| b4 `--check=<18 个 CRITERIA 键> --scope=tree` | 相同 | 18 份全部逐字节相同（见附录哈希表），exit 全 0 |
| b5 `--list` | **差异（有意）** | 19 行 → 18 行；1523 → 1430 字节（Δ93 = 被摘除的 base 行）。表头与 18 条判据行逐字节不变 |
| b5 `--check=base` | 差异（有意） | exit code 2 / 2（相同）；stdout 均为 0 字节；stderr 枚举表少 base 行（b05bcb85d65269e0 vs 5da8e0e0260851bb） |

`DIFF_COUNT=1 FILES=46`（compare.js 口径：仅 `b5-list.txt` 计入，base 的 stderr 单列）。

## 2. 改前基线（before/ vs after/）的差异全部为树面驱动

b1/b2/b3 各 16 行不同，可归为四类，均与 `gate.js` 无关（由 before-replay ≡ after 逐字节相同反证）：

1. `changed=11` → `changed=13`（本片新增 `tools/gates/gate.js` / `selftest.js` 两个变更路径）；
2. `G1-b` 版本行 `v1.84` → `v1.85`（本片升版）；
3. `G3(a)` numstat `+1/-0` → `+5/-3`（双语同构，五形状 `OK`）；
4. `G6` / `G9` 等变更行细节（新增 §0.3 行与 OB-105 处置列）。

## 3. 附录：sha256（前 16 位）

| 组 | after | before-replay | verdict |
|---|---|---|---|
| b1-all-tree.txt | 4b879820a82695f8 | 4b879820a82695f8 | IDENTICAL |
| b2-all-skipbase-tree.txt | c47b21a54a519080 | c47b21a54a519080 | IDENTICAL |
| b3-all-skipbase-index.txt | 88970006e886b790 | 88970006e886b790 | IDENTICAL |
| b4-check-G1-a.txt | 42c73850ddfd4aed | 42c73850ddfd4aed | IDENTICAL |
| b4-check-G1-b.txt | 787af28a467f7c26 | 787af28a467f7c26 | IDENTICAL |
| b4-check-G1.txt | 1548d56ac3148a98 | 1548d56ac3148a98 | IDENTICAL |
| b4-check-G2.txt | e2ca2307e5660df9 | e2ca2307e5660df9 | IDENTICAL |
| b4-check-G3-a.txt | 628a4b38fc164bd9 | 628a4b38fc164bd9 | IDENTICAL |
| b4-check-G3-b.txt | 5279bfbacd963e7f | 5279bfbacd963e7f | IDENTICAL |
| b4-check-G4a.txt | d715edaba957a950 | d715edaba957a950 | IDENTICAL |
| b4-check-G4b.txt | 5e68afd81510d682 | 5e68afd81510d682 | IDENTICAL |
| b4-check-G5-a.txt | 358fc87d1e585bc9 | 358fc87d1e585bc9 | IDENTICAL |
| b4-check-G5-b.txt | c431774893d93e85 | c431774893d93e85 | IDENTICAL |
| b4-check-G5-c.txt | 335422531016b1c2 | 335422531016b1c2 | IDENTICAL |
| b4-check-G5-d.txt | e7d8117288201b3b | e7d8117288201b3b | IDENTICAL |
| b4-check-G5.txt | 5967f7d7467e2fcf | 5967f7d7467e2fcf | IDENTICAL |
| b4-check-G6.txt | 1981e61b59de5bc7 | 1981e61b59de5bc7 | IDENTICAL |
| b4-check-G7.txt | 3ccca14700dcbefd | 3ccca14700dcbefd | IDENTICAL |
| b4-check-G8.txt | c2e7a13e91fa077a | c2e7a13e91fa077a | IDENTICAL |
| b4-check-G9.txt | 12e54676bd930e0e | 12e54676bd930e0e | IDENTICAL |
| b4-check-R2.5.txt | 840a04a19998703d | 840a04a19998703d | IDENTICAL |
| b5-list.txt | 9601d0603be4083f | a38efaa62fc86e35 | DIFFERS（有意） |
| b5-check-base.txt | e3b0c44298fc1c14 | e3b0c44298fc1c14 | IDENTICAL（均为空） |
| b5-check-base.stderr.txt | b05bcb85d65269e0 | 5da8e0e0260851bb | DIFFERS（有意：base 行） |
