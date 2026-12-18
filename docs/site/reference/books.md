---
title: "Books and exercises"
---

[All functions](/satz/reference/api/) · [Configuration](/satz/reference/configuration/) · [Setup](/satz/getting-started/setup/)

These signatures describe Satz {{version}}, the published package. The [tutorials](/satz/) use the same version.

<span id="book"></span>
## `book` ([`book/template.typ`](https://github.com/kylekahraman/satz/blob/main/book/template.typ))

```text
#let book(
  body,
  title: none,
  cover-image: none,
  subtitle: none,
  author: none,
  eyebrow: none,
  note: none,
  date: none,
  accent: none,
  ink: none,
  theme: "neutral",
  paper: none,
  margin: none,
  math-font: none,
  font: none,
  font-size: none,
  leading: none,
  paragraph-spacing: none,
  binding: auto,
  binding-correction: none,
  running-headers: "bottom",
  config: (:),
)
```

A configurable book with a title page, front matter, contents, and main matter.

Common choices are direct arguments; less common layout details stay available
through `config`. Put preliminary pages before `book-contents()`, then place
numbered chapters inside `book-mainmatter[...]`.

```typst
#import "@preview/satz:{{version}}": book, book-contents, book-mainmatter
#show: book.with(
  title: [The Maths Behind Your Analysis],
  author: [Your Name],
  accent: teal,
  font: "Georgia",
)

= How to use this book
...
#book-contents()
#book-mainmatter[
  = Chapter one
  ...
]
```

- title (content, none): title shown on the typographic cover; required
  unless `cover-image` supplies a complete cover
- cover-image (str, none): full-page image replacing the typographic cover
- subtitle (content, none): optional subtitle
- author (content, none): author or recipient line
- eyebrow (content, none): small line above the title
- note (content, none): small text near the bottom of the cover
- date (content, none): date near the bottom of the cover
- accent (color, none): heading and component accent; defaults to the theme primary color (neutral black)
- ink (color, none): cover title and chapter-heading color; defaults to the theme text color (neutral black)
- theme (str, none): `neutral` (default), `slate`, `soft-jade`, `soft-slate`,
  `warm-editorial`, `plum`, or `soft-rose`; direct arguments and `config` win
- font (str, none): body family; `none` keeps `"Libertinus Serif"`
- math-font (str, none): equation family; `none` keeps `"New Computer Modern Math"`
- font-size (length, none): body size; `none` keeps 11pt
- leading (length, none): line-box gap; `none` keeps 0.74em
- paragraph-spacing (length, none): paragraph gap; `none` keeps 14pt
- paper (str, none): paper name; `none` keeps `"a4"`
- margin (dictionary, none): page margins; `none` keeps left 27mm, right
  25mm, top 25mm, bottom 27mm
- binding (auto, alignment, none): inside edge for two-sided pages. `auto`
  keeps the book's left binding; `none` disables two-sided layout
- binding-correction (length, none): extra room at the binding edge; defaults to 5mm
- running-headers (str): `"bottom"` (default), `"top"`, or `"none"`.
  `config.book.running-headers` takes precedence over this direct argument
- body (content): preliminary pages and book structure
- config (dictionary): defaults to `(:)`. Nested overrides merge recursively.
  Explicit config overrides direct arguments. Use `book.running-headers` instead of `page.headers`. Chapters use `headings.h1-number-size` (25pt). Use `book-contents()` for contents.

**Template defaults**
A4; margins `(left: 27mm, right: 25mm, top: 25mm, bottom: 27mm)`; left binding with `5mm` correction; Libertinus Serif `11pt`; New Computer Modern Math; `0.74em` leading; `14pt` paragraph gap; no page headers; neutral black accent/ink by default. `theme: "slate"` selects the former blue-gray palette.

<details>
<summary>Shared settings and defaults</summary>

Template values above take precedence over the baseline below.
The document class styles tables with `tables.font-size` and `tables.inset`.
Configure callouts and scientific table captions on their components.
Journal metadata settings do not apply here.
This template does not generate figure or table lists.

**`page`**
- `paper` (paper name or custom size; `"a4"`): page format.
- `margin` (dictionary of edge lengths; 2.5cm on every edge): page margins. Use `top`, `bottom`, `left`, and `right`; two-sided layouts may instead derive inside/outside margins. `x` and `y` are shorthand for horizontal and vertical margins.
- `binding` (`none`, `left`, or `right`; `none`): enables two-sided layout and selects the binding edge where supported.
- `binding-correction` (length; `0pt`): extra space at the binding edge.
- `headers` (bool; `false`): enables the template's running header where implemented.
- `columns` (positive integer; `1`): number of text columns where supported.
- `column-gutter` (length; `5mm`): gap between columns.

