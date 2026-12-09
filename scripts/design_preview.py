#!/usr/bin/env python3
"""Dizayn mavzulari ko'rinishi rasmlarini yangilaydi.

Bot taqdimot dizaynini tanlashda shu rasmlarni yuboradi: rasmsiz rejimda
templates/designs.png, rasmli rejimda templates/designs_photos.png (raqamlar
bot tugmalaridagi raqamlarga mos — generator.ThemesFor tartibida). Mavzular
(themes*.go) o'zgartirilgandan keyin loyiha ildizidan ishga tushiring:

    python3 scripts/design_preview.py                  # rasmsiz dizaynlar
    python3 scripts/design_preview.py --mode photos    # rasmli dizaynlar
    python3 scripts/design_preview.py --mode photos --photos   # haqiqiy AI rasmlar bilan
    python3 scripts/design_preview.py --renderer keynote       # macOS: LibreOffice o'rniga Keynote

Talablar: Go, Pillow va LibreOffice (soffice) + poppler-utils (pdftoppm)
yoki macOS'da Keynote (--renderer keynote).
Har bir mavzu uchun titul slayd va ikkita mazmunli slayd olinadi — namunaviy
taqdimotda (generator.SampleDeck) ular dizaynning imzo maketlari.
--photos berilsa, rasmli dizaynlar .env dagi kalitlar bilan haqiqiy AI
rasmlarda chiziladi (pullik: ~20 ta rasm); aks holda namunaviy gradientlar.
"""

import argparse
import json
import os
import subprocess
import sys
import tempfile

from PIL import Image, ImageDraw, ImageFont

OUT = {"plain": os.path.join("templates", "designs.png"),
       "photos": os.path.join("templates", "designs_photos.png")}
CONTENT_SLIDES = (3, 5)  # dizaynning imzo maketlari (rasmli dizaynlarda — rasmli kartochkalar)
COLS = 4  # 4 ustunli to'r: 11 ta rasmsiz — 4x3, 15 ta rasmli — 4x4
BG = "#151922"
CELL_W, COVER_H, GAP, MARGIN, LABEL_H = 760, 428, 12, 32, 64


def run(*cmd, **kw):
    return subprocess.run(cmd, check=True, capture_output=True, text=True, **kw).stdout


# macOS'da fontconfig (fc-match) bo'lmasa — tizim shriftlari.
MAC_FONTS = ("/System/Library/Fonts/Supplemental/Arial Bold.ttf",
             "/Library/Fonts/Arial Bold.ttf")


def font(size):
    for spec in ("Lato:bold", "DejaVu Sans:bold"):
        try:
            path = run("fc-match", "-f", "%{file}", spec).strip()
            if path:
                return ImageFont.truetype(path, size)
        except (subprocess.CalledProcessError, OSError):
            continue
    for path in MAC_FONTS:
        if os.path.exists(path):
            return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def accents():
    """Raqam doiralari ranglari — mavzularning aksent ranglari (themes.go dan)."""
    return json.loads(run("go", "run", "./cmd/preview", "-accents"))


def luminance(color):
    """Rangning ("#RRGGBB") nisbiy yorqinligi (WCAG)."""
    def channel(c):
        c /= 255
        return c / 12.92 if c <= 0.03928 else ((c + 0.055) / 1.055) ** 2.4
    r, g, b = (channel(int(color[i:i + 2], 16)) for i in (1, 3, 5))
    return 0.2126 * r + 0.7152 * g + 0.0722 * b


def text_on(color, dark="#0B1120", light="#FFFFFF"):
    """Rang ustidagi matn uchun kontrasti yuqoriroq rang (to'q yoki oq)."""
    lum = luminance(color)
    return dark if (lum + 0.05) / (luminance(dark) + 0.05) > (luminance(light) + 0.05) / (lum + 0.05) else light


PHOTO_SUFFIX = "-ai"  # cmd/preview -photos fayl nomi qo'shimchasi (photoSuffix)


KEYNOTE_EXPORT = """
with timeout of 300 seconds
  tell application "Keynote"
    activate
    open POSIX file "{src}"
    repeat 120 times
      if (count of documents) > 0 then exit repeat
      delay 0.5
    end repeat
    set d to front document
    export d to POSIX file "{dst}" as slide images with properties {{image format:PNG, skipped slides:false}}
    close d saving no
  end tell
end timeout
"""


