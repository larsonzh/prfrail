'use strict';

// Mechanical assertions for the Neon cross-review remediation (3 Medium + 4 Low)
// and the user-ruling record. Output is a deterministic PASS/FAIL transcript.
const fs = require('fs');
const path = require('path');
const crypto = require('crypto');

const root = path.resolve(__dirname, '..', '..', '..');
const tmp = path.join(root, 'tmp', 'P124-S2-SG8-REVALIDATION-2');
const outFile = path.join(__dirname, 'neon-remediation-check.txt');

function read(rel) {
  const p = path.isAbsolute(rel) ? rel : path.join(root, rel);
  return fs.readFileSync(p, 'utf8').replace(/^\uFEFF/, '').replace(/\r\n/g, '\n');
}
function sha256(buf) {
  return crypto.createHash('sha256').update(buf).digest('hex').toUpperCase();
}

const results = [];
let failed = 0;
function check(name, fn) {
  let ok = false;
  let detail = '';
  try {
    const r = fn();
    if (typeof r === 'string') { ok = true; detail = r; }
    else if (r && typeof r === 'object') { ok = !!r.ok; detail = r.detail || ''; }
    else ok = !!r;
  } catch (e) {
    ok = false;
    detail = 'ERROR ' + e.message;
  }
  if (!ok) failed++;
  results.push((ok ? 'PASS ' : 'FAIL ') + name + (detail ? ' :: ' + detail : ''));
}
function must(s, sub, label) {
  if (!s.includes(sub)) throw new Error('missing ' + label + ': ' + sub);
}

const zh = read('docs/validation/s2-sg8-revalidation-2.md');
const en = read('docs/validation/s2-sg8-revalidation-2_EN.md');
const ddZh = read('docs/delivery_directive.md');
const ddEn = read('docs/delivery_directive_en.md');
const ledgerZh = read('docs/t027/remaining_slices.md');
const ledgerEn = read('docs/t027/remaining_slices_en.md');
const freedom = read('tmp/P124-S2-SG8-REVALIDATION-2/freedom-list.md');
const remediation = read('tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/11-sol-r1-remediation.md');
const readme = read('tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md');
const r5check = read('tmp/P124-S2-SG8-REVALIDATION-2/05-gates/r5-readme-fix-check.txt');
const runner = fs.readFileSync(path.join(root, 'tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1'));
const scopeReview = read('tmp/P124-S2-SG8-REVALIDATION-2/05-gates/scope-evidence.md');
const scopeFinal = read('tmp/P124-S2-SG8-REVALIDATION-2/05-gates/scope-evidence-final.md');
const scopeScript = read('tmp/P124-S2-SG8-REVALIDATION-2/05-gates/make-scope-evidence.js');

