#!/usr/bin/env python3
r"""Generate the AA-style dog on an exact terminal-cell canvas.

    python3 scripts/aa_dog.py portraits   # detailed portraits, levels 4-9
    python3 scripts/aa_dog.py artwork     # petArtwork: levels 1-3, compact 4-9

Blocks are separated by "=====". Preview them with scripts/aa_preview.py.
Slots: {b} brow, {e} eye, {m} mouth, {c} care contact, {p} paw, {t} tail
tip (asleep). Pose "wag" raises the whole tail; the idle wag alternates it
with the resting drawing, where the thick tail lies out behind.
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from aa_cat import Canvas  # noqa: E402


def head(k, H, W, r=0):
    """Round head with floppy Ｕ ears hanging beside the eyes, a round (_) nose
    on the muzzle and the mouth right below it. Uses rows r..r+5."""
    mid = H + W // 2
    d = W // 2 - 2
    k.fill(r, H + 2, H + W - 1)
    k.put(r + 1, H, "／")
    k.put(r + 1, mid - d, "{b}")
    k.put(r + 1, mid + d, "{b}")
    k.put(r + 1, H + W - 1, "＼")
    k.put(r + 2, H - 1, "(")
    k.put(r + 2, H, "|")
    k.put(r + 2, mid - d, "{e}")
    k.put(r + 2, mid + d, "{e}")
    k.put(r + 2, H + W, "|")
    k.put(r + 2, H + W + 1, ")")
    k.put(r + 3, H - 2, "Ｕ")
    k.put(r + 3, H, "|")
    k.put(r + 3, mid - 1, "(_)")
    k.put(r + 3, H + W, "|")
    k.put(r + 3, H + W + 1, "Ｕ")
    k.put(r + 4, H, "ヽ")
    k.fill(r + 4, H + 2, mid)
    k.put(r + 4, mid, "{m}")
    c = mid + 1
    while (H + W - 1 - c) % 2:
        c = k.put(r + 4, c, "_")
    k.fill(r + 4, c, H + W - 1)
    k.put(r + 4, H + W - 1, "ノ")
    return mid


def dog(H, W, F, B, ls, grow_row=None, wag=False):
    """Sitting dog. H: head left col, W: head width, F: chest rows,
    B: leg rows, ls: gap between the two front legs. wag: the whole tail
    is raised high behind the haunch (the other half of a wag)."""
    k = Canvas()
    head(k, H, W)
    collar(k, H, W, 5)  # just below the chin, with a tag in the middle
    front = H + W
    back = H - 1
    r = 6
    for _ in range(F):  # deep chest, straighter back than the cat
        k.put(r, back, "/")
        k.put(r, front, "|")
        back -= 1
        r += 1
    # Two thick front legs (two strokes each) and the haunch behind them.
    a = front - 6 - ls
    legs = [a, a + 2, front - 2, front]
    k.put(r, back, "/")
    k.put(r, legs[0] - 1, "ヽ")
    k.put(r, front, "|")
    back -= 1
    r += 1
    k.put(r, back, "(")
    k.put(r, legs[0] - 2, "{c}")
    for x in legs:
        k.put(r, x, "|")
    r += 1
    grow_at = None
    for i in range(B):
        if i == grow_row:
            grow_at = r
        k.put(r, back, "|")
        for x in legs:
            k.put(r, x, "|")
        r += 1
    # The tail sticks out behind the haunch; wagging swings all of it up.
    if wag:
        tail(k, r, back)
    else:
        # At rest the tail lies out behind, as thick as when it is raised.
        k.put(r - 1, back - 6, "／￣￣")
        k.put(r, back - 7, "(＿＿＿")
    k.put(r, back, "|")
    for x in legs:
        k.put(r, x, "|")
    r += 1
    c = k.put(r, back, "(")
    k.fill(r, c, legs[0] - 1)
    k.put(r, legs[0] - 1, "(")
    k.put(r, legs[0], "{p}_)")
    k.put(r, legs[2] - 1, "(")
    k.put(r, legs[2], "{p}_)")
    out = k.lines()
    if grow_at is not None:
        # {grow} repeats the row above it. The raised tail fills every leg
        # row, so the tail itself grows: its two parallel lines get longer.
        if wag:
            grow_at = r - 2  # the two parallel lines: a longer tail
        out.insert(grow_at + 1, "{grow}")
    return out


def sleeping(L, W=8, inhale=False):
    """Lying down asleep: the head rests on both front paws stretched out
    under the chin, the body lies behind it and the tail lies flat on the
    floor. L: body length behind the head. Breathing in raises the back a
    row and swells the flank a cell."""
    k = Canvas()
    H = L + 7                     # head's left column
    head(k, H, W)
    b = 1 if inhale else 0
    k.fill(1 - b, 9, H - 1)       # the back
    k.put(2 - b, 7, "／")
    if b:
        k.put(2, 6, "/")
    k.put(3, 5 - b, "(")
    k.put(4, 5 - b, "(")
    k.put(3, (H + 6) // 2, "{c}")
    # Belly line, the tail flat on the floor behind, both front paws forward.
    k.put(5, 1 - b, "{t}＿＿")     # attached to the rump
    k.put(5, 6 - b, "＼")
    k.fill(5, 8 - b, H)
    c = k.put(5, H, "(＿{p}_)")
    k.put(5, c, "(＿{p}_)")
    return k.lines()


def collar(k, H, W, r):
    mid = H + W // 2
    k.fill(r, H + 1, mid, "＝", "=")
    k.put(r, mid, "o")
    k.fill(r, mid + 1, H + W, "＝", "=")


def hatchling(H=7, W=8):
    """Puppy peeking out of the broken shell, paws on the rim."""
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


def tail(k, r, root):
    """The raised tail, as thick as the cat's: an outer line from the floor
    (row r + 1) and an inner one from the back (column root) rise to a
    rounded tip three rows above r."""
    k.put(r - 3, root - 4, "／")
    k.put(r - 3, root - 2, "ヽ")
    k.put(r - 2, root - 5, "(")
    k.put(r - 2, root - 2, "\\")
    k.put(r - 1, root - 4, "\\")
    k.put(r - 1, root - 1, "\\")
    k.put(r, root - 3, "\\")
    k.put(r + 1, root - 2, "＼")


def baby(H=8, W=8, wag=False):
    """Round puppy: big head, soft little body, tail behind it."""
    k = Canvas()
    mid = head(k, H, W)
    k.put(5, H - 1, "/")
    k.put(5, mid, "{c}")
    k.put(5, H + W + 1, "\\")
    if wag:
        tail(k, 6, H - 2)
    else:
        k.put(5, H - 5, "／￣")
        k.put(6, H - 7, "(＿＿")
    k.put(6, H - 2, "(")
    k.put(6, H + W + 2, ")")
    k.put(7, H - 1, "\\")
    k.put(7, mid - 3, "(")
    k.put(7, mid - 2, "{p}")
    k.put(7, mid - 1, ")")
    k.put(7, mid + 1, "(")
    k.put(7, mid + 2, "{p}")
    k.put(7, mid + 3, ")")
    k.put(7, H + W + 1, "/")
    return k.lines()


def main():
    mode = sys.argv[1] if len(sys.argv) > 1 else "portraits"
    pose = sys.argv[2] if len(sys.argv) > 2 else ""
    if pose and pose not in ("sleep", "inhale", "wag"):
        raise SystemExit(f"unknown pose {pose}")
    wag = pose == "wag"
    if pose and not wag:
        breath = pose == "inhale"
        if mode == "portraits":
            blocks = [sleeping(8, 10, breath), sleeping(11, 12, breath), sleeping(14, 14, breath)]
        elif mode == "artwork":
            # The hatchling sleeps in its shell; then baby, toddler and the
            # compact forms for levels 4-9.
            blocks = [hatchling(), sleeping(4, 8, breath), sleeping(5, 8, breath)]
            blocks += [sleeping(L, 8, breath) for L in (6, 7, 8, 9, 10, 10)]
        else:
            raise SystemExit(__doc__)
        print("\n=====\n".join("\n".join(b) for b in blocks))
        return
    if mode == "portraits":
        blocks = [dog(10, 10, 1, 3, 0, 1, wag), dog(12, 12, 3, 3, 1, 1, wag), dog(14, 14, 5, 4, 2, 2, wag)]
    elif mode == "artwork":
        blocks = [hatchling(), baby(wag=wag), dog(9, 8, 0, 1, 0, wag=wag)]
        # Compact frames for levels 4-9: 30x13, 32x14, 34x15 and 34x16.
        blocks += [dog(F + 9, 8, F, B, 0, wag=wag) for F, B in ((0, 2), (1, 2), (1, 3), (2, 3), (2, 4), (3, 3))]
    else:
        raise SystemExit(__doc__)
    print("\n=====\n".join("\n".join(b) for b in blocks))


if __name__ == "__main__":
    main()
