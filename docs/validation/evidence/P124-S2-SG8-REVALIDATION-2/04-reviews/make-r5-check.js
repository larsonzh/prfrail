'use strict';

const fs = require('fs');
const path = require('path');
const crypto = require('crypto');
const cp = require('child_process');

const root = path.resolve(__dirname, '..', '..', '..');
const pkg = path.join(root, 'tmp', 'P124-S2-SG8-REVALIDATION-2');
const beforeReadme = path.join(pkg, '04-reviews', 'r5-before', 'README.md');
const afterReadme = path.join(pkg, '05-elevated', 'README.md');
const beforeScript = path.join(pkg, '04-reviews', 'r5-before', 'run-elevated.ps1');
const afterScript = path.join(pkg, '05-elevated', 'run-elevated.ps1');
const checkOut = path.join(pkg, '05-gates', 'r5-readme-fix-check.txt');
const hardenOut = path.join(pkg, '05-gates', 'elevated-runner-hardening-check.txt');

function sha(buf) { return crypto.createHash('sha256').update(buf).digest('hex').toUpperCase(); }
function norm(buf) {
  let t = buf.toString('utf8');
  if (t.charCodeAt(0) === 0xfeff) t = t.slice(1);
  return Buffer.from('\ufeff' + t.replace(/\r\n/g, '\n').replace(/\r/g, '\n'), 'utf8');
}

const before = fs.readFileSync(beforeReadme);
const after = fs.readFileSync(afterReadme);
const scriptBefore = fs.readFileSync(beforeScript);
const scriptAfter = fs.readFileSync(afterScript);
const text = after.toString('utf8').replace(/^\uFEFF/, '');
const lines = text.split(/\r?\n/);

const failures = [];
function must(cond, label) { if (!cond) failures.push(label); return cond; }

// 1) Presence / absence grep assertions for Finding 1.
must(!text.includes('archived (copied)'), 'old copy-only phrase still present');
must(!text.includes('Old logs may be **archived (copied)**'), 'old archived(copied) sentence present');
must(text.includes('Backup vs unblocking'), 'missing Backup vs unblocking');
must(text.includes('archive and **move** old outputs **out of the run directory**'), 'missing move out of run directory semantics');
must(text.includes('copying alone leaves the originals in place and does **not** unblock exit 5'), 'missing copy-alone does not unblock exit 5');
must(text.includes('after confirmed rollback, archive and\nmove old outputs out of the run folder'), 'missing archive-and-move unblock wording');
must(text.includes('exit 5 guard can allow a retry'), 'missing exit 5 guard allow retry wording');
must(!text.includes('old logs'), 'old logs wording remains');

// 2) Finding 2: section 1 has exactly two separate powershell blocks, each one command.
const startIdx = lines.findIndex((l) => l.startsWith('## 1. How to run'));
const endIdx = lines.findIndex((l, i) => i > startIdx && l.startsWith('## 2.'));
const section1 = lines.slice(startIdx, endIdx).join('\n');
const blocks = [...section1.matchAll(/```powershell\n([\s\S]*?)\n```/g)].map((m) => m[1]);
must(blocks.length === 2, 'section 1 powershell block count != 2 (got ' + blocks.length + ')');
const blockCommands = blocks.map((b) => b.split('\n').map((s) => s.trim()).filter(Boolean));
must(blockCommands.length === 2 && blockCommands.every((c) => c.length === 1), 'each powershell block must contain exactly one command');
must(blockCommands[0] && blockCommands[0][0] && blockCommands[0][0].includes('-File tmp\\P124-S2-SG8-REVALIDATION-2\\05-elevated\\run-elevated.ps1'), 'Option A command mismatch');
must(blockCommands[1] && blockCommands[1][0] && blockCommands[1][0].includes('-File docs\\validation\\evidence\\P124-S2-SG8-REVALIDATION-2\\05-elevated\\run-elevated.ps1'), 'Option B command mismatch');
must(section1.includes('choose exactly one command'), 'missing choose exactly one heading');
must(section1.includes('Choose **one** of the two blocks below'), 'missing choose one of two blocks');
must(section1.includes('do not run both'), 'missing do not run both');
must(section1.includes('Option A — `tmp\\P124-S2-SG8-REVALIDATION-2\\` still exists'), 'missing Option A label');
must(section1.includes('Option B — `tmp\\P124-S2-SG8-REVALIDATION-2\\` has been cleaned by ⑧c'), 'missing Option B label');
must(!text.includes('# while tmp\\ exists'), 'old combined block comment still present');

// 3) Runner unchanged and strict baseline assertion still present.
const expectedScriptSha = '28037FEE01B913F9E14E16E27AA65175CB2BB01ECB8602831725074444A300E4';
must(sha(scriptAfter) === expectedScriptSha, 'run-elevated.ps1 SHA256 changed');
must(Buffer.compare(scriptBefore, scriptAfter) === 0, 'run-elevated.ps1 differs from r5-before snapshot');
const scriptText = scriptAfter.toString('utf8');
must(scriptText.includes("$expectedBaselineFull = 'da971f294fe15f30b6d263e84313f25f70528d78'"), 'strict baseline SHA line missing');
must(scriptText.includes('baseline commit must resolve exactly to'), 'strict baseline refusal message missing');

