// P124 ④ local validation runner (read-only; captures command output into 04-local-validation.txt).
const cp = require('child_process');
const fs = require('fs');
const path = require('path');

const root = process.cwd();
const outDir = path.join(root, 'tmp', 'P124-S2-SG8-REVALIDATION-2', '05-gates');
const chunks = [];
let allOk = true;

function run(label, command, args, extraEnv, useShell) {
  const started = Date.now();
  const r = cp.spawnSync(command, args, {
    cwd: root,
    encoding: 'utf8',
    maxBuffer: 128 * 1024 * 1024,
    env: Object.assign({}, process.env, extraEnv || {}),
    shell: !!useShell,
  });
  const ms = Date.now() - started;
  const out = (((r.stdout || '') + (r.stderr || ''))).replace(/\r\n/g, '\n').trimEnd();
  const code = r.status === null ? -1 : r.status;
  chunks.push('=== ' + label + ' ===');
  chunks.push('EXIT=' + code + ' DURATION_MS=' + ms);
  chunks.push(out || '(empty)');
  chunks.push('');
  if (code !== 0) allOk = false;
  console.log(label + ' exit=' + code + ' ms=' + ms);
  return { code, out };
}

run('gofmt -l .', 'gofmt', ['-l', '.']);
run('go build ./...', 'go', ['build', './...']);
run('go vet ./...', 'go', ['vet', './...']);
run('go test -count=1 ./...', 'go', ['test', '-count=1', './...']);
run('GOOS=linux go vet ./...', 'go', ['vet', './...'], { GOOS: 'linux', GOARCH: 'amd64' });
run('GOOS=linux go build ./...', 'go', ['build', './...'], { GOOS: 'linux', GOARCH: 'amd64' });
run('npm contracts test', 'npm --prefix tools/contracts test', [], {}, true);

fs.writeFileSync(path.join(outDir, '04-local-validation.txt'), chunks.join('\n'), 'utf8');
console.log('ALL_OK=' + allOk);
process.exit(allOk ? 0 : 1);
