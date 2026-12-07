#!/usr/bin/env python3
"""Resize the supplied ASCIIAnimal artwork into application icons.

    python3 scripts/make_icon.py [--source FILE] [--out DIR]

Writes asciianimal-<size>.png for 16, 32, 48, 64, 128 and 256 pixels.
Needs Pillow. The original artwork and its transparency are preserved.
"""
import argparse
from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
SIZES = (16, 32, 48, 64, 128, 256)


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--source", type=Path, default=ROOT / "packaging/icons/asciianimal-source.png")
    parser.add_argument("--out", type=Path, default=ROOT / "packaging/icons")
    args = parser.parse_args()
    with Image.open(args.source) as source:
        master = source.convert("RGBA")
    if master.width != master.height:
        parser.error("source artwork must be square")
    args.out.mkdir(parents=True, exist_ok=True)
    for size in SIZES:
        icon = master.resize((size, size), Image.Resampling.LANCZOS)
        icon.save(args.out / f"asciianimal-{size}.png", optimize=True)


if __name__ == "__main__":
    main()
