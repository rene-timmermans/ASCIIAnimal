#!/usr/bin/env python3
r"""Generate the AA-style guinea pig on an exact terminal-cell canvas.

    python3 scripts/aa_guinea_pig.py portraits   # detailed portraits, levels 4-9
    python3 scripts/aa_guinea_pig.py artwork     # petArtwork: levels 1-3, compact 4-9

A lying "loaf" seen from the side, with the head at the front turned towards
the viewer so both eyes show. Shaggy fur on the back, tiny ｎ ears, whiskers
beside the mouth, tiny feet and no tail.
Slots: {b} brow, {e} eye, {m} mouth, {c} care contact, {p} paw.
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from aa_cat import Canvas  # noqa: E402


def guinea_pig(L, rows=0, grow_row=None, shell=False):
    """One round loaf without a neck: the face sits at the front end.
    L: overall length, rows: extra rows of belly, shell: still half inside
    the broken eggshell (hatchling)."""
    k = Canvas()
    right = L                 # front edge of the loaf
    mid = right - 8           # mouth column; eyes and whiskers around it
    top = 7                   # where the flat top of the back starts
    k.fill(0, top, mid - 4)
    k.put(0, mid - 4, "ｎ")   # tiny petal ears near the front
    k.fill(0, mid - 2, mid + 2)
    k.put(0, mid + 2, "ｎ")
    k.fill(0, mid + 4, right - 4)
    k.put(1, top - 2, "／")
    k.put(1, right - 4, "＼")
    k.put(2, top - 4, "／")
    k.put(2, right - 2, "＼")
    # Shaggy tufts along the back.
    for i, c in enumerate(range(top + 1, mid - 6, 5)):
        k.put(1 + i % 2, c, ",,,")
    k.put(1, mid - 3, "{b}")
    k.put(1, mid + 3, "{b}")
    k.put(2, mid - 3, "{e}")
    k.put(2, mid + 3, "{e}")
    k.put(3, top - 5, "/")
    k.put(3, mid - 3, "ミ")
    k.put(3, mid, "{m}")
    k.put(3, mid + 2, "彡")
    k.put(3, right, "|")
    if shell:
        left, edge = top - 7, right + 1
        c = left
        while c < edge:  # jagged rim of the broken shell
            c = k.put(4, c, "/" if (c - left) % 2 == 0 else "\\")
        k.put(4, edge, "/")
        k.put(5, left, "|")
        k.put(5, mid - 4, "{p}")
        k.put(5, (top + mid) // 2, "{c}")
        k.put(5, mid + 2, "{p}")
        k.put(5, edge, "|")
        k.put(6, left + 1, "\\")
        k.fill(6, left + 2, edge - 1, "_", "_")
        k.put(6, edge - 1, "/")
        return k.lines()
    r = 4
    k.put(r, top - 6, "(")
    k.put(r, (top + mid) // 2, "{c}")
    k.put(r, right, "|")
    r += 1
    grow_at = None
    for i in range(rows):
        if i == grow_row:
            grow_at = r
        k.put(r, top - 6, "(")
        k.put(r, right, "|")
        r += 1
    k.put(r, top - 5, "＼")
    k.fill(r, top - 3, right - 1)
    k.put(r, right - 1, "ノ")
    r += 1
    # Tiny feet: one at the back, two at the front.
    for x in (top - 2, mid - 4, mid + 1):
        k.put(r, x, "(")
        k.put(r, x + 1, "{p}")
        k.put(r, x + 2, ")")
    out = k.lines()
    if grow_at is not None:
        out.insert(grow_at + 1, "{grow}")
    return out


def main():
    mode = sys.argv[1] if len(sys.argv) > 1 else "portraits"
    if mode == "portraits":
        blocks = [guinea_pig(30, 1, 0), guinea_pig(36, 3, 1), guinea_pig(42, 6)]
    elif mode == "artwork":
        blocks = [guinea_pig(20, shell=True), guinea_pig(20), guinea_pig(23, 1)]
        # Compact frames for levels 4-9: 30x13, 32x14, 34x15 and 34x16.
        blocks += [guinea_pig(L, rows) for L, rows in ((24, 0), (26, 0), (27, 1), (28, 1), (29, 2), (30, 3))]
    else:
        raise SystemExit(__doc__)
    print("\n=====\n".join("\n".join(b) for b in blocks))


if __name__ == "__main__":
    main()