**`typography`**
- `font` (font name; `"Libertinus Serif"`): body text typeface.
- `heading-font` (font name or `auto`; `auto`): heading typeface. `auto` uses the body font. Heading sizes still come from `headings`.
- `math-font` (font name or `auto`; `auto`): math typeface. `auto` leaves math font selection to Typst.
- `math-scale` (positive number; `1`): size factor for math content, for example `1.08` next to a body font with a larger x-height. Equation numbers scale with the content.
- `mono-font` (font name or `auto`; `auto`): monospace typeface. `auto` leaves raw text in Typst's native style.
- `size` (length; `11pt`): body text size.
- `line-spacing` (positive number or `none`; `none`): optional baseline to baseline distance as a multiple of body size, for example `1.25`. Satz uses the selected font's metrics to calculate leading. When set, it overrides `leading`.
- `leading` (length; `0.65em`): Typst's gap between adjacent line boxes. This is a direct length, not a baseline-distance multiplier.
- `list-spacing` (non-negative number; `0.5`): additional gap between list items as a fraction of the calculated body baseline distance. Zero adds no extra gap. The baseline follows `line-spacing` when set, or the selected font metrics and `leading` otherwise.
- `paragraph-spacing` (length or `auto`; `1.2em`): vertical gap between paragraphs. `auto` uses one leading, which keeps the baseline grid when `line-spacing` is set. An explicit value below the leading makes consecutive paragraphs overlap.
- `first-line-indent` (bool; `false`): use a one-em indent in consecutive paragraphs (`11pt` at an `11pt` text size). The first paragraph and paragraphs directly after headings or other blocks start flush left. The indent leaves line and paragraph spacing unchanged.
- `hyphenate` (bool; `false`): automatic word hyphenation in body text.
- `justify` (bool; `true`): justify body paragraphs where supported.

**`headings`**
- `numbering` (Typst numbering pattern/function or `none`; `"1.1"`): numbering for native headings.
- `hyphenate` (bool; `false`): allow line breaks by hyphenation in headings.
- `h1-pagebreak` (bool; `false`): start level-one headings on a new page where supported.
- `spacing` (`"koma"` or `"native"`; `"koma"`): `"koma"` derives heading gaps from KOMA-style baseline skips and font metrics; `"native"` keeps Typst's native spacing policy.
- `h1-size` … `h4-size` (lengths; `14pt`, `12pt`, `11pt`, `11pt`): text size for heading levels one through four.
- `h1-above` … `h4-above` (`auto` or length; `auto`): gap before each level. `auto` follows the selected spacing policy.
- `h1-below` … `h4-below` (`auto` or length; `auto`): gap after each level. An explicit length overrides the template's automatic value.

**`decorative`**
- `header-size` (length; `9pt`): running-header text size.

**`page-footer`**
- `format` (Typst numbering pattern/function; `"1"`): page-number format.
- `size` (length; `10pt`): page-number text size.
- `weight` (Typst font weight; `"regular"`): page-number text weight.

**`line-numbers`**
- `enabled` (bool; `false`): show line numbers in templates that support draft line numbering.
- `format` (Typst numbering pattern; `"1"`): line-number format.
- `scope` (`"document"` or `"page"`; `"document"`): keep numbering continuous across pages or restart on each page.
- `size` (length; `8pt`): line-number text size.
- `color` (color; `#64748B`): line-number color.
- `clearance` (`auto` or length; `auto`): gap between numbers and body text.

**`links`**
- `color` (color; `#0563C1`): color of internal references.
- `url-color` (color; `#0563C1`): color of external URLs.

**`tables`**
- `inset` (length or dictionary; `(x: 8pt, y: 4pt)`): cell padding. A dictionary can set horizontal and vertical padding independently.
- `font-size` (length; `10pt`): text size in shared styled tables.

**`figures`**
- `placement` (`auto`, `none`, or vertical alignment; `none`): native placement policy for figures, including tables represented as figures. `none` keeps them in source order; `auto` lets Typst place them at a suitable page edge. Templates may override this baseline.

**`captions`**
- `size` (length; `10pt`): caption text size.
- `weight` (Typst font weight; `"regular"`): caption text weight.
- `alignment` (Typst alignment; `left`): caption alignment when not hanging.
- `label-weight` (Typst font weight; `"regular"`): weight of the caption label, independently of the rest of the caption.
- `hanging` (boolean; `true`): put the label in its own column so wrapped lines align with the caption text. Set to `false` for inline labels.

**`bibliography`**
- `style` (CSL style name; `"apa"`): citation style where bibliography support is enabled.

