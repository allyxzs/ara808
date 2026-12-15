#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) a partir da saída
REAL de `./bin/ara808 demo` — os tempos desenhados são os que o
programa imprime. A cena é a cabine de rádio: placa NO AR, microfone
com pop filter, relógio de estúdio e cartucheiras da pauta."""
import math
import re
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 460
FD = "/usr/share/fonts/truetype/dejavu/"


def fonte(nome, tam):
    return ImageFont.truetype(FD + nome, tam)


SERIF = lambda t: fonte("DejaVuSerif.ttf", t)          # noqa: E731
SERIF_B = lambda t: fonte("DejaVuSerif-Bold.ttf", t)   # noqa: E731
SERIF_I = lambda t: fonte("DejaVuSerif-Italic.ttf", t)  # noqa: E731
MONO = lambda t: fonte("DejaVuSansMono.ttf", t)        # noqa: E731
SANS_B = lambda t: fonte("DejaVuSans-Bold.ttf", t)     # noqa: E731


def ler_demo():
    saida = subprocess.run(
        [str(RAIZ / "bin" / "ara808"), "demo"],
        capture_output=True, text=True, check=True, cwd=RAIZ,
    ).stdout
    blocos = re.findall(r"^(\d{2}:\d{2}) (.+)$", saida, re.M)
    total = re.search(r"Duração total da pauta: (\d{2}:\d{2}) \((\d+) s\)", saida)
    rms = re.search(r"RMS geral (-[\d.]+) dBFS", saida)
    if len(blocos) != 5 or not total or not rms:
        sys.exit(f"demo inesperada: {blocos} {total} {rms}")
    return blocos, total.group(1), rms.group(1)


CORES = [(228, 87, 46), (242, 160, 61), (46, 134, 171), (91, 192, 167), (142, 94, 162)]


def cena(blocos, total, rms, revelados, fase=0.0):
    img = Image.new("RGB", (L, A), (20, 16, 12))
    d = ImageDraw.Draw(img, "RGBA")
    for x in range(0, L, 92):  # parede acústica
        d.rectangle([x, 0, x + 46, A], fill=(25, 19, 9))
    d.rectangle([0, 396, L, A], fill=(43, 33, 24))  # mesa da cabine
    d.line([(0, 396), (L, 396)], fill=(107, 84, 58), width=3)

    d.text((30, 24), "ARA 808 · Podcasts", font=SERIF_B(26), fill=(255, 233, 196))
    d.text((30, 58), "A placa acende, a pauta vira episódio.", font=SERIF_I(14), fill=(216, 201, 168))

    # placa NO AR (pisca na animação)
    acesa = math.sin(fase * math.pi * 2) > -0.4
    d.rounded_rectangle([596, 20, 790, 82], 10, fill=(42, 13, 8), outline=(228, 87, 46), width=3)
    if acesa:
        for r in (26, 18, 10):
            d.rounded_rectangle([596 - r, 20 - r, 790 + r, 82 + r], 14, outline=(255, 75, 46, 36), width=6)
    d.text((632, 34), "NO AR", font=SANS_B(34), fill=(255, 75, 46) if acesa else (92, 42, 30))

    # microfone com pop filter
    d.line([(96, 392), (176, 268)], fill=(58, 44, 28), width=10)
    d.ellipse([52, 386, 142, 404], fill=(58, 44, 28))
    d.ellipse([84, 168, 208, 292], fill=(20, 16, 12, 140), outline=(34, 34, 34), width=6)
    d.ellipse([98, 182, 194, 278], outline=(90, 90, 90), width=1)
    d.rounded_rectangle([224, 130, 292, 288], 34, fill=(200, 210, 220), outline=(76, 86, 95), width=3)
    for y in (160, 182, 204, 226, 248):
        d.line([(226, y), (290, y)], fill=(91, 102, 112), width=4)
    d.ellipse([250, 140, 266, 156], fill=(228, 87, 46))
    d.rectangle([248, 288, 268, 330], fill=(58, 44, 28))
    d.arc([258, 318, 330, 392], 300, 90, fill=(34, 34, 34), width=5)

    # relógio de estúdio (ponteiro de segundos anda na animação)
    cx, cy, r = 150, 118, 44
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(246, 238, 216), outline=(58, 44, 28), width=6)
    for k in range(12):
        a = k * math.pi / 6
        d.line([(cx + 34 * math.sin(a), cy - 34 * math.cos(a)),
                (cx + 40 * math.sin(a), cy - 40 * math.cos(a))], fill=(43, 33, 24), width=3)
    seg = fase * 60
    d.line([(cx, cy), (cx + 36 * math.sin(seg * math.pi / 30), cy - 36 * math.cos(seg * math.pi / 30))],
           fill=(228, 87, 46), width=3)
    d.line([(cx, cy), (cx + 24, cy - 18)], fill=(43, 33, 24), width=5)
    d.line([(cx, cy), (cx - 6, cy - 30)], fill=(43, 33, 24), width=4)

    # cartucheiras da pauta (dados reais da demo)
    d.text((356, 108), f"Rádio Quintal 42 — pauta de {total}", font=SERIF_B(17), fill=(255, 233, 196))
    for i, (tempo, titulo) in enumerate(blocos[:revelados]):
        y = 140 + i * 52
        d.rounded_rectangle([356, y, 790, y + 42], 6, fill=(246, 238, 216))
        d.rectangle([356, y, 372, y + 42], fill=CORES[i])
        d.text((386, y + 11), tempo, font=MONO(16), fill=(43, 33, 24))
        d.text((452, y + 11), titulo, font=SERIF(16), fill=(43, 33, 24))

    # VU com o RMS real
    nivel = 0.45 + 0.4 * abs(math.sin(fase * math.pi * 3))
    d.rounded_rectangle([356, 404, 790, 440], 6, fill=(246, 238, 216))
    d.text((368, 413), f"VU · RMS {rms.replace('.', ',')} dBFS", font=MONO(14), fill=(43, 33, 24))
    d.rectangle([560, 414, 560 + int(214 * nivel), 430], fill=(228, 87, 46) if nivel > 0.75 else (91, 192, 167))
    d.rectangle([560, 414, 774, 430], outline=(122, 103, 72), width=2)
    return img


def main():
    blocos, total, rms = ler_demo()
    assets = RAIZ / "assets"
    assets.mkdir(exist_ok=True)
    cena(blocos, total, rms, 5, fase=0.12).save(assets / "print.png")
    quadros = []
    for i in range(12):
        revelados = min(5, 1 + i // 2)
        quadros.append(cena(blocos, total, rms, revelados, fase=i / 12))
    quadros[0].save(assets / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=240, loop=0)
    print("print.png e demo.gif gerados (820x460, 12 quadros)")


if __name__ == "__main__":
    main()
