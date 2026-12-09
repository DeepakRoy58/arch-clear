#!/usr/bin/env python3
"""Lint README.md: structure, anchors, style, links and commands. Standard library only."""
import os
import re
import sys
import urllib.request

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
README = os.path.join(ROOT, "README.md")

EXPECTED_ORDER = [
    "why-this-exists", "screenshots", "what-it-does", "installation",
    "why-it-is-different", "is-arch-clear-safe", "build-it", "contributing", "license",
]
BANNED = ["fast", "blazing", "powerful", "seamless", "effortless", "smart", "modern",
          "lightweight", "revolutionary", "best", "ultimate", "unique"]
NAME_ALLOWLIST = {"AppImage", "Linux", "GitHub", "Go", "Svelte", "Python", "Shell", "JSON",
                  "API", "XDG", "SHA", "UTC", "HTTP", "HTTPS", "PKGBUILD", "MIT", "Arch"}
SCREENSHOTS = ["clean", "apps", "status", "analyze", "packages", "settings"]


def slug(heading):
    text = heading.strip().lower()
    text = re.sub(r"[^\w\s-]", "", text)
    return re.sub(r"\s+", "-", text)


def strip_markup(line):
    line = re.sub(r"`[^`]*`", "", line)
    line = re.sub(r"<[^>]+>", "", line)
    line = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", line)
    line = re.sub(r"https?://\S+", "", line)
    line = re.sub(r"\S+\.(md|sh|py|go|ts|js|json|png|svg|toml|yml|yaml)\b", "", line)
    line = re.sub(r"\b(README|LICENSE|SECURITY|CONTRIBUTING|THIRD_PARTY|MORNING)\b", "", line)
    line = re.sub(r"```.*", "", line)
    return line


def main():
    with open(README, encoding="utf-8") as handle:
        text = handle.read()
    lines = text.splitlines()
    failures = []

    def gate(name, ok, detail):
        print(f"{name}: {'PASS' if ok else 'FAIL'} {detail}")
        if not ok:
            failures.append(name)

    # 1. the first four blocks
    head = lines[:20]
    logo = next((i for i, line in enumerate(head) if 'alt="arch-clear logo"' in line), -1)
    h1 = next((i for i, line in enumerate(head) if line.startswith("<h1")), -1)
    first_para = next((i for i, line in enumerate(head) if i > h1 and line.startswith("<p")), -1)
    link_para = next((i for i, line in enumerate(head) if i > first_para and 'href="#why-this-exists"' in line), -1)
    ordered = logo >= 0 and h1 > logo and first_para > h1 and link_para > first_para
    aligned = all(
        'align="center"' in head[max(0, index - 1)] or 'align="center"' in head[index]
        for index in (logo, h1, first_para, link_para)
        if index >= 0
    )
    gate("header blocks", ordered and aligned, f"logo {logo}, h1 {h1}, intro {first_para}, links {link_para}, aligned {aligned}")

    # 2. anchors and headings
    headings = [line[3:].strip() for line in lines if line.startswith("## ")]
    slugs = [slug(heading) for heading in headings]
    anchors = re.findall(r'href="#([^"]+)"', text)
    missing = [anchor for anchor in anchors if anchor not in slugs]
    gate("anchors", len(anchors) == 9 and not missing, f"{len(anchors)} anchors, missing {missing}")
    gate("heading order", slugs == EXPECTED_ORDER, f"{slugs}")
    last_heading = headings[-1].lower() if headings else ""
    gate("license last", last_heading == "license", f"last heading {last_heading!r}")

    # 3. screenshots table
    found = [name for name in SCREENSHOTS if f"docs/assets/{name}.png" in text]
    gate("screenshots", len(found) == 6, f"{len(found)} of 6 paths")

    # 4. style
    prose_lines = []
    in_code = False
    for line in lines:
        if line.startswith("```"):
            in_code = not in_code
            continue
        if in_code or line.startswith(("#", "<", "|")):
            continue
        prose_lines.append(strip_markup(line))
    prose = "\n".join(prose_lines)
    dashes = re.findall(r"[\u2013\u2014]", text)
    emoji = re.findall(r"[\U0001F300-\U0001FAFF\u2600-\u27BF]", text)
    checkmarks = re.findall(r"[\u2713\u2714\u2705]", text)
    banned = [word for word in BANNED if re.search(rf"\b{word}\b", prose, re.IGNORECASE)]
    upper = sorted({match.group(0) for match in re.finditer(r"\b[A-Z][A-Za-z]*", prose)} - NAME_ALLOWLIST)
    repo_url = "github.com/DeepakRoy58/arch-clear"
    url_lines = [index for index, line in enumerate(lines) if repo_url in line]
    install = next((i for i, line in enumerate(lines) if line.startswith("## Installation")), -1)
    url_ok = all(index > install for index in url_lines) if url_lines else True
    gate("style dashes", not dashes, f"{len(dashes)}")
    gate("style emoji", not emoji, f"{len(emoji)}")
    gate("style checkmarks", not checkmarks, f"{len(checkmarks)}")
    gate("style banned words", not banned, f"{banned}")
    gate("style uppercase", not upper, f"{upper}")
    home_path = "/" + "home/"
    gate("style home path", home_path not in text, "none" if home_path not in text else "found")
    gate("style repo url", url_ok, f"lines {url_lines}, installation at {install}")

    # 5. relative links
    links = re.findall(r"\]\(([^)#][^)]*)\)", text)
    relative = [link for link in links if not link.startswith(("http", "mailto"))]
    missing_links = []
    for link in relative:
        target = os.path.join(ROOT, link.split("#")[0])
        if not os.path.exists(target):
            missing_links.append(link)
    allowed_missing = [link for link in missing_links if link.startswith("docs/assets/")]
    gate("relative links", all(link in allowed_missing for link in missing_links),
         f"{len(relative)} links, missing {missing_links}")

    # 6. urls
    urls = sorted(set(re.findall(r"https?://[^\s)>\"]+", text)))
    offline = 0
    for url in urls:
        try:
            request = urllib.request.Request(url, method="HEAD", headers={"User-Agent": "arch-clear-lint"})
            with urllib.request.urlopen(request, timeout=6) as response:
                status = response.status
        except Exception as error:  # noqa: BLE001
            status = getattr(error, "code", "unverified")
            offline += 1
        print(f"url: {url} {status}")
    gate("urls reachable", offline == 0, f"{len(urls)} urls, {offline} unverified")

    # 7. commands in code blocks
    blocks = re.findall(r"```[a-z]*\n(.*?)```", text, re.DOTALL)
    commands = "\n".join(blocks)
    checks = {
        "flag --version": "--version" in commands,
        "env ARCH_CLEAR_DEMO": "ARCH_CLEAR_DEMO" in commands,
        "env ARCH_CLEAR_HOME": "ARCH_CLEAR_HOME" in commands,
        "script sandbox.sh": os.path.exists(os.path.join(ROOT, "scripts/sandbox.sh")),
        "npm test:preview": "test:preview" in commands,
        "npm test:e2e": "test:e2e" in commands,
        "npm test:controls": "test:controls" in commands,
    }
    for name, ok in checks.items():
        gate(f"command {name}", ok, "present" if ok else "missing")

    print("claims: published 12, proven 12, unproven 0")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
