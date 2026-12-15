'use strict';

// Build the narrowed r5 input package: r4 findings (referenced by path) plus the
// exact r4 remediation diff, before/after hashes, and mechanical grep/parse
// assertions. No other report content is included.
const fs = require('fs');
const path = require('path');
const crypto = require('crypto');
const cp = require('child_process');

const root = path.resolve(__dirname, '..', '..', '..');
const pkgDir = path.join(root, 'tmp', 'P124-S2-SG8-REVALIDATION-2');
const outFile = path.join(pkgDir, '04-reviews', '15-r4-remediation-package.md');
const pairs = [
  {
    name: 'README.md',
    before: path.join(pkgDir, '04-reviews', 'r4-before', 'README.md'),
    after: path.join(pkgDir, '05-elevated', 'README.md')
  },
  {
    name: 'run-elevated.ps1',
    before: path.join(pkgDir, '04-reviews', 'r4-before', 'run-elevated.ps1'),
    after: path.join(pkgDir, '05-elevated', 'run-elevated.ps1')
  }
];

function sha(buf) {
  return crypto.createHash('sha256').update(buf).digest('hex').toUpperCase();
}

function norm(buf, rel) {
  let text = buf.toString('utf8');
  if (text.charCodeAt(0) === 0xfeff) text = text.slice(1);
  text = text.replace(/\r\n/g, '\n').replace(/\r/g, '\n');
  if (path.extname(rel).toLowerCase() === '.md' || path.extname(rel).toLowerCase() === '.ps1') {
    return Buffer.from('\ufeff' + text, 'utf8');
  }
  return Buffer.from(text, 'utf8');
}

function findLines(file, needle) {
  const rel = path.relative(root, file).replace(/\\/g, '/');
  const lines = fs.readFileSync(file, 'utf8').replace(/^\uFEFF/, '').split(/\r?\n/);
  const out = [];
  lines.forEach((line, idx) => {
    if (line.includes(needle)) out.push((idx + 1) + ': ' + line);
  });
  return { rel, hits: out };
}

const out = [];
out.push('# P124 ⑦ r4 remediation package (narrowed r5 input only)');
out.push('');
out.push('This package contains only: (1) the r4 findings path reference, (2) the exact r4 remediation diff for `05-elevated/README.md` and `05-elevated/run-elevated.ps1`, (3) before/after SHA256, and (4) mechanical grep/parse assertions. It does not contain the report and must not trigger a full re-review.');
out.push('');
out.push('## r4 findings (verbatim, read separately)');
out.push('');
out.push('- `tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/14-final-review-sol-r4.md`');
out.push('');
out.push('## Files changed (r4 fixes)');
out.push('');
out.push('| File | Before raw SHA256 | After raw SHA256 | Before normalized SHA256 | After normalized SHA256 |');
out.push('|---|---|---|---|---|');

const diffs = [];
for (const p of pairs) {
  const beforeBuf = fs.readFileSync(p.before);
  const afterBuf = fs.readFileSync(p.after);
  out.push('| `05-elevated/' + p.name + '` | `' + sha(beforeBuf) + '` | `' + sha(afterBuf) + '` | `' + sha(norm(beforeBuf, p.name)) + '` | `' + sha(norm(afterBuf, p.name)) + '` |');
  const beforeRel = path.relative(root, p.before).replace(/\\/g, '/');
  const afterRel = path.relative(root, p.after).replace(/\\/g, '/');
  const res = cp.spawnSync('git', ['diff', '--no-index', '-U8', '--src-prefix=a/', '--dst-prefix=b/', beforeRel, afterRel], { cwd: root, encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 });
  const diff = (res.stdout || '').replace(/\r\n/g, '\n');
  diffs.push({ name: p.name, diff });
}

out.push('');
out.push('## Unified diff (r4 fixes)');
out.push('');
for (const d of diffs) {
  out.push('### ' + d.name);
  out.push('');
  out.push('```diff');
  out.push(d.diff.trimEnd());
  out.push('```');
  out.push('');
}

const checks = [
  { label: 'README M1 retention/stop wording', file: path.join(pkgDir, '05-elevated', 'README.md'), needle: 'do NOT delete or migrate it until rollback is confirmed' },
  { label: 'README M1 retry rule', file: path.join(pkgDir, '05-elevated', 'README.md'), needle: 'If rollback success is not confirmed' },
  { label: 'README M1 archived logs', file: path.join(pkgDir, '05-elevated', 'README.md'), needle: 'Old logs may be **archived (copied)**' },
  { label: 'README L1 evidence-pack path', file: path.join(pkgDir, '05-elevated', 'README.md'), needle: '-File docs\\validation\\evidence\\P124-S2-SG8-REVALIDATION-2\\05-elevated\\run-elevated.ps1' },
  { label: 'README exact baseline SHA', file: path.join(pkgDir, '05-elevated', 'README.md'), needle: 'da971f294fe15f30b6d263e84313f25f70528d78' },
  { label: 'script M2 exact baseline SHA', file: path.join(pkgDir, '05-elevated', 'run-elevated.ps1'), needle: "$expectedBaselineFull = 'da971f294fe15f30b6d263e84313f25f70528d78'" },
  { label: 'script M2 baseline mismatch branch', file: path.join(pkgDir, '05-elevated', 'run-elevated.ps1'), needle: 'baseline commit must resolve exactly to' }
];
out.push('## Mechanical grep assertions');
out.push('');
for (const c of checks) {
  const r = findLines(c.file, c.needle);
  out.push('- ' + c.label + ' — `' + r.rel + '` hits=' + r.hits.length);
  for (const h of r.hits) out.push('  - `' + h.replace(/`/g, '\\`') + '`');
}
const bad = findLines(path.join(pkgDir, '05-elevated', 'README.md'), 'remove manually before retrying');
out.push('- Old contradicting phrase `remove manually before retrying` hits=' + bad.hits.length);
out.push('');

const script = path.join(pkgDir, '05-elevated', 'run-elevated.ps1');
const scriptLiteral = script.replace(/'/g, "''");
const parseCommand = "$t=$null;$e=$null;[System.Management.Automation.Language.Parser]::ParseFile('" + scriptLiteral + "',[ref]$t,[ref]$e)|Out-Null; Write-Output ('PARSE_ERRORS=' + $e.Count)";
const parseOut = cp.spawnSync('powershell', ['-NoProfile', '-Command', parseCommand], { cwd: root, encoding: 'utf8' });
const nonElev = cp.spawnSync('powershell', ['-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', script], { cwd: root, encoding: 'utf8' });
out.push('## Mechanical parse / refusal assertions');
out.push('');
out.push('- PowerShell parser: `' + (parseOut.stdout || '').trim() + '` (stderr=' + JSON.stringify((parseOut.stderr || '').trim()) + ')');
out.push('- Non-elevated execution exit=' + nonElev.status + '; stdout=`' + (nonElev.stdout || '').trim() + '`; stderr=`' + (nonElev.stderr || '').trim() + '`');
out.push('- Run-elevated.ps1 raw SHA256 (post-fix): `' + sha(fs.readFileSync(script)) + '`');
out.push('');

fs.writeFileSync(outFile, out.join('\n') + '\n', 'utf8');
console.log('WROTE ' + outFile + ' bytes=' + Buffer.byteLength(out.join('\n') + '\n', 'utf8'));