def keynote_pages(path, out):
    """Keynote orqali .pptx slaydlarini PNG ga eksport qiladi (har safar bitta
    fayl, keyin Keynote yopiladi — aks holda u modal oynada qotib qoladi)."""
    os.makedirs(out, exist_ok=True)
    try:
        run("osascript", "-e", KEYNOTE_EXPORT.format(src=path, dst=out))
    finally:
        subprocess.run(["osascript", "-e", 'tell application "Keynote" to quit saving no'], capture_output=True)
    # Keynote rasmlarni papka nomi bilan nomlaydi: <papka>.001.png ...
    stem = os.path.basename(out)
    return lambda n: os.path.join(out, f"{stem}.{n:03d}.png")


def render(tmp, mode, photos=False, renderer="soffice"):
    lines = run("go", "run", "./cmd/preview", "-out", tmp, "-mode", mode).strip().splitlines()
    decks = [line.split("\t") for line in lines]
    if photos:
        # Rasmli dizaynlar haqiqiy AI rasmlar bilan qayta yaratiladi.
        real = run("go", "run", "./cmd/preview", "-out", tmp, "-mode", mode, "-photos").strip().splitlines()
        by_name = {name: path for path, name in (line.split("\t") for line in real)}
        decks = [[by_name.get(name, path), name] for path, name in decks]
    if renderer == "soffice":
        run("soffice", f"-env:UserInstallation=file://{tmp}/lo", "--headless",
            "--convert-to", "pdf", "--outdir", tmp, *[d[0] for d in decks])
    result = []
    for path, name in decks:
        theme = os.path.basename(path)[len("namuna-"):-len(".pptx")]
        if photos:
            theme = theme.removesuffix(PHOTO_SUFFIX)
        if renderer == "keynote":
            page = keynote_pages(path, os.path.join(tmp, f"{theme}-png"))
        else:
            pdf = path[:-len(".pptx")] + ".pdf"

            def page(n, pdf=pdf, theme=theme):
                prefix = os.path.join(tmp, f"{theme}-{n}")
                run("pdftoppm", "-r", "120", "-png", "-singlefile", "-f", str(n), "-l", str(n), pdf, prefix)
                return prefix + ".png"
        pages = [Image.open(page(n)).convert("RGB") for n in (1, *CONTENT_SLIDES)]
        result.append((theme, name, pages))
    return result


def compose(themes, colors):
    small_w = (CELL_W - GAP) // 2
    small_h = round(small_w * 9 / 16)
    cell_h = LABEL_H + COVER_H + GAP + small_h
    cols = COLS
    rows = (len(themes) + cols - 1) // cols
    W = MARGIN * (cols + 1) + CELL_W * cols
    H = MARGIN * (rows + 1) + cell_h * rows
    img = Image.new("RGB", (W, H), BG)
    draw = ImageDraw.Draw(img)
    f_num, f_name = font(26), font(34)

    for i, (theme, name, pages) in enumerate(themes):
        x = MARGIN + (i % cols) * (CELL_W + MARGIN)
        y = MARGIN + (i // cols) * (cell_h + MARGIN)
        r = 22
        cy = y + LABEL_H // 2 - 4
        accent = colors.get(theme) or "#888888"
        draw.ellipse((x, cy - r, x + 2 * r, cy + r), fill=accent)
        draw.text((x + r, cy), str(i + 1), font=f_num, fill=text_on(accent), anchor="mm")
        draw.text((x + 2 * r + 16, cy), name, font=f_name, fill="#FFFFFF", anchor="lm")

        y += LABEL_H
        img.paste(pages[0].resize((CELL_W, COVER_H), Image.LANCZOS), (x, y))
        y += COVER_H + GAP
        for j, page in enumerate(pages[1:3]):
            img.paste(page.resize((small_w, small_h), Image.LANCZOS), (x + j * (small_w + GAP), y))
    return img


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--mode", choices=("plain", "photos"), default="plain",
                        help="qaysi rejim galereyasi: plain — rasmsiz (designs.png), photos — rasmli (designs_photos.png)")
    parser.add_argument("--photos", action="store_true",
                        help="rasmli dizaynlarni haqiqiy AI rasmlar bilan chizish (pullik)")
    parser.add_argument("--renderer", choices=("soffice", "keynote"), default="soffice",
                        help="slaydlarni rasmga o'girish: LibreOffice yoki macOS Keynote")
    args = parser.parse_args()
    if not os.path.exists("go.mod"):
        sys.exit("Loyiha ildizidan ishga tushiring: python3 scripts/design_preview.py")
    out = OUT[args.mode]
    with tempfile.TemporaryDirectory() as tmp:
        img = compose(render(tmp, args.mode, args.photos, args.renderer), accents())
    img.save(out, optimize=True)
    print(f"{out}: {img.size[0]}x{img.size[1]}")


if __name__ == "__main__":
    main()
