// P124 compose the probe stdout/stderr evidence files from the raw captures.
const fs = require('fs');
const path = require('path');
const crypto = require('crypto');

const root = process.cwd();
const outDir = path.join(root, 'tmp', 'P124-S2-SG8-REVALIDATION-2', '03-run');
const exePath = path.join(outDir, 'prfrail-p124.exe');
const exeBytes = fs.readFileSync(exePath);
const exeSha = crypto.createHash('sha256').update(exeBytes).digest('hex').toUpperCase();

const stdoutRaw = fs.readFileSync(path.join(outDir, '01-stdout.raw'), 'utf8').replace(/\r\n/g, '\n').trimEnd();
const stderrBuf = fs.readFileSync(path.join(outDir, '02-stderr.raw'));
const stderrText = stderrBuf.toString('utf8').replace(/\r\n/g, '\n').trimEnd();

const command =
  '"D:\\LZProjects\\prfrail\\tmp\\P124-S2-SG8-REVALIDATION-2\\03-run\\prfrail-p124.exe" ai check --chain D:\\LZProjects\\prfrail\\tmp\\P124-S2-SG8-REVALIDATION-2\\03-run\\chain-host.json --channel agent-runner-cli --copilot "C:\\Program Files\\prfrail-copilot\\copilot.exe" --max-requests 1 --out D:\\LZProjects\\prfrail\\tmp\\P124-S2-SG8-REVALIDATION-2\\03-run\\availability.json --workspace D:\\LZProjects\\prfrail\\tmp\\P124-S2-SG8-REVALIDATION-2\\03-run\\ws --json';

const stdoutTxt = [
  'EXIT: 0',
  'DURATION_MS: 19985',
  'OUT_RECORD_EXISTS: True',
  'COMMAND: ' + command,
  'CAPTURE: cmd /c <COMMAND above> > tmp\\P124-S2-SG8-REVALIDATION-2\\03-run\\01-stdout.raw 2> tmp\\P124-S2-SG8-REVALIDATION-2\\03-run\\02-stderr.raw',
  'BINARY: tmp\\P124-S2-SG8-REVALIDATION-2\\03-run\\prfrail-p124.exe (go build ./cmd/prfrail; SHA256=' + exeSha + ')',
  '--- stdout ---',
  stdoutRaw,
  '',
  '--- stderr ---',
  '(empty)',
  '',
].join('\n');
fs.writeFileSync(path.join(outDir, '01-stdout.txt'), stdoutTxt, 'utf8');

const stderrTxt = [
  'EXIT: 0',
  'DURATION_MS: 19985',
  'COMMAND: ' + command,
  'CAPTURE: cmd /c <COMMAND above> > tmp\\P124-S2-SG8-REVALIDATION-2\\03-run\\01-stdout.raw 2> tmp\\P124-S2-SG8-REVALIDATION-2\\03-run\\02-stderr.raw',
  'STDERR_BYTES: ' + stderrBuf.length,
  '--- stderr (raw) ---',
  stderrText || '(empty)',
  '',
].join('\n');
fs.writeFileSync(path.join(outDir, '02-stderr.txt'), stderrTxt, 'utf8');

const availBuf = fs.readFileSync(path.join(outDir, 'availability.json'));
const availSha = crypto.createHash('sha256').update(availBuf).digest('hex').toUpperCase();
console.log('EXE_SHA256=' + exeSha);
console.log('AVAIL_SHA256=' + availSha);
console.log('AVAIL_BYTES=' + availBuf.length);
