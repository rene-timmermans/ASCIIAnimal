#!/usr/bin/env python3
"""Generate the AA-style cat (and the egg) on an exact terminal-cell canvas.

    python3 scripts/aa_cat.py portraits   # detailed portraits, levels 4-9
    python3 scripts/aa_cat.py artwork     # petArtwork: levels 1-3, compact 4-9
    python3 scripts/aa_cat.py egg         # the shared mystery egg
    python3 scripts/aa_cat.py portraits sleep    # curled up asleep (exhaling)
    python3 scripts/aa_cat.py artwork inhale     # asleep, breathing in
    python3 scripts/aa_cat.py portraits swish    # tail swept up behind

Blocks are separated by "=====". Preview them with scripts/aa_preview.py.
Slots: {b} brow, {e} eye, {m} mouth, {c} care contact, {p} paw. The tail tip
つ has no slot: animalPose flicks it to ノ.
"""
import re
import sys
import unicodedata

TOK = re.compile(r"\{[a-z]\}|.")


def cw(t):
    return 1 if len(t) > 1 else (2 if unicodedata.east_asian_width(t) in "WF" else 1)


class Canvas:
    def __init__(s):
        s.cells = {}

    def put(s, r, c, text):
        for t in TOK.findall(text):
            w = cw(t)
            for i in range(w):
                assert (r, c + i) not in s.cells, (r, c, text)
            s.cells[(r, c)] = t
            for i in range(1, w):
                s.cells[(r, c + i)] = ""
            c += w
        return c

    def fill(s, r, c0, c1, wide="＿", narrow="_"):
        c = c0
        while c + 1 < c1:
            c = s.put(r, c, wide)
        while c < c1:
            c = s.put(r, c, narrow)

    def lines(s):
        rows = max(r for r, _ in s.cells) + 1
        out = []
        for r in range(rows):
            cols = [c for rr, c in s.cells if rr == r]
            line = "".join(s.cells.get((r, c), " ") for c in range(max(cols) + 1)) if cols else ""
            out.append(line.rstrip())
        return out


def head(k, H, W, r=0):
    """Two フ ears, brows above the eyes, mouth exactly between the eyes and
    ミ/彡 whiskers hugging it on a rounded ヽ...ノ chin. Uses rows r..r+4."""
    k.fill(r, H + 2, H + W - 2)
    k.put(r + 1, H, "フ")
    k.put(r + 1, H + W - 1, "フ")
    mid = H + W // 2
    d = W // 2 - 2
    for row, slot in ((r + 2, "{b}"), (r + 3, "{e}")):
        k.put(row, H, "|")
        k.put(row, mid - d, slot)
        k.put(row, mid + d, slot)
        k.put(row, H + W, "|")
    k.put(r + 4, H, "ヽミ")
    k.fill(r + 4, H + 4, mid)
    k.put(r + 4, mid, "{m}")
    c = mid + 1
    while (H + W - 3 - c) % 2:
        c = k.put(r + 4, c, "_")
    k.fill(r + 4, c, H + W - 3)
    k.put(r + 4, H + W - 3, "彡ノ")
    return mid


