---
title: "Research journals"
---

[All functions](/satz/reference/api/) · [Configuration](/satz/reference/configuration/) · [Setup](/satz/getting-started/setup/)

These signatures describe Satz {{version}}, the published package. The [tutorials](/satz/) use the same version.

<a id="journal-entry"></a>
## `journal-entry` ([`journal/template.typ`](https://github.com/kylekahraman/satz/blob/main/journal/template.typ))

```text
#let journal-entry(
  title: "",
  date: "",
  keywords: "",
  body,
  config: (:),
  theme: "neutral",
)
```

One journal entry: title, date, keywords, and notes.

You get a heading, date and keyword badges, and a running header that keeps
showing the title and date on later pages. Checklists work with
`- [ ] todo` and `- [x] done`. Journal entries use ISO B5 paper by default.

```typst
#import "@preview/satz:{{version}}": *
#journal-index()
#journal-entry(
  title: "Pilot run",
  date: "2026-10-27",
  keywords: "DCM, working memory",
)[
  - [ ] Check the model comparison.
]
```

- title (str): entry title, empty by default
- date (str): `YYYY-MM-DD` or `DD/MM/YY` / `DD/MM/YYYY`, optionally
  preceded by a weekday; defaults to an empty date for drafts
- keywords (str): comma-separated keywords, e.g. `"MEG, ICA"`. Defaults to empty.
- body (content): your notes
- theme (str, none): `neutral` (default), `slate`, `soft-jade`, `soft-slate`, `warm-editorial`,
  `plum`, or `soft-rose`; explicit config overrides win
- config (dictionary): defaults to `(:)`. Nested overrides merge recursively.
  Pass matching config to the index separately. Entries supply their own headers and disable heading numbering. Use `decorative.header-size` for the running title and `journal.header-below` for the gap before notes. Footer format `"-1-"` adds dashes, otherwise the page number is plain.

**Template defaults**
Default to `theme: "neutral"`; `page.paper: "iso-b5"`; margins `(left: 2cm, right: 2cm, top: 2.5cm, bottom: 2.5cm)`; body `Libertinus Serif 11pt`, `0.65em` leading, no hyphenation, justified; h1 `16pt`, h2 `12pt`, h3/h4 `11pt`; date `10pt`, running header `9pt`, footer `10pt`; list gap `0.65em`; black-on-white palette. Use `decorative.header-size` for running titles and `typography.list-spacing` for lists.

<details>
<summary>Shared settings and defaults</summary>

Template values above take precedence over the baseline below.
The document class styles tables with `tables.font-size` and `tables.inset`.
Configure callouts and scientific table captions on their components.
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

**`journal`**
- `header-below` (length; `1.5em`): gap after the full entry heading/date block and before the notes.
- `running-gutter` (length; `1em`): gap between columns in a running header.
- `running-leading` (length; `0.35em`): line gap in a multi-line running header.
- `running-header-size` (length; `9pt`): reserved for compatibility. Entries use `decorative.header-size`.
- `date-size` (length; `10pt`): journal date text size.
- `keywords-size` (length; `9pt`): journal keyword text size. Journal lists use the shared `typography.list-spacing` setting.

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

<span id="journal-index"></span>
## `journal-index` ([`journal/template.typ`](https://github.com/kylekahraman/satz/blob/main/journal/template.typ))

```text
#let journal-index(config: (:), theme: "neutral")
```

The index of all entries, grouped by month.

Every `journal-entry` contributes a `<journal-item>`; the index lists date,
title, and page with a dotted line and clickable link. Put the index before
your entries. Typst resolves them at compile time. The fixed heading is
English "Index"; undated entries appear under "Undated"; month headings gain
a year only when the journal spans multiple years.

```typst
#import "@preview/satz:{{version}}": *
#journal-index(config: (page: (paper: "a4")))
#journal-entry(title: "Pilot run", date: "2026-10-27")[Notes]
```

- config (dictionary): partial overrides merge recursively. The index
  validates shared keys but uses only these seven settings. Pass the same
  config to each entry if you want matching pages.
  - `page.paper` (str): paper format, default `"iso-b5"`
  - `page.margin` (dictionary): 2cm left and right, 2.5cm top and bottom
  - `typography.font` (str): text family, default `"Libertinus Serif"`
  - `typography.size` (length): entry list size, default 11pt
  - `colors.bg-paper` (color): page background, neutral default white
  - `colors.text-main` (color): dates and titles, neutral default black
  - `colors.brand-primary` (color): headings and page numbers, neutral
    default black. Month headings have a fixed size of 13pt.
- theme (str, none): `neutral` (default), `slate`, `soft-jade`, `soft-slate`, `warm-editorial`,
  `plum`, or `soft-rose`; explicit config overrides win

<span id="remember"></span>
## `remember` ([`journal/components.typ`](https://github.com/kylekahraman/satz/blob/main/journal/components.typ))

```text
#let remember(body)
```

A blue box for things you want to keep in mind.

The label and colors are fixed for now, so the box is not theme-aware.

```typst
#import "@preview/satz:{{version}}": *
#remember[ICA needs raw, non-interpolated data.]
```

- body (content): the note to retain

<span id="question"></span>
## `question` ([`journal/components.typ`](https://github.com/kylekahraman/satz/blob/main/journal/components.typ))

```text
#let question(body)
```

An orange box for open questions.

The label and colors are fixed for now, so the box is not theme-aware. Use it
to keep unresolved questions visible during review.

```typst
#import "@preview/satz:{{version}}": *
#question[Why did the EOG check flag component 3?]
```

- body (content): the unresolved question
