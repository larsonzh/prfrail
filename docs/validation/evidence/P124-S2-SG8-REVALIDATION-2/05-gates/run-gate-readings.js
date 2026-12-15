// P124 capture SELFTEST and three gate scopes into normalized text files.
const cp = require('child_process');
const fs = require('fs');
const path = require('path');

const root = process.cwd();
const outDir = path.join(root, 'tmp', 'P124-S2-SG8-REVALIDATION-2', '05-gates');

function run(file, args) {
  const r = cp.spawnSync(process.execPath, args, {
    cwd: root,
    encoding: 'utf8',
    maxBuffer: 128 * 1024 * 1024,
  });
  const out = ((r.stdout || '') + (r.stderr || '')).replace(/\r\n/g, '\n');
  fs.writeFileSync(path.join(outDir, file), out, 'utf8');
  console.log(file, 'exit=' + r.status, 'hasTotalFail0=' + out.includes('TOTAL_FAIL=0'), 'selftest=' + (out.match(/SELFTEST: PASS \d+\/\d+/) || [''])[0]);
}

run('gate-selftest.txt', ['tools/gates/gate.js', '--selftest']);
for (const scope of ['tree', 'index', 'ci']) {
  run('gate-readings-' + scope + '.txt', ['tools/gates/gate.js', '--all', '--skip-base', '--scope=' + scope]);
}
