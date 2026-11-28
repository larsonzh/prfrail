PASS docs/t027/REMAINING_SLICES.md :: DR-9 content preserved (pipes and every space removed, byte-equal) :: headLen=603 curLen=603
PASS docs/t027/REMAINING_SLICES.md :: cut1 string occurs exactly once in the HEAD line :: occ=1
PASS docs/t027/REMAINING_SLICES.md :: cut2 string occurs exactly once in the HEAD line :: occ=1
PASS docs/t027/REMAINING_SLICES.md :: DR-9 pipe delta is exactly +2 (3 cells -> 5 cells) :: head=4 cur=6
PASS docs/t027/REMAINING_SLICES.md :: DR-9 the only inserted text is the cell separator ` | | ` (nothing else moved) :: exact=true
PASS docs/t027/REMAINING_SLICES_EN.md :: DR-9 content preserved (pipes and every space removed, byte-equal) :: headLen=1086 curLen=1086
PASS docs/t027/REMAINING_SLICES_EN.md :: cut1 string occurs exactly once in the HEAD line :: occ=1
PASS docs/t027/REMAINING_SLICES_EN.md :: cut2 string occurs exactly once in the HEAD line :: occ=1
PASS docs/t027/REMAINING_SLICES_EN.md :: DR-9 pipe delta is exactly +2 (3 cells -> 5 cells) :: head=4 cur=6
PASS docs/t027/REMAINING_SLICES_EN.md :: DR-9 the only inserted text is the cell separator ` | | ` (nothing else moved) :: exact=true
PASS docs/DELIVERY_DIRECTIVE.md :: note-line fix is the single `|` -> `\|` escape (reversing it restores HEAD verbatim) :: lenHead=294 lenCur=295
PASS docs/DELIVERY_DIRECTIVE.md :: the note line gains exactly one escaped pipe and loses one LIVE pipe (3 cells -> 2 cells) :: escHead=0 escCur=1 liveHead=4 liveCur=3
PASS docs/DELIVERY_DIRECTIVE_EN.md :: note-line fix is the single `|` -> `\|` escape (reversing it restores HEAD verbatim) :: lenHead=842 lenCur=843
PASS docs/DELIVERY_DIRECTIVE_EN.md :: the note line gains exactly one escaped pipe and loses one LIVE pipe (3 cells -> 2 cells) :: escHead=0 escCur=1 liveHead=4 liveCur=3
PROOF: ALL PASS
