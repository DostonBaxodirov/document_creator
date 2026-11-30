#!/usr/bin/env python3
"""Rezyume dizaynlari namunalari rasmlarini (templates/resume/<ID>.png) yangilaydi.

Bot rezyume dizaynini tanlashda shu rasmlarni albom qilib yuboradi (har bir
dizayn — alohida rasm, raqami va nomi bilan). Rezyume dizaynlari
(internal/generator/resume_theme.go) o'zgartirilgandan keyin loyiha
ildizidan ishga tushiring:

    python3 scripts/resume_preview.py

Talablar: Go, LibreOffice (soffice), poppler-utils (pdftoppm), Pillow.
Namunaviy rezyumelarda rasm o'rnida koddan chizilgan siluet ishlatiladi.
Eslatma: LibreOffice'da Calibri, Segoe UI, Garamond kabi shriftlar bo'lmasa,
o'xshash shrift qo'yiladi — Word'da hujjat asl shriftlarda ochiladi.
"""

import os
import subprocess
import sys
import tempfile

from PIL import Image, ImageDraw, ImageFont

OUT_DIR = os.path.join("templates", "resume")
WIDTH = 900  # rasm kengligi (piksel); balandligi A4 nisbatida
BADGE = "#1F2937"


def run(*cmd, **kw):
    return subprocess.run(cmd, check=True, capture_output=True, text=True, **kw).stdout


def font(size, spec="Lato:bold"):
    for s in (spec, "DejaVu Sans:bold"):
        try:
            path = run("fc-match", "-f", "%{file}", s).strip()
            if path:
                return ImageFont.truetype(path, size)
        except (subprocess.CalledProcessError, OSError):
            continue
    return ImageFont.load_default()


def render(tmp):
    """Namunaviy rezyumelarni yaratadi va har birining 1-sahifasini qaytaradi."""
    lines = run("go", "run", "./cmd/preview", "-out", tmp, "-cv").strip().splitlines()
    docs = []
    for line in lines:
        path, label = line.split("\t", 1)
        key = os.path.basename(path)[len("namuna-"):-len(".docx")]
        if key.startswith("cv_"):  # faqat tayyor dizaynlar (maxsus va obyektivka emas)
            docs.append((key, label, path))
    run("soffice", f"-env:UserInstallation=file://{tmp}/lo", "--headless",
        "--convert-to", "pdf", "--outdir", tmp, *[d[2] for d in docs])
    result = []
    for key, label, path in docs:
        pdf = path[:-len(".docx")] + ".pdf"
        prefix = os.path.join(tmp, key)
        run("pdftoppm", "-r", "140", "-png", "-singlefile", "-f", "1", "-l", "1", pdf, prefix)
        page = Image.open(prefix + ".png").convert("RGB")
        # Emoji o'rniga faqat nom (shriftlarda emoji bo'lmasligi mumkin).
        name = label.split(" ", 1)[1] if " " in label else label
        result.append((key, name, page))
    return result


def decorate(number, name, page):
    """Sahifani kichraytiradi va pastiga raqam hamda nom yozilgan tasma qo'shadi."""
    h = round(WIDTH * page.height / page.width)
    page = page.resize((WIDTH, h), Image.LANCZOS)
    band = 76
    img = Image.new("RGB", (WIDTH, h + band), "#FFFFFF")
    img.paste(page, (0, 0))
    draw = ImageDraw.Draw(img)
    draw.line((0, h, WIDTH, h), fill="#D0D5DD", width=2)
    r, cy = 26, h + band // 2
    draw.ellipse((24, cy - r, 24 + 2 * r, cy + r), fill=BADGE)
    draw.text((24 + r, cy), str(number), font=font(30), fill="#FFFFFF", anchor="mm")
    draw.text((24 + 2 * r + 18, cy), name, font=font(34), fill=BADGE, anchor="lm")
    return img


def main():
    if not os.path.exists("go.mod"):
        sys.exit("Loyiha ildizidan ishga tushiring: python3 scripts/resume_preview.py")
    os.makedirs(OUT_DIR, exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        pages = render(tmp)
    for i, (key, name, page) in enumerate(pages, 1):
        out = os.path.join(OUT_DIR, key + ".png")
        img = decorate(i, name, page)
        img.save(out, optimize=True)
        print(f"{out}: {img.size[0]}x{img.size[1]}")


if __name__ == "__main__":
    main()
