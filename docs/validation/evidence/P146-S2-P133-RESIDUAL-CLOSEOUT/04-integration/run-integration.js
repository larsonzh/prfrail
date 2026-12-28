// P146 ④ integration runs (raw outputs to tmp/P146.../04-integration).
const fs = require('fs');
const path = require('path');
const cp = require('child_process');

const root = process.cwd();
const out = path.join(root, 'tmp', 'P146-S2-P133-RESIDUAL-CLOSEOUT', '04-integration');
fs.mkdirSync(out, { recursive: true });

function run(name, cmd, args, envExtra, timeoutMs) {
  const start = Date.now();
  const res = cp.spawnSync(cmd, args, {
    cwd: root,
    env: Object.assign({}, process.env, envExtra || {}),
    encoding: 'utf8',
    shell: process.platform === 'win32' && /\.cmd$|^npm$/.test(cmd),
    maxBuffer: 128 * 1024 * 1024,
    timeout: timeoutMs || 40 * 60 * 1000,
  });
  const elapsed = ((Date.now() - start) / 1000).toFixed(1);
  const text = (res.stdout || '') + (res.stderr || '') + '\nEXIT_CODE=' + res.status + '\nELAPSED_SECONDS=' + elapsed + '\n';
  fs.writeFileSync(path.join(out, name + '.txt'), text, 'utf8');
  const tail = text.split('\n').slice(-4).join(' | ');
  console.log(name + ': exit=' + res.status + ' ' + elapsed + 's ' + tail);
}

run('gofmt', 'gofmt.exe', ['-l', '.']);
run('go-build', 'go.exe', ['build', './...']);
run('go-vet', 'go.exe', ['vet', './...']);
run('go-vet-linux', 'go.exe', ['vet', './...'], { GOOS: 'linux' });
run('go-vet-c6slot', 'go.exe', ['vet', '-tags', 'c6slot', './internal/console', './internal/adapters']);
run('contracts', 'npm', ['--prefix', 'tools/contracts', 'test']);
run('go-test-all', 'go.exe', ['test', '-count=1', './...']);
run('gate-tree', process.execPath, ['tools/gates/gate.js', '--all', '--skip-base', '--scope=tree']);
