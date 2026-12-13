---
title: "Books and exercises"
---

[All functions](/satz/reference/api/) · [Configuration](/satz/reference/configuration/) · [Development setup](/satz/guides/development/)

These signatures describe Satz 0.2.1 in development. The [tutorials](/satz/) use published 0.2.0.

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

#### Complete function documentation

<!-- Source docstring included -->



A configurable book with a title page, front matter, contents, and main matter.

Common choices are direct arguments; less common layout details stay available
through `config`. Put preliminary pages before `book-contents()`, then place
numbered chapters inside `book-mainmatter[...]`.

```example
#import "@local/satz:0.2.1": book, book-contents, book-mainmatter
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
- accent (color, none): heading and component accent; defaults to `#23616B`
- ink (color, none): cover title and chapter-heading color; defaults to `#24313B`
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
- binding-correction (length): extra room at the binding edge; defaults to 5mm
- running-headers (str): `"bottom"` (default), `"top"`, or `"none"`.
  `config.book.running-headers` takes precedence over this direct argument
- config (dictionary): partial nested overrides, deep-merged after book defaults, the
  selected palette, and direct arguments. The shared schema and baseline values are
  documented once on the exported `defaults` dictionary; hover `satz.defaults` when
  using a namespace import. See the [configuration reference](/satz/reference/configuration/) for book-specific effective
  defaults and extension fields. Explicit `config` values win over direct arguments.
- body (content): preliminary pages and book structure

<span id="book-contents"></span>
## `book-contents` ([`book/template.typ`](https://github.com/kylekahraman/satz/blob/main/book/template.typ))

```text
#let book-contents(title: [Contents], depth: 1)
```

#### Complete function documentation

<!-- Source docstring included -->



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

#### Complete function documentation

<!-- Source docstring included -->



Begin the book's numbered main matter on a right-hand page.

This inserts a page break to the next recto page, resets the displayed page
number to Arabic `1`, resets the heading counter, and enables the book footer.
The main matter uses `headings.numbering` (the book default is `"1"`) unless
`numbering` supplies a Typst heading-numbering pattern override. Level-two
headings remain unnumbered.
Place front matter and `book-contents()` before this call; place appendices
or back matter after the main matter.

```typst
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

#### Complete function documentation

<!-- Source docstring included -->



Start lettered appendices while keeping Arabic page numbers.

Resets the heading counter and switches level-one heading numbering to
uppercase letters (`A`, `B`, …). Page numbering remains Arabic and continues
from the preceding content. Figure, table, and equation counters are not
reset or lettered automatically; call `chapter-numbering(appendix: true)`
inside the appendix when those numbers should include appendix letters.
Place appendices after `book-mainmatter`; use `book-backmatter` for any later
unnumbered sections.

```typst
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

#### Complete function documentation

<!-- Source docstring included -->



Begin unnumbered back matter after appendices, solutions, or references.

Inserts a weak page break so existing page flow is preserved when possible,
disables numbering on headings that follow, and keeps Arabic page numbers
with the book footer. It does not reset the page counter or add entries to
the contents. Use this wrapper for material such as acknowledgments, notes,
or a bibliography that should follow the numbered chapters.

```typst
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

#### Complete function documentation

<!-- Source docstring included -->



Start a fresh, two-column index with hanging entries.

Use one `book-index` call after the references and supply index entries as
paragraphs. The page counter continues from the preceding back-matter page.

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

#### Complete function documentation

<!-- Source docstring included -->



A numbered exercise followed by a writing grid.

Requires the book class; use it inside `book-mainmatter[...]`. Exercise
numbers restart at each numbered level-one heading. Attach a Typst label
immediately after the call when a solution needs to link back to it.

```example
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

#### Complete function documentation

<!-- Source docstring included -->



A worked example with a restrained label and indented content.

Requires the book class. The right inset is fixed at 20pt and the label is
always "Worked example".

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
fixed label and the label/body text sizes. All five values are lengths;
explicit function arguments override the corresponding above/below/inset
config values.

<span id="analysis-note"></span>
## `analysis-note` ([`book/components.typ`](https://github.com/kylekahraman/satz/blob/main/book/components.typ))

```text
#let analysis-note(body, title: [In your analysis])
```

#### Complete function documentation

<!-- Source docstring included -->



A short connection from the current topic to the reader's analysis.

```example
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

#### Complete function documentation

<!-- Source docstring included -->



A square writing grid whose cell size and height can be adjusted.

The grid always fills the available text width. Its lines remain vector
shapes. Despite its name, `width` controls the line thickness; there is no
separate grid-width argument.

- height (length): grid height; defaults to 25mm
- cell (length): square cell edge length; must be positive; defaults to 5mm
- color (color, none): line color; `none` uses the book's fixed grid color
  (`#D2D2D2`)
- width (length, none): line thickness; `none` uses the book's fixed
  0.2pt grid width. Neither default is configurable through `book` config.
