"""Generate original splash art and icon for gw2-arc-updater."""
import math
import random
import sys
from PIL import Image, ImageDraw, ImageFilter, ImageFont, ImageChops

OUT = sys.argv[1]
random.seed(7)

W, H = 1280, 640
ORANGE = (255, 138, 40)
AMBER = (255, 196, 90)
EMBER = (232, 72, 28)
CYAN = (80, 200, 255)
CRIMSON = (210, 24, 44)
BLOOD = (120, 8, 20)
FONT_BOLD = "/usr/share/fonts/opentype/inter/InterDisplay-Bold.otf"
FONT_XB = "/usr/share/fonts/opentype/inter/Inter-ExtraBold.otf"
FONT_REG = "/usr/share/fonts/opentype/inter/Inter-SemiBold.otf"


def glow(layer, radius, strength=1.0):
    out = layer.copy()
    for r, k in ((radius, 0.9 * strength), (max(1, radius // 3), 0.6 * strength)):
        b = layer.filter(ImageFilter.GaussianBlur(r)).point(lambda v, k=k: min(255, int(v * k)))
        out = ImageChops.add(out, b)
    return out


def background(w, h):
    bg = Image.new("RGB", (w, h))
    px = bg.load()
    cx, cy = w / 2, h * 0.42
    for y in range(h):
        for x in range(w):
            d = math.hypot((x - cx) / w, (y - cy) / h)
            base = max(0.0, 1 - d * 1.6)
            r = 14 + 46 * base
            g = 8 + 10 * base
            b = 12 + 14 * base
            # ember glow from the bottom
            e = max(0.0, (y / h) - 0.6) * 2.2
            side = 0.5 + 0.5 * math.cos((x / w) * math.pi * 2)
            r += 90 * e * side
            g += 30 * e * side
            px[x, y] = (int(r), int(g), int(b))
    noise = Image.effect_noise((w, h), 18).convert("RGB")
    bg = ImageChops.add(bg, ImageChops.multiply(noise, Image.new("RGB", (w, h), (24, 24, 28))))
    return bg


def grid(w, h):
    g = Image.new("RGB", (w, h))
    d = ImageDraw.Draw(g)
    for x in range(0, w, 40):
        d.line([(x, 0), (x, h)], fill=(30, 14, 18))
    for y in range(0, h, 40):
        d.line([(0, y), (w, y)], fill=(30, 14, 18))
    return g


def circuits(w, h, cx, cy, ring_r):
    lay = Image.new("RGB", (w, h))
    d = ImageDraw.Draw(lay)
    for side in (-1, 1):
        for i in range(9):
            y0 = cy - 150 + i * 36 + random.randint(-6, 6)
            x_start = cx + side * (ring_r + 18)
            x_mid = x_start + side * random.randint(40, 110)
            y_mid = y0 + random.choice((-1, 1)) * random.randint(10, 50)
            x_end = x_mid + side * random.randint(140, 300)
            col = ORANGE if (i + (side > 0)) % 3 else CRIMSON
            col = tuple(int(c * random.uniform(0.55, 0.95)) for c in col)
            pts = [(x_start, y0), (x_mid - side * 20, y0), (x_mid, y_mid), (x_end, y_mid)]
            d.line(pts, fill=col, width=2)
            r = 4
            d.ellipse([x_end - r, y_mid - r, x_end + r, y_mid + r], outline=col, width=2)
            if random.random() < 0.5:
                d.ellipse([x_end - 2, y_mid - 2, x_end + 2, y_mid + 2], fill=AMBER)
    return lay


def ring(w, h, cx, cy, r, scale=1.0):
    lay = Image.new("RGB", (w, h))
    d = ImageDraw.Draw(lay)
    box = [cx - r, cy - r, cx + r, cy + r]
    t = max(2, int(9 * scale))
    d.arc(box, 200, 330, fill=CRIMSON, width=t)
    d.arc(box, 345, 95, fill=ORANGE, width=t)
    d.arc(box, 110, 185, fill=EMBER, width=t)
    r2 = r - int(16 * scale)
    d.arc([cx - r2, cy - r2, cx + r2, cy + r2], 0, 360, fill=(70, 30, 30), width=max(1, int(2 * scale)))
    r3 = r + int(22 * scale)
    if scale > 0.5:
        for a in range(0, 360, 6):
            if 60 < a < 120 or 240 < a < 300:
                continue
            x1 = cx + r3 * math.cos(math.radians(a))
            y1 = cy + r3 * math.sin(math.radians(a))
            x2 = cx + (r3 + 6) * math.cos(math.radians(a))
            y2 = cy + (r3 + 6) * math.sin(math.radians(a))
            d.line([(x1, y1), (x2, y2)], fill=(70, 70, 76), width=1)
    return lay


def emblem(w, h, cx, cy, s):
    """Original emblem: a flame-edged chevron (an 'arc' rising) with an ember core."""
    lay = Image.new("RGB", (w, h))
    mask = Image.new("L", (w, h))
    d = ImageDraw.Draw(mask)
    # outer chevron
    pts = [
        (cx, cy - 1.0 * s),
        (cx + 0.78 * s, cy + 0.62 * s),
        (cx + 0.44 * s, cy + 0.62 * s),
        (cx, cy - 0.30 * s),
        (cx - 0.44 * s, cy + 0.62 * s),
        (cx - 0.78 * s, cy + 0.62 * s),
    ]
    d.polygon(pts, fill=255)
    # flame tongues along the outer edges
    for k, (t, ln) in enumerate(((0.30, 0.34), (0.55, 0.30), (0.80, 0.24))):
        for side in (-1, 1):
            bx = cx + side * 0.78 * s * t
            by = cy - 1.0 * s + 1.62 * s * t
            pts = []
            # leading edge curves out and up to a tip, trailing edge falls back
            for i in range(13):
                u = i / 12
                pts.append((bx + side * ln * s * (u ** 0.7) * 0.9, by - 0.10 * s - ln * s * 0.9 * u * u))
            for i in range(13):
                u = 1 - i / 12
                pts.append((bx + side * (ln * s * 0.9 * u + 0.04 * s) * 0.75, by + 0.10 * s - ln * s * 0.55 * u ** 1.6))
            d.polygon(pts, fill=255)
    # ember diamond core
    core = [(cx, cy + 0.08 * s), (cx + 0.16 * s, cy + 0.32 * s), (cx, cy + 0.56 * s), (cx - 0.16 * s, cy + 0.32 * s)]
    d.polygon(core, fill=255)
    # vertical gradient fill
    grad = Image.new("RGB", (w, h))
    gd = ImageDraw.Draw(grad)
    top, bot = cy - 1.1 * s, cy + 0.7 * s
    for y in range(int(top), int(bot) + 1):
        t = (y - top) / (bot - top)
        c = tuple(int(AMBER[i] * (1 - t) + EMBER[i] * t) for i in range(3))
        gd.line([(0, y), (w, y)], fill=c)
    lay.paste(grad, (0, 0), mask)
    # dark inner cut for depth
    inner = Image.new("L", (w, h))
    ImageDraw.Draw(inner).polygon(
        [(cx, cy - 0.62 * s), (cx + 0.52 * s, cy + 0.50 * s), (cx + 0.47 * s, cy + 0.50 * s), (cx, cy - 0.48 * s),
         (cx - 0.47 * s, cy + 0.50 * s), (cx - 0.52 * s, cy + 0.50 * s)], fill=150)
    lay.paste((90, 24, 8), (0, 0), inner)
    return lay


def dragon(w, h, cx, cy, s, simple=False):
    """Original emblem: a horned dragon head in profile, facing right."""

    def P(pts):
        return [(cx + x * s, cy + y * s) for x, y in pts]

    head = [
        (-0.62, -0.30), (-0.30, -0.44), (0.05, -0.40), (0.40, -0.26), (0.78, -0.16),
        (0.94, -0.06), (0.90, 0.03), (0.40, 0.04), (0.84, 0.16), (0.76, 0.28),
        (0.40, 0.30), (0.05, 0.36), (-0.22, 0.52), (-0.34, 0.95), (-0.80, 0.95),
        (-0.74, 0.40), (-0.72, 0.02),
    ]
    horns = [
        [(-0.40, -0.38), (-0.16, -0.43), (-0.70, -0.72), (-1.02, -0.98)],
        [(-0.62, -0.26), (-0.50, -0.36), (-0.88, -0.48), (-1.10, -0.52)],
    ]
    spikes = [
        [(-0.72, -0.02), (-0.73, 0.18), (-0.98, 0.02)],
        [(-0.74, 0.26), (-0.76, 0.48), (-1.00, 0.34)],
        [(-0.77, 0.56), (-0.79, 0.78), (-1.02, 0.66)],
        [(0.05, -0.40), (0.24, -0.34), (0.10, -0.56)],
    ]
    mask = Image.new("L", (w, h))
    d = ImageDraw.Draw(mask)
    d.polygon(P(head), fill=255)
    for poly in horns + spikes:
        d.polygon(P(poly), fill=255)
    # cut-outs: eye, nostril, mouth line and teeth gaps
    d.polygon(P([(0.02, -0.24), (0.22, -0.30), (0.26, -0.22), (0.10, -0.18)]), fill=0)
    d.ellipse([cx + 0.76 * s, cy - 0.11 * s, cx + 0.84 * s, cy - 0.05 * s], fill=0)
    if not simple:
        d.line(P([(-0.10, 0.20), (0.12, 0.10), (0.40, 0.06)]), fill=0, width=max(2, int(0.04 * s)))
        d.line(P([(-0.52, -0.10), (-0.30, 0.10), (-0.42, 0.50)]), fill=0, width=max(2, int(0.025 * s)))

    grad = Image.new("RGB", (w, h))
    gd = ImageDraw.Draw(grad)
    top, bot = int(cy - 1.0 * s), int(cy + 1.0 * s)
    for y in range(top, bot + 1):
        t = (y - top) / max(1, bot - top)
        a, b, k = (AMBER, ORANGE, t * 2) if t < 0.5 else (ORANGE, CRIMSON, (t - 0.5) * 2)
        gd.line([(0, y), (w, y)], fill=tuple(int(a[i] * (1 - k) + b[i] * k) for i in range(3)))
    lay = Image.new("RGB", (w, h))
    lay.paste(grad, (0, 0), mask)
    # glowing eye
    ImageDraw.Draw(lay).polygon(P([(0.06, -0.24), (0.20, -0.28), (0.22, -0.23), (0.11, -0.20)]), fill=(255, 240, 200))
    return lay


def embers(w, h, n):
    lay = Image.new("RGB", (w, h))
    d = ImageDraw.Draw(lay)
    for _ in range(n):
        x = random.uniform(0, w)
        y = h - abs(random.gauss(0, h * 0.25))
        r = random.choice((1, 1, 1, 2, 2, 3))
        c = random.choice((ORANGE, AMBER, EMBER))
        d.ellipse([x - r, y - r, x + r, y + r], fill=c)
    return lay


def text_gradient(img, xy, text, font, c1, c2):
    mask = Image.new("L", img.size)
    ImageDraw.Draw(mask).text(xy, text, font=font, fill=255)
    bbox = mask.getbbox()
    grad = Image.new("RGB", img.size)
    gd = ImageDraw.Draw(grad)
    for y in range(bbox[1], bbox[3] + 1):
        t = (y - bbox[1]) / max(1, bbox[3] - bbox[1])
        gd.line([(0, y), (img.width, y)], fill=tuple(int(c1[i] * (1 - t) + c2[i] * t) for i in range(3)))
    shadow = Image.new("RGB", img.size)
    shadow.paste((0, 0, 0), (0, 0), mask.filter(ImageFilter.GaussianBlur(6)))
    img.paste((0, 0, 0), (3, 4), mask.filter(ImageFilter.GaussianBlur(4)))
    img.paste(grad, (0, 0), mask)
    return mask


def splash():
    cx, cy, R = W // 2, 250, 170
    img = background(W, H)
    img = ImageChops.add(img, grid(W, H))
    img = ImageChops.add(img, glow(circuits(W, H, cx, cy, R), 8, 1))
    img = ImageChops.add(img, glow(ring(W, H, cx, cy, R), 14, 1.6))
    img = ImageChops.add(img, glow(dragon(W, H, cx + 6, cy + 4, 128), 16, 0.8))
    img = ImageChops.add(img, glow(embers(W, H, 160), 3, 1))
    # vignette
    vig = Image.new("L", (W, H), 0)
    ImageDraw.Draw(vig).ellipse([-W * 0.15, -H * 0.3, W * 1.15, H * 1.3], fill=255)
    vig = vig.filter(ImageFilter.GaussianBlur(120))
    img = Image.composite(img, Image.new("RGB", (W, H), (4, 5, 8)), vig)

    title = ImageFont.truetype(FONT_XB, 74)
    sub = ImageFont.truetype(FONT_REG, 22)
    parts = [("GW2 ", (255, 92, 60), (170, 30, 20)), ("ARC ", (255, 196, 110), (235, 100, 30)), ("UPDATER", (245, 245, 250), (150, 156, 170))]
    d = ImageDraw.Draw(img)
    total = sum(d.textlength(p[0], font=title) for p in parts)
    x = (W - total) / 2
    y = 462
    for t, c1, c2 in parts:
        text_gradient(img, (x, y), t, title, c1, c2)
        x += d.textlength(t, font=title)
    s = "AUTOMATED  ARCDPS  UPDATE  UTILITY"
    sw = d.textlength(s, font=sub)
    sx, sy = (W - sw) / 2, 560
    d.text((sx, sy), s, font=sub, fill=(200, 200, 208))
    d.line([(sx - 150, sy + 14), (sx - 20, sy + 14)], fill=(170, 110, 60), width=2)
    d.line([(sx + sw + 20, sy + 14), (sx + sw + 150, sy + 14)], fill=(170, 110, 60), width=2)
    img.resize((960, 480), Image.LANCZOS).save(f"{OUT}/splash.jpg", quality=85, optimize=True, progressive=True)


def icon():
    S = 1024
    base = Image.new("RGB", (S, S), (16, 8, 12))
    px = base.load()
    for y in range(S):
        for x in range(S):
            d = math.hypot(x - S / 2, y - S / 2) / (S / 2)
            k = max(0.0, 1 - d)
            px[x, y] = (int(16 + 70 * k), int(8 + 12 * k), int(12 + 16 * k))
    img = ImageChops.add(base, glow(ring(S, S, S // 2, S // 2, 420, scale=4.0), 30, 1.6))
    img = ImageChops.add(img, glow(dragon(S, S, S // 2 + 14, S // 2 + 10, 360), 30, 0.8))
    mask = Image.new("L", (S, S))
    ImageDraw.Draw(mask).rounded_rectangle([16, 16, S - 16, S - 16], radius=200, fill=255)
    out = Image.new("RGBA", (S, S))
    out.paste(img, (0, 0), mask)
    small = [small_icon(n) for n in (16, 24)]
    out.save(f"{OUT}/icon.ico", sizes=[(16, 16), (24, 24), (32, 32), (48, 48), (256, 256)], append_images=small)


def small_icon(n):
    """Simplified icon for 16 and 24 px: just the dragon head, no ring."""
    S = 256
    img = Image.new("RGB", (S, S), (40, 8, 14))
    img = ImageChops.add(img, glow(dragon(S, S, S // 2 + 18, S // 2 + 6, 112, simple=True), 6, 0.6))
    mask = Image.new("L", (S, S))
    ImageDraw.Draw(mask).rounded_rectangle([0, 0, S - 1, S - 1], radius=48, fill=255)
    out = Image.new("RGBA", (S, S))
    out.paste(img, (0, 0), mask)
    return out.resize((n, n), Image.LANCZOS)


splash()
icon()
