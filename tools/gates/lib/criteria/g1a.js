'use strict';

/**
 * G1-a table structure integrity (DELIVERY_DIRECTIVE 6.3 sub-rule).
 * Two mechanical checks merged into a single G1-a record:
 *   1. added lines must not splice two table records onto one line: any added line
 *      starting with `|` must not contain `||` once escaped `\|` sequences are removed;
 *   2. per-table-block column count: every added `|` row must carry the same number of
 *      cells as the block baseline (the first separator row, else the block's first row),
 *      counted after removing escaped `\|`. Scope = changed lines, never the whole
 *      document (the baseline row may be a historical line). `|`-leading lines inside
 *      fenced code blocks do not participate in table blocks (check 1 is unchanged and
 *      still judges them).
 * The PASS detail stays a literal so the pre-existing pass surface is byte-identical.
 */
module.exports = {
  id: 'G1-a',
  label: 'table structure',
  title: '表格结构完整性',
  scripted: true,

  run(ctx, out) {
    const bad = [];
    const badCols = [];
    for (const f of ctx.changedMarkdown()) {
      for (const l of ctx.addedLines(f)) {
        if (l.startsWith('|') && l.split('\\|').join('').includes('||')) {
          bad.push(f + ' :: ' + l.slice(0, 50));
        }
      }
      const arr = typeof ctx.readLineArray === 'function' ? ctx.readLineArray(f) : null;
      const added = typeof ctx.addedLineNumbers === 'function' ? ctx.addedLineNumbers(f) : null;
      if (arr === null || added === null || added.size === 0) continue;
      const cellCount = (line) => {
        const un = line.split('\\|').join('');
        let segs = un.split('|');
        if (segs.length > 1 && segs[0] === '') segs = segs.slice(1);
        if (segs.length > 1 && /^\s*$/.test(segs[segs.length - 1])) segs = segs.slice(0, -1);
        return segs.length;
      };
      // A separator row: every cell is 3+ hyphens with optional alignment colons; a
      // trailing pipe is optional. Fewer than 3 hyphens never counts as a separator,
      // so a data row of single dashes cannot hijack the baseline.
      const sepRe = /^\|\s*:?-{3,}:?\s*(?:\|\s*:?-{3,}:?\s*)*\|?\s*$/;
      let openFence = null;
      // A backtick opener may carry an info string but that string must not contain
      // backticks (so a backtick-delimited inline-code line can never open a fence);
      // a tilde opener may carry tildes in its info string, per the GFM fence rules.
      const openRe = /^ {0,3}(?:`{3,}(?!.*`)|~{3,})/;
      const closeRe = /^ {0,3}(`{3,}|~{3,})[ \t]*$/;
      let block = [];
      const flush = () => {
        if (block.length === 0) return;
        let base = null;
        for (const row of block) {
          if (sepRe.test(row.text)) {
            base = cellCount(row.text);
            break;
          }
        }
        if (base === null) base = cellCount(block[0].text);
        for (const row of block) {
          if (!added.has(row.n)) continue;
          const got = cellCount(row.text);
          if (got !== base) {
            badCols.push(f + ' :: line ' + row.n + ': expected ' + base + ' cells, got ' + got);
          }
        }
        block = [];
      };
      for (let i = 0; i < arr.length; i++) {
        const line = arr[i];
        const om = openRe.exec(line);
        if (om) {
          flush();
          const run = om[0].trimStart();
          const marker = run[0];
          if (openFence === null) {
            openFence = { marker, len: run.length };
          } else if (marker === openFence.marker && run.length >= openFence.len && closeRe.test(line)) {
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
    }
    const all = bad.concat(badCols);
    out.rec(
      'G1-a',
      all.length === 0 ? 'PASS' : 'FAIL',
      'table structure',
      all.length ? JSON.stringify(all) : 'no `||` on added rows'
    );
  },
};
