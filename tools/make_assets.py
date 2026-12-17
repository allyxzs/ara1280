#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif (navy agenda dashboard)."""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(__file__), "..", "assets")
W, H = 1280, 800
BG, CARD, INK, MUT, CYAN, BLUE, AMBER, RED = (
    (5, 20, 38), (13, 34, 64), (234, 242, 255), (157, 184, 217),
    (56, 225, 255), (43, 127, 255), (255, 176, 66), (255, 107, 107))

MEETINGS = [
    ("2026-12-14", "09:00", "Weekly planning", "60 min · 4 people · 320.00",
     [("Goals", "15"), ("Priorities", "30"), ("Risks", "10")], 92, False),
    ("2026-12-15", "10:00", "Design review", "45 min · 3 people · 202.50",
     [("Prototype walkthrough", "25"), ("Feedback", "15")], 89, False),
    ("2026-12-16", "11:00", "Status sync", "30 min · 6 people · 225.00",
     [], 0, True),
    ("2026-12-16", "11:15", "Budget committee", "60 min · 3 people · 360.00",
     [("Q1 budget", "40"), ("Hiring plan", "25")], 100, True),
]
KPIS = [("WEEKLY HOURS", "5.75 h"), ("PERSON-HOURS", "28.75"),
        ("ESTIMATED COST", "2382.50"), ("AGENDA COVERAGE", "85.5%"),
        ("OVERDUE ACTIONS", "2"), ("TIME CONFLICTS", "1")]


def font(size, bold=False):
    names = (["DejaVuSans-Bold.ttf"] if bold else ["DejaVuSans.ttf"])
    for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        for n in names:
            p = base + n
            if os.path.exists(p):
                return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def frame(highlight=-1, reveal=4):
    img = Image.new("RGB", (W, H), BG)
    d = ImageDraw.Draw(img, "RGBA")
    for i in range(260):
        d.ellipse([-220 + i, -260 + i // 2, 320 + i, 180 + i // 2],
                  outline=(18, 58, 110, 26))
    d.rounded_rectangle([36, 28, 220, 72], 22, fill=CARD, outline=(120, 180, 255, 90))
    d.text((62, 40), "ARA 1280", font=font(20, True), fill=INK)
    for i, lang in enumerate(["EN", "PT", "ES"]):
        x = 1010 + i * 74
        d.rounded_rectangle([x, 28, x + 64, 72], 22,
                            fill=CYAN if i == 0 else CARD)
        d.text((x + 18, 40), lang, font=font(18, True),
               fill=(4, 24, 46) if i == 0 else MUT)
    d.text((36, 88), "Meeting Manager", font=font(46, True), fill=INK)
    d.text((36, 146), "Week agenda with timed agenda items, cost, decisions and actions — local and private.",
           font=font(19), fill=MUT)
    for i, (label, val) in enumerate(KPIS):
        x = 36 + i * 204
        d.rounded_rectangle([x, 188, x + 188, 278], 20, fill=CARD,
                            outline=(120, 180, 255, 70))
        d.text((x + 16, 202), label, font=font(12, True), fill=MUT)
        d.text((x + 16, 226), val, font=font(30, True), fill=INK)
    # Agenda timeline card (hero)
    d.rounded_rectangle([36, 300, 830, 764], 26, fill=CARD,
                        outline=(120, 180, 255, 80))
    d.text((62, 318), "Week agenda — meetings & agenda items", font=font(21, True), fill=INK)
    y = 356
    last_day = None
    for idx, (day, clock, title, meta, agenda, cov, warn) in enumerate(MEETINGS[:reveal]):
        if day != last_day:
            d.text((62, y), day, font=font(14, True), fill=CYAN)
            y += 24
            last_day = day
        box_h = 52 + (len(agenda) * 24 if agenda else 6)
        if y + box_h > 752:
            break
        accent = AMBER if warn else CYAN
        fill = (24, 52, 96) if idx == highlight else (17, 40, 74)
        d.line([150, y, 150, y + box_h + 8], fill=(56, 225, 255, 110), width=3)
        d.ellipse([143, y + 12, 157, y + 26], fill=accent)
        d.text((76, y + 8), clock, font=font(17, True), fill=INK)
        d.rounded_rectangle([172, y, 802, y + box_h], 16, fill=fill,
                            outline=accent + (200,) if (warn or idx == highlight) else (120, 180, 255, 60), width=2)
        d.text((190, y + 8), title, font=font(19, True), fill=INK)
        d.text((190, y + 32), meta, font=font(14), fill=MUT)
        ay = y + 54
        for topic, mins in agenda:
            d.rounded_rectangle([190, ay, 784, ay + 20], 8, fill=(5, 20, 38))
            d.text((200, ay + 3), topic, font=font(13), fill=INK)
            d.text((742, ay + 3), mins + " min", font=font(13, True), fill=CYAN)
            ay += 24
        if not agenda:
            d.rounded_rectangle([560, y + 10, 660, y + 34], 12, outline=AMBER)
            d.text((578, y + 14), "no agenda", font=font(13, True), fill=AMBER)
        y += box_h + 12
    # Side card
    d.rounded_rectangle([856, 300, 1244, 764], 26, fill=CARD,
                        outline=(120, 180, 255, 80))
    d.text((882, 318), "Needs attention", font=font(21, True), fill=INK)
    rows = [("Meetings without agenda", "1", AMBER),
            ("Meetings without decision", "2", AMBER),
            ("Overdue: Publish roadmap", "Ana · 12-16", RED),
            ("Overdue: Update status board", "Diego · 12-16", RED),
            ("Resolve overlap 11:00 × 11:15", "Wed", AMBER),
            ("Trim agenda: Budget committee", "108%", BLUE),
            ("Shorten: Retrospective", "90 min", BLUE)]
    ry = 356
    for label, val, col in rows:
        d.rounded_rectangle([882, ry, 1218, ry + 48], 14, fill=(17, 40, 74))
        d.rectangle([882, ry, 888, ry + 48], fill=col)
        d.text((900, ry + 7), label, font=font(15), fill=INK)
        d.text((900, ry + 27), val, font=font(13, True), fill=MUT)
        ry += 60
    return img


def main():
    os.makedirs(ROOT, exist_ok=True)
    frame(highlight=0).save(os.path.join(ROOT, "print.png"))
    frames = [frame(highlight=i % 4, reveal=min(4, 2 + i // 2)) for i in range(8)]
    frames[0].save(os.path.join(ROOT, "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=650, loop=0)
    print("wrote print.png and demo.gif")


if __name__ == "__main__":
    main()
