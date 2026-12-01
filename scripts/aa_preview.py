#!/usr/bin/env python3
"""Render art blocks on a strict terminal-cell grid for design review.

Blocks are separated by a line "=====". Wide (W/F) glyphs take two cells, so
the PNG shows exactly how a terminal lays the art out. Slots are filled with
neutral values; "{grow}" lines are dropped.

    python3 scripts/aa_preview.py blocks.txt out.png [--font path]
"""
import argparse
import os
import unicodedata
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

DEFAULT_FONTS = [os.environ.get("ASCIIANIMAL_CJK_FONT", ""), str(Path.home() / ".cache/asciianimal-dev/NotoSansMonoCJKjp-Regular.otf"), "/usr/share/fonts/noto-cjk/NotoSansCJK-Regular.ttc"]
SLOTS = {"{b}": " ", "{e}": "●", "{m}": "ω", "{c}": " ", "{p}": "_", "{t}": ")", "{a}": ")"}


def cells(c):
    return 2 if unicodedata.east_asian_width(c) in "WF" else 1


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--font")
    args = parser.parse_args()
    path = args.font or next((p for p in DEFAULT_FONTS if p and Path(p).exists()), None)
    if not path:
        raise SystemExit("No CJK font found; pass --font or set ASCIIANIMAL_CJK_FONT.")
    size = 18
    face = ImageFont.truetype(path, size)
    cw, ch = size // 2 + 1, size + 4
    blocks = []
    for block in args.source.read_text().split("=====\n"):
        lines = []
        for line in block.strip("\n").split("\n"):
            if line == "{grow}":
                continue
            for slot, value in SLOTS.items():
                line = line.replace(slot, value)
            lines.append(line)
        blocks.append(lines)
    cols = max(sum(cells(c) for c in line) for block in blocks for line in block) + 2
    rows = max(len(block) for block in blocks) + 1
    image = Image.new("RGB", (cols * cw * len(blocks), rows * ch), "#f4f1ea")
    draw = ImageDraw.Draw(image)
    for index, block in enumerate(blocks):
        x0 = index * cols * cw
        draw.line([(x0, 0), (x0, image.height)], fill="#ccc")
        for y, line in enumerate(block):
            x = 0
            for c in line:
                if c != " ":
                    draw.text((x0 + (x + 1) * cw, y * ch + 2), c, font=face, fill="#111")
                x += cells(c)
    image.save(args.output)


if __name__ == "__main__":
    main()