def cat(H, W, F, B, ls, grow_row=None, swish=False):
    """Sitting cat. H: head left col, W: head width, F: chest rows,
    B: leg rows, ls: leg spacing, grow_row: leg row repeated by {grow}.
    swish: the tail is swept up behind the back instead of curled round
    the front paws."""
    k = Canvas()
    head(k, H, W)
    front = H + W
    back = H - 1
    r = 5
    for _ in range(F):  # chest: back slopes away, front drops
        k.put(r, back, "/")
        k.put(r, front, "|")
        back -= 1
        r += 1
    last = front - 1
    legs = [last - 2 * ls, last - ls, last]
    k.put(r, back, "/")
    k.put(r, legs[0] - 1, "ヽ")
    k.put(r, last - 1, "ﾉ")
    back -= 1
    r += 1
    k.put(r, back, "/")
    k.put(r, legs[0] - 1, "{c}")
    k.put(r, legs[0], "\\")
    k.put(r, last, "/")
    r += 1
    back -= 1
    grow_at = None
    for i in range(B):
        if i == grow_row:
            grow_at = r
        k.put(r, back, "|")
        for x in legs:
            k.put(r, x, "|")
        r += 1
    # The tail curls round the front; hind paw, then the two front paws.
    # Swept up, it keeps its thickness: an outer line from the floor and an
    # inner one from the back rise to a rounded tip.
    if swish:
        k.put(r - 3, back - 4, "／")
        k.put(r - 3, back - 2, "ヽ")
        k.put(r - 2, back - 5, "(")
        k.put(r - 2, back - 2, "\\")
        k.put(r - 1, back - 4, "\\")
        k.put(r - 1, back - 1, "\\")
        k.put(r, back - 3, "\\")
    else:
        k.put(r, back - 4, "／￣")
    k.put(r, back, "|")
    for x in legs:
        k.put(r, x, "|")
    r += 1
    if swish:
        # The outer line meets the floor; the curl's inside is gone.
        k.put(r, back - 2, "＼")
        c = k.put(r, back, "|ヽ")
    else:
        k.put(r, back - 4, "|")
        c = k.put(r, back - 2, "(￣ヽ")
    # Like the original: the first front leg curls into ヽ right below it,
    # and each paw closes with ")" right below the next leg.
    k.fill(r, c, legs[0])
    c = k.put(r, legs[0], "ヽ")
    for nxt in legs[1:]:
        if c < nxt:
            c = k.put(r, c, "{p}")
        k.fill(r, c, nxt, "_", "_")
        c = k.put(r, nxt, ")")
    r += 1
    if not swish:  # poseModel keeps the emptied row: the cat does not drop
        c = k.put(r, back - 4, "＼")
        k.fill(r, c, c + 4, "二", "=")
        k.put(r, c + 4, "つ")  # tail tip; the idle flick swaps it for ノ
    out = k.lines()
    if grow_at is not None:
        # {grow} repeats the row above it. The raised tail fills every leg
        # row, so the tail itself grows: its two parallel lines get longer.
        if swish:
            grow_at = r - 3  # the two parallel lines: a longer tail
        out.insert(grow_at + 1, "{grow}")
    return out


def hatchling(H=7, W=8):
    """Kitten peeking out of the broken shell, paws on the rim."""
    k = Canvas()
    mid = head(k, H, W)
    left, right = H - 3, H + W + 3
    c = left
    while c < right:  # jagged rim of the broken shell
        c = k.put(5, c, "/" if (c - left) % 2 == 0 else "\\")
    k.put(5, right, "/")
    k.put(6, left, "|")
    k.put(6, mid - 3, "{p}")
    k.put(6, mid, "{c}")
    k.put(6, mid + 3, "{p}")
    k.put(6, right, "|")
    k.put(7, left, "\\")
    k.put(7, right, "/")
    k.put(8, left + 1, "'.")
    k.fill(8, left + 3, right - 2, "_", "_")
    k.put(8, right - 2, ".'")
    return k.lines()


def baby(H=7, W=8, swish=False):
    """Round kitten: big head on a soft little body, tail curled beside it
    (swish: raised up beside the head)."""
    k = Canvas()
    mid = head(k, H, W)
    k.put(5, H - 1, "/")
    k.put(5, mid, "{c}")
    k.put(5, H + W + 1, "\\")
    k.put(6, H - 2, "(")
    k.put(6, H + W + 2, ")")
    if swish:
        k.put(6, H + W + 3, "/")
        k.put(5, H + W + 4, "|")
        k.put(4, H + W + 4, "ノ")
    else:
        k.put(6, H + W + 3, "つ")
    k.put(7, H - 1, "\\")
    k.put(7, mid - 3, "(")
    k.put(7, mid - 2, "{p}")
    k.put(7, mid - 1, ")")
    k.put(7, mid + 1, "(")
    k.put(7, mid + 2, "{p}")
    k.put(7, mid + 3, ")")
    k.put(7, H + W + 1, "/")
    return k.lines()


