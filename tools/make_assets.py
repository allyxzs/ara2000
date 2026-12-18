#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).
Reflects the real dark UI: home robot floorplan stage, accent #22d3ee."""
import os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#22d3ee"; ACCENT2 = "#38bdf8"
CARDS = [('READINESS', '50.90 %'), ('RISK INDEX', '56.20 %'), ('HOURS SAVED / WEEK', '11.97 h')]
def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2], 16) for i in (1, 3, 5))
def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (7, 11, 20)); d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(7+int(8*y/H), 11+int(10*y/H), 20+int(16*y/H)))
    d.ellipse([-180, -220, 420, 320], fill=hx(ACCENT)+(52,))
    d.ellipse([820, 420, 1360, 900], fill=hx(ACCENT2)+(42,))
    d.rounded_rectangle([48, 36, 640, 92], 28, fill=(255,255,255,18), outline=(255,255,255,45))
    d.text((72, 50), "ARA 2000 · Future Architect · Home Robots"[:46], font=font(25, True), fill=(238,244,255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i*72
        d.rounded_rectangle([x, 36, x+60, 92], 28, fill=hx(ACCENT) if i == 0 else (255,255,255,20))
        d.text((x+16, 52), lab, font=font(20, True), fill=(10,15,28) if i == 0 else (220,240,250))
    d.text((52, 118), "Home robot floorplan stage", font=font(30, True), fill=(240,250,255))
    d.rounded_rectangle([48, 180, 700, 690], 32, fill=(255,255,255,14), outline=(255,255,255,48), width=2)
    d.rounded_rectangle([70,210,660,660],18,outline=hx(ACCENT)+(255,),width=4)
    d.line([(70,435),(340,435)],fill=(255,255,255,120),width=4); d.line([(340,210),(340,660)],fill=(255,255,255,120),width=4); d.line([(340,500),(660,500)],fill=(255,255,255,120),width=4)
    d.rounded_rectangle([100,240,260,330],12,fill=hx(ACCENT)+(70,))
    d.ellipse([120+int(180*t),540,180+int(180*t),600],outline=hx(ACCENT)+(255,),width=6)
    d.line([(150+int(180*t),570),(430,300),(570,580)],fill=hx(ACCENT)+(255,),width=4)
    d.text((95,225),"LIVING",font=font(20,True),fill=(220,240,250)); d.text((520,225),"KITCHEN",font=font(20,True),fill=(220,240,250))
    d.text((520,620),"NO-GO",font=font(20,True),fill=(253,164,175))
    for i, (lab, val) in enumerate(CARDS):
        y = 180 + i*132
        d.rounded_rectangle([732, y, 1152, y+112], 28, fill=(255,255,255,18), outline=(255,255,255,45))
        d.text((762, y+18), lab, font=font(18, True), fill=hx(ACCENT))
        d.text((762, y+48), val, font=font(36, True), fill=(255,255,255))
    d.rounded_rectangle([732, 576, 1152, 690], 28, fill=hx(ACCENT)+(60,), outline=hx(ACCENT)+(200,), width=2)
    d.text((762, 596), "VERDICT", font=font(18, True), fill=hx(ACCENT))
    d.text((762, 626), "pilot", font=font(34, True), fill=(255,255,255))
    return img
def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i/11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True, append_images=frames[1:], duration=140, loop=0)
    print("assets ok")
if __name__ == "__main__":
    main()
