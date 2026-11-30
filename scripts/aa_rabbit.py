#!/usr/bin/env python3
r"""Generate the AA-style rabbit on an exact terminal-cell canvas.

    python3 scripts/aa_rabbit.py portraits   # detailed portraits, levels 4-9
    python3 scripts/aa_rabbit.py artwork     # petArtwork: levels 1-3, compact 4-9

Blocks are separated by "=====". Preview them with scripts/aa_preview.py.
Slots: {b} brow, {e} eye, {m} mouth, {c} care contact, {p} paw, {t} cotton
tail (o), {a} tip of the upright left ear (\\ at rest, / when it flicks).
The right ear is lopped and hangs along the cheek.
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from aa_cat import Canvas  # noqa: E402


def head(k, H, W, E):
    """Two long ears of E rows on a round, chubby face with whiskers beside
    the mouth. W must be odd. Returns (mid, first row below the face)."""
    mid = H + W // 2
    # Left ear stands up from the crown: narrow, rounded tip that leans
    # back, widening about halfway down to a broader base. Each edge moves
    # at most one column per row. (left, right) offsets from the tip down.
    base = H + 1
    shape = [(-2, 0), (-1, 1), (-1, 2)] if E >= 4 else [(-1, 1), (-1, 2), (0, 3)][-E:] if E >= 2 else [(0, 2)]
    shape = shape + [(0, 3)] * (E - len(shape))
    k.put(0, base + shape[0][0] + 1, "_")
    for r in range(1, E + 1):
        lo, ro = shape[r - 1]
        nl, nr = shape[r] if r < E else (lo, ro)
        if r == 1:
            k.put(r, base + lo, "/")
            k.put(r, base + ro, "{a}")
            continue
        k.put(r, base + lo, "\\" if lo < nl else "|")
        k.put(r, base + ro, "\\" if ro < nr else "/" if ro > nr else "|")
    # Right ear is lopped: rooted on the crown, it folds over and drapes
    # down along the cheek as a heavy flap with two edges all the way.
    root = H + W - 1
    k.fill(E, root, root + 3, "_", "_")
    k.put(E + 1, root + 2, "\\")
    k.put(E + 1, root + 4, "\\")
    k.put(E + 2, root + 3, "\\")
    k.put(E + 2, root + 5, "\\")
    k.put(E + 3, root + 4, "|")
    k.put(E + 3, root + 6, "|")
    k.put(E + 4, root + 4, "|")
    k.put(E + 4, root + 6, "|")
    k.put(E + 5, root + 4, "(_)")
    r = E + 1
    k.put(r, H, "／")
    k.fill(r, H + 2, H + W - 1, "￣", "-")
    k.put(r, H + W - 1, "＼")
    d = W // 2 - 1
    for row, slot in ((r + 1, "{b}"), (r + 2, "{e}")):
        k.put(row, H - 1, "(")
        k.put(row, mid - d, slot)
        k.put(row, mid + d, slot)
        k.put(row, H + W + 1, ")")
    k.put(r + 3, H - 1, "(")
    k.put(r + 3, mid - 3, "ミ")
    k.put(r + 3, mid, "{m}")
    k.put(r + 3, mid + 2, "彡")
    k.put(r + 3, H + W + 1, ")")
    k.put(r + 4, H, "ヽ")
    k.fill(r + 4, H + 2, H + W - 1)
    k.put(r + 4, H + W - 1, "ノ")
    return mid, r + 5


def rabbit(H, W, E, F, B, grow_row=None):
    """Sitting rabbit. H: head left col, W: head width, E: ear rows,
    F: back rows, B: body rows below the front paws."""
    k = Canvas()
    mid, r = head(k, H, W, E)
    front = H + W - 1
    back = H - 1
    for _ in range(F):  # rounded back curving out behind the head
        k.put(r, back, "/")
        k.put(r, front, "|")
        back -= 2
        r += 1
    # Small front paws held against the chest.
    k.put(r, back, "/")
    k.put(r, front - 4, "{c}")
    k.put(r, front - 3, "(")
    k.put(r, front - 2, "{p}")
    k.put(r, front - 1, ")")
    k.put(r, front + 1, "|")
    r += 1
    grow_at = None
    for i in range(B):
        if i == grow_row:
            grow_at = r
        k.put(r, back - 1, "(")
        k.put(r, front + 1, "|")
        r += 1
    # Cotton tail at the back, a big hind foot in front.
    k.put(r, back - 2, "{t}")
    k.put(r, back, "\\")
    k.put(r, front - 4, "(")
    k.put(r, front - 3, "{p}")
    k.put(r, front - 2, ")")
    k.put(r, front + 1, "/")
    r += 1
    k.put(r, back + 1, "'")
    k.fill(r, back + 2, front - 4, "_", "_")
    k.put(r, front - 4, "(")
    k.fill(r, front - 3, front + 3, "_", "_")
    k.put(r, front + 3, ")")
    out = k.lines()
    if grow_at is not None:
        out.insert(grow_at + 1, "{grow}")
    return out


def hatchling(H=3, W=9, E=1):
    """Bunny with short new ears peeking out of the broken shell."""
    k = Canvas()
    mid, r = head(k, H, W, E)
    left, right = H - 3, H + W + 5
    c = left
    while c < right:  # jagged rim of the broken shell
        c = k.put(r, c, "/" if (c - left) % 2 == 0 else "\\")
    k.put(r, right, "/")
    k.put(r + 1, left, "|")
    k.put(r + 1, mid - 3, "{p}")
    k.put(r + 1, mid, "{c}")
    k.put(r + 1, mid + 3, "{p}")
    k.put(r + 1, right, "|")
    k.put(r + 2, left + 1, "\\")
    k.fill(r + 2, left + 2, right - 1, "_", "_")
    k.put(r + 2, right - 1, "/")
    return k.lines()


def baby(H=7, W=9, E=2):
    """Round bunny: big head, soft little body, cotton tail beside it."""
    k = Canvas()
    mid, r = head(k, H, W, E)
    k.put(r, H - 1, "/")
    k.put(r, mid, "{c}")
    k.put(r, H + W + 1, "\\")
    k.put(r + 1, H - 3, "{t}(")
    k.put(r + 1, H + W + 2, ")")
    k.put(r + 2, H - 1, "\\")
    k.put(r + 2, mid - 3, "(")
    k.put(r + 2, mid - 2, "{p}")
    k.put(r + 2, mid - 1, ")")
    k.put(r + 2, mid + 1, "(")
    k.put(r + 2, mid + 2, "{p}")
    k.put(r + 2, mid + 3, ")")
    k.put(r + 2, H + W + 1, "/")
    return k.lines()


def main():
    mode = sys.argv[1] if len(sys.argv) > 1 else "portraits"
    if mode == "portraits":
        blocks = [rabbit(12, 9, 4, 2, 3, 1), rabbit(14, 11, 5, 3, 3, 1), rabbit(16, 13, 6, 4, 4, 2)]
    elif mode == "artwork":
        blocks = [hatchling(), baby(), rabbit(10, 9, 2, 0, 1)]
        # Compact frames for levels 4-9: 30x13, 32x14, 34x15 and 34x16.
        blocks += [rabbit(10 + 2 * F, 9, E, F, B) for E, F, B in ((2, 0, 1), (2, 1, 1), (2, 1, 2), (3, 1, 2), (3, 2, 2), (3, 1, 3))]
    else:
        raise SystemExit(__doc__)
    print("\n=====\n".join("\n".join(b) for b in blocks))


if __name__ == "__main__":
    main()