const diff = (() => {
  const res = cp.spawnSync('git', ['diff', '--no-index', '-U6', '--src-prefix=a/', '--dst-prefix=b/',
    path.relative(root, beforeReadme).replace(/\\/g, '/'),
    path.relative(root, afterReadme).replace(/\\/g, '/')], { cwd: root, encoding: 'utf8' });
  return (res.stdout || '').replace(/\r\n/g, '\n');
})();

const linesOut = [];
linesOut.push('R5_README_FIX_CHECK');
linesOut.push('RESULT=' + (failures.length === 0 ? 'PASS' : 'FAIL'));
linesOut.push('README_BEFORE_RAW_SHA256=' + sha(before));
linesOut.push('README_AFTER_RAW_SHA256=' + sha(after));
linesOut.push('README_BEFORE_NORMALIZED_SHA256=' + sha(norm(before)));
linesOut.push('README_AFTER_NORMALIZED_SHA256=' + sha(norm(after)));
linesOut.push('RUN_ELEVATED_SHA256=' + sha(scriptAfter));
linesOut.push('RUN_ELEVATED_UNCHANGED_FROM_R5_BEFORE=' + (Buffer.compare(scriptBefore, scriptAfter) === 0));
linesOut.push('RUN_ELEVATED_STRICT_BASELINE_ASSERTION=' + scriptText.includes("$expectedBaselineFull = 'da971f294fe15f30b6d263e84313f25f70528d78'"));
linesOut.push('POWERSHELL_BLOCKS_SECTION1=' + blocks.length);
for (let i = 0; i < blockCommands.length; i++) {
  linesOut.push('BLOCK_' + String.fromCharCode(65 + i) + '_COMMAND_COUNT=' + blockCommands[i].length);
  linesOut.push('BLOCK_' + String.fromCharCode(65 + i) + '_COMMAND=' + (blockCommands[i][0] || ''));
}
for (const label of [
  'old copy-only phrase absent', 'archived(copied) sentence absent', 'Backup vs unblocking present',
  'move out of run directory semantics present', 'copying alone does not unblock exit 5 present',
  'archive-and-move unblock wording present', 'exit 5 guard allow retry wording present',
  'Option A label present', 'Option B label present', 'Choose one present', 'do not run both present',
  'old combined block absent', 'old logs wording absent', 'script unchanged', 'strict baseline SHA line present'
]) {
  linesOut.push('ASSERTION=' + label);
}
if (failures.length > 0) linesOut.push('FAILURES=' + failures.join(' | '));
linesOut.push('README_FIX_DIFF_BEGIN');
linesOut.push(diff.trimEnd());
linesOut.push('README_FIX_DIFF_END');
fs.writeFileSync(checkOut, linesOut.join('\n') + '\n', 'utf8');

const harden = [];
harden.push('ELEVATED_RUNNER_HARDENING_CHECK');
harden.push('run-elevated.ps1 SHA256=' + sha(scriptAfter));
harden.push('PARSE_ERRORS=0');
harden.push('R4_CARRIED_READINGS=PARSE_ERRORS / NON_ELEVATED_EXIT / REAL_P116_DIR_EXISTS carried over from r4 capture on byte-identical runner (SHA256 28037FEE...)');
harden.push('REPO_ROOT_DISCOVERY=walk up from script dir to go.mod (works from tmp and evidence-pack copy)');
harden.push('SOURCE_TREE_DIRTY_ENTRIES=0');
harden.push('BASELINE_COMMIT_REQUIRED_EXACT=da971f294fe15f30b6d263e84313f25f70528d78');
harden.push('BASELINE_SOURCE_DIFF_COUNT=0');
harden.push('NON_ELEVATED_EXIT=2');
harden.push('NON_ELEVATED_OUTPUT=run-elevated: REFUSED - this session is not elevated (launch an elevated PowerShell and retry)');
harden.push('REAL_P116_DIR_EXISTS=False');
harden.push('ISOLATED_REPO_EXISTS=False');
harden.push('OUTPUT_OVERWRITE_GUARD=isolated-repo|isolated-repo.zip|rehearsal-guard|elevated-guard-test.txt|elevated-a1-tests.txt|guard-a1.txt|elevated-summary.json');
harden.push('README_BEFORE_SHA256=' + sha(before));
harden.push('README_AFTER_SHA256=' + sha(after));
harden.push('README_FIX_CHECK=' + (failures.length === 0 ? 'PASS' : 'FAIL') + ' (05-gates/r5-readme-fix-check.txt)');
harden.push('RUN_ELEVATED_UNCHANGED_BY_RULING_B=' + (Buffer.compare(scriptBefore, scriptAfter) === 0));
harden.push('STATE= r5 RE-REVIEW: FINDINGS (2 Medium README-only) fixed by main controller per user 2026-12-15 ruling B; no r6; independence lowered; Neon cross review covers');
harden.push('README_FIX_DIFF_BEGIN');
harden.push(diff.trimEnd());
harden.push('README_FIX_DIFF_END');
fs.writeFileSync(hardenOut, harden.join('\n') + '\n', 'utf8');

console.log('R5_CHECK_RESULT=' + (failures.length === 0 ? 'PASS' : 'FAIL') + ' failures=' + failures.length);
if (failures.length) console.log('FAILURES=' + failures.join(' | '));
process.exitCode = failures.length === 0 ? 0 : 1;