def sleeping(L, W=8, inhale=False):
    """Curled up asleep: a round body with the head resting on its front
    paw and the tail curled round the front. L: body length behind the head.
    When inhaling the back rises a row and the flank swells a cell."""
    k = Canvas()
    H = L + 3                     # head's left column
    head(k, H, W)
    b = 1 if inhale else 0
    k.fill(1 - b, 6, H - 1)       # the rounded back
    k.put(2 - b, 3, "／")
    if b:
        k.put(2, 2, "/")
    k.put(3, 1 - b, "(")
    k.put(4, 1 - b, "(")
    k.put(3, (H + 2) // 2, "{c}")
    k.put(5, 2 - b, "＼")
    # The front paw tucked under the chin breaks the belly line.
    k.fill(5, 4 - b, H + 1)
    c = k.put(5, H + 1, "({p})")
    k.fill(5, c, H + W - 1)
    k.put(5, H + W - 1, "ノ")
    # The tail comes round the rump (ヽ is the hind leg) and curls along the
    # front towards the paw.
    k.put(4, 3, "ヽ")
    k.put(6, 3, "＼")
    end = 5 + 2 * ((H - 6) // 2)  # whole 二 strokes only
    k.fill(6, 5, end, "二", "二")
    k.put(6, end, "つ")
    return k.lines()


def egg(c=11):
    """Egg on a terminal grid, mirrored around column c: pointed top, broad
    base, widest just below the middle. Rows 4/5/6 hold brows, eyes and
    mouth (see eggPose)."""
    k = Canvas()
    k.put(0, c - 1, ".-.")
    k.put(1, c - 4, ".'")
    k.put(1, c + 3, "'.")
    for row, half in ((2, 6), (3, 7), (4, 8)):
        k.put(row, c - half, "/")
        k.put(row, c + half, "\\")
    for row in (5, 6):
        k.put(row, c - 9, "|")
        k.put(row, c + 9, "|")
    k.put(7, c - 8, "\\")
    k.put(7, c + 8, "/")
    k.put(8, c - 7, "'.")
    k.put(8, c + 6, ".'")
    k.put(9, c - 5, "'-.")
    k.fill(9, c - 2, c + 3, "_", "_")
    k.put(9, c + 3, ".-'")
    k.put(4, c - 3, "{b}")
    k.put(4, c + 3, "{b}")
    k.put(5, c - 3, "{e}")
    k.put(5, c + 3, "{e}")
    k.put(6, c, "{m}")
    return k.lines()


def main():
    mode = sys.argv[1] if len(sys.argv) > 1 else "portraits"
    pose = sys.argv[2] if len(sys.argv) > 2 else ""
    if pose in ("sleep", "inhale"):
        breath = pose == "inhale"
        if mode == "portraits":
            blocks = [sleeping(8, 8, breath), sleeping(11, 10, breath), sleeping(14, 12, breath)]
        elif mode == "artwork":
            # The hatchling sleeps in its shell; then baby, toddler and the
            # compact forms for levels 4-9.
            blocks = [hatchling(), sleeping(6, 8, breath), sleeping(7, 8, breath)]
            blocks += [sleeping(L, 8, breath) for L in (7, 8, 8, 9, 10, 10)]
        else:
            raise SystemExit(__doc__)
    elif pose not in ("", "swish"):
        raise SystemExit(f"unknown pose {pose}")
    elif mode == "portraits":
        sw = pose == "swish"
        blocks = [cat(10, 8, 1, 3, 3, 1, sw), cat(12, 10, 3, 3, 3, 1, sw), cat(14, 12, 5, 4, 4, 2, sw)]
    elif mode == "artwork":
        sw = pose == "swish"
        blocks = [hatchling(), baby(swish=sw), cat(9, 8, 0, 1, 2, swish=sw)]
        # Compact frames for levels 4-9: 30x13, 32x14, 34x15 and 34x16.
        blocks += [cat(F + 8, 8, F, B, 3, swish=sw) for F, B in ((0, 2), (1, 2), (1, 3), (2, 3), (2, 4), (3, 3))]
    elif mode == "egg":
        blocks = [egg()]
    else:
        raise SystemExit(__doc__)
    print("\n=====\n".join("\n".join(b) for b in blocks))


if __name__ == "__main__":
    main()
