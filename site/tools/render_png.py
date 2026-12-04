"""把 shoot_readme.sh 截下的 .ansi 渲染成 README 用的带窗口外框的 PNG（2 倍分辨率）。

用法: python3 render_png.py <仓库根> <ansi 目录> <输出 docs/screenshots 目录>
      python3 render_png.py --find-chrome   只检查找不找得到浏览器，找不到就报错退出
浏览器：设了环境变量 CHROME 就只用它；没设就依次找 /Applications 的 Google Chrome 和 Playwright 缓存里的 Chrome for Testing。
"""
import glob
import os
import pathlib
import struct
import zlib
import subprocess
import sys

def find_chrome():
    env = os.environ.get("CHROME")
    if env:
        if not os.path.isfile(env):
            sys.exit(f"CHROME 指向的文件不存在: {env}，请检查 CHROME")
        return env
    cands = ["/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"]
    cands += sorted(glob.glob(os.path.expanduser(
        "~/Library/Caches/ms-playwright/chromium-*/chrome-mac*/"
        "Google Chrome for Testing.app/Contents/MacOS/Google Chrome for Testing")))
    for c in cands:
        if os.path.isfile(c):
            return c
    sys.exit("找不到 Chrome，请设环境变量 CHROME 指向可执行文件")


if sys.argv[1:] == ["--find-chrome"]:
    find_chrome()
    sys.exit(0)

CHROME = find_chrome()
ROOT, SRC, OUT = (os.path.abspath(a) for a in sys.argv[1:4])

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import ansi2site

def crop_top(path, height):
    """PNG 每行只依赖它上面的行，所以保留前 height 行就是裁掉下面的部分。"""
    data = open(path, "rb").read()
    pos, chunks = 8, []
    while pos < len(data):
        n, typ = struct.unpack(">I4s", data[pos:pos + 8])
        chunks.append((typ, data[pos + 8:pos + 8 + n]))
        pos += 12 + n
    ihdr = chunks[0][1]
    w = struct.unpack(">I", ihdr[:4])[0]
    raw = zlib.decompress(b"".join(c for t, c in chunks if t == b"IDAT"))
    raw = raw[: height * (1 + w * 4)]
    def chunk(t, c):
        return struct.pack(">I", len(c)) + t + c + struct.pack(">I", zlib.crc32(t + c))
    out = data[:8] + chunk(b"IHDR", ihdr[:4] + struct.pack(">I", height) + ihdr[8:])
    out += chunk(b"IDAT", zlib.compress(raw, 9)) + chunk(b"IEND", b"")
    open(path, "wb").write(out)


SHOTS = {"graph": (128, 30), "changes": (128, 30), "picker": (100, 17)}
FONT = 14
MARGIN = 28
css = pathlib.Path(ROOT, "site/style.css").resolve().as_uri()
work = os.path.join(SRC, "html")
os.makedirs(work, exist_ok=True)

for L in ansi2site.LANGS:
    os.makedirs(os.path.join(OUT, L), exist_ok=True)
    for name, (cols, rows) in SHOTS.items():
        ansi2site.COLS, ansi2site.ROWS = cols, rows
        text = open(os.path.join(SRC, f"{L}-{name}.ansi"), encoding="utf-8").read()
        grid = ansi2site.parse(text)
        body = "".join(f'<div class="r">{ansi2site.row_html(r)}</div>' for r in grid)
        termw = cols * FONT * 0.6
        winw = termw + 24 + 2
        lh = FONT * 1.36
        winh = 34 + 1 + 10 + rows * lh + 12 + 2
        W, H = round(winw + 2 * MARGIN), round(winh + 2 * MARGIN)
        page = f"""<!DOCTYPE html><html lang="{L}"><head><meta charset="utf-8">
<link rel="stylesheet" href="{css}">
<style>
html, body {{ margin: 0; background: transparent !important; }}
body {{ padding: {MARGIN}px; }}
.win {{ width: {winw}px; box-shadow: 0 10px 30px -6px rgb(0 0 0 / .45); }}
.win-bar {{ position: relative; }}
.win-bar i {{ position: absolute; top: 11px; width: 12px; height: 12px; border-radius: 50%; }}
.term {{ font-size: {FONT}px; width: {termw}px; font-variant-ligatures: none; }}
.term-wrap {{ overflow: hidden; }}
</style></head><body>
<div class="win"><div class="win-bar"><i style="left:14px;background:#ff5f57"></i><i style="left:34px;background:#febc2e"></i><i style="left:54px;background:#28c840"></i>gitpane — shop-api</div>
<div class="term-wrap"><div class="term"><div class="rows">{body}</div></div></div></div>
</body></html>"""
        html_path = os.path.join(work, f"{L}-{name}.html")
        open(html_path, "w", encoding="utf-8").write(page)
        png = os.path.join(OUT, L, f"{name}.png")
        subprocess.run([CHROME, "--headless=new", "--disable-gpu", "--hide-scrollbars",
                        "--allow-file-access-from-files", "--force-device-scale-factor=2",
                        "--default-background-color=00000000", f"--window-size={W},{H + 200}",
                        f"--screenshot={png}", pathlib.Path(html_path).resolve().as_uri()],
                       check=True, capture_output=True)
        crop_top(png, H * 2)
        print(png)
