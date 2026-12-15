'use strict';

// Mechanical old-wording grep for the 8a self-check item 3.
// Targets current live artifacts only; review archives keep verbatim quotes.
const fs = require('fs');
const path = require('path');

const root = path.resolve(__dirname, '..', '..', '..');
const targets = [
  'tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md',
  'tmp/P124-S2-SG8-REVALIDATION-2/01-plan/01-revalidation-plan.md',
  'docs/t027/REMAINING_SLICES.md',
  'docs/t027/REMAINING_SLICES_EN.md',
  'docs/validation/s2-sg8-revalidation-2.md',
  'docs/validation/s2-sg8-revalidation-2_EN.md'
];
const patterns = [
  '按 P123 口径成立',
  'runtime_agent.go:1661',
  'S1 两形态REFUSED',
  '给任一 mutation right 即 REFUSED'
];

let total = 0;
console.log('OLD_WORDING_GREP');
for (const rel of targets) {
  const abs = path.join(root, rel);
  if (!fs.existsSync(abs)) {
    console.log('SKIP_MISSING ' + rel);
    continue;
  }
  const lines = fs.readFileSync(abs, 'utf8').replace(/^\uFEFF/, '').split(/\r?\n/);
  for (let i = 0; i < lines.length; i++) {
    for (const pat of patterns) {
      if (lines[i].includes(pat)) {
        total++;
        console.log('HIT ' + rel + ':' + (i + 1) + ' [' + pat + '] ' + lines[i].slice(0, 160));
      }
    }
  }
}
console.log('TOTAL_HITS=' + total);
process.exitCode = total === 0 ? 0 : 1;
