#!/usr/bin/env python3
r"""Generate the AA-style guinea pig on an exact terminal-cell canvas.

    python3 scripts/aa_guinea_pig.py portraits   # detailed portraits, levels 4-9
    python3 scripts/aa_guinea_pig.py artwork     # petArtwork: levels 1-3, compact 4-9

A lying "loaf" seen from the side with a big head at the front, turned
towards the viewer so both eyes show; the head grows along with the body.
Shaggy fur on the back, tiny round ⋂ ears, whiskers beside the mouth, two little
feet and no tail.
Slots: {b} brow, {e} eye, {m} mouth, {c} care contact, {p} paw.
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from aa_cat import Canvas  # noqa: E402


def guinea_pig(L, rows=0, grow_row=None, shell=False, asleep=False):
    """A round loaf with a big head at the front that grows along with the
    body (about half its length), raised a little above the back, a rounded
    front and two little feet. L: overall length, rows: extra belly rows,
    shell: still half inside the broken eggshell (hatchling), asleep: sunk
    down with the feet tucked away under the loaf."""
    k = Canvas()
    W = max(8, L // 2)           # head width, grows with the body
    W += W % 2                   # even, so the mouth sits in the middle
    bx = 4                       # where the back starts (left)
    hx = bx + L - W - 2          # head's left column
    mid = hx + W // 2
    d = min(W // 4 + 1, W // 2 - 2)  # eyes close to the snout
    # Head: rounded crown with tiny ears, slightly above the back.
    # Tiny round ears (⋂: fixed one-cell width, unlike the ambiguous ∩),
    # mirrored around the middle of the head.
    k.put(0, hx + 2, "⋂")
    n = W - 5                        # cells between the ears
    k.fill(0, hx + 3, hx + 3 + n // 2 - (n // 2) % 2)
    centre = hx + 3 + n // 2 - (n // 2) % 2
    c = k.put(0, centre, "_" * (n - 2 * (n // 2 - (n // 2) % 2)))
    k.fill(0, c, hx + W - 2)
    k.put(0, hx + W - 2, "⋂")
    k.put(1, hx, "／")
    k.put(1, mid - d, "{b}")
    k.put(1, mid + d, "{b}")
    k.put(1, hx + W, "＼")
    # Back: lower than the crown, with shaggy tufts.
    k.fill(1, bx, hx)
    k.put(2, bx - 2, "／")
    for i, c in enumerate(range(bx + 1, hx - 3, 5)):
        k.put(2 + i % 2, c, ",,,")
    k.put(2, hx - 1, "(")            # cheek: the head stands out from the back
    k.put(2, mid - d, "{e}")
    k.put(2, mid + d, "{e}")
    k.put(2, hx + W + 1, "＼")
    k.put(3, bx - 3, "/")
    k.put(3, hx - 1, "(")
    k.put(3, mid - 3, "ミ")
    k.put(3, mid, "{m}")
    k.put(3, mid + 2, "彡")
    k.put(3, hx + W + 3, ")")
    if shell:
        left, edge = bx - 4, hx + W + 4
        c = left
        while c < edge:  # jagged rim of the broken shell
            c = k.put(4, c, "/" if (c - left) % 2 == 0 else "\\")
        k.put(4, edge, "/")
        k.put(5, left, "|")
        k.put(5, bx + 1, "{p}")
        k.put(5, (bx + mid) // 2, "{c}")
        k.put(5, mid, "{p}")
        k.put(5, edge, "|")
        k.put(6, left + 1, "\\")
        k.fill(6, left + 2, edge - 1, "_", "_")
        k.put(6, edge - 1, "/")
        return k.lines()
    r = 4
    k.put(r, bx - 4, "(")
    k.put(r, (bx + hx) // 2, "{c}")
    k.put(r, hx + W + 3, ")")
    r += 1
    grow_at = None
    for i in range(rows):
        if i == grow_row:
            grow_at = r
        k.put(r, bx - 4, "(")
        k.put(r, hx + W + 3, ")")
        r += 1
    k.put(r, bx - 3, "＼")
    k.fill(r, bx - 1, hx + W + 1)
    k.put(r, hx + W + 1, "ノ")
    r += 1
    if asleep:  # the feet are tucked away under the loaf
        return k.lines()
    # Two little feet: one under the rump, one under the head.
    for x in (bx, mid - 1):
        k.put(r, x, "(")
        k.put(r, x + 1, "{p}")
        k.put(r, x + 2, ")")
    out = k.lines()
    if grow_at is not None:
        out.insert(grow_at + 1, "{grow}")
    return out


def main():
    mode = sys.argv[1] if len(sys.argv) > 1 else "portraits"
    pose = sys.argv[2] if len(sys.argv) > 2 else ""
    if pose and pose not in ("sleep", "inhale"):
        raise SystemExit(f"unknown pose {pose}")
    if pose:
        # Asleep the loaf sinks down (one belly row less than awake, no feet);
        # breathing in adds the row back, so the back rises and falls.
        up = 1 if pose == "inhale" else 0
        if mode == "portraits":
            blocks = [guinea_pig(26, 0 + up, asleep=True), guinea_pig(32, 2 + up, asleep=True), guinea_pig(38, 5 + up, asleep=True)]
        elif mode == "artwork":
            blocks = [guinea_pig(13, shell=True), guinea_pig(15, up, asleep=True), guinea_pig(17, up, asleep=True)]
            blocks += [guinea_pig(L, rows + up, asleep=True) for L, rows in ((19, 0), (21, 0), (23, 0), (24, 1), (24, 2), (24, 3))]
        else:
            raise SystemExit(__doc__)
        print("\n=====\n".join("\n".join(b) for b in blocks))
        return
    if mode == "portraits":
        blocks = [guinea_pig(26, 1, 0), guinea_pig(32, 3, 1), guinea_pig(38, 6)]
    elif mode == "artwork":
        blocks = [guinea_pig(13, shell=True), guinea_pig(15), guinea_pig(17, 1)]
        # Compact frames for levels 4-9: 30x13, 32x14, 34x15 and 34x16. Every
        # form stays 4 cells narrower than its frame: refusing shifts the head
        # by two cells.
        blocks += [guinea_pig(L, rows) for L, rows in ((19, 1), (21, 1), (23, 1), (24, 2), (24, 3), (24, 4))]
    else:
        raise SystemExit(__doc__)
    print("\n=====\n".join("\n".join(b) for b in blocks))


if __name__ == "__main__":
    main()
