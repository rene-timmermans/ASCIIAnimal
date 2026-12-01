#!/usr/bin/env python3
"""Render the asciianimal application icon.

The icon follows the family look of PixelPickle and SoundSausage: a 256x256
rounded square with transparent corners, a radial purple gradient that is
lightest at the top left, and a cheerful mascot with a soft shadow. Here the
mascot is the happy AA-style cat itself, drawn from the game's own glyphs on
a strict terminal-cell grid.

    python3 scripts/make_icon.py [--variant baby|sitting] [--out DIR]

Writes asciianimal-<size>.png for 16, 32, 48, 64, 128 and 256 pixels.
Needs Pillow, DejaVu Sans Mono Bold and Noto Sans Mono CJK Bold (pass
--cjk-font or set ASCIIANIMAL_CJK_BOLD_FONT).
"""
import argparse
import math
import os
import re
import subprocess
import sys
import unicodedata
from pathlib import Path

from PIL import Image, ImageDraw, ImageFilter, ImageFont

ROOT = Path(__file__).resolve().parent.parent
SIZES = (16, 32, 48, 64, 128, 256)
LIGHT, DARK = (190, 70, 225), (63, 5, 105)   # family gradient, top left to bottom right
GLYPH, OUTLINE = (255, 214, 102), (40, 0, 70)
HAPPY = {"{b}": "^", "{e}": "⋂", "{m}": "ᴗ", "{c}": " ", "{p}": "_", "{t}": ")", "{a}": ")"}


def mascot(variant):
    mode, index = ("artwork", 1) if variant == "baby" else ("artwork", 3)
    out = subprocess.run([sys.executable, str(ROOT / "scripts/aa_cat.py"), mode], capture_output=True, text=True, check=True).stdout
    block = out.split("=====\n")[index].strip("\n").split("\n")
    rows = []
    for line in block:
        for slot, value in HAPPY.items():
            line = line.replace(slot, value)
        rows.append(line.rstrip())
    margin = min(len(r) - len(r.lstrip(" ")) for r in rows if r.strip())
    return [r[margin:] for r in rows]


def cells(c):
    return 2 if unicodedata.east_asian_width(c) in "WF" else 1


def background(size):
    img = Image.new("RGBA", (size, size))
    px = img.load()
    for y in range(size):
        for x in range(size):
            t = min(1.0, math.hypot(x / size, y / size) / math.sqrt(2) * 1.35)
            px[x, y] = tuple(round(a + (b - a) * t) for a, b in zip(LIGHT, DARK)) + (255,)
    mask = Image.new("L", (size, size), 0)
    ImageDraw.Draw(mask).rounded_rectangle([0, 0, size - 1, size - 1], radius=round(size * 0.19), fill=255)
    img.putalpha(mask)
    return img


def render(variant, narrow_path, wide_path, size=256, scale=4, bold=1.0):
    """bold thickens the strokes for small sizes, where thin lines vanish."""
    big = size * scale
    rows = mascot(variant)
    cols = max(sum(cells(c) for c in r) for r in rows)
    cw = min(big * 0.86 / cols, big * 0.80 / (len(rows) * 2.1))
    ch = cw * 2.1
    font_px = round(cw * 2)
    narrow = ImageFont.truetype(narrow_path, font_px)
    wide = ImageFont.truetype(wide_path, font_px)
    art = Image.new("RGBA", (big, big))
    draw = ImageDraw.Draw(art)
    x0 = (big - cols * cw) / 2
    y0 = (big - len(rows) * ch) / 2 - ch * 0.15
    for y, row in enumerate(rows):
        x = 0
        for c in row:
            if c != " ":
                # Half-width katakana (ﾉ) are missing from DejaVu: use the CJK face.
                face = wide if unicodedata.east_asian_width(c) in "WFH" else narrow
                pos = (x0 + x * cw, y0 + y * ch)
                # A dark outline first, then the glyph thickened with its own
                # colour, so the strokes hold up next to the other mascots.
                draw.text(pos, c, font=face, fill=OUTLINE + (255,), stroke_width=round(font_px * 0.22 * bold), stroke_fill=OUTLINE + (255,))
                draw.text(pos, c, font=face, fill=GLYPH + (255,), stroke_width=round(font_px * 0.10 * bold), stroke_fill=GLYPH + (255,))
            x += cells(c)
    # Centre what is actually drawn (the tail sticks out to one side, so the
    # character grid is not the visual centre), leaving a little room below
    # for the shadow.
    left, top, right, bottom = art.getbbox()
    dx = round(big / 2 - (left + right) / 2)
    dy = round(big / 2 - (top + bottom) / 2 - big * 0.02)
    centred = Image.new("RGBA", (big, big))
    centred.alpha_composite(art, (dx, dy))
    bottom += dy
    # Soft shadow under the mascot, like the other icons.
    shadow = Image.new("RGBA", (big, big))
    half = (right - left) * 0.42
    ImageDraw.Draw(shadow).ellipse([big / 2 - half, bottom - ch * 0.25, big / 2 + half, bottom + ch * 0.35], fill=(20, 0, 40, 110))
    shadow = shadow.filter(ImageFilter.GaussianBlur(big * 0.02))
    icon = background(big)
    icon.alpha_composite(shadow)
    icon.alpha_composite(centred)
    icon = icon.resize((size, size), Image.Resampling.LANCZOS)
    return icon


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--variant", choices=["baby", "sitting"], default="sitting")
    parser.add_argument("--out", type=Path, default=ROOT / "packaging/icons")
    parser.add_argument("--font", default="/usr/share/fonts/TTF/DejaVuSansMono-Bold.ttf")
    parser.add_argument("--cjk-font", default=os.environ.get("ASCIIANIMAL_CJK_BOLD_FONT", str(Path.home() / ".cache/asciianimal-dev/NotoSansMonoCJKjp-Bold.otf")))
    args = parser.parse_args()
    args.out.mkdir(parents=True, exist_ok=True)
    master = render(args.variant, args.font, args.cjk_font, 256)
    for size in SIZES:
        # Small icons get progressively bolder strokes so the cat stays legible.
        bold = {48: 1.4, 32: 1.8, 16: 2.2}.get(size, 1.0)
        img = master if size == 256 else render(args.variant, args.font, args.cjk_font, size, bold=bold)
        img.save(args.out / f"asciianimal-{size}.png", optimize=True)


if __name__ == "__main__":
    main()
