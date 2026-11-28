'use strict';
// P100 A/B comparison: after (live, post-fix) vs before-replay (pristine gate.js on the SAME tree).
// Usage: node compare.js <A dir> <B dir>
const fs = require('fs');
const path = require('path');
const crypto = require('crypto');

const A = path.resolve(process.argv[2]); // after
const B = path.resolve(process.argv[3]); // before-replay

const hash = (f) => crypto.createHash('sha256').update(fs.readFileSync(f)).digest('hex').slice(0, 16);
const names = fs.readdirSync(A).filter((n) => !/\.stderr\.txt$/.test(n)).sort();
const rows = [];
let diffCount = 0;
for (const n of names) {
  const fa = path.join(A, n);
  const fb = path.join(B, n);
  if (!fs.existsSync(fb)) {
    rows.push([n, 'MISSING', '-', '-']);
    diffCount += 1;
    continue;
  }
  const ha = hash(fa);
  const hb = hash(fb);
  if (n.endsWith('.exit.txt')) {
    rows.push([n, fs.readFileSync(fa, 'utf8').trim() + ' / ' + fs.readFileSync(fb, 'utf8').trim(), '-', '-']);
    continue;
  }
  const same = ha === hb;
  if (!same) diffCount += 1;
  rows.push([n, same ? 'IDENTICAL' : 'DIFFERS', ha, hb]);
}
for (const n of ['b5-check-base.stderr.txt']) {
  const fa = path.join(A, n);
  const fb = path.join(B, n);
  const same = fs.existsSync(fa) && fs.existsSync(fb) && hash(fa) === hash(fb);
  rows.push([n, same ? 'IDENTICAL' : 'DIFFERS (expected: base row)', fs.existsSync(fa) ? hash(fa) : '-', fs.existsSync(fb) ? hash(fb) : '-']);
}
console.log('| group | sha256(after) | sha256(before-replay) | verdict |');
console.log('|---|---|---|---|');
for (const r of rows) console.log('| ' + r[0] + ' | ' + r[2] + ' | ' + r[3] + ' | ' + r[1] + ' |');
console.log('\nDIFF_COUNT=' + diffCount + ' FILES=' + names.length);
