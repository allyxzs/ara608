#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 608 com PIL.

Cena: o prelo tipográfico — cilindro de ferro com manivela, a folha única
(564 caracteres, dados reais da demo) e as seis bancas com contador e
carimbo. No GIF a manivela gira e a folha desce do cilindro.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
W, H = 820, 460
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
SERIF_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
SERIF_I = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Italic.ttf"
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"


def fonte(caminho, tamanho):
    try:
        return ImageFont.truetype(caminho, tamanho)
    except OSError:
        return ImageFont.load_default()


# dados reais conferidos da demo (folha de 564 caracteres)
BANCAS = [
    ("X", "280/280", "THREAD 3", (140, 59, 31)),
    ("Bluesky", "299/300", "THREAD 3", (31, 92, 110)),
    ("Mastodon", "498/500", "THREAD 2", (91, 74, 140)),
    ("Instagram", "732/2200", "PRONTO", (160, 58, 94)),
    ("LinkedIn", "719/3000", "PRONTO", (36, 80, 126)),
    ("Blog", "725/10000", "PRONTO", (74, 107, 42)),
]


def desenhar_banca(d, x, y, w, nome, contador, carimbo, cor):
    # toldo listrado
    d.rectangle([x - 3, y, x + w + 3, y + 20], fill=(243, 234, 216), outline=(44, 28, 12), width=2)
    for i in range(0, w + 6, 36):
        d.rectangle([x - 3 + i, y, min(x - 3 + i + 18, x + w + 3), y + 20], fill=cor)
    d.rectangle([x, y + 20, x + w, y + 132], fill=(239, 228, 203), outline=(44, 28, 12), width=2)
    d.text((x + 10, y + 27), nome, font=fonte(SERIF_B, 17), fill=(43, 33, 24))
    # pilha de folhas
    for desloc in (6, 3, 0):
        d.rectangle([x + 10 + desloc, y + 52 + desloc, x + w - 16 + desloc, y + 86 + desloc],
                    fill=(251, 246, 232), outline=(201, 181, 134))
    for i, larg in enumerate((0.82, 0.94, 0.6)):
        ly = y + 60 + i * 9
        d.line([x + 17, ly, x + 17 + (w - 46) * larg, ly], fill=(138, 118, 79), width=3)
    # balcão + contador + carimbo (empilhados, sem sobrepor)
    d.rectangle([x, y + 94, x + w, y + 99], fill=(93, 65, 38))
    d.rectangle([x + 8, y + 103, x + 84, y + 118], fill=(43, 33, 24))
    d.text((x + 13, y + 105), contador, font=fonte(MONO, 11), fill=(240, 217, 160))
    d.rectangle([x + w - 78, y + 119, x + w - 8, y + 131], outline=cor, width=2)
    d.text((x + w - 72, y + 120), carimbo, font=fonte(SERIF_B, 10), fill=cor)


def quadro(passo, total):
    img = Image.new("RGB", (W, H), (36, 26, 18))
    d = ImageDraw.Draw(img)
    # mesa de madeira do prelo
    d.rectangle([14, 14, W - 14, H - 14], fill=(74, 48, 24), outline=(44, 28, 12), width=5)
    for x in range(40, W - 30, 92):
        d.line([x, 20, x - 12, H - 20], fill=(62, 40, 20), width=3)
    # cilindro de ferro
    d.rounded_rectangle([36, 30, 716, 84], radius=27, fill=(60, 63, 69), outline=(30, 32, 38), width=3)
    for x in range(70, 710, 44):
        d.line([x, 33, x, 81], fill=(46, 49, 56), width=5)
    d.rounded_rectangle([38, 38, 714, 52], radius=7, fill=(106, 112, 120))
    d.rectangle([300, 47, 470, 70], fill=(24, 19, 12))
    d.text((385, 51), "P R E L O · 6 0 8", font=fonte(SERIF_B, 15), fill=(232, 220, 194), anchor="ma")
    # manivela girando (elemento animado do GIF)
    ang = 2 * math.pi * passo / total
    cx, cy, r = 756, 57, 26
    d.ellipse([cx - r, cy - r, cx + r, cy + r], outline=(30, 32, 38), width=8)
    hx, hy = cx + r * math.cos(ang), cy + r * math.sin(ang)
    d.line([cx, cy, hx, hy], fill=(30, 32, 38), width=6)
    d.ellipse([hx - 9, hy - 9, hx + 9, hy + 9], fill=(138, 90, 48), outline=(60, 36, 14), width=2)
    # folha única descendo do cilindro
    desce = int(10 * passo / max(total - 1, 1))
    fx, fy, fw, fh = 40, 98 + desce, 300, 306
    d.rectangle([fx + 6, fy + 8, fx + fw + 6, fy + fh + 8], fill=(0, 0, 0))
    d.rectangle([fx, fy, fx + fw, fy + fh], fill=(247, 239, 219), outline=(201, 181, 134), width=2)
    d.text((fx + fw // 2, fy + 14), "O Prelo", font=fonte(SERIF_B, 38), fill=(43, 33, 24), anchor="ma")
    d.line([fx + 18, fy + 64, fx + fw - 18, fy + 64], fill=(43, 33, 24), width=3)
    d.line([fx + 18, fy + 69, fx + fw - 18, fy + 69], fill=(43, 33, 24), width=1)
    d.text((fx + fw // 2, fy + 76), "um conteúdo, todas as redes", font=fonte(SERIF_I, 14),
           fill=(90, 74, 54), anchor="ma")
    linhas = ["Saiu a nova edição do nosso", "boletim de ferramentas locais:",
              "publicar o mesmo conteúdo em", "todas as redes sem copiar e",
              "colar seis vezes. O prelo", "compõe uma folha só e", "distribui para cada banca…"]
    for i, linha in enumerate(linhas):
        d.text((fx + 24, fy + 104 + i * 22), linha, font=fonte(SERIF, 16), fill=(43, 33, 24))
    d.rectangle([fx + 24, fy + fh - 46, fx + 196, fy + fh - 18], fill=(43, 33, 24))
    d.text((fx + 34, fy + fh - 41), "564 caracteres", font=fonte(MONO, 15), fill=(240, 217, 160))
    d.text((fx + fw - 24, fy + fh - 40), "6 hashtags", font=fonte(SERIF_I, 14),
           fill=(90, 74, 54), anchor="ra")
    # seis bancas (3 x 2)
    for i, (nome, contador, carimbo, cor) in enumerate(BANCAS):
        bx = 372 + (i % 3) * 146
        by = 100 + (i // 3) * 150
        desenhar_banca(d, bx, by, 134, nome, contador, carimbo, cor)
    d.text((W // 2, H - 40), "simulação local — nada é enviado · 127.0.0.1:6080",
           font=fonte(SERIF_I, 14), fill=(232, 220, 194), anchor="ma")
    return img


def main():
    total = 12
    quadros = [quadro(i, total) for i in range(total)]
    quadros[-1].save(os.path.join(RAIZ, "assets", "print.png"))
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets/print.png e assets/demo.gif gerados (820x460, %d quadros)" % total)


if __name__ == "__main__":
    main()
