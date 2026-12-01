#!/usr/bin/env node
'use strict';

/**
 * P104 STRATEGIC-READINESS / WP1 -- one-shot table column drift scanner.
 *
 * Read-only survey of every table block under a root (default `docs/`) that reports
 * rows whose cell count differs from the baseline of their own block. The semantics
 * follow DELIVERY_DIRECTIVE 6.3 sub-rule G1-a item 2 ("per-block column comparison")
 * and are kept byte-for-byte equivalent to tools/gates/lib/criteria/g1a.js where the
 * two overlap, so the extra readings below cannot introduce a second definition.
 *
 * COLUMN DEFINITION (identical to g1a.js `cellCount`):
 *   1. remove every escaped pipe sequence `\|` from the raw line (an escaped pipe is
 *      content, not a delimiter);
 *   2. split the remainder on `|`;
 *   3. drop the leading segment when it is empty (a table row starts with `|`);
 *   4. drop the trailing segment when it is empty or whitespace-only (a table row
 *      may end with `|`);
 *   5. the number of remaining segments is the cell count = the column count.
 *   => `| a | b | c | d |` carries 5 pipes and 4 cells.
 *   `pipesRaw` / `pipesAfterUnescape` are diagnostics only. The naive
 *   "pipesAfterUnescape + 1" value is NOT a column count: it also counts the
 *   leading and trailing delimiter positions as if they were empty cells.
 *
 * BLOCK RULES (same as G1-a item 2):
 *   - a table block is a run of consecutive lines that start with `|` at column 0;
 *   - `|`-leading lines inside a fenced code block are skipped; the fence state
 *     machine accepts an opener indented by at most 3 spaces (``` or ~~~) and closes
 *     on the same character, at least as long as the opener, with nothing but
 *     trailing whitespace after the run;
 *   - the block baseline is the first separator row inside the block (every cell,
 *     after trimming, matches ^:?-{3,}:?$ -- 3+ hyphens with optional alignment
 *     colons), otherwise the first row of the block;
 *   - the baseline row itself is never compared against itself.
 *
 * FIX OPTION (A, then C, then B):
 *   A = escape the offending pipes as `\|`. Chosen when an unescaped pipe of the row
 *       sits inside an inline code span, or when the row already contains `\|` AND the
 *       delta is positive (escaping can actually remove the extra cells; it cannot
 *       fix a row that is short of cells).
 *   C = normalise cells. Chosen only when the baseline came from the block's first
 *       row (no separator row, i.e. the header itself is short) and the row carries
 *       more cells than the baseline, so the defect is structural rather than prose.
 *   B = rewrite the wording. Narrative literal pipe whose escaping would damage the
 *       quote.
 *
 * EXIT CODES: 0 = no drift, 1 = drift found (CSV + JSON written), 2 = usage or
 * environment error. Every failure path prints a reason and exits 2.
 *
 * Outputs are restricted to <repoRoot>/tmp/**; any other --out / --json target is a
 * usage error (the script must never write into tracked paths).
 *
 * Usage:
 *   node scan-table-cols.js [--root docs] [--out <csv>] [--json <json>]
 *   node scan-table-cols.js --selfcheck
 *   node scan-table-cols.js --help
 */

const fs = require('fs');
const path = require('path');

const SCRIPT_DIR = __dirname;
const DEFAULT_OUT = path.join(SCRIPT_DIR, 'table-cols.csv');
const DEFAULT_JSON = path.join(SCRIPT_DIR, 'table-cols.json');

const CSV_HEADER = [
  'file',
  'line',
  'blockStart',
  'baselineCols',
  'rowCols',
  'delta',
  'pipesRaw',
  'pipesAfterUnescape',
  'excerpt',
  'fixOption',
];

// Separator row: every cell is 3+ hyphens with optional alignment colons; a trailing
// pipe is optional. Fewer than 3 hyphens never counts, so a data row of single dashes
// cannot hijack the baseline (same rule as g1a.js).
const SEP_RE = /^\|\s*:?-{3,}:?\s*(?:\|\s*:?-{3,}:?\s*)*\|?\s*$/;