// M-1 scope evidence: all four tracked docs, hunks and hashes, dynamic script
check('M-1 scope-evidence review + final cover all four tracked docs with hunks and SHA256', () => {
  for (const file of ['docs/DELIVERY_DIRECTIVE.md', 'docs/DELIVERY_DIRECTIVE_EN.md', 'docs/t027/REMAINING_SLICES.md', 'docs/t027/REMAINING_SLICES_EN.md']) {
    must(scopeReview, '## ' + file, 'review section ' + file);
    must(scopeFinal, '## ' + file, 'final section ' + file);
  }
  for (const s of [scopeReview, scopeFinal]) {
    must(s, 'convention-normalized SHA256:', 'normalized hash');
    must(s, 'raw SHA256:', 'raw hash');
    must(s, 'Before text (hunk reconstruction):', 'before hunk');
    must(s, 'After text', 'after hunk');
    if ((s.match(/^### Hunk /gm) || []).length < 2) throw new Error('expected at least 2 hunks');
  }
  return '4 docs, hunks + normalized/raw SHA256';
});
check('M-1 make-scope-evidence.js is dynamic (no hardcoded tracked-file list)', () => {
  must(scopeScript, "git status --porcelain=v1 --untracked-files=no", 'porcelain derivation');
  must(scopeScript, 'git diff --cached', 'staged derivation');
  must(scopeScript, '--diff-filter=M', 'staged modified tracked derivation');
  if (/['"`]docs\/(DELIVERY_DIRECTIVE|t027\/REMAINING_SLICES)/.test(scopeScript)) {
    throw new Error('scope script still has a hardcoded tracked-file path literal');
  }
  return 'dynamic porcelain/index derivation';
});

// Gate readings (tree/index/ci + selftest)
for (const scope of ['tree', 'index', 'ci']) {
  check('gate scope ' + scope + ' TOTAL_FAIL=0', () => {
    const s = read('tmp/P124-S2-SG8-REVALIDATION-2/05-gates/gate-readings-' + scope + '.txt');
    must(s, 'GATE REPORT scope=' + scope, 'scope header');
    must(s, 'TOTAL_FAIL=0', 'TOTAL_FAIL');
    if (scope !== 'ci') {
      must(s, 'PASS  G3(a) symmetry', 'G3(a) pass');
      must(s, 'PASS  G4b CJK diff minus whitelist', 'G4b pass');
      must(s, 'unknown=[]', 'G4b unknown empty');
      must(s, 'PASS  G7-b artifact path/disposition resolvable', 'G7-b pass');
      must(s, 'PASS  G7-g', 'G7-g pass');
      must(s, 'PASS  G8-b pack self-consistency :: 1 pack(s) self-consistent', 'G8-b pass');
    }
    return 'TOTAL_FAIL=0';
  });
}
check('SELFTEST 849/849', () => {
  must(read('tmp/P124-S2-SG8-REVALIDATION-2/05-gates/gate-selftest.txt'), 'SELFTEST: PASS 849/849', 'selftest');
  return '849/849';
});

// Report M-1/M-2/M-3 + Low + independence wording
check('report header boundary note (non-version-bump, not rule-semantic change)', () => {
  must(zh, '§12.4 台账登记（r5 挂账 + OB-159 停止决策）系不升版登记、非规则语义变更', 'ZH boundary note');
  must(en, '§12.4 ledger registration (r5 charge account + OB-159 stop decision) is a non-version-bump registration, not a rule-semantics change', 'EN boundary note');
  return 'both languages';
});
check('report §18 quota line exact (1+3; r5 out-of-quota; Neon cross 1)', () => {
  must(zh, '主读 r1–r4 = 1+3 额度内；r5 = 额度外收窄复审（新窗口第 1 例）；Neon = 交叉 1 额度内', 'ZH quota');
  must(en, 'main reads r1–r4 = 1+3 within quota; r5 = out-of-quota narrowed re-review (first instance in the new window); Neon = cross 1 within quota', 'EN quota');
  return 'ZH/EN exact';
});
check('report §8 pipeline has r3/r4/r5/Neon durations and offsets', () => {
  for (const s of [zh, en]) {
    for (const tok of ['968.3 s', '629.4 s', '521.0 s', '234.7 s', '628.1 s', 'L2549', 'L2812', 'L2997', 'L3119', 'L3270', '475.3 s', 'L4012', '759 s', 'L3653']) {
      must(s, tok, 'pipeline token ' + tok);
    }
  }
  return 'durations/offsets present';
});
check('report §7.8.5 five fields present', () => {
  for (const tok of ['对象 =', '轮次 = 1', '依据 = §7.8.5', '结论行 =', '额度计数 = R7.1']) must(zh, tok, 'ZH five-field ' + tok);
  for (const tok of ['object =', 'round = 1', 'basis = §7.8.5', 'conclusion line =', 'quota count = R7.1']) must(en, tok, 'EN five-field ' + tok);
  return '5 fields ZH/EN';
});
check('report §5/§18 OB max 158→159 note', () => {
  must(zh, 'OB max 158→159', 'ZH OB max');
  must(en, 'OB max from 158 to 159', 'EN OB max');
  return 'present';
});
check('report r4 count is 2 Medium + 1 Low and no r4 3 Medium + 1 Low', () => {
  for (const [lang, s] of [['ZH', zh], ['EN', en]]) {
    if (/r4[:：][^\n]{0,100}3 Medium \+ 1 Low/.test(s)) throw new Error(lang + ' still has r4 3 Medium + 1 Low');
    if (!/r4[:：][^\n]{0,100}2 Medium \+ 1 Low/.test(s)) throw new Error(lang + ' missing r4 2 Medium + 1 Low');
    if (!/r4 2 Medium \+ 1 Low/.test(s)) throw new Error(lang + ' missing §12 r4 2 Medium + 1 Low');
  }
  return 'r4 = 2 Medium + 1 Low';
});
check('report §11 Neon 3M+4L independence wording + advisor review', () => {
  must(zh, 'Neon CROSS-REVIEW: FINDINGS（3M+4L）→ 按用户 2026-12-15 裁定修复、免追加读、独立性降低、机械核验 + 顾问独立复核 + ⑨ 门禁覆盖', 'ZH §11 wording');
  must(en, 'Neon CROSS-REVIEW: FINDINGS (3M+4L) → fixed per user 2026-12-15 ruling, no extra read, independence lowered, covered by mechanical verification + independent advisor review + ⑨ gates', 'EN §11 wording');
  must(zh, 'ADVISOR REVIEW: FINDINGS', 'ZH advisor');
  must(en, 'ADVISOR REVIEW: FINDINGS', 'EN advisor');
  return 'ZH/EN wording + advisor';
});
check('report §12④ enumerates r2–r5 and Neon', () => {
  for (const [lang, s] of [['ZH', zh], ['EN', en]]) {
    for (const tok of ['r2 3 Medium + 1 Low', 'r3 3 Medium + 1 Low', 'r4 2 Medium + 1 Low', 'r5', 'Neon']) {
      must(s, tok, lang + ' §12④ ' + tok);
    }
  }
  return 'r2–r5 + Neon';
});
check('report has no stale ⑧a placeholder or DOCS: DONE tail', () => {
  for (const [lang, s] of [['ZH', zh], ['EN', en]]) {
    for (const bad of ['DOCS: DONE', 'G7-b/G8-b 由主控在证据包迁入后填入', 'filled by the orchestrator after the evidence pack migration', '由主控在完成后']) {
      if (s.includes(bad)) throw new Error(lang + ' contains stale text: ' + bad);
    }
  }
  return 'clean';
});

// OB-159 bilingual registration + freedom list F-14
check('OB-159 bilingual registration with five fields, user-ruling, not a precedent', () => {
  for (const [lang, s] of [['ZH', ddZh], ['EN', ddEn]]) {
    must(s, 'OB-159', lang + ' OB-159');
    for (const tok of ['对象 =', '轮次 = 1', '依据 = §7.8.5', '结论行 =', '额度计数 = R7.1']) {
      if (lang === 'ZH') must(s, tok, 'ZH OB-159 field ' + tok);
    }
    if (lang === 'EN') for (const tok of ['object =', 'round = 1', 'basis = §7.8.5', 'conclusion line =', 'quota count = R7.1']) must(s, tok, 'EN OB-159 field ' + tok);
    if (lang === 'ZH') must(s, '不得作为先例', 'ZH no precedent');
    if (lang === 'EN') must(s, 'must not be cited as a precedent', 'EN no precedent');
  }
  must(freedom, 'F-14', 'F-14');
  return 'five fields + no-precedent + F-14';
});

// Low fixes: README check hashes, runner frozen, remediation labels, carried readings
check('README and runner hashes match the r5 check (runner frozen per ruling B)', () => {
  must(r5check, 'RESULT=PASS', 'check PASS');
  const harden = read('tmp/P124-S2-SG8-REVALIDATION-2/05-gates/elevated-runner-hardening-check.txt');
  must(harden, 'R4_CARRIED_READINGS=PARSE_ERRORS / NON_ELEVATED_EXIT / REAL_P116_DIR_EXISTS carried over from r4 capture', 'carried r4 readings note');
  must(read('tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/make-r5-check.js'), 'R4_CARRIED_READINGS', 'make-r5-check carried note');
  const m = r5check.match(/README_AFTER_RAW_SHA256=([0-9A-F]{64})/);
  const readmeSha = sha256(fs.readFileSync(path.join(root, 'tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md')));
  if (m && m[1] !== readmeSha) throw new Error('README hash ' + readmeSha + ' != check ' + m[1]);
  if (m && m[1] !== sha256(fs.readFileSync(path.join(root, 'docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md')))) throw new Error('pack README differs');
  const runnerSha = sha256(runner);
  if (runnerSha !== '28037FEE01B913F9E14E16E27AA65175CB2BB01ECB8602831725074444A300E4') throw new Error('runner SHA changed: ' + runnerSha);
  return 'README ' + readmeSha.slice(0, 12) + '...; runner frozen';
});
check('remediation record uses r1-time labels (no "最终" hash label)', () => {
  must(remediation, '时点说明', 'r1 time note');
  must(remediation, 'r1 时点脚本 SHA256', 'r1 hash label');
  if (remediation.includes('最终脚本 SHA256')) throw new Error('remediation still has 最终脚本 SHA256');
  must(remediation, '20-advisor-glm-batch3.md', 'advisor archive reference');
  must(remediation, 'Neon M-1 整改后 scope 覆盖 4 件', 'r1 snapshot note');
  return 'r1 time labels fixed';
});

// Sixstage verbatim + formatting hygiene
check('sixstage fence matches archived ⑥ r2 verbatim in both reports', () => {
  const raw = read('tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/07-independent-scan-r2.md').trimEnd();
  if (!zh.includes(raw)) throw new Error('ZH report does not contain verbatim ⑥ r2 archive');
  if (!en.includes(raw)) throw new Error('EN report does not contain verbatim ⑥ r2 archive');
  return 'verbatim';
});
check('report pair six-shape parity', () => {
  const shape = (s) => ({
    lines: s.split('\n').length,
    bars: (s.match(/\|/g) || []).length,
    bold: (s.match(/\*\*/g) || []).length,
    ticks: (s.match(/`/g) || []).length,
    blanks: (s.match(/^$/gm) || []).length,
    headings: (s.match(/^#{1,6} /gm) || []).length
  });
  const a = shape(zh), b = shape(en);
  for (const k of Object.keys(a)) if (a[k] !== b[k]) throw new Error(k + ' mismatch ' + a[k] + ' vs ' + b[k]);
  return 'lines/bars/bold/ticks/blanks/headings equal';
});

// Report artifacts cover every staged path (G5(d) invariant) when index is final
check('staged files subset of report artifacts rows', () => {
  const cp = require('child_process');
  const staged = cp.execFileSync('git', ['diff', '--cached', '--name-only', 'HEAD'], { cwd: root, encoding: 'utf8' }).trim().split('\n').filter(Boolean);
  const m = zh.match(/```artifacts\n([\s\S]*?)\n```/);
  if (!m) throw new Error('no artifacts block');
  const declared = new Set(m[1].split('\n').map((l) => l.split('\t')[0].trim()).filter(Boolean));
  const missing = staged.filter((p) => !declared.has(p));
  if (missing.length) throw new Error('staged not declared: ' + missing.join(', '));
  return staged.length + ' staged paths declared';
});

const body = [
  '# P124 Neon cross-review remediation — mechanical check',
  '',
  '- Generated by: `tmp/P124-S2-SG8-REVALIDATION-2/05-gates/make-neon-remediation-check.js`',
  '- Scope: Neon CROSS-REVIEW 3 Medium + 4 Low fixes, OB-159/F-14, report/pack/gate invariants',
  '- Final gate readings live in `05-gates/gate-readings-{tree,index,ci}.txt`, `gate-selftest.txt` and report §23.',
  '',
  ...results,
  '',
  'RESULT: ' + (failed === 0 ? 'PASS' : 'FAIL') + ' (' + results.length + ' checks, ' + failed + ' failed)',
  ''
].join('\n');
fs.writeFileSync(outFile, body, 'utf8');
console.log(body);
process.exit(failed === 0 ? 0 : 1);
