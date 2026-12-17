#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Mirrors the web UI: dark turquoise glass, conveyor belt with moving boxes,
station chips, automation queue bars and the big saved-minutes KPI.
Numbers match the deterministic Go demo (730 min saved per shift).
"""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#2dd4bf"
ACCENT2 = "#14b8a6"
QUEUE = [
    ("#1 Torque log transcription", 210, ACCENT),
    ("#2 Label printing & check", 200, ACCENT),
    ("#3 Pallet counting", 112, ACCENT),
    ("#4 Quality photo sorting", 108, ACCENT),
    ("#5 Shift report spreadsheet", 60, ACCENT),
    ("#6 Box seal inspection", 40, "#facc15"),
]
STATIONS = [("Assembly", "210 min"), ("Packing", "240 min"), ("Warehouse", "112 min"),
            ("Inspection", "108 min"), ("Office", "60 min")]


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def hx(c):
    return tuple(int(c[i:i + 2], 16) for i in (1, 3, 5))


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (2, 22, 21))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(2 + int(6 * y / H), 22 + int(16 * y / H), 21 + int(14 * y / H)))
    d.ellipse([-200, -240, 440, 300], fill=hx(ACCENT) + (42,))
    d.ellipse([840, 430, 1380, 920], fill=hx(ACCENT2) + (38,))
    # header pills + language selector
    d.rounded_rectangle([48, 32, 620, 88], 28, fill=(255, 255, 255, 16), outline=hx(ACCENT) + (90,))
    d.text((72, 46), "ARA 1228 · Industrial Production", font=font(25, True), fill=(230, 255, 249))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 32, x + 60, 88], 28, fill=hx(ACCENT) if i == 0 else (255, 255, 255, 18))
        d.text((x + 15, 48), lab, font=font(20, True), fill=(2, 44, 41) if i == 0 else (200, 245, 235))
    d.text((52, 104), "Production line · automation queue", font=font(29, True), fill=(240, 255, 251))
    # conveyor belt
    bx0, by0, bx1, by1 = 48, 152, 1152, 292
    d.rounded_rectangle([bx0, by0, bx1, by1], 24, fill=(8, 42, 40, 255), outline=hx(ACCENT) + (110,), width=2)
    for x in range(bx0 + 20, bx1 - 10, 92):  # belt slats
        d.line([(x, by0 + 10), (x, by1 - 10)], fill=(94, 234, 212, 42), width=5)
    d.line([(bx0 + 8, by0 + 6), (bx1 - 8, by0 + 6)], fill=hx(ACCENT), width=6)
    d.line([(bx0 + 8, by1 - 6), (bx1 - 8, by1 - 6)], fill=hx(ACCENT2), width=6)
    for i in range(5):  # rollers
        cx = bx0 + 110 + i * 230
        d.ellipse([cx - 26, by1 - 44, cx + 26, by1 - 8], outline=(94, 234, 212, 150), width=4)
        d.ellipse([cx - 5, by1 - 31, cx + 5, by1 - 21], fill=hx(ACCENT))
    for i in range(3):  # moving boxes
        x = bx0 - 70 + ((t + i / 3) % 1.0) * (bx1 - bx0 + 140)
        d.rounded_rectangle([x, by0 + 42, x + 64, by0 + 106], 12, fill=hx(ACCENT2) + (235,), outline=(220, 255, 248), width=2)
        d.line([(x + 32, by0 + 42), (x + 32, by0 + 106)], fill=(2, 60, 55, 200), width=4)
        d.line([(x, by0 + 66), (x + 64, by0 + 66)], fill=(2, 60, 55, 160), width=3)
    # station chips
    cw = (1152 - 48 - 4 * 14) / 5
    for i, (name, mins) in enumerate(STATIONS):
        x = 48 + i * (cw + 14)
        hot = i == 1
        d.rounded_rectangle([x, 312, x + cw, 382], 18,
                            fill=hx(ACCENT) + (52,) if hot else (255, 255, 255, 14),
                            outline=hx(ACCENT) + (200 if hot else 80,), width=2)
        d.text((x + 16, 324), name, font=font(20, True), fill=(240, 255, 251))
        d.text((x + 16, 350), mins, font=font(18), fill=(147, 201, 190))
    # automation queue bars (left)
    d.text((52, 402), "Automation queue — minutes saved / shift", font=font(21, True), fill=(220, 250, 243))
    for i, (label, mins, col) in enumerate(QUEUE):
        y = 438 + i * 48
        d.text((52, y), label, font=font(17), fill=(201, 245, 236))
        d.rounded_rectangle([430, y + 2, 700, y + 22], 10, fill=(255, 255, 255, 26))
        w = 270 * mins / 210 * (0.88 + 0.12 * t)
        d.rounded_rectangle([430, y + 2, 430 + w, y + 22], 10, fill=hx(col))
        d.text((712, y), f"{mins} min", font=font(17, True), fill=(255, 255, 255))
    # KPI cards (right)
    cards = [("SAVED / SHIFT", "730 min"), ("SAVED", "12.17 h · 67.7%"), ("AUTOMATE NOW", "5 · 0 conflicts")]
    for i, (lab, val) in enumerate(cards):
        y = 402 + i * 108
        d.rounded_rectangle([820, y, 1152, y + 94], 24, fill=(255, 255, 255, 15), outline=hx(ACCENT) + (70,))
        d.text((846, y + 14), lab, font=font(17, True), fill=hx(ACCENT))
        d.text((846, y + 40), val, font=font(32, True), fill=(255, 255, 255))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