**`colors`**
- `bg-paper` (color; `white`): page or paper background.
- `bg-subtle` (color; `white`): subtle surface/background color.
- `brand-primary` (color; `black`): primary brand and heading accent.
- `brand-accent` (color; `black`): secondary accent.
- `text-main` (color; `black`): primary body text.
- `text-muted` (color; `black`): secondary or muted text.

</details>

<span id="book-contents"></span>
## `book-contents` ([`book/template.typ`](https://github.com/kylekahraman/satz/blob/main/book/template.typ))

```text
#let book-contents(title: [Contents], depth: 1)
```

Insert a styled contents page at the current location.

This inserts a page break, prints a book-styled title, then renders Typst's
native outline. Links and page numbers update when the document is compiled.
By default only level-one chapter headings appear. Nested heading levels can
be included by increasing `depth`. The appearance follows the active book
style. Its title position and entry typography/spacing are set by
`book.contents.title-before` (24.5pt), `title-after` (26pt),
`title-size` (17pt), `entry-size` (10pt), and `entry-spacing` (11.8pt).
Each field is a length and directly controls the indicated gap or type size;
`book()` config values override these defaults.

```typst
#import "@preview/satz:{{version}}": *
#show: book.with(title: [Field guide])
#book-contents(title: [Contents], depth: 2)
#book-mainmatter[
  = First chapter
  == First section
]
```

- title (content, none): contents heading; defaults to `[Contents]`. `none`
  hides the words but retains the configured title spacing.
- depth (int): heading depth to include; defaults to 1 (chapters only).
  Must be a non-negative integer. `0` renders an empty outline below the
  heading; it does not suppress the contents page.
-> content: a page break, styled title, and linked outline

<span id="book-mainmatter"></span>
## `book-mainmatter` ([`book/template.typ`](https://github.com/kylekahraman/satz/blob/main/book/template.typ))

```text
#let book-mainmatter(body, numbering: none)
```

Begin the book's numbered main matter on a right-hand page.

This inserts a page break to the next recto page, resets the displayed page
number to Arabic `1`, resets the heading counter, and enables the book footer.
The main matter uses `headings.numbering` (the book default is `"1"`) unless
`numbering` supplies a Typst heading-numbering pattern override. Level-two
headings remain unnumbered.
Place front matter and `book-contents()` before this call; place appendices
or back matter after the main matter.

```typst
#import "@preview/satz:{{version}}": *
#show: book.with(title: [Field guide])
#book-contents()
#book-mainmatter[
  = First chapter
  Main text.
]
```

- body (content): chapters in the numbered main matter
- numbering (str, none): optional Typst heading-numbering pattern; `none`
  uses the document's `headings.numbering` (the book default is `"1"`)
-> content: page and heading setup followed by `body`

<span id="book-appendix"></span>
## `book-appendix` ([`book/template.typ`](https://github.com/kylekahraman/satz/blob/main/book/template.typ))

```text
#let book-appendix(body)
```

Start lettered appendices while keeping Arabic page numbers.

Resets the heading counter and switches level-one heading numbering to
uppercase letters (`A`, `B`, …). Page numbering remains Arabic and continues
from the preceding content. Figure, table, and equation counters are not
reset or lettered automatically; call `chapter-numbering(appendix: true)`
inside the appendix when those numbers should include appendix letters.
Place appendices after `book-mainmatter`; use `book-backmatter` for any later
unnumbered sections.

```typst
#import "@preview/satz:{{version}}": *
#show: book.with(title: [Field guide])
#book-appendix[
  = Supplementary methods
  Appendix content.
]
```

- body (content): one or more appendix chapters, beginning at heading level 1
-> content: appendix heading and page-number setup followed by `body`

<span id="book-backmatter"></span>
## `book-backmatter` ([`book/template.typ`](https://github.com/kylekahraman/satz/blob/main/book/template.typ))

```text
#let book-backmatter(body)
```

Begin unnumbered back matter after appendices, solutions, or references.

Inserts a weak page break so existing page flow is preserved when possible,
disables numbering on headings that follow, and keeps Arabic page numbers
with the book footer. It does not reset the page counter or add entries to
the contents. Use this wrapper for material such as acknowledgments, notes,
or a bibliography that should follow the numbered chapters.

```typst
#import "@preview/satz:{{version}}": *
#show: book.with(title: [Field guide])
#book-backmatter[
  = Acknowledgments
  Thank you to everyone who helped.
]
```

- body (content): unnumbered back-matter content
-> content: page and heading setup followed by `body`

<span id="book-index"></span>
## `book-index` ([`book/template.typ`](https://github.com/kylekahraman/satz/blob/main/book/template.typ))