// A backtick opener may carry an info string but that string must not contain
// backticks (so a backtick-delimited inline-code line can never open a fence); a
// tilde opener may carry tildes in its info string, per the GFM fence rules.
const OPEN_FENCE_RE = /^ {0,3}(?:`{3,}(?!.*`)|~{3,})/;
const CLOSE_FENCE_RE = /^ {0,3}(`{3,}|~{3,})[ \t]*$/;

class UsageError extends Error {}

function usageText() {
  return [
    'scan-table-cols.js -- P104 WP1 table column drift scanner',
    '',
    'Usage:',
    '  node scan-table-cols.js [--root <dir>] [--out <csv>] [--json <json>]',
    '  node scan-table-cols.js --selfcheck',
    '  node scan-table-cols.js --help',
    '',
    'Options:',
    '  --root <dir>    Markdown tree to scan (default: docs, relative to the cwd)',
    '  --out <csv>     CSV target (default: table-cols.csv next to this script)',
    '  --json <json>   JSON target (default: table-cols.json next to this script)',
    '  --selfcheck     Assert the OB-138 expectation on the CN and EN directives;',
    '                  writes nothing and accepts no --out / --json',
    '  --no-exclude    (test only) scan the root verbatim, bypassing the evidence/tmp exclusions',
    '  --help, -h      Print this text and exit 0',
    '',
    'Exit codes: 0 = no drift, 1 = drift found, 2 = usage or environment error.',
    'Writes are restricted to <repoRoot>/tmp/**.',
    '',
    'Column definition: cells = segments after removing `\\|`, minus the leading empty',
    'segment and the trailing whitespace-only segment (identical to G1-a cellCount).',
    '',
  ].join('\n');
}

function parseArgs(argv) {
  const opts = {
    root: 'docs',
    out: DEFAULT_OUT,
    json: DEFAULT_JSON,
    help: false,
    selfcheck: false,
    noExclude: false,
  };
  for (let i = 0; i < argv.length; i += 1) {
    const arg = argv[i];
    if (arg === '--help' || arg === '-h') {
      opts.help = true;
      continue;
    }
    if (arg === '--selfcheck') {
      opts.selfcheck = true;
      continue;
    }
    if (arg === '--no-exclude') {
      opts.noExclude = true;
      continue;
    }
    const eq = arg.indexOf('=');
    const name = eq === -1 ? arg : arg.slice(0, eq);
    let value = eq === -1 ? null : arg.slice(eq + 1);
    if (name === '--root' || name === '--out' || name === '--json') {
      if (value === null) {
        i += 1;
        if (i >= argv.length) throw new UsageError('missing value for ' + name);
        value = argv[i];
      }
      if (value === '') throw new UsageError('empty value for ' + name);
      if (name === '--root') opts.root = value;
      if (name === '--out') opts.out = value;
      if (name === '--json') opts.json = value;
      continue;
    }
    throw new UsageError('unknown argument: ' + arg);
  }
  return opts;
}

function toPosix(p) {
  return p.replace(/\\/g, '/');
}

function findRepoRoot(start) {
  let cur = path.resolve(start);
  for (;;) {
    if (fs.existsSync(path.join(cur, '.git')) || fs.existsSync(path.join(cur, 'go.mod'))) {
      return cur;
    }
    const parent = path.dirname(cur);
    if (parent === cur) return null;
    cur = parent;
  }
}

let excludeEnabled = true;

function isExcluded(absPath) {
  if (!excludeEnabled) return false;
  // Case-insensitive and separator-normalised: `TMP`, `Tmp`, `Docs\Validation\Evidence`
  // must not slip past the exclusions on case-insensitive file systems (Windows/macOS).
  const p = toPosix(absPath).toLowerCase();
  return p.includes('/docs/validation/evidence') || p.includes('/tmp/') || p.endsWith('/tmp');
}

function collectMarkdown(dir, out) {
  const entries = fs.readdirSync(dir, { withFileTypes: true });
  entries.sort((a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0));
  for (const entry of entries) {
    const abs = path.join(dir, entry.name);
    if (isExcluded(abs)) continue;
    if (entry.isSymbolicLink()) continue;
    if (entry.isDirectory()) {
      collectMarkdown(abs, out);
      continue;
    }
    if (entry.isFile() && entry.name.endsWith('.md')) out.push(abs);
  }
}

function stripEscapedPipes(line) {
  return line.split('\\|').join('');
}

function cellCount(line) {
  const unescaped = stripEscapedPipes(line);
  let segs = unescaped.split('|');
  if (segs.length > 1 && segs[0] === '') segs = segs.slice(1);
  if (segs.length > 1 && /^\s*$/.test(segs[segs.length - 1])) segs = segs.slice(0, -1);
  return segs.length;
}

function countPipes(line) {
  let n = 0;
  for (let i = 0; i < line.length; i += 1) {
    if (line[i] === '|') n += 1;
  }
  return n;
}

// Marks every character that belongs to an inline code span. A run of n backticks
// opens the span and the next run of exactly n backticks closes it; unmatched runs
// stay literal. Only used to classify the fix option, never to count columns.
function inlineCodeMask(line) {
  const mask = new Array(line.length).fill(false);
  let i = 0;
  while (i < line.length) {
    if (line[i] !== '`') {
      i += 1;
      continue;
    }
    let openEnd = i;
    while (openEnd < line.length && line[openEnd] === '`') openEnd += 1;
    const len = openEnd - i;
    let scan = openEnd;
    let closeAt = -1;
    while (scan < line.length) {
      if (line[scan] === '`') {
        let runEnd = scan;
        while (runEnd < line.length && line[runEnd] === '`') runEnd += 1;
        if (runEnd - scan === len) {
          closeAt = scan;
          break;
        }
        scan = runEnd;
        continue;
      }
      scan += 1;
    }
    if (closeAt === -1) {
      i = openEnd;
      continue;
    }
    for (let x = i; x < closeAt + len && x < line.length; x += 1) mask[x] = true;
    i = closeAt + len;
  }
  return mask;
}

