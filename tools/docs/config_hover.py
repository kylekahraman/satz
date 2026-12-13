#!/usr/bin/env python3
"""Generate template config hover text from the shared defaults documentation.

Run with --check to detect stale generated text. Template-specific notes live
in this file; shared field descriptions live only on defaults in defaults.typ.
"""
from pathlib import Path
import argparse
import re
import sys

ROOT = Path(__file__).resolve().parents[2]
TARGETS = {
    ('report/template.typ', 'report'): ('report', 'For a contents page with two levels use `config: (toc: (depth: 2))`. Bound pages need `page.headers: true` for running titles.'),
    ('article/template.typ', 'article'): ('article', 'Set `page.columns: 1` for one column. The `article` group sets title-size, author-size, affiliation-size, abstract-size, abstract-inset, title-gap, author-gap and body-gap. A nonzero `toc.depth` adds an inline outline using title, depth, indent and below.'),
    ('book/template.typ', 'book'): ('book', 'Explicit config overrides direct arguments. Use `book.running-headers` instead of `page.headers`. Chapters use `headings.h1-number-size` (25pt). Use `book-contents()` for contents.'),
    ('journal/template.typ', 'journal-entry'): ('journal-entry', 'Pass matching config to the index separately. Entries supply their own headers and disable heading numbering. Use `decorative.header-size` for the running title and `journal.header-below` for the gap before notes. Footer format `"-1-"` adds dashes, otherwise the page number is plain.'),
    # journal-index documents its seven consumed settings directly.
    ('class.typ', 'custom'): ('custom', 'Only report and thesis generate lists. Supplied headers and footers take precedence over automatic ones.'),
    ('dfg-proposal/dfg.typ', 'dfg-proposal'): ('dfg-proposal', 'The DFG preset also accepts page.header-ascent and decorative.list-indent, list-body-indent, list-spacing and list-block-spacing. Explicit config overrides the form preset.'),
    ('nwo-proposal/template.typ', 'nwo-proposal'): ('nwo-proposal', 'NWO supports page.header-ascent. Profile typography varies with the selected scheme and stage; explicit config overrides profile values.'),
}

def settings(shared, function):
    """Keep the field contracts, dropping groups that this wrapper cannot use."""
    groups = re.split(r"^/// \*\*.*?\(`([a-z-]+)`\).*?\*\*\n", shared, flags=re.M)
    for group, body in zip(groups[1::2], groups[2::2]):
        if group == "callouts" or (group == "journal" and function != "journal-entry"):
            continue
        if group == "page-footer" and function in ("dfg-proposal", "nwo-proposal"):
            continue
        if group in ("toc", "lof") and function not in ("report", "custom"):
            continue
        if group == "colors":
            body = body.split("/// Some templates")[0]
        lines = []
        for line in body.splitlines():
            text = line.removeprefix("///").strip()
            if not text:
                continue
            if text.startswith("- ") or not lines:
                lines.append(text)
            else:
                lines[-1] += " " + text
        label = "lof`, `lot" if group == "lof" else group
        yield f"/// **`{label}`**"
        for line in lines:
            if group == "tables" and not line.startswith(("- `font-size`", "- `inset`")):
                continue
            if group == "decorative" and not line.startswith("- `header-size`"):
                continue
            yield "/// " + line
        yield "///"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check', action='store_true')
    args = parser.parse_args()
    defaults = (ROOT / 'defaults.typ').read_text()
    shared = defaults[defaults.index('/// Every key below'):defaults.index('#let defaults = (')]
    reference = (ROOT / 'docs/configuration-reference.md').read_text()
    files = {}
    for (filename, function), (row, note) in TARGETS.items():
        path = ROOT / filename
        text = files.get(path, path.read_text())
        position = text.index('#let ' + function + '(')
        start = text.rindex("/// - config (dictionary):", 0, position)
        if start < text.rfind("\n\n", 0, position):
            raise ValueError(f"Missing config docs on {function}")
        row_pattern = r'^\| `journal-entry` / `journal-index` \| (.*?) \|' if row.startswith('journal-') else rf'^\| `{re.escape(row)}`(?: \(experimental\))? \| (.*?) \|'
        found = re.search(row_pattern, reference, re.M)
        if not found:
            raise ValueError(f'Missing template defaults in configuration reference: {row}')
        specific = found.group(1)
        content = [
            "/// - config (dictionary): defaults to `(:)`. Nested overrides merge recursively.",
            "///   " + note,
            "///",
            "/// **Template defaults**",
            "/// " + specific,
            "///",
            "/// **Shared fields**",
            "/// Template values above take precedence over the baseline below.",
            "/// The document class styles tables with `tables.font-size` and `tables.inset`.",
            "/// Configure callouts and scientific table captions on their components.",
        ]
        if function != "journal-entry":
            content.append("/// Journal metadata settings do not apply here.")
        if function not in ("custom", "report"):
            content.append("/// This template does not generate figure or table lists.")
        content.extend(["///", *settings(shared, function)])
        text = text[:start] + "\n".join(content[:-1]) + "\n" + text[position:]
        files[path] = text
    stale = [p for p, content in files.items() if p.read_text() != content]
    if args.check:
        if stale:
            print('Stale generated config docs: ' + ', '.join(str(p.relative_to(ROOT)) for p in stale), file=sys.stderr)
            return 1
    else:
        for path in stale:
            path.write_text(files[path])
    return 0

if __name__ == '__main__':
    raise SystemExit(main())
