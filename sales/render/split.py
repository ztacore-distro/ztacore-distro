#!/usr/bin/env python3
"""Split ZTA Core sales Markdown sources into Marp-ready decks."""
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "rendered" / "src"
OUT.mkdir(parents=True, exist_ok=True)

ONEPAGER_STYLE = """
section {
  font-family: "DejaVu Sans", sans-serif;
  font-size: 16px;
  padding: 28px 36px;
  background: #ffffff;
}
h1 { font-size: 26px; color: #2c3e50; border-bottom: 3px solid #3498db; padding-bottom: 6px; }
pre {
  font-family: "DejaVu Sans Mono", "Liberation Mono", monospace;
  font-size: 12.5px;
  line-height: 1.22;
  white-space: pre;
  background: #f8f9fa;
  border: 1px solid #dfe6ec;
  border-radius: 6px;
  padding: 10px;
}
code { font-family: inherit; }
""".strip()

DECK_STYLE = """
section {
  font-family: "DejaVu Sans", sans-serif;
  font-size: 24px;
  color: #2c3e50;
  background: linear-gradient(135deg, #ffffff 0%, #f4f8fb 100%);
  padding: 48px 56px;
}
h1 { font-size: 34px; color: #2c3e50; border-bottom: 4px solid #3498db; padding-bottom: 10px; }
pre {
  font-family: "DejaVu Sans Mono", "Liberation Mono", monospace;
  font-size: 17px;
  line-height: 1.35;
  white-space: pre-wrap;
  word-break: break-word;
  background: rgba(52, 152, 219, 0.07);
  border-left: 6px solid #3498db;
  border-radius: 4px;
  padding: 14px 18px;
}
code { font-family: inherit; }
footer { color: #7f8c8d; font-size: 14px; }
""".strip()


def frontmatter(title, style, extra=""):
    return f"---\nmarp: true\ntheme: default\npaginate: true\nstyle: |\n" + "\n".join(
        "  " + line for line in style.splitlines()
    ) + f"\n{extra}---\n\n<!-- _class: lead -->\n# {title}\n\n"


def extract_sections(text, heading_re):
    lines = text.splitlines()
    matches = []
    for i, line in enumerate(lines):
        m = re.match(heading_re, line)
        if m:
            matches.append((i, m))
    sections = {}
    for idx, (start, m) in enumerate(matches):
        end = matches[idx + 1][0] if idx + 1 < len(matches) else len(lines)
        sections[m.group(1).strip()] = "\n".join(lines[start + 1:end]).strip()
    return sections


def strip_fence(body):
    """Return contents of the first fenced code block, or body itself."""
    m = re.search(r"```[^\n]*\n(.*?)\n```", body, re.S)
    return m.group(1).strip() if m else body.strip()


EMOJI_MAP = {
    "✅": "OK", "❌": "XX", "⚠️": "!!", "⚠": "!!",
    "🎯": ">>", "⚡": "//", "🏆": "**", "📈": "^^", "🚀": "->",
    "🔐": "[]", "🛡️": "[]", "🛡": "[]", "🏷️": "[]", "🏷": "[]",
    "🔄": "<>", "📊": "##", "📅": "--", "📦": "[]", "💰": "$$",
    "🛠️": "[]", "🛠": "[]", "🤝": "<>", "💼": "[]", "📋": "==",
    "🔍": "??", "🎉": "**", "👉": "->", "🔑": "[]", "🌐": "[]",
    "📌": "[]", "🚨": "!!", "⏱️": "--", "⏱": "--", "🧩": "[]",
}


def normalize(text):
    """Replace emoji with 2-column ASCII so monospace alignment survives PDF export."""
    for emoji, ascii_repl in EMOJI_MAP.items():
        text = text.replace(emoji, ascii_repl)
    return "".join(ch for ch in text if ord(ch) < 0x10000)


# ---------------- ONE-PAGERS ----------------
text = (ROOT / "ONE_PAGERS.md").read_text()
sections = extract_sections(text, r"^## (ONE-PAGER \d+:.*)$")
for title, body in sections.items():
    num = re.match(r"ONE-PAGER (\d+)", title).group(1)
    content = normalize(strip_fence(body))
    fm = (
        "---\nmarp: true\ntheme: default\npageless: true\nsize: A4 landscape\nstyle: |\n"
        + "\n".join("  " + line for line in ONEPAGER_STYLE.splitlines())
        + "\n---\n\n"
    )
    md = fm + f"# {title}\n\n```\n{content}\n```\n"
    path = OUT / f"one_pager_{num}.md"
    path.write_text(md)
    print(f"wrote {path.name}: {len(md)} bytes")

# ---------------- SLIDE DECKS ----------------
text = (ROOT / "SLIDE_DECKS.md").read_text()
deck_sections = extract_sections(text, r"^## (D[1-5]:.*)$")
for deck_title, deck_body in deck_sections.items():
    key = deck_title.split(":")[0].lower()
    slide_matches = list(re.finditer(r"^### Slide (\d+):\s*(.+)$", deck_body, re.M))
    slides = []
    for i, m in enumerate(slide_matches):
        start = m.end()
        end = slide_matches[i + 1].start() if i + 1 < len(slide_matches) else len(deck_body)
        body = deck_body[start:end].strip()
        content = normalize(strip_fence(body))
        slides.append((m.group(2).strip(), content))

    fm = (
        "---\nmarp: true\ntheme: default\npaginate: true\nsize: 16:9\nstyle: |\n"
        + "\n".join("  " + line for line in DECK_STYLE.splitlines())
        + "\n---\n\n"
    )
    parts = [fm + f"# {deck_title}\n\n_Presenter: [Name] · [Date]_\n"]
    for slide_title, content in slides:
        parts.append(f"# {slide_title}\n\n```\n{content}\n```\n")
    md = "\n---\n\n".join(parts)
    path = OUT / f"{key}_deck.md"
    path.write_text(md)
    print(f"wrote {path.name}: {len(md)} bytes, {len(slides)} slides")