```text
#let book-index(
  body,
  title: [Index],
  column-count: 2,
  gutter: 18pt,
  indent: 10pt,
  spacing: 3pt,
)
```

Start a fresh, two-column index with hanging entries.

Use one `book-index` call after the references and supply index entries as
paragraphs. The page counter continues from the preceding back-matter page.

```typst
#import "@preview/satz:{{version}}": *
#show: book.with(title: [Field guide])
#book-index(title: [Subject index])[Sampling, 12]
```

- body (content): index entries as paragraphs
- title (content): index heading; defaults to `[Index]`
- column-count (int): number of index columns; defaults to 2
- gutter (length): space between columns; defaults to 18pt
- indent (length): continuation-line indent for each entry; defaults to 10pt
- spacing (length): space between index entries; also sets paragraph
  spacing inside each hanging-indent entry; defaults to 3pt

<span id="exercise"></span>
## `exercise` ([`book/components.typ`](https://github.com/kylekahraman/satz/blob/main/book/components.typ))

```text
#let exercise(body, kind: "Core", grid: none)
```

A numbered exercise followed by a writing grid.

Requires the book class; use it inside `book-mainmatter[...]`. Exercise
numbers restart at each numbered level-one heading. Attach a Typst label
immediately after the call when a solution needs to link back to it.

```typst
#import "@preview/satz:{{version}}": *
#show: book.with(title: [Field guide])
#exercise(kind: "Optional challenge")[
  Derive the standard error from the bootstrap distribution.
] <ex:bootstrap-se>
```

- body (content): the exercise prompt
- kind (str): text in parentheses after the number; defaults to `"Core"`.
  Matching is exact and case-sensitive.
- grid (length, none): answer-space height. `none` uses 20mm for the exact
  kind `"Core"` and 25mm for every other kind.

Book config controls group spacing with `book.exercise.grid-gap` (11pt),
the gap between a prompt and its answer grid, and
`book.exercise.group-gap` (20pt), the gap after each exercise. Both values
are lengths. `grid` overrides only the grid height; these config values
continue to control the surrounding spacing.

<span id="worked-example"></span>
## `worked-example` ([`book/components.typ`](https://github.com/kylekahraman/satz/blob/main/book/components.typ))

```text
#let worked-example(body, above: none, below: none, inset: none)
```

A worked example with a restrained label and indented content.

Requires the book class. The right inset is fixed at 20pt and the label is
always "Worked example".

```typst
#import "@preview/satz:{{version}}": *
#show: book.with(title: [Arithmetic])
#worked-example(inset: 20pt)[The mean of 2 and 4 is $(2 + 4) / 2 = 3$.]
```

- body (content): worked steps or a short worked calculation
- above (length, none): space before the block; `none` uses
  `config.book.worked-example.above` (26pt)
- below (length, none): space after the block; `none` uses
  `config.book.worked-example.below` (27pt)
- inset (length, none): left inset; `none` uses
  `config.book.worked-example.inset` (27pt). The right inset is fixed at
  20pt.

Book config can also set `book.worked-example.label-gap` (0pt),
`label-size` (9pt), and `body-size` (9pt). These control the gap under the
fixed label and the label/body text sizes. All six values are lengths;
explicit function arguments override the corresponding above/below/inset
config values.

<span id="analysis-note"></span>
## `analysis-note` ([`book/components.typ`](https://github.com/kylekahraman/satz/blob/main/book/components.typ))

```text
#let analysis-note(body, title: [In your analysis])
```

A short connection from the current topic to the reader's analysis.

```typst
#import "@preview/satz:{{version}}": *
#analysis-note[
  Compare this interval with the bootstrap interval below.
]
```

The block is unbreakable with fixed 8pt space above and below.

- body (content): the connection or prompt
- title (content): heading text; defaults to `[In your analysis]`

<span id="answer-grid"></span>
## `answer-grid` ([`book/components.typ`](https://github.com/kylekahraman/satz/blob/main/book/components.typ))

```text
#let answer-grid(height: 25mm, cell: 5mm, color: none, width: none)
```

A square writing grid whose cell size and height can be adjusted.

The grid always fills the available text width. Its lines remain vector
shapes. Despite its name, `width` controls the line thickness; there is no
separate grid-width argument.

```typst
#import "@preview/satz:{{version}}": *
#answer-grid(height: 30mm, cell: 4mm)
```

- height (length): grid height; defaults to 25mm
- cell (length): square cell edge length; must be positive; defaults to 5mm
- color (color, none): line color; `none` uses the book's fixed grid color
  (`#D2D2D2`)
- width (length, none): line thickness; `none` uses the book's fixed
  0.2pt grid width. Neither default is configurable through `book` config.
