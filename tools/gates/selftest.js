'use strict';

/**
 * tools/gates/selftest.js - in-process assertions over tools/gates/testdata/**.
 *
 * Every assertion is named, so a broken fixture or a weakened criterion turns the
 * suite red. Coverage (architecture design section 6):
 *   T1, T2, T4, T5, T6, T7, T8, T9, T10, T11, T13, T14, T15, T16, T17, T18 + G7-d
 *   + T19-T28 (G6-5 section-reference resolution, G6-6 ledger status closed set)
 *   + T29-T42, T61-T67 (G5-b closed set, plus the G5-a 2 empty-value division of labour).
 *   + T114-T118 (G4b corpus enumeration decoupled from the index, OB-120).
 *   + T119-T124 (G1(e2) / G5(e2) in-block completion-record rows, v1.64; T121-T122 add the
 *     recorded counters, the no-heading branch, nearest-heading binding and the EN field name;
 *     T123 adds the `x{,_EN}.md` brace-shorthand expansion, its unresolved side and the
 *     unexpandable two-group form that must stay a visible skip; T124 guards the stem-less
 *     group against an EMPTY reference and pins extractor parity on the brace-free path).
 *   + T132a-T132c (the three gemini-4-* members P87 appended to the section 2.2 modelId
 *     closed set, plus the load-bearing mutation of the `gemini-4-carbon` member).
 *   + T180-T189 (G7-g ③ dispatch existence, P119 DIRECTIVE-REVIEW-DISPATCH; the four
 *     absence states, the exemption / historical channels, shape anchoring, the
 *     five-column, fence and fenced-heading guards and five load-bearing mutations).
 * T3 (defect A1 against commit b738e6b) and T12 (defect C1 against commit 1b01115)
 * need real git ranges and are therefore executed as recorded evidence:
 *   node tools/gates/gate.js --check=G6 --scope=range:b738e6b^..b738e6b
 *   node tools/gates/gate.js --check=G6 --scope=range:9f68a52^..9f68a52
 *   node tools/gates/gate.js --check=G7 --scope=range:1b01115^..1b01115
 *
 * Run: node tools/gates/selftest.js   (or: node tools/gates/gate.js --selftest)
 */

const fs = require('fs');
const path = require('path');
const cp = require('child_process');
const crypto = require('crypto');

const {
  discoverRepoRoot,
  decodeBuffer,
  isEvidenceTree,
  resolveWhitelistSource,
  whitelistSourceLabel,
  resolveRepoArtifact,
  createContext,
  UsageError,
  EMPTY_TREE,
} = require('./lib/ctx');
const { createReport } = require('./lib/report');
const G1A = require('./lib/criteria/g1a');
const G2 = require('./lib/criteria/g2');
const G4A = require('./lib/criteria/g4a');
const G3A = require('./lib/criteria/g3a');
const G6 = require('./lib/criteria/g6');
const G1 = require('./lib/criteria/g1');
const G5 = require('./lib/criteria/g5');
const G7 = require('./lib/criteria/g7');
const G8 = require('./lib/criteria/g8');
const G9 = require('./lib/criteria/g9');
const G4B = require('./lib/criteria/g4b');
const G5A = require('./lib/criteria/g5a');
const G5B = require('./lib/criteria/g5b');
const G5C = require('./lib/criteria/g5c');
const G5D = require('./lib/criteria/g5d');
const BASE_CACHE = require('./lib/baseCache');

/**
 * gate.js assigns `module.exports` at the END of its body, so a top-level require here
 * returns the pre-assignment object whenever gate.js is the entry point (`--selftest`).
 * Resolve it at call time instead, after the first await inside runTests().
 */
function gateApi() {
  return require('./gate');
}

/**
 * P92 GATES-SELFTEST-SPLIT: the repository root is a pure function of `__dirname`
 * (every call site passes the same argument), so probing it once per process is
 * equivalent to probing it 23 times - and it removes ~410 `git rev-parse
 * --show-toplevel` child processes (~76 s of wall clock) from a suite run.
 *
 * Constraint: this suite never calls `process.chdir` and never relocates the work
 * tree, so the memo cannot go stale inside one run. A future test that depends on a
 * changed cwd MUST call `discoverRepoRoot` directly instead of this helper.
 */
let memoRepoRoot = null;
function selftestRepoRoot() {
  if (memoRepoRoot === null) memoRepoRoot = discoverRepoRoot(__dirname);
  return memoRepoRoot;
}

const FIXTURES_DIR = path.join(__dirname, 'testdata', 'fixtures');
const HISTORICAL_DIR = path.join(__dirname, 'testdata', 'historical');

const FIXTURES = {
  'g6-1-pending': { disk: 'g6-1-pending-done.txt', virtual: 'docs/t027/fixture-g6-1-pending.md' },
  'g6-1-ob11': { disk: 'g6-1-ob11-row.txt', virtual: 'docs/t027/fixture-g6-1-ob11.md' },
  'g6-2-cost': { disk: 'g6-2-cost-clauses.txt', virtual: 'docs/t027/fixture-g6-2-cost.md' },
  'g6-3-legal': { disk: 'g6-3-legal-run-id.txt', virtual: 'docs/t027/fixture-g6-3-legal.md' },
  'g6-3-bad': { disk: 'g6-3-placeholder-run-id.txt', virtual: 'docs/t027/fixture-g6-3-placeholder.md' },
  'g6-4-literals': { disk: 'g6-4-expiring-literals.txt', virtual: 'docs/t027/fixture-g6-4-literals.md' },
  'g7-a': { disk: 'g7-a-no-artifacts.txt', virtual: 'docs/validation/fixture-g7-a-no-artifacts.md' },
  'g7-b-bad': { disk: 'g7-b-no-disposition.txt', virtual: 'docs/validation/fixture-g7-b-no-disposition.md' },
  'g7-b-good': { disk: 'g7-ok-report.txt', virtual: 'docs/validation/fixture-g7-ok-report.md' },
  'g7-c': { disk: 'g7-c-finding-row.txt', virtual: 'docs/validation/fixture-g7-c-finding-row.md' },
  'g7-d': { disk: 'g7-d-stopped-state.txt', virtual: 'docs/validation/fixture-g7-d-stopped-state.md' },
  // G6-5 / G6-6 (slice DIRECTIVE-REVIEW-SATURATION, v1.13). The `_EN` fixture MUST end in
  // `_EN.md`: the criterion picks its word table with `/_EN\.md$/i`.
  'g6-5-legal-refs': { disk: 'g6-5-legal-refs.txt', virtual: 'docs/t027/fixture-g6-5-legal-refs.md' },
  'g6-5-dangling-ref': { disk: 'g6-5-dangling-ref.txt', virtual: 'docs/t027/fixture-g6-5-dangling-ref.md' },
  'g6-5-c1-v31-table': { disk: 'g6-5-c1-v31-table.txt', virtual: 'docs/t027/fixture-g6-5-c1-v31-table.md' },
  'g6-5-outside': { disk: 'g6-5-outside.txt', virtual: 'docs/t027/fixture-g6-5-outside.md' },
  'g6-5-excluded-ref': { disk: 'g6-5-excluded-ref.txt', virtual: 'docs/t027/fixture-g6-5-excluded-ref.md' },
  'g6-6-legal-status': { disk: 'g6-6-legal-status.txt', virtual: 'docs/t027/fixture-g6-6-legal-status.md' },
  'g6-6-legacy-status': { disk: 'g6-6-legacy-status.txt', virtual: 'docs/t027/fixture-g6-6-legacy-status.md' },
  'g6-6-en-status': { disk: 'g6-6-en-status.txt', virtual: 'docs/t027/fixture-g6-6-en-status_EN.md' },
  // G5-a / G5-b (slice DIRECTIVE-MODEL-LISTS, v1.18). G5-b moved from a blacklist regex
  // to the section 2.2 whitelist closed set, and these fixtures are its first coverage
  // in this suite; `g5b-empty-value` additionally pins the G5-a 2 division of labour.
  'g5b-closed-set-legal': { disk: 'g5b-closed-set-legal.txt', virtual: '.github/agents/fixture-g5b-closed-set-legal.agent.md' },
  'g5b-legal-nokey': { disk: 'g5b-legal-nokey.txt', virtual: '.github/agents/fixture-g5b-legal-nokey.agent.md' },
  'g5b-illegal-kimi': { disk: 'g5b-illegal-kimi.txt', virtual: '.github/agents/fixture-g5b-illegal-kimi.agent.md' },
  'g5b-illegal-case': { disk: 'g5b-illegal-case.txt', virtual: '.github/agents/fixture-g5b-illegal-case.agent.md' },
  'g5b-illegal-quoted': { disk: 'g5b-illegal-quoted.txt', virtual: '.github/agents/fixture-g5b-illegal-quoted.agent.md' },
  'g5b-illegal-multi': { disk: 'g5b-illegal-multi.txt', virtual: '.github/agents/fixture-g5b-illegal-multi.agent.md' },
  'g5b-illegal-legacy': { disk: 'g5b-illegal-legacy.txt', virtual: '.github/agents/fixture-g5b-illegal-legacy.agent.md' },
  'g5b-empty-value': { disk: 'g5b-empty-value.txt', virtual: '.github/agents/fixture-g5b-empty-value.agent.md' },
  'g5b-body-only': { disk: 'g5b-body-only.txt', virtual: '.github/agents/fixture-g5b-body-only.agent.md' },
  'g5b-legal-trailing-space': { disk: 'g5b-legal-trailing-space.txt', virtual: '.github/agents/fixture-g5b-legal-trailing-space.agent.md' },
  'g5b-illegal-inline-comment': { disk: 'g5b-illegal-inline-comment.txt', virtual: '.github/agents/fixture-g5b-illegal-inline-comment.agent.md' },
  'g5b-closed-set-legal-sol': { disk: 'g5b-closed-set-legal-sol.txt', virtual: '.github/agents/fixture-g5b-closed-set-legal-sol.agent.md' },
  'g5b-closed-set-legal-luna': { disk: 'g5b-closed-set-legal-luna.txt', virtual: '.github/agents/fixture-g5b-closed-set-legal-luna.agent.md' },
  // P81 DIRECTIVE-MODEL-UPGRADE: the renamed members are load-bearing, and the two
  // retired identifiers must not sneak back into the closed set.
  'g5b-closed-set-legal-mai': { disk: 'g5b-closed-set-legal-mai.txt', virtual: '.github/agents/fixture-g5b-closed-set-legal-mai.agent.md' },
  'g5b-illegal-retired-sol': { disk: 'g5b-illegal-retired-sol.txt', virtual: '.github/agents/fixture-g5b-illegal-retired-sol.agent.md' },
  'g5b-illegal-retired-mai': { disk: 'g5b-illegal-retired-mai.txt', virtual: '.github/agents/fixture-g5b-illegal-retired-mai.agent.md' },
  // P87 DIRECTIVE-REVIEW-MODEL-POLICY: the three gemini-4-* members joined the section 2.2
  // modelId closed set, so each positive member gets its own fixture and the neighbouring
  // but unlisted `gemini-4-pro` gets the negative one.
  'g5b-closed-set-legal-neon': { disk: 'g5b-closed-set-legal-neon.txt', virtual: '.github/agents/fixture-g5b-closed-set-legal-neon.agent.md' },
  'g5b-closed-set-legal-carbon': { disk: 'g5b-closed-set-legal-carbon.txt', virtual: '.github/agents/fixture-g5b-closed-set-legal-carbon.agent.md' },
  'g5b-closed-set-legal-hydrogen': { disk: 'g5b-closed-set-legal-hydrogen.txt', virtual: '.github/agents/fixture-g5b-closed-set-legal-hydrogen.agent.md' },
  'g5b-illegal-gemini-unknown': { disk: 'g5b-illegal-gemini-unknown.txt', virtual: '.github/agents/fixture-g5b-illegal-gemini-unknown.agent.md' },
  // GLM members (slice DIRECTIVE-GLM-LANDING, v1.26). Two positive fixtures pin the two new
  // closed-set members; two negative fixtures pin case sensitivity and the R2.2 boundary (a
  // qualified call string is not the `modelId`), matching the existing g5b-* shape.
  'g5b-closed-set-legal-glm': { disk: 'g5b-closed-set-legal-glm.txt', virtual: '.github/agents/fixture-g5b-closed-set-legal-glm.agent.md' },
  'g5b-closed-set-legal-glm-flash': { disk: 'g5b-closed-set-legal-glm-flash.txt', virtual: '.github/agents/fixture-g5b-closed-set-legal-glm-flash.agent.md' },
  'g5b-illegal-glm-case': { disk: 'g5b-illegal-glm-case.txt', virtual: '.github/agents/fixture-g5b-illegal-glm-case.agent.md' },
  'g5b-illegal-glm-qualified': { disk: 'g5b-illegal-glm-qualified.txt', virtual: '.github/agents/fixture-g5b-illegal-glm-qualified.agent.md' },
  // G8 frozen-evidence-pack fixtures (slice DIRECTIVE-EVIDENCE-SCOPE, v1.24). Each is a
  // JSON descriptor `{name, pack, files, sumsFrom?, expect}`: `files` maps a
  // repository-relative virtual path to content, `pack` is the virtual pack root and the
  // base for the pack-relative `sumsFrom` list and `{{sha256:<rel>}}` values. Positive
  // fixtures compute their SHA256SUMS hashes at load time, so a hardcoded digest cannot rot.
  'g8-ok-pack': { disk: 'g8-ok-pack.json', g8: 'g8-ok-pack.json' },
  'g8-a-member': { disk: 'g8-a-member.json', g8: 'g8-a-member.json' },
  'g8-a-freedom-list': { disk: 'g8-a-freedom-list.json', g8: 'g8-a-freedom-list.json' },
  'g8-a-registered': { disk: 'g8-a-registered.json', g8: 'g8-a-registered.json' },
  'g8-a-stray-root': { disk: 'g8-a-stray-root.json', g8: 'g8-a-stray-root.json' },
  'g8-b-missing-list': { disk: 'g8-b-missing-list.json', g8: 'g8-b-missing-list.json' },
  'g8-b-unlisted-payload': { disk: 'g8-b-unlisted-payload.json', g8: 'g8-b-unlisted-payload.json' },
  'g8-b-hash-mismatch': { disk: 'g8-b-hash-mismatch.json', g8: 'g8-b-hash-mismatch.json' },
  'g8-b-untracked-conflict': { disk: 'g8-b-untracked-conflict.json', g8: 'g8-b-untracked-conflict.json' },
  'g8-b-backslash-sums': { disk: 'g8-b-backslash-sums.json', g8: 'g8-b-backslash-sums.json' },
  'g8-c-ok': { disk: 'g8-c-ok.json', g8: 'g8-c-ok.json' },
  'g8-c-bad-hash': { disk: 'g8-c-bad-hash.json', g8: 'g8-c-bad-hash.json' },
  'g8-c-no-section': { disk: 'g8-c-no-section.json', g8: 'g8-c-no-section.json' },
  'g8-d-ok': { disk: 'g8-d-ok.json', g8: 'g8-d-ok.json' },
  'g8-d-missing-basis': { disk: 'g8-d-missing-basis.json', g8: 'g8-d-missing-basis.json' },
  'exclusion-positive': { disk: 'exclusion-positive.json', g8: 'exclusion-positive.json' },
  'exclusion-negative': { disk: 'exclusion-negative.json', g8: 'exclusion-negative.json' },
  // T50-T58 fixtures (slice DIRECTIVE-EVIDENCE-SCOPE, tester hardening). Same JSON
  // descriptor shape as the G8 fixtures above.
  'g8-t50-in-tree': { disk: 'g8-t50-in-tree.json', g8: 'g8-t50-in-tree.json' },
  'g8-t50-outside': { disk: 'g8-t50-outside.json', g8: 'g8-t50-outside.json' },
  'g8-bom-in-tree': { disk: 'g8-bom-in-tree.json', g8: 'g8-bom-in-tree.json' },
  'g8-bom-outside': { disk: 'g8-bom-outside.json', g8: 'g8-bom-outside.json' },
  'g8-b-malformed-sums': { disk: 'g8-b-malformed-sums.json', g8: 'g8-b-malformed-sums.json' },
  'g8-b-manifest-truncated': { disk: 'g8-b-manifest-truncated.json', g8: 'g8-b-manifest-truncated.json' },
  'g8-c-arch-not-in-payload': { disk: 'g8-c-arch-not-in-payload.json', g8: 'g8-c-arch-not-in-payload.json' },
  'g8-c-arch-not-in-sums': { disk: 'g8-c-arch-not-in-sums.json', g8: 'g8-c-arch-not-in-sums.json' },
  'g8-d-body-only': { disk: 'g8-d-body-only.json', g8: 'g8-d-body-only.json' },
  'g8-d-bad-sha': { disk: 'g8-d-bad-sha.json', g8: 'g8-d-bad-sha.json' },
  'g8-a-real-registered': { disk: 'g8-a-real-registered.json', g8: 'g8-a-real-registered.json' },
};

/**
 * Fixture files are deliberately NOT named `*.md` on disk. The criteria select their
 * targets by extension (G6: every changed `.md`; G7: changed `docs/validation/*.md`),
 * so a `.md` fixture would be judged by a plain `--scope=tree` run as if it were a real
 * ledger/report - the runner would report its own intentionally-violating test data as
 * a defect and the tree run could never be green. The selftest maps each fixture onto a
 * virtual `.md` path, so the criteria still see `.md` content. The invariant below keeps
 * that convention mechanical.
 */
const FIXTURE_DISK_MUST_NOT_BE_MD = true;

const ALL_SUBCHECKS = [...G6.subchecks, ...G7.subchecks, ...G8.subchecks].map((s) => s.id);

/**
 * Expected FAIL id set for the whole fixture corpus (regression anchor, T13).
 * G6-5 / G6-6 joined the anchor with their intentionally-violating fixtures
 * (`g6-5-dangling-ref`, `g6-6-legacy-status`): every corpus FAIL id must be one the suite
 * declares as expected, so a new criterion slipping into the corpus is caught here.
 *
 * The anchor vocabulary is `ALL_SUBCHECKS` (G6 / G7 / G8 sub-checks only; G1-a / G2 / G4a /
 * G4b are single-module criteria asserted directly in T47). DIRECTIVE-EVIDENCE-SCOPE (v1.24)
 * added the four G8 ids, from the intentionally broken G8 fixtures (stray root / missing
 * list / unlisted payload / hash mismatch / untracked collision / missing basis) plus the
 * tree-level `exclusion-positive` probe path (not a pack member / not a freedom-list).
 */
const EXPECTED_CORPUS_FAILS = [
  'G6-1',
  'G6-3',
  'G6-4',
  'G6-5',
  'G6-6',
  'G7-a',
  'G7-b',
  'G7-c',
  'G7-d',
  'G8-a',
  'G8-b',
  'G8-c',
  'G8-d',
];

const CHECKS = [];
/** Every declared mutation is logged so a stale one (no-op) turns the suite red. */
const MUTATION_LOG = [];
/**
 * Non-blocking context lines. Used when an assertion can NOT be evaluated in the
 * current clone (a shallow clone lacks the historical commit a recorded-evidence
 * assertion needs): the suite prints an explicit INFO line and moves on instead of
 * turning red for an environment it does not control (batch 2g robustness).
 */
const INFOS = [];

function check(name, ok, detail) {
  CHECKS.push({ name, ok: !!ok, detail: detail === undefined ? '' : String(detail) });
}

function info(name, detail) {
  INFOS.push({ name, detail: detail === undefined ? '' : String(detail) });
}

/** `git rev-parse --verify --quiet <rev>^{commit}` - is the object in this clone? */
function revAvailable(repoRoot, rev) {
  const r = cp.spawnSync('git', ['rev-parse', '--verify', '--quiet', rev + '^{commit}'], {
    cwd: repoRoot,
    encoding: 'utf8',
    windowsHide: true,
  });
  return r.status === 0;
}

function fixtureText(key) {
  return decodeBuffer(fs.readFileSync(path.join(FIXTURES_DIR, FIXTURES[key].disk)));
}

/** Lowercase sha256 hex of a Buffer (the G8 fixture loader computes real digests). */
function sha256Hex(buf) {
  return crypto.createHash('sha256').update(buf).digest('hex');
}

/**
 * Load a G8 JSON fixture into `{ pack, texts }`.
 *
 *   files     repository-relative virtual path -> content
 *   pack      repository-relative pack root (also the base for pack-relative values)
 *   sumsFrom  pack-relative payload paths; their REAL sha256 is computed here and written
 *             into `<pack>/SHA256SUMS.txt`, so a positive fixture never hardcodes a digest.
 *   {{sha256:<rel>}} in any content is replaced by the real hash of `<pack>/<rel>`.
 */
function loadG8Fixture(key) {
  const spec = JSON.parse(decodeBuffer(fs.readFileSync(path.join(FIXTURES_DIR, FIXTURES[key].g8))));
  const pack = spec.pack;
  const texts = new Map();
  for (const repoRel of Object.keys(spec.files || {})) texts.set(repoRel, spec.files[repoRel]);
  const digestOf = (repoRel) => sha256Hex(Buffer.from(texts.has(repoRel) ? texts.get(repoRel) : '', 'utf8'));
  if (Array.isArray(spec.sumsFrom)) {
    const lines = spec.sumsFrom
      .slice()
      .sort()
      .map((rel) => sha256Hex(Buffer.from(texts.get(pack + '/' + rel) || '', 'utf8')) + '  ' + rel);
    texts.set(pack + '/SHA256SUMS.txt', lines.join('\n') + '\n');
  }
  for (const [repoRel, text] of [...texts.entries()]) {
    if (!text.includes('{{sha256:')) continue;
    texts.set(repoRel, text.replace(/\{\{sha256:([^}]+)\}\}/g, (_, rel) => digestOf(pack + '/' + rel)));
  }
  return { pack, texts, spec };
}

function historicalLines(name) {
  return decodeBuffer(fs.readFileSync(path.join(HISTORICAL_DIR, name)))
    .split('\n')
    .filter((l) => l.trim() && !l.startsWith('#'));
}

function applyMutation(text, m) {
  const before = text;
  let out = text;
  if (m.op === 'replace') out = text.split(m.from).join(m.to);
  else if (m.op === 'firstReplace') {
    const i = text.indexOf(m.from);
    out = i < 0 ? text : text.slice(0, i) + m.to + text.slice(i + m.from.length);
  } else if (m.op === 'dropLineContaining' || m.op === 'dropRowContaining') {
    out = text
      .split('\n')
      .filter((l) => !l.includes(m.needle))
      .join('\n');
  } else if (m.op === 'flipHashDigit') {
    // Change the FIRST hex digit of the text (a SHA256SUMS body starts with one), so a
    // previously correct digest becomes wrong in exactly one nibble.
    out = text.replace(/[0-9a-f]/, (c) => (c === '0' ? '1' : '0'));
  } else {
    throw new Error('unknown fixture mutation op: ' + m.op);
  }
  MUTATION_LOG.push({ key: m.key, op: m.op, needle: m.from || m.needle || (m.op === 'flipHashDigit' ? 'first-hex-digit' : undefined), applied: out !== before });
  return out;
}

/**
 * Synthetic context: fixture files are presented as added files of the change set.
 *
 * A `key` may map to ONE virtual path (`virtual` string), to SEVERAL sharing the disk
 * content (`virtual` array), or to a path->content map (`virtual` object). G8 keys carry
 * a JSON descriptor instead (`FIXTURES[key].g8`), expanded by `loadG8Fixture`.
 */
function makeCtx(keys, opts) {
  opts = opts || {};
  const repoRoot = selftestRepoRoot();
  if (!repoRoot) throw new Error('selftest needs a git work tree (fixture `repo` paths are resolved against it)');
  const texts = new Map();
  for (const key of keys) {
    if (!FIXTURES[key]) throw new Error('unknown fixture key: ' + key);
    if (FIXTURES[key].g8) {
      const g = loadG8Fixture(key);
      for (const [p, t] of g.texts) texts.set(p, t);
      for (const m of opts.mutations || []) {
        if (m.key !== key) continue;
        if (!m.path || !texts.has(m.path)) {
          MUTATION_LOG.push({ key: key, op: m.op, needle: m.path, applied: false });
          continue;
        }
        texts.set(m.path, applyMutation(texts.get(m.path), m));
      }
      continue;
    }
    let t = fixtureText(key);
    for (const m of opts.mutations || []) if (m.key === key) t = applyMutation(t, m);
    const v = FIXTURES[key].virtual;
    if (Array.isArray(v)) for (const p of v) texts.set(p, t);
    else if (v && typeof v === 'object') for (const p of Object.keys(v)) texts.set(p, v[p] === true ? t : v[p]);
    else texts.set(v, t);
  }
  // Round-9 R1: a fixture path G7 itself judges as a report (`G7.internals.targets`)
  // registers as an EXISTING report the change set MODIFIES (`status: 'M'`, tracked).
  // The five `docs/validation/*` corpus fixtures stand for the repository's tracked
  // validation reports, so G7-f's newly-added branch (round-8 F1) must not fire on
  // them - the corpus keeps judging report CONTENT, not report birth. The F1 FAIL
  // path itself stays pinned by T102's explicit `A`-record probes.
  const reportPaths = new Set(G7.internals.targets({ changedPaths: [...texts.keys()] }));
  const changed = [...texts.keys()].map((p) => ({
    path: p,
    status: reportPaths.has(p) ? 'M' : 'A',
    untracked: !reportPaths.has(p),
    deleted: false,
  }));
  const changedPaths = changed.map((c) => c.path);
  const linesOf = (p) => (texts.has(p) ? texts.get(p).split('\n') : null);
  /** Records every ctx.loadWhitelist() call, so T14 can prove both criteria use it. */
  const loaderCalls = [];
  return {
    repoRoot,
    loaderCalls,
    kind: 'tree',
    scope: { kind: 'tree' },
    baseRef: null,
    headRef: null,
    changed,
    changedPaths,
    recordFor: (p) => changed.find((c) => c.path === p) || null,
    // Single source: reuse lib/ctx's `isEvidenceTree` instead of a local regex, so
    // "the criterion was fixed but the self-test kept the old rule" cannot drift (6.3 OB-79).
    changedMarkdown: () => changedPaths.filter((p) => /\.md$/i.test(p) && !isEvidenceTree(p)),
    changedPathsWith: (re) => changedPaths.filter((p) => re.test(p)),
    isEvidenceTree: (p) => isEvidenceTree(p),
    git: () => ({ ok: false, code: 127, out: '', err: '', spawnError: null }),
    readBytes: (p) => (texts.has(p) ? Buffer.from(texts.get(p), 'utf8') : null),
    readText: (p) => (texts.has(p) ? texts.get(p) : null),
    readLines: linesOf,
    readLineArray: linesOf,
    exists: (p) => texts.has(p) || fs.existsSync(path.join(repoRoot, p.split('/').join(path.sep))),
    repoArtifactResolvable: (p) =>
      opts.repoArtifactResolvable ? opts.repoArtifactResolvable(p) : resolveRepoArtifact(repoRoot, 'tree', null, p),
    trackedAt: () => false,
    showAt: () => null,
    isIgnored: () => false,
    // G8 pack enumeration reads the FIXTURE virtual map only - never the real disk, which
    // would pull the entire real corpus into a fixture probe.
    listTreeFiles: (dir) => {
      const d = String(dir).replace(/\/+$/, '');
      return [...texts.keys()].filter((p) => p.startsWith(d + '/')).sort();
    },
    loadWhitelist: (rel) => {
      loaderCalls.push(rel);
      // The generic `opts.whitelist` knob feeds G6 / G4b (any criterion rel). The G8
      // registration table is deliberately opt-in per rel (`opts.whitelists[FORMS_REL]`)
      // or raw (`opts.whitelistText[FORMS_REL]`), so a G6 probe's entries can never leak
      // into the forms table and turn every corpus run into a duplicate-registration error.
      const isForms = rel === G8.internals.FORMS_REL;
      const hasRel = opts.whitelists && Object.prototype.hasOwnProperty.call(opts.whitelists, rel);
      const entries = hasRel ? opts.whitelists[rel] : isForms ? [] : opts.whitelist || [];
      const hasText = opts.whitelistText && Object.prototype.hasOwnProperty.call(opts.whitelistText, rel);
      let text = hasText ? opts.whitelistText[rel] : null;
      if (text === null && (hasRel || (!isForms && opts.whitelist))) {
        text = entries.map((e) => e.match + '\t' + e.file + '\t' + e.reason).join('\n');
      }
      return { entries, error: null, source: opts.whitelistSource || 'worktree', text };
    },
    listAllMarkdown: () => [],
    listAgentFiles: () => [],
    addedHunks: (p) => (linesOf(p) || []).map((text, i) => ({ n: i + 1, text })),
    addedLines: (p) => linesOf(p) || [],
    addedLineNumbers: (p) => new Set((linesOf(p) || []).map((_, i) => i + 1)),
    numstat: (p) => [String((linesOf(p) || []).length), '0'],
  };
}

/** Run a set of criterion modules against one synthetic context. */
function runMods(ctx, mods) {
  const out = createReport();
  for (const m of mods) m.run(ctx, out);
  return { records: out.records };
}

/**
 * G8 sub-check probe: run ONE G8 sub-check over the fixture keys and return its verdict,
 * finding count and the joined finding details (so a FAIL can be tied to its reason token).
 */
function g8Probe(subId, keys, opts) {
  const ctx = makeCtx(keys, opts);
  const out = createReport();
  const sub = G8.subchecks.find((s) => s.id === subId);
  const res = sub.run(ctx, out) || { findings: [] };
  return {
    verdict: verdictOf(out.records, subId),
    info: out.records.some((r) => r.id === subId && r.verdict === 'INFO'),
    findings: res.findings.length,
    details: res.findings.map((f) => f.detail).join(' | '),
    detail: detailOf(out.records, subId),
  };
}

/* ---------------------------------------------------------------------------
 * T50-T58 helpers (slice DIRECTIVE-EVIDENCE-SCOPE, ③ tester hardening).
 *
 * `injectedCtx` builds a REAL lib/ctx context (so `changedMarkdown()` and
 * `isEvidenceTree()` come from the SHIPPED implementation, not a selftest-local
 * re-derivation) whose change set is supplied by an injected git runner and whose
 * file bodies come from a synthetic map. That is what makes the 6.3 exclusion
 * assertions mutation-sensitive: removing the exclusion inside lib/ctx.js turns
 * T50/T51 red, whereas a `makeCtx`-only assertion would stay green because the
 * selftest re-implements the filter locally.
 * ------------------------------------------------------------------------ */
function g8Texts(key) {
  return loadG8Fixture(key).texts;
}

function injectedCtx(paths, texts, opts) {
  opts = opts || {};
  const repoRoot = selftestRepoRoot();
  const spawnGit = (root, args) => {
    const key = args.join(' ');
    if (/^status --porcelain=v1/.test(key)) {
      return { ok: true, code: 0, out: paths.map((p) => '?? ' + p + '\0').join(''), err: '', spawnError: null };
    }
    if (/^check-ignore/.test(key)) return { ok: false, code: 1, out: '', err: '', spawnError: null };
    return { ok: true, code: 0, out: '', err: '', spawnError: null };
  };
  const ctx = createContext({ repoRoot, scope: opts.scope || 'tree', spawnGit });
  const linesOf = (p) => (texts.has(p) ? String(texts.get(p)).split('\n') : null);
  // NOTE: `changedMarkdown` / `isEvidenceTree` are deliberately NOT overridden.
  return Object.assign(ctx, {
    readBytes: (p) => (texts.has(p) ? Buffer.from(texts.get(p), 'utf8') : null),
    readText: (p) => (texts.has(p) ? texts.get(p) : null),
    readLines: linesOf,
    readLineArray: linesOf,
    exists: (p) => texts.has(p),
    listAllMarkdown: () => [],
    loadWhitelist: () => ({ entries: [], error: null, source: 'probe' }),
    addedHunks: (p) => (linesOf(p) || []).map((text, i) => ({ n: i + 1, text })),
    addedLines: (p) => linesOf(p) || [],
    addedLineNumbers: (p) => new Set((linesOf(p) || []).map((_, i) => i + 1)),
    numstat: (p) => [String((linesOf(p) || []).length), '0'],
  });
}

/** Run criterion modules against a REAL-ctx hybrid built from one g8 fixture's texts. */
function runKeyMods(key, mods) {
  const texts = g8Texts(key);
  return runMods(injectedCtx([...texts.keys()], texts), mods);
}

/** Run criterion modules against a REAL-ctx hybrid built from several g8 fixtures. */
function runKeysMods(keys, mods) {
  const texts = new Map();
  for (const key of keys) for (const [p, t] of g8Texts(key)) texts.set(p, t);
  return runMods(injectedCtx([...texts.keys()], texts), mods);
}

/**
 * G8-d probe over a REAL repository file (the precedent file under
 * `docs/validation/evidence/`), so the assertion runs against the shipped bytes
 * rather than a fixture paraphrase.
 */
function g8dRealProbe(relPath) {
  const repoRoot = selftestRepoRoot();
  const buf = fs.readFileSync(path.join(repoRoot, relPath.split('/').join(path.sep)));
  const ctx = {
    kind: 'tree',
    scope: { kind: 'tree' },
    changed: [{ path: relPath, status: 'A', untracked: false, deleted: false }],
    changedPaths: [relPath],
    isEvidenceTree,
    readBytes: (p) => (p === relPath ? buf : null),
    readText: (p) => (p === relPath ? decodeBuffer(buf) : null),
    listTreeFiles: () => [relPath],
  };
  const out = createReport();
  const res = G8.subchecks.find((s) => s.id === 'G8-d').run(ctx, out);
  return {
    verdict: verdictOf(out.records, 'G8-d'),
    findings: res.findings.length,
    details: res.findings.map((f) => f.detail).join(' | '),
    detail: detailOf(out.records, 'G8-d'),
    text: decodeBuffer(buf),
  };
}

/** Run the real CLI in a child process and return its exit status + output. */
function gateCli(args) {
  const r = cp.spawnSync(process.execPath, [path.join(__dirname, 'gate.js')].concat(args), {
    cwd: selftestRepoRoot(),
    encoding: 'utf8',
    windowsHide: true,
  });
  return { status: r.status, out: (r.stdout || '') + (r.stderr || '') };
}

function runSubset(ctx, enable) {
  const out = createReport();
  const results = {};
  for (const sub of [...G6.subchecks, ...G7.subchecks, ...G8.subchecks]) {
    if (enable.indexOf(sub.id) < 0) continue;
    results[sub.id] = sub.run(ctx, out);
  }
  return { records: out.records, results };
}

/**
 * In-memory context for G6-3 boundary probes. G6-3 touches only these four ctx
 * members, so the digit-band table can enumerate 20 lengths plus the named shapes
 * without adding a fixture file per case (F7), and the batch-2e prose probes can
 * be enumerated the same way.
 */
function probeCtx(line) {
  const p = 'docs/t027/probe-g6-3-boundary.md';
  const text = '- ' + line;
  return {
    loadWhitelist: () => ({ entries: [], error: null, source: 'worktree' }),
    changedMarkdown: () => [p],
    readLineArray: (q) => (q === p ? text.split('\n') : null),
    addedLineNumbers: () => new Set([1]),
  };
}

/** G6-3 verdict + first `why` for one synthetic line (the F7 boundary table / 2e prose probes). */
function g63Probe(line) {
  const out = createReport();
  const res = G6.subchecks.find((s) => s.id === 'G6-3').run(probeCtx(line), out);
  return {
    verdict: verdictOf(out.records, 'G6-3'),
    findings: res.findings.length,
    why: res.findings.length ? res.findings[0].detail : '',
  };
}

function verdictOf(records, id) {
  const rs = records.filter((r) => r.id === id);
  if (!rs.length) return 'ABSENT';
  return rs.some((r) => r.verdict === 'FAIL') ? 'FAIL' : 'PASS';
}

function failIds(records) {
  return [...new Set(records.filter((r) => r.verdict === 'FAIL').map((r) => r.id))].sort();
}

function without(ids) {
  return ALL_SUBCHECKS.filter((id) => ids.indexOf(id) < 0);
}

/**
 * In-memory context for the G7-c / G7-d probes (batch 2g, F2 / F3). Both sub-checks
 * touch only these ctx members, so the structural-disposition probes and the bilingual
 * stopped-state probes can be enumerated without a fixture file per case.
 */
function g7ProbeCtx(text, opts) {
  const o = opts || {};
  const p = 'docs/validation/probe-g7.md';
  const lines = String(text).split('\n');
  // The change-set record is what G7-f's C-1 guard reads: `status: 'A'` (+ `untracked`) is a
  // report ADDED by this change set, `status: 'M'` is an existing report that was modified.
  const rec = Object.assign({ path: p, status: 'A', untracked: true, deleted: false }, o.record || {});
  // `added` overrides the added-line set (round-8 F2 probes touch ONLY the opening or the
  // closing fence line, so the default "every line is added" would defeat them).
  const addedSet = new Set(o.added || lines.map((_, i) => i + 1));
  return {
    kind: 'tree',
    scope: { kind: 'tree' },
    changed: [rec],
    changedPaths: [p],
    recordFor: (q) => (q === p ? rec : null),
    readLineArray: (q) => (q === p ? lines : null),
    addedLineNumbers: () => addedSet,
  };
}

/** G7-c / G7-d / G7-e verdict + finding count + first `why` for one synthetic report body. */
function g7Probe(id, text, mod) {
  const out = createReport();
  const M = mod || G7;
  const sub = M.subchecks.find((s) => s.id === id);
  const res = sub.run(g7ProbeCtx(text), out);
  return {
    verdict: verdictOf(out.records, id),
    findings: res.findings.length,
    why: res.findings.length ? res.findings[0].detail : '',
  };
}

/**
 * G7-f probe (P24 GATES-CLEANUP): unlike `g7Probe` it reports the RECORD's own verdict
 * (`INFO` / `PASS` / `FAIL`) instead of the folded one, because G7-f's absence rule
 * deliberately distinguishes "no premise" (INFO) from "contract honoured" (PASS) - the
 * two would be indistinguishable through `verdictOf`.
 */
function g7fProbe(text, mod, opts) {
  const out = createReport();
  const M = mod || G7;
  const sub = M.subchecks.find((s) => s.id === 'G7-f');
  const res = sub.run(g7ProbeCtx(text, opts), out);
  const rec = out.records[0] || { verdict: 'ABSENT', detail: '' };
  return {
    verdict: rec.verdict,
    findings: res.findings.length,
    why: res.findings.length ? res.findings[0].detail : '',
    detail: String(rec.detail),
  };
}

/**
 * G7-g probe (P119 DIRECTIVE-REVIEW-DISPATCH): like `g7fProbe`, it reports the
 * sub-check's own record verdict (`INFO` / `PASS` / `FAIL`) because the absence rule
 * distinguishes "no premise" (INFO) from "contract honoured" (PASS). The third
 * argument is the mutated module for the load-bearing proof (T186).
 */
function g7gProbe(text, opts, mod) {
  const out = createReport();
  const M = mod || G7;
  const sub = M.subchecks.find((s) => s.id === 'G7-g');
  const res = sub.run(g7ProbeCtx(text, opts), out);
  const rec = out.records[0] || { verdict: 'ABSENT', detail: '' };
  return {
    verdict: rec.verdict,
    findings: res.findings.length,
    why: res.findings.length ? res.findings[0].detail : '',
    detail: String(rec.detail),
  };
}

/* ---------------------------------------------------------------------------
 * G6-5 (section-reference resolution) and G6-6 (ledger status closed set) probes
 * (slice DIRECTIVE-REVIEW-SATURATION, v1.13). Both sub-checks landed in g6.js, so
 * T19-T28 below are what makes them falsifiable: each guard (target region, bold-label
 * collection, exclusion markers, closed set, `_EN` word table) is removed in turn and
 * the matching assertion must go red.
 * ------------------------------------------------------------------------ */

/** Region head of the G6-5 target region (§0.3 change log). */
const H030 = '### 0.3 变更日志\n\n';
/** Region head of the G6-6 target region (§12.4 observation ledger). */
const H124 = '### 12.4 观察项台账\n\n';
/**
 * OB-47 (v1.33): every probe body declares its language in the header, exactly like the
 * real documents. The probes below pin the three fail-closed modes (absent / outside the
 * closed set / name-declaration disagreement) in addition to the unchanged word-table
 * switch they already asserted.
 */
const LANG_TAG_ZH = '`lang:zh`\n';
const LANG_TAG_EN = '`lang:en`\n';
/** Mutation target ②: `labelsFromLines`'s bold line-leading label collector. */
const BOLD_LABEL_COLLECTOR = '    m = LABEL_BOLD_RE.exec(l);\n    if (m) out.add(m[1]);\n';
/** Mutation target ③: the CN closed set's first entry. */
const CN_FIRST_STATUS_WORD = "  cn: ['观察中', ";
const G6_SOURCE = path.join(__dirname, 'lib', 'criteria', 'g6.js');
const G3A_SOURCE = path.join(__dirname, 'lib', 'criteria', 'g3a.js');
const G4A_SOURCE = path.join(__dirname, 'lib', 'criteria', 'g4a.js');
const G7_SOURCE = path.join(__dirname, 'lib', 'criteria', 'g7.js');
const G4B_SOURCE = path.join(__dirname, 'lib', 'criteria', 'g4b.js');
const G5C_SOURCE = path.join(__dirname, 'lib', 'criteria', 'g5c.js');
const G5D_SOURCE = path.join(__dirname, 'lib', 'criteria', 'g5d.js');
/** Mutation target (T73): the G5-c "value is a member of 2.2" test (OB-29). */
const G5C_MEMBERSHIP = '          if (allowed.has(norm(m[1]))) continue;\n';
/** Mutation target (T72): the G7-e closed-set membership test (OB-42). */
const G7E_MEMBERSHIP = '      if (v && VERDICT_PREFIXES[prefix].indexOf(v) >= 0) return null;\n';
/** Mutation targets (T186-T188): the G7-g carrier equality, the exemption branch, the five-cell guard and the fence skip (P119). */
const G7G_CARRIER_EQ = "  return stripCellMarkers(r.cells[0]).indexOf('③') >= 0 && stripCellMarkers(r.cells[1]) === DISPATCH_CARRIER;\n";
const G7G_SKIP_BRANCH = '      if (skip) {\n        skipped++;\n        continue;\n      }\n';
const G7G_FIVE_CELLS = '    if (cells.length >= 5) rows.push({ line: k + 1, cells });\n';
const G7G_FENCE_SKIP = '    if (/^```/.test(s.trim())) {\n      inFence = !inFence;\n      continue;\n    }\n    if (inFence) continue;\n';
const G7G_HEAD_FENCE = '    if (/^```/.test(s0.trim())) {\n      fenceForHead = !fenceForHead;\n      continue;\n    }\n    if (fenceForHead) continue;\n';
/** Mutation target (T28c): the sixth mirror shape added by OB-73. */
const G3A_BACKTICK_SHAPE = '        backticks: count(CL, /`/g) === count(EL, /`/g),\n';
/** Mutation targets (T74 / OB-90, v1.34): the whole either-side pairing guard, and the mirror-existence guard inside it. */
const G3A_OLD_PAIR_GUARD = "      if (enSide || !changed.includes(enf)) {\n        continue;\n      }\n";
const G3A_PAIR_GUARD = "      if (\n        !enSide &&\n        !changed.includes(enf) &&\n        !(typeof ctx.exists === 'function' && ctx.exists(enf))\n      ) {\n        continue;\n      }\n";
const G3A_MIRROR_GUARD = "        !(typeof ctx.exists === 'function' && ctx.exists(enf))\n";
/** Mutation target (T75 / OB-91, v1.34; needle updated by OB-97, v1.40): the tag-token
 * continuation charset. */
const G6_LANG_TAG_CONT = 'const LANG_TAG_CONT_RE = /[A-Za-z0-9._:-]/;';
/** Mutation target (T76, v1.36): the G1(f) in-progress wording test inside the completion log. */
const G1_INPROGRESS_TEST = '      if (IN_PROGRESS_RE.test(c.summary)) badF.push(';
/** Mutation target (T77, v1.36): the G5(d) change-set vs declared-set verdict. */
const G5_SET_EQUALITY = "      missing.length === 0 ? 'PASS' : 'FAIL',";

function detailOf(records, id) {
  const r = records.find((x) => x.id === id);
  return r ? String(r.detail) : '';
}

/**
 * Run a subset against an arbitrary criterion module. The stock `runSubset` is bound to
 * the shipped G6/G7 objects; the mutation probes need a patched copy instead.
 */
function runIn(mod, ctx, enable) {
  const out = createReport();
  const results = {};
  for (const sub of mod.subchecks) {
    if (enable.indexOf(sub.id) < 0) continue;
    results[sub.id] = sub.run(ctx, out);
  }
  return { records: out.records, results };
}

/**
 * Mutation harness (T25 / T28): compile a PATCHED copy of `lib/criteria/g6.js` and hand
 * back its exports.
 *
 * Why `Module._compile` and not a disk rewrite: the sub-checks call the module-local
 * `labelsFromLines` / read the module-local `LEDGER_STATUS_SETS`, so patching the
 * EXPORTED object after `require` would be a no-op - exactly the stale mutation the F1
 * check exists to catch. Rewriting the file and restoring it would work, but a process
 * killed inside the mutation window (Ctrl-C, timeout, OOM) would leave a mutated
 * criterion on disk for the next `--scope=tree` run to judge. Compiling a patched copy
 * in memory removes the guard from the code that actually executes, cannot leak, and is
 * still verified two ways: the patch must APPLY (`applied`, enforced by F1) and the
 * shipped file must be BYTE-IDENTICAL before and after (`identical`).
 */
function loadMutatedModule(source, from, to, tag) {
  const before = fs.readFileSync(source);
  const src = decodeBuffer(before);
  const patched = src.split(from).join(to);
  MUTATION_LOG.push({ key: path.basename(source) + ':' + tag, op: 'sourcePatch', needle: from, applied: patched !== src });
  const M = require('module');
  const mod = new M(source, null);
  mod.filename = source;
  mod.paths = M._nodeModulePaths(path.dirname(source));
  mod._compile(patched, source);
  return { exports: mod.exports, applied: patched !== src, identical: fs.readFileSync(source).equals(before) };
}

function loadMutatedG6(from, to, tag) {
  return loadMutatedModule(G6_SOURCE, from, to, tag);
}

/** G6-5 verdict + finding count + record detail for one synthetic file body. */
function g65Probe(text, virtualPath) {
  const p = virtualPath || 'docs/t027/probe-g6-5.md';
  const lines = String(text).split('\n');
  const ctx = {
    // `readText` is deliberately absent: the criterion's directive-label read then falls
    // back to the real repository file, which is what gives these probes real labels.
    repoRoot: selftestRepoRoot(),
    changedMarkdown: () => [p],
    readLineArray: (q) => (q === p ? lines : null),
    addedLineNumbers: () => new Set(lines.map((_, i) => i + 1)),
    loadWhitelist: () => ({ entries: [], error: null, source: 'probe' }),
  };
  const out = createReport();
  const res = G6.subchecks.find((s) => s.id === 'G6-5').run(ctx, out);
  return { verdict: verdictOf(out.records, 'G6-5'), findings: res.findings.length, detail: detailOf(out.records, 'G6-5') };
}

/** G6-6 verdict + finding count + record detail for one synthetic file body. */
function g66Probe(virtualPath, text, mod) {
  const lines = String(text).split('\n');
  const ctx = {
    repoRoot: selftestRepoRoot(),
    changedMarkdown: () => [virtualPath],
    readLineArray: (q) => (q === virtualPath ? lines : null),
    addedLineNumbers: () => new Set(lines.map((_, i) => i + 1)),
    loadWhitelist: () => ({ entries: [], error: null, source: 'probe' }),
  };
  const out = createReport();
  const res = (mod || G6).subchecks.find((s) => s.id === 'G6-6').run(ctx, out);
  return { verdict: verdictOf(out.records, 'G6-6'), findings: res.findings.length, detail: detailOf(out.records, 'G6-6') };
}

/**
 * G6-7 probe (OB-32): feed a synthetic document to the sub-check and read back the
 * verdict / finding count / record detail. `whitelist` exercises the per-hit exemption
 * through the shared `emit` helper; `mod` runs a patched copy for the mutation probes.
 */
function g67Probe(virtualPath, text, mod, opts) {
  opts = opts || {};
  const lines = String(text).split('\n');
  const added = opts.added || lines.map((_, i) => i + 1);
  const ctx = {
    repoRoot: selftestRepoRoot(),
    changedMarkdown: () => [virtualPath],
    readLineArray: (q) => (q === virtualPath ? lines : null),
    addedLineNumbers: () => new Set(added),
    loadWhitelist: () => ({ entries: opts.whitelist || [], error: null, source: 'probe' }),
  };
  const out = createReport();
  const res = (mod || G6).subchecks.find((s) => s.id === 'G6-7').run(ctx, out);
  return {
    verdict: verdictOf(out.records, 'G6-7'),
    findings: res.findings.length,
    detail: detailOf(out.records, 'G6-7'),
    records: out.records,
  };
}

/**
 * G6-8 probe (P24 GATES-CLEANUP): a synthetic change set over repository-relative paths.
 * `files` maps EVERY path the criterion may read (the two defect-table mirrors supply the
 * primary key set, the validation report supplies the judged rows) to its full text, so a
 * probe never depends on the real corpus; `changed` selects what is judged and `added`
 * overrides the added-line numbers (default: every line of a changed file).
 */
function g68Probe(files, opts) {
  opts = opts || {};
  const paths = Object.keys(files);
  const lines = new Map(paths.map((p) => [p, String(files[p]).split('\n')]));
  const changed = opts.changed || paths;
  const addedNums = (p) =>
    opts.added && Object.prototype.hasOwnProperty.call(opts.added, p)
      ? opts.added[p]
      : (lines.get(p) || []).map((_, i) => i + 1);
  const ctx = {
    // `repoRoot` is overridable so a probe can make a file UNREADABLE on purpose: `readTextFor`
    // falls back to the disk, and a root that does not contain the path is the only way to
    // reach the dual-mint "other mirror unreadable" branch (v1.46 C-8).
    repoRoot: opts.repoRoot || selftestRepoRoot(),
    kind: 'tree',
    scope: { kind: 'tree' },
    changedMarkdown: () => changed.filter((p) => /\.md$/i.test(p) && !isEvidenceTree(p)),
    readLineArray: (p) => (lines.has(p) ? lines.get(p) : null),
    readText: (p) => (lines.has(p) ? files[p] : null),
    addedLineNumbers: (p) => new Set(addedNums(p)),
    loadWhitelist: () => ({ entries: opts.whitelist || [], error: null, source: 'probe' }),
  };
  const out = createReport();
  const res = (opts.mod || G6).subchecks.find((s) => s.id === 'G6-8').run(ctx, out);
  const rec = out.records[0] || { verdict: 'ABSENT', detail: '' };
  return {
    verdict: String(rec.verdict),
    findings: res.findings.length,
    detail: String(rec.detail),
  };
}

/**
 * G5-d probe (OB-30): a synthetic change set of role files. `texts` maps a repository
 * path to the file body; only paths the criterion itself selects are judged.
 */
function g5dProbe(texts, opts) {
  opts = opts || {};
  const paths = Object.keys(texts);
  const lines = new Map(paths.map((p) => [p, String(texts[p]).split('\n')]));
  const deleted = new Set(opts.deleted || []);
  const ctx = {
    changedPaths: paths,
    recordFor: (p) => ({ path: p, deleted: deleted.has(p) }),
    readLineArray: (p) => (lines.has(p) ? lines.get(p) : null),
  };
  const out = createReport();
  const res = (opts.mod || G5D).run(ctx, out);
  return {
    verdict: verdictOf(out.records, 'G5-d'),
    findings: res.findings.length,
    detail: detailOf(out.records, 'G5-d'),
    records: out.records,
  };
}

/**
 * G1 probe (v1.36): feed a synthetic ledger body to the base criterion and report the four
 * sub-verdicts. Only the CN ledger path is readable, so every case is judged once.
 */
function g1Probe(text, mod, added) {
  const M = mod || G1;
  const cn = M._internals.LEDGERS[0];
  const ctx = {
    repoRoot: selftestRepoRoot(),
    readLineArray: (p) => (p === cn ? String(text).split('\n') : null),
    addedLineNumbers: added ? () => new Set(added) : undefined,
  };
  const out = createReport();
  M.run(ctx, out);
  const pick = (id) => {
    const r = out.records.find((x) => x.id === id);
    return r ? r.verdict : 'ABSENT';
  };
  return {
    c: pick('G1(c)'),
    d: pick('G1(d)'),
    e: pick('G1(e)'),
    e2: pick('G1(e2)'),
    f: pick('G1(f)'),
    // The record text carries the judged / skipped / historical counters, so a probe can tell a
    // real PASS from a vacuous one (v1.64 T121).
    e2detail: detailOf(out.records, 'G1(e2)'),
    detail: out.records.map((r) => r.id + '=' + r.verdict).join(' '),
  };
}

/**
 * G5 probe (v1.36): a synthetic scope with injected change set, report fence, added ledger
 * rows, index hygiene and artifact resolution.
 */
function g5Probe(o, mod) {
  const M = mod || G5;
  const changed = o.changed || [];
  const ctx = {
    repoRoot: selftestRepoRoot(),
    kind: o.kind || 'index',
    changedPaths: changed,
    readText: (p) => (o.texts && o.texts[p] !== undefined ? o.texts[p] : null),
    addedLines: (p) => (o.added && o.added[p]) || [],
    git: () => ({ ok: true, out: (o.unstaged || []).join('\n') }),
    repoArtifactResolvable: (p) => (o.existing || []).some((x) => p === x || p.indexOf(x.replace(/\/+$/, '') + '/') === 0),
    recordFor: (p) => {
      const gone = (o.deleted || []).indexOf(p) >= 0;
      // production shape from parseStatusZ: two-char XY plus the parser's `deleted` boolean
      return { status: gone ? 'D ' : 'M ', deleted: gone };
    },
  };
  const out = createReport();
  M.run(ctx, out);
  const pick = (id) => {
    const r = out.records.find((x) => x.id === id);
    return r ? r.verdict : 'ABSENT';
  };
  return {
    d: pick('G5(d)'),
    e: pick('G5(e)'),
    e2: pick('G5(e2)'),
    f: pick('G5(f)'),
    // `N reference(s) resolved` vs `no added in-block completion row`: T122 needs the difference
    // to prove the positive case is not a vacuous pass (v1.64).
    e2detail: detailOf(out.records, 'G5(e2)'),
    detail: out.records.map((r) => r.id + '=' + r.verdict).join(' '),
    raw: out.records.map((r) => r.id + ':' + r.detail).join(' | '),
  };
}

/** G3(a.2) mirror-parity probe (OB-73). A synthetic directive pair with only the four ctx
 * members g3a.js touches. `mod` lets the mutation probe run a patched copy of the
 * criterion instead of the shipped one.
 */
function g3aProbe(cnText, enText, mod) {
  const CNP = 'docs/DELIVERY_DIRECTIVE.md';
  const ENP = 'docs/DELIVERY_DIRECTIVE_EN.md';
  const texts = new Map([
    [CNP, String(cnText).split('\n')],
    [ENP, String(enText).split('\n')],
  ]);
  const ctx = {
    changedMarkdown: () => [CNP, ENP],
    changedPaths: [CNP, ENP],
    numstat: () => [1, 1],
    readLineArray: (f) => (texts.has(f) ? texts.get(f) : null),
  };
  const out = createReport();
  (mod || G3A).run(ctx, out);
  return {
    records: out.records,
    a: verdictOf(out.records, 'G3(a)'),
    a2: verdictOf(out.records, 'G3(a.2) ' + CNP),
    a2detail: detailOf(out.records, 'G3(a.2) ' + CNP),
    // No FAIL record exists when the shapes agree, so the shape JSON is read from the
    // aggregate record, which always carries it.
    detail: detailOf(out.records, 'G3(a)'),
  };
}

/**
 * G3(a) PAIRING probe (OB-90, v1.34). The stock `g3aProbe` hard-codes one two-sided
 * directive pair; this one drives the pairing preconditions themselves:
 *   opts.changed  - the change set (paths)
 *   opts.texts    - path -> line array; an absent path is unreadable (deleted)
 *   opts.numstat  - path -> [added, deleted] (default [0, 0])
 *   opts.existing - paths `ctx.exists()` reports as present at the scope endpoint / disk
 *   opts.key      - the canonical CN path whose record ids are read back
 *   opts.mod      - a patched criterion copy (mutation probes)
 */
function g3aEdgeProbe(opts) {
  const o = opts || {};
  const texts = new Map(Object.entries(o.texts || {}));
  const nums = o.numstat || {};
  const ctx = {
    changedMarkdown: () => o.changed.filter((p) => /\.md$/i.test(p)),
    changedPaths: o.changed,
    numstat: (f) => nums[f] || [0, 0],
    readLineArray: (f) => (texts.has(f) ? texts.get(f) : null),
    exists: (f) => (o.existing || []).indexOf(f) >= 0,
  };
  const out = createReport();
  (o.mod || G3A).run(ctx, out);
  return {
    records: out.records,
    a: verdictOf(out.records, 'G3(a)'),
    a1: verdictOf(out.records, 'G3(a.1) ' + o.key),
    a2: verdictOf(out.records, 'G3(a.2) ' + o.key),
    a2detail: detailOf(out.records, 'G3(a.2) ' + o.key),
    // No FAIL record exists when the shapes agree, so the shape JSON is read from the
    // aggregate record, which always carries it.
    detail: detailOf(out.records, 'G3(a)'),
  };
}

/* ---------------------------------------------------------------------------
 * G5-b (role-file `model` closed set) and G5-a 2 probes (slice DIRECTIVE-MODEL-LISTS,
 * v1.18). T29-T37 below are what makes the new criterion falsifiable: each boundary
 * (verbatim comparison, case sensitivity, quoting, multi-key collection, the empty-value
 * division of labour, and the load-bearing closed set) is asserted in turn.
 * ------------------------------------------------------------------------ */

/** Path of the criterion under test (the mutation probe compiles a patched copy). */
const G5B_SOURCE = path.join(__dirname, 'lib', 'criteria', 'g5b.js');
const G9_SOURCE = path.join(__dirname, 'lib', 'criteria', 'g9.js');
/** Mutation target (T37): the first member of the closed set. */
const G5B_FIRST_MEMBER = "  'deepseek-v4-pro',\n";
/** Mutation target (T42): the member added by this slice, whose removal must turn the suite red. */
const G5B_LUNA_MEMBER = "  'gpt-6-luna',\n";
/**
 * Mutation targets (T62/T64): the two GLM members landed by slice DIRECTIVE-GLM-LANDING
 * (v1.26). Each string is unique in the source (the `glm-5.3` line does not contain the
 * `glm-5.3-flash` line's quote-comma tail), so `split().join('')` removes exactly one line.
 */
const G5B_GLM_MEMBER = "  'glm-5.3',\n";
const G5B_GLM_FLASH_MEMBER = "  'glm-5.3-flash',\n";
/**
 * Mutation target (T132c): one of the three `gemini-4-*` members appended by slice P87
 * (DIRECTIVE-REVIEW-MODEL-POLICY). The quoted line is unique in the source, so
 * `split().join('')` removes exactly that member.
 */
const G5B_CARBON_MEMBER = "  'gemini-4-carbon',\n";

/**
 * G5-c probe (OB-29): a synthetic directive pair. G5-c reads `ctx.readLineArray` /
 * `ctx.addedLineNumbers` only, and every line of the probe counts as added. `mod` lets the
 * mutation probe run a patched copy of the criterion.
 */
function g5cProbe(cnText, enText, mod) {
  const [CNP, ENP] = G5C.internals.DIRECTIVE_FILES;
  const texts = new Map([
    [CNP, String(cnText).split('\n')],
    [ENP, String(enText).split('\n')],
  ]);
  const ctx = {
    readLineArray: (f) => (texts.has(f) ? texts.get(f) : null),
    addedLineNumbers: (f) => new Set((texts.get(f) || []).map((_, i) => i + 1)),
  };
  const out = createReport();
  (mod || G5C).run(ctx, out);
  return { records: out.records, verdict: verdictOf(out.records, 'G5-c'), detail: detailOf(out.records, 'G5-c') };
}

/** G5-b verdict + finding count + record detail for one fixture key. */
function g5bProbeWith(mod, key) {
  const ctx = makeCtx([key], {});
  const out = createReport();
  const res = mod.run(ctx, out);
  return {
    verdict: verdictOf(out.records, 'G5-b'),
    findings: res && res.findings ? res.findings.length : -1,
    detail: detailOf(out.records, 'G5-b'),
  };
}

function g5bProbe(key) {
  return g5bProbeWith(G5B, key);
}

/**
 * G9 probe: feed a synthetic change set to the shipped criterion (or a patched copy).
 * `opts.mod` runs a mutation probe; `opts.deleted` / `opts.whitelist` exercise the two
 * exclusion faces. `isEvidenceTree` is imported from lib/ctx so the probe cannot drift
 * from the shipped single source.
 */
function g9Probe(paths, opts) {
  opts = opts || {};
  const deleted = new Set(opts.deleted || []);
  const texts = opts.texts || new Map();
  const ctx = {
    changedPaths: paths,
    recordFor: (p) => ({ path: p, deleted: deleted.has(p) }),
    isEvidenceTree: (p) => isEvidenceTree(p),
    loadWhitelist: () => ({ entries: opts.whitelist || [], error: null, source: 'probe' }),
    changedMarkdown: () => opts.markdown || [],
    readLineArray: (p) => (texts.has(p) ? String(texts.get(p)).split('\n') : null),
    addedLineNumbers: (p) => new Set(String(texts.get(p) || '').split('\n').map((_, i) => i + 1)),
    repoArtifactResolvable: (p) => (opts.resolve ? opts.resolve(p) : { ok: true, reason: '' }),
  };
  const out = createReport();
  const res = (opts.mod || G9).run(ctx, out) || { findings: [] };
  return {
    verdict: verdictOf(out.records, 'G9'),
    info: out.records.some((r) => r.id === 'G9' && r.verdict === 'INFO'),
    findings: res.findings ? res.findings.length : -1,
    detail: detailOf(out.records, 'G9'),
    infos: out.records.filter((r) => r.id === 'G9-e'),
  };
}

/**
 * G5-a 2 probe over one fixture key. The shipped G5-a 2 reads the role directory through
 * `ctx.listAgentFiles()`, so the probe supplies the single virtual agent file directly;
 * G5-a 1 is fed an empty git result because it greps the real role directory.
 */
function g5aEmptyProbe(key) {
  const text = fixtureText(key);
  const name = FIXTURES[key].virtual.split('/').pop();
  const ctx = {
    git: () => ({ ok: true, code: 0, out: '', err: '', spawnError: null }),
    listAgentFiles: () => [name],
    readText: (p) => (p === '.github/agents/' + name ? text : null),
  };
  const out = createReport();
  for (const s of G5A.subchecks) s.run(ctx, out);
  return {
    first: verdictOf(out.records, 'G5-a(1)'),
    second: verdictOf(out.records, 'G5-a(2)'),
    detail: detailOf(out.records, 'G5-a(2)'),
  };
}

/**
 * Compile a PATCHED copy of a criterion module (T37). Same technique as
 * `loadMutatedG6`: an in-memory copy cannot leak a mutated criterion onto disk, and the
 * shipped file is still verified byte-identical afterwards.
 */
function loadMutatedCriteria(sourcePath, from, to, tag) {
  const before = fs.readFileSync(sourcePath);
  const src = decodeBuffer(before);
  const patched = src.split(from).join(to);
  MUTATION_LOG.push({ key: path.basename(sourcePath) + ':' + tag, op: 'sourcePatch', needle: from, applied: patched !== src });
  const M = require('module');
  const mod = new M(sourcePath, null);
  mod.filename = sourcePath;
  mod.paths = M._nodeModulePaths(path.dirname(sourcePath));
  mod._compile(patched, sourcePath);
  return { exports: mod.exports, applied: patched !== src, identical: fs.readFileSync(sourcePath).equals(before) };
}

function loadMutatedG5b(from, to, tag) {
  return loadMutatedCriteria(G5B_SOURCE, from, to, tag);
}

async function runTests() {
  // The suite is async from T90 on. This first await also lets gate.js finish assigning
  // `module.exports` before gateApi() is called (circular require on the --selftest path).
  await Promise.resolve();
  CHECKS.length = 0;
  MUTATION_LOG.length = 0;
  INFOS.length = 0;
  const v = (key) => FIXTURES[key].virtual;
  // ---- T13 precondition: fixture naming convention (see FIXTURE_DISK_MUST_NOT_BE_MD).
  if (FIXTURE_DISK_MUST_NOT_BE_MD) {
    const offenders = Object.keys(FIXTURES).filter((k) => /\.md$/i.test(FIXTURES[k].disk));
    check(
      'T13 fixture files are not *.md, so a tree/ci run never judges the runner own fixtures',
      offenders.length === 0,
      'offenders=' + JSON.stringify(offenders)
    );
  }

  // ---- T1: G6-1 pending marker + same-label completion marker in one block.
  {
    const base = runSubset(makeCtx(['g6-1-pending']), ALL_SUBCHECKS);
    check(
      'T1 G6-1 detects pending(⑥)+completion(⑥ 实得) in one block',
      verdictOf(base.records, 'G6-1') === 'FAIL',
      'verdict=' + verdictOf(base.records, 'G6-1')
    );
    check('T1 G6-1 reports exactly one finding for the fixture', base.results['G6-1'].findings.length === 1,
      'findings=' + base.results['G6-1'].findings.length);
    const noDone = runSubset(
      makeCtx(['g6-1-pending'], {
        mutations: [{ key: 'g6-1-pending', op: 'dropLineContaining', needle: '（**实得**）' }],
      }),
      ALL_SUBCHECKS
    );
    check('T1 reverse mutation (drop completion row) clears G6-1', verdictOf(noDone.records, 'G6-1') === 'PASS',
      'verdict=' + verdictOf(noDone.records, 'G6-1'));
    const disabled = runSubset(makeCtx(['g6-1-pending']), without(['G6-1']));
    check('T1 delete-criterion mutation (G6-1 removed) leaves the corpus clean', failIds(disabled.records).length === 0,
      'fails=' + JSON.stringify(failIds(disabled.records)));

    // ⑥ F1: the completion-marker set is the UNION the directive enumerates, not the
    // bold-only intersection. Every accepted shape must fire on the real fixture, and
    // the plain shapes are exactly the ones that used to be missed.
    for (const shape of ['（实得）', '✅ 已完成', '✅ **已完成**']) {
      const m = runSubset(
        makeCtx(['g6-1-pending'], {
          mutations: [{ key: 'g6-1-pending', op: 'replace', from: '（**实得**）', to: shape }],
        }),
        ALL_SUBCHECKS
      );
      check('T1 F1 completion shape `' + shape + '` is detected',
        verdictOf(m.records, 'G6-1') === 'FAIL' && m.results['G6-1'].findings.length === 1,
        'verdict=' + verdictOf(m.records, 'G6-1') + ' findings=' + m.results['G6-1'].findings.length);
    }
    // Over-widening guard: the same plain bracket shape with a DIFFERENT label inside
    // the window must stay clean - i.e. widening must not degrade the label requirement.
    const otherLabel = runSubset(
      makeCtx(['g6-1-pending'], {
        mutations: [
          { key: 'g6-1-pending', op: 'replace', from: '（**实得**）', to: '（实得）' },
          { key: 'g6-1-pending', op: 'replace', from: '| ⑥ 独立扫描', to: '| ⑤ 预审' },
        ],
      }),
      ALL_SUBCHECKS
    );
    check('T1 F1 plain shape with a different label stays clean (label window intact)',
      verdictOf(otherLabel.records, 'G6-1') === 'PASS',
      'verdict=' + verdictOf(otherLabel.records, 'G6-1') + ' why=' + (otherLabel.results['G6-1'].findings[0] || {}).detail);
  }

  // ---- T2: self-reference guard on the verbatim OB-11 registration row.
  {
    const ob11 = historicalLines('ob11-registration-row.txt');
    check('T2 provenance file carries exactly one excerpt line', ob11.length === 1, 'lines=' + ob11.length);
    check('T2 fixture embeds the historical OB-11 row verbatim', fixtureText('g6-1-ob11').includes(ob11[0]),
      'excerpt length=' + ob11[0].length);
    const base = runSubset(makeCtx(['g6-1-ob11']), ALL_SUBCHECKS);
    check('T2 OB-11 row (with 冲突 marker) is clean', failIds(base.records).length === 0,
      'fails=' + JSON.stringify(failIds(base.records)));
    const mut = runSubset(
      makeCtx(['g6-1-ob11'], { mutations: [{ key: 'g6-1-ob11', op: 'replace', from: '冲突', to: '不一致' }] }),
      ALL_SUBCHECKS
    );
    check('T2 reverse mutation (drop the 冲突 exclusion marker) turns G6-1 red',
      JSON.stringify(failIds(mut.records)) === JSON.stringify(['G6-1']),
      'fails=' + JSON.stringify(failIds(mut.records)));
  }

  // ---- T4: G6-2 budget-clause exemption vs realized-clause comparison.
  {
    const hist = historicalLines('a1-cost-clauses.txt');
    check('T4 provenance file carries the two historical cost rows', hist.length === 2, 'lines=' + hist.length);
    check('T4 fixture embeds both historical cost rows verbatim',
      hist.every((l) => fixtureText('g6-2-cost').includes(l)), 'rows=' + hist.length);
    const gi = G6.internals;
    const va = gi.vecText(gi.costClause(hist[0]));
    const vb = gi.vecText(gi.costClause(hist[1]));
    check('T4 cost-clause parser yields identical realized vectors for the historical pair',
      va === vb && va === 'total=3+⑥×1+⑦×2', 'v1.9=' + va + ' c0e=' + vb);
    const base = runSubset(makeCtx(['g6-2-cost']), ALL_SUBCHECKS);
    check('T4 budget clause is exempt: consistent rows pass G6-2', verdictOf(base.records, 'G6-2') === 'PASS',
      'verdict=' + verdictOf(base.records, 'G6-2'));
    const mut = runSubset(
      makeCtx(['g6-2-cost'], { mutations: [{ key: 'g6-2-cost', op: 'firstReplace', from: '预算', to: '成本' }] }),
      ALL_SUBCHECKS
    );
    check('T4 reverse mutation (预算 -> 成本) turns G6-2 red', verdictOf(mut.records, 'G6-2') === 'FAIL',
      'verdict=' + verdictOf(mut.records, 'G6-2'));
    const disabled = runSubset(makeCtx(['g6-2-cost'], {
      mutations: [{ key: 'g6-2-cost', op: 'firstReplace', from: '预算', to: '成本' }],
    }), without(['G6-2']));
    check('T4 delete-criterion mutation (G6-2 removed) leaves the mutated corpus clean',
      failIds(disabled.records).length === 0, 'fails=' + JSON.stringify(failIds(disabled.records)));
  }

  // ---- T5: legal run id.
  {
    const r = runSubset(makeCtx(['g6-3-legal']), ALL_SUBCHECKS);
    check('T5 legal 11-digit run id passes G6-3', verdictOf(r.records, 'G6-3') === 'PASS',
      'verdict=' + verdictOf(r.records, 'G6-3'));
    check('T5 legal fixture yields no finding', r.results['G6-3'].findings.length === 0,
      'findings=' + r.results['G6-3'].findings.length);
  }

  // ---- T6: placeholder run ids.
  {
    const r = runSubset(makeCtx(['g6-3-bad']), ALL_SUBCHECKS);
    check('T6 placeholder run ids fail G6-3', verdictOf(r.records, 'G6-3') === 'FAIL',
      'verdict=' + verdictOf(r.records, 'G6-3'));
    check('T6 one finding per placeholder line (4)', r.results['G6-3'].findings.length === 4,
      'findings=' + r.results['G6-3'].findings.length);
    const disabled = runSubset(makeCtx(['g6-3-bad']), without(['G6-3']));
    check('T6 delete-criterion mutation (G6-3 removed) leaves the corpus clean', failIds(disabled.records).length === 0,
      'fails=' + JSON.stringify(failIds(disabled.records)));
  }

  // ---- F7: G6-3 enforces the documented 9-13 digit band from BOTH sides.
  // The criterion text says `run` + space + 9-13 digits; before F7 the code only
  // rejected 1-2 digits and >= 14 digits, so 3-8 digit ids passed (fail-open).
  // Batch 2e narrows the DIGIT-RUN rules with `(?!\s*[A-Za-z\u4e00-\u9fff])`: a run
  // immediately followed by a word is a prose count, not an id. The band is therefore
  // asserted in token-final AND backticked form (both are shapes a real id takes), while
  // the prose shapes and the context-free placeholder rules are pinned separately below.
  {
    const inBand = (n) => n >= 9 && n <= 13;
    const forms = [
      ['token-final', (id) => 'run ' + id],
      ['backticked', (id) => '`run ' + id + '`'],
    ];
    for (const [formName, form] of forms) {
      for (let n = 1; n <= 20; n++) {
        const id = '3'.repeat(n);
        const want = inBand(n) ? 'PASS' : 'FAIL';
        const got = g63Probe(form(id));
        check(
          'F7 G6-3 boundary table (' + formName + '): ' + n + '-digit id `run ' + id + '` must ' + want,
          got.verdict === want,
          'verdict=' + got.verdict + ' want=' + want + ' findings=' + got.findings + ' :: ' + got.why
        );
        if (n >= 3 && n <= 8) {
          check(
            'F7 G6-3 floor rule (' + formName + '): the ' + n + '-digit reject names the 9-digit floor',
            /below the 9-digit floor/.test(got.why),
            got.why
          );
        }
      }
    }
    const named = [
      ['run 0', 'FAIL', 'all-zero id, 1 digit'],
      ['run 000000', 'FAIL', 'all-zero id, 6 digits'],
      ['run ' + '0'.repeat(20), 'FAIL', 'all-zero id, 20 digits (fails at any length)'],
      ['`run ' + '0'.repeat(20) + '`', 'FAIL', 'all-zero id, 20 digits, backticked'],
      ['run <RUN_ID>', 'FAIL', 'angle-bracket placeholder'],
      ['run TBD', 'FAIL', 'word placeholder TBD'],
      ['run TODO', 'FAIL', 'word placeholder TODO'],
      ['run N/A', 'FAIL', 'word placeholder N/A'],
      ['run 待定', 'FAIL', 'placeholder wording 待'],
      ['run 占位', 'FAIL', 'placeholder wording 占位'],
      ['run 35646859765', 'PASS', 'real-world 11-digit run id'],
      ['`run 35646859765`', 'PASS', 'real-world 11-digit run id inside a code span'],
      // Token-final / punctuation-terminal shapes: no following word ⇒ still judged.
      ['see run 111', 'FAIL', 'token-final 3-digit id at end of line'],
      ['run 1234。', 'FAIL', '3-8 digit id terminated by CJK punctuation (not a word)'],
      ['run 7！', 'FAIL', '1-2 digit id terminated by punctuation'],
      ['report run 123456789012345！', 'FAIL', '>= 14 digit id terminated by punctuation'],
      // Context-free placeholder rules: checked in any context, prose included.
      ['see run <RUN_ID> here', 'FAIL', 'angle-bracket placeholder mid-prose'],
      ['see run TBD here', 'FAIL', 'word placeholder TBD mid-prose'],
      ['see run TODO here', 'FAIL', 'word placeholder TODO mid-prose'],
      ['see run N/A here', 'FAIL', 'word placeholder N/A mid-prose'],
      ['see run 待定 here', 'FAIL', 'CJK placeholder 待 mid-prose'],
      ['see run 占位 here', 'FAIL', 'CJK placeholder 占位 mid-prose'],
      // A BACKTICKED token is judged (batch 2e request item 2: `run 1234` inside backticks
      // must still fail, which is what makes the 2e lookahead a prose-only narrowing).
      ['`run 1234`', 'FAIL', 'backticked malformed id stays judged'],
      ['The run log shows `run 1234` as the marker.', 'FAIL', 'backticked malformed id inside a prose sentence'],
    ];
    for (const row of named) {
      const got = g63Probe(row[0]);
      check(
        'F7 G6-3 named case `' + row[0] + '` (' + row[2] + ') must ' + row[1],
        got.verdict === row[1],
        'verdict=' + got.verdict + ' want=' + row[1] + ' :: ' + got.why
      );
    }

    // ---- 2e: prose counts (the measured step-4 false positives) plus the pre-existing
    // repository instance `docs/t027/B3B_DESIGN.md:236` must yield NO finding, for every
    // digit-run rule. A regression that drops the lookahead turns these red.
    const prose = [
      ['The retry loop was executed run 1234 times by the harness.', '3-8 digit rule vs ASCII word'],
      ['连续 run 12 次后任务完成。', '1-2 digit rule vs CJK word'],
      ['`inventory run 1 failed`', 'pre-existing docs/t027/B3B_DESIGN.md:236 shape (1-2 digit rule)'],
      ['run 111 次后停止。', '3-8 digit rule vs CJK word'],
      ['run 000 次。', 'all-zero rule vs CJK word'],
      ['run 123456789012345 次。', '>= 14 digit rule vs CJK word'],
      ['the tool ran run 1234 quickly', '3-8 digit rule vs ASCII word (no punctuation)'],
      ['see run 7 files', '1-2 digit rule vs ASCII word'],
    ];
    for (const row of prose) {
      const got = g63Probe(row[0]);
      check(
        '2e G6-3 prose probe `' + row[0] + '` (' + row[1] + ') must PASS (no finding)',
        got.verdict === 'PASS' && got.findings === 0,
        'verdict=' + got.verdict + ' findings=' + got.findings + ' :: ' + got.why
      );
    }
    check(
      '2e G6-3 prose probes are load-bearing: the same digit runs DO fail when token-final',
      g63Probe('run 1234').verdict === 'FAIL' &&
        g63Probe('run 12').verdict === 'FAIL' &&
        g63Probe('run 000').verdict === 'FAIL' &&
        g63Probe('run 123456789012345').verdict === 'FAIL' &&
        g63Probe('`run 1234`').verdict === 'FAIL',
      'prose narrowing is the only reason the prose probes pass'
    );

    // ---- 2f (NF-2): the LEADING word boundary on every G6-3 rule.
    // Before 2f `run\s+\d{1,2}` also matched inside a word, so `rerun 1234` /
    // `The harness will rerun 1234.` produced a spurious FAIL - a false-positive class in a
    // CI-blocking gate (0 instances in the repo today, but the class must be closed, not
    // merely unobserved). Every rule now carries `(?<![A-Za-z\u4e00-\u9fff])`.
    const leadingBoundary = [
      ['rerun 1234', 'ASCII letter immediately before `run`'],
      ['The harness will rerun 1234.', 'word-embedded `run` inside a prose sentence'],
      ['在run 1234', 'CJK ideograph glued to the FRONT of `run`'],
      ['prerun 12', 'ASCII-letter prefix on the 1-2 digit rule'],
      ['rerun <RUN_ID>', 'placeholder rule carries the leading guard too (NF-2 consistency)'],
      ['prerun TBD', 'word-placeholder rule carries the leading guard too'],
    ];
    for (const row of leadingBoundary) {
      const got = g63Probe(row[0]);
      check(
        '2f G6-3 leading-boundary probe `' + row[0] + '` (' + row[1] + ') must PASS (no finding)',
        got.verdict === 'PASS' && got.findings === 0,
        'verdict=' + got.verdict + ' findings=' + got.findings + ' :: ' + got.why
      );
    }

    // The still-judged shapes: a NON-word character (or the line start) precedes `run`, and
    // the digit run is not followed by a word - the guard must not have narrowed these.
    const stillJudged = [
      ['see run 1234', 'token-final 3-8 digit id mid-prose'],
      ['（run 1234）', 'id wrapped in CJK parentheses'],
      ['`run 1234`', 'backticked malformed id'],
      ['run 1234。', 'id terminated by CJK punctuation'],
      ['run 111', '3-digit id at end of line'],
      ['run TBD', 'word placeholder at end of line'],
      ['see run TBD here', 'word placeholder mid-prose'],
    ];
    for (const row of stillJudged) {
      const got = g63Probe(row[0]);
      check(
        '2f G6-3 still-judged probe `' + row[0] + '` (' + row[1] + ') must FAIL',
        got.verdict === 'FAIL' && got.findings === 1,
        'verdict=' + got.verdict + ' findings=' + got.findings + ' :: ' + got.why
      );
    }

    // The word-followed exemptions (2e narrows the digit-run rules AFTER the digits; 2f does
    // not touch that side). The backticked form is the NF-1 case: backticks do NOT judge a
    // digit run that a word still follows, so the criterion text must say "backticked AND
    // not followed by a word", not "backticked".
    const wordFollowed = [
      ['run 1234 times', 'digit run followed by an ASCII word'],
      ['连续 run 12 次', 'digit run followed by a CJK word'],
      ['`run 1234 times`', 'BACKTICKED digit run still followed by a word (NF-1 prose correction)'],
    ];
    for (const row of wordFollowed) {
      const got = g63Probe(row[0]);
      check(
        '2f G6-3 word-followed exemption `' + row[0] + '` (' + row[1] + ') must PASS (no finding)',
        got.verdict === 'PASS' && got.findings === 0,
        'verdict=' + got.verdict + ' findings=' + got.findings + ' :: ' + got.why
      );
    }

    // Glued forms: no separator before the trailing word. The documented consequence is that
    // `run 1234times` / `run 12345678次` are NOT judged - the lookahead sees a word
    // immediately after the digits and reads the token as prose. This is the accepted cost of
    // the 2e prose narrowing (a real id is never glued to the next word), asserted here so a
    // future tightening has to acknowledge it explicitly.
    const glued = [
      ['run 1234times', 'no separator before the trailing ASCII word'],
      ['run 12345678次', 'no separator before the trailing CJK word'],
    ];
    for (const row of glued) {
      const got = g63Probe(row[0]);
      check(
        '2f G6-3 glued-form consequence `' + row[0] + '` (' + row[1] + ') must PASS (documented, not a defect)',
        got.verdict === 'PASS' && got.findings === 0,
        'verdict=' + got.verdict + ' findings=' + got.findings + ' :: ' + got.why
      );
    }
  }

  // ---- T7: expiring literals and the whitelist mechanism.
  {
    const base = runSubset(makeCtx(['g6-4-literals']), ALL_SUBCHECKS);
    check('T7 expiring literals fail G6-4', verdictOf(base.records, 'G6-4') === 'FAIL',
      'verdict=' + verdictOf(base.records, 'G6-4'));
    check('T7 two literal lines produce two findings', base.results['G6-4'].findings.length === 2,
      'findings=' + base.results['G6-4'].findings.length);
    const one = runSubset(
      makeCtx(['g6-4-literals'], {
        whitelist: [{ match: '995/995', file: v('g6-4-literals'), reason: 'T7 mutation: register one of two' }],
      }),
      ALL_SUBCHECKS
    );
    check('T7 whitelisting ONE of two findings leaves G6-4 red with one fatal finding',
      verdictOf(one.records, 'G6-4') === 'FAIL' && one.results['G6-4'].fatal.length === 1,
      'verdict=' + verdictOf(one.records, 'G6-4') + ' fatal=' + one.results['G6-4'].fatal.length);
    const both = runSubset(
      makeCtx(['g6-4-literals'], {
        whitelist: [
          { match: '995/995', file: v('g6-4-literals'), reason: 'T7 mutation A' },
          { match: '共 128 个文件', file: v('g6-4-literals'), reason: 'T7 mutation B' },
        ],
      }),
      ALL_SUBCHECKS
    );
    check('T7 whitelisting both findings turns G6-4 green (whitelist is load-bearing)',
      verdictOf(both.records, 'G6-4') === 'PASS' && both.records.filter((r) => r.verdict === 'SKIP').length === 2,
      'verdict=' + verdictOf(both.records, 'G6-4') + ' skips=' + both.records.filter((r) => r.verdict === 'SKIP').length);
  }

  // ---- T8: missing artifacts block.
  {
    const r = runSubset(makeCtx(['g7-a']), ALL_SUBCHECKS);
    check('T8 report without an artifacts block fails G7-a', verdictOf(r.records, 'G7-a') === 'FAIL',
      'verdict=' + verdictOf(r.records, 'G7-a'));
    const disabled = runSubset(makeCtx(['g7-a']), without(['G7-a']));
    check('T8 delete-criterion mutation (G7-a removed) leaves the corpus clean', failIds(disabled.records).length === 0,
      'fails=' + JSON.stringify(failIds(disabled.records)));
  }

  // ---- T9: artifacts row disposition.
  {
    const r = runSubset(makeCtx(['g7-b-bad']), ALL_SUBCHECKS);
    check('T9 unresolved repo disposition (tmp path, omitted token) fails G7-b',
      verdictOf(r.records, 'G7-b') === 'FAIL', 'verdict=' + verdictOf(r.records, 'G7-b'));
    const local = runSubset(
      makeCtx(['g7-b-bad'], {
        mutations: [{ key: 'g7-b-bad', op: 'replace', from: 'tmp/drfix/A3.txt\n', to: 'tmp/drfix/A3.txt\tlocal-only\n' }],
      }),
      ALL_SUBCHECKS
    );
    check('T9 marking the tmp path local-only turns G7-b green', verdictOf(local.records, 'G7-b') === 'PASS',
      'verdict=' + verdictOf(local.records, 'G7-b'));
    const unknown = runSubset(
      makeCtx(['g7-b-bad'], {
        mutations: [{ key: 'g7-b-bad', op: 'replace', from: 'tmp/drfix/A3.txt\n', to: 'tmp/drfix/A3.txt\tarchived\n' }],
      }),
      ALL_SUBCHECKS
    );
    check('T9 unknown disposition token fails G7-b', verdictOf(unknown.records, 'G7-b') === 'FAIL',
      'verdict=' + verdictOf(unknown.records, 'G7-b'));
  }

  // ---- T10: declared repo artifact must resolve.
  {
    const ok = runSubset(makeCtx(['g7-b-good']), ALL_SUBCHECKS);
    check('T10 existing repo artifact + local-only + missing-historical pass G7-b',
      verdictOf(ok.records, 'G7-b') === 'PASS', 'verdict=' + verdictOf(ok.records, 'G7-b'));
    const broken = runSubset(
      makeCtx(['g7-b-good'], {
        mutations: [
          {
            key: 'g7-b-good',
            op: 'replace',
            from: 'docs/validation/dr-fix-enforcement-proxy.md\trepo',
            to: 'docs/validation/does-not-exist.md\trepo',
          },
        ],
      }),
      ALL_SUBCHECKS
    );
    check('T10 unresolvable repo artifact fails G7-b', verdictOf(broken.records, 'G7-b') === 'FAIL',
      'verdict=' + verdictOf(broken.records, 'G7-b'));
  }

  // ---- T11: finding row disposition cell.
  {
    const r = runSubset(makeCtx(['g7-c']), ALL_SUBCHECKS);
    check('T11 finding row without a disposition cell fails G7-c', verdictOf(r.records, 'G7-c') === 'FAIL',
      'verdict=' + verdictOf(r.records, 'G7-c'));
    const fixed = runSubset(
      makeCtx(['g7-c'], {
        mutations: [
          {
            key: 'g7-c',
            op: 'replace',
            from: '| **High** | 证据链缺失 | |',
            to: '| **High** | 证据链缺失 | 已修 |',
          },
        ],
      }),
      ALL_SUBCHECKS
    );
    check('T11 adding the disposition cell turns G7-c green', verdictOf(fixed.records, 'G7-c') === 'PASS',
      'verdict=' + verdictOf(fixed.records, 'G7-c'));
    const disabled = runSubset(makeCtx(['g7-c']), without(['G7-c']));
    check('T11 delete-criterion mutation (G7-c removed) leaves the corpus clean',
      failIds(disabled.records).length === 0, 'fails=' + JSON.stringify(failIds(disabled.records)));
  }

  // ---- G7-d (architecture design section 3): stopped state must be marked incomplete.
  {
    const r = runSubset(makeCtx(['g7-d']), ALL_SUBCHECKS);
    check('G7-d stopped status line without 已停止——未完成 fails', verdictOf(r.records, 'G7-d') === 'FAIL',
      'verdict=' + verdictOf(r.records, 'G7-d'));
    check('G7-d fires only on the status line, not on prose naming the rule (self-reference guard)',
      r.results['G7-d'].findings.length === 1, 'findings=' + r.results['G7-d'].findings.length);
    const fixed = runSubset(
      makeCtx(['g7-d'], {
        mutations: [
          {
            key: 'g7-d',
            op: 'replace',
            from: '已停止（等用户裁决后决定是否重启）',
            to: '已停止——未完成（等用户裁决后决定是否重启）',
          },
        ],
      }),
      ALL_SUBCHECKS
    );
    check('G7-d adding the incomplete mark turns it green', verdictOf(fixed.records, 'G7-d') === 'PASS',
      'verdict=' + verdictOf(fixed.records, 'G7-d'));
  }

  // ---- T14: whitelist source rule - one loader, both criteria (F1).
  {
    const sTree = resolveWhitelistSource({ kind: 'tree' });
    const sIndex = resolveWhitelistSource({ kind: 'index' });
    const sRange = resolveWhitelistSource({ kind: 'range', base: 'A', head: 'B' });
    const sCi = resolveWhitelistSource({ kind: 'ci' });
    check(
      'T14 tree/index resolve whitelists from the working tree',
      sTree.kind === 'worktree' && sIndex.kind === 'worktree',
      JSON.stringify([sTree, sIndex])
    );
    check(
      'T14 range/ci resolve whitelists from the endpoint revision (range -> head, ci -> HEAD)',
      sRange.kind === 'endpoint' && sRange.ref === 'B' && sCi.kind === 'endpoint' && sCi.ref === 'HEAD',
      JSON.stringify([sRange, sCi])
    );
    const shared = makeCtx(['g6-4-literals']);
    const sink = createReport();
    const before = shared.loaderCalls.length;
    G6.subchecks.find((s) => s.id === 'G6-4').run(shared, sink);
    const g6Calls = shared.loaderCalls.slice(before);
    const mid = shared.loaderCalls.length;
    G4B.run(shared, sink);
    const g4Calls = shared.loaderCalls.slice(mid);
    check(
      'T14 G6 reads its whitelist through ctx.loadWhitelist',
      g6Calls.length === 1 && /g6-whitelist\.txt$/.test(g6Calls[0]),
      JSON.stringify(g6Calls)
    );
    check(
      'T14 G4b reads its whitelist through the same ctx.loadWhitelist',
      g4Calls.length === 1 && /cjk-newwords\.txt$/.test(g4Calls[0]),
      JSON.stringify(g4Calls)
    );
    const rec = sink.records.map((r) => r.id + ' ' + r.verdict + ' ' + r.detail).join(' ;; ');
    check(
      'T14 both criteria print the whitelist source they used',
      /G6-4[^;]*whitelist-source=worktree/.test(rec) && /G4b[^;]*whitelist-source=worktree/.test(rec),
      rec
    );
  }

  // ---- T15: G7-b `repo` disposition is scope-consistent (F2, F2 probe).
  {
    const repoRoot = selftestRepoRoot();
    const ignored = resolveRepoArtifact(repoRoot, 'tree', null, 'tmp/probe-artifact.txt');
    check(
      'T15 tree scope rejects a gitignored / never-staged path marked repo (F2 probe)',
      ignored.ok === false && /index/.test(ignored.reason),
      JSON.stringify(ignored)
    );
    const indexed = resolveRepoArtifact(repoRoot, 'tree', null, 'docs/DELIVERY_DIRECTIVE.md');
    check('T15 tree scope accepts a path present in the index and on disk', indexed.ok === true, JSON.stringify(indexed));
    // Recorded-evidence assertion. It must NOT hard-depend on the old commit: a shallow
    // clone (CI) lacks `1b01115`, and "object unavailable" is an environment fact, not a
    // regression. Unavailable ⇒ SKIP with an explicit INFO line (batch 2g robustness).
    if (!revAvailable(repoRoot, '1b01115')) {
      info(
        'T15 range-scope repo-artifact evidence SKIPPED (INFO): revision 1b01115 is unavailable in this clone (shallow clone?)',
        'assertion would otherwise be red for a reason the code does not control'
      );
    } else {
      const atRef = resolveRepoArtifact(repoRoot, 'range', '1b01115', 'docs/validation/dr-fix-enforcement-proxy.md');
      check(
        'T15 range scope still resolves repo artifacts at the endpoint revision',
        atRef.ok === true,
        JSON.stringify(atRef)
      );
    }
    // Any-commit variant of the same F1 rule (batch 2g): `range:HEAD..HEAD` needs no
    // historical object, so the assertion holds in every clone. A whitelist path the
    // endpoint revision does not carry must resolve to `endpoint:<rev>` with ZERO
    // entries - never fall back to the working tree (the F1 failure mode).
    const anyCtx = createContext({ repoRoot, scope: 'range:HEAD..HEAD' });
    const absent = anyCtx.loadWhitelist('tools/gates/absent-f2f3-probe-whitelist.txt');
    check(
      'T15 whitelist source resolves to endpoint:<rev> and yields zero entries when the endpoint revision lacks the file',
      /^endpoint:/.test(absent.source) && absent.entries.length === 0 && absent.text === null,
      JSON.stringify(absent)
    );
    const headLabel = whitelistSourceLabel(resolveWhitelistSource({ kind: 'range', base: 'HEAD', head: 'HEAD' }));
    // The label must name the ACTUAL endpoint revision, not a hardcoded one: the
    // assertion is therefore true for whatever commit this clone happens to be on.
    const headRev = cp
      .spawnSync('git', ['rev-parse', 'HEAD'], { cwd: repoRoot, encoding: 'utf8', windowsHide: true })
      .stdout.trim();
    const realCtx = createContext({ repoRoot, scope: 'range:' + headRev + '..' + headRev });
    const real = realCtx.loadWhitelist('tools/gates/absent-f2f3-probe-whitelist.txt');
    check(
      'T15 any-commit variant: endpoint label + zero entries hold for the real HEAD revision too',
      headLabel === 'endpoint:HEAD' && real.source === 'endpoint:' + headRev && real.entries.length === 0,
      JSON.stringify({ headLabel, realSource: real.source, headRev, entries: real.entries.length })
    );
    const probe = (rows) => {
      const ctx = makeCtx(['g7-b-good'], {
        mutations: [{ key: 'g7-b-good', op: 'replace', from: 'docs/validation/dr-fix-enforcement-proxy.md\trepo', to: rows }],
      });
      const sink = createReport();
      G7.subchecks.find((s) => s.id === 'G7-b').run(ctx, sink);
      return verdictOf(sink.records, 'G7-b');
    };
    check(
      'T15 G7-b FAILs an ignored path marked repo in tree scope',
      probe('tmp/gates-f2-not-staged.txt\trepo') === 'FAIL',
      'verdict=' + probe('tmp/gates-f2-not-staged.txt\trepo')
    );
    check(
      'T15 G7-b accepts the same row once the path is in the index',
      probe('docs/DELIVERY_DIRECTIVE.md\trepo') === 'PASS',
      'verdict=' + probe('docs/DELIVERY_DIRECTIVE.md\trepo')
    );
  }

  // ---- T16: G7-c disposition vocabulary covers both languages (F3, F3 probe).
  {
    const cnTokens = ['已修', '已整改', '已闭合', '已处置', '接受', '拒收', '记录在案', '待办', '观察中', '待议', '已停止'];
    const enTokens = [
      'Fixed',
      'Resolved',
      'Closed',
      'Accepted',
      'Rejected',
      'Deferred',
      'Recorded',
      'To do',
      'Observed',
      'To be discussed',
      'Not a problem',
      'Documented',
    ];
    const tokens = G7.internals.DISPOSITION_TOKENS;
    check(
      'T16 disposition vocabulary covers the CN and EN token sets stated in 6.3',
      cnTokens.every((t) => tokens.indexOf(t) >= 0) && enTokens.every((t) => tokens.indexOf(t) >= 0),
      'tokens=' + tokens.length
    );
    for (const t of enTokens) {
      const r = runSubset(
        makeCtx(['g7-c'], {
          mutations: [
            { key: 'g7-c', op: 'replace', from: '| **High** | 证据链缺失 | |', to: '| **High** | evidence chain missing | ' + t + ' |' },
          ],
        }),
        ALL_SUBCHECKS
      );
      check(
        'T16 G7-c accepts the English disposition `' + t + '`',
        verdictOf(r.records, 'G7-c') === 'PASS',
        'verdict=' + verdictOf(r.records, 'G7-c')
      );
    }
    const none = runSubset(makeCtx(['g7-c']), ['G7-c']);
    check(
      'T16 G7-c still rejects a finding row with no disposition cell',
      verdictOf(none.records, 'G7-c') === 'FAIL',
      'verdict=' + verdictOf(none.records, 'G7-c')
    );
  }

  // ---- F2 (batch 2g, ⑤ pre-review Medium): the G7-c disposition must be the row's
  // LAST CELL, not a substring anywhere on the line. Before the fix
  // `| **High** | 描述里写“已修” | |` PASSED because the token sat inside the description.
  {
    const head = '# report\n\n## 3. findings\n\n| 严重度 | 发现 | 处置 |\n|---|---|---|\n';
    const rows = [
      ['| **High** | 描述里写“已修” | |', 'FAIL', 'disposition token inside the description cell, disposition cell empty'],
      ['| **High** | evidence chain missing | Fixed |', 'PASS', 'English disposition in the last cell'],
      ['| **High** | 描述里写“已修” | 拒收 |', 'PASS', 'CN disposition in the last cell (token also appears in the description)'],
      ['| **Medium** | description says "Resolved" | Rejected |', 'PASS', 'another EN token pair resolves in the last cell'],
      ['| **High** | evidence chain missing', 'FAIL', 'row with no disposition cell at all (no trailing pipe)'],
      ['| **High** | 证据链缺失 |', 'FAIL', 'row with a structurally present but EMPTY disposition cell'],
      ['| **Low** | 描述含“已修” | 已修 |', 'PASS', 'control: token in both cells'],
    ];
    for (const [row, want, why] of rows) {
      const got = g7Probe('G7-c', head + row);
      check(
        'F2 G7-c structural disposition probe `' + row + '` (' + why + ') must ' + want,
        got.verdict === want,
        'verdict=' + got.verdict + ' want=' + want + ' findings=' + got.findings + ' :: ' + got.why
      );
    }
    check(
      'F2 G7-c takes the disposition from the LAST cell only (internals)',
      G7.internals.dispositionCell('| **High** | 描述里写“已修” | |') === '' &&
        G7.internals.dispositionCell('| **High** | desc | 已修 |') === '已修' &&
        G7.internals.dispositionCell('| **High** | 证据链缺失') === '证据链缺失',
      JSON.stringify([
        G7.internals.dispositionCell('| **High** | 描述里写“已修” | |'),
        G7.internals.dispositionCell('| **High** | desc | 已修 |'),
      ])
    );
  }

  // ---- F3 (batch 2g, ⑤ pre-review Medium): the G7-d stopped-state token set must be
  // bilingual, because G7 targets the `_EN` reports. Before the fix
  // `| Status | Stopped (pending user ruling) |` passed while G7-d claimed EN coverage.
  {
    const head = '# report\n\n## 2. status\n\n';
    check(
      'F3 G7-d stopped-state vocabulary is bilingual (internals)',
      ['已停止', '停止态', 'Stopped', 'Halted'].every((t) => G7.internals.STOP_TOKENS.indexOf(t) >= 0) &&
        ['已停止——未完成', 'Stopped — incomplete'].every((m) => G7.internals.STOP_MARKS.indexOf(m) >= 0),
      JSON.stringify({ tokens: G7.internals.STOP_TOKENS, marks: G7.internals.STOP_MARKS })
    );
    const rows = [
      ['| Status | Stopped (pending user ruling) |', 'FAIL', 'EN status line without the incomplete mark'],
      ['| Status | Stopped — incomplete |', 'PASS', 'EN status line carrying the EN incomplete mark'],
      ['| Status | 已停止——未完成（等用户裁决） |', 'PASS', 'CN status line carrying the CN incomplete mark'],
      ['| Status | 已停止（等用户裁决后决定是否重启） |', 'FAIL', 'CN status line without the mark'],
      ['| Status | Halted (awaiting ruling) |', 'FAIL', 'Halted is part of the EN token set'],
      ['| Status | halted (awaiting ruling) |', 'FAIL', 'EN tokens match case-insensitively (lowercase halted)'],
      ['| Status | stopped — incomplete |', 'PASS', 'the EN mark matches case-insensitively too'],
      [
        '| Status | Stopped (pending user ruling) |\n\nStopped — incomplete\n\n## 4. notes\n\n(nothing)\n',
        'PASS',
        'the mark appears later in the SAME block, so the row is closed out',
      ],
    ];
    for (const [row, want, why] of rows) {
      const got = g7Probe('G7-d', head + row);
      check(
        'F3 G7-d bilingual stopped-state probe `' + row.split('\n')[0] + '` (' + why + ') must ' + want,
        got.verdict === want,
        'verdict=' + got.verdict + ' want=' + want + ' findings=' + got.findings + ' :: ' + got.why
      );
    }
    // Self-reference guard (unchanged by F3): a CN prose line naming 停止态 is not a
    // status line and must yield NO finding.
    const prose = g7Probe('G7-d', '# report\n\n## 6. gaps\n\n已知**无机械判据**（停止态报告头标记）= OB-10 所指缺口。\n');
    check(
      'F3 G7-d ignores a CN prose line naming 停止态 (self-reference guard)',
      prose.verdict === 'PASS' && prose.findings === 0,
      'verdict=' + prose.verdict + ' findings=' + prose.findings
    );
  }

  // ---- T72: G7-e verdict-line closed set (OB-42, v1.33).
  {
    const ok = g7Probe('G7-e', '# report\n\n**RE-REVIEW**: PASS（无 Medium+）\n');
    check(
      'T72 OB-42 positive control: a closed-set verdict line passes (bold marker + parenthetical note allowed)',
      ok.verdict === 'PASS' && ok.findings === 0,
      'verdict=' + ok.verdict + ' findings=' + ok.findings + ' :: ' + ok.why
    );
    const outOfSet = g7Probe('G7-e', '# report\n\nFINAL REVIEW: MAYBE\n');
    check(
      'T72 OB-42 an out-of-set value under a closed-set prefix is a format deviation',
      outOfSet.verdict === 'FAIL' && outOfSet.findings === 1 && /outside the closed set/.test(outOfSet.why),
      'verdict=' + outOfSet.verdict + ' :: ' + outOfSet.why
    );
    const wrongPrefix = g7Probe('G7-e', '# report\n\nTEST: PASS\n');
    check(
      'T72 OB-42 a value legal for ANOTHER prefix is still a deviation (per-prefix sets, not one merged set)',
      wrongPrefix.verdict === 'FAIL' && /outside the closed set/.test(wrongPrefix.why),
      'verdict=' + wrongPrefix.verdict + ' :: ' + wrongPrefix.why
    );
    const bare = g7Probe('G7-e', '# report\n\n**PASS**\n');
    check(
      'T72 OB-42 the bare-token rule: a prefix-less `PASS` is a deviation',
      bare.verdict === 'FAIL' && /bare verdict token/.test(bare.why),
      'verdict=' + bare.verdict + ' :: ' + bare.why
    );
    const external = g7Probe('G7-e', '# report\n\nVERDICT: FINDINGS\n');
    check(
      'T72 OB-42 the table-external rule: an unknown prefix carrying exactly one closed value is a deviation',
      external.verdict === 'FAIL' && /table-external prefix/.test(external.why),
      'verdict=' + external.verdict + ' :: ' + external.why
    );
    const reResidual = g7Probe('G7-e', '# report\n\nRE_REVIEW: PASS\n');
    check(
      'T72 OB-42 a residual `RE_` placeholder is a deviation (4.1 abolished it)',
      reResidual.verdict === 'FAIL' && /residual `RE_` placeholder/.test(reResidual.why),
      'verdict=' + reResidual.verdict + ' :: ' + reResidual.why
    );
    const gateReading = g7Probe('G7-e', '# report\n\nSELFTEST: PASS 362/362\nGATE REPORT scope=tree\n');
    check(
      'T72 OB-42 stated boundary: a gate reading that only LOOKS like a verdict line is not judged',
      gateReading.verdict === 'PASS' && gateReading.findings === 0,
      'verdict=' + gateReading.verdict + ' findings=' + gateReading.findings + ' :: ' + gateReading.why
    );
    const quoted = g7Probe('G7-e', '# report\n\n示例行（以下形态出现即 FAIL）：FINAL REVIEW: MAYBE\n');
    check(
      'T72 OB-42 self-reference guard: an illegal form quoted on a marked line is skipped',
      quoted.verdict === 'PASS' && quoted.findings === 0,
      'verdict=' + quoted.verdict + ' findings=' + quoted.findings + ' :: ' + quoted.why
    );
    const mut = loadMutatedModule(G7_SOURCE, G7E_MEMBERSHIP, '      return null;\n', 'ob42-membership');
    check(
      'T72 OB-42 mutation applied: the membership line matched g7.js (a stale patch would weaken the suite silently)',
      mut.applied === true,
      'applied=' + mut.applied
    );
    const blind = g7Probe('G7-e', '# report\n\nFINAL REVIEW: MAYBE\n', mut.exports);
    check(
      'T72 OB-42 load-bearing proof: accepting any recognisable value makes the SAME out-of-set line pass',
      blind.verdict === 'PASS',
      'verdict=' + blind.verdict + ' :: ' + blind.why
    );
    check(
      'T72 restore: g7.js is byte-identical after the mutation window and the cached module still fails the line',
      mut.identical === true && g7Probe('G7-e', '# report\n\nFINAL REVIEW: MAYBE\n').verdict === 'FAIL',
      'identical=' + mut.identical
    );
  }

  // ---- T73: G5-c appendix-B call strings against the 2.2 qualified-name column (OB-29).
  {
    const sec22 = (rows) => '### 2.2 x\n\n| a | b | c | 限定名 | d |\n|---|---|---|---|---|\n' + rows + '\n';
    const apxB = (calls) => '## 附录 B\n\n```\n' + calls + '\n```\n';
    const cnGood = sec22('| r | ① | `x` | `DeepSeek V4 Pro (deepseek)` | `deepseek-v4-pro` |\n');
    const enGood = sec22('| r | ① | `x` | `GLM-5.3 (glm)` | `glm-5.3` |\n');
    const ok = g5cProbe(cnGood + apxB("载体：runSubagent(agentName='a', model='DeepSeek V4 Pro (deepseek)')"), enGood);
    check(
      'T73 OB-29 positive control: a call string matching the 2.2 qualified name passes (code span vs plain text is normalised away)',
      ok.verdict === 'PASS',
      'verdict=' + ok.verdict + ' :: ' + ok.detail
    );
    const bad = g5cProbe(cnGood + apxB("载体：runSubagent(agentName='a', model='GPT-9-Turbo (copilot)')"), enGood);
    check(
      'T73 OB-29 a call string outside the 2.2 qualified-name column fails',
      bad.verdict === 'FAIL' && /is not in the 2.2 qualified-name column/.test(bad.detail),
      'verdict=' + bad.verdict + ' :: ' + bad.detail
    );
    const enJudged = g5cProbe(cnGood, enGood + apxB("carrier: model='GLM-5.3 (glm)'"));
    check(
      'T73 OB-29 the `_EN` side is judged with its own lowercase table header',
      enJudged.verdict === 'PASS',
      'verdict=' + enJudged.verdict + ' :: ' + enJudged.detail
    );
    const noApx = g5cProbe(cnGood, enGood);
    check(
      'T73 OB-29 a directive without an appendix B region is not judged',
      noApx.verdict === 'PASS' && /no directive with an appendix B region/.test(noApx.detail),
      'verdict=' + noApx.verdict + ' :: ' + noApx.detail
    );
    let premErr = null;
    try {
      g5cProbe("## 附录 B\n\n```\nmodel='DeepSeek V4 Pro (deepseek)'\n```\n", '');
    } catch (e) {
      premErr = e;
    }
    check(
      'T73 OB-29 fail-closed: an appendix B whose 2.2 qualified-name column cannot be read raises UsageError',
      !!premErr && premErr instanceof UsageError && /no 2.2 section|qualified-name column was not found/.test(premErr.message),
      'err=' + (premErr ? premErr.message : 'NO ERROR')
    );
    const mut = loadMutatedModule(G5C_SOURCE, G5C_MEMBERSHIP, '          continue;\n', 'ob29-membership');
    check(
      'T73 OB-29 mutation applied: the 2.2 membership line matched g5c.js (a stale patch would weaken the suite silently)',
      mut.applied === true,
      'applied=' + mut.applied
    );
    const blind = g5cProbe(
      cnGood + apxB("载体：runSubagent(agentName='a', model='GPT-9-Turbo (copilot)')"),
      enGood,
      mut.exports
    );
    check(
      'T73 OB-29 load-bearing proof: with the membership test patched out the SAME out-of-set call string passes',
      blind.verdict === 'PASS',
      'verdict=' + blind.verdict + ' :: ' + blind.detail
    );
    check(
      'T73 restore: g5c.js is byte-identical after the mutation window and the cached module still fails the call string',
      mut.identical === true &&
        g5cProbe(cnGood + apxB("载体：runSubagent(agentName='a', model='GPT-9-Turbo (copilot)')"), enGood).verdict === 'FAIL',
      'identical=' + mut.identical
    );
  }

  // ---- T74: OB-90 (v1.34) - G3(a) pairs from EITHER side, so a one-sided edit is judged.
  {
    const CNP = 'docs/t027/probe-pair-cn.md';
    const ENP = 'docs/t027/probe-pair-cn_EN.md';
    const texts = { [CNP]: ['# c', ''], [ENP]: ['# e', ''] };
    const enOnly = g3aEdgeProbe({
      key: CNP,
      changed: [ENP],
      texts,
      numstat: { [CNP]: [0, 0], [ENP]: [3, 0] },
      existing: [],
    });
    check(
      'T74 OB-90 an `_EN.md`-only change is now judged instead of silently ignored, and fails the symmetry test',
      enOnly.a1 === 'FAIL' && enOnly.a === 'FAIL' && enOnly.a2 === 'ABSENT' && /_EN \+3\/-0 MISMATCH/.test(enOnly.detail),
      'a1=' + enOnly.a1 + ' a=' + enOnly.a + ' :: ' + enOnly.detail
    );
    const cnOnly = g3aEdgeProbe({
      key: CNP,
      changed: [CNP],
      texts,
      numstat: { [CNP]: [3, 0], [ENP]: [0, 0] },
      existing: [ENP],
    });
    check(
      'T74 OB-90 a CN-only change whose `_EN` mirror exists is judged too (the mirror need not be in the change set)',
      cnOnly.a1 === 'FAIL' && cnOnly.a === 'FAIL' && cnOnly.a2 === 'ABSENT' && /vs _EN \+0\/-0 MISMATCH/.test(cnOnly.detail),
      'a1=' + cnOnly.a1 + ' :: ' + cnOnly.detail
    );
    const DIRC = 'docs/DELIVERY_DIRECTIVE.md';
    const DIREN = 'docs/DELIVERY_DIRECTIVE_EN.md';
    const dirDrift = g3aEdgeProbe({
      key: DIRC,
      changed: [DIREN],
      texts: { [DIRC]: ['# c', ''], [DIREN]: ['# e', '', '# e2', ''] },
      numstat: { [DIRC]: [0, 0], [DIREN]: [3, 0] },
      existing: [DIRC],
    });
    check(
      'T74 OB-90 directive pair, EN-only edit with a shape drift: G3(a.1) and G3(a.2) both go red',
      dirDrift.a1 === 'FAIL' && dirDrift.a2 === 'FAIL' && /"lines":false/.test(dirDrift.a2detail),
      'a1=' + dirDrift.a1 + ' a2=' + dirDrift.a2 + ' :: ' + dirDrift.a2detail
    );
    const dirNeutral = g3aEdgeProbe({
      key: DIRC,
      changed: [DIREN],
      texts: { [DIRC]: ['# c', ''], [DIREN]: ['# e', ''] },
      numstat: { [DIRC]: [0, 0], [DIREN]: [2, 0] },
      existing: [DIRC],
    });
    check(
      'T74 OB-90 directive pair, EN-only edit with a shape-neutral body: only G3(a.1) goes red, G3(a.2) stays silent',
      dirNeutral.a1 === 'FAIL' && dirNeutral.a2 === 'ABSENT',
      'a1=' + dirNeutral.a1 + ' a2=' + dirNeutral.a2
    );
    const lowerEn = g3aEdgeProbe({
      key: CNP,
      changed: ['docs/t027/probe-pair-cn_en.md'],
      texts: { [CNP]: ['# c', ''] },
      numstat: { 'docs/t027/probe-pair-cn_en.md': [3, 0] },
      existing: [],
    });
    check(
      'T74 OB-90 a non-canonical \`_en.md\` spelling is judged as the EN side of the same pair, not as two untouched paths (5 r1 F4)',
      lowerEn.a1 === 'FAIL' && /_EN \+3\/-0/.test(lowerEn.detail),
      'a1=' + lowerEn.a1 + ' :: ' + lowerEn.detail
    );
    const single = g3aEdgeProbe({
      key: 'docs/README.md',
      changed: ['docs/README.md'],
      texts: { 'docs/README.md': ['# r', ''] },
      numstat: { 'docs/README.md': [3, 0] },
      existing: [],
    });
    check(
      'T74 OB-90 load-bearing guard: a single-language `.md` without an `_EN` mirror stays out of scope, so the mirror-less corpus docs cannot go red',
      single.a === 'ABSENT' && single.records.length === 0,
      'a=' + single.a + ' records=' + single.records.length
    );
    const both = g3aEdgeProbe({
      key: CNP,
      changed: [CNP, ENP],
      texts,
      numstat: { [CNP]: [3, 0], [ENP]: [3, 0] },
      existing: [ENP],
    });
    check(
      'T74 OB-90 no behaviour drift: a two-sided equal edit still yields one green aggregate and no per-pair FAIL',
      both.a === 'PASS' && both.a1 === 'ABSENT' && both.records.length === 1,
      'a=' + both.a + ' records=' + both.records.length
    );
    const deletedBoth = g3aEdgeProbe({
      key: CNP,
      changed: [CNP, ENP],
      texts: {},
      numstat: { [CNP]: [0, 3], [ENP]: [0, 3] },
      existing: [],
    });
    check(
      'T74 OB-90 equal deletion on both sides still passes (an unreadable pair no longer skips the numstat verdict)',
      deletedBoth.a === 'PASS' && deletedBoth.a1 === 'ABSENT',
      'a=' + deletedBoth.a + ' :: ' + deletedBoth.detail
    );
    const deletedEn = g3aEdgeProbe({
      key: CNP,
      changed: [ENP],
      texts: { [CNP]: ['# c', ''] },
      numstat: { [CNP]: [0, 0], [ENP]: [0, 3] },
      existing: [],
    });
    check(
      'T74 OB-90 a deleted `_EN` side still yields a G3(a.1) FAIL (the old code skipped unreadable pairs entirely)',
      deletedEn.a1 === 'FAIL' && deletedEn.a === 'FAIL',
      'a1=' + deletedEn.a1 + ' :: ' + deletedEn.detail
    );
    const dirGone = g3aEdgeProbe({
      key: 'docs/DELIVERY_DIRECTIVE.md',
      changed: ['docs/DELIVERY_DIRECTIVE_EN.md'],
      texts: { 'docs/DELIVERY_DIRECTIVE_EN.md': ['# e', ''] },
      numstat: { 'docs/DELIVERY_DIRECTIVE.md': [0, 0], 'docs/DELIVERY_DIRECTIVE_EN.md': [3, 0] },
      existing: [],
    });
    check(
      'T74 OB-90 the directive pair with an unreadable side reports G3(a.2) FAIL (premise broken, fail closed)',
      dirGone.a2 === 'FAIL' && /side unreadable/.test(dirGone.a2detail),
      'a2=' + dirGone.a2 + ' :: ' + dirGone.a2detail
    );
    const mut = loadMutatedModule(G3A_SOURCE, G3A_PAIR_GUARD, G3A_OLD_PAIR_GUARD, 'ob90-enside');
    check(
      'T74 OB-90 mutation applied: the pairing-guard block matched g3a.js (a stale patch would weaken the suite silently)',
      mut.applied === true,
      'applied=' + mut.applied
    );
    const blind = g3aEdgeProbe({
      key: CNP,
      changed: [ENP],
      texts,
      numstat: { [CNP]: [0, 0], [ENP]: [3, 0] },
      existing: [],
      mod: mut.exports,
    });
    check(
      'T74 OB-90 load-bearing proof: with the either-side guard reverted the SAME `_EN`-only change produces NO record again',
      blind.a === 'ABSENT' && blind.records.length === 0,
      'a=' + blind.a + ' records=' + blind.records.length
    );
    check(
      'T74 restore: g3a.js is byte-identical after the mutation window and the cached module still judges the `_EN`-only change',
      mut.identical === true &&
        g3aEdgeProbe({
          key: CNP,
          changed: [ENP],
          texts,
          numstat: { [CNP]: [0, 0], [ENP]: [3, 0] },
          existing: [],
        }).a1 === 'FAIL',
      'identical=' + mut.identical
    );
    const mut2 = loadMutatedModule(G3A_SOURCE, G3A_MIRROR_GUARD, '        false\n', 'ob90-mirror-guard');
    check(
      'T74 OB-90 mutation applied (mirror-existence guard): the guard line matched g3a.js',
      mut2.applied === true,
      'applied=' + mut2.applied
    );
    const loud = g3aEdgeProbe({
      key: 'docs/README.md',
      changed: ['docs/README.md'],
      texts: { 'docs/README.md': ['# r', ''] },
      numstat: { 'docs/README.md': [3, 0] },
      existing: [],
      mod: mut2.exports,
    });
    check(
      'T74 OB-90 load-bearing proof (mirror-existence guard): without the predicate the SAME single-language document goes red',
      loud.a === 'FAIL',
      'a=' + loud.a + ' :: ' + loud.detail
    );
    check(
      'T74 restore (mirror-existence guard): g3a.js is byte-identical and the single-language document is silent again',
      mut2.identical === true &&
        g3aEdgeProbe({
          key: 'docs/README.md',
          changed: ['docs/README.md'],
          texts: { 'docs/README.md': ['# r', ''] },
          numstat: { 'docs/README.md': [3, 0] },
          existing: [],
        }).a === 'ABSENT',
      'identical=' + mut2.identical
    );
  }

  // ---- T75: OB-91 (v1.34) - the language tag token is consumed to its FULL extent.
  {
    const row = H124 + '| OB-1 | d | x | 观察中 |\n';
    const errOf = (p, t, mod) => {
      try {
        g66Probe(p, t, mod);
        return null;
      } catch (e) {
        return e;
      }
    };
    const unknown = (e) => !!e && e instanceof UsageError && /unknown language tag/.test(e.message);
    const underscore = errOf('docs/t027/probe-g6-6-underscore.md', '`lang:zh_cn`\n' + row);
    check(
      'T75 OB-91 the 7 r3 residual is closed: `lang:zh_cn` is consumed whole and rejected (it used to truncate to a legal `lang:zh`)',
      unknown(underscore) && /`lang:zh_cn`/.test(underscore.message),
      'err=' + (underscore ? underscore.message : 'NO ERROR')
    );
    const underscoreEn = errOf('docs/t027/probe-g6-6-underscore_EN.md', '`lang:en_us`\n' + row);
    check(
      'T75 OB-91 the same holds for `lang:en_us` on the `_EN` side',
      unknown(underscoreEn) && /`lang:en_us`/.test(underscoreEn.message),
      'err=' + (underscoreEn ? underscoreEn.message : 'NO ERROR')
    );
    const bare = errOf('docs/t027/probe-g6-6-bare.md', '`lang:`\n' + row);
    check(
      'T75 OB-91 a bare `lang:` is an unknown tag rather than an invisible token',
      unknown(bare) && /`lang:`/.test(bare.message),
      'err=' + (bare ? bare.message : 'NO ERROR')
    );
    const bareCoexist = errOf('docs/t027/probe-g6-6-bare-coexist.md', LANG_TAG_ZH + '`lang:`\n' + row);
    check(
      'T75 OB-91 coexistence is fail-closed for the new form as well (`lang:zh` plus a bare `lang:`)',
      unknown(bareCoexist),
      'err=' + (bareCoexist ? bareCoexist.message : 'NO ERROR')
    );
    const underscoreCoexist = errOf(
      'docs/t027/probe-g6-6-underscore-coexist.md',
      LANG_TAG_ZH + '`lang:zh_cn`\n' + row
    );
    check(
      'T75 OB-91 coexistence (`lang:zh` plus `lang:zh_cn`) is rejected too',
      unknown(underscoreCoexist),
      'err=' + (underscoreCoexist ? underscoreCoexist.message : 'NO ERROR')
    );
    const trailingDash = errOf('docs/t027/probe-g6-6-dash.md', '`lang:zh-`\n' + row);
    check(
      'T75 OB-91 a trailing continuation character (`lang:zh-`) is rejected',
      unknown(trailingDash),
      'err=' + (trailingDash ? trailingDash.message : 'NO ERROR')
    );
    const trailingDot = errOf('docs/t027/probe-g6-6-dot.md', '`lang:zh.`\n' + row);
    check(
      'T75 OB-91 a trailing dot (`lang:zh.`) belongs to the token and is rejected (the terminator set is the complement of the continuation set)',
      unknown(trailingDot),
      'err=' + (trailingDot ? trailingDot.message : 'NO ERROR')
    );
    const upper = errOf('docs/t027/probe-g6-6-upper.md', '`lang:ZH`\n' + row);
    check(
      'T75 OB-91 the comparison stays whole-token and case-sensitive (`lang:ZH`)',
      unknown(upper),
      'err=' + (upper ? upper.message : 'NO ERROR')
    );
    const digit = errOf('docs/t027/probe-g6-6-digit.md', '`lang:zh2`\n' + row);
    check(
      'T75 OB-91 a digit suffix (`lang:zh2`) is rejected',
      unknown(digit),
      'err=' + (digit ? digit.message : 'NO ERROR')
    );
    const comma = g66Probe('docs/t027/probe-g6-6-comma.md', '`lang:zh,`\n' + row);
    check(
      'T75 OB-91 a comma terminates the token, so `lang:zh,` stays legal',
      comma.verdict === 'PASS',
      'verdict=' + comma.verdict + ' :: ' + comma.detail
    );
    const prose = g66Probe('docs/t027/probe-g6-6-prose.md', '`lang:zh` zh\n' + row);
    check(
      'T75 OB-91 prose after the tag creates no phantom occurrence (a tag followed by a space and more words)',
      prose.verdict === 'PASS',
      'verdict=' + prose.verdict + ' :: ' + prose.detail
    );
    const leadingDot = g66Probe('docs/t027/probe-g6-6-leadingdot.md', '.lang:zh\n' + row);
    check(
      'T75 OB-91 a leading dot is not part of the token (`.lang:zh` still declares zh)',
      leadingDot.verdict === 'PASS',
      'verdict=' + leadingDot.verdict + ' :: ' + leadingDot.detail
    );
    const wordChar = errOf('docs/t027/probe-g6-6-wordchar.md', 'xlang:zh\n' + row);
    check(
      'T75 OB-91 an occurrence preceded by a word character is not an occurrence (`xlang:zh` declares nothing and fails as missing)',
      !!wordChar && wordChar instanceof UsageError && /language tag missing/.test(wordChar.message),
      'err=' + (wordChar ? wordChar.message : 'NO ERROR')
    );
    const mut = loadMutatedModule(G6_SOURCE, G6_LANG_TAG_CONT, 'const LANG_TAG_CONT_RE = /[A-Za-z.-]/;', 'ob91-continuation');
    check(
      'T75 OB-91 mutation applied: the continuation-charset line matched g6.js (a stale patch would weaken the suite silently)',
      mut.applied === true,
      'applied=' + mut.applied
    );
    const blindUnderscore = g66Probe('docs/t027/probe-g6-6-underscore.md', '`lang:zh_cn`\n' + row, mut.exports);
    check(
      'T75 OB-91 load-bearing proof: with the continuation charset narrowed back the SAME `lang:zh_cn` header passes again (the charset, not the closed set, is what catches it)',
      blindUnderscore.verdict === 'PASS',
      'verdict=' + blindUnderscore.verdict + ' :: ' + blindUnderscore.detail
    );
    check(
      'T75 restore: g6.js is byte-identical after the mutation window and the cached module still rejects `lang:zh_cn`',
      mut.identical === true && unknown(errOf('docs/t027/probe-g6-6-underscore.md', '`lang:zh_cn`\n' + row)),
      'identical=' + mut.identical
    );
  }

  // ---- T78: OB-90 (v1.34) - the G3(a) pairing preconditions and the six whole-file shapes,
  // driven from the `_EN` side. T74 proves the either-side guard EXISTS; this block is the
  // counter-example inventory that turns each half red if it regresses: the six shape flags
  // are isolated one by one (numstat held equal, so only G3(a.2) can speak), the two control
  // shapes stay green, and the single-side add / delete / rename cases state the expected
  // verdict instead of accepting "no record at all".
  {
    const CNP = 'docs/DELIVERY_DIRECTIVE.md';
    const ENP = 'docs/DELIVERY_DIRECTIVE_EN.md';
    /** One directive-pair run: `nums` defaults to an equal numstat, so only the shape speaks. */
    const pair = (cn, en, nums, changed) =>
      g3aEdgeProbe({
        key: CNP,
        changed: changed || [ENP],
        texts: { [CNP]: cn, [ENP]: en },
        numstat: nums || { [CNP]: [1, 1], [ENP]: [1, 1] },
        existing: [CNP],
      });

    const bold = pair(['# c', '', '**b**', ''], ['# e', '', '**b** **x**', ''], { [CNP]: [0, 0], [ENP]: [1, 1] });
    check(
      'T78 OB-90 an `_EN`-only bold drift is judged from the EN side: numstat and the bold shape both go red',
      bold.a1 === 'FAIL' &&
        bold.a2 === 'FAIL' &&
        /"bold":false/.test(bold.a2detail) &&
        /_EN \+1\/-1 MISMATCH/.test(bold.detail),
      'a1=' + bold.a1 + ' a2=' + bold.a2 + ' :: ' + bold.a2detail
    );

    const ticks = pair(['# c', '', 'x', ''], ['# e', '', '`x`', '']);
    check(
      'T78 OB-90 the backtick shape is judged on its own (equal numstat, so only G3(a.2) can speak)',
      ticks.a1 === 'ABSENT' && ticks.a2 === 'FAIL' && /"backticks":false/.test(ticks.a2detail),
      'a1=' + ticks.a1 + ' a2=' + ticks.a2 + ' :: ' + ticks.a2detail
    );

    const head = pair(['# c', '', 'x', ''], ['# e', '## shift', '', 'x', '']);
    check(
      'T78 OB-90 a heading downshift on the `_EN` side (one inserted line) fails G3(a.2) with `head` false',
      head.a1 === 'ABSENT' &&
        head.a2 === 'FAIL' &&
        /"head":false/.test(head.a2detail) &&
        /"lines":false/.test(head.a2detail),
      'a1=' + head.a1 + ' a2=' + head.a2 + ' :: ' + head.a2detail
    );

    const bars = pair(['# c', '| a |', ''], ['# e', '| a | b |', '']);
    check(
      'T78 OB-90 the pipe shape is judged on its own (a table row widened on the `_EN` side)',
      bars.a1 === 'ABSENT' && bars.a2 === 'FAIL' && /"bars":false/.test(bars.a2detail),
      'a1=' + bars.a1 + ' a2=' + bars.a2 + ' :: ' + bars.a2detail
    );

    const blank = pair(['# c', '', 'x', ''], ['# e', 'z', 'y', '']);
    check(
      'T78 OB-90 the blank-line shape is judged on its own (same line count, one blank line filled in)',
      blank.a1 === 'ABSENT' && blank.a2 === 'FAIL' && /"blank":false/.test(blank.a2detail),
      'a1=' + blank.a1 + ' a2=' + blank.a2 + ' :: ' + blank.a2detail
    );

    const lines = pair(['# c', '', 'x', ''], ['# e', '', 'x', '', 'tail']);
    check(
      'T78 OB-90 the line-count shape is judged on its own (a trailing body line, heading positions intact)',
      lines.a1 === 'ABSENT' &&
        lines.a2 === 'FAIL' &&
        /"lines":false/.test(lines.a2detail) &&
        /"head":true/.test(lines.a2detail),
      'a1=' + lines.a1 + ' a2=' + lines.a2 + ' :: ' + lines.a2detail
    );

    const both = g3aEdgeProbe({
      key: CNP,
      changed: [CNP, ENP],
      texts: { [CNP]: ['# c', ''], [ENP]: ['# e', ''] },
      numstat: { [CNP]: [2, 0], [ENP]: [2, 0] },
      existing: [ENP],
    });
    check(
      'T78 OB-90 control: an equal two-sided edit stays green (one aggregate PASS, no per-pair FAIL)',
      both.a === 'PASS' && both.a1 === 'ABSENT' && both.a2 === 'ABSENT' && both.records.length === 1,
      'a=' + both.a + ' a1=' + both.a1 + ' a2=' + both.a2 + ' records=' + both.records.length
    );

    const bothShape = g3aEdgeProbe({
      key: CNP,
      changed: [CNP, ENP],
      texts: { [CNP]: ['# c', '**x**', ''], [ENP]: ['# e', '**x**', ''] },
      numstat: { [CNP]: [2, 0], [ENP]: [2, 0] },
      existing: [ENP],
    });
    check(
      'T78 OB-90 control: an identical shape change on BOTH sides stays green (the six shapes compare sides, not an absolute form)',
      bothShape.a === 'PASS' && bothShape.a1 === 'ABSENT' && bothShape.a2 === 'ABSENT',
      'a=' + bothShape.a + ' a1=' + bothShape.a1 + ' a2=' + bothShape.a2
    );

    const pairingOnly = pair(['# c', ''], ['# e', ''], { [CNP]: [0, 0], [ENP]: [2, 2] });
    check(
      'T78 OB-90 pairing without shape drift: an `_EN`-only modification fails G3(a.1) and leaves G3(a.2) silent',
      pairingOnly.a1 === 'FAIL' &&
        pairingOnly.a2 === 'ABSENT' &&
        /_EN \+2\/-2 MISMATCH/.test(pairingOnly.detail),
      'a1=' + pairingOnly.a1 + ' a2=' + pairingOnly.a2 + ' :: ' + pairingOnly.detail
    );

    const added = pair(['# c', ''], ['# e', ''], { [CNP]: [0, 0], [ENP]: [2, 0] });
    check(
      'T78 OB-90 an `_EN` side that is NEWLY ADDED (+2/-0) is judged against the untouched CN baseline and fails G3(a.1)',
      added.a1 === 'FAIL' && added.a2 === 'ABSENT' && /_EN \+2\/-0 MISMATCH/.test(added.detail),
      'a1=' + added.a1 + ' a2=' + added.a2 + ' :: ' + added.detail
    );

    const removed = g3aEdgeProbe({
      key: 'docs/t027/probe-pair-cn.md',
      changed: ['docs/t027/probe-pair-cn_EN.md'],
      texts: { 'docs/t027/probe-pair-cn.md': ['# c', ''] },
      numstat: { 'docs/t027/probe-pair-cn.md': [0, 0], 'docs/t027/probe-pair-cn_EN.md': [0, 4] },
      existing: [],
    });
    check(
      'T78 OB-90 a DELETED `_EN` side (+0/-4) still yields G3(a.1) FAIL, so a removal cannot pass as "nothing to compare"',
      removed.a1 === 'FAIL' && removed.a === 'FAIL' && /_EN \+0\/-4 MISMATCH/.test(removed.detail),
      'a1=' + removed.a1 + ' :: ' + removed.detail
    );

    const ROLD = 'docs/t027/probe-rename-cn.md';
    const ROLD_EN = 'docs/t027/probe-rename-cn_EN.md';
    const RNEW = 'docs/t027/probe-renamed-cn.md';
    const RNEW_EN = 'docs/t027/probe-renamed-cn_EN.md';
    const rename = g3aEdgeProbe({
      key: ROLD,
      changed: [ROLD_EN, RNEW_EN],
      texts: { [ROLD]: ['# c', ''] },
      numstat: { [ROLD]: [0, 0], [ROLD_EN]: [0, 4], [RNEW]: [0, 0], [RNEW_EN]: [2, 0] },
      existing: [ROLD],
    });
    const renameFails = failIds(rename.records);
    check(
      'T78 OB-90 an `_EN` RENAME is judged as two pairs (old mirror deleted, new mirror added), each with its own G3(a.1)',
      renameFails.indexOf('G3(a.1) ' + ROLD) >= 0 &&
        renameFails.indexOf('G3(a.1) ' + RNEW) >= 0 &&
        rename.records.filter((r) => r.id === 'G3(a)').length === 1 &&
        rename.records.length === 3,
      'fails=' + JSON.stringify(renameFails) + ' records=' + rename.records.length
    );

    const lower = g3aEdgeProbe({
      key: 'docs/t027/probe-pair-cn.md',
      changed: ['docs/t027/probe-pair-cn_en.md'],
      texts: { 'docs/t027/probe-pair-cn.md': ['# c', ''], 'docs/t027/probe-pair-cn_en.md': ['# e', ''] },
      numstat: { 'docs/t027/probe-pair-cn.md': [2, 0], 'docs/t027/probe-pair-cn_en.md': [2, 0] },
      existing: [],
    });
    check(
      'T78 OB-90 a non-canonical `_en.md` spelling is paired under the CANONICAL CN id, so the half a reader looks for is the one reported',
      lower.a === 'PASS' &&
        lower.a1 === 'ABSENT' &&
        lower.a2 === 'ABSENT' &&
        lower.records.length === 1 &&
        /^docs\/t027\/probe-pair-cn\.md \+2\/-0 vs _EN \+2\/-0 OK/.test(lower.detail),
      'a=' + lower.a + ' :: ' + lower.detail
    );

    const orphan = g3aEdgeProbe({
      key: 'docs/t027/orphan.md',
      changed: ['docs/t027/orphan_EN.md'],
      texts: { 'docs/t027/orphan_EN.md': ['# e', ''] },
      numstat: { 'docs/t027/orphan_EN.md': [2, 0] },
      existing: [],
    });
    check(
      'T78 OB-90 an orphan `_EN.md` (no CN side at all) is still judged and fails G3(a.1) against a +0/-0 baseline',
      orphan.a1 === 'FAIL' && /_EN \+2\/-0 MISMATCH/.test(orphan.detail),
      'a1=' + orphan.a1 + ' :: ' + orphan.detail
    );

    const single = g3aEdgeProbe({
      key: 'docs/t027/probe-single-lang.md',
      changed: ['docs/t027/probe-single-lang.md'],
      texts: { 'docs/t027/probe-single-lang.md': ['# s', ''] },
      numstat: { 'docs/t027/probe-single-lang.md': [3, 0] },
      existing: [],
    });
    check(
      'T78 OB-90 a single-language document without an `_EN` mirror produces NO record (no false red on the mirror-less corpus)',
      single.a === 'ABSENT' && single.records.length === 0,
      'a=' + single.a + ' records=' + single.records.length
    );

    const boldAgain = pair(['# c', '', '**b**', ''], ['# e', '', '**b** **x**', ''], { [CNP]: [0, 0], [ENP]: [1, 1] });
    check(
      'T78 OB-90 aggregate uniqueness: the same `_EN`-only drift emits exactly ONE G3(a) record (a duplicate aggregate would double-count)',
      boldAgain.records.filter((r) => r.id === 'G3(a)').length === 1 && boldAgain.a === 'FAIL',
      'G3(a) records=' + boldAgain.records.filter((r) => r.id === 'G3(a)').length + ' a=' + boldAgain.a
    );
  }

  // ---- T79: OB-91 (v1.34) - the language tag token is consumed to its FULL extent and then
  // compared WHOLE against the closed set. Table-driven (50 assertions): illegal forms, legal
  // + illegal coexistence in both orders, the [A-Za-z0-9._-] continuation charset, the
  // terminator set (any character outside that class ends the token), the header-window
  // boundary, and the remaining fail-closed premises. Every illegal row asserts the exact tag
  // back out of the error message, so a truncated token cannot pass as a legal prefix.
  {
    const CN = 'docs/t027/probe-g6-6-t79.md';
    const EN = 'docs/t027/probe-g6-6-t79_EN.md';
    const H = '### 12.4 观察项台账\n\n';
    const cnRow = '| OB-1 | d | x | 观察中 |\n';
    const enRow = '| OB-1 | d | x | Observing |\n';
    const rowFor = (file) => (file === EN ? enRow : cnRow);
    const fileFor = (tag) => (/^lang:en/.test(tag) ? EN : CN);
    const run66 = (file, head) => {
      try {
        return { res: g66Probe(file, head + H + rowFor(file)), err: null };
      } catch (e) {
        return { res: null, err: e };
      }
    };
    const unknownTag = (o, tag) =>
      !!o.err &&
      o.err instanceof UsageError &&
      /unknown language tag/.test(o.err.message) &&
      o.err.message.indexOf('`' + tag + '`') >= 0;
    const why = (o) => (o.err ? 'err=' + o.err.message : 'verdict=' + (o.res ? o.res.verdict : 'NONE'));
    const fillerLines = (n) => {
      const a = [];
      for (let i = 0; i < n; i++) a.push('filler ' + i);
      return a;
    };

    // A. The nine illegal forms named by OB-91, each asserted alone.
    const ILLEGAL = ['zh_cn', 'zh-cn', 'en_us', 'en-us', '', 'ZH', 'zh-', 'zh.', 'zh2', 'zh:'];
    for (const suffix of ILLEGAL) {
      const tag = 'lang:' + suffix;
      const o = run66(fileFor(tag), '`' + tag + '`\n');
      check(
        'T79 OB-91 illegal form `' + tag + '` is consumed whole and rejected as an unknown tag',
        unknownTag(o, tag),
        why(o)
      );
    }

    // B. A legal tag next to an illegal one is fail-closed, in BOTH orders.
    const COEXIST = [
      [CN, 'lang:zh', 'lang:zh-cn'],
      [CN, 'lang:zh-cn', 'lang:zh'],
      [EN, 'lang:en', 'lang:en-us'],
      [EN, 'lang:en-us', 'lang:en'],
    ];
    for (const [file, first, second] of COEXIST) {
      const bad = /-(cn|us)$/.test(first) ? first : second;
      const o = run66(file, '`' + first + '` `' + second + '`\n');
      check(
        'T79 OB-91 legal + illegal coexistence is fail-closed (' + first + ' + ' + second + ')',
        unknownTag(o, bad),
        why(o)
      );
    }

    // C. Continuation-charset sweep: every character class in [A-Za-z0-9._:-] extends the
    // token on both legal stems, so each suffix is an unknown tag rather than a legal prefix.
    const CONT = [
      'en_',
      'en.',
      'en-',
      'en2',
      'enA',
      'ena',
      'zhA',
      'zha',
      'zh9',
      'zh__',
      'zh-_',
      'zh.1',
      'zhCN',
      'en-001',
    ];
    for (const suffix of CONT) {
      const tag = 'lang:' + suffix;
      const o = run66(fileFor(tag), '`' + tag + '`\n');
      check(
        'T79 OB-91 continuation char extends the token (`' + tag + '` is one unknown token, not a legal prefix)',
        unknownTag(o, tag),
        why(o)
      );
    }

    // D. Terminators and normal declaration positions must NOT go red: every character
    // outside [A-Za-z0-9._:-] ends the token, so the remaining prefix is the legal tag.
    const LEGAL = [
      ['zh-alone', CN, '`lang:zh`\n'],
      ['zh-comma', CN, '`lang:zh,`\n'],
      ['zh-space', CN, '`lang:zh` zh\n'],
      ['zh-tab', CN, '`lang:zh`\tzh\n'],
      ['zh-cjk-comma', CN, '`lang:zh`，zh\n'],
      ['zh-cjk-paren', CN, '`lang:zh`）\n'],
      ['zh-declaration-line', CN, '> Language declaration: `lang:zh`. ProofRail\n'],
      ['zh-bracket', CN, '`lang:zh`]\n'],
      ['zh-paren', CN, '`lang:zh`)\n'],
      ['zh-quote', CN, '`lang:zh`"\n'],
      ['zh-pipe', CN, '`lang:zh`| \n'],
      ['zh-twice', CN, '`lang:zh` / `lang:zh`\n'],
      ['en-alone', EN, '`lang:en`\n'],
      ['en-comma', EN, '`lang:en,`\n'],
      ['en-declaration-line', EN, '> Language declaration: `lang:en`. ProofRail\n'],
      ['zh-line-15-of-window', CN, fillerLines(14).join('\n') + '\n`lang:zh`\n'],
    ];
    for (const [slug, file, head] of LEGAL) {
      const o = run66(file, head);
      check(
        'T79 OB-91 legal shape "' + slug + '" is not turned red by the token rule',
        !o.err && !!o.res && o.res.verdict === 'PASS' && o.res.findings === 0,
        why(o)
      );
    }

    // E. The other fail-closed premises, including the header-window boundary (line 16 falls
    // outside LANG_HEADER_WINDOW = 15) and the `\b` occurrence rule.
    const FAIL_CLOSED = [
      ['tag on line 16 is outside the header window', CN, fillerLines(15).join('\n') + '\n`lang:zh`\n', /language tag missing/],
      ['two legal tags conflict', CN, '`lang:zh` `lang:en`\n', /conflicting language tags/],
      ['declared tag disagrees with the file name', CN, '`lang:en`\n', /disagrees with the file name/],
      ['no tag at all', CN, '# no tag here\n', /language tag missing/],
      ['a word character before `lang:` means no occurrence', CN, 'xlang:zh\n', /language tag missing/],
      ['a bare tag next to a legal one is still unknown', CN, '`lang:zh` `lang:`\n', /unknown language tag `lang:`/],
    ];
    for (const [slug, file, head, re] of FAIL_CLOSED) {
      const o = run66(file, head);
      check(
        'T79 OB-91 fail-closed premise: ' + slug,
        !!o.err && o.err instanceof UsageError && re.test(o.err.message),
        why(o)
      );
    }
  }

  // ---- T79 canary (recheck M-3 / M-4): the table above is driven by the same constants the
  // rule uses, so a change to `LANG_TAG_CONT_RE` / `LANG_HEADER_WINDOW` / `LANG_TAG_EXACT`
  // would move the table along with the rule and keep the suite green. This block pins those
  // constants against an independent mirror and adds one end-to-end canary per EXTERNAL
  // terminator character, so widening the continuation class turns into a red check instead
  // of an invisible semantic drift.
  {
    const gi = G6.internals;
    // The independent side of the lock: a literal copy of the intended class, deliberately
    // NOT read back from g6.js (reading the source text would drift with the implementation).
    const MIRROR_CONT = /[A-Za-z0-9._:-]/;
    const mismatches = [];
    for (let code = 0; code < 128; code++) {
      const ch = String.fromCharCode(code);
      if (gi.LANG_TAG_CONT_RE.test(ch) !== MIRROR_CONT.test(ch)) {
        mismatches.push('U+' + code.toString(16).toUpperCase().padStart(4, '0'));
      }
    }
    const NON_ASCII = ['\u00A0', '\u3001', '\u3002', '\uFF08', '\uFF0C', '\uFF1B', '\u4E2D', '\u{1F600}'];
    const leaked = NON_ASCII.filter((ch) => gi.LANG_TAG_CONT_RE.test(ch));
    const tags = Object.keys(gi.LANG_TAG_EXACT).sort();
    const legalZh = (() => {
      try {
        return gi.declaredLang(['`lang:zh`'], 'docs/t027/probe-g6-6-t79-canary.md');
      } catch (e) {
        return 'ERR:' + e.message;
      }
    })();
    const illegalUnderscore = (() => {
      try {
        gi.declaredLang(['`lang:zh_cn`'], 'docs/t027/probe-g6-6-t79-canary.md');
        return 'NO ERROR';
      } catch (e) {
        return e;
      }
    })();
    check(
      'T79 canary: constants are locked — LANG_HEADER_WINDOW = 15, LANG_TAG_EXACT is exactly {lang:zh, lang:en}, and LANG_TAG_CONT_RE is exactly [A-Za-z0-9._:-] (behavior pair: `lang:zh` legal, `lang:zh_cn` illegal)',
      gi.LANG_HEADER_WINDOW === 15 &&
        JSON.stringify(tags) === JSON.stringify(['lang:en', 'lang:zh']) &&
        gi.LANG_TAG_EXACT['lang:zh'] === 'zh' &&
        gi.LANG_TAG_EXACT['lang:en'] === 'en' &&
        mismatches.length === 0 &&
        leaked.length === 0 &&
        legalZh === 'cn' &&
        illegalUnderscore instanceof UsageError &&
        /unknown language tag/.test(illegalUnderscore.message) &&
        illegalUnderscore.message.indexOf('`lang:zh_cn`') >= 0,
      JSON.stringify({
        window: gi.LANG_HEADER_WINDOW,
        tags: tags,
        mismatches: mismatches,
        leaked: leaked,
        legalZh: legalZh,
        illegal: illegalUnderscore instanceof UsageError ? illegalUnderscore.message : String(illegalUnderscore),
      })
    );

    // M-5 (recheck): the mirror above compares BEHAVIOUR, so a widening applied to both the
    // rule and the mirror stays green. The source TEXT of the class is therefore frozen as a
    // literal string: any edit to the RegExp source changes this value and turns red.
    check(
      'T79 canary: LANG_TAG_CONT_RE source text is frozen to the literal class [A-Za-z0-9._:-]',
      gi.LANG_TAG_CONT_RE.source === '[A-Za-z0-9._:-]',
      'source=' + JSON.stringify(gi.LANG_TAG_CONT_RE.source) + ' flags=' + JSON.stringify(gi.LANG_TAG_CONT_RE.flags)
    );

    // M-4: one end-to-end canary per external terminator. None of these characters is in the
    // continuation set, so the token ends at the legal prefix `lang:zh` and the tail is free
    // text - the document PASSes. If the class is widened to include any of them the token
    // becomes `lang:zh<sep>en`, an unknown tag, and the canary goes red.
    const CN = 'docs/t027/probe-g6-6-t79-canary.md';
    const H = '### 12.4 观察项台账\n\n';
    const run66 = (head) => {
      try {
        return { res: g66Probe(CN, head + H + '| OB-1 | d | x | 观察中 |\n'), err: null };
      } catch (e) {
        return { res: null, err: e };
      }
    };
    const why = (o) =>
      o.err ? 'err=' + o.err.message : 'verdict=' + (o.res ? o.res.verdict : 'NONE') + ' findings=' + (o.res ? o.res.findings : '?');
    const EXTERNAL = [
      ['/', 'U+002F', 'slash'],
      ['?', 'U+003F', 'question mark'],
      ['=', 'U+003D', 'equals sign'],
      [' ', 'U+0020', 'space'],
      ['\uFF1B', 'U+FF1B', 'fullwidth semicolon'],
      ['\uFF0C', 'U+FF0C', 'fullwidth comma'],
      ['\u3001', 'U+3001', 'ideographic comma'],
    ];
    for (const [ch, cp, slug] of EXTERNAL) {
      const tag = 'lang:zh' + ch + 'en';
      const o = run66('`' + tag + '`\n');
      check(
        'T79 canary: ' +
          slug +
          ' (' +
          cp +
          ') is an external terminator, not a continuation char — `' +
          tag +
          '` splits into the legal tag `lang:zh` plus free text and stays green',
        !o.err && !!o.res && o.res.verdict === 'PASS' && o.res.findings === 0,
        why(o)
      );
    }
  }

  // ---- T79 black-box tokenization (recheck M-5): the locks above read the live constants,
  // so a rule and its lock widened together would stay green. This block observes
  // tokenization ONLY through the public G6-6 path on synthetic documents, with literal
  // expectations and no `gi.*` reference at all.
  {
    const FILE = 'docs/t027/probe-g6-6-t79-tokenization.md';
    const LEDGER = '### 12.4 观察项台账\n\n| OB-1 | d | x | 观察中 |\n';
    const observe = (head) => {
      try {
        const res = g66Probe(FILE, head + LEDGER);
        return { verdict: res.verdict, findings: res.findings };
      } catch (e) {
        return { err: e };
      }
    };
    const zh = observe('`lang:zh`\n');
    const zhCn = observe('`lang:zh_cn`\n');
    const zhSlashEn = observe('`lang:zh/en`\n');
    const shown = (o) => (o.err ? 'err=' + o.err.message : o.verdict + '/' + o.findings);
    check(
      'T79 canary: black-box tokenization — `lang:zh` PASSes, `lang:zh_cn` is an unknown tag, `lang:zh/en` PASSes (/ terminates the token)',
      !zh.err &&
        zh.verdict === 'PASS' &&
        zh.findings === 0 &&
        !zhSlashEn.err &&
        zhSlashEn.verdict === 'PASS' &&
        zhSlashEn.findings === 0 &&
        zhCn.err instanceof UsageError &&
        /unknown language tag/.test(zhCn.err.message) &&
        zhCn.err.message.indexOf('`lang:zh_cn`') >= 0,
      JSON.stringify({ zh: shown(zh), 'zh_cn': shown(zhCn), 'zh/en': shown(zhSlashEn) })
    );
  }

  // ---- T76: v1.36 - base G1 (status markers) is a real criterion, not a SKIP.
  {
    const LEDGER = (o) => {
      const st = o.status || [['A0 alpha', '✅ 完成'], ['C1 gamma', '⬜ 未开始']];
      const heads = o.heads || ['## A0 — alpha · ✅', '## C1 — gamma · ⬜', '### P5 — `X` · ⏸ 待评估（产品侧）'];
      const comp = o.comp || [['2026-09-14', 'A0', 'done', '`docs/validation/a0.md`']];
      return [
        '状态符号：⬜ 未开始 / 🔄 进行中 / ✅ 完成 / ⛔ 阻断',
        '',
        '## 状态表',
        '',
        '| 切片 | 状态 | 直接依赖 | 规模 | 完成日期 | 证据 |',
        '|---|---|---|---|---|---|',
        ...st.map((r) => '| ' + r[0] + ' | ' + r[1] + ' | — | M | | |'),
        '',
        ...heads,
        '',
        '## 完成记录（追加）',
        '',
        '| 日期 | 切片 | 完成摘要 | 证据 |',
        '|---|---|---|---|',
        ...comp.map((r) => '| ' + r.join(' | ') + ' |'),
      ].join('\n');
    };
    const good = g1Probe(LEDGER({}));
    check(
      'T76 G1 a consistent ledger (heading / status table / completion log) passes all four sub-checks',
      good.c === 'PASS' && good.d === 'PASS' && good.e === 'PASS' && good.f === 'PASS',
      good.detail
    );
    const unknownSym = g1Probe(LEDGER({ status: [['A0 alpha', '🚧 进行中'], ['C1 gamma', '⬜ 未开始']] }));
    check(
      'T76 G1 an unknown state symbol outside the ledger closed set fails G1(c)',
      unknownSym.c === 'FAIL',
      unknownSym.detail
    );
    const pendingOnStatus = g1Probe(LEDGER({ status: [['A0 alpha', '⏸ 待评估'], ['C1 gamma', '⬜ 未开始']] }));
    check(
      'T76 G1 the pending-evaluation marker is only legal on headings, never in the status table',
      pendingOnStatus.c === 'FAIL',
      pendingOnStatus.detail
    );
    const drift = g1Probe(LEDGER({ heads: ['## A0 — alpha · ⬜', '## C1 — gamma · ⬜'] }));
    check(
      'T76 G1 a heading that disagrees with its status-table row fails G1(d)',
      drift.d === 'FAIL' && drift.c === 'PASS',
      drift.detail
    );
    const compNotDone = g1Probe(LEDGER({ comp: [['2026-09-14', 'C1', 'done', '`docs/validation/c1.md`']] }));
    check(
      'T76 G1 a completion-log row whose status row is still ⬜ fails G1(e)',
      compNotDone.e === 'FAIL',
      compNotDone.detail
    );
    const inProg = g1Probe(LEDGER({ comp: [['2026-09-14', 'A0', '进行中：待 ⑧b 定稿后更新', '`docs/validation/a0.md`']] }));
    check(
      'T76 G1 in-progress wording inside a completion row fails G1(f) (the GATES-EDGE-COVERAGE defect, mechanised)',
      inProg.f === 'FAIL' && inProg.e === 'PASS',
      inProg.detail
    );
    const enInProg = g1Probe(LEDGER({ comp: [['2026-09-14', 'A0', 'In progress: awaiting finalisation', '`docs/validation/a0.md`']] }));
    check(
      'T76 G1 the same holds for the English wording (In progress / awaiting finalisation)',
      enInProg.f === 'FAIL',
      enInProg.detail
    );
    const aliasHeads = ['## A0 — alpha · ✅', '## P11 — `GATES-G1G5` · 🔄'];
    const aliasRows = [['A0 alpha', '✅ 完成'], ['P11 slice', '🔄 进行中']];
    const aliasComp = [
      ['2026-09-14', 'A0', 'done', '`docs/validation/a0.md`'],
      ['2026-10-18', 'GATES-G1G5', 'closed', '`docs/validation/p11.md`'],
    ];
    const aliasBad = g1Probe(LEDGER({ heads: aliasHeads, status: aliasRows, comp: aliasComp }));
    check(
      'T76 G1 a completion key binds to a heading through its backticked alias (the P-series governance case)',
      aliasBad.e === 'FAIL',
      aliasBad.detail
    );
    const aliasOk = g1Probe(
      LEDGER({
        heads: ['## A0 — alpha · ✅', '## P11 — `GATES-G1G5` · ✅'],
        status: [['A0 alpha', '✅ 完成'], ['P11 slice', '✅ 完成']],
        comp: aliasComp,
      })
    );
    check('T76 G1 the same row passes once the aliased heading is ✅ (the binding is real, not a lucky string match)', aliasOk.e === 'PASS', aliasOk.detail);
    const G1_ALIAS_LOOKUP = '  const byAlias = headings.filter((h) => h.aliases.indexOf(key) >= 0);';
    const mutG1Alias = loadMutatedModule(path.join(__dirname, 'lib', 'criteria', 'g1.js'), G1_ALIAS_LOOKUP, '  const byAlias = [];', 'v136-g1-alias');
    check(
      'T76 G1 mutation applied on the alias lookup (defect 3: completion key never bound to a P-series heading)',
      mutG1Alias.applied === true,
      'applied=' + mutG1Alias.applied
    );
    const blindAlias = g1Probe(LEDGER({ heads: aliasHeads, status: aliasRows, comp: aliasComp }), mutG1Alias.exports);
    check(
      'T76 G1 load-bearing proof: with the alias fallback removed the SAME mismatched row passes, i.e. G1(e) was vacuous for every governance slice',
      blindAlias.e === 'PASS',
      blindAlias.detail
    );
    check(
      'T76 G1 restore after the alias mutation window',
      mutG1Alias.identical === true && g1Probe(LEDGER({ heads: aliasHeads, status: aliasRows, comp: aliasComp })).e === 'FAIL',
      'identical=' + mutG1Alias.identical
    );
    const unknownSymHead = g1Probe(
      LEDGER({
        heads: ['## A0 — alpha · ✅', '## C1 — gamma · 🚧 进行中'],
        status: [['A0 alpha', '✅ 完成'], ['C1 gamma', '⬜ 未开始']],
        comp: [],
      })
    );
    check(
      'T76 G1 an UNKNOWN state symbol on a heading reaches G1(c) instead of slipping past every guard (r2 F-2)',
      unknownSymHead.c === 'FAIL',
      unknownSymHead.detail
    );
    const histText = LEDGER({ comp: [['2026-09-14', 'A0', '进行中：待 ⑧b 定稿后更新', '`docs/validation/a0.md`']] });
    const histAll = g1Probe(histText);
    const histNone = g1Probe(histText, undefined, []);
    check(
      'T76 G1 G1(f) judges ADDED completion rows only: the same historical row fails when it is in the added set and passes when it is not (r2 F-3)',
      histAll.f === 'FAIL' && histNone.f === 'PASS',
      'all=' + histAll.f + ' none=' + histNone.f
    );
    const infoE = g1Probe(LEDGER({ comp: [['2026-09-14', 'ZZ', 'done', '`docs/validation/z.md`']] }));
    check(
      'T76 G1 an unbound completion key also emits an explicit INFO record, so the directive promise "no binding is INFO" is literal (r2 F-4)',
      /G1\(e-info\)=INFO/.test(infoE.detail),
      infoE.detail
    );
    let declErr = null;
    try {
      g1Probe(LEDGER({}).replace('状态符号：⬜ 未开始 / 🔄 进行中 / ✅ 完成 / ⛔ 阻断\n', ''));
    } catch (e) {
      declErr = e;
    }
    check(
      'T76 G1 a ledger without its state-symbol declaration line raises UsageError (exit 2, never a silent guess)',
      declErr instanceof UsageError && /declaration line/.test(declErr.message),
      'err=' + (declErr ? declErr.message : 'NO ERROR')
    );
    const mutG1 = loadMutatedModule(
      path.join(__dirname, 'lib', 'criteria', 'g1.js'),
      G1_INPROGRESS_TEST,
      '      if (false) badF.push(',
      'v136-g1-inprogress'
    );
    check(
      'T76 G1 mutation applied: the in-progress test line matched g1.js (a stale patch would weaken the suite silently)',
      mutG1.applied === true,
      'applied=' + mutG1.applied
    );
    const blindG1 = g1Probe(LEDGER({ comp: [['2026-09-14', 'A0', '进行中：待 ⑧b 定稿后更新', '`docs/validation/a0.md`']] }), mutG1.exports);
    check(
      'T76 G1 load-bearing proof: with the wording test patched out the SAME in-progress row passes',
      blindG1.f === 'PASS',
      blindG1.detail
    );
    check(
      'T76 G1 restore: g1.js is byte-identical after the mutation window and the wording row fails again',
      mutG1.identical === true &&
        g1Probe(LEDGER({ comp: [['2026-09-14', 'A0', '进行中：待 ⑧b 定稿后更新', '`docs/validation/a0.md`']] })).f === 'FAIL',
      'identical=' + mutG1.identical
    );
    const unreadable = (() => {
      const out = createReport();
      G1.run({ repoRoot: selftestRepoRoot(), readLineArray: () => null }, out);
      const r = out.records[0] || {};
      return r.verdict + ' :: ' + r.detail;
    })();
    check(
      'T76 G1 an unreadable ledger pair reports SKIP (never a vacuous PASS)',
      /^SKIP :: ledger pair not readable/.test(unreadable),
      unreadable
    );
  }

  // ---- T119: v1.64 (P60 DIRECTIVE-JUDGE-BLINDSPOTS) - G1(e2) judges ADDED in-block
  // completion-record rows (`| 完成记录 | … |` outside the appended table): the nearest
  // heading above the row must be ✅; historical rows are never re-judged and a heading
  // without a state symbol is skipped (recorded, not silently passed).
  {
    const ROW = '| 完成记录 | 报告对：`docs/validation/p60x.md` |';
    const mk = (head) =>
      [
        '状态符号：⬜ 未开始 / 🔄 进行中 / ✅ 完成 / ⛔ 阻断',
        '',
        '## 状态表',
        '',
        '| 切片 | 状态 | 直接依赖 | 规模 | 完成日期 | 证据 |',
        '|---|---|---|---|---|---|',
        '| A0 alpha | ✅ 完成 | — | M | | |',
        '',
        head,
        '',
        ROW,
        '',
        '## 完成记录（追加）',
        '',
        '| 日期 | 切片 | 完成摘要 | 证据 |',
        '|---|---|---|---|',
        '| 2026-09-14 | A0 | done | `docs/validation/a0.md` |',
      ].join('\n');
    const rowNo = (head) => mk(head).split('\n').indexOf(ROW) + 1;

    const doneHead = '## A0 — alpha · ✅';
    const pos1 = g1Probe(mk(doneHead), undefined, [rowNo(doneHead)]);
    check(
      'T119 G1(e2) an ADDED in-block completion row under a ✅ heading passes',
      pos1.e2 === 'PASS',
      pos1.detail
    );

    const liveHead = '## A0 — alpha · 🔄';
    const neg1 = g1Probe(mk(liveHead), undefined, [rowNo(liveHead)]);
    check(
      'T119 G1(e2) an ADDED in-block completion row under a non-✅ heading fails',
      neg1.e2 === 'FAIL',
      neg1.detail
    );

    const pos2 = g1Probe(mk(liveHead), undefined, []);
    check(
      'T119 G1(e2) the same row is not re-judged when it is not in the added set (forward rule)',
      pos2.e2 === 'PASS',
      pos2.detail
    );

    const plainHead = '### P3 — `C1` 字段补全（不新建片）';
    const skip = g1Probe(mk(plainHead), undefined, [rowNo(plainHead)]);
    check(
      'T119 G1(e2) an in-block row whose nearest heading carries no state symbol is skipped, not failed',
      skip.e2 === 'PASS',
      skip.detail
    );
  }

  // ---- T121: v1.64 (P60 DIRECTIVE-JUDGE-BLINDSPOTS) - T119 only asserts the VERDICT, so a
  // PASS caused by "nothing was collected" is indistinguishable from a PASS caused by "one row
  // was judged and passed". The recorded counters close that: each branch must move its own
  // counter. Two branches T119 leaves implicit are covered here as well - a row with NO heading
  // above it (the `!c.headKey` half of the skip guard) and nearest-heading binding (a ✅ heading
  // followed by a 🔄 one must NOT excuse the row) - plus the EN `| Completion record |` field name.
  {
    const CN_ROW = '| 完成记录 | 报告对：`docs/validation/p60x.md` |';
    const EN_ROW = '| Completion record | Report pair: `docs/validation/p60x.md` |';
    const mk = (head, row) =>
      [
        '状态符号：⬜ 未开始 / 🔄 进行中 / ✅ 完成 / ⛔ 阻断',
        '',
        '## 状态表',
        '',
        '| 切片 | 状态 | 直接依赖 | 规模 | 完成日期 | 证据 |',
        '|---|---|---|---|---|---|',
        '| A0 alpha | ✅ 完成 | — | M | | |',
        '',
        ...(head ? [head, ''] : []),
        row,
        '',
        '## 完成记录（追加）',
        '',
        '| 日期 | 切片 | 完成摘要 | 证据 |',
        '|---|---|---|---|',
        '| 2026-09-14 | A0 | done | `docs/validation/a0.md` |',
      ].join('\n');
    const rowNo = (head, row) => mk(head, row).split('\n').indexOf(row) + 1;

    const doneHead = '## A0 — alpha · ✅';
    const judged = g1Probe(mk(doneHead, CN_ROW), undefined, [rowNo(doneHead, CN_ROW)]);
    check(
      'T121 G1(e2) the ✅ PASS is a JUDGED row, not a vacuous skip (counter: 1 judged, 0 skipped, 0 historical)',
      judged.e2 === 'PASS' && /^1 judged, 0 skipped, 0 historical/.test(judged.e2detail),
      judged.e2 + ' :: ' + judged.e2detail
    );

    const liveHead = '## A0 — alpha · 🔄';
    const historical = g1Probe(mk(liveHead, CN_ROW), undefined, []);
    check(
      'T121 G1(e2) the forward rule is a real exclusion: an unadded row is counted historical, never judged',
      historical.e2 === 'PASS' && /^0 judged, 0 skipped, 1 historical/.test(historical.e2detail),
      historical.e2 + ' :: ' + historical.e2detail
    );

    const noHead = g1Probe(mk(null, CN_ROW), undefined, [rowNo(null, CN_ROW)]);
    check(
      'T121 G1(e2) an added row with NO heading above it is skipped via the headKey guard (not silently passed as judged)',
      noHead.e2 === 'PASS' && /^0 judged, 1 skipped, 0 historical/.test(noHead.e2detail),
      noHead.e2 + ' :: ' + noHead.e2detail
    );

    const stacked = '## A0 — alpha · ✅\n\n## B1 — beta · 🔄';
    const nearest = g1Probe(mk(stacked, CN_ROW), undefined, [rowNo(stacked, CN_ROW)]);
    check(
      'T121 G1(e2) the row binds to the NEAREST heading: a ✅ heading above a 🔄 one does not excuse it',
      nearest.e2 === 'FAIL' && /heading B1=🔄/.test(nearest.e2detail),
      nearest.e2 + ' :: ' + nearest.e2detail
    );

    const en = g1Probe(mk(liveHead, EN_ROW), undefined, [rowNo(liveHead, EN_ROW)]);
    check(
      'T121 G1(e2) the EN field name `| Completion record |` is collected and judged like the CN one',
      en.e2 === 'FAIL' && /heading A0=🔄/.test(en.e2detail),
      en.e2 + ' :: ' + en.e2detail
    );
  }

  // ---- T77: v1.36 - base G5 (change-set contract) derives its four fields instead of asking for a JSON.
  {
    const R = 'docs/validation/probe-report.md';
    const FENCE = '```artifacts\n' + R + '\trepo\n' + 'tools/probe.js\trepo\n```';
    const LEDGER_ROW = '| 2026-10-18 | PROBE | summary | `' + R + '` |';
    const pass = g5Probe({
      changed: [R, 'tools/probe.js'],
      texts: { [R]: FENCE },
      added: { 'docs/t027/REMAINING_SLICES.md': [LEDGER_ROW] },
      existing: [R],
      unstaged: [],
    });
    check(
      'T77 G5 a declared, staged, resolvable change set passes G5(d) / G5(e) / G5(f)',
      pass.d === 'PASS' && pass.e === 'PASS' && pass.f === 'PASS',
      pass.detail
    );
    const missingDecl = g5Probe({
      changed: [R, 'tools/probe.js', 'tools/undeclared.js'],
      texts: { [R]: FENCE },
      added: { 'docs/t027/REMAINING_SLICES.md': [LEDGER_ROW] },
      existing: [R],
      unstaged: [],
    });
    check(
      'T77 G5 a staged path nobody declared fails G5(d) - the observable consequence of `git add -A`',
      missingDecl.d === 'FAIL' && /tools\/undeclared\.js/.test(missingDecl.raw),
      missingDecl.raw
    );
    const extraDecl = g5Probe({
      changed: [R],
      texts: { [R]: FENCE },
      added: {},
      existing: [R],
      unstaged: [],
    });
    check(
      'T77 G5 the reverse direction (declared but untouched) is INFO, because a fence is the landing snapshot - the §11.2 backfill case',
      extraDecl.d === 'PASS' && /declared-not-touched/.test(extraDecl.raw),
      extraDecl.raw
    );
    const badRef = g5Probe({
      changed: [R],
      texts: { [R]: FENCE.replace('tools/probe.js\t', '') },
      added: { 'docs/t027/REMAINING_SLICES.md': ['| 2026-10-18 | PROBE | summary | `docs/validation/ghost.md` |'] },
      existing: [],
      unstaged: [],
    });
    check(
      'T77 G5 an evidence reference that does not resolve fails G5(e)',
      badRef.e === 'FAIL',
      badRef.detail
    );
    const dirty = g5Probe({
      changed: [R],
      texts: { [R]: '```artifacts\n' + R + '\trepo\n```' },
      added: {},
      existing: [R],
      unstaged: [' M tools/probe.js'],
    });
    check(
      'T77 G5 an unstaged modification in index scope fails G5(f) (index must equal the worktree)',
      dirty.f === 'FAIL',
      dirty.detail
    );
    const stagedOnly = g5Probe({
      changed: [R],
      texts: { [R]: FENCE },
      added: {},
      existing: [R],
      unstaged: ['M  ' + R],
    });
    check(
      'T77 G5 a STAGED entry (porcelain X column) does not dirty the index - staging is the normal state of index scope',
      stagedOnly.f === 'PASS',
      stagedOnly.detail
    );
    const noReport = g5Probe({ changed: ['tools/probe.js'], added: {}, existing: [], unstaged: [] });
    check(
      'T77 G5 a change set without a report records INFO on G5(d) instead of a vacuous pass',
      noReport.d === 'INFO' && noReport.e === 'PASS',
      noReport.detail
    );
    const treeScope = g5Probe({
      kind: 'ci',
      changed: [R],
      texts: { [R]: '```artifacts\n' + R + '\trepo\n```' },
      added: {},
      existing: [R],
      unstaged: [' M whatever.js'],
    });
    check(
      'T77 G5 outside index scope the staging check is INFO (a clean CI checkout has no index state)',
      treeScope.f === 'INFO' && treeScope.d === 'PASS',
      treeScope.detail
    );
    // external JSON cross-check: a mismatch is a usage error, never a silent pass
    const prevEnv = process.env.GATES_CHANGESET_JSON;
    let envErr = null;
    try {
      process.env.GATES_CHANGESET_JSON = JSON.stringify({ stagedFiles: ['docs/other.md'] });
      g5Probe({ changed: [R], texts: { [R]: '```artifacts\n' + R + '\trepo\n```' }, added: {}, existing: [R], unstaged: [] });
    } catch (e) {
      envErr = e;
    } finally {
      if (prevEnv === undefined) delete process.env.GATES_CHANGESET_JSON;
      else process.env.GATES_CHANGESET_JSON = prevEnv;
    }
    check(
      'T77 G5 an external GATES_CHANGESET_JSON that disagrees with the derived fields raises UsageError (exit 2)',
      !!envErr && envErr instanceof UsageError && /disagrees with the derived change set/.test(envErr.message),
      'err=' + (envErr ? envErr.message : 'NO ERROR')
    );
    check(
      'T77 G5 a declared-but-untouched path also emits an explicit INFO record (r2 F-4)',
      /G5\(d-info\)=INFO/.test(extraDecl.detail),
      extraDecl.detail
    );
    const mutG5Del = loadMutatedModule(
      path.join(__dirname, 'lib', 'criteria', 'g5.js'),
      '    return !rec || !rec.deleted;',
      '    return true;',
      'v136-g5-delete'
    );
    check(
      'T77 G5 mutation applied on the deletion guard, which must read the parser boolean and not the two-char XY status (r2 F-1)',
      mutG5Del.applied === true,
      'applied=' + mutG5Del.applied
    );
    const blindDel = g5Probe(
      {
        changed: [R, 'tools/gone.js'],
        deleted: ['tools/gone.js'],
        texts: { [R]: FENCE },
        added: {},
        existing: [R],
        unstaged: [],
      },
      mutG5Del.exports
    );
    check(
      'T77 G5 load-bearing proof: with the deletion guard patched out the same deleted path is reported as undeclared (r2 F-1)',
      blindDel.d === 'FAIL',
      blindDel.detail
    );
    check(
      'T77 G5 restore after the deletion-guard mutation window',
      mutG5Del.identical === true &&
        g5Probe({ changed: [R, 'tools/gone.js'], deleted: ['tools/gone.js'], texts: { [R]: FENCE }, added: {}, existing: [R], unstaged: [] }).d === 'PASS',
      'identical=' + mutG5Del.identical
    );
    check(
      'T77 G5 a declared-but-untouched path also emits an explicit INFO record (r2 F-4)',
      /G5\(d-info\)=INFO/.test(extraDecl.detail),
      extraDecl.detail
    );
    const bare = G5._internals.evidencePathsFromRow(
      '| 2026-10-18 | X | done | docs/validation/evidence/x.md, tools/gates/gate.js |'
    );
    check(
      'T77 G5 evidence references are read from BARE paths too (30/30 corpus rows carry no backticks, so backtick-only extraction was vacuous)',
      bare.length === 2 && bare.indexOf('tools/gates/gate.js') >= 0 && bare.indexOf('docs/validation/evidence/x.md') >= 0,
      JSON.stringify(bare)
    );
    const rootRef = G5._internals.evidencePathsFromRow('| 2026-10-18 | X | done | README.md, tools/gates/gate.js |');
    check(
      'T77 G5 a repository-root artifact in the evidence cell is extracted too (⑥ finding: the prefix whitelist made G5(e) vacuous for root files)',
      rootRef.indexOf('README.md') >= 0 &&
        G5._internals.evidencePathsFromRow('| 2026-10-18 | X | done | go.mod |').indexOf('go.mod') >= 0 &&
        G5._internals.evidencePathsFromRow('| 2026-10-18 | X | done | go.sum |').indexOf('go.sum') >= 0 &&
        G5._internals.evidencePathsFromRow('| 2026-10-18 | X | done | module name go.modification is not a path |').length === 0 &&
        G5._internals.evidencePathsFromRow('| 2026-10-18 | X | done | see (go.mod) and README.md) |').length === 2,
      JSON.stringify(rootRef)
    );
    const G5_BARE_SCAN =
      '  for (const m of cell.matchAll(/([\\s（(、,，；;）]|^)((?:docs|tools|examples|schemas|cmd|internal|harnesses|testdata|\\.github)\\/[^\\s；;、,，|)`）]+)/g)) {';
    const mutG5Bare = loadMutatedModule(path.join(__dirname, 'lib', 'criteria', 'g5.js'), G5_BARE_SCAN, '  for (const m of cell.matchAll(/(?!x)x/g)) {', 'v136-g5-bare');
    check(
      'T77 G5 mutation applied on the bare-path scan (defect 2: evidenceRefs were backtick-only)',
      mutG5Bare.applied === true,
      'applied=' + mutG5Bare.applied
    );
    const blindBare = mutG5Bare.exports._internals.evidencePathsFromRow(
      '| 2026-10-18 | X | done | docs/validation/evidence/x.md, tools/gates/gate.js |'
    );
    check(
      'T77 G5 load-bearing proof: with the bare-path scan removed the same row yields no reference at all',
      blindBare.length === 0,
      JSON.stringify(blindBare)
    );
    check(
      'T77 G5 restore after the bare-path mutation window',
      mutG5Bare.identical === true &&
        G5._internals.evidencePathsFromRow('| 2026-10-18 | X | done | tools/gates/gate.js |').length === 1,
      'identical=' + mutG5Bare.identical
    );
    const del = g5Probe({
      changed: [R, 'tools/gone.js'],
      deleted: ['tools/gone.js'],
      texts: { [R]: FENCE },
      added: {},
      existing: [R],
      unstaged: [],
    });
    check(
      'T77 G5 a deleted staged path is not a change-set member (removing a file declares nothing)',
      del.d === 'PASS',
      del.detail
    );
    const mutG5 = loadMutatedModule(
      path.join(__dirname, 'lib', 'criteria', 'g5.js'),
      G5_SET_EQUALITY,
      "      true ? 'PASS' : 'FAIL',",
      'v136-g5-equality'
    );
    check(
      'T77 G5 mutation applied: the set-equality line matched g5.js (a stale patch would weaken the suite silently)',
      mutG5.applied === true,
      'applied=' + mutG5.applied
    );
    const blindG5 = g5Probe(
      {
        changed: [R, 'tools/undeclared.js'],
        texts: { [R]: FENCE },
        added: {},
        existing: [R],
        unstaged: [],
      },
      mutG5.exports
    );
    check(
      'T77 G5 load-bearing proof: with the equality verdict patched the SAME undeclared path passes',
      blindG5.d === 'PASS',
      blindG5.detail
    );
    check(
      'T77 G5 restore: g5.js is byte-identical after the mutation window and the undeclared path fails again',
      mutG5.identical === true &&
        g5Probe({ changed: [R, 'tools/undeclared.js'], texts: { [R]: FENCE }, added: {}, existing: [R], unstaged: [] }).d === 'FAIL',
      'identical=' + mutG5.identical
    );
  }

  // ---- T120: v1.64 (P60 DIRECTIVE-JUDGE-BLINDSPOTS) - G5(e2) resolves the evidence paths of
  // ADDED in-block completion-record rows (the appended table's date rows never match).
  {
    const R = 'docs/validation/probe-report.md';
    const FENCE = '```artifacts\n' + R + '\trepo\n```';
    const ROW = (p) => '| 完成记录 | 报告对：`' + p + '` |';
    const LEDGER_PATH = 'docs/t027/REMAINING_SLICES.md';

    const pos1 = g5Probe({
      changed: [R],
      texts: { [R]: FENCE },
      added: { [LEDGER_PATH]: [ROW(R)] },
      existing: [R],
      unstaged: [],
    });
    check(
      'T120 G5(e2) an ADDED in-block completion row whose evidence path resolves passes',
      pos1.e2 === 'PASS',
      pos1.raw
    );

    const neg1 = g5Probe({
      changed: [R],
      texts: { [R]: FENCE },
      added: { [LEDGER_PATH]: [ROW('docs/validation/ghost.md')] },
      existing: [R],
      unstaged: [],
    });
    check(
      'T120 G5(e2) an ADDED in-block completion row whose evidence path does not resolve fails',
      neg1.e2 === 'FAIL',
      neg1.raw
    );

    const pos2 = g5Probe({
      changed: [R],
      texts: { [R]: FENCE },
      added: { [LEDGER_PATH]: [] },
      existing: [R],
      unstaged: [],
    });
    check(
      'T120 G5(e2) without an added in-block completion row there is nothing to resolve (PASS)',
      pos2.e2 === 'PASS',
      pos2.raw
    );
  }

  // ---- T122: v1.64 (P60 DIRECTIVE-JUDGE-BLINDSPOTS) - T120's positive case asserts only the
  // verdict, which is also what "nothing was extracted" reports. Here the PASS must prove a
  // reference was actually resolved, and the EN field name must be extracted too.
  {
    const R = 'docs/validation/probe-report.md';
    const FENCE = '```artifacts\n' + R + '\trepo\n```';
    const LEDGER_PATH = 'docs/t027/REMAINING_SLICES.md';

    const resolved = g5Probe({
      changed: [R],
      texts: { [R]: FENCE },
      added: { [LEDGER_PATH]: ['| 完成记录 | 报告对：`' + R + '` |'] },
      existing: [R],
      unstaged: [],
    });
    check(
      'T122 G5(e2) the resolvable PASS is a REAL resolution (counter: 1 reference(s) resolved)',
      resolved.e2 === 'PASS' && /1 row\(s\), 1 reference\(s\) resolved/.test(resolved.e2detail),
      resolved.e2 + ' :: ' + resolved.e2detail
    );

    const en = g5Probe({
      changed: [R],
      texts: { [R]: FENCE },
      added: { [LEDGER_PATH]: ['| Completion record | Report pair: `' + R + '` |'] },
      existing: [R],
      unstaged: [],
    });
    check(
      'T122 G5(e2) an ADDED EN `| Completion record |` row is extracted and resolved like the CN one',
      en.e2 === 'PASS' && /1 row\(s\), 1 reference\(s\) resolved/.test(en.e2detail),
      en.e2 + ' :: ' + en.e2detail
    );
  }

  // ---- T123: v1.64 r2 (P60 DIRECTIVE-JUDGE-BLINDSPOTS) - the ledger writes the report PAIR in
  // brace shorthand (`docs/validation/x{,_EN}.md`), which the shared extractor drops outright.
  // G5(e2) now expands exactly one brace group; what it cannot expand must still be a VISIBLE
  // skip, never a silent one (F-1 + F-2).
  {
    const R = 'docs/validation/probe-report.md';
    const FENCE = '```artifacts\n' + R + '\trepo\n```';
    const LEDGER_PATH = 'docs/t027/REMAINING_SLICES.md';
    const PAIR_ROW = (p) => '| 完成记录 | 报告对：`' + p + '` |';

    const expanded = g5Probe({
      changed: [R],
      texts: { [R]: FENCE },
      added: { [LEDGER_PATH]: [PAIR_ROW('docs/validation/x{,_EN}.md')] },
      existing: ['docs/validation/x.md', 'docs/validation/x_EN.md'],
      unstaged: [],
    });
    check(
      'T123 G5(e2) `x{,_EN}.md` expands to BOTH sides and resolves (counter: 2 reference(s) resolved)',
      expanded.e2 === 'PASS' && /2 reference\(s\) resolved/.test(expanded.e2detail),
      expanded.e2 + ' :: ' + expanded.e2detail
    );

    const missingSide = g5Probe({
      changed: [R],
      texts: { [R]: FENCE },
      added: { [LEDGER_PATH]: [PAIR_ROW('docs/validation/x{,_EN}.md')] },
      existing: ['docs/validation/x.md'],
      unstaged: [],
    });
    check(
      'T123 G5(e2) the expansion is load-bearing: a missing `_EN` side fails instead of being dropped',
      missingSide.e2 === 'FAIL' && /x_EN\.md/.test(missingSide.e2detail),
      missingSide.e2 + ' :: ' + missingSide.e2detail
    );

    const twoGroups = g5Probe({
      changed: [R],
      texts: { [R]: FENCE },
      added: { [LEDGER_PATH]: [PAIR_ROW('docs/validation/x{,_EN}{,_CN}.md')] },
      existing: ['docs/validation/x.md', 'docs/validation/x_EN.md', 'docs/validation/x_CN.md', 'docs/validation/x_EN_CN.md'],
      unstaged: [],
    });
    check(
      'T123 G5(e2) a second brace group stays unexpandable: the skip is VISIBLE, not a silent pass',
      twoGroups.e2 === 'PASS' && /no parsable evidence path/.test(twoGroups.e2detail),
      twoGroups.e2 + ' :: ' + twoGroups.e2detail
    );
  }

  // ---- T124: v1.64 r2 (P60 DIRECTIVE-JUDGE-BLINDSPOTS) - two r2 review follow-ups. (1) The
  // expansion must never manufacture an EMPTY reference: a stem-less group such as `{,_EN}`
  // normalises to `''`, nothing resolves the repository root as an artifact, and the gate would
  // FAIL on a row that carries no path at all. The current `(.+?)` stem guard is what prevents
  // it, so it needs an assertion rather than a comment. (2) On a brace-free row the in-block
  // extractor must return EXACTLY what the shared G5(e) extractor returns, otherwise the two
  // verdicts drift apart on the paths both of them are supposed to judge.
  {
    const R = 'docs/validation/probe-report.md';
    const FENCE = '```artifacts\n' + R + '\trepo\n```';
    const LEDGER_PATH = 'docs/t027/REMAINING_SLICES.md';

    const degenerate = g5Probe({
      changed: [R],
      texts: { [R]: FENCE },
      added: { [LEDGER_PATH]: ['| 完成记录 | 见 `{,_EN}` |'] },
      existing: [R],
      unstaged: [],
    });
    check(
      'T124 G5(e2) a stem-less brace group yields NO reference: a visible skip, never a false FAIL',
      degenerate.e2 === 'PASS' && /no parsable evidence path/.test(degenerate.e2detail),
      degenerate.e2 + ' :: ' + degenerate.e2detail
    );

    const plainRow = '| 完成记录 | 报告对：`' + R + '` 与 `docs/validation/other.md` |';
    const shared = G5._internals.evidencePathsFromRow(plainRow);
    const inblock = G5._internals.evidencePathsFromInBlockRow(plainRow);
    check(
      'T124 G5(e2) on a brace-free row the in-block extractor agrees EXACTLY with the shared G5(e) extractor',
      shared.length === 2 && JSON.stringify(shared) === JSON.stringify(inblock),
      'shared=' + JSON.stringify(shared) + ' inblock=' + JSON.stringify(inblock)
    );
  }

  // ---- T13: whole-corpus regression anchor.
  {
    const all = runSubset(makeCtx(Object.keys(FIXTURES)), ALL_SUBCHECKS);
    check(
      'T13 whole fixture corpus yields exactly the expected FAIL id set',
      JSON.stringify(failIds(all.records)) === JSON.stringify(EXPECTED_CORPUS_FAILS),
      'got=' + JSON.stringify(failIds(all.records)) + ' expected=' + JSON.stringify(EXPECTED_CORPUS_FAILS)
    );
    check(
      'T13 whole fixture corpus has no unexpected SKIP/INFO storm',
      all.records.filter((r) => r.verdict === 'SKIP').length === 0,
      'skips=' + all.records.filter((r) => r.verdict === 'SKIP').length
    );
  }

  // ---- T17: an environment error must never degrade into a vacuous (green) change set.
  // ⑦ F1 found this class: with an unresolvable range the change set collapsed to empty,
  // every criterion printed a vacuous pass, and a CI-blocking gate exited 0 while judging
  // nothing. Both endpoints are now validated and a failed `git diff` is an environment
  // error (exit 2). The positive control keeps the guard from passing by rejecting all.
  {
    // Two independent vectors: a syntactically valid but non-existent object id, and a
    // non-existent ref name. Both used to collapse into "empty change set" + vacuous passes.
    for (const spec of [
      ['base', 'range:deadbeefdeadbeefdeadbeefdeadbeefdeadbeef..HEAD'],
      ['base', 'range:refs/heads/no-such-branch-4e11..HEAD'],
      ['head', 'range:HEAD..deadbeefdeadbeefdeadbeefdeadbeefdeadbeef'],
      ['head', 'range:HEAD..refs/heads/no-such-branch-4e11'],
    ]) {
      let err = null;
      try {
        createContext({ repoRoot: selftestRepoRoot(), scope: spec[1] });
      } catch (e) {
        err = e;
      }
      check('T17 unresolvable range ' + spec[0] + ' is a usage error, not an empty change set',
        !!err && err instanceof UsageError && /not resolvable/.test(err.message),
        'err=' + (err ? err.message : 'NO ERROR (context built - fail-open)'));
    }
    const okCtx = createContext({
      repoRoot: selftestRepoRoot(),
      scope: 'range:HEAD..HEAD',
    });
    check('T17 positive control: a resolvable range still builds a context',
      okCtx.kind === 'range' && Array.isArray(okCtx.changedPaths),
      'kind=' + okCtx.kind + ' changed=' + (okCtx.changedPaths || []).length);
  }

  // ---- T18: each scope guard must fire INDEPENDENTLY. 7 round-2 pointed out that removing the
  // endpoint validation and the diff guard together cannot show which one caught what, and that
  // neither the status guard nor the shallow-clone refusal had its own vector. The injected git
  // runner (createContext's test seam) makes each one verifiable on its own.
  {
    const okRes = (out) => ({ ok: true, code: 0, out: out || '', err: '', spawnError: null });
    const badRes = (err) => ({ ok: false, code: 1, out: '', err: err || '', spawnError: null });
    const fake = (rules) => (root, args) => {
      const key = args.join(' ');
      for (const r of rules) if (r.re.test(key)) return r.res();
      return okRes('');
    };
    const repoRoot = selftestRepoRoot();
    const probe = (rules, scope) => {
      try {
        return { ctx: createContext({ repoRoot, scope, spawnGit: fake(rules) }), err: null };
      } catch (e) {
        return { ctx: null, err: e };
      }
    };
    const HEAD_OK = { re: /^rev-parse --verify HEAD$/, res: () => okRes('abc1234\n') };
    const NO_PARENT = { re: /^rev-parse --verify HEAD\^1$/, res: () => badRes('') };
    const SHALLOW_YES = { re: /^rev-parse --is-shallow-repository$/, res: () => okRes('true\n') };
    const SHALLOW_NO = { re: /^rev-parse --is-shallow-repository$/, res: () => okRes('false\n') };

    const diffFail = probe(
      [{ re: /^diff --name-status -z /, res: () => badRes('fatal: unable to read tree') }],
      'range:HEAD..HEAD'
    );
    check('T18 a failed `git diff` is an environment error even when both endpoints resolve',
      !!diffFail.err && diffFail.err instanceof UsageError && /git diff --name-status failed/.test(diffFail.err.message),
      'err=' + (diffFail.err ? diffFail.err.message : 'NO ERROR (fail-open)'));

    const statusFail = probe(
      [{ re: /^status --porcelain=v1/, res: () => badRes('fatal: index file corrupt') }],
      'tree'
    );
    check('T18 a failed `git status` in tree scope is an environment error, not an empty change set',
      !!statusFail.err && statusFail.err instanceof UsageError && /git status failed/.test(statusFail.err.message),
      'err=' + (statusFail.err ? statusFail.err.message : 'NO ERROR (fail-open)'));

    const indexFail = probe(
      [{ re: /^status --porcelain=v1/, res: () => badRes('fatal: index file corrupt') }],
      'index'
    );
    check('T18 a failed `git status` in index scope is an environment error too',
      !!indexFail.err && indexFail.err instanceof UsageError && /git status failed/.test(indexFail.err.message),
      'err=' + (indexFail.err ? indexFail.err.message : 'NO ERROR (fail-open)'));

    const shallow = probe([HEAD_OK, NO_PARENT, SHALLOW_YES], 'ci');
    check('T18 --scope=ci refuses a SHALLOW clone instead of falling back to the whole tree',
      !!shallow.err && shallow.err instanceof UsageError && /SHALLOW/.test(shallow.err.message),
      'err=' + (shallow.err ? shallow.err.message : 'NO ERROR (whole-tree fallback)'));

    const inconclusive = probe(
      [HEAD_OK, NO_PARENT, { re: /^rev-parse --is-shallow-repository$/, res: () => badRes('unknown option') }],
      'ci'
    );
    check('T18 an inconclusive shallow probe is an environment error, not a licence to fall back',
      !!inconclusive.err && inconclusive.err instanceof UsageError && /root commit or because/.test(inconclusive.err.message),
      'err=' + (inconclusive.err ? inconclusive.err.message : 'NO ERROR (fell back)'));

    const rootCommit = probe([HEAD_OK, NO_PARENT, SHALLOW_NO], 'ci');
    check('T18 positive control: a genuine root commit still falls back to EMPTY_TREE',
      !!rootCommit.ctx && rootCommit.ctx.baseRef === EMPTY_TREE && rootCommit.ctx.headRef === 'HEAD',
      'err=' + (rootCommit.ctx ? 'baseRef=' + rootCommit.ctx.baseRef : rootCommit.err && rootCommit.err.message));
  }

  // ---- T19: G6-5 legal references - exact heading, parent prefix, bold line-leading label.
  {
    const r = runSubset(makeCtx(['g6-5-legal-refs']), ALL_SUBCHECKS);
    const d = detailOf(r.records, 'G6-5');
    check(
      'T19 G6-5 accepts §7.5 (exact heading) / §7.2 (parent prefix of §7.2.1) / §1.7.1 (bold line-leading label)',
      failIds(r.records).length === 0,
      'fails=' + JSON.stringify(failIds(r.records))
    );
    check(
      'T19 the legal fixture is scanned (6 in-region lines, 3 references) with zero findings',
      r.results['G6-5'].findings.length === 0 && /scanned 6, refs 3/.test(d),
      'findings=' + r.results['G6-5'].findings.length + ' :: ' + d
    );
    const lab = G6.internals.directiveLabels(makeCtx(['g6-5-legal-refs']));
    check(
      'T19 directiveLabels reads the REAL directive: bold line-leading §1.7.1 plus heading §7.5 / §7.2.1',
      lab.has('1.7.1') && lab.has('7.5') && lab.has('7.2.1'),
      'has(1.7.1)=' + lab.has('1.7.1') + ' has(7.5)=' + lab.has('7.5') + ' has(7.2.1)=' + lab.has('7.2.1')
    );
    check(
      'T19 resolvesRef: exact and parent-prefix accepted, a dangling number rejected',
      G6.internals.resolvesRef('7.5', lab) &&
        G6.internals.resolvesRef('7.2', lab) &&
        G6.internals.resolvesRef('1.7.1', lab) &&
        !G6.internals.resolvesRef('7.9', lab),
      JSON.stringify(['7.5', '7.2', '1.7.1', '7.9'].map((n) => n + '=' + G6.internals.resolvesRef(n, lab)))
    );
  }

  // ---- T20: G6-5 dangling reference (the OB-32 "the reference dangles" subclass it does cover).
  {
    const r = runSubset(makeCtx(['g6-5-dangling-ref']), ALL_SUBCHECKS);
    const d = detailOf(r.records, 'G6-5');
    check(
      'T20 G6-5 FAILs a §7.9 reference on a line INSIDE the §0.3 region',
      verdictOf(r.records, 'G6-5') === 'FAIL',
      'verdict=' + verdictOf(r.records, 'G6-5')
    );
    check(
      'T20 exactly one finding, and its detail names `§7.9 unresolved`',
      r.results['G6-5'].findings.length === 1 && /§7\.9 unresolved/.test(d),
      'findings=' + r.results['G6-5'].findings.length + ' :: ' + d
    );
    const fixed = runSubset(
      makeCtx(['g6-5-dangling-ref'], {
        mutations: [{ key: 'g6-5-dangling-ref', op: 'replace', from: '§7.9', to: '§7.8' }],
      }),
      ALL_SUBCHECKS
    );
    check(
      'T20 reverse mutation (§7.9 -> §7.8) clears G6-5: the assertion tracks the reference, not the line',
      verdictOf(fixed.records, 'G6-5') === 'PASS',
      'verdict=' + verdictOf(fixed.records, 'G6-5')
    );
  }

  // ---- T21: the appendix C.1 v3.1 comparison table is outside the target region BY CONSTRUCTION.
  {
    const r = runSubset(makeCtx(['g6-5-c1-v31-table']), ALL_SUBCHECKS);
    const d = detailOf(r.records, 'G6-5');
    check(
      'T21 the C.1 v3.1 comparison table produces no finding (zero corpus FAIL)',
      failIds(r.records).length === 0 && r.results['G6-5'].findings.length === 0,
      'fails=' + JSON.stringify(failIds(r.records))
    );
    check('T21 the excluded §3.10 row is genuinely out of region: 0 references counted', /refs 0/.test(d), d);

    // OB-46 (v1.33) - TIGHTENING, not relaxation. This expectation REPLACES the former
    // "rename `### C.1` => G6-5 FAIL via §3.10 unresolved" assertion. That old expectation
    // was itself the defect made visible: losing the delimiter did not raise an error, it
    // silently stitched an unbounded region onto the C.0 start, and the verdict was then
    // decided by an unrelated §3.10 row. The new expectation is strictly stronger
    // (fail-closed): the same mutation must now abort with a UsageError, so the criterion
    // never issues a verdict at all when it cannot delimit the region it was asked to judge.
    let endptErr = null;
    try {
      runSubset(
        makeCtx(['g6-5-c1-v31-table'], {
          mutations: [{ key: 'g6-5-c1-v31-table', op: 'replace', from: '### C.1', to: '### C.1X' }],
        }),
        ALL_SUBCHECKS
      );
    } catch (e) {
      endptErr = e;
    }
    check(
      'T21 OB-46 fail-closed: renaming `### C.1` aborts with UsageError instead of judging an unbounded region',
      !!endptErr && endptErr instanceof UsageError && /endpoint missing/.test(endptErr.message),
      'err=' + (endptErr ? endptErr.message : 'NO ERROR (region degraded silently)')
    );
  }

  // ---- T21b: the OB-46 endpoint rule is a premise check, not a region killer.
  {
    const T = G6.internals.targetRegionRanges;
    check(
      'T21b OB-46 positive control: an intact ledger keeps both target regions (no over-rejection)',
      T(['## 0.3 x', '| a |', '### C.0 y', '### C.1 z', '| w |']).length === 2,
      'n=' + T(['## 0.3 x', '| a |', '### C.0 y', '### C.1 z', '| w |']).length
    );
    check(
      'T21b OB-46 boundary: a file with neither heading stays region-free and raises nothing (ordinary markdown)',
      T(['# t', '| x |']).length === 0,
      'n=' + T(['# t', '| x |']).length
    );
    let cErr = null;
    try {
      T(['### C.0 y', '### C.2 z']);
    } catch (e) {
      cErr = e;
    }
    check(
      'T21b OB-46 fail-closed: `### C.0` without a `### C.1` delimiter raises UsageError (started-but-unterminated region)',
      !!cErr && cErr instanceof UsageError && /endpoint missing/.test(cErr.message),
      'err=' + (cErr ? cErr.message : 'NO ERROR')
    );
  }

  // ---- T22: the self-reference guard on the G6-5 path, all five exclusion markers.
  {
    const r = runSubset(makeCtx(['g6-5-excluded-ref']), ALL_SUBCHECKS);
    check(
      'T22 G6-5 skips a line carrying the 示例 exclusion marker',
      verdictOf(r.records, 'G6-5') === 'PASS' && r.results['G6-5'].findings.length === 0,
      'verdict=' + verdictOf(r.records, 'G6-5')
    );
    const mut = runSubset(
      makeCtx(['g6-5-excluded-ref'], {
        mutations: [{ key: 'g6-5-excluded-ref', op: 'firstReplace', from: '示例行：', to: '实执行：' }],
      }),
      ALL_SUBCHECKS
    );
    check(
      'T22 reverse mutation (drop the 示例 marker) turns the very same line red on §7.9',
      verdictOf(mut.records, 'G6-5') === 'FAIL' && /§7\.9 unresolved/.test(detailOf(mut.records, 'G6-5')),
      'verdict=' + verdictOf(mut.records, 'G6-5') + ' :: ' + detailOf(mut.records, 'G6-5')
    );
    for (const marker of ['不得残留', '示例', '引文', '冲突', '矛盾']) {
      const withMarker = g65Probe(H030 + '| v1.13 | x | ' + marker + '：见 §7.9 的说明 | y |\n');
      const withoutMarker = g65Probe(H030 + '| v1.13 | x | 见 §7.9 的说明 | y |\n');
      check(
        'T22 exclusion marker `' + marker + '` suppresses the finding, and dropping it restores the red',
        withMarker.verdict === 'PASS' &&
          withMarker.findings === 0 &&
          withoutMarker.verdict === 'FAIL' &&
          withoutMarker.findings === 1,
        'with=' + withMarker.verdict + '/' + withMarker.findings + ' without=' + withoutMarker.verdict + '/' + withoutMarker.findings
      );
    }
  }

  // ---- T23: the whitelist escape hatch (G6-5 reports through the shared `emit`).
  {
    const v = FIXTURES['g6-5-dangling-ref'].virtual;
    const r = runSubset(
      makeCtx(['g6-5-dangling-ref'], {
        whitelist: [
          { match: '§7.9', file: v, reason: 'T23 in-memory registration: external-document section number (probe only)' },
        ],
      }),
      ALL_SUBCHECKS
    );
    check(
      'T23 an in-memory whitelist entry exempts the dangling reference (PASS + exactly one SKIP)',
      verdictOf(r.records, 'G6-5') === 'PASS' &&
        r.records.filter((x) => x.id === 'G6-5' && x.verdict === 'SKIP').length === 1,
      'verdict=' + verdictOf(r.records, 'G6-5') + ' skips=' + r.records.filter((x) => x.id === 'G6-5' && x.verdict === 'SKIP').length
    );
    const none = runSubset(makeCtx(['g6-5-dangling-ref']), ALL_SUBCHECKS);
    check(
      'T23 the exemption is load-bearing: the same fixture without the entry stays red',
      verdictOf(none.records, 'G6-5') === 'FAIL',
      'verdict=' + verdictOf(none.records, 'G6-5')
    );
    const preloaded = decodeBuffer(fs.readFileSync(path.join(__dirname, 'g6-whitelist.txt')))
      .split('\n')
      .filter((l) => l.trim() && l.trim()[0] !== '#');
    check(
      'T23 no entry was preloaded into tools/gates/g6-whitelist.txt (the exemption above is in-memory only)',
      preloaded.length === 0,
      'entries=' + JSON.stringify(preloaded)
    );
  }

  // ---- T24: a §7.9 reference OUTSIDE every target region is not judged at all.
  {
    const r = runSubset(makeCtx(['g6-5-outside']), ALL_SUBCHECKS);
    const d = detailOf(r.records, 'G6-5');
    check(
      'T24 the out-of-region §7.9 line yields no finding: 6 lines scanned, 0 references counted',
      verdictOf(r.records, 'G6-5') === 'PASS' && r.results['G6-5'].findings.length === 0 && /scanned 6, refs 0/.test(d),
      d
    );
    const mut = runSubset(
      makeCtx(['g6-5-outside'], {
        mutations: [{ key: 'g6-5-outside', op: 'dropLineContaining', needle: '## 9. 其他事项' }],
      }),
      ALL_SUBCHECKS
    );
    check(
      'T24 boundary mutation (drop the closing heading) extends the region onto the §7.9 line and turns G6-5 red',
      verdictOf(mut.records, 'G6-5') === 'FAIL' && /§7\.9 unresolved/.test(detailOf(mut.records, 'G6-5')),
      'verdict=' + verdictOf(mut.records, 'G6-5') + ' :: ' + detailOf(mut.records, 'G6-5')
    );
  }

  // ---- T25: mutation ② (drop the bold line-leading label collection) => §1.7.1 goes red.
  {
    const pre = runIn(G6, makeCtx(['g6-5-legal-refs']), ['G6-5']);
    check(
      'T25 precondition: the legal fixture is green BEFORE the mutation',
      verdictOf(pre.records, 'G6-5') === 'PASS',
      'verdict=' + verdictOf(pre.records, 'G6-5')
    );
    const mut = loadMutatedG6(
      BOLD_LABEL_COLLECTOR,
      '    // mutation: bold-label collection removed\n',
      'labelsFromLines'
    );
    check(
      'T25 mutation ② applied: the patch text matched g6.js (a stale patch would weaken the suite silently)',
      mut.applied === true,
      'applied=' + mut.applied
    );
    const r = runIn(mut.exports, makeCtx(['g6-5-legal-refs']), ['G6-5']);
    const d = detailOf(r.records, 'G6-5');
    check(
      'T25 mutation ②: without the bold-label collector the §1.7.1 reference dangles and G6-5 turns red',
      verdictOf(r.records, 'G6-5') === 'FAIL' && r.results['G6-5'].findings.length === 1 && /§1\.7\.1 unresolved/.test(d),
      'verdict=' + verdictOf(r.records, 'G6-5') + ' findings=' + r.results['G6-5'].findings.length + ' :: ' + d
    );
    check(
      'T25 the same mutation leaves the heading-derived labels intact (§7.5 / §7.2 still resolve)',
      !/§7\.5 unresolved/.test(d) && !/§7\.2 unresolved/.test(d),
      d
    );
    check(
      'T25 restore: g6.js is byte-identical after the mutation window (no disk residue)',
      mut.identical === true,
      'identical=' + mut.identical
    );
    const after = runIn(G6, makeCtx(['g6-5-legal-refs']), ['G6-5']);
    check(
      'T25 restore: the cached criterion module is unmutated, the legal fixture is green again',
      verdictOf(after.records, 'G6-5') === 'PASS',
      'verdict=' + verdictOf(after.records, 'G6-5')
    );
  }

  // ---- T26: G6-6 closed-set legal rows plus the region/row-shape boundaries.
  {
    const r = runSubset(makeCtx(['g6-6-legal-status']), ALL_SUBCHECKS);
    check(
      'T26 all six CN closed-set words pass, including the `**已处置**（v1.1）` parenthetical shape',
      verdictOf(r.records, 'G6-6') === 'PASS' &&
        r.results['G6-6'].findings.length === 0 &&
        /scanned 6/.test(detailOf(r.records, 'G6-6')),
      'verdict=' + verdictOf(r.records, 'G6-6') + ' :: ' + detailOf(r.records, 'G6-6')
    );
    const gi = G6.internals;
    check(
      'T26 the CN/EN closed sets are exactly the six documented words',
      JSON.stringify(gi.LEDGER_STATUS_SETS.cn) === JSON.stringify(['观察中', '待办', '待议', '已处置', '已裁决', '已登记']) &&
        JSON.stringify(gi.LEDGER_STATUS_SETS.en) ===
          JSON.stringify(['Observing', 'To do', 'To be discussed', 'Resolved', 'Ruling', 'Registered']),
      JSON.stringify(gi.LEDGER_STATUS_SETS)
    );
    check(
      'T26 firstStatusWord accepts `词`, `词（括注）`, `**词**（括注）` and rejects a legacy value',
      gi.firstStatusWord('观察中', gi.LEDGER_STATUS_SETS.cn) === '观察中' &&
        gi.firstStatusWord('观察中（当期）', gi.LEDGER_STATUS_SETS.cn) === '观察中' &&
        gi.firstStatusWord('**已处置**（v1.1）', gi.LEDGER_STATUS_SETS.cn) === '已处置' &&
        gi.firstStatusWord('**下一片必做**（…）', gi.LEDGER_STATUS_SETS.cn) === null,
      JSON.stringify([
        gi.firstStatusWord('观察中', gi.LEDGER_STATUS_SETS.cn),
        gi.firstStatusWord('观察中（当期）', gi.LEDGER_STATUS_SETS.cn),
        gi.firstStatusWord('**已处置**（v1.1）', gi.LEDGER_STATUS_SETS.cn),
        gi.firstStatusWord('**下一片必做**（…）', gi.LEDGER_STATUS_SETS.cn),
      ])
    );
    check(
      'T26 rowCellsOf splits on unescaped pipes and drops the two outer cells',
      JSON.stringify(gi.rowCellsOf('| OB-1 | a \\| b | 观察中 |')) === JSON.stringify([' OB-1 ', ' a \\| b ', ' 观察中 ']),
      JSON.stringify(gi.rowCellsOf('| OB-1 | a \\| b | 观察中 |'))
    );
    check(
      'T26 ledgerRegionRange = [§12.4 heading, next ^#{2,4} heading)',
      JSON.stringify(gi.ledgerRegionRange(['x', '### 12.4 台账', '| a |', '### 12.5 缺口'])) === JSON.stringify([1, 3]),
      JSON.stringify(gi.ledgerRegionRange(['x', '### 12.4 台账', '| a |', '### 12.5 缺口']))
    );

    const shared = '| OB-1 | d | x | 下一片必做 |\n\n';
    const above = g66Probe('docs/t027/probe-g6-6-above.md', LANG_TAG_ZH + shared + H124 + '| OB-2 | d | x | 观察中 |\n');
    check(
      'T26 a ledger-shaped row ABOVE the §12.4 heading is out of region and not judged',
      above.verdict === 'PASS' && above.findings === 0,
      'verdict=' + above.verdict + ' findings=' + above.findings
    );
    const nonOb = g66Probe('docs/t027/probe-g6-6-nonob.md', LANG_TAG_ZH + H124 + '| X-1 | d | x | 下一片必做 |\n');
    check(
      'T26 a non-OB table row inside §12.4 is not judged (LEDGER_ROW_RE)',
      nonOb.verdict === 'PASS' && nonOb.findings === 0,
      'verdict=' + nonOb.verdict + ' findings=' + nonOb.findings
    );
    const noRegion = g66Probe('docs/t027/probe-g6-6-noregion.md', LANG_TAG_ZH + '| OB-1 | d | x | 下一片必做 |\n');
    check(
      'T26 a ledger row in a file without a §12.4 heading is not judged (no target region)',
      noRegion.verdict === 'PASS' && noRegion.findings === 0,
      'verdict=' + noRegion.verdict + ' findings=' + noRegion.findings
    );
  }

  // ---- T27: G6-6 legacy status words (the OB-38 failure class) + reverse mutation.
  {
    const r = runSubset(makeCtx(['g6-6-legacy-status']), ALL_SUBCHECKS);
    const d = detailOf(r.records, 'G6-6');
    check(
      'T27 G6-6 FAILs `**下一片必做**` and `**已落地**` with exactly two findings',
      verdictOf(r.records, 'G6-6') === 'FAIL' && r.results['G6-6'].findings.length === 2,
      'verdict=' + verdictOf(r.records, 'G6-6') + ' findings=' + r.results['G6-6'].findings.length + ' :: ' + d
    );
    check(
      'T27 both offending cells are named, and the legal control row (已登记) is NOT reported',
      /下一片必做/.test(d) && /已落地/.test(d) && !/:: 已登记/.test(d),
      d
    );
    const fixed = runSubset(
      makeCtx(['g6-6-legacy-status'], {
        mutations: [
          { key: 'g6-6-legacy-status', op: 'replace', from: '**下一片必做**', to: '**待办**' },
          { key: 'g6-6-legacy-status', op: 'replace', from: '**已落地**', to: '**已处置**' },
        ],
      }),
      ALL_SUBCHECKS
    );
    check(
      'T27 reverse mutation (both legacy words -> closed-set words) clears G6-6',
      verdictOf(fixed.records, 'G6-6') === 'PASS' && fixed.results['G6-6'].findings.length === 0,
      'verdict=' + verdictOf(fixed.records, 'G6-6')
    );
  }

  // ---- T28: mutation ③ (drop 观察中 from the CN closed set) + the `_EN` word-table switch.
  {
    const mut = loadMutatedG6(CN_FIRST_STATUS_WORD, '  cn: [', 'LEDGER_STATUS_SETS.cn');
    check('T28 mutation ③ applied: the patch text matched g6.js', mut.applied === true, 'applied=' + mut.applied);
    check(
      'T28 the mutated CN closed set has five words and no 观察中',
      mut.exports.internals.LEDGER_STATUS_SETS.cn.indexOf('观察中') < 0 &&
        mut.exports.internals.LEDGER_STATUS_SETS.cn.length === 5,
      JSON.stringify(mut.exports.internals.LEDGER_STATUS_SETS.cn)
    );
    const r = runIn(mut.exports, makeCtx(['g6-6-legal-status']), ['G6-6']);
    const d = detailOf(r.records, 'G6-6');
    check(
      'T28 mutation ③: the 观察中 row alone turns red; the other five closed-set rows stay green',
      verdictOf(r.records, 'G6-6') === 'FAIL' &&
        r.results['G6-6'].findings.length === 1 &&
        /:: 观察中(?: |$)/.test(d),
      'verdict=' + verdictOf(r.records, 'G6-6') + ' findings=' + r.results['G6-6'].findings.length + ' :: ' + d
    );
    check(
      'T28 restore: g6.js is byte-identical and the cached module still carries 观察中',
      mut.identical === true && G6.internals.LEDGER_STATUS_SETS.cn.indexOf('观察中') >= 0,
      'identical=' + mut.identical + ' cached=' + JSON.stringify(G6.internals.LEDGER_STATUS_SETS.cn)
    );

    const en = runSubset(makeCtx(['g6-6-en-status']), ALL_SUBCHECKS);
    check(
      'T28 the `_EN` fixture selects the EN word table: all six EN words pass',
      verdictOf(en.records, 'G6-6') === 'PASS' &&
        en.results['G6-6'].findings.length === 0 &&
        /scanned 6/.test(detailOf(en.records, 'G6-6')),
      'verdict=' + verdictOf(en.records, 'G6-6') + ' :: ' + detailOf(en.records, 'G6-6')
    );
    const row = '| OB-1 | d | x | ';
    const cnName = g66Probe('docs/t027/probe-g6-6-cn.md', LANG_TAG_ZH + H124 + row + '**Observing** |\n');
    const enName = g66Probe('docs/t027/probe-g6-6_EN.md', LANG_TAG_EN + H124 + row + '**Observing** |\n');
    const cnWordInEn = g66Probe('docs/t027/probe-g6-6-mix_EN.md', LANG_TAG_EN + H124 + row + '观察中 |\n');
    check(
      'T28 the `_EN` word-table switch is load-bearing: EN word fails under a CN name, passes under `_EN`, CN word fails under `_EN`',
      cnName.verdict === 'FAIL' && enName.verdict === 'PASS' && cnWordInEn.verdict === 'FAIL',
      JSON.stringify({ cnName: cnName.verdict, enName: enName.verdict, cnWordInEn: cnWordInEn.verdict })
    );
  }

  // ---- T28b: OB-47 - the word table follows the DECLARED language, not the file name.
  {
    const gi = G6.internals;
    check(
      'T28b OB-47 declaredLang reads the header tag and agrees with the name (zh -> CN table, en -> EN table)',
      gi.declaredLang(['`lang:zh`', 'x'], 'docs/t027/a.md') === 'cn' &&
        gi.declaredLang(['`lang:en`', 'x'], 'docs/t027/a_EN.md') === 'en',
      JSON.stringify([
        gi.declaredLang(['`lang:zh`', 'x'], 'docs/t027/a.md'),
        gi.declaredLang(['`lang:en`', 'x'], 'docs/t027/a_EN.md'),
      ])
    );
    const g66Err = (p, t) => {
      try {
        g66Probe(p, t);
        return null;
      } catch (e) {
        return e;
      }
    };
    const row1 = H124 + '| OB-1 | d | x | 观察中 |\n';
    const missing = g66Err('docs/t027/probe-g6-6-notag.md', row1);
    check(
      'T28b OB-47 fail-closed: no declared language tag raises UsageError instead of defaulting to CN',
      !!missing && missing instanceof UsageError && /language tag missing/.test(missing.message),
      'err=' + (missing ? missing.message : 'NO ERROR')
    );
    const unknown = g66Err('docs/t027/probe-g6-6-third.md', '`lang:fr`\n' + row1);
    check(
      'T28b OB-47 fail-closed: a third language (`lang:fr`) raises UsageError instead of being judged as CN',
      !!unknown && unknown instanceof UsageError && /unknown language tag/.test(unknown.message),
      'err=' + (unknown ? unknown.message : 'NO ERROR')
    );
    const prefixed = g66Err('docs/t027/probe-g6-6-prefixed.md', '`lang:zh-cn`\n' + row1);
    check(
      'T28b OB-47 fail-closed: a PREFIX form (`lang:zh-cn`) raises UsageError instead of counting as zh (7 r1 High-2)',
      !!prefixed && prefixed instanceof UsageError && /unknown language tag/.test(prefixed.message),
      'err=' + (prefixed ? prefixed.message : 'NO ERROR')
    );
    const prefixedEn = g66Err('docs/t027/probe-g6-6-prefixed_EN.md', '`lang:en-us`\n' + row1);
    check(
      'T28b OB-47 fail-closed: the same holds for `lang:en-us` on the `_EN` side',
      !!prefixedEn && prefixedEn instanceof UsageError && /unknown language tag/.test(prefixedEn.message),
      'err=' + (prefixedEn ? prefixedEn.message : 'NO ERROR')
    );
    // 7 r2 Medium: a legal tag must NOT shield an illegal one in the same header.
    const coexist = g66Err('docs/t027/probe-g6-6-coexist.md', LANG_TAG_ZH + '`lang:zh-cn`\n' + row1);
    check(
      'T28b OB-91 fail-closed: a legal tag plus an illegal one (`lang:zh` + `lang:zh-cn`) raises UsageError (7 r2 Medium)',
      !!coexist && coexist instanceof UsageError && /unknown language tag/.test(coexist.message),
      'err=' + (coexist ? coexist.message : 'NO ERROR')
    );
    const coexistEn = g66Err('docs/t027/probe-g6-6-coexist_EN.md', LANG_TAG_EN + '`lang:en-us`\n' + row1);
    check(
      'T28b OB-91 fail-closed: the same coexistence rule holds on the `_EN` side (`lang:en` + `lang:en-us`)',
      !!coexistEn && coexistEn instanceof UsageError && /unknown language tag/.test(coexistEn.message),
      'err=' + (coexistEn ? coexistEn.message : 'NO ERROR')
    );
    const disagree = g66Err('docs/t027/probe-g6-6-mismatch_EN.md', LANG_TAG_ZH + row1);
    check(
      'T28b OB-47 fail-closed: a renamed file (`_EN.md` keeping `lang:zh`) raises UsageError instead of switching the table',
      !!disagree && disagree instanceof UsageError && /disagrees with the file name/.test(disagree.message),
      'err=' + (disagree ? disagree.message : 'NO ERROR')
    );
    const conflict = g66Err('docs/t027/probe-g6-6-conflict.md', LANG_TAG_ZH + LANG_TAG_EN + row1);
    check(
      'T28b OB-47 fail-closed: two conflicting declarations raise UsageError',
      !!conflict && conflict instanceof UsageError && /conflicting language tags/.test(conflict.message),
      'err=' + (conflict ? conflict.message : 'NO ERROR')
    );
    const late = g66Err('docs/t027/probe-g6-6-late.md', 'x\n'.repeat(20) + LANG_TAG_ZH + row1);
    check(
      'T28b OB-47 the header window is bounded: a tag below it is not a declaration',
      !!late && late instanceof UsageError && /language tag missing/.test(late.message),
      'err=' + (late ? late.message : 'NO ERROR')
    );
    const zhOk = g66Probe('docs/t027/probe-g6-6-tag-zh.md', LANG_TAG_ZH + row1);
    const enOk = g66Probe(
      'docs/t027/probe-g6-6-tag-en_EN.md',
      LANG_TAG_EN + H124 + '| OB-1 | d | x | Observing |\n'
    );
    check(
      'T28b OB-47 positive control: a compliant declaration is never rejected on either side',
      zhOk.verdict === 'PASS' && zhOk.findings === 0 && enOk.verdict === 'PASS' && enOk.findings === 0,
      JSON.stringify({ zh: zhOk.verdict, en: enOk.verdict, enFindings: enOk.findings })
    );
    // The declaration is a premise only where a word table is actually needed: an unrelated
    // document may own a §12.4 heading (the RFC does) and has no ledger rows to judge.
    const foreign = g66Err('docs/RFC-proofrail-unattended-ai-engineering-product.md', H124 + '| a | b | c |\n');
    check(
      'T28b OB-47 scope: a §12.4-shaped heading with no ledger row is skipped, not forced to declare (the RFC case)',
      foreign === null,
      'err=' + (foreign ? foreign.message : 'none (skipped)')
    );
    const foreignRow = g66Err(
      'docs/RFC-proofrail-unattended-ai-engineering-product.md',
      H124 + '| OB-1 | d | x | 观察中 |\n'
    );
    check(
      'T28b OB-47 scope: the same foreign file carrying a real ledger row is judged, so it must declare (fail closed)',
      !!foreignRow && foreignRow instanceof UsageError && /language tag missing/.test(foreignRow.message),
      'err=' + (foreignRow ? foreignRow.message : 'NO ERROR')
    );
  }

  // ---- T28c: OB-73 - the sixth mirror shape (whole-file backtick count).
  {
    const cnOk = '# CN\n\nshape `a` and `b`\n';
    const enOk = '# EN\n\nshape `a` and `b`\n';
    const enDrift = '# EN\n\nshape `a` and `b` and `c`\n';
    const clean = g3aProbe(cnOk, enOk);
    check(
      'T28c OB-73 positive control: equal backtick counts leave G3(a.2) silent and the aggregate green',
      clean.a2 === 'ABSENT' && clean.a === 'PASS' && /"backticks":true/.test(clean.detail),
      'a2=' + clean.a2 + ' a=' + clean.a + ' :: ' + clean.detail
    );
    const drifted = g3aProbe(cnOk, enDrift);
    check(
      'T28c OB-73 the sixth shape is load-bearing: one extra backtick on the `_EN` side turns G3(a.2) red',
      drifted.a2 === 'FAIL' && /"backticks":false/.test(drifted.a2detail),
      'a2=' + drifted.a2 + ' :: ' + drifted.a2detail
    );
    const mut = loadMutatedModule(G3A_SOURCE, G3A_BACKTICK_SHAPE, '', 'ob73-backticks');
    check(
      'T28c OB-73 mutation applied: the sixth-shape line matched g3a.js (a stale patch would weaken the suite silently)',
      mut.applied === true,
      'applied=' + mut.applied
    );
    const blind = g3aProbe(cnOk, enDrift, mut.exports);
    check(
      'T28c OB-73 load-bearing proof: with the sixth shape patched out the SAME drift passes (the shape, not the pair, is what catches it)',
      blind.a2 === 'ABSENT',
      'a2=' + blind.a2 + ' :: ' + blind.detail
    );
    check(
      'T28c restore: g3a.js is byte-identical after the mutation window and the cached module still catches the drift',
      mut.identical === true && g3aProbe(cnOk, enDrift).a2 === 'FAIL',
      'identical=' + mut.identical
    );
    const root = selftestRepoRoot();
    const real = g3aProbe(
      decodeBuffer(fs.readFileSync(path.join(root, 'docs', 'DELIVERY_DIRECTIVE.md'))),
      decodeBuffer(fs.readFileSync(path.join(root, 'docs', 'DELIVERY_DIRECTIVE_EN.md')))
    );
    check(
      'T28c OB-73 the live directive pair satisfies all six shapes (real whole-file files)',
      real.a2 === 'ABSENT' &&
        /"lines":true/.test(real.detail) &&
        /"head":true/.test(real.detail) &&
        /"bold":true/.test(real.detail) &&
        /"bars":true/.test(real.detail) &&
        /"blank":true/.test(real.detail) &&
        /"backticks":true/.test(real.detail),
      'a2=' + real.a2 + ' :: ' + real.detail
    );
  }

  // ---- T29-T37: G5-b closed set (slice DIRECTIVE-MODEL-LISTS, v1.18) ----------------
  {
    const legal = g5bProbe('g5b-closed-set-legal');
    check(
      'T29 G5-b passes a model value that is a closed-set member',
      legal.verdict === 'PASS' && legal.findings === 0 && /checked 1/.test(legal.detail),
      'verdict=' + legal.verdict + ' findings=' + legal.findings + ' :: ' + legal.detail
    );

    const nokey = g5bProbe('g5b-legal-nokey');
    check(
      'T30 G5-b passes a role file that omits the model key (section 2.6 shape)',
      nokey.verdict === 'PASS' && nokey.findings === 0,
      'verdict=' + nokey.verdict + ' findings=' + nokey.findings
    );

    const kimi = g5bProbe('g5b-illegal-kimi');
    check(
      'T31 G5-b fails the one remaining blacklist member (kimi-k3 is not in the set)',
      kimi.verdict === 'FAIL' && kimi.findings === 1 && /model=kimi-k3/.test(kimi.detail),
      'verdict=' + kimi.verdict + ' findings=' + kimi.findings + ' :: ' + kimi.detail
    );

    const cs = g5bProbe('g5b-illegal-case');
    check(
      'T32 G5-b comparison is case-sensitive: the right model in the wrong case fails',
      cs.verdict === 'FAIL' && cs.findings === 1 && /model=GPT-5\.3-CODEX/.test(cs.detail),
      'verdict=' + cs.verdict + ' findings=' + cs.findings + ' :: ' + cs.detail
    );

    const quoted = g5bProbe('g5b-illegal-quoted');
    check(
      'T33 G5-b comparison is verbatim: a quoted set member still fails',
      quoted.verdict === 'FAIL' && quoted.findings === 1,
      'verdict=' + quoted.verdict + ' findings=' + quoted.findings + ' :: ' + quoted.detail
    );

    const multi = g5bProbe('g5b-illegal-multi');
    check(
      'T34 G5-b collects EVERY model key: a legal first key does not hide an illegal second one',
      multi.verdict === 'FAIL' && multi.findings === 1 && /model=GPT-5\.6 Luna/.test(multi.detail),
      'verdict=' + multi.verdict + ' findings=' + multi.findings + ' :: ' + multi.detail
    );

    const legacy = g5bProbe('g5b-illegal-legacy');
    check(
      'T35 G5-b fails a former blacklist value that is not a closed-set member',
      legacy.verdict === 'FAIL' && legacy.findings === 1 && /model=gpt-5\.4/.test(legacy.detail),
      'verdict=' + legacy.verdict + ' findings=' + legacy.findings + ' :: ' + legacy.detail
    );

    const empty = g5bProbe('g5b-empty-value');
    const emptyG5a = g5aEmptyProbe('g5b-empty-value');
    check(
      'T36 empty model value is G5-a 2 s finding and not G5-b s: G5-b passes while G5-a(2) fails',
      empty.verdict === 'PASS' && empty.findings === 0 && emptyG5a.second === 'FAIL' && emptyG5a.first === 'PASS',
      JSON.stringify({ g5b: empty.verdict, g5a1: emptyG5a.first, g5a2: emptyG5a.second, detail: emptyG5a.detail })
    );

    const mut = loadMutatedG5b(G5B_FIRST_MEMBER, G5B_FIRST_MEMBER + "  'gpt-5.4',\n", 'relax-set');
    check(
      'T37 the closed set is load-bearing: adding gpt-5.4 to the set flips that fixture to PASS',
      mut.applied === true && g5bProbeWith(mut.exports, 'g5b-illegal-legacy').verdict === 'PASS',
      'applied=' + mut.applied + ' patched_verdict=' + g5bProbeWith(mut.exports, 'g5b-illegal-legacy').verdict
    );
    check(
      'T37 restore: g5b.js is byte-identical and the cached module still fails gpt-5.4',
      mut.identical === true && g5bProbe('g5b-illegal-legacy').verdict === 'FAIL',
      'identical=' + mut.identical + ' cached=' + g5bProbe('g5b-illegal-legacy').verdict
    );
  }

  // ---- T38-T40: G5-b boundary fixtures raised by the 5 pre-review (F5) --------------
  {
    const bodyOnly = g5bProbe('g5b-body-only');
    check(
      'T38 G5-b parses the frontmatter block only: a model key in the body is not judged',
      bodyOnly.verdict === 'PASS' && bodyOnly.findings === 0,
      'verdict=' + bodyOnly.verdict + ' findings=' + bodyOnly.findings + ' :: ' + bodyOnly.detail
    );

    const trailing = g5bProbe('g5b-legal-trailing-space');
    check(
      'T39 G5-b trims both ends: a legal value with a trailing space still passes',
      trailing.verdict === 'PASS' && trailing.findings === 0,
      'verdict=' + trailing.verdict + ' findings=' + trailing.findings + ' :: ' + trailing.detail
    );

    const comment = g5bProbe('g5b-illegal-inline-comment');
    check(
      'T40 G5-b is verbatim: a legal value followed by an inline comment fails',
      comment.verdict === 'FAIL' && comment.findings === 1 && comment.detail.includes('model=gpt-5.3-codex # keep'),
      'verdict=' + comment.verdict + ' findings=' + comment.findings + ' :: ' + comment.detail
    );
  }

  // ---- T41-T42: the two members this slice added are load-bearing (7 round-one M4) ----
  {
    const sol = g5bProbe('g5b-closed-set-legal-sol');
    const luna = g5bProbe('g5b-closed-set-legal-luna');
    check(
      'T41 G5-b accepts each member this slice added (deep tier and parallel alternative)',
      sol.verdict === 'PASS' && sol.findings === 0 && luna.verdict === 'PASS' && luna.findings === 0,
      JSON.stringify({ sol: sol.verdict, luna: luna.verdict, solDetail: sol.detail, lunaDetail: luna.detail })
    );

    const drop = loadMutatedG5b(G5B_LUNA_MEMBER, '', 'drop-luna-member');
    check(
      'T42 the added member is load-bearing: dropping gpt-6-luna from the set makes that fixture fail',
      drop.applied === true && g5bProbeWith(drop.exports, 'g5b-closed-set-legal-luna').verdict === 'FAIL',
      'applied=' + drop.applied + ' patched_verdict=' + g5bProbeWith(drop.exports, 'g5b-closed-set-legal-luna').verdict
    );
    check(
      'T42 restore: g5b.js is byte-identical and the cached module still accepts gpt-6-luna',
      drop.identical === true && g5bProbe('g5b-closed-set-legal-luna').verdict === 'PASS',
      'identical=' + drop.identical + ' cached=' + g5bProbe('g5b-closed-set-legal-luna').verdict
    );

    // P81 DIRECTIVE-MODEL-UPGRADE: the stage-6 carrier and the stage-7 deep-tier model
    // were swapped wholesale, so both new members must be accepted and both retired
    // identifiers must be rejected by the same criterion body.
    const mai = g5bProbe('g5b-closed-set-legal-mai');
    check(
      'T131a G5-b accepts the stage-6 member after the P81 rename (mai-code-2-flash)',
      mai.verdict === 'PASS' && mai.findings === 0,
      JSON.stringify({ verdict: mai.verdict, findings: mai.findings, detail: mai.detail })
    );

    const retiredSol = g5bProbe('g5b-illegal-retired-sol');
    check(
      'T131b the retired deep-tier identifier is rejected (gpt-6.1-sol is outside the closed set)',
      retiredSol.verdict === 'FAIL' && retiredSol.findings === 1 && retiredSol.detail.includes('model=gpt-6.1-sol'),
      'verdict=' + retiredSol.verdict + ' findings=' + retiredSol.findings + ' :: ' + retiredSol.detail
    );

    const retiredMai = g5bProbe('g5b-illegal-retired-mai');
    check(
      'T131c the retired stage-6 identifier is rejected (mai-code-1.1-flash is outside the closed set)',
      retiredMai.verdict === 'FAIL' && retiredMai.findings === 1 && retiredMai.detail.includes('model=mai-code-1.1-flash'),
      'verdict=' + retiredMai.verdict + ' findings=' + retiredMai.findings + ' :: ' + retiredMai.detail
    );
  }

  // ---- T132a-T132c: the three gemini-4-* members appended to the section 2.2 modelId
  // closed set by slice P87 (DIRECTIVE-REVIEW-MODEL-POLICY). The positives prove each
  // member is inside the set, the negative proves the neighbouring-but-unlisted
  // `gemini-4-pro` is outside it, and the mutation proves the new members are
  // load-bearing rather than decorative entries.
  {
    const neon = g5bProbe('g5b-closed-set-legal-neon');
    const carbon = g5bProbe('g5b-closed-set-legal-carbon');
    const hydrogen = g5bProbe('g5b-closed-set-legal-hydrogen');
    check(
      'T132a G5-b accepts all three gemini-4-* members added by P87 (neon, carbon, hydrogen)',
      neon.verdict === 'PASS' && neon.findings === 0 &&
        carbon.verdict === 'PASS' && carbon.findings === 0 &&
        hydrogen.verdict === 'PASS' && hydrogen.findings === 0,
      JSON.stringify({ neon: neon.verdict, carbon: carbon.verdict, hydrogen: hydrogen.verdict, neonDetail: neon.detail, carbonDetail: carbon.detail, hydrogenDetail: hydrogen.detail })
    );

    const unknown = g5bProbe('g5b-illegal-gemini-unknown');
    check(
      'T132b G5-b rejects gemini-4-pro: a neighbouring identifier outside the closed set fails',
      unknown.verdict === 'FAIL' && unknown.findings === 1 && unknown.detail.includes('model=gemini-4-pro'),
      'verdict=' + unknown.verdict + ' findings=' + unknown.findings + ' :: ' + unknown.detail
    );

    const dropCarbon = loadMutatedG5b(G5B_CARBON_MEMBER, '', 'drop-gemini-carbon-member');
    check(
      'T132c the gemini-4-carbon member is load-bearing: dropping it from the set makes that fixture fail',
      dropCarbon.applied === true && g5bProbeWith(dropCarbon.exports, 'g5b-closed-set-legal-carbon').verdict === 'FAIL',
      'applied=' + dropCarbon.applied + ' patched_verdict=' + g5bProbeWith(dropCarbon.exports, 'g5b-closed-set-legal-carbon').verdict
    );
    check(
      'T132c restore: g5b.js is byte-identical and the cached module still accepts gemini-4-carbon',
      dropCarbon.identical === true && g5bProbe('g5b-closed-set-legal-carbon').verdict === 'PASS',
      'identical=' + dropCarbon.identical + ' cached=' + g5bProbe('g5b-closed-set-legal-carbon').verdict
    );
  }

  // ---- T43-T49: G8 frozen-evidence-pack self-consistency + the 6.3 scope exclusion
  // (slice DIRECTIVE-EVIDENCE-SCOPE, v1.24). Each assertion ties a verdict to a named
  // reason token, so a FAIL is meaningful and a PASS is not vacuous.
  {
    const FORMS = 'tools/gates/evidence-forms.txt';
    const REG_PATH = 'docs/validation/evidence/fixture-g8-a-registered.md';

    // T43: G8-a shape guard - three allowed forms plus the stray-root abuse.
    const member = g8Probe('G8-a', ['g8-a-member']);
    // `info === false` is load-bearing: without it a vacuous INFO (no evidence path in
    // the change set) would satisfy `verdict === 'PASS' && findings === 0` even though
    // the path was never judged at all.
    check('T43 G8-a accepts a pack member (nearest ancestor carries MANIFEST + SHA256SUMS)',
      member.verdict === 'PASS' && member.findings === 0 && member.info === false,
      'verdict=' + member.verdict + ' findings=' + member.findings + ' info=' + member.info);
    const freedom = g8Probe('G8-a', ['g8-a-freedom-list']);
    check('T43 G8-a accepts a root-level *-freedom-list.md',
      freedom.verdict === 'PASS' && freedom.findings === 0 && freedom.info === false,
      'verdict=' + freedom.verdict + ' findings=' + freedom.findings + ' info=' + freedom.info);
    const registered = g8Probe('G8-a', ['g8-a-registered'], {
      whitelists: { [FORMS]: [{ match: REG_PATH, file: REG_PATH, reason: 'T43 probe: verbatim registration' }] },
    });
    check('T43 G8-a accepts a path registered verbatim in evidence-forms.txt',
      registered.verdict === 'PASS' && registered.findings === 0 && registered.info === false,
      'verdict=' + registered.verdict + ' findings=' + registered.findings + ' info=' + registered.info + ' :: ' + registered.details);
    const unreg = g8Probe('G8-a', ['g8-a-registered']);
    check('T43 the registration is load-bearing: without it the same path fails',
      unreg.verdict === 'FAIL' && unreg.findings === 1 && /not registered/.test(unreg.details),
      'verdict=' + unreg.verdict + ' :: ' + unreg.details);
    const stray = g8Probe('G8-a', ['g8-a-stray-root']);
    check('T43 G8-a FAILs a stray root-level path with a `not a pack member` reason token',
      stray.verdict === 'FAIL' && /not a pack member/.test(stray.details),
      'verdict=' + stray.verdict + ' :: ' + stray.details);
    const subReg = g8Probe('G8-a', ['g8-a-stray-root'], {
      whitelists: {
        [FORMS]: [
          {
            match: 'fixture-g8-a-stray-root',
            file: 'docs/validation/evidence/fixture-g8-a-stray-root.md',
            reason: 'T43 probe: substring match must not register',
          },
        ],
      },
    });
    // Strengthened: a bare FAIL could be produced by ANY unrelated finding. Require the
    // exact `not a pack member` reason (the only cause here) and exactly one finding, so
    // a criterion that started rejecting every path could not satisfy this by accident.
    check('T43 a SUBSTRING match does not register (entry.match must EQUAL the path)',
      subReg.verdict === 'FAIL' && subReg.findings === 1 && /not a pack member/.test(subReg.details),
      'verdict=' + subReg.verdict + ' findings=' + subReg.findings + ' :: ' + subReg.details);
    let formsErr = null;
    try {
      g8Probe('G8-a', ['g8-ok-pack'], { whitelistText: { [FORMS]: 'a\tb\n' } });
    } catch (e) {
      formsErr = e;
    }
    check('T43 a registration row with 2 fields is a UsageError (exit 2, never a silent pass)',
      formsErr instanceof UsageError && /3 TAB-separated/.test(formsErr.message),
      'err=' + (formsErr ? formsErr.message : 'NO ERROR (fail-open)'));
    let dupErr = null;
    try {
      g8Probe('G8-a', ['g8-ok-pack'], { whitelistText: { [FORMS]: 'p\tp\tr1\np\tp\tr2\n' } });
    } catch (e) {
      dupErr = e;
    }
    check('T43 a duplicate registration for the same path is a UsageError',
      dupErr instanceof UsageError && /duplicate/.test(dupErr.message),
      'err=' + (dupErr ? dupErr.message : 'NO ERROR (fail-open)'));

    // T44: G8-b pack self-consistency.
    const okPack = g8Probe('G8-b', ['g8-ok-pack']);
    check('T44 G8-b accepts a fully self-consistent pack (runtime-computed hashes)',
      okPack.verdict === 'PASS' && okPack.findings === 0 && okPack.info === false,
      'verdict=' + okPack.verdict + ' info=' + okPack.info + ' :: ' + okPack.details);
    const missingList = g8Probe('G8-b', ['g8-b-missing-list']);
    check('T44 G8-b FAILs a pack without the 归档条目清单 section (token `missing`, names the pack)',
      missingList.verdict === 'FAIL' && missingList.findings === 2 &&
        /fixture-g8-b-missing-list/.test(missingList.details) &&
        /missing `## 归档条目清单` section/.test(missingList.details) &&
        /not listed in `## 归档条目清单`/.test(missingList.details),
      'verdict=' + missingList.verdict + ' findings=' + missingList.findings + ' :: ' + missingList.details);
    const unlisted = g8Probe('G8-b', ['g8-b-unlisted-payload']);
    check('T44 G8-b FAILs an unlisted pack-root payload (token `not listed`, names the file in both lists)',
      unlisted.verdict === 'FAIL' && unlisted.findings === 2 && /not listed/.test(unlisted.details) && /CLEARED-INVENTORY\.txt/.test(unlisted.details) && /SHA256SUMS/.test(unlisted.details),
      'verdict=' + unlisted.verdict + ' findings=' + unlisted.findings + ' :: ' + unlisted.details);
    const hashMismatch = g8Probe('G8-b', ['g8-b-hash-mismatch']);
    check('T44 G8-b recomputes hashes and FAILs a mismatch (token `hash mismatch`, names the payload)',
      hashMismatch.verdict === 'FAIL' && hashMismatch.findings === 1 && /archive\/a\.txt hash mismatch/.test(hashMismatch.details),
      'verdict=' + hashMismatch.verdict + ' findings=' + hashMismatch.findings + ' :: ' + hashMismatch.details);
    const conflict = g8Probe('G8-b', ['g8-b-untracked-conflict']);
    check('T44 G8-b FAILs a 未入库 entry colliding with a payload (token `untracked-list conflict`, names the path)',
      conflict.verdict === 'FAIL' && conflict.findings === 1 && /untracked-list conflict/.test(conflict.details) && /archive\/a\.txt/.test(conflict.details),
      'verdict=' + conflict.verdict + ' findings=' + conflict.findings + ' :: ' + conflict.details);
    const backslash = g8Probe('G8-b', ['g8-b-backslash-sums']);
    check('T44 G8-b normalizes backslash SHA256SUMS paths to POSIX and passes',
      backslash.verdict === 'PASS' && backslash.findings === 0 && backslash.info === false,
      'verdict=' + backslash.verdict + ' info=' + backslash.info + ' :: ' + backslash.details);
    // Reverse mutation: normalization must not become a blanket pass. A wrong hash on the
    // SAME backslash-separated line must still be caught after normalization.
    const backslashBad = g8Probe('G8-b', ['g8-b-backslash-sums'], {
      mutations: [
        {
          key: 'g8-b-backslash-sums',
          path: 'docs/validation/evidence/fixture-g8-b-backslash-sums/SHA256SUMS.txt',
          op: 'flipHashDigit',
        },
      ],
    });
    check('T44 the backslash normalization is load-bearing: a wrong hash on the same line still FAILs',
      backslashBad.verdict === 'FAIL' && backslashBad.findings === 1 && /archive\/a\.txt hash mismatch/.test(backslashBad.details),
      'verdict=' + backslashBad.verdict + ' findings=' + backslashBad.findings + ' :: ' + backslashBad.details);
    const flip = g8Probe('G8-b', ['g8-ok-pack'], {
      mutations: [
        {
          key: 'g8-ok-pack',
          path: 'docs/validation/evidence/fixture-g8-ok-pack/SHA256SUMS.txt',
          op: 'flipHashDigit',
        },
      ],
    });
    check('T44 a single flipped hash digit turns G8-b red (the recompute is load-bearing)',
      flip.verdict === 'FAIL' && flip.findings === 1 && /hash mismatch/.test(flip.details),
      'verdict=' + flip.verdict + ' findings=' + flip.findings + ' :: ' + flip.details);

    // T45: G8-c encoding-normalization record.
    const cOk = g8Probe('G8-c', ['g8-c-ok']);
    check('T45 G8-c accepts a MANIFEST whose archive hash equals the SHA256SUMS record',
      cOk.verdict === 'PASS' && cOk.findings === 0 && cOk.info === false,
      'verdict=' + cOk.verdict + ' info=' + cOk.info + ' :: ' + cOk.details);
    const cBad = g8Probe('G8-c', ['g8-c-bad-hash']);
    check('T45 G8-c FAILs an archive hash that disagrees with SHA256SUMS (token `hash mismatch`, names the payload)',
      cBad.verdict === 'FAIL' && cBad.findings === 1 && /hash mismatch for archive\/slice\.txt/.test(cBad.details),
      'verdict=' + cBad.verdict + ' findings=' + cBad.findings + ' :: ' + cBad.details);
    const cNone = g8Probe('G8-c', ['g8-c-no-section']);
    // The exemption must leave an explicit trace: a PASS whose detail names the absent
    // section heading. `info === false` proves the pack was actually examined (a vacuous
    // INFO would also be a PASS whose detail says nothing).
    check('T45 G8-c exempts a legacy pack without the 后缀与编码映射 section (explicit note, not a blank PASS)',
      cNone.verdict === 'PASS' && cNone.findings === 0 && cNone.info === false && /exempt/.test(cNone.detail) && /后缀与编码映射/.test(cNone.detail),
      'verdict=' + cNone.verdict + ' findings=' + cNone.findings + ' info=' + cNone.info + ' detail=' + cNone.detail);

    // T46: G8-d rebuilt-archive note.
    const dOk = g8Probe('G8-d', ['g8-d-ok']);
    check('T46 G8-d accepts a 重建归档 note carrying source + basis and no bad sha token',
      dOk.verdict === 'PASS' && dOk.findings === 0 && dOk.info === false,
      'verdict=' + dOk.verdict + ' info=' + dOk.info + ' :: ' + dOk.details);
    const dBad = g8Probe('G8-d', ['g8-d-missing-basis']);
    check('T46 G8-d FAILs a 重建归档 note missing the basis (token `basis`, names the file)',
      dBad.verdict === 'FAIL' && dBad.findings === 1 && /fixture-g8-d-missing-basis/.test(dBad.details) && /basis/.test(dBad.details),
      'verdict=' + dBad.verdict + ' findings=' + dBad.findings + ' :: ' + dBad.details);

    // T47: the OB-79 scope exclusion - the same violating content in two locations.
    // Strengthened: the positive side must show EVERY criterion actually ran and passed
    // (a missing record would otherwise satisfy `failIds().length === 0` vacuously), and
    // the negative side must name the exact red set + path instead of `>= 1 FAIL`.
    const NEG_PATH = 'docs/t027/fixture-g8-exclusion.md';
    const pos = runMods(makeCtx(['exclusion-positive']), [G1A, G2, G4A, G4B, G6]);
    check('T47 inside the tree the violating content is NOT judged by G1-a/G2/G4a/G4b/G6',
      failIds(pos.records).length === 0 &&
        ['G1-a', 'G2', 'G4a', 'G4b'].every((id) => verdictOf(pos.records, id) === 'PASS') &&
        !pos.records.some((r) => r.detail && r.detail.indexOf('violation.md') >= 0),
      'fails=' + JSON.stringify(failIds(pos.records)) + ' details=' + pos.records.map((r) => r.id + '=' + r.verdict).join(','));
    check('T47 G4a reports the excluded count instead of judging the tree file',
      /\(1 excluded: evidence tree\)/.test(detailOf(pos.records, 'G4a')), detailOf(pos.records, 'G4a'));
    const neg = runMods(makeCtx(['exclusion-negative']), [G1A, G2, G4A, G4B, G6]);
    check('T47 the SAME content outside the tree IS judged: G1-a/G2/G4a/G4b/G6-4 all turn red and name the path',
      ['G1-a', 'G2', 'G4a', 'G4b', 'G6-4'].every((id) => failIds(neg.records).indexOf(id) >= 0) &&
        ['G1-a', 'G2', 'G4a', 'G6-4'].every((id) => detailOf(neg.records, id).indexOf(NEG_PATH) >= 0),
      'fails=' + JSON.stringify(failIds(neg.records)) + ' :: ' + neg.records.map((r) => r.id + '=' + r.detail).join(' ;; '));

    // T48: G8 never produces a vacuous PASS - asserted for ALL FOUR sub-checks.
    const noneB = g8Probe('G8-b', ['g6-1-pending']);
    const noneA = g8Probe('G8-a', ['g6-1-pending']);
    const noneC = g8Probe('G8-c', ['g6-1-pending']);
    const noneD = g8Probe('G8-d', ['g6-1-pending']);
    check('T48 every G8 sub-check reports INFO (not a vacuous PASS) when the change set has no evidence path',
      [noneA, noneB, noneC, noneD].every((p) => p.info === true && p.findings === 0),
      JSON.stringify([noneA, noneB, noneC, noneD].map((p) => p.info + '/' + p.verdict)));
    const someB = g8Probe('G8-b', ['g8-ok-pack']);
    check('T48 the INFO is the absence of an evidence path, not a blanket: the same sub-check is NOT INFO when one is present',
      someB.info === false, 'info=' + someB.info + ' verdict=' + someB.verdict);

    // T49: the ctx primitives G8 is built on.
    const lctx = makeCtx(['g8-ok-pack']);
    const packFiles = lctx.listTreeFiles('docs/validation/evidence/fixture-g8-ok-pack');
    check('T49 ctx.listTreeFiles returns the recursive, sorted pack file list',
      JSON.stringify(packFiles) ===
        JSON.stringify([
          'docs/validation/evidence/fixture-g8-ok-pack/MANIFEST.md',
          'docs/validation/evidence/fixture-g8-ok-pack/SHA256SUMS.txt',
          'docs/validation/evidence/fixture-g8-ok-pack/archive/a.txt',
          'docs/validation/evidence/fixture-g8-ok-pack/archive/nasty.md',
        ]),
      JSON.stringify(packFiles));
    // Strengthened: the trailing-slash form and the two near-miss prefixes (a longer name
    // that merely STARTS with the tree name, and a sibling that does not) pin the exact
    // boundary, not just one positive and one negative sample.
    const evCases = [
      ['docs/validation/evidence/x', true],
      ['docs/Validation/Evidence/x', true],
      ['docs/validation/evidence/archive/deep/x.md', true],
      ['docs/validation/evidence/', true],
      ['docs/validation/evidence', false],
      ['docs/validation/evidencex', false],
      ['docs/validation/evidence-docs/x', false],
      ['docs/validation/x', false],
    ];
    check('T49 isEvidenceTree is case-insensitive, prefix-anchored and does not over-match near misses',
      evCases.every(([p, want]) => isEvidenceTree(p) === want),
      JSON.stringify(evCases.map(([p]) => p + '=' + isEvidenceTree(p))));
  }

  // ---- T50-T60: the 6.3 evidence-tree scope exclusion, the G8 shape guard and the
  // DEF-2 batched-ignore anchor (slice DIRECTIVE-EVIDENCE-SCOPE, ③ tester hardening).
  //
  // T50/T51/T52 run the exclusion through a REAL lib/ctx context (`injectedCtx`), so a
  // regression inside lib/ctx.js - not merely inside the selftest's local `makeCtx`
  // re-derivation - turns them red. That is what the T56 on-disk mutation experiment
  // (recorded in the slice report) demonstrates: removing the exclusion in lib/ctx.js
  // flips exactly these assertions.
  {
    const FORMS = 'tools/gates/evidence-forms.txt';
    const VIOLATING_TREE = 'docs/validation/evidence/fixture-g8-t50/archive/probe.md';
    const VIOLATING_OUT = 'docs/t027/fixture-g8-t50-probe.md';

    // ---- T50: the exclusion duality - byte-identical content, two locations, plus proof
    // that G8 still judges the tree path (the exclusion must not blind the tree's own guard).
    const inTree = runKeyMods('g8-t50-in-tree', [G1A, G2, G4A, G4B, G6]);
    check('T50 in-tree violating content yields ZERO finding from G1-a/G2/G4a/G4b/G6',
      failIds(inTree.records).length === 0 &&
        ['G1-a', 'G2', 'G4a', 'G4b', 'G6-4', 'G6-6'].every((id) => verdictOf(inTree.records, id) === 'PASS') &&
        !inTree.records.some((r) => r.detail && r.detail.indexOf(VIOLATING_TREE) >= 0),
      'fails=' + JSON.stringify(failIds(inTree.records)) + ' :: ' + inTree.records.map((r) => r.id + '=' + r.verdict).join(','));
    const outTree = runKeyMods('g8-t50-outside', [G1A, G2, G4A, G4B, G6]);
    check('T50 the SAME bytes at docs/t027/ turn G1-a/G2/G4a/G4b/G6-4/G6-6 red and name the path',
      ['G1-a', 'G2', 'G4a', 'G4b', 'G6-4', 'G6-6'].every((id) => failIds(outTree.records).indexOf(id) >= 0) &&
        ['G1-a', 'G2', 'G4a', 'G6-4', 'G6-6'].every((id) => detailOf(outTree.records, id).indexOf(VIOLATING_OUT) >= 0),
      'fails=' + JSON.stringify(failIds(outTree.records)) + ' :: ' + outTree.records.map((r) => r.id + '=' + r.detail).join(' ;; '));
    const g50a = g8Probe('G8-a', ['g8-t50-in-tree']);
    const g50b = g8Probe('G8-b', ['g8-t50-in-tree']);
    check('T50 G8 still judges the in-tree file: G8-a PASS + G8-b PASS on the pack carrying the violation',
      g50a.verdict === 'PASS' && g50a.findings === 0 && g50a.info === false &&
        g50b.verdict === 'PASS' && g50b.findings === 0 && g50b.info === false,
      JSON.stringify({ a: g50a.verdict, aInfo: g50a.info, b: g50b.verdict, bInfo: g50b.info }));
    const strayA = g8Probe('G8-a', ['exclusion-positive']);
    check('T50 G8-a still FAILs a non-member tree path (the shape guard is not inert)',
      strayA.verdict === 'FAIL' && /not a pack member/.test(strayA.details),
      'verdict=' + strayA.verdict + ' :: ' + strayA.details);

    // ---- T51: changedMarkdown is the SINGLE source the four criteria share.
    const texts51 = new Map();
    for (const k of ['g8-t50-in-tree', 'g8-t50-outside']) for (const [p, t] of g8Texts(k)) texts51.set(p, t);
    const realCtx51 = injectedCtx([...texts51.keys()], texts51);
    check('T51 ctx.changedMarkdown() (shipped lib/ctx) drops the tree .md and keeps the docs/t027 .md',
      JSON.stringify(realCtx51.changedMarkdown()) === JSON.stringify([VIOLATING_OUT]),
      JSON.stringify(realCtx51.changedMarkdown()));
    check('T51 the selftest ctx and lib/ctx agree on changedMarkdown (no local re-derivation drift)',
      JSON.stringify(makeCtx(['g8-t50-in-tree', 'g8-t50-outside']).changedMarkdown()) ===
        JSON.stringify(realCtx51.changedMarkdown()),
      JSON.stringify(makeCtx(['g8-t50-in-tree', 'g8-t50-outside']).changedMarkdown()));
    const perCrit = [
      ['G1-a', [G1A], VIOLATING_OUT],
      ['G2', [G2], VIOLATING_OUT],
      ['G4b', [G4B], null],
      ['G6', [G6], VIOLATING_OUT],
    ];
    for (const [name, mods, pathInDetail] of perCrit) {
      // Two independent sides: a TREE-ONLY change set must be silent (this is the side that
      // turns red if the exclusion is removed, because these details do not name the path),
      // and the docs/t027 side must be red (the behaviour the exclusion must preserve).
      const treeOnly = runKeyMods('g8-t50-in-tree', mods).records;
      const mixed = runMods(realCtx51, mods).records;
      const treeRed = treeOnly.some((r) => r.verdict === 'FAIL');
      const outRed = mixed.some(
        (r) => r.verdict === 'FAIL' && (!pathInDetail || (r.detail && r.detail.indexOf(pathInDetail) >= 0))
      );
      check('T51 ' + name + ' shares the single exclusion (tree-only ctx green, docs/t027 ctx red)',
        !treeRed && outRed,
        'treeOnly=' + treeOnly.map((r) => r.id + '=' + r.verdict).join(',') + ' ;; mixed=' +
          mixed.map((r) => r.id + '=' + r.verdict).join(','));
    }

    // ---- T52: G4a counts the excluded tree files instead of judging their bytes.
    const bomIn = runKeyMods('g8-bom-in-tree', [G4A]);
    check('T52 G4a excludes a BOM+CRLF .md and a BOM-less .md inside the tree and counts BOTH',
      verdictOf(bomIn.records, 'G4a') === 'PASS' && /\(2 excluded: evidence tree\)/.test(detailOf(bomIn.records, 'G4a')),
      'verdict=' + verdictOf(bomIn.records, 'G4a') + ' detail=' + detailOf(bomIn.records, 'G4a'));
    const bomOut = runKeyMods('g8-bom-outside', [G4A]);
    const bomOutDetail = detailOf(bomOut.records, 'G4a');
    check('T52 the identical bytes outside the tree DO fail G4a (the exclusion is the only reason the in-tree run is green)',
      verdictOf(bomOut.records, 'G4a') === 'FAIL' &&
        /fixture-g8-bom-crlf\.md bom=1 crlf=true/.test(bomOutDetail) &&
        /fixture-g8-bom-nobom\.md bom=0 crlf=false/.test(bomOutDetail),
      'verdict=' + verdictOf(bomOut.records, 'G4a') + ' detail=' + bomOutDetail);

    // ---- T89: G4a counts CONSECUTIVE BOMs (OB-112). The old boolean test only looked at the
    // first three bytes, so a doubled BOM satisfied "has a BOM" and slipped through; the count
    // is now the load-bearing value. The probe is an in-memory Buffer, not a disk fixture.
    // (Id renumbered from T80 in 7 r1: T80-T83 already belong to the G9-c temp-artifact guard.)
    {
      const BOM3 = Buffer.from([0xef, 0xbb, 0xbf]);
      const body = Buffer.from('# t\n', 'utf8');
      const probe = (path, buf) => {
        const report = createReport();
        G4A.run(
          {
            changedPaths: [path],
            readBytes: () => buf,
            isIgnored: () => false,
            isEvidenceTree: () => false,
          },
          report
        );
        const rec = report.records.find((r) => r.id === 'G4a');
        return { verdict: rec.verdict, detail: rec.detail };
      };
      const one = probe('docs/t089/one.md', Buffer.concat([BOM3, body]));
      check('T89 G4a accepts a .md carrying exactly one BOM',
        one.verdict === 'PASS', 'verdict=' + one.verdict + ' detail=' + one.detail);
      const none = probe('docs/t089/none.md', body);
      check('T89 G4a fails a .md carrying zero BOMs and reports bom=0',
        none.verdict === 'FAIL' && /bom=0\b/.test(none.detail),
        'verdict=' + none.verdict + ' detail=' + none.detail);
      const two = probe('docs/t089/two.md', Buffer.concat([BOM3, BOM3, body]));
      check('T89 G4a fails a .md carrying two consecutive BOMs and reports bom=2',
        two.verdict === 'FAIL' && /bom=2\b/.test(two.detail),
        'verdict=' + two.verdict + ' detail=' + two.detail);
      const stray = probe('docs/t089/stray.txt', Buffer.concat([BOM3, Buffer.from('x\n', 'utf8')]));
      check('T89 G4a fails a non-.md file carrying one BOM and reports bom=1',
        stray.verdict === 'FAIL' && /bom=1\b/.test(stray.detail),
        'verdict=' + stray.verdict + ' detail=' + stray.detail);
      const widened = loadMutatedCriteria(G4A_SOURCE, 'bomCount === 1', 'bomCount >= 1', 't89-double-bom-widened');
      const widenedReport = createReport();
      widened.exports.run(
        {
          changedPaths: ['docs/t089/two.md'],
          readBytes: () => Buffer.concat([BOM3, BOM3, body]),
          isIgnored: () => false,
          isEvidenceTree: () => false,
        },
        widenedReport
      );
      const widenedRec = widenedReport.records.find((r) => r.id === 'G4a');
      check('T89 reverse mutation (bomCount >= 1) makes the double-BOM file pass again, so the equality is load-bearing',
        widenedRec.verdict === 'PASS' && widened.applied && widened.identical,
        'verdict=' + widenedRec.verdict + ' applied=' + widened.applied + ' identical=' + widened.identical);
    }

    // ---- T53: G8-b breakage matrix augmentation (parse failures must fail closed).
    const malformed = g8Probe('G8-b', ['g8-b-malformed-sums']);
    check('T53 a malformed SHA256SUMS line FAILs and names the line/pack, never a silent pass',
      malformed.verdict === 'FAIL' && /malformed SHA256SUMS line 1/.test(malformed.details) &&
        /fixture-g8-b-malformed-sums/.test(malformed.details),
      'verdict=' + malformed.verdict + ' :: ' + malformed.details);
    const truncated = g8Probe('G8-b', ['g8-b-manifest-truncated']);
    check('T53 a truncated 归档条目清单 (heading present, table empty) FAILs and names the unlisted payload',
      truncated.verdict === 'FAIL' && /archive\/a\.txt not listed/.test(truncated.details),
      'verdict=' + truncated.verdict + ' :: ' + truncated.details);

    // ---- T54: G8-c payload/record consistency at both boundaries.
    const cNoPayload = g8Probe('G8-c', ['g8-c-arch-not-in-payload']);
    check('T54 an 归档路径 absent from the pack payload FAILs G8-c and names the path',
      cNoPayload.verdict === 'FAIL' && /not in pack payload: archive\/missing\.txt/.test(cNoPayload.details),
      'verdict=' + cNoPayload.verdict + ' :: ' + cNoPayload.details);
    const cNoSums = g8Probe('G8-c', ['g8-c-arch-not-in-sums']);
    check('T54 an 归档路径 present in the payload but absent from SHA256SUMS FAILs G8-c and names the path',
      cNoSums.verdict === 'FAIL' && /not recorded in SHA256SUMS: archive\/slice\.txt/.test(cNoSums.details),
      'verdict=' + cNoSums.verdict + ' :: ' + cNoSums.details);

    // ---- T55: G8-d annotation-zone boundary.
    const bodyOnly = g8Probe('G8-d', ['g8-d-body-only']);
    check('T55 a 重建归档 mention OUTSIDE the annotation zone does not trigger G8-d',
      bodyOnly.verdict === 'PASS' && bodyOnly.findings === 0 && bodyOnly.info === false,
      'verdict=' + bodyOnly.verdict + ' findings=' + bodyOnly.findings + ' info=' + bodyOnly.info);
    const badSha = g8Probe('G8-d', ['g8-d-bad-sha']);
    check('T55 a non-64-hex sha256 token INSIDE the annotation zone FAILs G8-d',
      badSha.verdict === 'FAIL' && /bad sha256 token/.test(badSha.details) && /\(40 digits\)/.test(badSha.details),
      'verdict=' + badSha.verdict + ' :: ' + badSha.details);
    const precedent = g8dRealProbe('docs/validation/evidence/DIRECTIVE-MODELID-MAP-mutation.md');
    const precedentZone = G8.internals
      .annotationZone(precedent.text.split('\n'))
      .map((z) => z.text)
      .join('\n');
    check('T55 the precedent file is not misjudged despite 重建归档 + a 16-digit sha-original short hash',
      precedent.verdict === 'PASS' && precedent.findings === 0 &&
        precedent.text.includes('重建归档') && /sha-original=[0-9a-f]{16}/.test(precedent.text),
      'verdict=' + precedent.verdict + ' findings=' + precedent.findings + ' :: ' + precedent.details);
    check('T55 the precedent 16-digit short hash sits OUTSIDE the annotation zone (why it is never a sha256 token)',
      /sha-original=[0-9a-f]{16}/.test(precedent.text) && !/[0-9a-f]{16}/.test(precedentZone),
      JSON.stringify({ zone: precedentZone.slice(0, 120) }));

    // ---- T56: the recorded on-disk mutation anchors must exist verbatim. (The mutation
    // run itself is executed out-of-band and its sha256 evidence is recorded in the slice
    // report; these assertions stop the anchors from rotting silently.)
    const ctxSrc = decodeBuffer(fs.readFileSync(path.join(__dirname, 'lib', 'ctx.js')));
    const g8Src = decodeBuffer(fs.readFileSync(path.join(__dirname, 'lib', 'criteria', 'g8.js')));
    check('T56 mutation anchor (a) exists verbatim in lib/ctx.js (the exclusion being mutated)',
      ctxSrc.includes('changedMarkdown: () => changedPaths.filter((p) => /\\.md$/i.test(p) && !isEvidenceTree(p)),'),
      'hasExclusion=' + ctxSrc.includes('!isEvidenceTree(p)'));
    check('T56 mutation anchor (b) exists verbatim in lib/criteria/g8.js (the hash recompute being mutated)',
      g8Src.includes('const actual = sha256Hex(bytes);') && g8Src.includes('if (actual !== recorded) {'),
      JSON.stringify({ a: g8Src.includes('const actual = sha256Hex(bytes);'), b: g8Src.includes('if (actual !== recorded) {') }));

    // ---- T57: scope readings and the range branch of listTreeFiles.
    const ciG8a = gateCli(['--check=G8-a', '--scope=ci']);
    check('T57 --scope=ci is a valid reading (exit 0/1, never the usage-error exit 2)',
      ciG8a.status === 0 || ciG8a.status === 1,
      'status=' + ciG8a.status + ' out=' + ciG8a.out.trim().split('\n').slice(-1)[0]);
    const badRange = gateCli(['--check=G8-a', '--scope=range:deadbeef^..HEAD']);
    check('T57 an unresolvable range endpoint exits 2 (usage/environment error), not a silent green',
      badRange.status === 2, 'status=' + badRange.status + ' out=' + badRange.out.trim());
    // DEF-1 (fixed in slice DIRECTIVE-EVIDENCE-SCOPE): `run()`'s catch block used to
    // `return {code:2, stderr}` BEFORE its stderr write, so this exact command exited 2
    // with ZERO output - a failure a caller cannot diagnose. `gateCli` above merges
    // stdout+stderr, which cannot tell a silent exit from a diagnosed one, so pin stderr
    // separately below: if the catch ever again skips `process.stderr.write`, the captured
    // stderr is empty and this check turns RED (that is precisely DEF-1's shape). The
    // assertion deliberately fixes only exit code + non-empty + `gate.js:` prefix, never
    // the wording of the message.
    const badRangeSplit = cp.spawnSync(
      process.execPath,
      [path.join(__dirname, 'gate.js'), '--check=G8-a', '--scope=range:deadbeef^..HEAD'],
      { cwd: selftestRepoRoot(), encoding: 'utf8', windowsHide: true }
    );
    const brStderr = badRangeSplit.stderr || '';
    check(
      'T57 DEF-1 an unresolvable range endpoint exits 2 with a NON-EMPTY stderr carrying the `gate.js:` diagnosis (never a silent exit that degrades into an empty change set)',
      badRangeSplit.status === 2 && brStderr.trim() !== '' && /gate\.js:/.test(brStderr),
      JSON.stringify({ status: badRangeSplit.status, stderrLen: brStderr.trim().length, hasPrefix: /gate\.js:/.test(brStderr) })
    );
    // Fail-open breadcrumb: if DEF-1 regresses the check above turns red; this INFO keeps the
    // old silent-exit signature visible in the printed report while it is broken.
    if (badRange.status === 2 && badRange.out.trim() === '') {
      info(
        'T57 DEF-1 REGRESSED: an unresolvable range exits 2 with EMPTY stdout+stderr (gate.js run() swallows the thrown UsageError diagnosis)',
        'min-repro: node tools/gates/gate.js --check=G8-a --scope=range:deadbeef^..HEAD'
      );
    }
    const realRoot = selftestRepoRoot();
    if (!revAvailable(realRoot, '4284e94')) {
      info('T57 historical range reading SKIPPED (INFO): revision 4284e94 is unavailable in this clone');
    } else {
      const hist = gateCli(['--check=G8-a', '--scope=range:4284e94^..4284e94']);
      check('T57 the historical range 4284e94 is a valid reading (exit 0/1, not 2)',
        hist.status === 0 || hist.status === 1,
        'status=' + hist.status + ' out=' + hist.out.trim().split('\n').slice(-1)[0]);
    }
    const spyCalls = [];
    const treeSpy = (root, args) => {
      const key = args.join(' ');
      spyCalls.push(key);
      if (/rev-parse --verify --quiet/.test(key)) return { ok: true, code: 0, out: 'abc\n', err: '', spawnError: null };
      if (/^diff --name-status/.test(key)) return { ok: true, code: 0, out: '', err: '', spawnError: null };
      if (/^ls-tree -r -z --name-only/.test(key)) {
        return { ok: true, code: 0, out: 'dir/a.txt\0dir/b.txt\0', err: '', spawnError: null };
      }
      return { ok: true, code: 0, out: '', err: '', spawnError: null };
    };
    const rangeCtx = createContext({ repoRoot: realRoot, scope: 'range:HEAD..HEAD', spawnGit: treeSpy });
    const listed = rangeCtx.listTreeFiles('dir');
    check('T57 listTreeFiles in range scope walks `git ls-tree -r -z --name-only <endpoint> -- <dir>` (not the disk)',
      JSON.stringify(listed) === JSON.stringify(['dir/a.txt', 'dir/b.txt']) &&
        spyCalls.some((c) => /^ls-tree -r -z --name-only HEAD -- dir$/.test(c)),
      JSON.stringify({ listed, lsTree: spyCalls.filter((c) => /^ls-tree/.test(c)) }));

    // ---- T58: the registration table is read by ENDPOINT - an implementation decision
    // that must stay pinned so ⑤⑥⑦ can re-verify it.
    const worktreeRead = createContext({ repoRoot: realRoot, scope: 'tree' }).loadWhitelist(FORMS);
    check('T58 tree scope reads the registration table from the working tree',
      worktreeRead.source === 'worktree' && worktreeRead.entries.length >= 1,
      'source=' + worktreeRead.source + ' entries=' + worktreeRead.entries.length);
    const REG_REAL = 'docs/validation/evidence/DIRECTIVE-MODELID-MAP-mutation.md';
    check('T58 the real registered root-level path is listed VERBATIM (match === file) in the worktree registry',
      worktreeRead.entries.some((e) => e.file === REG_REAL && e.match === REG_REAL),
      JSON.stringify(worktreeRead.entries.map((e) => e.file)));
    if (!revAvailable(realRoot, '4284e94')) {
      info('T58 historical endpoint reading SKIPPED (INFO): revision 4284e94 is unavailable in this clone');
    } else {
      const endpointRead = createContext({ repoRoot: realRoot, scope: 'range:4284e94^..4284e94' }).loadWhitelist(FORMS);
      check('T58 a historical range endpoint reads the registration table from the endpoint (absent then ⇒ zero entries)',
        /^endpoint:/.test(endpointRead.source) && endpointRead.text === null && endpointRead.entries.length === 0,
        JSON.stringify({ source: endpointRead.source, text: endpointRead.text, entries: endpointRead.entries.length }));
      const withReg = g8Probe('G8-a', ['g8-a-real-registered'], { whitelists: { [FORMS]: worktreeRead.entries } });
      const withoutReg = g8Probe('G8-a', ['g8-a-real-registered'], { whitelists: { [FORMS]: [] } });
      check('T58 the SAME path is green with the worktree registry and red with the endpoint (empty) registry',
        withReg.verdict === 'PASS' && withReg.findings === 0 && withReg.info === false &&
          withoutReg.verdict === 'FAIL' && /not registered/.test(withoutReg.details),
        JSON.stringify({ with: withReg.verdict, without: withoutReg.verdict, withoutDetail: withoutReg.details }));
    }

    // ---- T59: whole-corpus anchor strengthening (T13's set equality already pins the ids;
    // these add the vocabulary / ordering invariants that keep the anchor meaningful).
    check('T59 EXPECTED_CORPUS_FAILS is sorted and duplicate-free',
      JSON.stringify(EXPECTED_CORPUS_FAILS) === JSON.stringify([...new Set(EXPECTED_CORPUS_FAILS)].sort()),
      JSON.stringify(EXPECTED_CORPUS_FAILS));
    const KNOWN_IDS = new Set([...ALL_SUBCHECKS, 'G1-a', 'G2', 'G4a', 'G4b']);
    check('T59 every expected corpus FAIL id belongs to the known criterion vocabulary',
      EXPECTED_CORPUS_FAILS.every((id) => KNOWN_IDS.has(id)),
      JSON.stringify(EXPECTED_CORPUS_FAILS.filter((id) => !KNOWN_IDS.has(id))));
    check('T59 no criterion id is duplicated in ALL_SUBCHECKS',
      new Set(ALL_SUBCHECKS).size === ALL_SUBCHECKS.length, 'n=' + ALL_SUBCHECKS.length);
    check('T59 every G8 sub-check id is present in ALL_SUBCHECKS',
      G8.subchecks.every((s) => ALL_SUBCHECKS.indexOf(s.id) >= 0),
      JSON.stringify(ALL_SUBCHECKS));

    // ---- T60: DEF-2 regression anchor. The tree/index branch of listTreeFiles must
    // resolve ignore-ness with EXACTLY ONE batched `git check-ignore --stdin -z` spawn for
    // a whole directory, and must NOT spawn one `git check-ignore -q -- <path>` per file.
    // The per-file form IS DEF-2: on the measured host one check-ignore spawn costs ~417 ms,
    // so the evidence tree (~2671 files) took ~30 min for a single enumeration, and the
    // G8-a ancestor walk extrapolated to ~74 min. This assertion runs the SHIPPED lib/ctx
    // (`createContext(...).listTreeFiles(...)`), with an injected runner that records the
    // exact git argv AND the stdin payload - so reverting to the per-file shape (an argv
    // count of N with no `--stdin`) or emitting MORE than one batch spawn turns it red.
    // The repeat-call clause pins memoisation (treeCache/ignoreCache): a second call for the
    // same dir must not spawn another batch. The set clause ties the output to the input the
    // shipped code itself produced minus the injected ignore response.
    const T60_DIR = 'tools/gates/testdata/historical';
    const t60Calls = [];
    let t60BatchInput = null;
    let t60Ignored = new Set();
    const t60Spy = (root, args, binary, input) => {
      const key = args.join(' ');
      t60Calls.push({ key, stdin: input === undefined ? null : String(input) });
      if (/^status --porcelain=v1/.test(key)) return { ok: true, code: 0, out: '', err: '', spawnError: null };
      if (/^check-ignore --stdin -z$/.test(key)) {
        t60BatchInput = String(input || '');
        // Deterministic sentinel: ignore exactly the lexicographically FIRST path in the
        // batch input, so the ignore branch is exercised with the real (batched) argv.
        const fresh = t60BatchInput.split('\0').filter(Boolean).sort();
        t60Ignored = new Set(fresh.slice(0, 1));
        return { ok: true, code: 0, out: [...t60Ignored].map((p) => p + '\0').join(''), err: '', spawnError: null };
      }
      return { ok: true, code: 0, out: '', err: '', spawnError: null };
    };
    const t60Ctx = createContext({ repoRoot: realRoot, scope: 'tree', spawnGit: t60Spy });
    const t60First = t60Ctx.listTreeFiles(T60_DIR);
    const t60BatchCalls = t60Calls.filter((c) => /^check-ignore --stdin -z$/.test(c.key));
    const t60PerFile = t60Calls.filter((c) => /^check-ignore -q/.test(c.key)).length;
    const t60LsTree = t60Calls.filter((c) => /^ls-tree/.test(c.key)).length;
    const t60Input = (t60BatchInput || '').split('\0').filter(Boolean);
    const t60Expected = t60Input.filter((p) => !t60Ignored.has(p)).sort();
    const t60Second = t60Ctx.listTreeFiles(T60_DIR);
    const t60BatchAfter = t60Calls.filter((c) => /^check-ignore --stdin -z$/.test(c.key)).length;
    check(
      'T60 DEF-2 regression anchor: the tree branch batches a whole directory into EXACTLY ONE `git check-ignore --stdin -z` spawn (never a per-file check-ignore), memoises per dir, and returns the disk set minus the ignored set',
      t60BatchCalls.length === 1 &&
        t60BatchCalls[0].key === 'check-ignore --stdin -z' &&
        t60BatchCalls[0].stdin !== null &&
        t60PerFile === 0 &&
        t60LsTree === 0 &&
        t60Input.length >= 1 &&
        t60Input.every((p) => p.startsWith(T60_DIR + '/')) &&
        t60Ignored.size === 1 &&
        JSON.stringify(t60First) === JSON.stringify(t60Expected) &&
        t60First.length === t60Input.length - t60Ignored.size &&
        t60First.indexOf([...t60Ignored][0]) < 0 &&
        t60BatchAfter === 1 &&
        JSON.stringify(t60Second) === JSON.stringify(t60First),
      JSON.stringify({
        batch: t60BatchCalls.length,
        batchAfter: t60BatchAfter,
        perFile: t60PerFile,
        lsTree: t60LsTree,
        input: t60Input.length,
        ignored: [...t60Ignored],
        first: t60First.length,
      })
    );
  }

  // ---- T61-T67: the two GLM members landed by slice DIRECTIVE-GLM-LANDING (v1.26) -----
  // The closed set grew by `glm-5.3` and `glm-5.3-flash`. T61 proves BOTH new members are
  // accepted; T62/T64 prove each one is load-bearing (dropping either turns its positive
  // fixture red) and T63/T65 prove the in-memory mutation leaves g5b.js byte-identical; T66
  // keeps the comparison case-sensitive for the GLM member and T67 pins the R2.2 boundary
  // (a qualified call string is NOT the `modelId`).
  {
    const glm = g5bProbe('g5b-closed-set-legal-glm');
    const glmFlash = g5bProbe('g5b-closed-set-legal-glm-flash');
    check(
      'T61 G5-b accepts both members this slice added (glm-5.3 pre-review and glm-5.3-flash batch assistance)',
      glm.verdict === 'PASS' && glm.findings === 0 && glmFlash.verdict === 'PASS' && glmFlash.findings === 0,
      JSON.stringify({ glm: glm.verdict, glmFlash: glmFlash.verdict, glmDetail: glm.detail, glmFlashDetail: glmFlash.detail })
    );

    const dropFlash = loadMutatedG5b(G5B_GLM_FLASH_MEMBER, '', 'drop-glm-flash-member');
    check(
      'T62 the glm-5.3-flash member is load-bearing: dropping it from the set makes that fixture fail',
      dropFlash.applied === true && g5bProbeWith(dropFlash.exports, 'g5b-closed-set-legal-glm-flash').verdict === 'FAIL',
      'applied=' + dropFlash.applied + ' patched_verdict=' + g5bProbeWith(dropFlash.exports, 'g5b-closed-set-legal-glm-flash').verdict
    );
    check(
      'T63 restore: g5b.js is byte-identical and the cached module still accepts glm-5.3-flash',
      dropFlash.identical === true && g5bProbe('g5b-closed-set-legal-glm-flash').verdict === 'PASS',
      'identical=' + dropFlash.identical + ' cached=' + g5bProbe('g5b-closed-set-legal-glm-flash').verdict
    );

    const dropGlm = loadMutatedG5b(G5B_GLM_MEMBER, '', 'drop-glm-member');
    check(
      'T64 the glm-5.3 member is load-bearing: dropping it from the set makes that fixture fail',
      dropGlm.applied === true && g5bProbeWith(dropGlm.exports, 'g5b-closed-set-legal-glm').verdict === 'FAIL',
      'applied=' + dropGlm.applied + ' patched_verdict=' + g5bProbeWith(dropGlm.exports, 'g5b-closed-set-legal-glm').verdict
    );
    check(
      'T65 restore: g5b.js is byte-identical and the cached module still accepts glm-5.3',
      dropGlm.identical === true && g5bProbe('g5b-closed-set-legal-glm').verdict === 'PASS',
      'identical=' + dropGlm.identical + ' cached=' + g5bProbe('g5b-closed-set-legal-glm').verdict
    );

    const glmCase = g5bProbe('g5b-illegal-glm-case');
    check(
      'T66 G5-b stays case-sensitive for the GLM member: GLM-5.3 (wrong case) fails',
      glmCase.verdict === 'FAIL' && glmCase.findings === 1 && /model=GLM-5\.3/.test(glmCase.detail),
      'verdict=' + glmCase.verdict + ' findings=' + glmCase.findings + ' :: ' + glmCase.detail
    );

    const glmQualified = g5bProbe('g5b-illegal-glm-qualified');
    check(
      'T67 G5-b rejects a qualified call string: glm-5.3 (glm) is not the modelId (R2.2 boundary)',
      glmQualified.verdict === 'FAIL' && glmQualified.findings === 1 && /model=glm-5\.3 \(glm\)/.test(glmQualified.detail),
      'verdict=' + glmQualified.verdict + ' findings=' + glmQualified.findings + ' :: ' + glmQualified.detail
    );
  }

  // ---- T68-T70: OB-20 - a FAILED git grep must never read as "zero hits"
  // (slice GATES-TIGHTEN, v1.33). `git grep` exits 1 when there is NO match: that is data
  // (the gate is satisfied). Any OTHER non-zero exit is an execution / environment failure
  // and must surface as a UsageError (exit 2), never as a PASS indistinguishable from
  // "zero hits" - the last remnant of the vacuous-pass family ⑦ dug out three rounds running.
  {
    const g5a1Ctx = (gitResult) => ({
      git: () => gitResult,
      listAgentFiles: () => [],
      readText: () => null,
    });
    const g5a1Verdict = (gitResult) => {
      const out = createReport();
      G5A.subchecks[0].run(g5a1Ctx(gitResult), out);
      return verdictOf(out.records, 'G5-a(1)');
    };

    check('T68 OB-20: git grep exit 1 (no match) is data - G5-a(1) still PASSes',
      g5a1Verdict({ ok: false, code: 1, out: '', err: '', spawnError: null }) === 'PASS',
      'verdict=' + g5a1Verdict({ ok: false, code: 1, out: '', err: '', spawnError: null }));

    let failedGrep = null;
    try {
      g5a1Verdict({ ok: false, code: 128, out: '', err: 'fatal: not a git repository', spawnError: null });
    } catch (e) {
      failedGrep = e;
    }
    check('T69 OB-20: a failed git grep (exit 128) is a UsageError, never a silent PASS',
      failedGrep instanceof UsageError && /G5-a\(1\)/.test(failedGrep.message) && /128/.test(failedGrep.message),
      'err=' + (failedGrep ? failedGrep.message : 'NO ERROR (fail-open)'));

    let missingGit = null;
    try {
      g5a1Verdict({ ok: false, code: 127, out: '', err: '', spawnError: new Error('spawn git ENOENT') });
    } catch (e) {
      missingGit = e;
    }
    check('T70 OB-20: a missing git binary (exit 127) is a UsageError too',
      missingGit instanceof UsageError,
      'err=' + (missingGit ? missingGit.message : 'NO ERROR (fail-open)'));

    check('T70 OB-20 positive control: a real hit still FAILs (the guard rejects nothing legitimate)',
      g5a1Verdict({ ok: true, code: 0, out: '.github/agents/prfrail-tester.agent.md\n', err: '', spawnError: null }) === 'FAIL',
      'verdict=' + g5a1Verdict({ ok: true, code: 0, out: '.github/agents/prfrail-tester.agent.md\n', err: '', spawnError: null }));
  }

  // ---- T71: OB-17 - the angle-bracket rule is narrowed to id-LIKE placeholders
  // (slice GATES-TIGHTEN, v1.33). `run <RUN_ID>` still fails; the CLI usage example
  // `run <chain-file>` (token starts lowercase) must no longer be judged, so touching
  // such a line can no longer turn G6-3 red by itself (OB-17's residual false positive).
  {
    const usage = g63Probe('prfrail run <chain-file>');
    check('T71 OB-17: the CLI usage example `run <chain-file>` is no longer judged',
      usage.verdict === 'PASS' && usage.findings === 0,
      'verdict=' + usage.verdict + ' findings=' + usage.findings + ' why=' + usage.why);

    const placeholder = g63Probe('prfrail run <RUN_ID>');
    check('T71 OB-17: the id-like placeholder `run <RUN_ID>` still fails',
      placeholder.verdict === 'FAIL' && placeholder.findings === 1,
      'verdict=' + placeholder.verdict + ' findings=' + placeholder.findings);

    const shortId = g63Probe('prfrail run <ID>');
    check('T71 OB-17: a short uppercase placeholder `run <ID>` still fails',
      shortId.verdict === 'FAIL',
      'verdict=' + shortId.verdict + ' findings=' + shortId.findings);

    // Mutation: widening the rule back to `[^>]*` must make the usage example red again,
    // proving the narrowing (not a white-list entry) is what keeps the example green.
    const mut = loadMutatedG6(
      '/(?<![A-Za-z\\u4e00-\\u9fff])run\\s*<[A-Z][A-Z0-9_-]*>/g',
      '/(?<![A-Za-z\\u4e00-\\u9fff])run\\s*<[^>]*>/g',
      'ob17-angle-bracket');
    const mutOut = createReport();
    mut.exports.subchecks.find((s) => s.id === 'G6-3').run(probeCtx('prfrail run <chain-file>'), mutOut);
    check('T71 OB-17 the narrowing is load-bearing: widening it back turns the usage example red',
      mut.applied && verdictOf(mutOut.records, 'G6-3') === 'FAIL',
      'applied=' + mut.applied + ' verdict=' + verdictOf(mutOut.records, 'G6-3'));
    check('T71 OB-17 restore: g6.js is byte-identical after the mutation probe',
      mut.identical === true, 'identical=' + mut.identical);
  }

  // ---- T80-T83: G9 temp-artifact guard (slice G9-c, v1.38) -------------------------
  // Two predicates: (1) temp-artifact shape outside the tmp root; (2) the tmp-root
  // guard (case-insensitive, the forced-entry shape for the gitignored `tmp/` root;
  // force-added paths under OTHER gitignored roots are out of scope). The positive
  // fixtures pin all three exclusion faces (evidence tree / whitelist / deleted path),
  // the six negative fixtures (N1-N6) pin every must-FAIL shape, and the four
  // in-memory mutations pin each branch as load-bearing.
  {
    const G9_SHAPE_RE = 'const TEMP_SHAPE_RE = /\\.(log|tmp|bak|out)$/i;';
    const G9_BEFORE = fs.readFileSync(G9_SOURCE);

    const P1 = g9Probe(['docs/t027/probe-g9.md', 'tools/gates/g9-probe/main.go']);
    check(
      'T80 G9 passes ordinary documents and Go files (no temp-artifact shape)',
      P1.verdict === 'PASS' && P1.findings === 0,
      'verdict=' + P1.verdict + ' findings=' + P1.findings + ' :: ' + P1.detail
    );

    const P2 = g9Probe(['docs/validation/evidence/legacy.log']);
    check(
      'T80 G9 excludes the frozen evidence tree (OB-79): a legacy.log inside it is not judged',
      P2.verdict === 'PASS' && P2.findings === 0,
      'verdict=' + P2.verdict + ' findings=' + P2.findings + ' :: ' + P2.detail
    );

    const P3 = g9Probe(['tools/gates/g9-probe/allowed.log'], {
      whitelist: [
        {
          match: 'tools/gates/g9-probe/allowed.log',
          file: 'tools/gates/g9-probe/allowed.log',
          reason: 'T80 probe: registered temp-artifact exception',
        },
      ],
    });
    check(
      'T80 G9 honours a whitelist registration (match + file)',
      P3.verdict === 'PASS' && P3.findings === 0,
      'verdict=' + P3.verdict + ' findings=' + P3.findings + ' :: ' + P3.detail
    );

    const P4 = g9Probe(['tmp/.gitkeep']);
    check(
      'T80 G9 passes the tracked tmp directory placeholder tmp/.gitkeep',
      P4.verdict === 'PASS' && P4.findings === 0,
      'verdict=' + P4.verdict + ' findings=' + P4.findings + ' :: ' + P4.detail
    );

    const D1 = g9Probe(['docs/gone/selftest-output.log'], { deleted: ['docs/gone/selftest-output.log'] });
    check(
      'T80 G9 excludes deleted paths (a deletion submits no bytes)',
      D1.verdict === 'PASS' && D1.findings === 0,
      'verdict=' + D1.verdict + ' findings=' + D1.findings + ' :: ' + D1.detail
    );

    const N1 = g9Probe(['tools/foo/selftest-output.log']);
    check(
      'T81 G9 fails a .log outside the tmp root (token `temp-shape`, names the path)',
      N1.verdict === 'FAIL' && N1.findings === 1 && /temp-shape/.test(N1.detail) && /selftest-output\.log/.test(N1.detail),
      'verdict=' + N1.verdict + ' findings=' + N1.findings + ' :: ' + N1.detail
    );

    const N2 = g9Probe(['cmd/prfrail/foo.tmp']);
    check(
      'T81 G9 fails a .tmp outside the tmp root (token `temp-shape`, names the path)',
      N2.verdict === 'FAIL' && N2.findings === 1 && /temp-shape/.test(N2.detail) && /foo\.tmp/.test(N2.detail),
      'verdict=' + N2.verdict + ' findings=' + N2.findings + ' :: ' + N2.detail
    );

    const N3 = g9Probe(['docs/backup.bak']);
    check(
      'T81 G9 fails a .bak outside the tmp root (token `temp-shape`, names the path)',
      N3.verdict === 'FAIL' && N3.findings === 1 && /temp-shape/.test(N3.detail) && /backup\.bak/.test(N3.detail),
      'verdict=' + N3.verdict + ' findings=' + N3.findings + ' :: ' + N3.detail
    );

    const N4 = g9Probe(['tmp/x.log']);
    check(
      'T81 G9 fails any tmp-root path except tmp/.gitkeep (token `tmp-root`, names the path)',
      N4.verdict === 'FAIL' && N4.findings === 1 && /tmp-root/.test(N4.detail) && /tmp\/x\.log/.test(N4.detail),
      'verdict=' + N4.verdict + ' findings=' + N4.findings + ' :: ' + N4.detail
    );

    const N5 = g9Probe(['Tmp/g9-probe.txt']);
    check(
      'T81 G9 fails a mixed-case tmp root (token `tmp-root`, original spelling kept)',
      N5.verdict === 'FAIL' && N5.findings === 1 && N5.detail.indexOf('["tmp-root: Tmp/g9-probe.txt"]') >= 0,
      'verdict=' + N5.verdict + ' findings=' + N5.findings + ' :: ' + N5.detail
    );

    const N6 = g9Probe(['TMP/nested/x.txt']);
    check(
      'T81 G9 fails an upper-case tmp root (token `tmp-root`, original spelling kept)',
      N6.verdict === 'FAIL' && N6.findings === 1 && N6.detail.indexOf('["tmp-root: TMP/nested/x.txt"]') >= 0,
      'verdict=' + N6.verdict + ' findings=' + N6.findings + ' :: ' + N6.detail
    );

    // M1: replace the shape regex with a never-matching one. N1/N2/N3 (all outside the
    // tmp root) must flip to PASS, proving the regex - not another branch - catches them.
    const m1 = loadMutatedModule(G9_SOURCE, G9_SHAPE_RE, 'const TEMP_SHAPE_RE = /(?!x)x/;', 'g9-shape-regex');
    const m1n1 = g9Probe(['tools/foo/selftest-output.log'], { mod: m1.exports });
    const m1n2 = g9Probe(['cmd/prfrail/foo.tmp'], { mod: m1.exports });
    const m1n3 = g9Probe(['docs/backup.bak'], { mod: m1.exports });
    check(
      'T82 M1 the shape regex is load-bearing: /(?!x)x/ turns N1/N2/N3 green',
      m1.applied === true &&
        m1.identical === true &&
        [m1n1, m1n2, m1n3].every((p) => p.verdict === 'PASS' && p.findings === 0),
      'applied=' +
        m1.applied +
        ' identical=' +
        m1.identical +
        ' verdicts=' +
        JSON.stringify([m1n1.verdict, m1n2.verdict, m1n3.verdict])
    );

    // M2: delete the whitelist exemption branch. P3 must flip to FAIL.
    const m2 = loadMutatedModule(
      G9_SOURCE,
      '      if (isWhitelisted(entries, p)) {\n        excluded++;\n        continue;\n      }\n',
      '',
      'g9-whitelist-branch'
    );
    const m2p3 = g9Probe(['tools/gates/g9-probe/allowed.log'], {
      mod: m2.exports,
      whitelist: [
        {
          match: 'tools/gates/g9-probe/allowed.log',
          file: 'tools/gates/g9-probe/allowed.log',
          reason: 'T82 probe: registration must be load-bearing',
        },
      ],
    });
    check(
      'T82 M2 the whitelist exemption is load-bearing: deleting it turns P3 red',
      m2.applied === true && m2.identical === true && m2p3.verdict === 'FAIL' && m2p3.findings === 1,
      'applied=' + m2.applied + ' identical=' + m2.identical + ' verdict=' + m2p3.verdict + ' :: ' + m2p3.detail
    );

    // M3: delete the evidence-tree exclusion. P2 must flip to FAIL.
    const m3 = loadMutatedModule(
      G9_SOURCE,
      '      if (inTree(p)) {\n        excluded++;\n        continue;\n      }\n',
      '',
      'g9-evidence-branch'
    );
    const m3p2 = g9Probe(['docs/validation/evidence/legacy.log'], { mod: m3.exports });
    check(
      'T82 M3 the evidence-tree exclusion is load-bearing: deleting it turns P2 red',
      m3.applied === true && m3.identical === true && m3p2.verdict === 'FAIL' && m3p2.findings === 1,
      'applied=' + m3.applied + ' identical=' + m3.identical + ' verdict=' + m3p2.verdict + ' :: ' + m3p2.detail
    );

    // M4: turn the `!== tmp/.gitkeep` guard into an unconditional skip. N4 must flip to
    // PASS, proving the root guard (not some other branch) catches `tmp/x.log`.
    const m4 = loadMutatedModule(G9_SOURCE, "if (key !== TMP_ROOT_KEEP) bad.push('tmp-root: ' + p);", '/* unconditional skip */', 'g9-tmpkeep-guard');
    const m4n4 = g9Probe(['tmp/x.log'], { mod: m4.exports });
    check(
      'T82 M4 the tmp/.gitkeep guard is load-bearing: an unconditional skip turns N4 green',
      m4.applied === true && m4.identical === true && m4n4.verdict === 'PASS' && m4n4.findings === 0,
      'applied=' + m4.applied + ' identical=' + m4.identical + ' verdict=' + m4n4.verdict + ' :: ' + m4n4.detail
    );

    // Restore anchors: the shipped module is untouched and still judges the same probes.
    check(
      'T83 G9 restore: g9.js is byte-identical and the cached module keeps N1 red / P2 green / P4 green',
      fs.readFileSync(G9_SOURCE).equals(G9_BEFORE) &&
        g9Probe(['tools/foo/selftest-output.log']).verdict === 'FAIL' &&
        g9Probe(['docs/validation/evidence/legacy.log']).verdict === 'PASS' &&
        g9Probe(['tmp/.gitkeep']).verdict === 'PASS',
      JSON.stringify({
        n1: g9Probe(['tools/foo/selftest-output.log']).verdict,
        p2: g9Probe(['docs/validation/evidence/legacy.log']).verdict,
        p4: g9Probe(['tmp/.gitkeep']).verdict,
      })
    );
  }

  // ---- T84: OB-97 (v1.40) - the language-tag continuation set includes `:`, so the
  // second colon in `lang:zh:en` / the trailing colon in `lang:zh:` no longer truncates
  // the token into the legal prefix `lang:zh`.
  {
    const CN = 'docs/t027/probe-g6-6-t84.md';
    const ROW = '### 12.4 观察项台账\n\n| OB-1 | d | x | 观察中 |\n';
    const gi = G6.internals;
    const run = (head, file) => {
      try {
        return { res: g66Probe(file || CN, head + ROW), err: null };
      } catch (e) {
        return { res: null, err: e };
      }
    };
    const unknown = (o, tag) =>
      !!o.err && o.err instanceof UsageError && /unknown language tag/.test(o.err.message) && o.err.message.indexOf('`' + tag + '`') >= 0;
    const why = (o) => (o.err ? 'err=' + o.err.message : 'verdict=' + (o.res ? o.res.verdict : 'NONE'));

    const normal = gi.declaredLang(['`lang:zh`'], CN);
    check(
      'T84 OB-97 positive: the widened continuation set leaves the ordinary declaration intact (`lang:zh` still declares zh)',
      normal === 'cn',
      'declared=' + normal
    );

    const terminator = run('`lang:zh`，zh\n');
    check(
      'T84 OB-97 positive: a fullwidth comma still terminates the token, so `lang:zh，` stays legal',
      !terminator.err && !!terminator.res && terminator.res.verdict === 'PASS' && terminator.res.findings === 0,
      why(terminator)
    );

    const colonEn = run('`lang:zh:en`\n');
    check(
      'T84 OB-97 negative: `lang:zh:en` is consumed whole and rejected (it used to truncate to the legal `lang:zh`)',
      unknown(colonEn, 'lang:zh:en'),
      why(colonEn)
    );

    const colonBare = run('`lang:zh:`\n');
    check(
      'T84 OB-97 negative: a trailing colon belongs to the token, so `lang:zh:` is rejected',
      unknown(colonBare, 'lang:zh:'),
      why(colonBare)
    );

    const coexist = run(LANG_TAG_ZH + '`lang:zh:`\n');
    check(
      'T84 OB-97 negative: coexistence (`lang:zh` plus `lang:zh:`) is fail-closed',
      unknown(coexist, 'lang:zh:'),
      why(coexist)
    );

    const mut = loadMutatedModule(G6_SOURCE, G6_LANG_TAG_CONT, 'const LANG_TAG_CONT_RE = /[A-Za-z0-9._-]/;', 'ob97-colon');
    const blind = run('`lang:zh:en`\n');
    const blindMut = (() => {
      try {
        return { res: g66Probe(CN, '`lang:zh:en`\n' + ROW, mut.exports), err: null };
      } catch (e) {
        return { res: null, err: e };
      }
    })();
    check(
      'T84 OB-97 mutation applied + load-bearing: with the pre-OB-97 charset the SAME `lang:zh:en` header passes again',
      mut.applied === true && !blindMut.err && blindMut.res.verdict === 'PASS',
      'applied=' + mut.applied + ' ' + why(blindMut)
    );

    check(
      'T84 OB-97 restore: g6.js is byte-identical after the mutation window and the cached module rejects `lang:zh:en` again',
      mut.identical === true && unknown(blind, 'lang:zh:en'),
      'identical=' + mut.identical + ' ' + why(blind)
    );
  }

  // ---- T85: G6-7 (OB-32) - a declaration on an added §0.3 changelog line must name an
  // ID that exists in the same document's §12.4 / appendix-C ledger. The narrowing to
  // §0.3-only targets and whole-ledger evidence is the prerequisite-gate-3 result (63
  // historical false positives under the strict "touched this change set" form, 0 after
  // the narrowing). Four positives pin the two evidence faces, the exclusion markers and
  // the region boundary; the negative pins the missing ID; two mutations prove the verb
  // test and the evidence test are load-bearing; two boundary checks pin the token-boundary
  // lookbehind (v1.40: `ADR-027` must not be carved into a `DR-027` declaration).
  {
    const P = 'docs/t027/probe-g6-7.md';
    const doc = (o) =>
      [
        '### 0.3 变更日志',
        '',
        '| 版本 | 日期 | 变更 | 受影响的在飞切片 |',
        '|---|---|---|---|',
        o.log,
        '',
        '## 1. body',
        '',
        o.body || '(none)',
        '',
        '### 12.4 观察项台账',
        '',
        '| # | 登记日 | 现象 | 处置状态 |',
        '|---|---|---|---|',
        o.ledger,
        '',
        '### 12.5 缺口与未来扩展',
        '',
        '(none)',
        '',
        '### C.0 slice',
        '',
        o.apx || '- 交付物：none',
        '',
        '### C.1 compare',
        '',
        '(none)',
      ].join('\n');

    const p1 = doc({ log: '| v1.1 | 2026-01-01 | 登记 OB-901 as observed |', ledger: '| OB-901 | 2026-01-01 | x | 观察中 |' });
    const r1 = g67Probe(P, p1);
    check(
      'T85 G6-7 positive: a §0.3 declaration whose ID exists in the §12.4 ledger passes',
      r1.verdict === 'PASS' && r1.findings === 0,
      'verdict=' + r1.verdict + ' findings=' + r1.findings + ' :: ' + r1.detail
    );

    const p2 = doc({ log: '| v1.1 | 2026-01-01 | SW-901 落地 |', ledger: '| OB-901 | 2026-01-01 | x | 观察中 |', apx: '- 交付物：SW-901' });
    const r2 = g67Probe(P, p2, null, { added: [1, 2, 3, 4, 5] });
    check(
      'T85 G6-7 positive: a PRE-EXISTING (not added) appendix-C ledger line still satisfies the declaration',
      r2.verdict === 'PASS' && r2.findings === 0,
      'verdict=' + r2.verdict + ' findings=' + r2.findings + ' :: ' + r2.detail
    );

    const p3 = doc({ log: '| v1.1 | 2026-01-01 | 示例：登记 OB-902 |', ledger: '| OB-901 | 2026-01-01 | x | 观察中 |' });
    const r3 = g67Probe(P, p3);
    const p3neg = doc({ log: '| v1.1 | 2026-01-01 | 本片不新增、不删除；OB-905 保持待议 |', ledger: '| OB-901 | 2026-01-01 | x | 观察中 |' });
    const r3neg = g67Probe(P, p3neg);
    check(
      'T85 G6-7 positive: an exclusion-marker line and a NEGATED verb (`不新增 … OB-905`) are not judged',
      r3.verdict === 'PASS' && r3.findings === 0 && r3neg.verdict === 'PASS' && r3neg.findings === 0,
      'marker=' + r3.verdict + '/' + r3.findings + ' negated=' + r3neg.verdict + '/' + r3neg.findings
    );

    const p4 = doc({ log: '| v1.1 | 2026-01-01 | nothing |', ledger: '| OB-901 | 2026-01-01 | x | 观察中 |', body: '登记 OB-903 in the body' });
    const r4 = g67Probe(P, p4);
    check(
      'T85 G6-7 positive: a declaration outside the §0.3 region is not judged',
      r4.verdict === 'PASS' && r4.findings === 0,
      'verdict=' + r4.verdict + ' findings=' + r4.findings + ' :: ' + r4.detail
    );

    const n1 = doc({ log: '| v1.1 | 2026-01-01 | 登记 OB-904 as observed |', ledger: '| OB-901 | 2026-01-01 | x | 观察中 |' });
    const rn = g67Probe(P, n1);
    check(
      'T85 G6-7 negative: a declared ID with no ledger row anywhere fails and the finding names the ID',
      rn.verdict === 'FAIL' && rn.findings === 1 && rn.detail.indexOf('OB-904') >= 0,
      'verdict=' + rn.verdict + ' findings=' + rn.findings + ' :: ' + rn.detail
    );

    const m1 = loadMutatedModule(G6_SOURCE, '      verb = vm[0];', '      verb = null;', 'g67-verb-test');
    const rm1 = g67Probe(P, n1, m1.exports);
    check(
      'T85 G6-7 mutation applied + load-bearing: disabling the verb test turns the same negative case green',
      m1.applied === true && m1.identical === true && rm1.verdict === 'PASS' && rm1.findings === 0,
      'applied=' + m1.applied + ' identical=' + m1.identical + ' verdict=' + rm1.verdict + ' findings=' + rm1.findings
    );

    const m2 = loadMutatedModule(G6_SOURCE, '          if (evidence.some((ln) => ln !== n)) continue;', '          if (true) continue;', 'g67-ledger-test');
    const rm2 = g67Probe(P, n1, m2.exports);
    check(
      'T85 G6-7 mutation applied + load-bearing: ignoring the ledger evidence turns the same negative case green',
      m2.applied === true && m2.identical === true && rm2.verdict === 'PASS' && rm2.findings === 0,
      'applied=' + m2.applied + ' identical=' + m2.identical + ' verdict=' + rm2.verdict + ' findings=' + rm2.findings
    );

    check(
      'T85 G6-7 restore: g6.js is byte-identical after both mutation windows and the shipped module still fails the same negative case',
      m1.identical === true && m2.identical === true && g67Probe(P, n1).verdict === 'FAIL',
      'identical=' + (m1.identical && m2.identical) + ' verdict=' + g67Probe(P, n1).verdict
    );

    // Boundary (v1.40). A longer token must not be carved into an ID key: with the
    // boundary-less form `ADR-027` yielded a `DR-027` declaration with no ledger row, so
    // this PASS is exactly the payload the fix changes (the old form FAILs with 1 finding).
    const b1 = doc({ log: '| v1.1 | 2026-01-01 | 登记 ADR-027 |', ledger: '| OB-901 | 2026-01-01 | x | 观察中 |' });
    const rb1 = g67Probe(P, b1);
    check(
      'T85 G6-7 boundary: `ADR-027` is not a `DR-027` declaration and the line is not judged',
      rb1.verdict === 'PASS' && rb1.findings === 0,
      'verdict=' + rb1.verdict + ' findings=' + rb1.findings + ' :: ' + rb1.detail
    );

    // The boundary must not over-narrow: the real ID on the same line is still declared
    // exactly once (the old form produced TWO findings, `DR-028` and `OB-103`).
    const b2 = doc({ log: '| v1.1 | 2026-01-01 | 登记 ADR-028 与 OB-103 |', ledger: '| OB-901 | 2026-01-01 | x | 观察中 |' });
    const rb2 = g67Probe(P, b2);
    check(
      'T85 G6-7 boundary: `登记 ADR-028 与 OB-103` yields exactly one declaration (OB-103)',
      rb2.verdict === 'FAIL' && rb2.findings === 1 && rb2.detail.indexOf('OB-103') >= 0,
      'verdict=' + rb2.verdict + ' findings=' + rb2.findings + ' :: ' + rb2.detail
    );
  }

  // ---- T86: G5-d (OB-30) - the section 2.6 five-key frontmatter contract on changed
  // role files. Three positives (complete file, extra keys, non-target path), three
  // negatives (missing / duplicate / empty-or-absent frontmatter), one mutation and one
  // restore.
  {
    const AG = '.github/agents/probe-g5d.agent.md';
    const role = (o) =>
      [
        '---',
        'name: ' + (o.name === undefined ? 'probe-role' : o.name),
        'description: ' + (o.description === undefined ? '"probe role"' : o.description),
        'tools: ' + (o.tools === undefined ? "['read', 'search']" : o.tools),
        'user-invocable: ' + (o.invocable === undefined ? 'false' : o.invocable),
        ...(o.target === null ? [] : ['target: ' + (o.target === undefined ? 'vscode' : o.target)]),
        '---',
        '',
        '# body',
      ].join('\n');

    const ok = role({});
    const p1 = g5dProbe({ [AG]: ok });
    check(
      'T86 G5-d positive: a role file carrying the five §2.6 keys exactly once passes',
      p1.verdict === 'PASS' && p1.findings === 0,
      'verdict=' + p1.verdict + ' findings=' + p1.findings + ' :: ' + p1.detail
    );

    const extra = ok.replace('\n---\n\n# body', "\nmodel: 'Some Model (vendor)'\n---\n\n# body");
    const p2 = g5dProbe({ [AG]: extra });
    check(
      'T86 G5-d positive: an EXTRA key is not judged (model stays with G5-a / G5-b)',
      p2.verdict === 'PASS' && p2.findings === 0,
      'verdict=' + p2.verdict + ' findings=' + p2.findings + ' :: ' + p2.detail
    );

    const p3 = g5dProbe({ 'docs/probe-g5d.md': '# no frontmatter at all' });
    check(
      'T86 G5-d positive: a non-agent path is not a target (INFO, never a vacuous PASS claim)',
      p3.verdict === 'PASS' && /no changed/.test(p3.detail),
      'verdict=' + p3.verdict + ' :: ' + p3.detail
    );

    const n1text = role({ target: null });
    const n1 = g5dProbe({ [AG]: n1text });
    check(
      'T86 G5-d negative: a missing `target` key fails and the finding names it',
      n1.verdict === 'FAIL' && n1.findings === 1 && n1.detail.indexOf('target') >= 0,
      'verdict=' + n1.verdict + ' findings=' + n1.findings + ' :: ' + n1.detail
    );

    const n2text = role({}).replace("tools: ['read', 'search']", "tools: ['read', 'search']\ntools: ['read']");
    const n2 = g5dProbe({ [AG]: n2text });
    check(
      'T86 G5-d negative: a duplicated `tools` key fails (exactly once required)',
      n2.verdict === 'FAIL' && n2.findings === 1 && /occurs 2 times/.test(n2.detail),
      'verdict=' + n2.verdict + ' findings=' + n2.findings + ' :: ' + n2.detail
    );

    const n3empty = g5dProbe({ [AG]: role({ description: '""' }) });
    const n3absent = g5dProbe({ [AG]: '# body without a fence' });
    check(
      'T86 G5-d negative: an empty value and an absent frontmatter both fail',
      n3empty.verdict === 'FAIL' &&
        /empty value/.test(n3empty.detail) &&
        n3absent.verdict === 'FAIL' &&
        /frontmatter missing/.test(n3absent.detail),
      'empty=' + n3empty.detail + ' absent=' + n3absent.detail
    );

    const m1 = loadMutatedCriteria(
      G5D_SOURCE,
      "const REQUIRED_KEYS = ['name', 'description', 'tools', 'user-invocable', 'target'];",
      "const REQUIRED_KEYS = ['name', 'description', 'tools', 'user-invocable'];",
      'g5d-required-keys'
    );
    const rm1 = g5dProbe({ [AG]: n1text }, { mod: m1.exports });
    check(
      'T86 G5-d mutation applied + load-bearing: removing `target` from the required set turns the missing-target case green',
      m1.applied === true && m1.identical === true && rm1.verdict === 'PASS' && rm1.findings === 0,
      'applied=' + m1.applied + ' identical=' + m1.identical + ' verdict=' + rm1.verdict + ' findings=' + rm1.findings
    );

    check(
      'T86 G5-d restore: g5d.js is byte-identical and the shipped module still fails the missing-target case',
      m1.identical === true && g5dProbe({ [AG]: n1text }).verdict === 'FAIL',
      'verdict=' + g5dProbe({ [AG]: n1text }).verdict
    );
  }

  // ---- T87: G9-e (OB-77) - every `tmp/`-prefixed reference on an added line must be
  // resolvable; an unresolvable one is INFO, never red. Five positives pin the two
  // resolver branches, the bare `tmp/` boundary, the exclusion markers and the evidence
  // tree; the negative pins the informational (non-red) record; one mutation and one
  // restore prove the resolver test is load-bearing.
  {
    const P = 'docs/t027/probe-g9e.md';
    const repoRoot = selftestRepoRoot();
    const treeResolve = (p) => resolveRepoArtifact(repoRoot, 'tree', null, p);
    const headResolve = (p) => resolveRepoArtifact(repoRoot, 'range', 'HEAD', p);
    const summaryOf = (probe) => {
      const r = probe.infos.find((x) => /summary/.test(x.label));
      return r ? r.detail : 'NO SUMMARY';
    };
    const mk = (text, opts) =>
      g9Probe([P], Object.assign({ markdown: [P], texts: new Map([[P, text]]), resolve: treeResolve }, opts || {}));

    const p1 = mk('see `tmp/.gitkeep` here');
    check(
      'T87 G9-e positive: a tracked tmp/ artifact resolves in tree scope (disk + index)',
      p1.verdict === 'PASS' && /0 unresolvable$/.test(summaryOf(p1)),
      'verdict=' + p1.verdict + ' :: ' + summaryOf(p1)
    );

    const p2 = mk('see tmp/ only');
    check(
      'T87 G9-e positive: a bare `tmp/` has no path segment and is not judged',
      p2.verdict === 'PASS' && /0 reference\(s\)/.test(summaryOf(p2)),
      'verdict=' + p2.verdict + ' :: ' + summaryOf(p2)
    );

    const p3 = mk('示例：tmp/ghost/x.log');
    check(
      'T87 G9-e positive: an exclusion-marker line is skipped',
      p3.verdict === 'PASS' && /0 reference\(s\)/.test(summaryOf(p3)),
      'verdict=' + p3.verdict + ' :: ' + summaryOf(p3)
    );

    const E = 'docs/validation/evidence/probe-g9e/NOTE.md';
    const p4 = g9Probe([E], { markdown: [E], texts: new Map([[E, 'tmp/ghost/x.log']]), resolve: treeResolve });
    check(
      'T87 G9-e positive: the frozen evidence tree is excluded from the reference scan',
      p4.verdict === 'PASS' && /0 reference\(s\)/.test(summaryOf(p4)),
      'verdict=' + p4.verdict + ' :: ' + summaryOf(p4)
    );

    const p5 = mk('see `tmp/.gitkeep` at the endpoint', { resolve: headResolve });
    check(
      'T87 G9-e positive: the range/ci branch resolves at the endpoint revision (HEAD:tmp/.gitkeep)',
      p5.verdict === 'PASS' && /0 unresolvable$/.test(summaryOf(p5)),
      'verdict=' + p5.verdict + ' :: ' + summaryOf(p5)
    );

    const pn = mk('see tmp/ghost/x.log here');
    check(
      'T87 G9-e negative: an unresolvable reference is INFO (G9 stays PASS) and the record names the path',
      pn.verdict === 'PASS' &&
        pn.infos.some((r) => r.detail.indexOf('tmp/ghost/x.log') >= 0) &&
        /1 unresolvable$/.test(summaryOf(pn)),
      'verdict=' + pn.verdict + ' :: ' + summaryOf(pn) + ' :: ' + pn.infos.map((r) => r.detail).join(' | ')
    );

    const m1 = loadMutatedModule(G9_SOURCE, '        if (r && r.ok) continue;', '        if (true) continue;', 'g9e-resolver-test');
    const pm1 = g9Probe([P], {
      mod: m1.exports,
      markdown: [P],
      texts: new Map([[P, 'see tmp/ghost/x.log here']]),
      resolve: treeResolve,
    });
    check(
      'T87 G9-e mutation applied + load-bearing: accepting every reference makes the informational record disappear',
      m1.applied === true && m1.identical === true && !pm1.infos.some((r) => r.detail.indexOf('tmp/ghost/x.log') >= 0),
      'applied=' + m1.applied + ' identical=' + m1.identical + ' :: ' + pm1.infos.map((r) => r.detail).join(' | ')
    );

    const pRestored = mk('see tmp/ghost/x.log here');
    check(
      'T87 G9-e restore: g9.js is byte-identical and the shipped module emits the informational record again',
      m1.identical === true && pRestored.infos.some((r) => r.detail.indexOf('tmp/ghost/x.log') >= 0),
      'identical=' + m1.identical + ' :: ' + summaryOf(pRestored)
    );
  }

  // ---- T88: G3(a.2) seventh/eighth shapes are RECORD-ONLY (prerequisite gates 1 and 2).
  // Both shapes were downgraded: the CN directive pair carries 16 deliberate CJK-space
  // forms (section labels, term separation) and historical bilingual commits break the
  // per-line triplet multiset (measured on c6ada79 / 2d6a8e4). These three assertions pin
  // the decision mechanically: the six implemented shapes still catch their own drift,
  // while a seventh-shape-only or eighth-shape-only drift stays PASS.
  {
    const CNP = 'docs/DELIVERY_DIRECTIVE.md';
    const ENP = 'docs/DELIVERY_DIRECTIVE_EN.md';
    const base = {
      key: CNP,
      changed: [CNP, ENP],
      numstat: { [CNP]: [3, 0], [ENP]: [3, 0] },
      existing: [],
    };
    const same = '# t\n\n**a**\n';

    const control = g3aEdgeProbe(
      Object.assign({}, base, { texts: { [CNP]: same.split('\n'), [ENP]: same.split('\n') } })
    );
    check(
      'T88 G3(a.2) control: an equal synthetic directive pair stays green (no per-pair FAIL record)',
      control.a === 'PASS' && control.a2 === 'ABSENT',
      'a=' + control.a + ' a2=' + control.a2 + ' :: ' + control.detail
    );

    const seventh = g3aEdgeProbe(
      Object.assign({}, base, {
        texts: { [CNP]: '# t\n\n中 文\n'.split('\n'), [ENP]: '# t\n\n中文\n'.split('\n') },
      })
    );
    check(
      'T88 G3(a.2) seventh shape (CJK inter-character space) is record-only: a drift with all six shapes equal stays PASS',
      seventh.a === 'PASS' && seventh.a2 === 'ABSENT',
      'a=' + seventh.a + ' a2=' + seventh.a2
    );

    const eighth = g3aEdgeProbe(
      Object.assign({}, base, {
        texts: {
          [CNP]: '# t\n\n**a**\n**b**\n'.split('\n'),
          [ENP]: '# t\n\na\n****b****\n'.split('\n'),
        },
      })
    );
    check(
      'T88 G3(a.2) eighth shape (per-line triplet multiset) is record-only: a compensating drift with equal totals stays PASS',
      eighth.a === 'PASS' && eighth.a2 === 'ABSENT',
      'a=' + eighth.a + ' a2=' + eighth.a2
    );
  }

  // ---- T90: the concurrent scheduler keeps report order while letting a criterion await
  // (OB-113 sub-item 2). It runs GATE.runCriteriaConcurrent itself, so a regression inside
  // gate.js - not a local re-derivation - is what turns these assertions red. It also pins the
  // --skip-base guard order (7 r1 finding 1: the guard must precede the --help early return).
  // (Id renumbered from T81 in 7 r1: T80-T83 already belong to the G9-c temp-artifact guard.)
  {
    const GATE = gateApi();
    const helpOnly = await GATE.main(['node', 'gate', '--help']);
    check('T90 --help on its own still exits 0 with the usage text',
      helpOnly.code === 0 && typeof helpOnly.stdout === 'string' && helpOnly.stdout.length > 0,
      'code=' + helpOnly.code + ' stdout_len=' + (helpOnly.stdout || '').length);
    const helpSkip = await GATE.main(['node', 'gate', '--help', '--skip-base']);
    check('T90 the --skip-base guard fires before the --help early return (no combination escapes it)',
      helpSkip.code === 2 && /--skip-base is only valid together with --all/.test(helpSkip.error || ''),
      'code=' + helpSkip.code + ' error=' + JSON.stringify(helpSkip.error || '').slice(0, 90));
    let inFlight = 0;
    let maxInFlight = 0;
    // Completion order, not wall clock: a timing threshold is not portable across CI runners
    // (DR-1: the Windows runner once needed 612 ms for a 0 ms + 150 ms + 150 ms plan, so the
    // old `elapsed < 280` assertion went red on unchanged code). The order below is what
    // distinguishes concurrency from a serial loop: under a serial loop C cannot END before A
    // ends, because C is not even started until A has resolved.
    const events = [];
    const delayed = (id, ids, delayMs) => ({
      id,
      label: id,
      run: (ctx, out) =>
        new Promise((resolve) => {
          inFlight++;
          maxInFlight = Math.max(maxInFlight, inFlight);
          events.push(id + '-start');
          setTimeout(() => {
            inFlight--;
            for (const r of ids) out.rec(r, 'PASS', r, id);
            events.push(id + '-end');
            resolve();
          }, delayMs);
        }),
    });
    // Synchronous twin of `delayed`, used by the reject-path assertion below.
    const mkSync = (id) => ({
      id,
      label: id,
      run: (ctx, out) => out.rec(id + '-rec', 'PASS', id + '-rec', 'sync'),
    });
    const asyncMap = {
      A: delayed('A', ['A-1', 'A-2'], 150),
      B: delayed('B', ['B-1'], 150),
      C: delayed('C', ['C-1'], 0),
    };
    const asyncOut = createReport();
    await GATE.runCriteriaConcurrent(['A', 'B', 'C'], asyncMap, {}, asyncOut);
    check('T90 concurrent scheduling keeps every record in plan order',
      asyncOut.records.map((r) => r.id).join(',') === 'A-1,A-2,B-1,C-1',
      'order=' + asyncOut.records.map((r) => r.id).join(','));
    check('T90 the 0 ms criterion ends before the 150 ms one that started first (completion order proves overlap)',
      events.indexOf('C-end') >= 0 &&
        events.indexOf('C-end') < events.indexOf('A-end') &&
        events.indexOf('B-start') < events.indexOf('A-end'),
      'events=' + events.join(','));
    check('T90 two async criteria are pending at the same moment (impossible under a serial loop)',
      maxInFlight >= 2, 'maxInFlight=' + maxInFlight);
    const syncMap = {
      S1: { id: 'S1', label: 'S1', run: (ctx, out) => out.rec('S1-rec', 'PASS', 'S1-rec', 'sync') },
      S2: { id: 'S2', label: 'S2', run: (ctx, out) => out.rec('S2-rec', 'PASS', 'S2-rec', 'sync') },
    };
    const syncOut = createReport();
    await GATE.runCriteriaConcurrent(['S2', 'S1'], syncMap, {}, syncOut);
    check('T90 synchronous criteria go through the same scheduler and keep plan order',
      syncOut.records.map((r) => r.id).join(',') === 'S2-rec,S1-rec',
      'order=' + syncOut.records.map((r) => r.id).join(','));
    // T90: a rejecting criterion rejects the whole plan run and leaks no records.
    let t90Leaked = 0;
    const t90Bad = { id: 'BAD', run: () => Promise.reject(new Error('boom')) };
    const t90Out = createReport();
    let t90Rejected = false;
    try {
      await GATE.runCriteriaConcurrent(['OK', 'BAD'], { OK: mkSync('OK'), BAD: t90Bad }, {}, t90Out);
    } catch (e) {
      t90Rejected = true;
    }
    t90Leaked = t90Out.records.length;
    check('T90 a rejecting criterion rejects the plan and writes no partial records',
      t90Rejected === true && t90Leaked === 0, 'rejected=' + t90Rejected + ' records=' + t90Leaked);
  }

  // ---- T91: G6-8 (P24 GATES-CLEANUP) - DR numbers must be minted once and every
  // reference must name a registered id. The token rule is the load-bearing piece:
  // `ADR-027` must not be carved into `DR-027`, and a three-digit `DR-027` produces no
  // token at all (it is an ADR-domain number and is caught on the MINT face instead).
  // Six positives pin the four structured faces and the no-premise record; three
  // negatives pin collision / three-digit / dangling reference; three mutations and one
  // restore prove each guard - not some unrelated branch - is what turns them red.
  {
    const SLCN = 'docs/t027/REMAINING_SLICES.md';
    const SLEN = 'docs/t027/REMAINING_SLICES_EN.md';
    const VF = 'docs/validation/probe-g6-8.md';
    const mintRows = (ids) => ids.map((id) => '| **DR-' + id + '** | probe row ' + id + ' | src |');
    const slicesDoc = (ids) =>
      ['# probe', '', '## defect table', '', '| id | symptom | source |', '|---|---|---|'].concat(mintRows(ids)).concat(['']).join('\n');
    const valDoc = (row) => ['# probe', '', '| id | a | b |', '|---|---|---|', row, ''].join('\n');
    // Registered set of the probe docs = minted {2,3} ∪ seeds {1,8,10}.
    const base = () => ({ [SLCN]: slicesDoc([2, 3]), [SLEN]: slicesDoc([2, 3]) });

    // Positive: two distinct mint rows, all lines added.
    const p1 = g68Probe(base(), { changed: [SLCN] });
    check(
      'T91 G6-8 positive: distinct mint rows on added lines pass and the record names the registered set',
      p1.verdict === 'PASS' && p1.findings === 0 && /registered DR set \{1,2,3,8,10\}/.test(p1.detail),
      'verdict=' + p1.verdict + ' findings=' + p1.findings + ' :: ' + p1.detail
    );

    // Negative ①: a second mint row carrying an existing number.
    const dupText = slicesDoc([2, 3]) + '| **DR-2** | duplicate mint | src |\n';
    const n1 = g68Probe({ [SLCN]: dupText, [SLEN]: slicesDoc([2, 3]) }, { changed: [SLCN], added: { [SLCN]: [9] } });
    check(
      'T91 G6-8 negative: a mint row that reuses a registered number fails and names BOTH line numbers',
      n1.verdict === 'FAIL' && n1.findings === 1 && /DR-2/.test(n1.detail) && /:9 /.test(n1.detail) && /collides with line 7/.test(n1.detail),
      'verdict=' + n1.verdict + ' findings=' + n1.findings + ' :: ' + n1.detail
    );

    // Negative ②: a three-digit id in the mint cell (the ADR domain).
    const threeDoc = slicesDoc([2, 3]) + '| **DR-027** | three digits | src |\n';
    const n2 = g68Probe({ [SLCN]: threeDoc, [SLEN]: slicesDoc([2, 3]) }, { changed: [SLCN], added: { [SLCN]: [9] } });
    check(
      'T91 G6-8 negative: a three-digit id in the mint cell fails as `三位 = ADR 域`',
      n2.verdict === 'FAIL' && n2.findings === 1 && /DR-027/.test(n2.detail) && /ADR 域/.test(n2.detail),
      'verdict=' + n2.verdict + ' findings=' + n2.findings + ' :: ' + n2.detail
    );

    // Negative ③: a reference row naming an id nobody minted.
    const n3 = g68Probe(Object.assign(base(), { [VF]: valDoc('| DR-42 | x | y |') }), { changed: [VF] });
    check(
      'T91 G6-8 negative: a reference to an unregistered id fails and names the id',
      n3.verdict === 'FAIL' && n3.findings === 1 && /DR-42/.test(n3.detail) && /not registered/.test(n3.detail),
      'verdict=' + n3.verdict + ' findings=' + n3.findings + ' :: ' + n3.detail
    );

    // Positive: a range cell is tokenised (DR-2 and DR-3 judged separately, contiguity not judged).
    const p2 = g68Probe(Object.assign(base(), { [VF]: valDoc('| DR-2 至 DR-3 | x | y |') }), { changed: [VF] });
    check(
      'T91 G6-8 positive: every token of a range cell is judged on its own (refs=2, both registered)',
      p2.verdict === 'PASS' && p2.findings === 0 && /refs 2\)/.test(p2.detail),
      'verdict=' + p2.verdict + ' findings=' + p2.findings + ' :: ' + p2.detail
    );

    // Positive: `ADR-027` and a three-digit `DR-027` inside a reference cell yield no token.
    const p3 = g68Probe(Object.assign(base(), { [VF]: valDoc('| DR-2 | ADR-027 / ADR-028 / DR-027 |') }), { changed: [VF] });
    check(
      'T91 G6-8 positive: `ADR-027` and a three-digit `DR-027` mint no token (refs=1, only DR-2 judged)',
      p3.verdict === 'PASS' && p3.findings === 0 && /refs 1\)/.test(p3.detail),
      'verdict=' + p3.verdict + ' findings=' + p3.findings + ' :: ' + p3.detail
    );

    // Face D anchor: the same unregistered id is judged inside a registration bullet and
    // ignored in a prose bullet that carries no opening bracket.
    const dOn = g68Probe(Object.assign(base(), { [VF]: valDoc('- **DR-42（位断言强度）**：probe') }), { changed: [VF] });
    const dOff = g68Probe(Object.assign(base(), { [VF]: valDoc('- **DR-42 位断言强度…**：probe') }), { changed: [VF] });
    check(
      'T91 G6-8 positive: the bullet face is bracket-anchored (DR-42 judged with `（`, ignored without)',
      dOn.verdict === 'FAIL' && dOn.findings === 1 && dOff.verdict === 'PASS' && dOff.findings === 0,
      'bracketed=' + dOn.verdict + '/' + dOn.findings + ' prose=' + dOff.verdict + '/' + dOff.findings
    );

    // Premise: no target document in the change set is the same "no premise" record G6-7 emits.
    const p4 = g68Probe(base(), { changed: ['docs/README.md'] });
    check(
      'T91 G6-8 premise: with no target document the record is a PASS over 0 scanned lines (never a crash)',
      p4.verdict === 'PASS' && p4.findings === 0 && /scanned 0, refs 0/.test(p4.detail),
      'verdict=' + p4.verdict + ' findings=' + p4.findings + ' :: ' + p4.detail
    );

    // Mutations: each guard must be load-bearing.
    const m1 = loadMutatedModule(G6_SOURCE, '            if (others.length) {', '            if (false) {', 'g68-uniqueness');
    const rm1 = g68Probe({ [SLCN]: dupText, [SLEN]: slicesDoc([2, 3]) }, { changed: [SLCN], added: { [SLCN]: [9] }, mod: m1.exports });
    check(
      'T91 G6-8 mutation applied + load-bearing: disabling the uniqueness test turns the collision case green',
      m1.applied === true && m1.identical === true && rm1.verdict === 'PASS' && rm1.findings === 0,
      'applied=' + m1.applied + ' identical=' + m1.identical + ' verdict=' + rm1.verdict + ' findings=' + rm1.findings
    );

    const m2 = loadMutatedModule(G6_SOURCE, '          if (m3) {', '          if (false) {', 'g68-three-digit');
    const rm2 = g68Probe({ [SLCN]: threeDoc, [SLEN]: slicesDoc([2, 3]) }, { changed: [SLCN], added: { [SLCN]: [9] }, mod: m2.exports });
    check(
      'T91 G6-8 mutation applied + load-bearing: disabling the three-digit test turns the DR-027 case green',
      m2.applied === true && m2.identical === true && rm2.verdict === 'PASS' && rm2.findings === 0,
      'applied=' + m2.applied + ' identical=' + m2.identical + ' verdict=' + rm2.verdict + ' findings=' + rm2.findings
    );

    const m3 = loadMutatedModule(G6_SOURCE, '          if (registered.has(id)) continue;', '          if (true) continue;', 'g68-membership');
    const rm3 = g68Probe(Object.assign(base(), { [VF]: valDoc('| DR-42 | x | y |') }), { changed: [VF], mod: m3.exports });
    check(
      'T91 G6-8 mutation applied + load-bearing: ignoring the registered set turns the dangling reference green',
      m3.applied === true && m3.identical === true && rm3.verdict === 'PASS' && rm3.findings === 0,
      'applied=' + m3.applied + ' identical=' + m3.identical + ' verdict=' + rm3.verdict + ' findings=' + rm3.findings
    );

    check(
      'T91 G6-8 restore: g6.js is byte-identical after all three mutation windows and the shipped module still fails both samples',
      m1.identical === true &&
        m2.identical === true &&
        m3.identical === true &&
        g68Probe(Object.assign(base(), { [VF]: valDoc('| DR-42 | x | y |') }), { changed: [VF] }).verdict === 'FAIL' &&
        g68Probe({ [SLCN]: dupText, [SLEN]: slicesDoc([2, 3]) }, { changed: [SLCN], added: { [SLCN]: [9] } }).verdict === 'FAIL',
      'identical=' + (m1.identical && m2.identical && m3.identical)
    );
  }

  // ---- T92: G7-f (P24 GATES-CLEANUP) - a changed ```sixstage transcript fence must hold
  // the ⑥ output contract: sections A-E once each in order, a closed-set `INDEPENDENT
  // SCAN` conclusion as the LAST non-empty line, and SEVERITY rows in section B exactly
  // when the conclusion is FINDINGS. The absence rule is read from the full report body:
  // a report naming `INDEPENDENT SCAN` without a fence is self-contradictory (FAIL), an
  // explicit skip declaration is a PASS, and neither is INFO (never a red for a criterion
  // that does not claim the existence obligation).
  {
    const sixDoc = (o) => {
      o = o || {};
      const letters = o.letters || ['A', 'B', 'C', 'D', 'E'];
      const body = o.body || ['scope: probe', 'no severity rows', 'x', 'y', 'z'];
      const out = ['# probe report', ''];
      if (o.fence !== false) out.push('```sixstage');
      letters.forEach((L, i) => {
        out.push('## Section ' + L);
        out.push(body[i] === undefined ? '-' : body[i]);
      });
      if (o.conclusion !== null) out.push(o.conclusion === undefined ? 'INDEPENDENT SCAN: PASS' : o.conclusion);
      if (o.note) out.push(o.note);
      if (o.fence !== false) out.push('```');
      if (o.tail) for (const t of o.tail) out.push(t);
      out.push('');
      return out.join('\n');
    };

    const g1 = g7fProbe(sixDoc());
    check(
      'T92 G7-f positive: five sections A→B→C→D→E plus a closed-set conclusion pass',
      g1.verdict === 'PASS' && g1.findings === 0,
      'verdict=' + g1.verdict + ' findings=' + g1.findings + ' :: ' + g1.detail
    );

    const gMissing = g7fProbe(sixDoc({ letters: ['A', 'B', 'D', 'E'] }));
    check(
      'T92 G7-f negative: a missing Section C fails and the detail names the sequence found',
      gMissing.verdict === 'FAIL' && gMissing.findings >= 1 && /ABDE/.test(gMissing.why),
      'verdict=' + gMissing.verdict + ' :: ' + gMissing.why
    );

    const gOrder = g7fProbe(sixDoc({ letters: ['A', 'B', 'D', 'C', 'E'] }));
    check(
      'T92 G7-f negative: a reordered pair (A B D C E) fails',
      gOrder.verdict === 'FAIL' && gOrder.findings >= 1 && /ABDCE/.test(gOrder.why),
      'verdict=' + gOrder.verdict + ' :: ' + gOrder.why
    );

    const gNote = g7fProbe(sixDoc({ note: 'note: must live outside the fence' }));
    check(
      'T92 G7-f negative: content after the conclusion line fails with the "note outside the fence" reason',
      gNote.verdict === 'FAIL' && /OUTSIDE the ```sixstage fence/.test(gNote.why),
      'verdict=' + gNote.verdict + ' :: ' + gNote.why
    );

    const sevRow = '| **High** | probe finding | 已闭合 |';
    const gSevPass = g7fProbe(sixDoc({ body: ['scope', sevRow, 'x', 'y', 'z'] }));
    const gPassFind = g7fProbe(sixDoc({ conclusion: 'INDEPENDENT SCAN: FINDINGS' }));
    check(
      'T92 G7-f negative: SEVERITY rows with PASS and FINDINGS with no SEVERITY row both fail',
      gSevPass.verdict === 'FAIL' && /must be FINDINGS/.test(gSevPass.why) && gPassFind.verdict === 'FAIL' && gPassFind.findings >= 1,
      'sev+pass=' + gSevPass.verdict + ' find+none=' + gPassFind.verdict + ' :: ' + gSevPass.why + ' || ' + gPassFind.why
    );

    const gSevFind = g7fProbe(sixDoc({ body: ['scope', sevRow, 'x', 'y', 'z'], conclusion: 'INDEPENDENT SCAN: FINDINGS' }));
    check(
      'T92 G7-f positive: SEVERITY rows with a FINDINGS conclusion pass (the pairing is not one-directional)',
      gSevFind.verdict === 'PASS' && gSevFind.findings === 0,
      'verdict=' + gSevFind.verdict + ' findings=' + gSevFind.findings + ' :: ' + gSevFind.detail
    );

    const gNoFence = g7fProbe(sixDoc({ fence: false }));
    check(
      'T92 G7-f negative: a report naming INDEPENDENT SCAN with no sixstage fence fails (self-contradictory)',
      gNoFence.verdict === 'FAIL' && /carries no ```sixstage fence/.test(gNoFence.why),
      'verdict=' + gNoFence.verdict + ' :: ' + gNoFence.why
    );

    const gSkip = g7fProbe(
      ['# probe report', '', '- ⑥ 跳过：本片无 ⑥ 独立扫描（用户裁定 PASS 口述转书面）', ''].join('\n'),
      null,
      // C-1: the waiver channel survives only for a report the change set MODIFIES.
      { record: { status: 'M', untracked: false } }
    );
    check(
      'T92 G7-f positive: a fixed-form skip declaration with no fence passes',
      gSkip.verdict === 'PASS' && gSkip.findings === 0,
      'verdict=' + gSkip.verdict + ' findings=' + gSkip.findings + ' :: ' + gSkip.detail
    );

    // Round-8 F1: a bare NEWLY ADDED report now FAILs (T102 ①), so the premise is pinned
    // on an EXISTING report (explicit M record) - the shape the INFO state still exists for.
    const gBare = g7fProbe(['# probe report', '', 'plain prose only', ''].join('\n'), null, {
      record: { status: 'M', untracked: false },
    });
    check(
      'T92 G7-f premise: an EXISTING report with neither fence, marker nor skip declaration is INFO, never FAIL',
      gBare.verdict === 'INFO' && gBare.findings === 0,
      'verdict=' + gBare.verdict + ' :: ' + gBare.detail
    );

    const m1 = loadMutatedModule(G7_SOURCE, '        if (seq !== SIXSTAGE_SECTION_SEQ) {', '        if (false) {', 'g7f-sections');
    const rm1 = g7fProbe(sixDoc({ letters: ['A', 'B', 'D', 'E'] }), m1.exports);
    check(
      'T92 G7-f mutation applied + load-bearing: disabling the section-sequence test turns the missing-C case green',
      m1.applied === true && m1.identical === true && rm1.verdict === 'PASS' && rm1.findings === 0,
      'applied=' + m1.applied + ' identical=' + m1.identical + ' verdict=' + rm1.verdict + ' findings=' + rm1.findings
    );

    check(
      'T92 G7-f restore: g7.js is byte-identical after the mutation window and the shipped module still fails the missing-C case',
      m1.identical === true && g7fProbe(sixDoc({ letters: ['A', 'B', 'D', 'E'] })).verdict === 'FAIL',
      'identical=' + m1.identical + ' verdict=' + g7fProbe(sixDoc({ letters: ['A', 'B', 'D', 'E'] })).verdict
    );
  }

  // ---- T93: G7-f conclusion-line face (5 r2 M5). Three assertions the earlier suite left
  // open: an out-of-set conclusion VALUE, a block carrying all five sections but NO
  // conclusion line (the real P23 breach shape), and the mutation proving the closed-set
  // test - not some neighbouring branch - is what turns the out-of-set value red.
  {
    const sixDoc = (o) => {
      o = o || {};
      const body = o.body || ['scope: probe', 'no severity rows', 'x', 'y', 'z'];
      const out = ['# probe report', '', '```sixstage'];
      ['A', 'B', 'C', 'D', 'E'].forEach((L, i) => {
        out.push('## Section ' + L);
        out.push(body[i] === undefined ? '-' : body[i]);
      });
      if (o.conclusion !== undefined) out.push(o.conclusion);
      out.push('```', '');
      return out.join('\n');
    };

    const gOut = g7fProbe(sixDoc({ conclusion: 'INDEPENDENT SCAN: MAYBE' }));
    check(
      'T93 G7-f negative: an out-of-set conclusion value (`MAYBE`) fails as outside the closed set',
      gOut.verdict === 'FAIL' && gOut.findings >= 1 && /outside the closed set/.test(gOut.why),
      'verdict=' + gOut.verdict + ' :: ' + gOut.why
    );

    const gNone = g7fProbe(sixDoc({}));
    check(
      'T93 G7-f negative: five sections and NO conclusion line fails (the real P23 breach shape)',
      gNone.verdict === 'FAIL' && gNone.findings >= 1 && /is not an `INDEPENDENT SCAN: <value>` conclusion line/.test(gNone.why),
      'verdict=' + gNone.verdict + ' :: ' + gNone.why
    );

    const mConcl = loadMutatedModule(
      G7_SOURCE,
      'if (!cv.value || values.indexOf(cv.value) < 0) {',
      'if (false) {',
      'g7f-conclusion-set'
    );
    const rmConcl = g7fProbe(sixDoc({ conclusion: 'INDEPENDENT SCAN: MAYBE' }), mConcl.exports);
    check(
      'T93 G7-f mutation applied + load-bearing: disabling the conclusion closed-set test turns the MAYBE case green',
      mConcl.applied === true && mConcl.identical === true && rmConcl.verdict === 'PASS' && rmConcl.findings === 0,
      'applied=' + mConcl.applied + ' identical=' + mConcl.identical + ' verdict=' + rmConcl.verdict + ' findings=' + rmConcl.findings
    );
    check(
      'T93 G7-f restore: g7.js is byte-identical after the mutation window and the shipped module still fails the MAYBE case',
      mConcl.identical === true && g7fProbe(sixDoc({ conclusion: 'INDEPENDENT SCAN: MAYBE' })).verdict === 'FAIL',
      'identical=' + mConcl.identical + ' verdict=' + g7fProbe(sixDoc({ conclusion: 'INDEPENDENT SCAN: MAYBE' })).verdict
    );
  }

  // ---- T94/T95: G6-8 faces raised by the 5 round-two review (5 r2 M2 / M3). G3(a) only
  // judges diff-line-count symmetry, so id agreement between the two defect-table mirrors
  // is carried by G6-8 itself (dual mint); and the FACE D bullet anchor must accept the
  // spaced English form `- **DR-10 (…)**`, which a strict adjacency rule silently missed.
  {
    const SLCN = 'docs/t027/REMAINING_SLICES.md';
    const SLEN = 'docs/t027/REMAINING_SLICES_EN.md';
    const VF = 'docs/validation/probe-g6-8-faces.md';
    const mintRows = (ids) => ids.map((id) => '| **DR-' + id + '** | probe row ' + id + ' | src |');
    const slicesDoc = (ids) =>
      ['# probe', '', '## defect table', '', '| id | symptom | source |', '|---|---|---|'].concat(mintRows(ids)).concat(['']).join('\n');
    const valDoc = (row) => ['# probe', '', '| id | a | b |', '|---|---|---|', row, ''].join('\n');
    const base = () => ({ [SLCN]: slicesDoc([2, 3]), [SLEN]: slicesDoc([2, 3]) });

    const sym = g68Probe(base(), { changed: [SLCN] });
    check(
      'T94 G6-8 positive: a mint row present in BOTH mirrors passes the dual-mint rule (the corpus shape)',
      sym.verdict === 'PASS' && sym.findings === 0,
      'verdict=' + sym.verdict + ' findings=' + sym.findings + ' :: ' + sym.detail
    );

    const oneSide = g68Probe({ [SLCN]: slicesDoc([2, 3]), [SLEN]: slicesDoc([2]) }, { changed: [SLCN] });
    check(
      'T94 G6-8 negative: a mint row missing from the other mirror fails and the detail names the missing side',
      oneSide.verdict === 'FAIL' && oneSide.findings === 1 && /DR-3 is minted only in/.test(oneSide.detail) && /REMAINING_SLICES_EN\.md has no mint row/.test(oneSide.detail),
      'verdict=' + oneSide.verdict + ' findings=' + oneSide.findings + ' :: ' + oneSide.detail
    );

    const spaced = g68Probe(Object.assign(base(), { [VF]: valDoc('- **DR-42 (spaced opening paren)**：probe') }), { changed: [VF] });
    check(
      'T95 G6-8 FACE D: the spaced EN bullet form `- **DR-42 (…)` is judged (adjacency is no longer required)',
      spaced.verdict === 'FAIL' && spaced.findings === 1 && /DR-42/.test(spaced.detail) && /not registered/.test(spaced.detail),
      'verdict=' + spaced.verdict + ' findings=' + spaced.findings + ' :: ' + spaced.detail
    );
  }

  // ---- T96: G7-f transition channel (5 r2 H1), exclusion-marker reuse (5 r2 M4) and fence
  // closure (5 r2 L9). The historical exemption must reach PASS *while the marker is
  // present*, which is exactly the shape of the ~29 report pairs it exists for.
  {
    const histCn = g7fProbe(
      ['# probe report', '', 'The prose says `INDEPENDENT SCAN` once.', '', '- ⑥ 历史豁免：v1.46 之前已提交，逐字转录不可复原', ''].join('\n'),
      null,
      // C-1: the channel is for a report that already existed before this change set.
      { record: { status: 'M', untracked: false } }
    );
    const histEn = g7fProbe(
      ['# probe report', '', 'INDEPENDENT SCAN appears here.', '', '- ⑥ historical exemption: committed before v1.46, transcript unrecoverable', ''].join('\n'),
      null,
      { record: { status: 'M', untracked: false } }
    );
    check(
      'T96 G7-f positive: the historical-exemption declaration (CN and EN forms) reaches PASS with the marker present',
      histCn.verdict === 'PASS' && histCn.findings === 0 && /HISTORICAL EXEMPTION/.test(histCn.detail) &&
        histEn.verdict === 'PASS' && histEn.findings === 0 && /HISTORICAL EXEMPTION/.test(histEn.detail),
      'cn=' + histCn.verdict + '/' + histCn.findings + ' en=' + histEn.verdict + '/' + histEn.findings + ' :: ' + histCn.detail
    );

    // Round-8 F1: the probe is pinned on an EXISTING report (explicit M record) - a bare
    // newly added report FAILs now, which would mask the marker-filter distinction.
    const marked = g7fProbe(['# probe report', '', '示例：报告提到 INDEPENDENT SCAN 却没有围栏块（引文）', ''].join('\n'), null, {
      record: { status: 'M', untracked: false },
    });
    check(
      'T96 G7-f M4: a marker occurrence on an exclusion-marked line is filtered out (existing report), so the record is INFO not FAIL',
      marked.verdict === 'INFO' && marked.findings === 0,
      'verdict=' + marked.verdict + ' findings=' + marked.findings + ' :: ' + marked.detail
    );

    const unclosed = g7fProbe(['# probe report', '', '```sixstage', '## Section A', 'INDEPENDENT SCAN: PASS', ''].join('\n'));
    check(
      'T96 G7-f L9: an unclosed sixstage fence fails and the detail names the opening line',
      unclosed.verdict === 'FAIL' && unclosed.findings >= 1 && /never closed/.test(unclosed.why) && /:3 /.test(unclosed.why),
      'verdict=' + unclosed.verdict + ' :: ' + unclosed.why
    );
  }

  // ---- T97/T98: G7-f waiver preconditions (6 round-6 C-1; T98 re-pinned by 8 round-8 F1).
  // The waiver channel used to be reachable by writing the fixed form alone: an empty
  // reason was accepted, and a report FIRST ADDED by the change set could waive the fence
  // exactly like a historical one. C-1 closed both; round-8 F1 then SPLIT the new-report
  // rule: a skip declaration with a non-empty reason became the one waiver a newly added
  // report may carry (moved to T102 ②), while the historical exemption stays invalid and
  // the bare new report FAILs (T102 ① / ③). T98 keeps the faces that did not move - the
  // exemption-on-new-report FAIL, the untracked status variant and the fenced positive
  // control - and mutation-proves the newly-added branch load-bearing.
  {
    const existing = { record: { status: 'M', untracked: false } };
    const created = { record: { status: 'A', untracked: true } };
    const empty = (reason) => ['# probe report', '', '- ⑥ 跳过：' + reason, ''].join('\n');
    const emptyHist = (reason) =>
      ['# probe report', '', 'prose mentions INDEPENDENT SCAN once', '', '- ⑥ 历史豁免：' + reason, ''].join('\n');

    const eSkip = g7fProbe(empty('   '), null, existing);
    const eHist = g7fProbe(emptyHist(''), null, existing);
    const okSkip = g7fProbe(empty('no ⑥ in this slice (user ruling)'), null, existing);
    check(
      'T97 G7-f C-1: a blank reason is not a declaration - the blank skip falls back to INFO and a blank historical exemption falls back to the marker FAIL',
      eSkip.verdict === 'INFO' && eSkip.findings === 0 &&
        eHist.verdict === 'FAIL' && eHist.findings === 1 && /carries no ```sixstage fence/.test(eHist.why) &&
        okSkip.verdict === 'PASS' && okSkip.findings === 0,
      'blankSkip=' + eSkip.verdict + '/' + eSkip.findings + ' blankHist=' + eHist.verdict + '/' + eHist.findings +
        ' nonBlank=' + okSkip.verdict + ' :: ' + eHist.why
    );

    const nHist = g7fProbe(
      ['# probe report', '', 'prose mentions INDEPENDENT SCAN once', '', '- ⑥ 历史豁免：added together with this slice', ''].join('\n'),
      null,
      created
    );
    // The skip-on-new-report case moved to T102 ② (round-8 F1: a non-empty-reason skip
    // declaration is the one waiver a newly added report may carry).
    const nUntracked = g7fProbe(['# probe report', '', '- ⑥ 历史豁免：untracked report', ''].join('\n'), null, {
      record: { status: '??', untracked: true },
    });
    check(
      'T98 G7-f C-1/F1: a report ADDED by the change set may not use the historical exemption - status A and the untracked variant both FAIL naming the exemption channel',
      nHist.verdict === 'FAIL' && nHist.findings === 1 && /历史豁免/.test(nHist.why) && /no history to exempt/.test(nHist.why) &&
        nUntracked.verdict === 'FAIL' && nUntracked.findings === 1,
      'hist=' + nHist.verdict + '/' + nHist.findings + ' untracked=' + nUntracked.verdict + '/' + nUntracked.findings + ' :: ' + nHist.why
    );

    const newFenced = g7fProbe(
      ['# probe report', '', '```sixstage', '## Section A', '-', '## Section B', '-', '## Section C', '-', '## Section D', '-', '## Section E', '-', 'INDEPENDENT SCAN: PASS', '```', ''].join('\n'),
      null,
      created
    );
    check(
      'T98 G7-f C-1 positive control: a newly added report CARRYING the fence passes, so the guard is not a blanket rejection',
      newFenced.verdict === 'PASS' && newFenced.findings === 0,
      'verdict=' + newFenced.verdict + ' findings=' + newFenced.findings + ' :: ' + newFenced.detail
    );

    const mNew = loadMutatedModule(
      G7_SOURCE,
      '        if (newlyAdded) {',
      '        if (false && newlyAdded) {',
      'g7f-new-report-branch'
    );
    const rmNew = g7fProbe(
      ['# probe report', '', 'prose mentions INDEPENDENT SCAN once', '', '- ⑥ 历史豁免：added together with this slice', ''].join('\n'),
      mNew.exports,
      created
    );
    check(
      'T98 G7-f C-1/F1 mutation applied + load-bearing: disabling the newly-added branch lets the exemption on a new report reach the historical channel (PASS)',
      mNew.applied === true && mNew.identical === true && rmNew.verdict === 'PASS' && rmNew.findings === 0,
      'applied=' + mNew.applied + ' identical=' + mNew.identical + ' verdict=' + rmNew.verdict + ' findings=' + rmNew.findings
    );
    check(
      'T98 G7-f C-1/F1 restore: g7.js is byte-identical after the mutation window and the shipped module still fails the exemption on a new report',
      mNew.identical === true && nHist.verdict === 'FAIL',
      'identical=' + mNew.identical + ' verdict=' + nHist.verdict
    );
  }

  // ---- T99: G7-f two conclusion lines (6 round-6 C-4 -> v1.48 GATES-G7F-DEDUP). The
  // original escape was `conclusion -> note -> conclusion`: only the FIRST conclusion
  // line was located and the LAST non-empty line was itself a valid conclusion, so a note
  // in between escaped judgement. v1.46 failed every duplicate; v1.48 ALLOWS a pair but
  // binds it to the POSITION pair (the Section-A first line plus the block end), so this
  // fixture - whose first conclusion line is not the Section-A first line - still FAILs:
  // the C-4 escape stays red under the relaxed rule.
  {
    const dup = ['# probe report', '', '```sixstage']
      .concat(['A', 'B', 'C', 'D', 'E'].reduce((acc, L) => acc.concat(['## Section ' + L, '-']), []))
      .concat(['INDEPENDENT SCAN: PASS', 'note smuggled inside the fence', 'INDEPENDENT SCAN: PASS', '```', ''])
      .join('\n');
    const gDup = g7fProbe(dup);
    check(
      'T99 G7-f P26: two conclusion lines FAIL when the first one is not the Section-A first line (the C-4 escape stays red)',
      gDup.verdict === 'FAIL' && gDup.findings === 1 &&
        /first of two conclusion lines must be the first non-blank line after/.test(gDup.why) &&
        gDup.why.indexOf('14, 16') >= 0,
      'verdict=' + gDup.verdict + ' findings=' + gDup.findings + ' :: ' + gDup.why
    );

    const mDup = loadMutatedModule(G7_SOURCE, 'if (conclIdx[0] !== aFirstBody) {', 'if (false) {', 'g7f-position-pair');
    const rDup = g7fProbe(dup, mDup.exports);
    check(
      'T99 G7-f P26 mutation applied + load-bearing: disabling the position-pair gate turns the two-conclusion fence green',
      mDup.applied === true && mDup.identical === true && rDup.verdict === 'PASS' && rDup.findings === 0,
      'applied=' + mDup.applied + ' identical=' + mDup.identical + ' verdict=' + rDup.verdict + ' findings=' + rDup.findings
    );
    check(
      'T99 G7-f P26 restore: g7.js is byte-identical after the mutation window and the shipped module still fails the position-pair case',
      mDup.identical === true && g7fProbe(dup).verdict === 'FAIL',
      'identical=' + mDup.identical + ' verdict=' + g7fProbe(dup).verdict
    );
  }

  // ---- T100: G6-8 dual-mint with an unreadable mirror (6 round-6 C-8). The face is
  // skipped (verdict unchanged) but the record now SAYS so - a stated fail-open.
  {
    const SLCN = 'docs/t027/REMAINING_SLICES.md';
    const SLEN = 'docs/t027/REMAINING_SLICES_EN.md';
    const row = '| **DR-7** | probe row 7 | src |';
    const doc = (ids) =>
      ['# probe', '', '| id | symptom | source |', '|---|---|---|'].concat(ids.map((id) => '| **DR-' + id + '** | probe row ' + id + ' | src |')).concat(['']).join('\n');
    const readable = g68Probe({ [SLCN]: doc([7]), [SLEN]: doc([7]) }, { changed: [SLCN] });
    const unreadable = g68Probe({ [SLCN]: doc([7]) }, {
      changed: [SLCN],
      // A root that cannot hold the other mirror: the disk fallback inside `readTextFor`
      // then answers null, which is exactly the "other mirror unreadable" premise.
      repoRoot: path.join(selftestRepoRoot(), '__no_such_mirror_root__'),
    });
    check(
      'T100 G6-8 C-8: an unreadable other mirror skips the dual-mint face but the PASS detail carries `dual-mint: other mirror unreadable, face skipped`',
      readable.verdict === 'PASS' && readable.detail.indexOf('dual-mint') < 0 &&
        unreadable.verdict === 'PASS' && unreadable.findings === 0 &&
        /dual-mint: other mirror unreadable, face skipped \(1 changed mint row\(s\)\)/.test(unreadable.detail),
      'readable=' + readable.verdict + ' unreadable=' + unreadable.verdict + ' :: ' + unreadable.detail
    );
    check(
      'T100 G6-8 C-8 premise: the row under test is the same mint row shape the readable control judges',
      row.length > 0 && readable.findings === 0,
      'row=' + row
    );
  }

  // ---- T101: G7-f must recognise the shape the ⑥ layer ACTUALLY emits (7 round-7).
  // Two recognition rules were narrower than the rule they mechanise:
  //   (a) the heading regex was `$`-anchored (`^#{2,4}\s+Section ([A-E])\s*$`), so the real
  //       `## Section A 扫描范围与方法` was not a heading at all and the block was failed
  //       as "missing sections";
  //   (b) the SEVERITY test read the FIRST word only, while the contracted table is
  //       `| # | SEVERITY | … |` - the severity sits in the SECOND cell, so no severity row
  //       was ever seen and a real FINDINGS report was failed as "FINDINGS with none".
  // The rule's intent (7.2.2 face ①) is five-section structure plus SEVERITY/conclusion
  // agreement; it never demanded a bare heading or a first-column severity.
  {
    /** A report in the real ⑥ shape: titled headings + the two-column severity table. */
    const realDoc = (o) => {
      o = o || {};
      const heads = o.heads || [
        '## Section A 扫描范围与方法',
        '## Section B 发现清单',
        '## Section C 逐条核验',
        '## Section D 删除守卫谁会红',
        '## Section E 无法验证的部分',
      ];
      const out = ['# probe report', '', '```sixstage'];
      heads.forEach((h, i) => {
        out.push(h);
        if (i === 0) out.push('range: the changed set');
        else if (i === 1 && o.row) {
          out.push('| # | SEVERITY | 位置(文件:行) | 问题 | 建议修法 |', '|---|---|---|---|---|', o.row);
        } else out.push('-');
      });
      out.push(o.conclusion === undefined ? 'INDEPENDENT SCAN: PASS' : o.conclusion);
      out.push('```', '');
      return out.join('\n');
    };
    const LOW_ROW = '| 1 | Low | 无 | 未发现实质问题 | 无需修改 |';
    const HIGH_ROW = '| 2 | **High** | docs/x.md:12 | real defect | fix it |';

    const titled = g7fProbe(realDoc({}));
    check(
      'T101 G7-f real shape: headings carrying descriptive text (`## Section A 扫描范围与方法`) count as sections, so the five-section face passes',
      titled.verdict === 'PASS' && titled.findings === 0,
      'verdict=' + titled.verdict + ' findings=' + titled.findings + ' :: ' + titled.detail
    );

    const twoColFind = g7fProbe(realDoc({ row: LOW_ROW, conclusion: 'INDEPENDENT SCAN: FINDINGS' }));
    check(
      'T101 G7-f real shape: `| 1 | Low | … |` (severity in the SECOND cell) plus FINDINGS is a PASS - the ⑥ form that used to be failed',
      twoColFind.verdict === 'PASS' && twoColFind.findings === 0 && /1 changed/.test(twoColFind.detail),
      'verdict=' + twoColFind.verdict + ' findings=' + twoColFind.findings + ' :: ' + twoColFind.detail
    );

    const twoColPass = g7fProbe(realDoc({ row: LOW_ROW, conclusion: 'INDEPENDENT SCAN: PASS' }));
    check(
      'T101 G7-f real shape: the same second-cell severity row with PASS FAILs and names the row count',
      twoColPass.verdict === 'FAIL' && /carries 1 SEVERITY row\(s\) but the conclusion is `PASS`/.test(twoColPass.why),
      'verdict=' + twoColPass.verdict + ' :: ' + twoColPass.why
    );

    const noRowFind = g7fProbe(realDoc({ conclusion: 'INDEPENDENT SCAN: FINDINGS' }));
    check(
      'T101 G7-f real shape: FINDINGS with no severity row at all still FAILs (the pairing is kept two-directional)',
      noRowFind.verdict === 'FAIL' && /no SEVERITY row in section B but the conclusion is `FINDINGS`/.test(noRowFind.why),
      'verdict=' + noRowFind.verdict + ' :: ' + noRowFind.why
    );

    // Second-column EQUALITY (not substring): a bold second cell matches, a prose cell that
    // merely contains a severity word does not.
    const boldCell = g7fProbe(realDoc({ row: HIGH_ROW, conclusion: 'INDEPENDENT SCAN: FINDINGS' }));
    const proseCell = g7fProbe(realDoc({ row: '| 3 | Low risk wording only | 无 | prose | none |', conclusion: 'INDEPENDENT SCAN: PASS' }));
    check(
      'T101 G7-f cell equality: `**High**` in the second cell matches after marker stripping, while a prose cell containing `Low risk…` does not',
      boldCell.verdict === 'PASS' && boldCell.findings === 0 && proseCell.verdict === 'PASS' && proseCell.findings === 0,
      'bold=' + boldCell.verdict + '/' + boldCell.findings + ' prose=' + proseCell.verdict + '/' + proseCell.findings + ' :: ' + proseCell.why
    );

    const aaHeads = [
      '## Section AA 扫描范围与方法',
      '## Section B 发现清单',
      '## Section C 逐条核验',
      '## Section D 删除守卫谁会红',
      '## Section E 无法验证的部分',
    ];
    const subHeads = [
      '## Subsection A 扫描范围与方法',
      '## Section B 发现清单',
      '## Section C 逐条核验',
      '## Section D 删除守卫谁会红',
      '## Section E 无法验证的部分',
    ];
    const aa = g7fProbe(realDoc({ heads: aaHeads }));
    const sub = g7fProbe(realDoc({ heads: subHeads }));
    check(
      'T101 G7-f heading boundary: `## Section AA` and `## Subsection A` are NOT read as Section A (the found sequence is BCDE)',
      aa.verdict === 'FAIL' && /found `BCDE`/.test(aa.why) && sub.verdict === 'FAIL' && /found `BCDE`/.test(sub.why),
      'AA=' + aa.verdict + ' sub=' + sub.verdict + ' :: ' + aa.why
    );

    // Mutation ①: the second-cell equality guard is load-bearing for the real shape (② flips).
    const mCell = loadMutatedModule(
      G7_SOURCE,
      "  if (s.startsWith('|') && sixstageSeverityCell(s)) return true;",
      "  if (false && s.startsWith('|') && sixstageSeverityCell(s)) return true;",
      'g7f-severity-cell'
    );
    const rCell = g7fProbe(realDoc({ row: LOW_ROW, conclusion: 'INDEPENDENT SCAN: FINDINGS' }), mCell.exports);
    check(
      'T101 G7-f mutation applied + load-bearing: disabling the cell-equality guard turns the second-cell FINDINGS case RED (the real shape stops being recognised)',
      mCell.applied === true && mCell.identical === true && rCell.verdict === 'FAIL' && rCell.findings >= 1,
      'applied=' + mCell.applied + ' identical=' + mCell.identical + ' verdict=' + rCell.verdict + ' findings=' + rCell.findings + ' :: ' + rCell.why
    );

    // Mutation ②: the `(?:\\s|$)` boundary relaxation is load-bearing for titled headings.
    const mHead = loadMutatedModule(
      G7_SOURCE,
      'const SIXSTAGE_SECTION_RE = /^#{2,4}\\s+Section\\s+([A-E])(?:\\s|$)/;',
      'const SIXSTAGE_SECTION_RE = /^#{2,4}\\s+Section ([A-E])\\s*$/;',
      'g7f-section-titles'
    );
    const rHead = g7fProbe(realDoc({}), mHead.exports);
    check(
      'T101 G7-f mutation applied + load-bearing: restoring the `$`-anchored heading regex turns the titled-heading case RED',
      mHead.applied === true && mHead.identical === true && rHead.verdict === 'FAIL' && /found `none`/.test(rHead.why),
      'applied=' + mHead.applied + ' identical=' + mHead.identical + ' verdict=' + rHead.verdict + ' :: ' + rHead.why
    );

    check(
      'T101 G7-f restore: g7.js is byte-identical after both mutation windows and the shipped module still passes both real-shape cases',
      mCell.identical === true &&
        mHead.identical === true &&
        g7fProbe(realDoc({})).verdict === 'PASS' &&
        g7fProbe(realDoc({ row: LOW_ROW, conclusion: 'INDEPENDENT SCAN: FINDINGS' })).verdict === 'PASS',
      'identical=' + (mCell.identical && mHead.identical)
    );
  }

  // ---- T102: G7-f newly-added-report absence table (8 round-8 F1, High). A report
  // ADDED by the change set used to fall through to the v1.46 four-state rule when it
  // carried neither fence, marker nor declaration, and its bare state is INFO - so a
  // brand-new report could be born with no ⑥ evidence at all. F1 closes that: the
  // absence branch splits on `addedInChangeSet()` first, and a new report must carry
  // the fence or a NON-EMPTY-reason skip declaration (the §7.2.1 legitimate skip -
  // the one waiver it may use; the historical exemption stays invalid, pinned by T98).
  // Existing reports keep every v1.46 state (④ re-pins the INFO with an explicit M
  // record, which T92's premise covers only for the no-record default).
  {
    const existing = { record: { status: 'M', untracked: false } };
    const created = { record: { status: 'A', untracked: true } };
    const bareDoc = ['# probe report', '', 'plain prose only', ''].join('\n');

    const nBare = g7fProbe(bareDoc, null, created);
    check(
      'T102 G7-f F1-①: a newly added report with no fence, no marker and no declaration FAILs with the fence-or-skip-declaration wording',
      nBare.verdict === 'FAIL' && nBare.findings === 1 &&
        /a newly added report must carry a ```sixstage fence or an explicit, non-empty ⑥ skip declaration/.test(nBare.why),
      'verdict=' + nBare.verdict + ' :: ' + nBare.why
    );

    const nSkip = g7fProbe(['# probe report', '', '- ⑥ 跳过：no ⑥ in this slice (user ruling)', ''].join('\n'), null, created);
    check(
      'T102 G7-f F1-②: a newly added report with a non-empty-reason skip declaration PASSes (the §7.2.1 legitimate skip)',
      nSkip.verdict === 'PASS' && nSkip.findings === 0,
      'verdict=' + nSkip.verdict + ' findings=' + nSkip.findings + ' :: ' + nSkip.detail
    );

    const nBlank = g7fProbe(['# probe report', '', '- ⑥ 跳过：   ', ''].join('\n'), null, created);
    check(
      'T102 G7-f F1-③: a blank-reason skip declaration on a newly added report is not a declaration, so the report FAILs like a bare one',
      nBlank.verdict === 'FAIL' && nBlank.findings === 1 && /a newly added report must carry/.test(nBlank.why),
      'verdict=' + nBlank.verdict + ' :: ' + nBlank.why
    );

    const eBare = g7fProbe(bareDoc, null, existing);
    check(
      'T102 G7-f F1-④: an EXISTING report (explicit M record) with neither fence, marker nor declaration stays INFO',
      eBare.verdict === 'INFO' && eBare.findings === 0,
      'verdict=' + eBare.verdict + ' :: ' + eBare.detail
    );

    const mF1 = loadMutatedModule(G7_SOURCE, '        if (newlyAdded) {', '        if (false && newlyAdded) {', 'g7f-f1-new-report');
    const rBare = g7fProbe(bareDoc, mF1.exports, created);
    check(
      'T102 G7-f F1 mutation applied + load-bearing: disabling the newly-added branch turns the bare new report green (the existing-report bare state is INFO)',
      mF1.applied === true && mF1.identical === true && rBare.verdict === 'INFO' && rBare.findings === 0,
      'applied=' + mF1.applied + ' identical=' + mF1.identical + ' verdict=' + rBare.verdict + ' findings=' + rBare.findings
    );
    check(
      'T102 G7-f F1 restore: g7.js is byte-identical after the mutation window and the shipped module still fails the bare new report',
      mF1.identical === true && nBare.verdict === 'FAIL',
      'identical=' + mF1.identical + ' verdict=' + nBare.verdict
    );
  }

  // ---- T103: G7-f fence-touch interval (8 round-8 F2, Medium). "A block touched by
  // this change" used to mean "a BODY line is in the added-line set", so a change that
  // rewrote nothing but the ``` opening (or the closing) fence line escaped the three
  // faces entirely - the record fell to the unchanged-fence INFO. F2 widens the touch
  // test to the WHOLE fence interval, opening and closing lines included; the mutation
  // shrinks the window back to body-only and must let the probe escape again.
  {
    // Line map: 3 = opening fence, 4..12 = body, 13 = closing fence. The body lacks
    // Section C, so a block that ENTERS judgement FAILs with the found sequence ABDE.
    const fenceDoc = [
      '# probe report', '', '```sixstage',
      '## Section A', '-', '## Section B', '-', '## Section D', '-', '## Section E', '-',
      'INDEPENDENT SCAN: PASS', '```', '',
    ].join('\n');
    const existing = { record: { status: 'M', untracked: false } };

    const openOnly = g7fProbe(fenceDoc, null, Object.assign({ added: [3] }, existing));
    check(
      'T103 G7-f F2-⑤: a change touching ONLY the opening fence line enters judgement (the body lacks Section C, so the block FAILs with `ABDE`)',
      openOnly.verdict === 'FAIL' && openOnly.findings === 1 && /found `ABDE`/.test(openOnly.why),
      'verdict=' + openOnly.verdict + ' :: ' + openOnly.why
    );

    const closeOnly = g7fProbe(fenceDoc, null, Object.assign({ added: [13] }, existing));
    check(
      'T103 G7-f F2-⑤ twin: a change touching ONLY the closing fence line enters judgement too (the interval spans both fence lines)',
      closeOnly.verdict === 'FAIL' && closeOnly.findings === 1 && /found `ABDE`/.test(closeOnly.why),
      'verdict=' + closeOnly.verdict + ' :: ' + closeOnly.why
    );

    // ⑥ needle discipline: the mutation target must occur EXACTLY ONCE in the shipped
    // source, or the patched copy would silently miss (or double-patch) the guard.
    const F2_NEW_LOOP = 'for (let i = b.start; i <= b.end; i++) {';
    const F2_OLD_LOOP = 'for (let i = b.start + 1; i < b.end; i++) {';
    const f2Needles = decodeBuffer(fs.readFileSync(G7_SOURCE)).split(F2_NEW_LOOP).length - 1;
    check(
      'T103 G7-f F2-⑥ precondition: the touched-loop needle occurs exactly once in the shipped g7.js',
      f2Needles === 1,
      'occurrences=' + f2Needles
    );
    const mF2 = loadMutatedModule(G7_SOURCE, F2_NEW_LOOP, F2_OLD_LOOP, 'g7f-f2-touch-window');
    const rOpen = g7fProbe(fenceDoc, mF2.exports, Object.assign({ added: [3] }, existing));
    check(
      'T103 G7-f F2-⑥ mutation applied + load-bearing: shrinking the touch window back to body-only lets the opening-line-only change escape judgement (INFO, not FAIL)',
      mF2.applied === true && mF2.identical === true && rOpen.verdict === 'INFO' && rOpen.findings === 0,
      'applied=' + mF2.applied + ' identical=' + mF2.identical + ' verdict=' + rOpen.verdict + ' findings=' + rOpen.findings
    );
    check(
      'T103 G7-f F2-⑥ restore: g7.js is byte-identical after the mutation window (byte comparison) and the shipped module still fails the opening-line-only change',
      mF2.identical === true && g7fProbe(fenceDoc, null, Object.assign({ added: [3] }, existing)).verdict === 'FAIL',
      'identical=' + mF2.identical
    );
  }

  // ---- T104-T107: G7-f multi-conclusion relaxation (v1.48 GATES-G7F-DEDUP, P26). v1.46
  // pinned "exactly one conclusion line"; v1.48 allows at most two, requires the two
  // values to be EQUAL and binds the pair to the POSITION pair (the first non-blank line
  // after `## Section A` plus the block-final line). Every face below is falsified by its
  // own mutation window, so a guard that stops being load-bearing is caught here.
  {
    /** one `sixstage` block: Section A's first body line and the block-final line. */
    const mdoc = (firstLine, lastLine, sevRow) =>
      ['# probe report', '', '```sixstage', '## Section A', firstLine, '## Section B', sevRow || '-']
        .concat(['## Section C', '-', '## Section D', '-', '## Section E', '-', lastLine, '```', ''])
        .join('\n');
    const sevRow = '| **High** | probe finding | 已闭合 |';

    // ---- T104: the positive control - an EQUAL pair at the two legal positions passes.
    const gPair = g7fProbe(mdoc('INDEPENDENT SCAN: PASS', 'INDEPENDENT SCAN: PASS', null));
    const gPairFind = g7fProbe(mdoc('INDEPENDENT SCAN: FINDINGS', 'INDEPENDENT SCAN: FINDINGS', sevRow));
    check(
      'T104 G7-f P26 positive: an equal conclusion pair (Section-A first line + block-final line) passes, and a FINDINGS pair with a SEVERITY row passes too',
      gPair.verdict === 'PASS' && gPair.findings === 0 &&
        gPairFind.verdict === 'PASS' && gPairFind.findings === 0,
      'pass=' + gPair.verdict + '/' + gPair.findings + ' findings=' + gPairFind.verdict + '/' + gPairFind.findings +
        ' :: ' + gPair.detail + ' || ' + gPairFind.detail
    );
    // ⑥ needle discipline: every mutation target of the faces below must occur EXACTLY
    // ONCE in the shipped source, or a patched copy would silently miss (or double-patch).
    const P26_NEEDLES = [
      'if (!cv.value || values.indexOf(cv.value) < 0) {',
      '} else if (conclIdx.length > 2) {',
      '} else if (lastVal === null) {',
      'if (firstVal !== endVal) {',
      'if (conclIdx[0] !== aFirstBody) {',
    ];
    const p26Src = decodeBuffer(fs.readFileSync(G7_SOURCE));
    const p26Counts = P26_NEEDLES.map((n) => p26Src.split(n).length - 1);
    check(
      'T104 G7-f P26 precondition: each multi-conclusion mutation needle occurs exactly once in the shipped g7.js',
      p26Counts.every((c) => c === 1),
      'counts=' + JSON.stringify(p26Counts)
    );

    // ---- T105: two EQUAL-position lines with UNEQUAL values FAIL.
    const uneq = mdoc('INDEPENDENT SCAN: PASS', 'INDEPENDENT SCAN: FINDINGS', sevRow);
    const gUneq = g7fProbe(uneq);
    check(
      'T105 G7-f P26 negative: an equal-position pair with UNEQUAL values fails and the detail names both values',
      gUneq.verdict === 'FAIL' && gUneq.findings === 1 &&
        /carry unequal values/.test(gUneq.why) && /PASS/.test(gUneq.why) && /FINDINGS/.test(gUneq.why),
      'verdict=' + gUneq.verdict + ' findings=' + gUneq.findings + ' :: ' + gUneq.why
    );
    const mUneq = loadMutatedModule(G7_SOURCE, 'if (firstVal !== endVal) {', 'if (false) {', 'g7f-unequal-values');
    const rUneq = g7fProbe(uneq, mUneq.exports);
    check(
      'T105 G7-f P26 mutation applied + load-bearing: disabling the value-equality test turns the unequal pair green',
      mUneq.applied === true && mUneq.identical === true && rUneq.verdict === 'PASS' && rUneq.findings === 0,
      'applied=' + mUneq.applied + ' identical=' + mUneq.identical + ' verdict=' + rUneq.verdict + ' findings=' + rUneq.findings
    );
    check(
      'T105 G7-f P26 restore: g7.js is byte-identical after the mutation window and the shipped module still fails the unequal pair',
      mUneq.identical === true && g7fProbe(uneq).verdict === 'FAIL',
      'identical=' + mUneq.identical + ' verdict=' + g7fProbe(uneq).verdict
    );

    // ---- T106: content AFTER the block-final conclusion line FAILs.
    const trailing =
      ['# probe report', '', '```sixstage', '## Section A', 'INDEPENDENT SCAN: PASS']
        .concat(['## Section B', '-', '## Section C', '-', '## Section D', '-', '## Section E', '-'])
        .concat(['INDEPENDENT SCAN: PASS', 'note smuggled after the block-final conclusion', '```', ''])
        .join('\n');
    const gTrail = g7fProbe(trailing);
    check(
      'T106 G7-f P26 negative: content after the block-final conclusion line fails with the "note outside the fence" reason',
      gTrail.verdict === 'FAIL' && gTrail.findings === 1 && /OUTSIDE the ```sixstage fence/.test(gTrail.why),
      'verdict=' + gTrail.verdict + ' findings=' + gTrail.findings + ' :: ' + gTrail.why
    );
    const mTrail = loadMutatedModule(G7_SOURCE, '} else if (lastVal === null) {', '} else if (false) {', 'g7f-content-after');
    const rTrail = g7fProbe(trailing, mTrail.exports);
    check(
      'T106 G7-f P26 mutation applied + load-bearing: disabling the block-final test turns the trailing-content fence green',
      mTrail.applied === true && mTrail.identical === true && rTrail.verdict === 'PASS' && rTrail.findings === 0,
      'applied=' + mTrail.applied + ' identical=' + mTrail.identical + ' verdict=' + rTrail.verdict + ' findings=' + rTrail.findings
    );
    check(
      'T106 G7-f P26 restore: g7.js is byte-identical after the mutation window and the shipped module still fails the trailing-content case',
      mTrail.identical === true && g7fProbe(trailing).verdict === 'FAIL',
      'identical=' + mTrail.identical + ' verdict=' + g7fProbe(trailing).verdict
    );

    // ---- T107: THREE conclusion lines FAIL (the ceiling is two).
    const triple = mdoc('INDEPENDENT SCAN: PASS', 'INDEPENDENT SCAN: PASS', null).replace(
      'INDEPENDENT SCAN: PASS\n```',
      'INDEPENDENT SCAN: PASS\nINDEPENDENT SCAN: PASS\n```'
    );
    const gTriple = g7fProbe(triple);
    check(
      'T107 G7-f P26 negative: three conclusion lines fail and the detail says more than two are not allowed',
      gTriple.verdict === 'FAIL' && gTriple.findings === 1 && /more than two/.test(gTriple.why),
      'verdict=' + gTriple.verdict + ' findings=' + gTriple.findings + ' :: ' + gTriple.why
    );
    const mTriple = loadMutatedModule(
      G7_SOURCE,
      '} else if (conclIdx.length > 2) {',
      '} else if (conclIdx.length > 3) {',
      'g7f-three-conclusions'
    );
    const rTriple = g7fProbe(triple, mTriple.exports);
    check(
      'T107 G7-f P26 mutation applied + load-bearing: raising the ceiling to three turns the three-line fence green',
      mTriple.applied === true && mTriple.identical === true && rTriple.verdict === 'PASS' && rTriple.findings === 0,
      'applied=' + mTriple.applied + ' identical=' + mTriple.identical + ' verdict=' + rTriple.verdict + ' findings=' + rTriple.findings
    );
    check(
      'T107 G7-f P26 restore: g7.js is byte-identical after the mutation window and the shipped module still fails the three-line case',
      mTriple.identical === true && g7fProbe(triple).verdict === 'FAIL',
      'identical=' + mTriple.identical + ' verdict=' + g7fProbe(triple).verdict
    );
  }

  // ---- T108-T113: the G4b cross-process corpus cache (v1.49, slice G4b-CACHE, P27).
  // The cache stores ONLY the base-revision corpus character set, so every face below
  // pins either the key (resolved sha / whitelist text / criterion source), the
  // fail-open path, index-dirtiness independence, or the fact that the verdict is
  // recomputed on every hit.
  {
    const g4bMemStore = () => {
      const m = new Map();
      return {
        get: (k) => (m.has(k) ? m.get(k) : null),
        put: (k, v) => {
          m.set(k, v);
        },
        size: () => m.size,
        keys: () => [...m.keys()],
      };
    };
    /**
     * Fake git. `dirty` models a staged delta (`diff --cached --quiet HEAD` exit 1). The
     * shipped `cacheUsable` never calls `diff`, so the branch is a TRAP: it only fires
     * when a mutation resurrects the removed index-cleanliness condition (T113).
     */
    const g4bFakeGit = (sha, dirty) => (args) => {
      const k = args.join(' ');
      if (k === 'rev-parse HEAD') return { ok: true, code: 0, out: sha + '\n', err: '', spawnError: null };
      if (k === 'diff --cached --quiet HEAD') {
        return { ok: true, code: dirty ? 1 : 0, out: '', err: '', spawnError: null };
      }
      return { ok: false, code: 127, out: '', err: '', spawnError: null };
    };
    const g4bCtx = (store, sha, wlText) => {
      const ctx = makeCtx(['g6-4-literals'], {
        whitelistText: { [G4B.internals.WHITELIST_REL]: wlText },
        whitelistSource: 'worktree',
      });
      ctx.git = g4bFakeGit(sha);
      if (store !== undefined) ctx.g4bCacheStore = store;
      // A non-empty base corpus: no fixture stands in for the `.md` corpus, so the probe
      // feeds it explicitly (the cache stores exactly this set).
      ctx.listAllMarkdown = () => ['docs/t027/probe-corpus.md'];
      ctx.showAt = () => '甲';
      return ctx;
    };
    const g4bSink = () => ({
      records: [],
      rec(id, verdict, label, detail) {
        this.records.push({ id, verdict, label, detail });
      },
    });
    const g4bRunWith = (store, sha, wlText, mod) => {
      const sink = g4bSink();
      (mod || G4B).run(g4bCtx(store, sha, wlText), sink);
      return sink;
    };
    const g4bCacheOf = (sink) => sink.records.filter((r) => r.id === 'G4b-cache');
    const g4bWord = (sink) => {
      const d = (g4bCacheOf(sink)[0] || {}).detail || '';
      const m = /^(hit|miss) ([0-9a-f]{12}) corpus=(\d+)$/.exec(d);
      return m ? { word: m[1], key12: m[2], corpus: m[3] } : null;
    };
    /**
     * Compile a copy of `source` with SEVERAL patches applied. One probe needs a module
     * that carries a source change AND a blinded digest at once, so the mutation stays
     * attributable to the digest (the same discipline as `loadMutatedModule`: the log
     * entry feeds F1, and the shipped file must stay byte-identical).
     */
    const g4bPatchedModule = (source, patches, tag) => {
      const before = fs.readFileSync(source);
      const original = decodeBuffer(before);
      let src = original;
      for (const p of patches) src = src.split(p[0]).join(p[1]);
      MUTATION_LOG.push({
        key: path.basename(source) + ':' + tag,
        op: 'sourcePatch',
        needle: patches.map((p) => p[0]).join(' + '),
        applied: src !== original,
      });
      const M = require('module');
      const mod = new M(source, null);
      mod.filename = source;
      mod.paths = M._nodeModulePaths(path.dirname(source));
      mod._compile(src, source);
      return { exports: mod.exports, applied: src !== original, identical: fs.readFileSync(source).equals(before) };
    };
    const W1 = '甲\tf\tr';
    const W2 = '甲乙\tf\tr';
    const hasVerdict = (sink) => verdictOf(sink.records, 'G4b') !== 'ABSENT';

    // ---- T108 positive control: the same key hits on the second run, the verdict does not.
    const t108Store = g4bMemStore();
    const t108a = g4bRunWith(t108Store, 'shaA', W1);
    const t108b = g4bRunWith(t108Store, 'shaA', W1);
    const t108w1 = g4bWord(t108a);
    const t108w2 = g4bWord(t108b);
    check(
      'T108 G4b cache positive control: the first run misses and the second run on the same key hits',
      g4bCacheOf(t108a).length === 1 && !!t108w1 && t108w1.word === 'miss' &&
        g4bCacheOf(t108b).length === 1 && !!t108w2 && t108w2.word === 'hit',
      'first=' + JSON.stringify(t108w1) + ' second=' + JSON.stringify(t108w2)
    );
    check(
      'T108 both runs report the same twelve-hex key prefix and the cached corpus size',
      !!t108w1 && !!t108w2 && t108w1.key12 === t108w2.key12 && t108w2.corpus === '1',
      JSON.stringify([t108w1, t108w2])
    );
    check(
      'T108 the hit caches the corpus only: the G4b verdict/detail are recomputed and still name the whitelist',
      verdictOf(t108b.records, 'G4b') === verdictOf(t108a.records, 'G4b') &&
        /whitelist=/.test(detailOf(t108b.records, 'G4b')),
      verdictOf(t108b.records, 'G4b') + ' :: ' + detailOf(t108b.records, 'G4b')
    );

    // ---- T109 counterexample 1: a changed resolved sha must miss.
    const SHA_SEG = "    rs === null ? 'none' : rs,";
    const t109Store = g4bMemStore();
    const t109a = g4bRunWith(t109Store, 'shaA', W1);
    const t109b = g4bRunWith(t109Store, 'shaB', W1);
    const t109w1 = g4bWord(t109a);
    const t109w2 = g4bWord(t109b);
    check(
      'T109 G4b cache counterexample 1: a changed HEAD sha misses, names a different key and stores a second entry',
      !!t109w2 && t109w2.word === 'miss' && !!t109w1 && t109w1.key12 !== t109w2.key12 && t109Store.size() === 2,
      JSON.stringify([t109w1, t109w2]) + ' entries=' + t109Store.size()
    );
    const t109Needles = decodeBuffer(fs.readFileSync(G4B_SOURCE)).split(SHA_SEG).length - 1;
    const m109 = loadMutatedModule(G4B_SOURCE, SHA_SEG, "    'none',", 'g4b-cache-sha-segment');
    const t109mStore = g4bMemStore();
    g4bRunWith(t109mStore, 'shaA', W1, m109.exports);
    const t109m = g4bWord(g4bRunWith(t109mStore, 'shaB', W1, m109.exports));
    check(
      'T109 G4b cache mutation applied + load-bearing: pinning the sha segment turns the second run into a hit',
      t109Needles === 1 && m109.applied === true && m109.identical === true && !!t109m && t109m.word === 'hit',
      'needles=' + t109Needles + ' applied=' + m109.applied + ' identical=' + m109.identical +
        ' second=' + JSON.stringify(t109m)
    );
    const t109rStore = g4bMemStore();
    g4bRunWith(t109rStore, 'shaA', W1);
    const t109r = g4bWord(g4bRunWith(t109rStore, 'shaB', W1));
    check(
      'T109 restore: g4b.js is byte-identical after the mutation window and the shipped module still misses on the new sha',
      m109.identical === true && !!t109r && t109r.word === 'miss',
      'identical=' + m109.identical + ' second=' + JSON.stringify(t109r)
    );

    // ---- T110 counterexample 2: a changed whitelist text must miss.
    const WL_SEG = '    sha256(text),';
    const t110Store = g4bMemStore();
    g4bRunWith(t110Store, 'shaA', W1);
    const t110b = g4bWord(g4bRunWith(t110Store, 'shaA', W2));
    check(
      'T110 G4b cache counterexample 2: a changed whitelist text misses and stores a second entry',
      !!t110b && t110b.word === 'miss' && t110Store.size() === 2,
      JSON.stringify(t110b) + ' entries=' + t110Store.size()
    );
    const t110Needles = decodeBuffer(fs.readFileSync(G4B_SOURCE)).split(WL_SEG).length - 1;
    const m110 = loadMutatedModule(G4B_SOURCE, WL_SEG, "    sha256(''),", 'g4b-cache-whitelist-digest');
    const t110mStore = g4bMemStore();
    g4bRunWith(t110mStore, 'shaA', W1, m110.exports);
    const t110m = g4bWord(g4bRunWith(t110mStore, 'shaA', W2, m110.exports));
    check(
      'T110 G4b cache mutation applied + load-bearing: pinning the whitelist digest turns the second run into a hit',
      t110Needles === 1 && m110.applied === true && m110.identical === true && !!t110m && t110m.word === 'hit',
      'needles=' + t110Needles + ' applied=' + m110.applied + ' identical=' + m110.identical +
        ' second=' + JSON.stringify(t110m)
    );
    const t110rStore = g4bMemStore();
    g4bRunWith(t110rStore, 'shaA', W1);
    const t110r = g4bWord(g4bRunWith(t110rStore, 'shaA', W2));
    check(
      'T110 restore: g4b.js is byte-identical after the mutation window and the shipped module still misses on the new whitelist',
      m110.identical === true && !!t110r && t110r.word === 'miss',
      'identical=' + m110.identical + ' second=' + JSON.stringify(t110r)
    );

    // ---- T111 counterexample 3: a changed criterion SOURCE must miss. The subject change
    // is a line of `run`, and `run` is exactly what `sourceDigest()` hashes - so the
    // mutation below blinds the digest to `runBody()` and must earn the cache back.
    const RUN_SEG = '  if (whitelist.error) throw new UsageError(whitelist.error);';
    const BLIND_SEG = '  return sha256(JSON.stringify([WHITELIST_REL, cjkChars.toString(), runBody()]));';
    const BLIND_TO = "  return sha256(JSON.stringify([WHITELIST_REL, cjkChars.toString(), 'blind']));";
    const m111 = loadMutatedModule(G4B_SOURCE, RUN_SEG, "  if (whitelist.error) throw new UsageError(whitelist.error + ' ');", 'p27-src-digest');
    const t111Store = g4bMemStore();
    g4bRunWith(t111Store, 'shaA', W1);
    const t111 = g4bWord(g4bRunWith(t111Store, 'shaA', W1, m111.exports));
    check(
      'T111 G4b cache counterexample 3: a changed criterion source misses even with the same sha and whitelist',
      m111.applied === true && m111.identical === true &&
        m111.exports.internals.sourceDigest() !== G4B.internals.sourceDigest() &&
        !!t111 && t111.word === 'miss',
      'applied=' + m111.applied + ' identical=' + m111.identical +
        ' digestDiffers=' + (m111.exports.internals.sourceDigest() !== G4B.internals.sourceDigest()) +
        ' second=' + JSON.stringify(t111)
    );
    const blindSeed = g4bPatchedModule(G4B_SOURCE, [[BLIND_SEG, BLIND_TO]], 'p27-src-digest-blind-seed');
    const blindSubject = g4bPatchedModule(
      G4B_SOURCE,
      [
        [BLIND_SEG, BLIND_TO],
        [RUN_SEG, "  if (whitelist.error) throw new UsageError(whitelist.error + ' ');"],
      ],
      'p27-src-digest-blind-subject'
    );
    const t111mStore = g4bMemStore();
    g4bRunWith(t111mStore, 'shaA', W1, blindSeed.exports);
    const t111m = g4bWord(g4bRunWith(t111mStore, 'shaA', W1, blindSubject.exports));
    check(
      'T111 G4b cache mutation applied + load-bearing: blinding the digest to the run body lets a changed source hit',
      blindSeed.applied === true && blindSeed.identical === true &&
        blindSubject.applied === true && blindSubject.identical === true &&
        !!t111m && t111m.word === 'hit',
      'seedApplied=' + blindSeed.applied + ' subjectApplied=' + blindSubject.applied +
        ' identical=' + (blindSeed.identical && blindSubject.identical) + ' second=' + JSON.stringify(t111m)
    );
    const t111rStore = g4bMemStore();
    g4bRunWith(t111rStore, 'shaA', W1);
    const t111r = g4bWord(g4bRunWith(t111rStore, 'shaA', W1, m111.exports));
    check(
      'T111 restore: g4b.js is byte-identical after all mutation windows and the shipped module still misses on the changed source',
      m111.identical === true && blindSeed.identical === true && blindSubject.identical === true &&
        !!t111r && t111r.word === 'miss',
      'identical=' + (m111.identical && blindSeed.identical && blindSubject.identical) +
        ' second=' + JSON.stringify(t111r)
    );

    // ---- T112 fail-open and key shape.
    const throwingStore = {
      get() {
        throw new Error('store unavailable');
      },
      put() {
        throw new Error('store unavailable');
      },
    };
    const t112a = g4bRunWith(throwingStore, 'shaA', W1);
    check(
      'T112 G4b cache fail-open 1: a store whose get() throws still yields a verdict and emits NO cache record',
      hasVerdict(t112a) && g4bCacheOf(t112a).length === 0,
      'verdict=' + verdictOf(t112a.records, 'G4b') + ' cacheRecords=' + g4bCacheOf(t112a).length
    );
    const t112Store = g4bMemStore();
    g4bRunWith(t112Store, 'shaA', W1);
    const t112Key = t112Store.keys()[0];
    t112Store.put(t112Key, { v: 2, corpus: 'x' });
    const t112b = g4bWord(g4bRunWith(t112Store, 'shaA', W1));
    const t112Rewritten = t112Store.get(t112Key);
    check(
      'T112 G4b cache fail-open 2: a malformed entry is a miss and is rewritten as a valid entry of this version',
      !!t112b && t112b.word === 'miss' && !!t112Rewritten &&
        t112Rewritten.v === Number(String(G4B.internals.CACHE_VERSION).replace(/^v/, '')) && Array.isArray(t112Rewritten.corpus),
      'second=' + JSON.stringify(t112b) + ' rewritten=' + JSON.stringify(t112Rewritten)
    );
    const t112Shape = G4B.internals.keyString(g4bCtx(g4bMemStore(), 'shaA', W1)).split('|');
    check(
      'T112 G4b cache key shape: six pipe-separated segments starting with the format version',
      t112Shape.length === 6 && t112Shape[0] === G4B.internals.CACHE_VERSION && t112Shape[1] === 'shaA' &&
        t112Shape[2] === 'tree' && t112Shape[3] === 'worktree',
      t112Shape.join(' / ')
    );
    const t112OffStore = g4bMemStore();
    const t112OffCtx = g4bCtx(t112OffStore, 'shaA', W1);
    t112OffCtx.g4bCacheDisabled = true;
    const t112OffSink = g4bSink();
    G4B.run(t112OffCtx, t112OffSink);
    check(
      'T112 G4b cache switched off: g4bCacheDisabled forces the full scan and emits NO cache record',
      hasVerdict(t112OffSink) && g4bCacheOf(t112OffSink).length === 0 && t112OffStore.size() === 0,
      'cacheRecords=' + g4bCacheOf(t112OffSink).length + ' entries=' + t112OffStore.size()
    );
    const t112NoShaCtx = g4bCtx(g4bMemStore(), 'shaA', W1);
    t112NoShaCtx.git = () => ({ ok: false, code: 127, out: '', err: '', spawnError: null });
    const t112NoShaSink = g4bSink();
    G4B.run(t112NoShaCtx, t112NoShaSink);
    check(
      'T112 G4b cache switched off when git cannot resolve the corpus revision (silent full scan, no record)',
      hasVerdict(t112NoShaSink) && g4bCacheOf(t112NoShaSink).length === 0,
      'cacheRecords=' + g4bCacheOf(t112NoShaSink).length
    );

    // ---- T113: index dirtiness must NOT disable the cache. Condition ③ of the first
    // design ("cache only while `git diff --cached --quiet HEAD` exits 0") was ruled a
    // redundant over-protection by ① and REMOVED. This face pins the removal: the `dirty`
    // fixture makes the staged delta observable, so a resurrected condition ③ turns red
    // here instead of hiding behind a clean-working-tree run.
    const DIRTY_SEG = '  if (resolvedSha(ctx) === null) return false;\n  return true;';
    const DIRTY_TO =
      '  if (resolvedSha(ctx) === null) return false;\n' +
      "  if (ctx.kind === 'tree' || ctx.kind === 'index') {\n" +
      "    try { const r = ctx.git(['diff', '--cached', '--quiet', 'HEAD']); if (!r || r.code !== 0) return false; } catch (e) { return false; }\n" +
      '  }\n' +
      '  return true;';
    const g4bRunDirty = (store, sha, wlText, dirty, mod) => {
      const ctx = g4bCtx(store, sha, wlText);
      ctx.git = g4bFakeGit(sha, dirty);
      const sink = g4bSink();
      (mod || G4B).run(ctx, sink);
      return sink;
    };
    const T113_NAME =
      'T113 G4b cache index-dirtiness independence: a staged delta does not disable the cache for tree/index ' +
      '(condition 3 must not resurrect)';
    const t113Store = g4bMemStore();
    const t113a = g4bRunDirty(t113Store, 'shaA', W1, true);
    const t113b = g4bRunDirty(t113Store, 'shaA', W1, true);
    const t113w1 = g4bWord(t113a);
    const t113w2 = g4bWord(t113b);
    check(
      T113_NAME + ' - run 1 misses and still produces the verdict',
      g4bCacheOf(t113a).length === 1 && hasVerdict(t113a) && !!t113w1 && t113w1.word === 'miss',
      'first=' + JSON.stringify(t113w1) + ' verdict=' + verdictOf(t113a.records, 'G4b')
    );
    check(
      T113_NAME + ' - run 2 hits on the same sha and whitelist',
      g4bCacheOf(t113b).length === 1 && !!t113w2 && t113w2.word === 'hit' &&
        t113Store.size() === 1 && !!t113w1 && t113w1.key12 === t113w2.key12,
      'second=' + JSON.stringify(t113w2) + ' entries=' + t113Store.size()
    );
    const t113Clean = g4bRunDirty(g4bMemStore(), 'shaA', W1, false);
    const t113CleanV = verdictOf(t113Clean.records, 'G4b') + ' :: ' + detailOf(t113Clean.records, 'G4b');
    const t113DirtyV = verdictOf(t113a.records, 'G4b') + ' :: ' + detailOf(t113a.records, 'G4b');
    check(
      T113_NAME + ' - the dirty and clean fixtures yield the identical G4b verdict and detail',
      hasVerdict(t113a) && hasVerdict(t113Clean) && t113CleanV === t113DirtyV,
      'dirty=' + t113DirtyV + ' clean=' + t113CleanV
    );
    const t113KeyCtx = g4bCtx(g4bMemStore(), 'shaA', W1);
    t113KeyCtx.git = g4bFakeGit('shaA', true);
    const t113Shape = G4B.internals.keyString(t113KeyCtx).split('|');
    check(
      T113_NAME + ' - the six-segment key shape does not degrade under a dirty index',
      t113Shape.length === 6 && t113Shape[0] === G4B.internals.CACHE_VERSION && t113Shape[1] === 'shaA' && t113Shape[2] === 'tree',
      t113Shape.join(' / ')
    );
    const t113Needles = decodeBuffer(fs.readFileSync(G4B_SOURCE)).split(DIRTY_SEG).length - 1;
    const m113 = loadMutatedModule(G4B_SOURCE, DIRTY_SEG, DIRTY_TO, 'p27-dirty-index-resurrect');
    const t113mStore = g4bMemStore();
    const t113m = g4bRunDirty(t113mStore, 'shaA', W1, true, m113.exports);
    check(
      T113_NAME + ' - mutation applied + load-bearing: resurrecting condition 3 removes every G4b-cache record',
      t113Needles === 1 && m113.applied === true && m113.identical === true &&
        hasVerdict(t113m) && g4bCacheOf(t113m).length === 0 && t113mStore.size() === 0,
      'needles=' + t113Needles + ' applied=' + m113.applied + ' identical=' + m113.identical +
        ' cacheRecords=' + g4bCacheOf(t113m).length + ' entries=' + t113mStore.size()
    );
    const t113rStore = g4bMemStore();
    g4bRunDirty(t113rStore, 'shaA', W1, true);
    const t113r = g4bWord(g4bRunDirty(t113rStore, 'shaA', W1, true));
    check(
      'T113 restore: g4b.js is byte-identical after the mutation window and the shipped module still hits on a dirty index',
      m113.identical === true && !!t113r && t113r.word === 'hit',
      'identical=' + m113.identical + ' second=' + JSON.stringify(t113r)
    );
  }

  // ---- T114-T116: G4b corpus enumeration is decoupled from the index (slice
  // G4B-CORPUS-DECOUPLE, OB-120). The corpus must be the HEAD snapshot in BOTH scopes, so a
  // staged `.md` deletion can neither shrink it below the truth nor make a warm run disagree
  // with a cold one. The fake git serves BOTH enumerations so the old `ls-files` path stays
  // observable: it answers with the index (which lost the deleted file), and only the
  // object-store answer carries the single "丙" source of the corpus.
  {
    const ENUM_DELETED = 'docs/t027/probe-corpus.md';
    const ENUM_OTHER = 'docs/t027/probe-other.md';
    const ENUM_NEW = 'docs/t027/probe-new.md';
    // "丙" is NOT in tools/gates/cjk-newwords.txt (甲/乙 are), which is what makes the
    // verdict below depend on the corpus instead of on the whitelist.
    const CYCLE = '\u4e19';
    const calls = [];
    const enumGit = (args) => {
      calls.push(args.join(' '));
      const k = args.join(' ');
      const ok = (out) => ({ ok: true, code: 0, out, err: '', spawnError: null });
      if (k === 'status --porcelain=v1 -uall -z') return ok('D  ' + ENUM_DELETED + '\0?? ' + ENUM_NEW + '\0');
      if (k === 'ls-tree -r -z --name-only HEAD') return ok(ENUM_DELETED + '\0' + ENUM_OTHER + '\0');
      if (k === 'ls-files') return ok(ENUM_OTHER + '\0');
      if (k === 'rev-parse HEAD') return ok('enumsha\n');
      if (k === 'show HEAD:' + ENUM_DELETED) return ok(CYCLE);
      if (k === 'show HEAD:' + ENUM_OTHER) return ok('');
      return { ok: false, code: 127, out: '', err: '', spawnError: null };
    };
    const enumStore = () => {
      const m = new Map();
      return {
        get: (k) => (m.has(k) ? m.get(k) : null),
        put: (k, v) => {
          m.set(k, v);
        },
        size: () => m.size,
        values: () => [...m.values()],
      };
    };
    const enumCtx = (store) => {
      const ctx = createContext({
        repoRoot: selftestRepoRoot(),
        scope: 'tree',
        spawnGit: (root, args) => enumGit(args),
      });
      const hunks = (p) => (p === ENUM_NEW ? [{ n: 1, text: CYCLE }] : []);
      // G4b scans `ctx.addedLines`, which is a closure over the REAL `addedHunks`, so both
      // seams are replaced: keeping only `addedHunks` would make the added line (and with it
      // the whole verdict) unreachable, i.e. the assertions below could never go red.
      ctx.addedHunks = hunks;
      ctx.addedLines = (p) => hunks(p).map((h) => h.text);
      ctx.g4bCacheStore = store;
      return ctx;
    };
    const enumSink = () => ({
      records: [],
      rec(id, verdict, label, detail) {
        this.records.push({ id, verdict, label, detail });
      },
    });
    const enumWord = (sink) => {
      const r = sink.records.filter((x) => x.id === 'G4b-cache')[0] || {};
      const m = /^(hit|miss) ([0-9a-f]{12}) corpus=(\d+)$/.exec(r.detail || '');
      return m ? { word: m[1], key12: m[2], corpus: m[3] } : null;
    };

    // ---- T114: the enumeration source is the object store, not the index.
    const t114List = enumCtx(enumStore()).listAllMarkdown();
    check(
      'T114 G4b corpus enumeration reads the object store: ls-tree HEAD answers and ls-files is never called',
      JSON.stringify(t114List) === JSON.stringify([ENUM_DELETED, ENUM_OTHER]) &&
        calls.indexOf('ls-tree -r -z --name-only HEAD') >= 0 &&
        !calls.some((c) => c === 'ls-files' || c.indexOf('ls-files ') === 0),
      'list=' + JSON.stringify(t114List) + ' calls=' + JSON.stringify(calls)
    );

    // ---- T115: a staged `.md` deletion must not move the corpus under the cache.
    const t115Store = enumStore();
    const t115Ctx = enumCtx(t115Store);
    const t115Cold = enumSink();
    G4B.run(t115Ctx, t115Cold);
    const t115Hot = enumSink();
    G4B.run(t115Ctx, t115Hot);
    const t115w1 = enumWord(t115Cold);
    const t115w2 = enumWord(t115Hot);
    check(
      'T115 G4b corpus cold/warm equivalence under a staged markdown deletion: miss then hit, corpus=1 both times',
      !!t115w1 && t115w1.word === 'miss' && t115w1.corpus === '1' &&
        !!t115w2 && t115w2.word === 'hit' && t115w2.corpus === '1',
      'cold=' + JSON.stringify(t115w1) + ' warm=' + JSON.stringify(t115w2)
    );
    const t115v1 = verdictOf(t115Cold.records, 'G4b');
    const t115v2 = verdictOf(t115Hot.records, 'G4b');
    check(
      'T115 both runs PASS on the HEAD corpus (an ls-files fallback drops the only "丙" and turns this red) and agree',
      t115v1 === 'PASS' && t115v2 === 'PASS' && t115v1 === t115v2,
      'cold=' + t115v1 + ' warm=' + t115v2 + ' detail=' + detailOf(t115Cold.records, 'G4b')
    );

    // ---- T116: the stored value version tracks CACHE_VERSION (never a hard-coded literal).
    const t116Stored = t115Store.values();
    const t116Want = Number(String(G4B.internals.CACHE_VERSION).replace(/^v/, ''));
    check(
      'T116 the cached entry carries v === CACHE_VERSION (G4B-CORPUS-DECOUPLE bumped both to v2)',
      t116Stored.length === 1 && !!t116Stored[0] && t116Stored[0].v === t116Want && Array.isArray(t116Stored[0].corpus),
      'stored=' + JSON.stringify(t116Stored) + ' want=' + t116Want
    );
  }

  // ---- T117: the range scope enumerates the corpus at the range BASE with the same NUL
  // separated object-store listing as tree scope. Before G4B-CORPUS-DECOUPLE the range branch
  // used `ls-tree -r --name-only` (newline separated) and tree used `ls-files`; both forms must
  // stay rejected. A newline split over NUL-terminated output yields one entry that still carries
  // the NUL, so it fails the `.md` filter and assertion 1 goes red if only the separator regresses.
  {
    const RANGE_MD = 'docs/t027/probe-range.md';
    const RANGE_TXT = 'docs/t027/probe-range.txt';
    const rangeCalls = [];
    const rangeGit = (args) => {
      const k = args.join(' ');
      rangeCalls.push(k);
      const ok = (out) => ({ ok: true, code: 0, out, err: '', spawnError: null });
      if (k === 'rev-parse --verify --quiet base1^{commit}') return ok('base1\n');
      if (k === 'rev-parse --verify --quiet head1^{commit}') return ok('head1\n');
      if (k === 'diff --name-status -z base1 head1') return ok('M\0' + RANGE_MD + '\0');
      if (k === 'ls-tree -r -z --name-only base1') return ok(RANGE_MD + '\0' + RANGE_TXT + '\0');
      return { ok: false, code: 127, out: '', err: '', spawnError: null };
    };
    const rangeCtx = createContext({
      repoRoot: selftestRepoRoot(),
      scope: 'range:base1..head1',
      spawnGit: (root, args) => rangeGit(args),
    });
    const rangeList = rangeCtx.listAllMarkdown();
    check(
      'T117 G4b range-scope corpus enumeration is NUL-separated ls-tree at the range base (the pre-slice newline form and ls-files are both rejected)',
      JSON.stringify(rangeList) === JSON.stringify([RANGE_MD]) &&
        rangeCalls.indexOf('ls-tree -r -z --name-only base1') >= 0 &&
        !rangeCalls.some((c) => c === 'ls-files' || c.indexOf('ls-files ') === 0) &&
        !rangeCalls.some((c) => c.indexOf('ls-tree -r --name-only') === 0),
      'list=' + JSON.stringify(rangeList) + ' calls=' + JSON.stringify(rangeCalls)
    );
  }

  // ---- T118: the index scope must enumerate the same HEAD object-store snapshot as the tree
  // scope. A `kind === 'index'` special case (e.g. falling back to `ls-files`) would silently
  // reintroduce the staged-deletion corpus shrink that OB-120 removed, so the fake answers
  // `ls-files` with the WRONG set: any index-only enumeration branch turns assertion 3 red.
  {
    const IDX_MD = 'docs/t027/probe-index.md';
    const IDX_MD_UPPER = 'docs/t027/probe-index.MD';
    const IDX_TXT = 'docs/t027/probe-index.txt';
    const indexCalls = [];
    const indexGit = (args) => {
      const k = args.join(' ');
      indexCalls.push(k);
      const ok = (out) => ({ ok: true, code: 0, out, err: '', spawnError: null });
      if (k === 'status --porcelain=v1 -uall -z') return ok('M  ' + IDX_MD + '\0M  ' + IDX_MD_UPPER + '\0');
      if (k === 'ls-tree -r -z --name-only HEAD') return ok(IDX_MD + '\0' + IDX_MD_UPPER + '\0' + IDX_TXT + '\0');
      if (k === 'ls-files') return ok(IDX_TXT + '\0');
      if (k.indexOf('diff --cached -U0 --no-color -- ') === 0 || k.indexOf('diff -U0 --no-color -- ') === 0) return ok('');
      return { ok: false, code: 127, out: '', err: '', spawnError: null };
    };
    const indexCtx = createContext({
      repoRoot: selftestRepoRoot(),
      scope: 'index',
      spawnGit: (root, args) => indexGit(args),
    });
    const indexList = indexCtx.listAllMarkdown();
    check(
      'T118 G4b index-scope corpus enumeration also reads ls-tree HEAD with NUL separation (an ls-files fallback or a non-HEAD ref turns this red, and the .MD suffix survives)',
      JSON.stringify(indexList) === JSON.stringify([IDX_MD, IDX_MD_UPPER]) &&
        indexCalls.indexOf('ls-tree -r -z --name-only HEAD') >= 0 &&
        !indexCalls.some((c) => c === 'ls-files' || c.indexOf('ls-files ') === 0) &&
        !indexCalls.some((c) => c.indexOf('ls-tree -r --name-only') === 0),
      'list=' + JSON.stringify(indexList) + ' calls=' + JSON.stringify(indexCalls)
    );
  }

  // ---- T125-T129: the G4b cache directory bound (LRU eviction, slice P67 #1 step B).
  // `evictToCap(dir, cap, statFn, unlinkFn)` keeps at most `cap` entries and picks the
  // survivors by file mtime - the access stamp that `put` (fresh write) and `get` (touch)
  // maintain. The faces below pin, in order: the LRU ORDER and the entry-name filter, the
  // cap boundary arithmetic, the `put` -> `evictToCap` wiring against the real CACHE_CAP,
  // hit/cold equivalence (a touch must never rewrite the stored value), and fail-open at
  // every injection point. Each face names the guard it falsifies. Every temporary
  // directory lives under the OS temp root and is removed in the `finally`, so the
  // repository tree is never written by this block.
  {
    const osTmp = require('os');
    const ENTRY_RE_LOCAL = /^[0-9a-f]{64}\.json$/;
    const BASE = Date.UTC(2021, 0, 1);
    const dirs = [];
    const mkTemp = (tag) => {
      const d = fs.mkdtempSync(path.join(osTmp.tmpdir(), 'prfrail-g4b-' + tag + '-'));
      dirs.push(d);
      return d;
    };
    const dropDir = (dir) => {
      let names = [];
      try {
        names = fs.readdirSync(dir);
      } catch (e) {
        return; // already gone
      }
      for (const n of names) {
        try {
          fs.unlinkSync(path.join(dir, n));
        } catch (e) {
          /* best effort */
        }
      }
      try {
        fs.rmdirSync(dir);
      } catch (e) {
        /* best effort: a leftover empty temp directory must not fail the suite */
      }
    };
    // Cache entry FILE name: exactly the 64 hex characters of the key plus `.json`, i.e.
    // what `CACHE_ENTRY_RE` accepts and what `readdirSync` reports (suffix included).
    const entryName = (i) => i.toString(16).padStart(64, '0') + '.json';
    const writeEntry = (dir, name, ms) => {
      const file = path.join(dir, name);
      fs.writeFileSync(file, '{"v":2,"corpus":[]}', 'utf8');
      fs.utimesSync(file, new Date(ms), new Date(ms));
      return file;
    };
    const entriesOf = (dir) => {
      try {
        return fs.readdirSync(dir).filter((n) => ENTRY_RE_LOCAL.test(n)).sort();
      } catch (e) {
        return [];
      }
    };
    const memStore2 = () => {
      const m = new Map();
      return {
        get: (k) => (m.has(k) ? m.get(k) : null),
        put: (k, v) => {
          m.set(k, v);
        },
      };
    };
    /**
     * Real disk-backed context: no injected store and `g4bCacheDir` pointing at the temp
     * directory, so `run` exercises the SHIPPED `diskStore` (write + touch + eviction).
     * Omitting `dir` leaves the store unset so the caller can inject a memory one.
     */
    const g4bCtx2 = (wlText, dir) => {
      const ctx = makeCtx(['g6-4-literals'], {
        whitelistText: { [G4B.internals.WHITELIST_REL]: wlText },
        whitelistSource: 'worktree',
      });
      ctx.git = (args) => {
        const k = args.join(' ');
        if (k === 'rev-parse HEAD') return { ok: true, code: 0, out: 'shaA\n', err: '', spawnError: null };
        return { ok: false, code: 127, out: '', err: '', spawnError: null };
      };
      ctx.listAllMarkdown = () => ['docs/t027/probe-corpus.md'];
      ctx.showAt = () => '甲';
      if (dir !== undefined) ctx.g4bCacheDir = dir;
      return ctx;
    };
    const g4bSink2 = () => ({
      records: [],
      rec(id, verdict, label, detail) {
        this.records.push({ id, verdict, label, detail });
      },
    });
    const g4bCacheRecs = (sink) => sink.records.filter((r) => r.id === 'G4b-cache');
    const g4bCacheWord = (sink) => {
      const d = (g4bCacheRecs(sink)[0] || {}).detail || '';
      const m = /^(hit|miss) ([0-9a-f]{12}) corpus=(\d+)$/.exec(d);
      return m ? { word: m[1], key12: m[2], corpus: m[3] } : null;
    };
    const W1 = '甲\tf\tr';

    try {
      // ---- T125: LRU order and the entry-name filter, driven by REAL mtimes. The stamps
      // are ASCENDING in index order but the names sort the OTHER way round, so a pass that
      // follows `readdir` order instead of mtime keeps the wrong three.
      const dirLru = mkTemp('lru');
      [0, 1, 2, 3, 4].forEach((i) => writeEntry(dirLru, entryName(i), BASE + (4 - i) * 60000));
      const removedLru = G4B.internals.evictToCap(dirLru, 2);
      const leftLru = entriesOf(dirLru);
      // Guard: `entries.sort((a, b) => a.mtime - b.mtime)` + the `excess` loop. Dropping
      // the sort (readdir order = alphabetical here) or evicting the newest entries instead
      // turns the survivor set red; a wrong return count also fails here.
      check(
        'T125 evictToCap evicts the OLDEST mtimes first and returns the exact number removed (5 entries, cap 2, names ordered against the clock)',
        removedLru === 3 && JSON.stringify(leftLru) === JSON.stringify([entryName(0), entryName(1)]),
        'removed=' + removedLru + ' left=' + JSON.stringify(leftLru)
      );

      const dirRe = mkTemp('name-filter');
      writeEntry(dirRe, entryName(9), BASE); // the ONLY real entry, and the NEWEST stamp
      const nearMiss = path.join(dirRe, 'a'.repeat(63) + '.json');
      fs.writeFileSync(nearMiss, '{}', 'utf8');
      fs.utimesSync(nearMiss, new Date(BASE - 60000), new Date(BASE - 60000)); // older
      const tmpShape = path.join(dirRe, entryName(8) + '.tmp.4242.7');
      fs.writeFileSync(tmpShape, '{}', 'utf8');
      fs.utimesSync(tmpShape, new Date(BASE - 120000), new Date(BASE - 120000)); // oldest
      const removedRe = G4B.internals.evictToCap(dirRe, 0);
      // Guard: `if (!CACHE_ENTRY_RE.test(name)) continue;`. Without it the 63-hex near-miss
      // and the atomic temp file - both OLDER than the real entry - are the candidates and
      // the real entry is the one that survives.
      check(
        'T125 evictToCap only considers CACHE_ENTRY_RE names: a 63-hex near-miss and an atomic temp file survive a cap=0 pass that removes the single real entry',
        removedRe === 1 && entriesOf(dirRe).length === 0 &&
          fs.existsSync(nearMiss) && fs.existsSync(tmpShape),
        'removed=' + removedRe + ' entries=' + JSON.stringify(entriesOf(dirRe)) +
          ' nearMiss=' + fs.existsSync(nearMiss) + ' tmp=' + fs.existsSync(tmpShape)
      );

      // ---- T126: the cap boundary arithmetic (`excess = entries.length - cap`).
      const dirEq = mkTemp('cap-equal');
      [0, 1, 2, 3].forEach((i) => writeEntry(dirEq, entryName(i), BASE + i * 60000));
      const removedEq = G4B.internals.evictToCap(dirEq, 4);
      // Guard: `if (!(excess > 0)) return 0;`. An off-by-one (`>= 0`) deletes at exactly cap.
      check(
        'T126 entries == cap: evictToCap returns 0 and deletes nothing (the excess > 0 guard)',
        removedEq === 0 && entriesOf(dirEq).length === 4,
        'removed=' + removedEq + ' entries=' + entriesOf(dirEq).length
      );

      const dirUnder = mkTemp('cap-under');
      [0, 1].forEach((i) => writeEntry(dirUnder, entryName(i), BASE + i * 60000));
      const removedUnder = G4B.internals.evictToCap(dirUnder, 5);
      check(
        'T126 entries < cap: evictToCap returns 0 and keeps every entry',
        removedUnder === 0 && entriesOf(dirUnder).length === 2,
        'removed=' + removedUnder + ' entries=' + entriesOf(dirUnder).length
      );

      const dirOver = mkTemp('cap-over');
      [0, 1, 2, 3, 4, 5].forEach((i) => writeEntry(dirOver, entryName(i), BASE + i * 60000));
      const removedOver = G4B.internals.evictToCap(dirOver, 3);
      // Guard: `const excess = entries.length - cap` (not "delete until empty", not "keep the
      // OLDEST cap"): the survivors must be the newest three.
      check(
        'T126 entries > cap: exactly entries - cap are removed and the newest cap survive',
        removedOver === 3 &&
          JSON.stringify(entriesOf(dirOver)) === JSON.stringify([entryName(3), entryName(4), entryName(5)]),
        'removed=' + removedOver + ' left=' + JSON.stringify(entriesOf(dirOver))
      );

      // ---- T127: `put` really evicts, against the SHIPPED CACHE_CAP.
      const dirPut = mkTemp('put-wiring');
      const cap = G4B.internals.CACHE_CAP;
      const poisoned = [];
      for (let i = 0; i < cap; i += 1) {
        poisoned.push(entryName(i));
        writeEntry(dirPut, entryName(i), BASE + i * 60000);
      }
      const beforePut = entriesOf(dirPut).length;
      const putSink = g4bSink2();
      G4B.run(g4bCtx2(W1, dirPut), putSink);
      const putWord = g4bCacheWord(putSink);
      const afterPut = entriesOf(dirPut);
      const fresh = afterPut.filter((n) => poisoned.indexOf(n) < 0);
      // Guard: the fixture precondition + the miss. If the run hit instead of writing, no
      // eviction pass would happen at all and the assertions below would be vacuous.
      check(
        'T127 the fixture starts at exactly CACHE_CAP (' + cap + ') entries and the run misses, so the write that triggers eviction really happened',
        cap > 1 && beforePut === cap && !!putWord && putWord.word === 'miss',
        'cap=' + cap + ' before=' + beforePut + ' word=' + JSON.stringify(putWord)
      );
      // Guard: the `evictToCap(dir, CACHE_CAP)` call at the end of `diskStore.put`. Removing
      // it leaves cap + 1 entries; passing any other cap leaves a different size; evicting
      // the wrong side loses the newest poisoned entry instead of the oldest.
      check(
        'T127 put keeps the directory at CACHE_CAP: the oldest entry is gone, the newest and the freshly written one survive',
        afterPut.length === cap && fresh.length === 1 &&
          afterPut.indexOf(entryName(0)) < 0 && afterPut.indexOf(entryName(cap - 1)) >= 0,
        'after=' + afterPut.length + ' fresh=' + JSON.stringify(fresh) + ' oldestGone=' + (afterPut.indexOf(entryName(0)) < 0)
      );

      // ---- T128: a hit must be indistinguishable from a cold run.
      const dirHit = mkTemp('hit-equivalence');
      const coldSink = g4bSink2();
      G4B.run(g4bCtx2(W1, dirHit), coldSink);
      const coldWord = g4bCacheWord(coldSink);
      const coldFiles = entriesOf(dirHit);
      const storedFile = coldFiles.length === 1 ? path.join(dirHit, coldFiles[0]) : '';
      const rawCold = storedFile === '' ? '' : fs.readFileSync(storedFile, 'utf8');
      let parsedCold = null;
      try {
        parsedCold = JSON.parse(rawCold);
      } catch (e) {
        parsedCold = null;
      }
      const wantShape = JSON.stringify({ v: 2, corpus: ['甲'] });
      // Guard: the `put` payload `{v: 2, corpus: [...corpus]}` + `validValue`'s shape test.
      // Storing anything else (a verdict, the whitelist, the added lines) or a wider object
      // changes the bytes below; the version is read from CACHE_VERSION, not hard-coded.
      check(
        'T128 the cold run stores exactly {v:2, corpus:[...]} and nothing else',
        !!coldWord && coldWord.word === 'miss' && coldFiles.length === 1 && rawCold === wantShape &&
          !!parsedCold && parsedCold.v === Number(String(G4B.internals.CACHE_VERSION).replace(/^v/, '')) &&
          Array.isArray(parsedCold.corpus) && parsedCold.corpus.every((c) => typeof c === 'string'),
        'files=' + JSON.stringify(coldFiles) + ' raw=' + rawCold
      );

      const mtimeSeeded = BASE;
      fs.utimesSync(storedFile, new Date(mtimeSeeded), new Date(mtimeSeeded));
      const warmSink = g4bSink2();
      G4B.run(g4bCtx2(W1, dirHit), warmSink);
      const warmWord = g4bCacheWord(warmSink);
      // Guard: the corpus is the ONLY cached state - the verdict and its detail are
      // recomputed on every hit, so a hit can never mask a finding.
      check(
        'T128 a hit reproduces the cold run: same key prefix, same verdict, same detail, cached corpus size 1',
        !!warmWord && warmWord.word === 'hit' && warmWord.corpus === '1' && !!coldWord &&
          warmWord.key12 === coldWord.key12 &&
          verdictOf(warmSink.records, 'G4b') === verdictOf(coldSink.records, 'G4b') &&
          detailOf(warmSink.records, 'G4b') === detailOf(coldSink.records, 'G4b'),
        'cold=' + verdictOf(coldSink.records, 'G4b') + ' warm=' + verdictOf(warmSink.records, 'G4b') +
          ' word=' + JSON.stringify(warmWord) + ' detail=' + detailOf(warmSink.records, 'G4b')
      );

      const mtimeAfterHit = fs.statSync(storedFile).mtimeMs;
      const rawAfterHit = fs.readFileSync(storedFile, 'utf8');
      // Guard: the `fs.utimesSync(file, now, now)` access stamp in `diskStore.get` (drop it
      // and the mtime stays at the seeded 2021 stamp, so LRU degenerates to insertion order)
      // AND the rule that a touch never rewrites the value (the bytes must stay identical).
      check(
        'T128 the hit touches the entry (mtime advances past the seeded stamp) without rewriting the stored value',
        mtimeAfterHit > mtimeSeeded && rawAfterHit === rawCold,
        'seeded=' + mtimeSeeded + ' after=' + mtimeAfterHit + ' bytesStable=' + (rawAfterHit === rawCold)
      );

      // ---- T129 (a): a throwing unlinkFn must never escape eviction.
      const dirUnlink = mkTemp('fail-unlink');
      [0, 1, 2].forEach((i) => writeEntry(dirUnlink, entryName(i), BASE + i * 60000));
      let unlinkThrew = null;
      let unlinkRemoved = null;
      try {
        unlinkRemoved = G4B.internals.evictToCap(dirUnlink, 1, undefined, () => {
          throw new Error('EBUSY: simulated lock');
        });
      } catch (e) {
        unlinkThrew = e;
      }
      // Guard: the per-entry try/catch around `unlink(...)`. Without it the EBUSY escapes
      // and the whole G4b run dies inside `put`, i.e. an optimisation would break the gate.
      check(
        'T129 fail-open (a): a throwing unlinkFn neither escapes nor loses an entry (0 removed, all 3 survive)',
        unlinkThrew === null && unlinkRemoved === 0 && entriesOf(dirUnlink).length === 3,
        'threw=' + (unlinkThrew === null ? 'no' : String(unlinkThrew)) + ' removed=' + unlinkRemoved +
          ' entries=' + entriesOf(dirUnlink).length
      );

      // ---- T129 (b): an entry whose stat() throws is not counted.
      const dirStat = mkTemp('fail-stat');
      [0, 1, 2, 3].forEach((i) => writeEntry(dirStat, entryName(i), BASE + i * 60000));
      const blind = [entryName(0), entryName(1)]; // the two OLDEST, i.e. the ones that would go
      let statThrew = null;
      let statRemoved = null;
      try {
        statRemoved = G4B.internals.evictToCap(
          dirStat,
          2,
          (f) => {
            if (blind.indexOf(path.basename(f)) >= 0) throw new Error('EACCES: simulated');
            return fs.statSync(f);
          },
          undefined
        );
      } catch (e) {
        statThrew = e;
      }
      // Guard: the try/catch around `stat(file)`. An unreadable entry must be SKIPPED, not
      // counted: 4 files - 2 unreadable = 2 == cap, so nothing is evicted. Counting a
      // throwing entry with mtime 0 instead would evict it (and one more) => red.
      check(
        'T129 fail-open (b): an entry whose stat() throws is skipped, not counted, and does not throw (2 of 4 counted, cap 2, 0 removed)',
        statThrew === null && statRemoved === 0 && entriesOf(dirStat).length === 4,
        'threw=' + (statThrew === null ? 'no' : String(statThrew)) + ' removed=' + statRemoved +
          ' entries=' + entriesOf(dirStat).length
      );

      // ---- T129 (c): an unreadable directory returns 0 instead of throwing.
      const dirGhost = mkTemp('fail-readdir');
      const missing = path.join(dirGhost, 'no-such-subdir', 'deeper');
      const plainFile = path.join(dirGhost, 'plain.txt');
      fs.writeFileSync(plainFile, 'x', 'utf8');
      let readThrew = null;
      let missRemoved = null;
      let fileRemoved = null;
      try {
        missRemoved = G4B.internals.evictToCap(missing, 0); // ENOENT
        fileRemoved = G4B.internals.evictToCap(plainFile, 0); // ENOTDIR
      } catch (e) {
        readThrew = e;
      }
      // Guard: the try/catch around `fs.readdirSync(dir)` (missing path => ENOENT, a regular
      // file => ENOTDIR). Both must degrade to "nothing to evict".
      check(
        'T129 fail-open (c): a missing directory and a non-directory path both return 0 without throwing',
        readThrew === null && missRemoved === 0 && fileRemoved === 0,
        'threw=' + (readThrew === null ? 'no' : String(readThrew)) +
          ' missing=' + missRemoved + ' nonDir=' + fileRemoved
      );

      // ---- T129 (d): an unusable cache directory must not change the verdict.
      const dirBlock = mkTemp('fail-store');
      const blocker = path.join(dirBlock, 'blocker');
      fs.writeFileSync(blocker, 'x', 'utf8');
      const refSink = g4bSink2();
      const refCtx = g4bCtx2(W1);
      refCtx.g4bCacheStore = memStore2(); // healthy run: no disk, no eviction
      G4B.run(refCtx, refSink);
      const blockedSink = g4bSink2();
      let storeThrew = null;
      try {
        G4B.run(g4bCtx2(W1, blocker), blockedSink); // mkdirSync on a regular file => EEXIST
      } catch (e) {
        storeThrew = e;
      }
      // Guard: the `storeOf(ctx)` try/catch in `run` (an unusable store degrades to the full
      // scan) plus the rule that the cache never carries the verdict - the blocked run must
      // judge exactly like the healthy one.
      check(
        'T129 fail-open (d): an unusable cache directory degrades to the full scan - no cache record, no exception, verdict and detail identical to a healthy run',
        storeThrew === null && g4bCacheRecs(blockedSink).length === 0 &&
          verdictOf(blockedSink.records, 'G4b') === verdictOf(refSink.records, 'G4b') &&
          detailOf(blockedSink.records, 'G4b') === detailOf(refSink.records, 'G4b'),
        'threw=' + (storeThrew === null ? 'no' : String(storeThrew)) +
          ' cacheRecords=' + g4bCacheRecs(blockedSink).length +
          ' blocked=' + verdictOf(blockedSink.records, 'G4b') + ' ref=' + verdictOf(refSink.records, 'G4b')
      );

      // ---- T130: the shipped cap value itself, pinned to a LITERAL.
      // T127 derives its expectation from `G4B.internals.CACHE_CAP`, so it stays green if
      // the cap drifts (e.g. 100 -> 101): the implementation and the expectation would move
      // together and the bound would weaken silently. This face is the falsifiable anchor -
      // change `CACHE_CAP` to 101 (or any value other than 100) and this check goes red.
      // A deliberate cap change therefore requires updating THIS assertion together with
      // `02-impl/impl-r1.md` and the slice definition; that coupling is the point.
      check(
        'T130 CACHE_CAP is pinned at 100 (a drifted cap would silently weaken the bound)',
        G4B.internals.CACHE_CAP === 100,
        'CACHE_CAP=' + G4B.internals.CACHE_CAP + ' expected=100'
      );
    } catch (e) {
      check(
        'T125-T129 G4b cache-bound harness ran to completion (a throw here would silently skip every face)',
        false,
        e && e.stack ? e.stack : String(e)
      );
    } finally {
      for (const d of dirs) dropDir(d);
    }
  }

  // ---- T133-T140: G6-4 `sixstage` transcript scope exemption (v1.76, P93).
  // The verbatim ⑤/⑥/⑦ transcript (§11.3) may carry count literals that the controller
  // must NOT rewrite, so G6-4 skips the body of a CLOSED `sixstage` fence in a G7 target
  // report. Every face below is falsifiable: dropping the info string, the closing fence,
  // the report path, or the filter itself must turn the matching probe red.
  {
    const OUT_REPORT = 'docs/validation/probe-g64.md';
    const OUT_SCOPE = 'docs/t027/probe-g64.md';
    const probeCtx = (text, opts) => {
      const o = opts || {};
      const p = o.path || OUT_REPORT;
      const lines = String(text).split('\n');
      const addedSet = new Set(lines.map((_, i) => i + 1));
      const rec = { path: p, status: 'A', untracked: true, deleted: false };
      return {
        kind: 'tree',
        scope: { kind: 'tree' },
        changed: [rec],
        changedPaths: [p],
        recordFor: () => rec,
        readLineArray: (q) => (q === p ? lines : null),
        addedLineNumbers: () => addedSet,
        changedMarkdown: () => [p],
      };
    };
    const probe = (text, opts, mod) => {
      const M = mod || G6;
      const sub = M.subchecks.find((s) => s.id === 'G6-4');
      const out = createReport();
      const res = sub.run(probeCtx(text, opts), out);
      const rec = out.records[0] || { verdict: 'ABSENT', detail: '' };
      return {
        verdict: verdictOf(out.records, 'G6-4'),
        findings: res.findings.length,
        why: res.findings.length ? res.findings[0].detail : '',
        detail: String(rec.detail),
      };
    };
    /** `# h` + open fence + body + close fence. `<TICK>` stands for a bare closing fence. */
    const doc = (fence, body) =>
      ['# probe report', '']
        .concat([fence])
        .concat(body.concat(['<TICK>', '']))
        .join('\n')
        .split('<TICK>')
        .join('```');
    const BODY = [
      '## Section A',
      'INDEPENDENT SCAN: PASS',
      '共 128 个文件',
      '## Section B',
      '-',
      '## Section C',
      '-',
      '## Section D',
      '-',
      '## Section E',
      '-',
      'INDEPENDENT SCAN: PASS',
    ];

    // T133 positive: a compliant fence body is exempt (PASS, zero findings) and the
    // exemption is VISIBLE in the detail - a silent skip would be unverifiable.
    const t133 = probe(doc('```sixstage', BODY));
    check(
      'T133 G6-4 scope: a count literal inside a CLOSED sixstage fence of a report is exempt (PASS + fence-exempt reported)',
      t133.verdict === 'PASS' && t133.findings === 0 && /fence-exempt 13/.test(t133.detail),
      'verdict=' + t133.verdict + ' findings=' + t133.findings + ' :: ' + t133.detail
    );

    // T134 negative + mutation: drop the info string and the SAME body is judged again;
    // disabling the filter must reproduce that red, so the filter is load-bearing.
    const t134 = probe(doc('```', BODY));
    check(
      'T134 G6-4 scope: the same body under a plain ``` fence is NOT exempt (FAIL, finding names the literal)',
      t134.verdict === 'FAIL' && t134.findings === 1 && /file count/.test(t134.why),
      'verdict=' + t134.verdict + ' findings=' + t134.findings + ' :: ' + t134.why
    );
    const m134 = loadMutatedModule(
      G6_SOURCE,
      '        if (exempt && exempt.has(n)) {',
      '        if (false) {',
      'g64-exempt'
    );
    const t134m = probe(doc('```sixstage', BODY), null, m134.exports);
    check(
      'T134 G6-4 scope mutation: disabling the fence filter turns the exempt body red (filter is load-bearing)',
      m134.applied === true && m134.identical === true && t134m.verdict === 'FAIL' && t134m.findings === 1,
      'applied=' + m134.applied + ' identical=' + m134.identical + ' verdict=' + t134m.verdict + ' findings=' + t134m.findings
    );

    // T135 fail-closed: an UNCLOSED fence exempts NOTHING (G7-f already fails that shape).
    const t135 = probe(['# probe report', '', '```sixstage'].concat(BODY).join('\n'));
    check(
      'T135 G6-4 scope: an UNCLOSED sixstage fence exempts nothing (literal still FAILs)',
      t135.verdict === 'FAIL' && t135.findings === 1 && /file count/.test(t135.why),
      'verdict=' + t135.verdict + ' findings=' + t135.findings + ' :: ' + t135.why
    );

    // T136 boundary: the exempt region is exactly [open, close) - neighbours still judged.
    const t136 = probe(
      ['# probe report', '共 128 个文件', '```sixstage']
        .concat(BODY, ['```', '共 128 个文件', ''])
        .join('\n')
    );
    check(
      'T136 G6-4 scope boundary: literals immediately BEFORE the opener and AFTER the closer are judged (exactly two findings)',
      t136.verdict === 'FAIL' && t136.findings === 2,
      'verdict=' + t136.verdict + ' findings=' + t136.findings + ' :: ' + t136.detail
    );

    // T137 early close: a bare ``` inside the body closes the block (same parser as G7-f),
    // so everything after it is judged again - no "swallow the rest of the file" hole.
    const t137 = probe(
      ['# probe report', '', '```sixstage', '## Section A', 'INDEPENDENT SCAN: PASS', '```', '共 128 个文件', ''].join('\n')
    );
    check(
      'T137 G6-4 scope: a bare ``` inside the body closes it early, so later literals are judged again (FAIL)',
      t137.verdict === 'FAIL' && t137.findings === 1,
      'verdict=' + t137.verdict + ' findings=' + t137.findings + ' :: ' + t137.detail
    );

    // T138 info-string boundary: trailing blanks are legal (G7 regex), a suffix is not an opener.
    const t138a = probe(doc('```sixstage  ', BODY));
    const t138b = probe(doc('```sixstage-extra', BODY));
    check(
      'T138 G6-4 scope: trailing blanks after the sixstage info string are legal (exempt), a -extra suffix is not (judged)',
      t138a.verdict === 'PASS' && t138a.findings === 0 && t138b.verdict === 'FAIL' && t138b.findings === 1,
      'trailing=' + t138a.verdict + '/' + t138a.findings + ' suffix=' + t138b.verdict + '/' + t138b.findings
    );

    // T139 scope limit: the same fence outside the G7 target set has no G7-f coverage,
    // so it must NOT be exempt.
    const t139 = probe(doc('```sixstage', BODY), { path: OUT_SCOPE });
    check(
      'T139 G6-4 scope limit: the same sixstage fence under docs/t027/ is NOT exempt (FAIL)',
      t139.verdict === 'FAIL' && t139.findings === 1,
      'verdict=' + t139.verdict + ' findings=' + t139.findings + ' :: ' + t139.why
    );

    // T141/T142 (⑥ r1 Medium): a CLOSED fence alone is not enough - the body must carry
    // the five `Section A`-`Section E` headings IN ORDER (G7-f's structural face). Without
    // this, a decorative fence would be a trivial escape hatch for count literals.
    const t141 = probe(doc('```sixstage', ['## Section A', '共 128 个文件', '## Section B', '-']));
    check(
      'T141 G6-4 scope: a CLOSED fence WITHOUT the five ordered sections is not exempt (FAIL)',
      t141.verdict === 'FAIL' && t141.findings === 1,
      'verdict=' + t141.verdict + ' findings=' + t141.findings + ' :: ' + t141.why
    );
    const t142 = probe(
      doc('```sixstage', ['## Section B', '-', '## Section A', '共 128 个文件', '## Section C', '-', '## Section D', '-', '## Section E', '-'])
    );
    check(
      'T142 G6-4 scope: a CLOSED fence with OUT-OF-ORDER sections is not exempt (FAIL)',
      t142.verdict === 'FAIL' && t142.findings === 1,
      'verdict=' + t142.verdict + ' findings=' + t142.findings + ' :: ' + t142.why
    );

    // T143 (⑥ r2 Medium): G7-f matches headings AFTER `.trim()`, so G6-4 must do the same.
    // An indented `## Section A` would otherwise be green for G7-f and red for G6-4.
    const t143 = probe(
      doc('```sixstage', ['  ## Section A', '共 128 个文件', '  ## Section B', '-', '  ## Section C', '-', '  ## Section D', '-', '  ## Section E', '-'])
    );
    check(
      'T143 G6-4 scope: INDENTED section headings are matched like G7-f does (exempt, no false red)',
      t143.verdict === 'PASS' && t143.findings === 0,
      'verdict=' + t143.verdict + ' findings=' + t143.findings + ' :: ' + t143.detail
    );

    // T140 single source + policy: g6.js must not carry its own fence pattern (drift
    // guard), and the whitelist header must state that transcripts are not a whitelist duty.
    const g6Src = decodeBuffer(fs.readFileSync(G6_SOURCE));
    const wlLines = decodeBuffer(fs.readFileSync(path.join(__dirname, 'g6-whitelist.txt'))).split('\n');
    const wlEntries = wlLines.filter((l) => l.trim() && l.trim()[0] !== '#');
    check(
      'T140 G6-4 scope single-source: g6.js reuses G7.internals.sixstageBlocks (no local fence pattern)',
      g6Src.indexOf('G7.internals.sixstageBlocks') >= 0 && g6Src.indexOf('```sixstage') < 0,
      'g7ref=' + (g6Src.indexOf('G7.internals.sixstageBlocks') >= 0) + ' localPattern=' + (g6Src.indexOf('```sixstage') >= 0)
    );
    check(
      'T140 whitelist policy: the header names the transcript exemption as NOT a whitelist duty, and the file stays empty',
      wlLines.some((l) => l.indexOf('NOT whitelist duties') >= 0) && wlEntries.length === 0,
      'entries=' + JSON.stringify(wlEntries)
    );
  }

  // ---- T144-T156: the same `sixstage` scope exemption extended to G2 and G4b (v1.77, P94).
  // P93 exempted the verbatim transcript from G6-4 only; section 11.3 forbids the
  // controller from rewriting the fence body, so a placeholder string or an off-corpus
  // character quoted inside it cannot be judged either. Every face below is falsifiable:
  // dropping the info string, the closing fence, the report path, the section order, or
  // the filter itself must turn the matching probe red.
  {
    const G2_SOURCE = path.join(__dirname, 'lib', 'criteria', 'g2.js');
    const P94_REPORT = 'docs/validation/probe-p94.md';
    const P94_FOREIGN = 'docs/t027/probe-p94.md';
    const FENCE = '`'.repeat(3);
    /** One compliant body: five ordered sections plus both probe payloads (a G2
     *  placeholder string, a G4b off-corpus character, a G6-4 count literal). */
    const P94_BODY = [
      '## Section A',
      '尚未提交',
      '共 128 个文件',
      '乙',
      '## Section B',
      '-',
      '## Section C',
      '-',
      '## Section D',
      '-',
      '## Section E',
      '-',
    ];
    /** `# h` + blank + before + open fence + body + close fence + after. */
    const p94Doc = (o) => {
      const text = ['# probe report', ''].concat(o.before || [], [FENCE + (o.info === undefined ? 'sixstage' : o.info)]).concat(o.body);
      if (o.closed !== false) text.push(FENCE);
      return text.concat(o.after || []).join('\n');
    };
    /** Synthetic tree context: every line of the probe file is an ADDED line. */
    const p94Ctx = (text, p) => {
      const lines = String(text).split('\n');
      const nums = new Set(lines.map((_, i) => i + 1));
      const rec = { path: p, status: 'A', untracked: true, deleted: false };
      return {
        repoRoot: selftestRepoRoot(),
        kind: 'tree',
        scope: { kind: 'tree' },
        baseRef: null,
        changed: [rec],
        changedPaths: [p],
        recordFor: () => rec,
        changedMarkdown: () => [p],
        readLineArray: (q) => (q === p ? lines : null),
        addedLineNumbers: () => nums,
        addedLines: () => lines,
        // The base corpus holds exactly 甲 and 丙, so 乙 is the off-corpus probe char.
        listAllMarkdown: () => ['docs/t027/p94-corpus.md'],
        showAt: () => '甲丙',
        loadWhitelist: () => ({ entries: [], error: null, source: 'probe' }),
        git: () => ({ ok: false, code: 127, out: '', err: '', spawnError: null }),
      };
    };
    /** G2's detail is `<JSON hits>|none` + optional INFO + optional fence-exempt suffix. */
    const p94Hits = (detail) => {
      const head = String(detail).split('  [INFO')[0].split('  fence-exempt')[0].trim();
      if (head === 'none' || head === '') return [];
      try {
        const v = JSON.parse(head);
        return Array.isArray(v) ? v : [];
      } catch (e) {
        return [];
      }
    };
    const p94Record = (out, id) => out.records.find((r) => r.id === id) || { verdict: 'ABSENT', detail: '' };
    const p94G2 = (text, p, mod) => {
      const out = createReport();
      (mod || G2).run(p94Ctx(text, p || P94_REPORT), out);
      const rec = p94Record(out, 'G2');
      return { verdict: rec.verdict, detail: String(rec.detail), hits: p94Hits(rec.detail) };
    };
    const p94G4b = (text, p, mod) => {
      const out = createReport();
      (mod || G4B).run(p94Ctx(text, p || P94_REPORT), out);
      const rec = p94Record(out, 'G4b');
      return { verdict: rec.verdict, detail: String(rec.detail) };
    };
    const p94G64 = (text, p, mod) => {
      const sub = (mod || G6).subchecks.find((s) => s.id === 'G6-4');
      const out = createReport();
      const res = sub.run(p94Ctx(text, p || P94_REPORT), out);
      const rec = p94Record(out, 'G6-4');
      return { verdict: rec.verdict, findings: res && res.findings ? res.findings.length : 0, detail: String(rec.detail) };
    };
    const OK_DOC = p94Doc({ body: P94_BODY });
    const OPEN_DOC = p94Doc({ body: P94_BODY, closed: false });

    // T144 positive: a compliant fence body is exempt from G2 (PASS) and the exemption is
    // VISIBLE in the detail - a silent skip would be unverifiable.
    const t144 = p94G2(OK_DOC);
    check(
      'T144 G2 scope: a placeholder string inside a CLOSED sixstage fence of a report is exempt (PASS + fence-exempt reported)',
      t144.verdict === 'PASS' && t144.hits.length === 0 && /fence-exempt 13/.test(t144.detail),
      'verdict=' + t144.verdict + ' hits=' + JSON.stringify(t144.hits) + ' :: ' + t144.detail
    );

    // T145 negative: drop the info string and the SAME body is judged again.
    const t145 = p94G2(p94Doc({ info: '', body: P94_BODY }));
    check(
      'T145 G2 scope: the same body under a plain ``` fence is NOT exempt (FAIL, the hit names the placeholder line)',
      t145.verdict === 'FAIL' && t145.hits.length === 1 && /probe-p94\.md:5$/.test(t145.hits[0]),
      'verdict=' + t145.verdict + ' hits=' + JSON.stringify(t145.hits)
    );

    // T146 boundary: the exempt region is exactly [open, close) - neighbours still judged.
    const t146 = p94G2(p94Doc({ before: ['尚未提交'], body: P94_BODY, after: ['尚未提交'] }));
    check(
      'T146 G2 scope boundary: placeholders immediately BEFORE the opener and AFTER the closer are judged (exactly two hits)',
      t146.verdict === 'FAIL' && t146.hits.length === 2,
      'verdict=' + t146.verdict + ' hits=' + JSON.stringify(t146.hits)
    );

    // T147 scope limit: the same fence outside the G7 target set has no G7-f coverage.
    const t147 = p94G2(OK_DOC, P94_FOREIGN);
    check(
      'T147 G2 scope limit: the same sixstage fence under docs/t027/ is NOT exempt (FAIL)',
      t147.verdict === 'FAIL' && t147.hits.length === 1,
      'verdict=' + t147.verdict + ' hits=' + JSON.stringify(t147.hits)
    );

    // T148 fail-closed: closed is not enough - the five sections must be present IN ORDER.
    const t148 = p94G2(
      p94Doc({
        body: ['## Section B', '-', '## Section A', '尚未提交', '## Section C', '-', '## Section D', '-', '## Section E', '-'],
      })
    );
    check(
      'T148 G2 scope: a CLOSED fence with OUT-OF-ORDER / missing sections is not exempt (FAIL)',
      t148.verdict === 'FAIL' && t148.hits.length === 1,
      'verdict=' + t148.verdict + ' hits=' + JSON.stringify(t148.hits)
    );

    // T149 positive for G4b: the off-corpus character 乙 sits inside the exempt body.
    const t149 = p94G4b(OK_DOC);
    check(
      'T149 G4b scope: an off-corpus character inside a CLOSED sixstage fence of a report is exempt (PASS + fence-exempt reported)',
      t149.verdict === 'PASS' && /unknown=\[\]/.test(t149.detail) && /fence-exempt 13$/.test(t149.detail),
      'verdict=' + t149.verdict + ' :: ' + t149.detail
    );

    // T150 fail-closed: an UNCLOSED fence exempts nothing.
    const t150 = p94G4b(OPEN_DOC);
    check(
      'T150 G4b scope: an UNCLOSED sixstage fence exempts nothing (the off-corpus character still FAILs)',
      t150.verdict === 'FAIL' && /乙/.test(t150.detail),
      'verdict=' + t150.verdict + ' :: ' + t150.detail
    );

    // T151 scope limit for G4b.
    const t151 = p94G4b(OK_DOC, P94_FOREIGN);
    check(
      'T151 G4b scope limit: the same sixstage fence under docs/t027/ is NOT exempt (FAIL)',
      t151.verdict === 'FAIL' && /乙/.test(t151.detail),
      'verdict=' + t151.verdict + ' :: ' + t151.detail
    );

    // T152 character granularity: the filter is PER LINE - the same character appearing
    // outside the fence is still judged, so this is not a whole-file pass-through.
    const t152 = p94G4b(p94Doc({ body: P94_BODY, after: ['乙'] }));
    check(
      'T152 G4b scope granularity: the SAME character on another added line outside the fence still FAILs (per-line removal)',
      t152.verdict === 'FAIL' && /unknown=\["乙"\]/.test(t152.detail),
      'verdict=' + t152.verdict + ' :: ' + t152.detail
    );

    // T153 cross-consistency: G2 / G4b / G6-4 must agree on the same fixture - the three
    // isomorphic predicates share one source (G7.internals), so a drift would show here.
    const t153ok = [p94G2(OK_DOC).verdict, p94G4b(OK_DOC).verdict, p94G64(OK_DOC).verdict];
    const t153bad = [p94G2(OPEN_DOC).verdict, p94G4b(OPEN_DOC).verdict, p94G64(OPEN_DOC).verdict];
    check(
      'T153 scope cross-consistency: on one fixture G2 / G4b / G6-4 exempt and reject together (all PASS, then all FAIL)',
      t153ok.join(',') === 'PASS,PASS,PASS' && t153bad.join(',') === 'FAIL,FAIL,FAIL',
      'exempt=' + t153ok.join(',') + ' unclosed=' + t153bad.join(',')
    );

    // T154 load-bearing mutation: disabling the exempt filter in EACH module must turn
    // its own positive probe red (a filter that cannot be switched off is untested).
    const m154a = loadMutatedModule(G2_SOURCE, '        if (exempt && exempt.has(i + 1)) {', '        if (false) {', 'p94-g2-exempt');
    const t154a = p94G2(OK_DOC, null, m154a.exports);
    const m154b = loadMutatedModule(G4B_SOURCE, '        if (exempt && exempt.has(n)) {', '        if (false) {', 'p94-g4b-exempt');
    const t154b = p94G4b(OK_DOC, null, m154b.exports);
    check(
      'T154 scope mutation: disabling the exempt filter in g2.js / g4b.js turns T144 / T149 red (filter is load-bearing)',
      m154a.applied === true && m154a.identical === true && t154a.verdict === 'FAIL' && !/fence-exempt/.test(t154a.detail) &&
        m154b.applied === true && m154b.identical === true && t154b.verdict === 'FAIL' && !/fence-exempt/.test(t154b.detail),
      'g2=' + t154a.verdict + '/' + m154a.applied + '/' + m154a.identical + ' g4b=' + t154b.verdict + '/' + m154b.applied + '/' + m154b.identical
    );

    // T155 whitelist header: the registration threshold is documented WITH its five
    // clauses (a)-(e) - a bare heading would be a formal assertion only (P94 (7) Low).
    const p94WlText = decodeBuffer(fs.readFileSync(path.join(__dirname, 'g6-whitelist.txt')));
    const p94WlLines = p94WlText.split('\n');
    const p94WlEntries = p94WlLines.filter((l) => l.trim() && l.trim()[0] !== '#');
    const p94WlClauses = [
      /same-turn user ruling/i,
      /final-review endorsement/i,
      /three fields/i,
      /same commit/i,
      /section 1/i,
    ];
    const p94WlMissing = p94WlClauses.filter((p) => !p.test(p94WlText)).map(String);
    check(
      'T155 whitelist policy: the header names the registration threshold, carries all five clauses (a)-(e), and the file still holds zero entries',
      /registration threshold/i.test(p94WlText) && p94WlMissing.length === 0 && p94WlEntries.length === 0,
      'threshold=' + /registration threshold/i.test(p94WlText) + ' missing=' + JSON.stringify(p94WlMissing) + ' entries=' + JSON.stringify(p94WlEntries)
    );

    // T156 counting caliber: `fence-exempt N` counts exempt ADDED lines only, so a
    // pre-existing compliant fence plus one added line outside it (text identical to a
    // fence line) must report the hit and NO exempt count (P94 (7) Low, text-vs-number).
    const t156Text = p94Doc({ body: P94_BODY, after: ['尚未提交'] });
    const t156Lines = t156Text.split('\n');
    const t156Added = [t156Lines.length];
    const t156Ctx = p94Ctx(t156Text, P94_REPORT);
    t156Ctx.addedLineNumbers = () => new Set(t156Added);
    t156Ctx.addedLines = () => t156Added.map((n) => t156Lines[n - 1]);
    const t156Out = createReport();
    G2.run(t156Ctx, t156Out);
    const t156Rec = p94Record(t156Out, 'G2');
    check(
      'T156 counting caliber: a pre-existing exempt fence does not inflate fence-exempt N (the added line outside still hits)',
      t156Rec.verdict === 'FAIL' && p94Hits(t156Rec.detail).length === 1 && !/fence-exempt/.test(String(t156Rec.detail)),
      'verdict=' + t156Rec.verdict + ' hits=' + JSON.stringify(p94Hits(t156Rec.detail)) + ' detail=' + String(t156Rec.detail)
    );
  }

  // ---- T157-T164: the cross-scope base conclusion cache (v1.78, slice P96
  // GATES-BASE-CACHE). The cache stores ONLY the four section 6.1 conclusions, never a
  // G1-G9 verdict; it is key-driven (any key segment change invalidates), PASS-only, and
  // fail-open on every face. `computeKey` takes fully injected `git` / `execGo` / `fsImpl`
  // so each key segment can be mutated without spawning a toolchain, and the store is
  // plain `{get, put}` over a Map so read / write failures can be simulated exactly.
  {
    const RECORDS = [
      { id: 'base', verdict: 'PASS', label: 'go build ./...', detail: 'exit 0' },
      { id: 'base', verdict: 'PASS', label: 'go vet ./...', detail: 'exit 0' },
      { id: 'base', verdict: 'PASS', label: 'go test ./...', detail: 'ok=12 FAIL=0' },
    ];
    const quad = (rs) => JSON.stringify((rs || []).map((r) => [r.id, r.verdict, r.label, r.detail]));
    const DEFAULT_GO_ENV = 'GOROOT=C:\\go\nGOOS=windows\nGOARCH=amd64\nCGO_ENABLED=0\nGOFLAGS=\nGOWORK=\n';
    const BASE_ROOT = 'D:/probe-base-cache';
    /** Injectable deps: every input of `computeKey` is a field here. */
    const baseDeps = (o) => {
      o = o || {};
      const root = o.repoRoot === undefined ? BASE_ROOT : o.repoRoot;
      const files = Object.assign({ 'probe-new.go': 'package probe\n', 'probe-mod.go': 'package probe\n' }, o.files || {});
      const porcelain = o.porcelain === undefined ? '?? probe-new.go\0 M probe-mod.go\0' : o.porcelain;
      const absOf = (rel) => path.join(root, String(rel).split('/').join(path.sep));
      return {
        repoRoot: root,
        git: (args) => {
          const k = args.join(' ');
          if (o.gitOk === false) return { ok: false, out: '' };
          if (k === 'rev-parse HEAD') return { ok: true, out: (o.head === undefined ? 'head1' : o.head) + '\n' };
          if (k === 'status --porcelain=v1 -uall -z') return { ok: true, out: porcelain };
          if (k === 'ls-files --others --ignored --exclude-standard -z -- *.go') {
            return { ok: true, out: o.ignoredGo === undefined ? '' : o.ignoredGo };
          }
          return { ok: false, out: '' };
        },
        execGo: (args) => {
          const k = args.join(' ');
          if (o.goOk === false) return { ok: false, out: '' };
          if (k === 'version') return { ok: true, out: o.goVersion || 'go version go1.22.1 windows/amd64\n' };
          if (k === 'env') {
            return { ok: true, out: o.goEnv || DEFAULT_GO_ENV };
          }
          return { ok: false, out: '' };
        },
        fsImpl: {
          readFileSync: (abs) => {
            if (/[\\/]gofmt(\.exe)?$/i.test(abs)) return Buffer.from(o.gofmtBytes || 'gofmt-binary', 'utf8');
            if (typeof o.readFile === 'function') return o.readFile(abs);
            for (const rel of Object.keys(files)) {
              if (absOf(rel) === abs) return Buffer.from(String(files[rel]), 'utf8');
            }
            throw new Error('ENOENT: ' + abs);
          },
        },
      };
    };
    const memStore = () => {
      const m = new Map();
      return {
        get: (k) => (m.has(k) ? m.get(k) : null),
        put: (k, v) => {
          m.set(k, v);
        },
        size: () => m.size,
        keys: () => [...m.keys()],
      };
    };

    // ---- T157: the key component matrix. Four invalidating categories (HEAD, porcelain,
    // untracked content, toolchain identity) plus the tracked-modified content, which the
    // directive's counterexample ① also requires.
    const kBase = BASE_CACHE.computeKey(baseDeps({}));
    check(
      'T157 base cache key: the default probe inputs yield a 64-hex key, a matching 12-hex prefix and the format version base-v2',
      !!kBase && /^[0-9a-f]{64}$/.test(kBase.key) && kBase.key12 === kBase.key.slice(0, 12) &&
        BASE_CACHE.CACHE_VERSION === 'base-v2',
      'key=' + (kBase && kBase.key12) + ' version=' + BASE_CACHE.CACHE_VERSION
    );
    const kHead = BASE_CACHE.computeKey(baseDeps({ head: 'head2' }));
    check(
      'T157 key matrix: a new HEAD invalidates the key (a commit always forces a real run)',
      !!kHead && !!kBase && kHead.key !== kBase.key,
      'head1=' + (kBase && kBase.key12) + ' head2=' + (kHead && kHead.key12)
    );
    const kPorcelain = BASE_CACHE.computeKey(baseDeps({ porcelain: '?? probe-new.go\0 M probe-mod.go\0?? probe-extra.go\0' }));
    check(
      'T157 key matrix: a changed porcelain output invalidates the key',
      !!kPorcelain && !!kBase && kPorcelain.key !== kBase.key,
      'base=' + (kBase && kBase.key12) + ' changed=' + (kPorcelain && kPorcelain.key12)
    );
    const kUntracked = BASE_CACHE.computeKey(baseDeps({ files: { 'probe-new.go': 'package probe // edited\n' } }));
    check(
      'T157 key matrix: changed UNTRACKED file CONTENT invalidates the key (same path, new bytes)',
      !!kUntracked && !!kBase && kUntracked.key !== kBase.key,
      'base=' + (kBase && kBase.key12) + ' changed=' + (kUntracked && kUntracked.key12)
    );
    const kTracked = BASE_CACHE.computeKey(baseDeps({ files: { 'probe-mod.go': 'package probe // edited\n' } }));
    check(
      'T157 key matrix: changed TRACKED-modified file content invalidates the key',
      !!kTracked && !!kBase && kTracked.key !== kBase.key,
      'base=' + (kBase && kBase.key12) + ' changed=' + (kTracked && kTracked.key12)
    );
    const kGoVersion = BASE_CACHE.computeKey(baseDeps({ goVersion: 'go version go1.23.0 windows/amd64\n' }));
    const kGoEnv = BASE_CACHE.computeKey(baseDeps({ goEnv: DEFAULT_GO_ENV.replace('GOFLAGS=', 'GOFLAGS=-mod=mod') }));
    check(
      'T157 key matrix: the toolchain identity invalidates the key (`go version` and each `go env` variable)',
      !!kGoVersion && !!kBase && kGoVersion.key !== kBase.key &&
        !!kGoEnv && kGoEnv.key !== kBase.key,
      'base=' + (kBase && kBase.key12) + ' goversion=' + (kGoVersion && kGoVersion.key12) +
        ' goenv=' + (kGoEnv && kGoEnv.key12)
    );
    check(
      'T157 the toolchain identity is the WHOLE `go env` digest (the per-variable allow-list is retired in v1.81)',
      BASE_CACHE.internals.GO_ENV_VARS === undefined,
      'vars=' + JSON.stringify(BASE_CACHE.internals.GO_ENV_VARS)
    );
    const kUnreadable = BASE_CACHE.computeKey(
      baseDeps({
        porcelain: '?? probe-new.go\0',
        readFile: () => {
          throw new Error('EACCES: simulated');
        },
      })
    );
    const kReadable = BASE_CACHE.computeKey(baseDeps({ porcelain: '?? probe-new.go\0' }));
    check(
      'T157 key matrix: an UNREADABLE untracked file still yields a key (recorded as unreadable, never thrown) and differs from the readable one',
      !!kUnreadable && !!kReadable && kUnreadable.key !== kReadable.key,
      'unreadable=' + (kUnreadable && kUnreadable.key12) + ' readable=' + (kReadable && kReadable.key12)
    );
    const kStable = BASE_CACHE.computeKey(baseDeps({}));
    check(
      'T157 key determinism: the same inputs always yield the same key',
      !!kBase && !!kStable && kBase.key === kStable.key,
      'first=' + (kBase && kBase.key12) + ' second=' + (kStable && kStable.key12)
    );

    // ---- T158: fail-open, five faces. None of them may throw or produce a verdict.
    const kGitFail = BASE_CACHE.computeKey(baseDeps({ gitOk: false }));
    const kGoFail = BASE_CACHE.computeKey(baseDeps({ goOk: false }));
    check(
      'T158 fail-open 1/2: an uncomputable key (git failure / go failure) is null, never a throw',
      kGitFail === null && kGoFail === null,
      'git=' + JSON.stringify(kGitFail) + ' go=' + JSON.stringify(kGoFail)
    );
    check(
      'T158 fail-open 3: a missing entry reads as null',
      BASE_CACHE.read(memStore(), 'no-such-key') === null,
      'n/a'
    );
    check(
      'T158 fail-open 3b: a malformed entry (invalid JSON) reads as null',
      BASE_CACHE.read({ get: () => '{not json', put: () => {} }, 'k') === null &&
        BASE_CACHE.read({ get: () => JSON.stringify({ v: 1, records: RECORDS.slice(0, 3) }), put: () => {} }, 'k') === null &&
        BASE_CACHE.read({ get: () => JSON.stringify({ v: 2, records: RECORDS }), put: () => {} }, 'k') === null,
      'n/a'
    );
    let readThrew = null;
    let readValue = 'NOT-CALLED';
    try {
      readValue = BASE_CACHE.read(
        {
          get: () => {
            throw new Error('store unavailable');
          },
          put: () => {},
        },
        'k'
      );
    } catch (e) {
      readThrew = e;
    }
    check(
      'T158 fail-open 4: a store whose get() throws neither escapes nor returns records',
      readThrew === null && readValue === null,
      'threw=' + (readThrew === null ? 'no' : String(readThrew)) + ' value=' + JSON.stringify(readValue)
    );
    let writeThrew = null;
    try {
      BASE_CACHE.write(
        {
          get: () => null,
          put: () => {
            throw new Error('disk full');
          },
        },
        'k',
        RECORDS
      );
    } catch (e) {
      writeThrew = e;
    }
    check(
      'T158 fail-open 5: a store whose put() throws is silently swallowed',
      writeThrew === null,
      'threw=' + (writeThrew === null ? 'no' : String(writeThrew))
    );

    // ---- T159: only PASS conclusions are stored.
    const failRecords = RECORDS.slice();
    failRecords[2] = Object.assign({}, failRecords[2], { verdict: 'FAIL', detail: 'ok=1 FAIL=1 exit=1' });
    const failStore = memStore();
    BASE_CACHE.write(failStore, 'keyFail', failRecords);
    check(
      'T159 PASS-only: one FAIL among the four records means nothing is written',
      failStore.size() === 0,
      'entries=' + failStore.size()
    );
    check(
      'T159 validRecords rejects a FAIL payload outright (a frozen FAIL can never be read back)',
      BASE_CACHE.validRecords({ v: 1, key: 'kFail', records: failRecords }) === false &&
        BASE_CACHE.validRecords({ v: 1, key: 'kPass', records: RECORDS }) === true,
      'rejectsFail=' + (BASE_CACHE.validRecords({ v: 1, key: 'kFail', records: failRecords }) === false)
    );
    const passStore = memStore();
    BASE_CACHE.write(passStore, 'keyPass', RECORDS);
    check(
      'T159 the same four records all PASS: exactly one entry is written',
      passStore.size() === 1 && passStore.keys()[0] === 'keyPass',
      'entries=' + passStore.size() + ' keys=' + JSON.stringify(passStore.keys())
    );

    // ---- T160: cold and warm paths produce the SAME quadruples, and the stored value
    // carries nothing but `{v, records}`.
    const roundStore = memStore();
    const coldRead = BASE_CACHE.read(roundStore, 'keyPass');
    BASE_CACHE.write(roundStore, 'keyPass', RECORDS);
    const warmRead = BASE_CACHE.read(roundStore, 'keyPass');
    const storedText = roundStore.get('keyPass');
    const storedKeys = storedText === null ? [] : Object.keys(JSON.parse(storedText));
    check(
      'T160 cold/warm equivalence: the miss produced the fresh records and the hit reproduces the identical (id, verdict, label, detail) quadruples',
      coldRead === null && !!warmRead && quad(warmRead) === quad(RECORDS),
      'cold=' + JSON.stringify(coldRead) + ' warm=' + quad(warmRead)
    );
    check(
      'T160 the stored value carries exactly {v, key, records} - the key binds the entry, no scope, no verdict container',
      JSON.stringify(storedKeys) === JSON.stringify(['v', 'key', 'records']) &&
        JSON.parse(storedText).v === 1 &&
        JSON.parse(storedText).key === 'keyPass' &&
        JSON.parse(storedText).records.length === 3,
      'keys=' + JSON.stringify(storedKeys)
    );

    // ---- T161: the key carries NO scope segment, so three scopes share one entry.
    const scopeA = baseDeps({});
    scopeA.scope = { kind: 'tree' };
    scopeA.kind = 'tree';
    scopeA.baseRef = null;
    const scopeB = baseDeps({});
    scopeB.scope = { kind: 'range', base: 'A', head: 'B' };
    scopeB.kind = 'range';
    scopeB.baseRef = 'A';
    const scopeC = baseDeps({});
    scopeC.scope = { kind: 'index' };
    scopeC.kind = 'index';
    const kScopeA = BASE_CACHE.computeKey(scopeA);
    const kScopeB = BASE_CACHE.computeKey(scopeB);
    const kScopeC = BASE_CACHE.computeKey(scopeC);
    check(
      'T161 key has no scope segment: tree / range / index deps yield the SAME key (three scopes share one entry)',
      !!kScopeA && !!kScopeB && !!kScopeC && kScopeA.key === kBase.key &&
        kScopeB.key === kBase.key && kScopeC.key === kBase.key,
      JSON.stringify([kScopeA && kScopeA.key12, kScopeB && kScopeB.key12, kScopeC && kScopeC.key12])
    );

    // ---- T162: the abandon thresholds (fail-open back to the full run).
    const manyPaths = [];
    for (let i = 0; i < 201; i += 1) manyPaths.push('?? probe-untracked-' + i + '.go\0');
    const kTooMany = BASE_CACHE.computeKey(
      baseDeps({ porcelain: manyPaths.join(''), readFile: () => Buffer.from('x', 'utf8') })
    );
    const kAtLimit = BASE_CACHE.computeKey(
      baseDeps({ porcelain: manyPaths.slice(0, 200).join(''), readFile: () => Buffer.from('x', 'utf8') })
    );
    check(
      'T162 untracked bound: 201 untracked paths abandon the cache, exactly 200 still compute a key',
      kTooMany === null && !!kAtLimit &&
        BASE_CACHE.MAX_UNTRACKED_PATHS === 200,
      'over=' + JSON.stringify(kTooMany) + ' at=' + (kAtLimit && kAtLimit.key12) +
        ' cap=' + BASE_CACHE.MAX_UNTRACKED_PATHS
    );
    const kTooBig = BASE_CACHE.computeKey(
      baseDeps({
        porcelain: '?? probe-new.go\0',
        readFile: () => ({ length: BASE_CACHE.MAX_UNTRACKED_BYTES + 1 }),
      })
    );
    check(
      'T162 byte bound: untracked content above 64 MiB abandons the cache (checked BEFORE hashing)',
      kTooBig === null && BASE_CACHE.MAX_UNTRACKED_BYTES === 64 * 1024 * 1024,
      'result=' + JSON.stringify(kTooBig) + ' cap=' + BASE_CACHE.MAX_UNTRACKED_BYTES
    );

    // ---- T163: the disk store - atomic entry names, round trip and the LRU bound.
    const osTmp = require('os');
    const lruDir = fs.mkdtempSync(path.join(osTmp.tmpdir(), 'prfrail-basecache-'));
    const rtDir = fs.mkdtempSync(path.join(osTmp.tmpdir(), 'prfrail-basecache-rt-'));
    const dropDir = (dir) => {
      let names = [];
      try {
        names = fs.readdirSync(dir);
      } catch (e) {
        return;
      }
      for (const n of names) {
        try {
          fs.unlinkSync(path.join(dir, n));
        } catch (e) {
          /* best effort */
        }
      }
      try {
        fs.rmdirSync(dir);
      } catch (e) {
        /* best effort */
      }
    };
    try {
      const lruStore = BASE_CACHE.diskStore(BASE_ROOT, { dir: lruDir });
      for (let i = 0; i < BASE_CACHE.LRU_CAP + 1; i += 1) {
        lruStore.put('lru-key-' + i, JSON.stringify({ v: 1, records: RECORDS }));
      }
      const entryNames = fs.readdirSync(lruDir).filter((n) => BASE_CACHE.internals.ENTRY_RE.test(n));
      const tempLeft = fs.readdirSync(lruDir).filter((n) => /\.tmp$/.test(n));
      check(
        'T163 LRU bound: after LRU_CAP + 1 writes the directory holds exactly LRU_CAP entries, all named sha256(key).json, with no atomic temp file left behind',
        BASE_CACHE.LRU_CAP === 50 && entryNames.length === 50 && tempLeft.length === 0,
        'entries=' + entryNames.length + ' temp=' + tempLeft.length + ' cap=' + BASE_CACHE.LRU_CAP
      );

      const rtStore = BASE_CACHE.diskStore(BASE_ROOT, { dir: rtDir });
      BASE_CACHE.write(rtStore, 'round-trip-key', RECORDS);
      const rtBack = BASE_CACHE.read(rtStore, 'round-trip-key');
      const rtFiles = fs.readdirSync(rtDir);
      check(
        'T163 disk store round trip: write() -> read() reproduces the same quadruples through the real file store',
        !!rtBack && quad(rtBack) === quad(RECORDS) && rtFiles.length === 1 &&
          BASE_CACHE.internals.ENTRY_RE.test(rtFiles[0]) &&
          rtFiles[0] === BASE_CACHE.internals.entryName('round-trip-key'),
        'files=' + JSON.stringify(rtFiles) + ' back=' + quad(rtBack)
      );

      let evictThrew = null;
      let evictValue = 'NOT-CALLED';
      try {
        evictValue = BASE_CACHE.internals.evictToCap(path.join(rtDir, 'no-such-dir'), 0);
      } catch (e) {
        evictThrew = e;
      }
      check(
        'T163 eviction is fail-open: a missing directory answers 0 instead of throwing',
        evictThrew === null && evictValue === 0,
        'threw=' + (evictThrew === null ? 'no' : String(evictThrew)) + ' value=' + JSON.stringify(evictValue)
      );
    } finally {
      dropDir(lruDir);
      dropDir(rtDir);
    }

    // ---- T164: gate.js wiring. The runner must compute -> read -> return on a hit and
    // write only after the four records were really produced; no hit/miss marker may exist.
    const gateSrc = decodeBuffer(fs.readFileSync(path.join(__dirname, 'gate.js')));
    const readAt = gateSrc.indexOf('baseCache.read(store, cacheKey)');
    const writeAt = gateSrc.indexOf('baseCache.write(store, cacheKey, records)');
    check(
      'T164 gate.js wiring: computeKey BEFORE read, read -> verbatim replay -> return, write only after the four records exist',
      gateSrc.indexOf("require('./lib/baseCache')") >= 0 &&
        gateSrc.indexOf('baseCache.computeKey') >= 0 &&
        readAt >= 0 &&
        writeAt > readAt &&
        /for \(const r of hit\) out\.rec\(r\.id, r\.verdict, r\.label, r\.detail\);/.test(gateSrc),
      'readAt=' + readAt + ' writeAt=' + writeAt
    );
    const computeAt = gateSrc.indexOf('baseCache.computeKey');
    check(
      'T164 gate.js recomputes the key BEFORE reading the cache (a read-first order would let a stale key serve)',
      computeAt >= 0 && readAt >= 0 && computeAt < readAt,
      'computeAt=' + computeAt + ' readAt=' + readAt
    );
    const baseSrc = decodeBuffer(fs.readFileSync(path.join(__dirname, 'lib', 'baseCache.js')));
    const markerFree = (src) =>
      src.indexOf("'hit'") < 0 && src.indexOf('"hit"') < 0 &&
      src.indexOf("'miss'") < 0 && src.indexOf('"miss"') < 0 &&
      src.indexOf('cache-hit') < 0 && src.indexOf('cache-miss') < 0;
    check(
      'T164 no cache marker: no `hit` / `miss` string literal in gate.js or lib/baseCache.js',
      markerFree(gateSrc) && markerFree(baseSrc),
      'gate=' + markerFree(gateSrc) + ' base=' + markerFree(baseSrc)
    );
    check(
      'T164 the environment kill switch GATES_BASE_CACHE=off is honoured (comparison evidence path)',
      gateSrc.indexOf('GATES_BASE_CACHE') >= 0 && gateSrc.indexOf("!== 'off'") >= 0,
      'switch=' + (gateSrc.indexOf('GATES_BASE_CACHE') >= 0)
    );

    // ---- T165: the four key-completeness faces found by independent scanning: ignored
    // `.go` files (invisible to git status but walked by gofmt), the gofmt binary itself,
    // the tracked-path budget, and forged detail strings.
    const kIgnored = BASE_CACHE.computeKey(baseDeps({ ignoredGo: '.vscode/probe.go\n' }));
    check(
      'T165 an IGNORED `.go` file (invisible to git status) still invalidates the key',
      !!kIgnored && !!kBase && kIgnored.key !== kBase.key,
      'base=' + (kBase && kBase.key12) + ' ignored=' + (kIgnored && kIgnored.key12)
    );
    const kGofmt = BASE_CACHE.computeKey(baseDeps({ gofmtBytes: 'gofmt-binary-v2' }));
    check(
      'T165 the gofmt binary is NOT part of the key (gofmt always runs for real, v1.80)',
      !!kGofmt && !!kBase && kGofmt.key === kBase.key,
      'base=' + (kBase && kBase.key12) + ' gofmt=' + (kGofmt && kGofmt.key12)
    );
    const bigTracked = Array.from({ length: 201 }, (_, i) => ' M m' + i + '.go').join('\0') + '\0';
    check(
      'T165 the tracked-path budget abandons the cache (201 modified tracked files => null)',
      BASE_CACHE.computeKey(baseDeps({ porcelain: bigTracked })) === null,
      'tracked201=null'
    );
    const forged = { v: 1, key: 'a'.repeat(64), records: RECORDS.map((r) => Object.assign({}, r, { detail: 'forged' })) };
    const goodValue = { v: 1, key: 'b'.repeat(64), records: RECORDS };
    check(
      'T165 a forged detail is rejected (validRecords enforces the exact detail shape)',
      BASE_CACHE.validRecords(forged) === false && BASE_CACHE.validRecords(goodValue) === true,
      'forged=' + BASE_CACHE.validRecords(forged) + ' real=' + BASE_CACHE.validRecords(goodValue)
    );
    const goWorkDeps = baseDeps({
      goEnv: 'GOROOT=C:\\go\nGOWORK=' + path.join(BASE_ROOT, 'go.work') + '\n',
    });
    check(
      'T165 a non-empty GOWORK abandons the cache (fail-open; out-of-workspace modules cannot be keyed)',
      BASE_CACHE.computeKey(goWorkDeps) === null &&
        !!BASE_CACHE.computeKey(baseDeps({ goEnv: 'GOROOT=C:\\go\nGOWORK=off\n' })),
      'gowork=null off=ok'
    );
    const delPorcelain = Array.from({ length: 201 }, (_, i) => ' D d' + i + '.go').join('\0') + '\0';
    check(
      'T165 deleted-path entries count toward the change budget (201 deletions => null)',
      BASE_CACHE.computeKey(baseDeps({ porcelain: delPorcelain })) === null,
      'deleted201=null'
    );
    const keyStore = memStore();
    const kFor = BASE_CACHE.computeKey(baseDeps({}));
    BASE_CACHE.write(keyStore, kFor.key, RECORDS);
    const keyedEntry = JSON.parse(keyStore.get(kFor.key));
    check(
      'T165 a stored entry is bound to its key (a record replayed under another key is a miss)',
      keyedEntry.key === kFor.key && BASE_CACHE.read(keyStore, 'f'.repeat(64)) === null,
      'bound=' + (keyedEntry.key === kFor.key)
    );
  }

  // ---- T166-T169: the entry-point hygiene contract (v1.85, slice P100 GATES-HYGIENE,
  // OB-105). `base` is the section 6.1 four-gate combination executed only under `--all`,
  // NOT a 6.3 criterion: it may appear in neither the `--list` enumeration nor the
  // unknown-id error table, and `--check=base` must stay a usage error.
  {
    const GATE = gateApi();
    const criteriaKeys = Object.keys(GATE.CRITERIA);
    const parseIds = (text) =>
      text
        .split('\n')
        .slice(1)
        .filter((l) => l.trim() !== '')
        .map((l) => l.trim().split(' | ')[0].trim());
    const listRes = await GATE.main(['node', 'gate', '--list']);
    const listIds = listRes.code === 0 ? parseIds(String(listRes.stdout || '')) : [];
    check(
      'T166 `--list` enumerates exactly the CRITERIA keys and never `base`',
      listRes.code === 0 &&
        listIds.length === criteriaKeys.length &&
        criteriaKeys.every((k) => listIds.indexOf(k) >= 0) &&
        listIds.indexOf('base') < 0,
      'code=' + listRes.code + ' list=' + listIds.length + ' keys=' + criteriaKeys.length +
        ' hasBase=' + (listIds.indexOf('base') >= 0)
    );

    // T167: the enumeration must be a subset of the SELECTABLE set - the property OB-105 broke
    // (`base` was enumerated yet exited 2). A verdict of 1 (FAIL) is legitimate here; only 2
    // (usage error) means the id is not selectable.
    const t167Missed = [];
    for (const key of criteriaKeys) {
      const r = await GATE.main(['node', 'gate', '--check=' + key]);
      if (r.code === 2 || String(r.stdout || '').indexOf('check=' + key) < 0) t167Missed.push(key);
    }
    check(
      'T167 every enumerated id is selectable through `--check=<id>` (no exit 2, header carries check=)',
      t167Missed.length === 0,
      'missed=' + JSON.stringify(t167Missed)
    );

    const baseRes = await GATE.main(['node', 'gate', '--check=base']);
    const baseErr = String(baseRes.error || '');
    const errEnum = baseErr.split('\n').slice(1).join('\n');
    check(
      'T168 `--check=base` is a usage error (exit 2, `unknown criterion id: base`) listing no base row',
      baseRes.code === 2 &&
        baseErr.indexOf('unknown criterion id: base') >= 0 &&
        errEnum.split('\n').every((l) => l.trim().indexOf('base ') !== 0),
      'code=' + baseRes.code + ' rows=' + errEnum.split('\n').length
    );

    // T169: the error table and the `--list` output must come from the same source. The two
    // sides are produced by two INDEPENDENT CLI paths, so a future private copy of the table
    // inside the error branch drifts them apart and this assertion goes red.
    check(
      'T169 the `--check=base` error enumeration equals the `--list` output byte for byte',
      errEnum === String(listRes.stdout || ''),
      'enum=' + errEnum.split('\n').length + ' list=' + String(listRes.stdout || '').split('\n').length
    );
  }

  // ---- T170-T179: G1-a per-table-block column count (v1.88, slice P103
  // GATES-AGENTPROBE-HYGIENE). The baseline row (first separator row, else the block's
  // first row) may be a HISTORICAL line; only added rows are judged. The PASS detail
  // stays the byte-identical legacy literal, and `||` findings merge into one record.
  {
    const g1aMod = require(path.join(__dirname, 'lib', 'criteria', 'g1a.js'));
    const PASS_DETAIL = 'no `||` on added rows';
    const runG1a = (allLines, addedNums) => {
      const recs = [];
      const out = { rec: (id, verdict, label, detail) => recs.push({ id, verdict, label, detail }) };
      const added = new Set(addedNums);
      const ctx = {
        changedMarkdown: () => ['docs/test.md'],
        addedLines: (p) => allLines.filter((_, i) => added.has(i + 1)),
        addedLineNumbers: (p) => added,
        readLineArray: (p) => allLines,
      };
      g1aMod.run(ctx, out);
      return recs;
    };
    let r = runG1a(['| h1 | h2 | h3 |', '|---|---|---|', '| a | b |', '| c | d | e |'], [3]);
    check(
      'T170 a 2-cell added row inside a 3-cell block is a column failure',
      r.length === 1 && r[0].id === 'G1-a' && r[0].verdict === 'FAIL' &&
        r[0].detail.indexOf('expected 3 cells, got 2') >= 0 && r[0].detail.indexOf('line 3') >= 0,
      JSON.stringify(r)
    );
    r = runG1a(['| h1 | h2 | h3 |', '|---|---|---|', '| a | b | c | d |'], [3]);
    check(
      'T171 a 4-cell added row inside a 3-cell block is a column failure',
      r.length === 1 && r[0].verdict === 'FAIL' && r[0].detail.indexOf('expected 3 cells, got 4') >= 0,
      JSON.stringify(r)
    );
    r = runG1a(['| h1 | h2 | h3 |', '|---|---|---|', '| a \\| b | c | d |'], [3]);
    check(
      'T172 an escaped \\| is stripped before counting (3 cells, no false positive)',
      r.length === 1 && r[0].verdict === 'PASS' && r[0].detail === PASS_DETAIL,
      JSON.stringify(r)
    );
    r = runG1a(['| h1 | h2 | h3 |', '|---|---|---|', '| a | b | c |'], [3]);
    const rBad = runG1a(['| h1 | h2 | h3 |', '|---|---|---|', '| a | b |'], [3]);
    check(
      'T173 a historical header and separator still anchor the baseline (match passes, mismatch fails)',
      r[0].verdict === 'PASS' && rBad[0].verdict === 'FAIL',
      'ok=' + r[0].verdict + ' bad=' + rBad[0].verdict
    );
    r = runG1a(['| h1 | h2 | h3 |', '| a | b |'], [2]);
    check(
      'T174 without a separator the block first row is the baseline (a 2-cell added row fails)',
      r.length === 1 && r[0].verdict === 'FAIL' && r[0].detail.indexOf('expected 3 cells, got 2') >= 0,
      JSON.stringify(r)
    );
    r = runG1a(
      ['| h1 | h2 | h3 |', '|---|---|---|', '```', '| a | b |', '| c | d | e |', '```', '| q1 | q2 | q3 |', '| x | y |'],
      [4, 5, 8]
    );
    check(
      'T175 fenced `|` lines (even added ones) are not judged while a real mismatch outside the fence fails',
      r.length === 1 && r[0].verdict === 'FAIL' &&
        r[0].detail.indexOf('expected 3 cells, got 2') >= 0 &&
        r[0].detail.indexOf('line 8') >= 0 &&
        r[0].detail.indexOf('line 4') < 0 && r[0].detail.indexOf('line 5') < 0,
      JSON.stringify(r)
    );
    r = runG1a(['| h1 | h2 | h3 |', '|---|---|---|', '| a | b | c |'], [3]);
    check(
      'T176 a clean added row passes with the byte-identical legacy PASS detail',
      r.length === 1 && r[0].verdict === 'PASS' && r[0].detail === PASS_DETAIL,
      JSON.stringify(r)
    );
    r = runG1a(['| h1 | h2 | h3 |', '|---|---|---|', '| a || b |', '| x | y |'], [3, 4]);
    check(
      'T177 a `||` splice and a column mismatch merge into one FAIL record naming both',
      r.length === 1 && r[0].verdict === 'FAIL' &&
        r[0].detail.indexOf('| a || b |') >= 0 && r[0].detail.indexOf('expected 3 cells, got 2') >= 0,
      JSON.stringify(r)
    );
    // T178: a separator row needs 3+ hyphens per cell; single-dash data rows never hijack
    // the baseline, while alignment-colon separators (with optional trailing pipe) do.
    r = runG1a(['| h1 | h2 | h3 |', '|---|---|---|', '| - | - |', '| a | b |'], [3]);
    const rNoSep = runG1a(['| - | - | - |', '| - | - |'], [2]);
    const rColon = runG1a(['| h1 | h2 |', '| :---: | ---: |', '| a | b |'], [3]);
    const rRelax = runG1a(['| h1 | h2 | h3 |', '| - |', '| a | b | c |'], [2]);
    const rSepDiff = runG1a(['| h1 | h2 |', '|---|---|---|', '| a | b |'], [3]);
    check(
      'T178 single-dash rows are data, not separators; colon-aligned separators still anchor the baseline',
      r.length === 1 && r[0].verdict === 'FAIL' && r[0].detail.indexOf('expected 3 cells, got 2') >= 0 &&
        rNoSep.length === 1 && rNoSep[0].verdict === 'FAIL' && rNoSep[0].detail.indexOf('expected 3 cells, got 2') >= 0 &&
        rColon.length === 1 && rColon[0].verdict === 'PASS' && rColon[0].detail === PASS_DETAIL &&
        rRelax.length === 1 && rRelax[0].verdict === 'FAIL' && rRelax[0].detail.indexOf('expected 3 cells, got 1') >= 0,
        rSepDiff.length === 1 && rSepDiff[0].verdict === 'FAIL' && rSepDiff[0].detail.indexOf('expected 3 cells, got 2') >= 0 &&
      JSON.stringify([r, rNoSep, rColon, rRelax, rSepDiff])
    );
    // T179: a mismatched fence marker does not close the fence, an indented opener
    // still starts one, a closer carrying trailing text is not a closer, and a
    // backtick-delimited inline-code line never opens one.
    r = runG1a(['```', '| a | b |', '~~~', '| c | d | e |', '| f | g | h | i |', '```'], [4, 5]);
    const rIndent = runG1a([' ```', '| a | b |', '| c | d | e |', ' ```', '| q |'], [3]);
    const rTextClose = runG1a(['```', '| a | b |', '| c | d | e |', '```x', '| f | g | h | i |', '| j | k |', '```'], [5, 6]);
    const rInline = runG1a(['| h1 | h2 | h3 |', '|---|---|---|', '``` `x` ```', '| a | b |', '| c | d | e |'], [4, 5]);
    const rNbsp = runG1a(['~~~', '| a | b |', '| c | d | e |', '~~~\u00A0', '| f | g | h | i |', '~~~', '| q1 | q2 | q3 |', '| x | y |'], [8]);
    check(
      'T179 mismatched markers and trailing-text closers keep the fence open; indented openers count and inline-code lines never open one',
      r.length === 1 && r[0].verdict === 'PASS' && r[0].detail === PASS_DETAIL &&
        rIndent.length === 1 && rIndent[0].verdict === 'PASS' && rIndent[0].detail === PASS_DETAIL &&
        rTextClose.length === 1 && rTextClose[0].verdict === 'PASS' && rTextClose[0].detail === PASS_DETAIL &&
        rInline.length === 1 && rInline[0].verdict === 'FAIL' && rInline[0].detail.indexOf('expected 2 cells, got 3') >= 0 &&
        rNbsp.length === 1 && rNbsp[0].verdict === 'FAIL' && rNbsp[0].detail.indexOf('line 8') >= 0 && rNbsp[0].detail.indexOf('line 5') < 0,
      JSON.stringify([r, rIndent, rTextClose, rInline, rNbsp])
    );
  }

  // ---- T180-T186: G7-g (③ dispatch existence, P119 DIRECTIVE-REVIEW-DISPATCH).
  // A changed validation report must carry a dispatch-table subsection with a ③ row
  // dispatched to `prfrail-tester`, or a non-empty-reason exemption declaration. The
  // four absence states mirror G7-f: ③ row => PASS; exemption => PASS; the historical
  // channel => PASS only for EXISTING reports; a table-without-row or a newly-added
  // bare report => FAIL; an existing bare report => INFO.
  {
    const rows = (rs) =>
      ['### 派单表', '| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |', '|---|---|---|---|---|']
        .concat(rs)
        .join('\n');
    const T = '| ③ | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | TEST: PASS | t-1 |';
    const V = '| ③ | `quick-verifier` | `DeepSeek V4.1 Flash (deepseek)` | TEST: PASS | t-1 |';

    const p1 = g7gProbe(['# probe report', '', rows([T]), ''].join('\n'));
    check(
      'T180 G7-g positive: a ③ row dispatched to prfrail-tester passes',
      p1.verdict === 'PASS' && p1.findings === 0,
      'verdict=' + p1.verdict + ' :: ' + p1.detail
    );

    const p2 = g7gProbe(['# probe report', '', rows([V]), ''].join('\n'));
    check(
      'T180 G7-g negative: a ③ row with a different carrier fails (shape-anchored count)',
      p2.verdict === 'FAIL' && /carries no ③ row/.test(p2.why),
      'verdict=' + p2.verdict + ' :: ' + p2.why
    );

    const p3 = g7gProbe(['# probe report', '', '- ③ 豁免：纯证据补证类切片，用户同轮明示（§13.1.9 例外）', ''].join('\n'));
    check(
      'T181 G7-g positive: a fixed-form non-empty ③ exemption declaration passes',
      p3.verdict === 'PASS' && p3.findings === 0,
      'verdict=' + p3.verdict + ' :: ' + p3.detail
    );

    const p4 = g7gProbe(['# probe report', '', '- ③ 豁免：', ''].join('\n'));
    check(
      'T181 G7-g negative: a blank-reason ③ exemption is void and the newly added report fails',
      p4.verdict === 'FAIL' && /newly added report must carry/.test(p4.why),
      'verdict=' + p4.verdict + ' :: ' + p4.why
    );

    const p5 = g7gProbe(['# probe report', '', rows([V]), ''].join('\n'));
    check(
      'T182 G7-g negative: a dispatch-table subsection without a ③ row and without a declaration fails',
      p5.verdict === 'FAIL' && /carries no ③ row/.test(p5.why),
      'verdict=' + p5.verdict + ' :: ' + p5.why
    );

    const p6 = g7gProbe(['# probe report', '', 'plain prose only', ''].join('\n'), {
      record: { status: 'M', untracked: false },
    });
    check(
      'T182 G7-g premise: an EXISTING report with no dispatch table and no declaration is INFO, never FAIL',
      p6.verdict === 'INFO' && p6.findings === 0,
      'verdict=' + p6.verdict + ' :: ' + p6.detail
    );

    const p7 = g7gProbe(['# probe report', '', 'plain prose only', ''].join('\n'));
    check(
      'T183 G7-g negative: a newly added report with no dispatch table and no declaration fails',
      p7.verdict === 'FAIL' && /newly added report must carry/.test(p7.why),
      'verdict=' + p7.verdict + ' :: ' + p7.why
    );

    const hist = '- ③ 历史豁免：既有报告无派单表可复原';
    const p8 = g7gProbe(['# probe report', '', hist, ''].join('\n'), {
      record: { status: 'M', untracked: false },
    });
    const p9 = g7gProbe(['# probe report', '', hist, ''].join('\n'));
    check(
      'T184 G7-g historical channel: PASS for an existing report, FAIL for a newly added one',
      p8.verdict === 'PASS' && p9.verdict === 'FAIL' && /must not use/.test(p9.why),
      'p8=' + p8.verdict + ' p9=' + p9.verdict + ' :: ' + p9.why
    );

    const p10 = g7gProbe(
      ['# probe report', '', '### 派单表（五列，G7-g）', '| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |', '|---|---|---|---|---|', T, ''].join('\n')
    );
    check(
      'T185 G7-g positive: a heading with a trailing description still locates the subsection',
      p10.verdict === 'PASS' && p10.findings === 0,
      'verdict=' + p10.verdict + ' :: ' + p10.detail
    );

    const p11 = g7gProbe(['# probe report', '', '③ 由 `prfrail-tester` 承担（散文形态，不计数）', ''].join('\n'));
    check(
      'T186 G7-g negative: a prose ③ mention outside the dispatch table does not count',
      p11.verdict === 'FAIL' && /newly added report must carry/.test(p11.why),
      'verdict=' + p11.verdict + ' :: ' + p11.why
    );

    const mCarrier = loadMutatedModule(G7_SOURCE, G7G_CARRIER_EQ, "  return stripCellMarkers(r.cells[0]).indexOf('③') >= 0;\n", 'g7g-carrier');
    check(
      'T186 G7-g mutation applied: the carrier equality line matched g7.js',
      mCarrier.applied === true,
      'applied=' + mCarrier.applied
    );
    const blind1 = g7gProbe(['# probe report', '', rows([V]), ''].join('\n'), null, mCarrier.exports);
    check(
      'T186 G7-g load-bearing proof: dropping the carrier equality makes the wrong-carrier row pass',
      blind1.verdict === 'PASS',
      'verdict=' + blind1.verdict + ' :: ' + blind1.detail
    );
    check(
      'T186 restore: g7.js is byte-identical after the carrier mutation window',
      mCarrier.identical === true,
      'identical=' + mCarrier.identical
    );

    const mSkip = loadMutatedModule(G7_SOURCE, G7G_SKIP_BRANCH, '', 'g7g-skip');
    check(
      'T186 G7-g mutation applied: the exemption branch matched g7.js',
      mSkip.applied === true,
      'applied=' + mSkip.applied
    );
    const blind2 = g7gProbe(['# probe report', '', '- ③ 豁免：纯证据补证类切片，用户同轮明示（§13.1.9 例外）', ''].join('\n'), null, mSkip.exports);
    check(
      'T186 G7-g load-bearing proof: dropping the exemption branch makes the declared waiver fail',
      blind2.verdict === 'FAIL',
      'verdict=' + blind2.verdict + ' :: ' + blind2.why
    );
    check(
      'T186 restore: g7.js is byte-identical after the skip-branch mutation window',
      mSkip.identical === true,
      'identical=' + mSkip.identical
    );

    // T187: the five-column guard - a two-cell ③ row must not count.
    const p12 = g7gProbe(['# probe report', '', '### 派单表', '| 环节 | agentName |', '| ③ | `prfrail-tester` |', ''].join('\n'));
    check(
      'T187 G7-g negative: a two-cell ③ row fails (the five-column requirement)',
      p12.verdict === 'FAIL' && /carries no ③ row/.test(p12.why),
      'verdict=' + p12.verdict + ' :: ' + p12.why
    );
    const mFive = loadMutatedModule(G7_SOURCE, G7G_FIVE_CELLS, '    if (cells.length >= 2) rows.push({ line: k + 1, cells });\n', 'g7g-five-cells');
    check(
      'T187 G7-g mutation applied: the five-cell guard matched g7.js',
      mFive.applied === true,
      'applied=' + mFive.applied
    );
    const blind3 = g7gProbe(['# probe report', '', '### 派单表', '| 环节 | agentName |', '| ③ | `prfrail-tester` |', ''].join('\n'), null, mFive.exports);
    check(
      'T187 G7-g load-bearing proof: dropping the five-cell guard makes the two-cell row pass',
      blind3.verdict === 'PASS',
      'verdict=' + blind3.verdict + ' :: ' + blind3.detail
    );
    check(
      'T187 restore: g7.js is byte-identical after the five-cell mutation window',
      mFive.identical === true,
      'identical=' + mFive.identical
    );

    // T188: a dispatch table quoted inside a triple-backtick fence must not count.
    const fencedOnly = ['# probe report', '', '### 派单表', '```', '| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |', '|---|---|---|---|---|', T, '```', ''].join('\n');
    const p13 = g7gProbe(fencedOnly);
    check(
      'T188 G7-g negative: a fenced example dispatch table does not count and the new report fails',
      p13.verdict === 'FAIL' && /carries no ③ row/.test(p13.why),
      'verdict=' + p13.verdict + ' :: ' + p13.why
    );
    const fencedThenReal = ['# probe report', '', '### 派单表', '```', '| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |', '|---|---|---|---|---|', T, '```', '| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |', '|---|---|---|---|---|', T, ''].join('\n');
    const p14 = g7gProbe(fencedThenReal);
    check(
      'T188 G7-g positive: the real dispatch table after a fenced example still counts',
      p14.verdict === 'PASS' && p14.findings === 0,
      'verdict=' + p14.verdict + ' :: ' + p14.detail
    );
    const mFence = loadMutatedModule(G7_SOURCE, G7G_FENCE_SKIP, '', 'g7g-fence-skip');
    check(
      'T188 G7-g mutation applied: the fence-skip block matched g7.js',
      mFence.applied === true,
      'applied=' + mFence.applied
    );
    const blind4 = g7gProbe(fencedOnly, null, mFence.exports);
    check(
      'T188 G7-g load-bearing proof: dropping the fence skip makes the fenced example pass',
      blind4.verdict === 'PASS',
      'verdict=' + blind4.verdict + ' :: ' + blind4.detail
    );
    check(
      'T188 restore: g7.js is byte-identical after the fence-skip mutation window',
      mFence.identical === true,
      'identical=' + mFence.identical
    );

    // T189: a dispatch-table heading quoted inside a fence must not locate the
    // subsection (the heading scan is fence-aware, like the row scan).
    const fencedHead = ['# probe report', '', '```', '### 派单表', '| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |', '|---|---|---|---|---|', T, '```', ''].join('\n');
    const p15 = g7gProbe(fencedHead);
    check(
      'T189 G7-g negative: a fenced dispatch-table heading plus its fenced table do not count and the new report fails',
      p15.verdict === 'FAIL' && /newly added report must carry/.test(p15.why),
      'verdict=' + p15.verdict + ' :: ' + p15.why
    );
    const mHead = loadMutatedModule(G7_SOURCE, G7G_HEAD_FENCE, '', 'g7g-head-fence');
    check(
      'T189 G7-g mutation applied: the heading-scan fence block matched g7.js',
      mHead.applied === true,
      'applied=' + mHead.applied
    );
    const blind5 = g7gProbe(fencedHead, null, mHead.exports);
    check(
      'T189 G7-g load-bearing proof: dropping the heading-scan fence skip makes the fenced heading pass',
      blind5.verdict === 'PASS',
      'verdict=' + blind5.verdict + ' :: ' + blind5.detail
    );
    check(
      'T189 restore: g7.js is byte-identical after the heading-fence mutation window',
      mHead.identical === true,
      'identical=' + mHead.identical
    );
  }

  // ---- F1: a stale mutation (no-op) must not silently weaken the suite.
  {
    const stale = MUTATION_LOG.filter((m) => !m.applied);
    check(
      'F1 every declared fixture mutation applied (a stale mutation would weaken the suite silently)',
      stale.length === 0,
      'stale=' + JSON.stringify(stale.map((m) => m.key + ' ' + m.op + ' ' + m.needle))
    );
    check('F1 mutation coverage floor (>= 8 fixture mutations exercised)', MUTATION_LOG.length >= 8, 'mutations=' + MUTATION_LOG.length);
  }

  const failed = CHECKS.filter((c) => !c.ok);  const lines = [
    'GATES SELFTEST (in-process; fixtures under tools/gates/testdata/)',
    '  T3/T12 need real git ranges and are recorded as evidence, not here:',
    '    --scope=range:b738e6b^..b738e6b (A1 must be red) / range:9f68a52^..9f68a52 (green)',
    '    --scope=range:1b01115^..1b01115 (C1: G7 must be red)',
  ];
  for (const c of CHECKS) lines.push((c.ok ? 'ok   ' : 'FAIL ') + c.name + (c.ok || !c.detail ? '' : ' :: ' + c.detail));
  for (const i of INFOS) lines.push('INFO ' + i.name + (i.detail ? ' :: ' + i.detail : ''));
  lines.push('SELFTEST: ' + (failed.length ? 'FAIL ' : 'PASS ') + (CHECKS.length - failed.length) + '/' + CHECKS.length);
  return { ok: failed.length === 0, stdout: lines.join('\n'), passed: CHECKS.length - failed.length, total: CHECKS.length };
}

async function run() {
  try {
    return await runTests();
  } catch (e) {
    return { ok: false, stdout: 'SELFTEST: FAIL 0/0 :: ' + (e && e.stack ? e.stack : e), passed: 0, total: 0 };
  }
}

if (require.main === module) {
  run().then((res) => {
    process.stdout.write(res.stdout + '\n');
    process.exitCode = res.ok ? 0 : 1;
  });
}

module.exports = { run, FIXTURES, EXPECTED_CORPUS_FAILS };
