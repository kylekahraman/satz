#!/usr/bin/env python3
"""Generate the documentation changelog page from CHANGELOG.md.

Run with --check to fail when docs/site/changelog.md is stale.
"""
import argparse
from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[2]
TARGET = ROOT / "docs/site/changelog.md"
HEADER = """---
title: "Changelog"
description: "Release history and notable changes for Satz."
---

"""


def render():
    text = (ROOT / "CHANGELOG.md").read_text()
    assert text.startswith("# Changelog\n"), "CHANGELOG.md must start with '# Changelog'"
    body = text.removeprefix("# Changelog\n").lstrip("\n")

    def absolute_link(match):
        target = match.group(1)
        if target.startswith(("http://", "https://", "#", "/")):
            return match.group(0)
        return f"](https://github.com/kylekahraman/satz/blob/main/{target})"

    body = re.sub(r"\]\(([^)]+)\)", absolute_link, body)
    return HEADER + body


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    expected = render()
    if args.check:
        if not TARGET.exists() or TARGET.read_text() != expected:
            print("Stale generated changelog page: docs/site/changelog.md", file=sys.stderr)
            return 1
    else:
        TARGET.write_text(expected)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
