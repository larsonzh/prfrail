'use strict';

const fs = require('fs');
const path = require('path');
const crypto = require('crypto');

const root = path.resolve(__dirname, '..', '..', '..');
const src = path.join(root, 'tmp', 'P124-S2-SG8-REVALIDATION-2');
const dest = path.join(root, 'docs', 'validation', 'evidence', 'P124-S2-SG8-REVALIDATION-2');

function sha(buf) { return crypto.createHash('sha256').update(buf).digest('hex'); }
function walk(dir, relBase = '') {
  const out = [];
  for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
    const rel = relBase ? relBase + '/' + e.name : e.name;
    const p = path.join(dir, e.name);
    if (e.isDirectory()) out.push(...walk(p, rel));
    else out.push(rel);
  }
  return out;
}

function included(rel) {
  if (rel.endsWith('.exe')) return false;
  if (rel === '06-report/report-draft-zh.md' || rel === '06-report/08a-brief.md') return false;
  if (rel.startsWith('06-report/')) return false;
  if (['capture-baseline.js', 'check-ledger.js', 'normalize-tmp.js'].includes(rel)) return false;
  if (rel.startsWith('03-run/ws/')) return false;
  return true;
}

function desc(rel) {
  if (rel === '00-briefing.md') return '步骤 0 简报（起跑消息逐字）';
  if (rel === 'freedom-list.md') return '执行自由度清单（含 F-1–F-14）';
  if (rel === 'input-list.md') return '只读输入清单';
  if (rel.startsWith('01-plan/')) return '① 复验方案书';
  if (rel.startsWith('02-stop1/')) return '停点 1 候选与用户裁定转录';
  if (rel.startsWith('03-precheck/')) return '预检脚本与捕获（host-auth 已消毒）';
  if (rel.startsWith('03-byok/')) return 'BYOK 禁闭只读预检（R-1）';
  if (rel.startsWith('03-ce/ce1/')) return '四反例① 守恒（restricted ACCEPT/REFUSE）';
  if (rel.startsWith('03-ce/ce2/')) return '四反例② 身份回归（非提升腿）';
  if (rel.startsWith('03-ce/ce3/')) return '四反例③ S1 同身份对照与摘要根因';
  if (rel.startsWith('03-ce/ce4/')) return '四反例④ 平台等价说明';
  if (rel.startsWith('03-run/')) return '③ 运行证据（探针①、七项口径、tester 报告）';
  if (rel.startsWith('04-reviews/')) return '审查链逐字归档/输入包/整改记录/机械脚本';
  if (rel.startsWith('05-elevated/')) return '提升腿命令包（README/脚本/非提升拒绝证据）';
  if (rel.startsWith('05-gates/')) return '门禁、本地验证、范围证据与机械核验读数';
  if (rel.startsWith('gate-baseline-')) return '步骤 0 三作用域基线读数（原样）';
  return '证据件（机械归档）';
}

if (fs.existsSync(dest)) fs.rmSync(dest, { recursive: true, force: true });
fs.mkdirSync(dest, { recursive: true });

const srcFiles = walk(src).filter(included).sort();
const entries = [];
for (const rel of srcFiles) {
  const from = path.join(src, rel);
  let toRel = rel;
  if (rel.startsWith('gate-baseline-')) toRel = '05-gates/08-step0-' + rel.replace('gate-baseline-', 'baseline-');
  const to = path.join(dest, toRel);
  fs.mkdirSync(path.dirname(to), { recursive: true });
  fs.copyFileSync(from, to);
  const buf = fs.readFileSync(to);
  entries.push({ rel: toRel, bytes: buf.length, sha: sha(buf), desc: desc(rel) });
}
// merge renamed baselines into sorted entries
entries.sort((a, b) => a.rel.localeCompare(b.rel));

const lines = [];
lines.push('# P124 `S2-SG8-REVALIDATION-2` 证据包 MANIFEST');
lines.push('');
lines.push('- 切片：P124；日期：2026-12-15；性质：验证复验 + 条件实现（停点 1 裁定 a1+a4，零生产实现、零契约、零门表、零 schema；另含用户裁定的 §12.4 不升版登记）。');
lines.push('- 证据根：`docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/`；配套报告：`docs/validation/s2-sg8-revalidation-2.md`（+ `_EN.md`）。');
lines.push('- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`；原始字节哈希，不含 `MANIFEST.md` 与校验件自身）。');
lines.push('');
lines.push('## 关键结论');
lines.push('');
lines.push('- 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = **false**（P1/P2/P3 均不成立；P1 仅装配半面在库）；S-G8 维持 blocked，不宣称解锁；结论交 S2 前重评。');
lines.push('- 七项口径：① host-auth `ai check` 通过（探针 1/20，剩 19）；② R-1 不可执行；③–⑦ 结构性不可执行（fail-closed 归因）。');
lines.push('- 四反例全量：守恒 / 身份回归 / S1 同身份对照 / 平台等价；提升腿 pending（用户执行一次回传），UNCOVERED 照实标注。');
lines.push('- 审查链：⑤ r1→r2 PASS；⑥ r1 FINDINGS→r2 PASS（UNCOVERED 提升腿）；盲审 PASS WITH FIXES；⑦ Sol r1–r5 均 FINDINGS（r5 为额度外，新窗口第 1 例；M1/M2/L1 闭环、残留 2 Medium README-only 由裁定 B 主控亲修、免 r6、独立性降低、不得作先例）；Neon 交叉 `CROSS-REVIEW: FINDINGS`（3 Medium + 4 Low）按用户裁定修复后继续；OB-159 登记（§7.8.5 五字段）。');
lines.push('- 账目：R = 0、D = 0；无 VM、无代理；无 commit/push（停于 ⑩ 报授权）。');
lines.push('');
lines.push('## 归档条目清单');
lines.push('');
lines.push('| 路径 | 字节 | 说明 |');
lines.push('|---|---|---|');
for (const e of entries) {
  lines.push('| `' + e.rel + '` | ' + e.bytes + ' | ' + e.desc.replace(/\|/g, '\\|') + ' |');
}
lines.push('');
lines.push('## 未入库文件清单');
lines.push('');
lines.push('- `03-run/prfrail-p124.exe`（运行构建二进制，非文本证据）；`03-ce/ce3/guardprobe.exe`（探针构建二进制）；`06-report/report-draft-zh.md` 与 `06-report/08a-brief.md`（⑧a 草稿/简报，正式报告在 `docs/validation/s2-sg8-revalidation-2{,_EN}.md`）；根 `capture-baseline.js` / `check-ledger.js` / `normalize-tmp.js`（临时辅助脚本）。');
lines.push('');
lines.push('## 重建说明');
lines.push('');
lines.push('- 载荷由当轮 `tmp/P124-S2-SG8-REVALIDATION-2/` 工件机械搬运并归一编码；`.md` 与 `.ps1` 为 UTF-8 with BOM + LF，`.txt` / `.json` / `.js` / `.go` / `.cmd` 为 UTF-8 without BOM + LF，`.raw` 原字节保留。');
lines.push('');
fs.writeFileSync(path.join(dest, 'MANIFEST.md'), '\ufeff' + lines.join('\n'), 'utf8');

const sumLines = entries.map((e) => e.sha + '  ' + e.rel);
fs.writeFileSync(path.join(dest, 'SHA256SUMS.txt'), sumLines.join('\n') + '\n', 'utf8');

console.log('PACK_FILES=' + entries.length);
console.log('PACK_DIR=' + path.relative(root, dest));
