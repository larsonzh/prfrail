'use strict';
// P100 mechanical proof (step 7). Reads HEAD blobs via `git show` and the worktree files.
const fs = require('fs');
const { execFileSync } = require('child_process');

const head = (p) => execFileSync('git', ['show', 'HEAD:' + p], { encoding: 'utf8', maxBuffer: 2e8 });
const lineOf = (text, pred) => {
  const l = text.split('\n').find(pred);
  if (l === undefined) throw new Error('anchor line not found');
  return l;
};
const DR9 = (l) => l.startsWith('| **DR-9** |');
const stripPipes = (s) => s.split('|').join('');
const norm = (s) => stripPipes(s).replace(/ +/g, ' ');
const nospace = (s) => stripPipes(s).replace(/ +/g, '');
const live = (s) => (s.match(/(^|[^\\])\|/g) || []).length;

const out = [];
let ok = true;
const say = (label, pass, detail) => {
  if (!pass) ok = false;
  out.push((pass ? 'PASS ' : 'FAIL ') + label + ' :: ' + detail);
};

for (const [file, cut1, cut2] of [
  ['docs/t027/REMAINING_SLICES.md', '非既有缺陷包）', '暴露。'],
  ['docs/t027/REMAINING_SLICES_EN.md', 'defect package)', 'full chain.'],
]) {
  const h = lineOf(head(file), DR9);
  const c = lineOf(fs.readFileSync(file, 'utf8'), DR9);
  say(file + ' :: DR-9 content preserved (pipes and every space removed, byte-equal)', nospace(h) === nospace(c),
    'headLen=' + nospace(h).length + ' curLen=' + nospace(c).length);
  say(file + ' :: cut1 string occurs exactly once in the HEAD line', h.split(cut1).length - 1 === 1,
    'occ=' + (h.split(cut1).length - 1));
  say(file + ' :: cut2 string occurs exactly once in the HEAD line', h.split(cut2).length - 1 === 1,
    'occ=' + (h.split(cut2).length - 1));
  const hp = (h.match(/\|/g) || []).length;
  const cp = (c.match(/\|/g) || []).length;
  say(file + ' :: DR-9 pipe delta is exactly +2 (3 cells -> 5 cells)', cp === hp + 2, 'head=' + hp + ' cur=' + cp);
  const exact = norm(c) === norm(h.replace(cut2, cut2 + ' | | '));
  say(file + ' :: DR-9 the only inserted text is the cell separator ` | | ` (nothing else moved)', exact, 'exact=' + exact);
}

for (const file of ['docs/DELIVERY_DIRECTIVE.md', 'docs/DELIVERY_DIRECTIVE_EN.md']) {
  const h = lineOf(head(file), (l) => l.includes('g4b -File -Force'));
  const c = lineOf(fs.readFileSync(file, 'utf8'), (l) => l.includes('g4b -File -Force'));
  say(file + ' :: note-line fix is the single `|` -> `\\|` escape (reversing it restores HEAD verbatim)',
    c.split('\\|').join('|') === h, 'lenHead=' + h.length + ' lenCur=' + c.length);
  say(file + ' :: the note line gains exactly one escaped pipe and loses one LIVE pipe (3 cells -> 2 cells)',
    (c.match(/\\\|/g) || []).length - (h.match(/\\\|/g) || []).length === 1 && live(c) === live(h) - 1,
    'escHead=' + (h.match(/\\\|/g) || []).length + ' escCur=' + (c.match(/\\\|/g) || []).length +
      ' liveHead=' + live(h) + ' liveCur=' + live(c));
}

console.log(out.join('\n'));
console.log(ok ? 'PROOF: ALL PASS' : 'PROOF: FAIL');
