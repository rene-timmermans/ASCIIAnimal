#!/usr/bin/env python3
r"""Generate the AA-style Tux penguin on an exact terminal-cell canvas.

    python3 scripts/aa_penguin.py portraits   # detailed portraits, levels 4-9
    python3 scripts/aa_penguin.py artwork     # petArtwork: levels 1-3, compact 4-9

Tux, the chubby Linux penguin: a pear-shaped body with a white belly, white
patches around the eyes, a <beak> holding the mouth, flippers at the sides
and big flat feet.
Slots: {b} brow, {e} eye, {m} mouth, {c} care contact, {p} flipper tip.
Poses "flap" (flippers held out) and "flapup" (raised) give the whole
flipper beat; "sleep" and "inhale" sit hunched up asleep.
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from aa_cat import Canvas  # noqa: E402


MIRROR = {"/": "\\", "\\": "/", "(": ")", ")": "(", "／": "＼", "＼": "／", "ヽ": "ノ", "ノ": "ヽ", "<": ">", ">": "<"}


def tux(X, W, rows, grow_row=None, shell=False, asleep=False, flap=0):
    """X: left column of the head, W: head width (even), rows: belly rows.
    flap: 0 flippers hang down, 1 held straight out, 2 raised (a flap
    runs through all three). Everything is mirrored exactly around the
    middle column."""
    k = Canvas()
    mid = X + W // 2

    def pair(r, c, glyph):
        """Put glyph at column c and its mirror image on the other side."""
        k.put(r, c, glyph)
        wide = glyph in "／＼ヽノ"
        k.put(r, 2 * mid - c - (1 if wide else 0), MIRROR.get(glyph, glyph))

    def span(r, c0, fill="＿", narrow="_"):
        """Fill the row symmetrically from c0 to its mirror image; any
        narrow filler sits in the centre so both halves match."""
        half = mid - c0
        k.fill(r, c0, c0 + half - half % 2, fill, narrow)
        k.put(r, mid - half % 2, narrow * (1 + 2 * (half % 2)))
        k.fill(r, mid + 1 + half % 2, 2 * mid - c0 + 1, fill, narrow)

    d = W // 2 - 3
    span(0, X + 3)
    pair(1, X + 1, "／")
    pair(1, mid - d, "{b}")
    pair(2, X, "|")
    pair(2, mid - d - 1, "(")
    pair(2, mid - d, "{e}")
    pair(2, mid - d + 1, ")")
    pair(3, X, "|")
    k.put(3, mid - 1, "<{m}>")
    if shell:
        left = X - 3
        for c in range(left, mid):  # jagged rim of the broken shell
            pair(4, c, "/" if (c - left) % 2 == 0 else "\\")
        # Mirroring cannot keep the zigzag going through the centre, so the
        # middle becomes a peak or a dip.
        k.put(4, mid, "^" if (mid - 1 - left) % 2 == 0 else "v")
        pair(5, left, "|")
        pair(5, mid - 3, "{p}")
        k.put(5, mid, "{c}")
        pair(6, left + 1, "\\")
        span(6, left + 2, "_")
        return k.lines()
    # The body widens below the head; the white belly starts under the beak.
    bw = W // 2 - 2
    pair(4, X - 1, "/")
    pair(4, mid - bw, "／")
    span(4, mid - bw + 2, "￣", "-")
    if asleep:
        # Hunched up asleep: the flippers fold against the sides.
        for row in (6, 7):
            if row < 5 + rows - 1:
                pair(row, X, ")")
    elif flap == 1:
        # Held straight out from the shoulders.
        pair(5, X - 4, "{p}")
        pair(5, X - 3, "-")
        pair(5, X - 2, "-")
    elif flap == 2:
        # Raised: the whole flipper points up from the shoulder.
        pair(4, X - 4, "{p}")
        pair(4, X - 3, "\\")
        pair(5, X - 2, "\\")
    else:
        # Flippers hang from the shoulders, their tips {p} out to the sides.
        pair(5, X - 3, "/")
        pair(6, X - 4, "{p}")
        pair(6, X - 3, "/")
    grow_at = None
    for i in range(rows):
        row = 5 + i
        if i == grow_row:
            grow_at = row
        bulge = 0 < i < rows - 1
        pair(row, X - (2 if bulge else 1), "(" if bulge else "/" if i == 0 else "|")
        pair(row, mid - bw - (1 if bulge else 0), "(")
        if i == rows // 2:
            k.put(row, mid, "{c}")
    r = 5 + rows
    pair(r, X - 1, "\\")
    pair(r, mid - bw, "＼")
    span(r, mid - bw + 2)
    r += 1
    pair(r, X, "＼")
    span(r, X + 2)
    r += 1
    if asleep:  # sitting on the feet
        return k.lines()
    # Big flat feet.
    k.put(r, mid - 6, "(＿＿)")
    k.put(r, mid + 1, "(＿＿)")
    out = k.lines()
    if grow_at is not None:
        out.insert(grow_at + 1, "{grow}")
    return out


def main():
    mode = sys.argv[1] if len(sys.argv) > 1 else "portraits"
    pose = sys.argv[2] if len(sys.argv) > 2 else ""
    if pose and pose not in ("sleep", "inhale", "flap", "flapup"):
        raise SystemExit(f"unknown pose {pose}")
    flap = {"flap": 1, "flapup": 2}.get(pose, 0)
    if pose and not flap:
        # Asleep Tux sits hunched on his feet: a shorter belly, flippers
        # folded; breathing in swells the belly a row.
        up = 1 if pose == "inhale" else 0
        if mode == "portraits":
            blocks = [tux(10, 14, 3 + up, asleep=True), tux(12, 16, 4 + up, asleep=True), tux(14, 18, 6 + up, asleep=True)]
        elif mode == "artwork":
            blocks = [tux(3, 12, 0, shell=True), tux(4, 12, 1 + up, asleep=True), tux(4, 12, 2 + up, asleep=True)]
            blocks += [tux(4, W, rows + up, asleep=True) for W, rows in ((12, 2), (14, 2), (14, 3), (14, 4), (16, 4), (16, 5))]
        else:
            raise SystemExit(__doc__)
        print("\n=====\n".join("\n".join(b) for b in blocks))
        return
    if mode == "portraits":
        blocks = [tux(10, 14, 5, 2, flap=flap), tux(12, 16, 6, 3, flap=flap), tux(14, 18, 8, flap=flap)]
    elif mode == "artwork":
        blocks = [tux(3, 12, 0, shell=True), tux(4, 12, 3, flap=flap), tux(4, 12, 4, flap=flap)]
        # Compact frames for levels 4-9: 30x13, 32x14, 34x15 and 34x16.
        blocks += [tux(4, W, rows, flap=flap) for W, rows in ((12, 4), (14, 4), (14, 5), (14, 6), (16, 6), (16, 7))]
    else:
        raise SystemExit(__doc__)
    print("\n=====\n".join("\n".join(b) for b in blocks))


if __name__ == "__main__":
    main()
