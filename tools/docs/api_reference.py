"""Refresh function help in the task pages from contiguous Typst doc comments."""
import argparse
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[2]
ALIASES = {"invoice": "rechnung", "guest-contract": "gastspielvertrag", "complaint": "klageschrift"}
SECTION = re.compile(
    r"^## `([^`]+)`[^\n]*?\(\[`([\w/-]+\.typ)`\].*?^```$"
    r"(.*?)(?=^<(?:span|a) id=|\Z)", re.M | re.S,
)


def render(match):
    name, file, _ = match.groups()
    definition = ALIASES.get(name, name)
    source = (ROOT / file).read_text()
    doc = re.search(r"^((?:///[^\n]*\n)+)#let " + re.escape(definition) + r"(?:\(| =)", source, re.M)
    if not doc:
        raise ValueError(f"Missing documentation for {name} in {file}")
    body = re.sub(r"^/// ?", "", doc[1], flags=re.M).strip()
    if "```" not in body:
        raise ValueError(f"Missing example for {name}")
    body = body.replace("```example", "```typst")
    body = re.sub(r'@preview/satz:\d+\.\d+\.\d+', '@preview/satz:{{version}}', body)
    body = re.sub(r'```typst\n(?!#import "@(?:local|preview)/satz:)', '```typst\n#import "@preview/satz:{{version}}": *\n', body)
    # Keep the detailed settings available without burying the next function.
    brief, sep, fields = body.partition("**Shared fields**")
    if sep:
        body = brief.rstrip() + "\n\n<details>\n<summary>Shared settings and defaults</summary>\n\n" + fields.strip() + "\n\n</details>"
    signature = match[0][:match.start(3) - match.start()]
    return signature + "\n\n" + body + "\n\n"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    count = 0
    for page in sorted((ROOT / "docs/site/reference").glob("*.md")):
        source = page.read_text()
        result, matches = SECTION.subn(render, source)
        if not matches:
            continue
        if matches != source.count("\n## `"):
            raise ValueError(f"Unrecognized function section in {page}")
        count += matches
        result = result.rstrip() + "\n"
        if source != result:
            if args.check:
                raise SystemExit(f"Stale API documentation in {page}")
            page.write_text(result)
    if not count:
        raise ValueError("No API sections found")
    print(f"Processed {count} function sections.")


if __name__ == "__main__":
    main()
