"""Makes the walnut look's pictures from numbers alone: a board of each size, a small one for signs and the two counters.

    python -m pip install numpy pillow
    python tools/looks.py

They are written to internal/ui/look/art. The other two looks are drawn by the app itself.
"""

from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw, ImageFilter

OUT = Path(__file__).resolve().parents[1] / "internal/ui/look/art"
CELLS = {(2, 2): 210, (5, 4): 294, (6, 5): 245, (7, 6): 210, (8, 7): 180}
EDGE = 30
COUNTER = 420
R_SLOT, R_COUNTER = 0.425, 0.405
QUALITY = 93


def smooth(rng, h, w, sy, sx):
    """soft noise, longer in one direction than the other"""
    small = rng.random((max(3, h // sy), max(3, w // sx)))
    im = Image.fromarray((small * 255).astype("uint8")).resize((w, h), Image.BICUBIC)
    return np.asarray(im, float) / 255


def wood(w, h, dark, light, seed, rings):
    rng = np.random.default_rng(seed)
    y = np.linspace(0, h / 420, h)[:, None]
    bend = smooth(rng, h, w, 160, 700) * 1.1 + smooth(rng, h, w, 60, 420) * 0.25
    ring = (np.sin((y + bend) * rings * 2) + 1) / 2
    fine = smooth(rng, h, w, 2, 130)
    pore = (smooth(rng, h, w, 2, 34) > 0.74) * 0.22
    broad = 0.25 * (smooth(rng, h, w, 200, 500) - 0.5)
    v = 0.25 + 0.42 * ring**1.5 + 0.42 * (fine - 0.5) - pore + broad
    v = np.clip(v, 0, 1)[..., None]
    a, b = np.array(dark, float), np.array(light, float)
    return Image.fromarray((a + (b - a) * v).astype("uint8"))


def shaded(base, shine, groove):
    """a turned counter: a raised rim, a dished middle, light from the upper left"""
    n = COUNTER
    y, x = np.mgrid[0:n, 0:n]
    far = np.hypot(x - n / 2 + 0.5, y - n / 2 + 0.5)
    inside, d = np.clip(R_COUNTER * n - far, 0, 1), far / n
    x, y = (x - n / 2) / n, (y - n / 2) / n
    slope = 1.5 * np.exp(-(((d - R_COUNTER) / 0.022) ** 2))
    slope -= 0.75 * np.exp(-(((d - 0.335) / 0.014) ** 2))
    for g in groove:
        slope += 0.95 * np.exp(-(((d - g - 0.009) / 0.008) ** 2))
        slope -= 0.95 * np.exp(-(((d - g + 0.009) / 0.008) ** 2))
    away = np.where(d > 0, d, 1)
    light = slope * -(x + 1.25 * y) / away * 0.62 + 0.10 * -(x + y) / 0.4
    out = np.asarray(base, float) * (1 + 0.55 * light[..., None])
    glint = np.exp(-(((x + 0.16) / 0.11) ** 2 + ((y + 0.2) / 0.06) ** 2)) * shine
    out = np.clip(out + 255 * glint[..., None], 0, 255)
    return Image.fromarray(np.dstack([out, inside * 255]).astype("uint8"), "RGBA")


def teal():
    n = COUNTER
    flat = np.full((n, n, 3), (10, 116, 112), float)
    grain = smooth(np.random.default_rng(4), n, n, 40, 40)[..., None] - 0.5
    return shaded(flat + 14 * grain, 0.38, (0.2,))


def cream():
    n = COUNTER
    im = shaded(wood(n, n, (214, 178, 124), (244, 220, 176), 9, 8), 0.10, ())
    d = ImageDraw.Draw(im)
    c, r = n / 2, n * 0.085
    d.ellipse([c - r, c - r, c + r, c + r], (112, 72, 34, 255))
    d.arc([c - r, c - r, c + r, c + r], 20, 200, (60, 36, 14, 255), 7)
    return im


def board(cols, rows, cell):
    """an empty board: walnut, a brass line in its darker frame, its slots"""
    k = 2  # drawn twice as large, then made smaller for smooth edges
    w, h = cols * cell + 2 * EDGE, rows * cell + 2 * EDGE
    size, c, e = (w * k, h * k), cell * k, EDGE * k
    im = wood(*size, (62, 28, 14), (136, 74, 40), 3, 7)

    def within(part):
        return [e * part, e * part, size[0] - e * part, size[1] - e * part]

    dark = Image.blend(im, Image.new("RGB", size, (30, 12, 6)), 0.35)
    frame = Image.new("L", size, 255)
    ImageDraw.Draw(frame).rounded_rectangle(within(0.72), 24 * k, 0)
    im.paste(dark, mask=frame)
    d = ImageDraw.Draw(im)
    d.rounded_rectangle(within(0.60), 26 * k, None, (92, 62, 16), 7)
    d.rounded_rectangle(within(0.64), 26 * k, None, (222, 178, 82), 5)
    light, shade, hole, deep = (Image.new("L", size, 0) for _ in range(4))
    r, o = R_SLOT * c, c * 0.012
    q = r + c * 0.018

    def dot(on, x, y, by, value):
        ImageDraw.Draw(on).ellipse([x - by, y - by, x + by, y + by], value)

    for col in range(cols):
        for row in range(rows):
            a, b = e + c * (col + 0.5), e + c * (row + 0.5)
            dot(light, a + o, b + o, q, 170)
            dot(shade, a - o, b - o, q, 190)
            dot(hole, a, b, r, 255)
            ImageDraw.Draw(deep).ellipse(
                [a - r + 3 * o, b - r + 4 * o, a + r + 3 * o, b + r + 4 * o], 255
            )
    im.paste((206, 142, 92), mask=light.filter(ImageFilter.GaussianBlur(k * 1.5)))
    im.paste((34, 14, 6), mask=shade.filter(ImageFilter.GaussianBlur(k * 1.5)))
    inner = Image.new("RGB", size, (16, 9, 6))
    inner.paste((40, 26, 18), mask=deep.filter(ImageFilter.GaussianBlur(k * 7)))
    im.paste(inner, mask=hole)
    return im.resize((w, h), Image.LANCZOS)


if __name__ == "__main__":
    OUT.mkdir(parents=True, exist_ok=True)
    teal().save(OUT / "teal.png", optimize=True)
    cream().save(OUT / "cream.png", optimize=True)
    for (cols, rows), cell in CELLS.items():
        board(cols, rows, cell).save(OUT / f"{cols}x{rows}.jpg", quality=QUALITY)
