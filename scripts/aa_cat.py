# Parametric AA-style sitting cat on an exact terminal-cell canvas.
import sys, unicodedata, re
TOK = re.compile(r"\{[a-z]\}|.")
def cw(t): return 1 if len(t) > 1 else (2 if unicodedata.east_asian_width(t) in "WF" else 1)
class Canvas:
    def __init__(s): s.cells = {}
    def put(s, r, c, text):
        for t in TOK.findall(text):
            w = cw(t)
            for i in range(w):
                assert (r, c + i) not in s.cells, (r, c, text)
            s.cells[(r, c)] = t
            for i in range(1, w): s.cells[(r, c + i)] = ""
            c += w
        return c
    def fill(s, r, c0, c1, wide="＿", narrow="_"):
        c = c0
        while c + 1 < c1: c = s.put(r, c, wide)
        while c < c1: c = s.put(r, c, narrow)
    def lines(s):
        rows = max(r for r, _ in s.cells) + 1
        out = []
        for r in range(rows):
            cols = [c for rr, c in s.cells if rr == r]
            line = "".join(s.cells.get((r, c), " ") for c in range(max(cols) + 1)) if cols else ""
            out.append(line.rstrip())
        return out

def cat(H, W, F, B, ls, grow_row):
    """H: head left col, W: head width, F: chest rows, B: leg rows, ls: leg spacing."""
    k = Canvas(); r = 0
    k.fill(0, H + 2, H + W - 2)
    k.put(1, H, "／＞"); k.put(1, H + W - 1, "フ")
    mid = H + W // 2                          # mouth sits exactly between the eyes
    d = W // 2 - 2
    for row, slot in ((2, "{b}"), (3, "{e}")):
        k.put(row, H, "|"); k.put(row, mid - d, slot); k.put(row, mid + d, slot); k.put(row, H + W, "|")
    k.put(4, H - 2, "ミヽ")                    # whiskers on both cheeks, rounded chin
    k.fill(4, H + 2, mid); k.put(4, mid, "{m}")
    c = mid + 1
    while (H + W - 1 - c) % 2: c = k.put(4, c, "_")
    k.fill(4, c, H + W - 1); k.put(4, H + W - 1, "ノ彡")
    front = H + W
    back = H - 1
    r = 5
    for i in range(F):                       # chest: back slopes away, front drops
        k.put(r, back, "/"); k.put(r, front, "|"); back -= 1; r += 1
    last = front - 1
    legs = [last - 2 * ls, last - ls, last]
    k.put(r, back, "/"); k.put(r, legs[0] - 1, "ヽ"); k.put(r, last - 1, "ﾉ"); back -= 1; r += 1
    k.put(r, back, "/"); k.put(r, legs[0] - 1, "{c}"); k.put(r, legs[0], "\\"); k.put(r, last, "/"); r += 1
    back -= 1
    grow_at = None
    for i in range(B):
        if i == grow_row: grow_at = r
        k.put(r, back, "|")
        for x in legs: k.put(r, x, "|")
        r += 1
    # tail curls round the front; hind paw, then the two front paws
    k.put(r, back - 4, "／￣"); k.put(r, back, "|")
    for x in legs: k.put(r, x, "|")
    r += 1
    k.put(r, back - 4, "|"); c = k.put(r, back - 2, "(￣ヽ")
    k.fill(r, c, legs[0]); k.put(r, legs[0], "{p}")
    k.fill(r, legs[0] + 1, legs[1] - 1); k.put(r, legs[1] - 1, "ヽ"); k.put(r, legs[1] + 1, "_")
    k.fill(r, legs[1] + 2, last); c = k.put(r, last, ")")
    k.fill(r, c, c + 2 + ls // 2); k.put(r, c + 2 + ls // 2, "{p})")
    r += 1
    c = k.put(r, back - 4, "＼"); k.fill(r, c, c + 4, "二", "="); k.put(r, c + 4, "つ{t}")
    out = k.lines()
    if grow_at is not None: out.insert(grow_at + 1, "{grow}")
    return out

variants = [cat(10, 8, 1, 3, 3, 1), cat(12, 10, 3, 3, 3, 1), cat(14, 12, 5, 4, 4, 2)]
print("\n=====\n".join("\n".join(v) for v in variants))
