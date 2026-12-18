---
title: "Update a document to Satz 0.2.1"
description: "Move existing Satz 0.2.0 documents to 0.2.1 and check the changed layout details."
---

Satz 0.2.1 keeps the public 0.2.0 API. Most documents need only a version
change in the import line, but a few default layouts and spacing details changed
enough to check the compiled PDF.

## 1. Update the package version

Change the import line in `main.typ` and in any included file that imports Satz
directly:

```typst
#import "@preview/satz:0.2.1": report
```

Keep the version explicit. A future Satz release should not change an existing
document until you choose to update it. See [Set up and write](/satz/getting-started/setup/)
for a fresh project.

## 2. Review generated covers

`cover-page(title: [...])` now generates the `"research"` layout by default.
That layout aligns the title block left and adds a vertical accent rule. Use
`layout: "minimal"` when you want a centered title block.

Covers built from your own content with `body:` keep the centered `"classic"`
layout. The old `research-cover(...)`, `minimal-cover(...)`, and
`layout: "classic"` calls with custom content still compile. Read
[Add a cover page](/satz/getting-started/cover-page/) for the current slots and
examples.

## 3. Check article and journal layout

These changes affect existing documents visually even when the import version
is the only edit:

- The article abstract heading is centered. The abstract now has a default
  `article.abstract-inset` of `5%`. Set
  `config: (article: (abstract-inset: 0%))` to restore the full text width.
- Journal index month headings sit closer to their own entries. More space now
  appears above each month heading and less below it. Check a multi-month index.
  Entries within a month keep their previous gap.

Compare the cover, abstract, and journal index pages against a PDF from 0.2.0.
If spacing or alignment changes look wrong, add a small config override rather
than replacing the template.

## 4. Check optional paragraph and math settings

The 0.2.1 additions are opt-in and keep 0.2.0 output unless you use them:

- `typography.heading-font` selects a heading family separate from the body
  font. The default `auto` follows `typography.font`.
- `typography.math-scale` scales math content to match a math font with a
  smaller x-height. The default `1` keeps the previous size.
- `typography.paragraph-spacing: auto` uses one leading so paragraphs keep the
  baseline grid with `line-spacing`. An explicit gap below the leading can make
  consecutive paragraphs overlap, so check any small values.
- With `typography.first-line-indent: true`, consecutive paragraphs receive the
  one-em indent. Opening paragraphs and paragraphs directly after headings or
  other blocks stay flush left.

See the [typefaces guide](/satz/guides/typography-and-fonts/) for font stack
examples and the [configuration reference](/satz/reference/configuration/) for
exact defaults.

## 5. Compile and compare

Compile the document with `typst compile main.typ`. Check the cover, first body
page, abstract, journal index, headings, and any pages with a long table or
figure. Then read the [changelog](/satz/changelog/) for the complete list of
0.2.1 changes.