function pickFixOption(line, info) {
  const mask = inlineCodeMask(line);
  const hasEscapedPipe = line.includes('\\|');
  for (let i = 0; i < line.length; i += 1) {
    if (line[i] === '\\') {
      i += 1;
      continue;
    }
    if (line[i] === '|' && mask[i]) return 'A';
  }
  if (hasEscapedPipe && info.delta > 0) return 'A';
  if (info.baselineSource === 'first-row' && info.delta > 0) return 'C';
  return 'B';
}

function excerpt(line) {
  const text = line.trim();
  return text.length > 200 ? text.slice(0, 200) + '...' : text;
}

function scanText(relFile, text) {
  const lines = text.split(/\r?\n/);
  const rows = [];
  let openFence = null;
  let block = [];

  const flush = () => {
    if (block.length === 0) return;
    let baseIndex = -1;
    let baselineSource = 'first-row';
    for (let i = 0; i < block.length; i += 1) {
      if (SEP_RE.test(block[i].text)) {
        baseIndex = i;
        baselineSource = 'separator';
        break;
      }
    }
    if (baseIndex === -1) baseIndex = 0;
    const baselineCols = cellCount(block[baseIndex].text);
    const blockStart = block[0].n;
    for (let i = 0; i < block.length; i += 1) {
      if (i === baseIndex) continue;
      const line = block[i].text;
      const rowCols = cellCount(line);
      if (rowCols === baselineCols) continue;
      const delta = rowCols - baselineCols;
      const unescaped = stripEscapedPipes(line);
      rows.push({
        file: relFile,
        line: block[i].n,
        blockStart,
        baselineCols,
        rowCols,
        delta,
        pipesRaw: countPipes(line),
        pipesAfterUnescape: countPipes(unescaped),
        excerpt: excerpt(line),
        fixOption: pickFixOption(line, { delta, baselineSource }),
      });
    }
    block = [];
  };

  for (let i = 0; i < lines.length; i += 1) {
    const line = lines[i];
    const opener = OPEN_FENCE_RE.exec(line);
    if (opener) {
      flush();
      const run = opener[0].trimStart();
      const marker = run[0];
      if (openFence === null) {
        openFence = { marker, len: run.length };
      } else if (marker === openFence.marker && run.length >= openFence.len && CLOSE_FENCE_RE.test(line)) {
        openFence = null;
      }
      continue;
    }
    if (openFence !== null) continue;
    if (line.startsWith('|')) {
      block.push({ n: i + 1, text: line });
    } else {
      flush();
    }
  }
  flush();
  return rows;
}

