"""生成 Windows 安装向导的插图：用应用图标替换 Inno Setup 自带的默认图片。

大图（欢迎页、完成页左侧）是图标同色的深青渐变底加居中的图标，小图（其余各页右上角）是图标本身。
每种图片按 100%、150%、200% 缩放各出一张，Inno 会按屏幕 DPI 选最接近的一张。
改了图标后运行：python3 scripts/desktop/installer-art.py
"""
from pathlib import Path

from PIL import Image, ImageDraw, ImageFilter

ROOT = Path(__file__).resolve().parents[2]
ICON = ROOT / "desktop/icon/voice-workbench-app-icon-v1.png"
OUT = ROOT / "desktop/windows/installer/art"
SCALES = (100, 150, 200)
# 取自图标底色：图标所在高度与图标底色一致，让圆角方块融进背景，只留下声波。
TOP, BOTTOM = (5, 60, 66), (1, 34, 38)


def wizard_image(icon: Image.Image, scale: int) -> Image.Image:
    width, height = round(164 * scale / 100), round(314 * scale / 100)
    image = Image.new("RGB", (width, height))
    draw = ImageDraw.Draw(image)
    for y in range(height):
        t = y / (height - 1)
        draw.line([(0, y), (width, y)], fill=tuple(round(a + (b - a) * t) for a, b in zip(TOP, BOTTOM)))
    side = round(width * 0.78)
    cx, cy = width // 2, round(height * 0.36)
    # 圆角方块边缘按距离渐隐，避免在渐变底上留下一圈硬边。
    mark = icon.resize((side, side), Image.LANCZOS)
    fade = Image.new("L", (side, side), 0)
    inset = round(side * 0.12)
    ImageDraw.Draw(fade).rounded_rectangle([inset, inset, side - inset, side - inset], radius=side // 4, fill=255)
    fade = fade.filter(ImageFilter.GaussianBlur(side * 0.06))
    alpha = Image.composite(mark.getchannel("A"), Image.new("L", (side, side), 0), fade)
    mark.putalpha(alpha)
    image.paste(mark, (cx - side // 2, cy - side // 2), mark)
    return image


def main() -> None:
    icon = Image.open(ICON).convert("RGBA")
    OUT.mkdir(parents=True, exist_ok=True)
    for scale in SCALES:
        wizard_image(icon, scale).save(OUT / f"wizard-{scale}.png", optimize=True)
        side = round(58 * scale / 100)
        icon.resize((side, side), Image.LANCZOS).save(OUT / f"wizard-small-{scale}.png", optimize=True)


if __name__ == "__main__":
    main()
