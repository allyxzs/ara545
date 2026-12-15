#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): painel de carro com
velocímetro, hodômetro de dígitos e luzes de manutenção (dados da demo)."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
FONTE = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
FONTE_B = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"


def fonte(tam, bold=False):
    return ImageFont.truetype(FONTE_B if bold else FONTE, tam)


def cena(velocidade):
    img = Image.new("RGB", (820, 460), (11, 14, 17))
    d = ImageDraw.Draw(img)
    d.rounded_rectangle([30, 25, 790, 435], 28, fill=(24, 30, 37), outline=(57, 67, 78), width=3)
    d.text((410, 52), "ARA 545 · MOBILIDADE", font=fonte(19, True), fill=(245, 197, 66), anchor="mm")
    # velocímetro
    cx, cy, r = 245, 285, 150
    d.arc([cx - r, cy - r, cx + r, cy + r], 180, 360, fill=(57, 67, 78), width=14)
    fim = 180 + 180 * velocidade / 120
    d.arc([cx - r, cy - r, cx + r, cy + r], 180, fim, fill=(245, 197, 66), width=14)
    for v in range(0, 121, 20):
        a = math.radians(180 + 180 * v / 120)
        d.text((cx + 112 * math.cos(a), cy + 112 * math.sin(a)), str(v),
               font=fonte(17), fill=(143, 161, 176), anchor="mm")
    a = math.radians(180 + 180 * velocidade / 120)
    d.line([cx, cy, cx + 118 * math.cos(a), cy + 118 * math.sin(a)], fill=(228, 87, 46), width=6)
    d.ellipse([cx - 14, cy - 14, cx + 14, cy + 14], fill=(57, 67, 78))
    d.ellipse([cx - 6, cy - 6, cx + 6, cy + 6], fill=(245, 197, 66))
    d.text((cx, cy + 48), f"{velocidade:.0f} km/h média", font=fonte(16), fill=(143, 161, 176), anchor="mm")
    # hodômetro
    d.text((600, 130), "HODÔMETRO · km", font=fonte(14), fill=(143, 161, 176), anchor="mm")
    digitos = "050190"
    x = 600 - (len(digitos) + 1) * 26
    for i, dig in enumerate(digitos + "0"):
        cor = (245, 197, 66) if i == len(digitos) else (242, 246, 249)
        d.rounded_rectangle([x + i * 52, 150, x + i * 52 + 44, 212], 7,
                            fill=(5, 7, 10), outline=(57, 67, 78), width=2)
        d.text((x + i * 52 + 22, 181), dig, font=fonte(38, True), fill=cor, anchor="mm")
    # leituras da demo
    linhas = [
        "consumo médio   11,81 km/L",
        "custo médio     R$ 0,50/km",
        "rota 24 km      R$ 12,17 · 40 min",
        "ônibus          R$ 5,00 · 65 min",
    ]
    for i, linha in enumerate(linhas):
        d.text((438, 252 + i * 34), linha, font=fonte(16), fill=(232, 238, 242))
    # luz de manutenção
    d.rounded_rectangle([452, 392, 752, 424], 16, fill=(245, 197, 66))
    d.text((602, 408), "óleo: faltam 9.810 km", font=fonte(15, True), fill=(16, 20, 24), anchor="mm")
    return img


def main():
    assets = os.path.join(RAIZ, "assets")
    os.makedirs(assets, exist_ok=True)
    cena(36).save(os.path.join(assets, "print.png"))
    quadros = [cena(v) for v in [0, 12, 24, 36, 48, 60, 72, 84, 72, 60, 48, 36]]
    quadros[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("print.png e demo.gif gerados em assets/")


if __name__ == "__main__":
    main()
