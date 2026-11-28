'use strict';
// P100 GATES-HYGIENE A/B capture driver (ad-hoc, tmp — not committed).
// usage: node capture.js <outDir> [gatePath]
// default gatePath = tools/gates/gate.js
const fs = require('fs');
const path = require('path');
const { execFileSync } = require('child_process');

const repoRoot = path.resolve(__dirname, '..', '..', '..');
const outDir = path.resolve(process.argv[2] || path.join(__dirname, 'before'));
const gatePath = process.argv[3] || 'tools/gates/gate.js';

fs.mkdirSync(outDir, { recursive: true });

const KEYS = [
  'G1-a', 'G1-b', 'G1', 'G2', 'G3-a', 'G3-b', 'G4a', 'G4b',
  'G5-a', 'G5-b', 'G5-c', 'G5-d', 'G5', 'R2.5', 'G6', 'G7', 'G8', 'G9',
];

function runOne(name, args) {
  let code = 0;
  let stdout = '';
  let stderr = '';
  try {
    stdout = execFileSync('node', [gatePath].concat(args), {
      cwd: repoRoot,
      encoding: 'utf8',
      maxBuffer: 2e8,
      windowsHide: true,
    });
  } catch (e) {
    code = typeof e.status === 'number' ? e.status : -1;
    stdout = e.stdout == null ? '' : String(e.stdout);
    stderr = e.stderr == null ? '' : String(e.stderr);
  }
  fs.writeFileSync(path.join(outDir, name + '.txt'), stdout, 'utf8');
  fs.writeFileSync(path.join(outDir, name + '.exit.txt'), String(code) + '\n', 'utf8');
  if (stderr) fs.writeFileSync(path.join(outDir, name + '.stderr.txt'), stderr, 'utf8');
  process.stdout.write(name + ' exit=' + code + ' bytes=' + Buffer.byteLength(stdout) + '\n');
}

const groups = [
  ['b1-all-tree', ['--all', '--scope=tree']],
  ['b2-all-skipbase-tree', ['--all', '--skip-base', '--scope=tree']],
  ['b3-all-skipbase-index', ['--all', '--skip-base', '--scope=index']],
];
for (const [name, args] of groups) runOne(name, args);
for (const k of KEYS) runOne('b4-check-' + k, ['--check=' + k, '--scope=tree']);

runOne('b5-list', ['--list']);
runOne('b5-check-base', ['--check=base']);
process.stdout.write('DONE outDir=' + outDir + '\n');
