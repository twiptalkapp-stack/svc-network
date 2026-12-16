#!/usr/bin/env python3
"""Render SVC brand rasters from the canonical SVG sources.

Requires cairosvg and Pillow:

    python3 -m pip install cairosvg pillow

Run from anywhere:

    python3 scripts/brand/render-assets.py
"""

from pathlib import Path

import cairosvg
from PIL import Image

ROOT = Path(__file__).resolve().parents[2]
BRAND = ROOT / "assets" / "brand"
PNG = BRAND / "png"


def render(src: Path, dest: Path, width: int, height: int | None = None, color: str | None = None) -> None:
    data = src.read_text(encoding="utf-8")
    if color:
        data = data.replace("currentColor", color)
    dest.parent.mkdir(parents=True, exist_ok=True)
    cairosvg.svg2png(
        bytestring=data.encode("utf-8"),
        write_to=str(dest),
        output_width=width,
        output_height=height or width,
    )


def main() -> None:
    for size in (16, 24, 32, 48):
        render(BRAND / "svc-favicon.svg", PNG / f"favicon-{size}.png", size)

    for size in (180, 192, 512):
        render(BRAND / "svc-app-icon.svg", PNG / f"app-icon-{size}.png", size)

    render(BRAND / "svc-app-icon-maskable.svg", PNG / "app-icon-maskable-512.png", 512)

    render(BRAND / "svc-emblem.svg", PNG / "emblem-512.png", 512)
    render(BRAND / "svc-emblem-on-dark.svg", PNG / "emblem-on-dark-512.png", 512)
    render(BRAND / "svc-emblem-on-light.svg", PNG / "emblem-on-light-512.png", 512)
    render(
        BRAND / "svc-emblem-monochrome.svg",
        PNG / "emblem-monochrome-navy-512.png",
        512,
        color="#101B35",
    )
    render(
        BRAND / "svc-emblem-monochrome.svg",
        PNG / "emblem-monochrome-white-512.png",
        512,
        color="#F4F8FF",
    )

    render(BRAND / "svc-lockup-on-light.svg", PNG / "lockup-on-light-1200.png", 1200, 320)
    render(BRAND / "svc-lockup-on-dark.svg", PNG / "lockup-on-dark-1200.png", 1200, 320)
    render(
        BRAND / "svc-lockup-monochrome.svg",
        PNG / "lockup-monochrome-navy-1200.png",
        1200,
        320,
        color="#101B35",
    )

    ico_src = PNG / ".favicon-256.png"
    render(BRAND / "svc-favicon.svg", ico_src, 256)
    with Image.open(ico_src) as image:
        image.save(
            BRAND / "favicon.ico",
            format="ICO",
            sizes=[(16, 16), (24, 24), (32, 32), (48, 48)],
        )
    ico_src.unlink()

    print(f"rendered SVC brand rasters in {PNG}")


if __name__ == "__main__":
    main()
