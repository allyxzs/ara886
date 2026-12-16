#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): a treliça frontal
do palco com os refletores da demo e seus feixes; no GIF as cues
Q2..Q5 acendem em sequência. Cores/posições são as da demo real."""
import json
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 460
FD = "/usr/share/fonts/truetype/dejavu/"
SERIF_B = lambda t: ImageFont.truetype(FD + "DejaVuSerif-Bold.ttf", t)  # noqa: E731
MONO = lambda t: ImageFont.truetype(FD + "DejaVuSansMono.ttf", t)  # noqa: E731
PROJ = json.loads((RAIZ / "exemplo/projeto-demo.json").read_text())


def rgb(h):
    return tuple(int(h[i:i + 2], 16) for i in (1, 3, 5))


def cena(niveis, rotulo):
    img = Image.new("RGB", (L, A), (11, 11, 15))
    d = ImageDraw.Draw(img, "RGBA")
    # piso de tábuas
    for i in range(10):
        x = 40 + i * 74
        d.polygon([(x, 392), (x + 74, 392), (x + 96, 452), (x - 22, 452)],
                  fill=(58, 42, 24) if i % 2 else (43, 31, 17))
    d.line([(20, 392), (800, 392)], fill=(138, 109, 74), width=4)
    # feixes (só refletores da treliça frontal + laterais ao fundo)
    for r in PROJ["refletores"]:
        nivel = niveis.get(r["nome"], 0)
        if nivel <= 0:
            continue
        x = 70 + r["x_m"] / 10 * 680
        fx = 70 + r["foco_x_m"] / 10 * 680
        larg = 40 + r["angulo_graus"] * 2.6
        cor = rgb(r["cor"])
        d.polygon([(x - 8, 118), (x + 8, 118), (fx + larg / 2, 398), (fx - larg / 2, 398)],
                  fill=cor + (int(28 + 95 * nivel),))
        d.ellipse([fx - larg / 2, 384, fx + larg / 2, 410], fill=cor + (int(50 + 120 * nivel),))
    # treliça
    d.line([(40, 62), (780, 62)], fill=(154, 163, 173), width=6)
    d.line([(40, 92), (780, 92)], fill=(154, 163, 173), width=6)
    for x in range(40, 760, 40):
        d.line([(x, 62), (x + 40, 92)], fill=(107, 116, 126), width=3)
        d.line([(x + 40, 62), (x, 92)], fill=(86, 94, 104), width=3)
    # refletores pendurados
    for r in PROJ["refletores"]:
        x = 70 + r["x_m"] / 10 * 680
        nivel = niveis.get(r["nome"], 0)
        d.rectangle([x - 17, 92, x + 17, 120], fill=(28, 28, 34), outline=(154, 163, 173), width=2)
        cor = rgb(r["cor"])
        brilho = tuple(int(c * (0.2 + 0.8 * nivel)) for c in cor)
        d.ellipse([x - 9, 108, x + 9, 122], fill=brilho)
        d.text((x, 76), r["nome"], font=MONO(13), fill=(232, 228, 218), anchor="mm")
    d.text((40, 24), "ARA 886 — Iluminação Cênica", font=SERIF_B(24), fill=(232, 228, 218))
    d.text((780, 24), rotulo, font=MONO(16), fill=(255, 180, 84), anchor="ra")
    d.text((40, 432), "plot · cue list · consumo estimado — tudo em 127.0.0.1:8860",
           font=MONO(14), fill=(154, 163, 173))
    return img


def main():
    padrao = {r["nome"]: r["dimmer"] for r in PROJ["refletores"]}
    cena(padrao, "nível padrão").save(RAIZ / "assets/print.png")
    quadros = [cena(c["niveis"], f"Q{c['numero']} {c['nome']}") for c in PROJ["cues"][1:]]
    quadros[0].save(RAIZ / "assets/demo.gif", save_all=True, append_images=quadros[1:],
                    duration=1100, loop=0)
    print("print.png e demo.gif gerados")


if __name__ == "__main__":
    main()
