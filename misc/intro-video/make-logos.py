"""Render the Knowva One vector assets with librsvg and ImageMagick."""
import base64
import re
import subprocess
from pathlib import Path

root = Path(__file__).resolve().parents[2]
icon = (root / "frontend/public/knowva-one.svg").read_text()
mark = icon.split(">", 1)[1].split("</svg>")[0]

def render(svg):
    return subprocess.check_output(["rsvg-convert"], input=svg.encode())

(root / "cmd/desktop/build/appicon.png").write_bytes(render(icon))
favicon = subprocess.check_output(["magick", "png:-", "-define", "icon:auto-resize=256,128,64,48,32,16", "ico:-"], input=render(icon))
for path in ("frontend/public", "website-docs/public"):
    (root / path / "favicon.ico").write_bytes(favicon)

for theme, ink in (("light", "#103d39"), ("dark", "#f6ffeb")):
    logo = render(f"""<svg xmlns="http://www.w3.org/2000/svg" width="904" height="208">
      <g transform="scale(2.08)">{mark}</g>
      <text x="248" y="143" fill="{ink}" font-family="Arial, sans-serif" font-size="104" font-weight="bold">Knowva One</text>
    </svg>""")
    for folder in ("misc/intro-video/assets", "misc/release-v0.9.0-video/release-film/assets"):
        (root / folder / f"logo-{theme}.png").write_bytes(logo)
    (root / f"docs/images/readme/src/wordmark-{theme}.png").write_bytes(logo)
    if theme == "light":
        for path in ("docs/images/logo.png", "frontend/src/assets/img/knowva-one.png",
                     "website-docs/homepage/public/docs/_home/brand/knowva-one.png"):
            (root / path).write_bytes(logo)
    for hero in (root / "docs/images/readme").glob(f"hero-*-{theme}.svg"):
        hero.write_text(re.sub(r"data:image/png;base64,[a-zA-Z0-9+/=]+",
                               "data:image/png;base64," + base64.b64encode(logo).decode(), hero.read_text()))