function runScan(rootArg, repoRoot) {
  const rootAbs = path.resolve(process.cwd(), rootArg);
  let stat;
  try {
    stat = fs.statSync(rootAbs);
  } catch (err) {
    throw new UsageError('root not found: ' + rootAbs);
  }
  if (!stat.isDirectory()) throw new UsageError('root is not a directory: ' + rootAbs);
  const files = [];
  try {
    collectMarkdown(rootAbs, files);
  } catch (err) {
    throw new UsageError('cannot read root ' + rootAbs + ': ' + (err && err.message ? err.message : err));
  }
  const relOf = (abs) => {
    const rel = path.relative(repoRoot, abs);
    return toPosix(rel.startsWith('..') ? path.relative(rootAbs, abs) : rel);
  };
  const rows = [];
  for (const file of files) {
    let text;
    try {
      text = fs.readFileSync(file, 'utf8');
      if (text.charCodeAt(0) === 0xfeff) text = text.slice(1);
    } catch (err) {
      throw new UsageError('cannot read ' + file + ': ' + (err && err.message ? err.message : err));
    }
    rows.push(...scanText(relOf(file), text));
  }
  rows.sort((a, b) => {
    if (a.file !== b.file) return a.file < b.file ? -1 : 1;
    return a.line - b.line;
  });
  return { rows, fileCount: files.length, rootAbs };
}

function assertWritableOutput(target, repoRoot) {
  const abs = path.resolve(process.cwd(), target);
  const allowed = path.join(repoRoot, 'tmp');
  const rel = path.relative(allowed, abs);
  if (rel === '' || rel.startsWith('..') || path.isAbsolute(rel)) {
    throw new UsageError('refusing to write outside ' + toPosix(allowed) + ': ' + toPosix(abs));
  }
  return abs;
}

