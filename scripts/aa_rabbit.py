#!/usr/bin/env python3
r"""Generate the AA-style rabbit on an exact terminal-cell canvas.

    python3 scripts/aa_rabbit.py portraits   # detailed portraits, levels 4-9
    python3 scripts/aa_rabbit.py artwork     # petArtwork: levels 1-3, compact 4-9
    python3 scripts/aa_rabbit.py portraits flick   # the same with the ear flicked

Blocks are separated by "=====". Preview them with scripts/aa_preview.py.

Slots: {b} brow, {e} eye, {m} mouth, {c} care contact, {p} paw, {t} cotton
tail (o). The upright left ear flicks by swapping in the "flick" drawings,
in which everything above its bend sits one column further left. The right
ear is lopped and hangs along the cheek.
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from aa_cat import Canvas  # noqa: E402

FLICK = False  # draw the upright ear bent further at its knee


def head(k, H, W, E, laid=False):
    """Two long ears of E rows on a round, chubby face with whiskers beside
    the mouth. W must be odd. laid: asleep, the upright ear lies flat back
    over the body (E is then 1). Returns (mid, first row below the face)."""
    mid = H + W // 2
    # Left ear: straight from the crown up to a bend, then leaning left
    # (rows of equal width) to a narrow rounded tip. When it flicks (FLICK)
    # the ear bends further as one piece: the row at the bend keeps its gentle
    # lean, the row above leans twice as much (the long ＼) and the tip swings
    # furthest, so the curve grows gradually instead of breaking in two.
    base = H + 1
    if E >= 4:
        rest, flick = [(-2, 0), (-2, 1), (-1, 2)], [(-4, -2), (-3, 0), (-1, 2)]
    elif E == 3:
        rest, flick = [(-1, 1), (-1, 2)], [(-2, 0), (-1, 2)]
    elif E == 2:
        # Young ears: a rounded tip over one leaning row that meets the crown.
        rest, flick = [(-1, 1), (-1, 2)], [(-2, 0), (-1, 2)]
    else:
        rest, flick = [], []
    upper = flick if FLICK else rest
    shape = upper + [(0, 3) if E >= 3 else (0, 2)] * (E - len(upper))
    if laid:
        # The ear lies back from the crown along the back, tip (＜) behind.
        tip = H - (W + 1) // 2 - 2
        k.fill(0, tip + 2, base + 3)
        k.put(1, tip, "＜")
        k.fill(1, tip + 2, base + 3)
        shape = []
    else:
        k.put(0, base + shape[0][0] + 1, "_")
    for r in range(1, E + 1 if shape else 1):
        lo, ro = shape[r - 1]
        # A two-row ear still leans into its root on the crown.
        nl, nr = shape[r] if r < E else ((0, 3) if E == 2 else (lo, ro))
        if r == 1:
            k.put(r, base + lo, "/")
            k.put(r, base + ro, "\\")
            continue
        for col, nxt in ((lo, nl), (ro, nr)):
            if nxt - col >= 2:
                k.put(r, base + col, "＼")
            else:
                k.put(r, base + col, "\\" if nxt > col else "|")
    # Right ear is lopped: rooted on the crown, it folds over and drapes
    # down along the cheek as a heavy flap with two edges all the way.
    root = H + W - 1
    k.fill(E, root, root + 3, "_", "_")
    k.put(E + 1, root + 2, "\\")
    k.put(E + 1, root + 4, "\\")
    k.put(E + 2, root + 3, "\\")
    k.put(E + 2, root + 5, "\\")
    k.put(E + 3, root + 3, "|")
    k.put(E + 3, root + 5, "|")
    k.put(E + 4, root + 3, "|")
    k.put(E + 4, root + 5, "|")
    k.put(E + 5, root + 3, "(_)")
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


def sleeping(L, W=9, inhale=False):
    """Asleep as a round bun: the upright ear lies flat back over the body,
    the lopped ear still hangs along the cheek, a front paw is tucked under
    the chin and the cotton tail sits at the back. L: body length behind
    the head. Breathing in swells the flank a cell."""
    k = Canvas()
    H = L + 4                     # head's left column
    E = 1
    mid, r = head(k, H, W, E, laid=True)
    b = 1 if inhale else 0
    left = H - L - 1              # rump
    k.put(2, left + 1 - b, "／")
    for row in (3, 4, 5):
        k.put(row, left - b, "(")
    k.put(4, (left + H) // 2, "{c}")
    k.put(5, left - 2 - b, "{t}")
    chin = r - 1                  # the belly runs into the chin line
    k.put(chin, left + 1 - b, "＼")
    k.fill(chin, left + 3 - b, H - 3)
    k.put(chin, H - 3, "({p})")
    return k.lines()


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
    global FLICK
    mode = sys.argv[1] if len(sys.argv) > 1 else "portraits"
    pose = sys.argv[2] if len(sys.argv) > 2 else ""
    if pose and pose not in ("flick", "sleep", "inhale"):
        raise SystemExit(f"unknown pose {pose}")
    FLICK = pose == "flick"
    if pose in ("sleep", "inhale"):
        breath = pose == "inhale"
        if mode == "portraits":
            blocks = [sleeping(9, 9, breath), sleeping(11, 11, breath), sleeping(13, 13, breath)]
        elif mode == "artwork":
            # The hatchling sleeps in its shell; then baby, toddler and the
            # compact forms for levels 4-9.
            blocks = [hatchling(), sleeping(6, 9, breath), sleeping(7, 9, breath)]
            blocks += [sleeping(L, 9, breath) for L in (7, 8, 8, 9, 9, 10)]
        else:
            raise SystemExit(__doc__)
        print("\n=====\n".join("\n".join(b) for b in blocks))
        return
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