function csvField(value) {
  const s = String(value);
  if (/[",\r\n]/.test(s)) return '"' + s.replace(/"/g, '""') + '"';
  return s;
}

function writeOutputs(rows, outAbs, jsonAbs) {
  const lines = [CSV_HEADER.join(',')];
  for (const r of rows) {
    lines.push(
      [
        r.file,
        r.line,
        r.blockStart,
        r.baselineCols,
        r.rowCols,
        r.delta > 0 ? '+' + r.delta : String(r.delta),
        r.pipesRaw,
        r.pipesAfterUnescape,
        r.excerpt,
        r.fixOption,
      ]
        .map(csvField)
        .join(',')
    );
  }
  try {
    fs.mkdirSync(path.dirname(outAbs), { recursive: true });
    fs.mkdirSync(path.dirname(jsonAbs), { recursive: true });
    fs.writeFileSync(outAbs, lines.join('\n') + '\n', 'utf8');
    fs.writeFileSync(jsonAbs, JSON.stringify(rows, null, 2) + '\n', 'utf8');
  } catch (err) {
    throw new UsageError('cannot write output: ' + (err && err.message ? err.message : err));
  }
}

// The OB-138 expectation of the 1-arch design is pinned here so the scanner cannot
// silently drift away from G1-a semantics. baselineCols / rowCols / delta follow the
// cells definition documented at the top of this file; the design note quotes
// baselineCols=4 together with rowCols=9, which are two different conventions, so the
// selfcheck pins the G1-a-consistent pair and the tester rules on the discrepancy.
function selfcheck(repoRoot) {
  const { rows, fileCount } = runScan(path.join(repoRoot, 'docs'), repoRoot);
  const checks = [];
  const targets = [
    { file: 'docs/DELIVERY_DIRECTIVE.md', label: 'CN' },
    { file: 'docs/DELIVERY_DIRECTIVE_EN.md', label: 'EN' },
  ];
  for (const target of targets) {
    const hit = rows.find((r) => r.file === target.file && r.excerpt.includes('OB-138'));
    if (!hit) {
      checks.push({ ok: false, detail: target.label + ': OB-138 row not reported' });
      continue;
    }
    const expected = {
      baselineCols: 4,
      rowCols: 7,
      delta: 3,
      pipesRaw: 8,
      pipesAfterUnescape: 8,
      fixOption: 'A',
    };
    const diffs = Object.keys(expected).filter((k) => hit[k] !== expected[k]);
    if (diffs.length === 0) {
      checks.push({
        ok: true,
        detail:
          target.label +
          ': line ' +
          hit.line +
          ' baselineCols=4 rowCols=7 delta=+3 pipesRaw=8 pipesAfterUnescape=8 fixOption=A',
      });
    } else {
      checks.push({
        ok: false,
        detail:
          target.label +
          ': line ' +
          hit.line +
          ' mismatch ' +
          diffs.map((k) => k + '=' + hit[k] + ' want ' + expected[k]).join(', '),
      });
    }
  }
  const leaked = rows.filter((r) => r.file.includes('docs/validation/evidence/') || r.file.includes('/tmp/'));
  checks.push({
    ok: leaked.length === 0,
    detail: 'exclusion: evidence tree and tmp hits = ' + leaked.length,
  });
  checks.push({ ok: fileCount > 0, detail: 'markdown files scanned = ' + fileCount });
  for (const c of checks) {
    process.stdout.write('SELFCHECK ' + (c.ok ? 'PASS' : 'FAIL') + ' ' + c.detail + '\n');
  }
  return checks.every((c) => c.ok);
}

function main(argv) {
  const opts = parseArgs(argv);
  excludeEnabled = !opts.noExclude;
  if (opts.help) {
    process.stdout.write(usageText());
    return 0;
  }
  const repoRoot = findRepoRoot(SCRIPT_DIR) || findRepoRoot(process.cwd());
  if (!repoRoot) throw new UsageError('cannot locate repo root (no .git or go.mod above the script)');
  if (opts.selfcheck) {
    if (opts.out !== DEFAULT_OUT || opts.json !== DEFAULT_JSON) {
      throw new UsageError('--selfcheck writes nothing; drop --out / --json');
    }
    return selfcheck(repoRoot) ? 0 : 1;
  }
  const outAbs = assertWritableOutput(opts.out, repoRoot);
  const jsonAbs = assertWritableOutput(opts.json, repoRoot);
  if (outAbs === jsonAbs) throw new UsageError('--out and --json must differ');
  const result = runScan(opts.root, repoRoot);
  writeOutputs(result.rows, outAbs, jsonAbs);
  process.stdout.write('scanned ' + result.fileCount + ' markdown file(s) under ' + toPosix(result.rootAbs) + '\n');
  process.stdout.write(
    'drift rows: ' + result.rows.length + ' -> ' + toPosix(outAbs) + ', ' + toPosix(jsonAbs) + '\n'
  );
  return result.rows.length === 0 ? 0 : 1;
}

try {
  process.exitCode = main(process.argv.slice(2));
} catch (err) {
  const message = err && err.message ? err.message : String(err);
  process.stderr.write('scan-table-cols: ' + message + '\n');
  if (err instanceof UsageError) process.stderr.write('run with --help for usage\n');
  process.exitCode = 2;
}
