---
title: "DFG and NWO forms"
---

[All functions](/satz/reference/api/) · [Configuration](/satz/reference/configuration/) · [Setup](/satz/getting-started/setup/)

These signatures describe Satz {{version}}, the published package. The [tutorials](/satz/) use the same version.

<span id="dfg-proposal"></span>
## `dfg-proposal` ([`dfg-proposal/dfg.typ`](https://github.com/kylekahraman/satz/blob/main/dfg-proposal/dfg.typ))

```text
#let dfg-proposal(
  applicant: [], project: [], language: "english", max-pages: 17,
  form-date: "09/26", check-pages: true, config: (:), doc,
)
```

DFG form 53.01 project description, revision 09/26, in German or English.

Uses Arial 11pt, four numbered heading levels, and no contents or cover page.
`dfg-supplement()` starts the separately counted eight-page second part.
By default compilation fails when either part exceeds its allowance.

```typst
#import "@preview/satz:{{version}}": *
#show: dfg-proposal.with(
  applicant: [Alex Example, Example University],
  project: [A small example project],
)
= Starting point
= Objectives
= Publications
#dfg-supplement()
= Research data
= Ethics
```

- doc (content): numbered project description including headings 1–5
- applicant (content): applicant and institution block; defaults to empty
- project (content): project title block; defaults to empty
- language (str): `"english"` (default) or `"german"`
- max-pages (int): first-part page limit; defaults to 17. Sections 1–3 use
  this limit; sections 4–5 always use the eight-page supplement limit
- form-date (str): displayed DFG form date; defaults to `"09/26"`
- check-pages (bool): fail compilation on an overlength draft when true
  (default); set false for a working draft
- config (dictionary): defaults to `(:)`. Nested overrides merge recursively.
  The DFG preset also accepts page.header-ascent and decorative.list-indent, list-body-indent, list-spacing and list-block-spacing. Explicit config overrides the form preset.

**Template defaults**
DFG form 53.01 (09/26), A4, margins `(left: 25mm, right: 20mm, top: 25mm, bottom: 15mm)`; Arial `11pt`, form-specific leading, four-level numbering `"1.1.1.1"`; no contents/lists; black text/links; left captions.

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

<span id="dfg-supplement"></span>
## `dfg-supplement` ([`dfg-proposal/dfg.typ`](https://github.com/kylekahraman/satz/blob/main/dfg-proposal/dfg.typ))

```text
#let dfg-supplement()
```

Begin the separately counted second part of a DFG project description.

Place this call exactly once inside `doc`, immediately before the level-one
heading for section 4. It inserts a page break and resets the displayed page
number to 1 for sections 4–5. Heading numbering continues from section 3;
the DFG running header and page-limit check switch to the fixed eight-page
supplement allowance. The `dfg-proposal` wrapper checks both parts when
`check-pages` is enabled.

```typst
#import "@preview/satz:{{version}}": *
#show: dfg-proposal.with()
= Starting point
= Objectives
= Publications
#dfg-supplement()
= Research data
= Ethics
```

- arguments: none
-> content: page break and metadata marker used by `dfg-proposal`

<span id="dfg-publications"></span>
## `dfg-publications` ([`dfg-proposal/dfg.typ`](https://github.com/kylekahraman/satz/blob/main/dfg-proposal/dfg.typ))

```text
#let dfg-publications(source: none, size: 9pt, style: "apa", ..args)
```

Render the publications bibliography without adding another heading.

Place it under the ordinary level-one publications heading. With
`proposal-citations`, omit `source` and this delegates to
`proposal-publications()`, preserving highlighted entries.

The example uses a `references.bib` file containing the key `pilot`.

```typst
#import "@preview/satz:{{version}}": *
= Publications
#show: proposal-citations.with(read("references.bib"))
See @pilot.
#dfg-publications()
```

- source (str, none): bibliography path; `none` uses `proposal-citations`
- size (length): bibliography text size, at least 9pt; defaults to 9pt
- style (str): CSL style for a direct `bibliography()` call; defaults to `"apa"`
- ..args: one positional bibliography path or native `bibliography` options

<span id="nwo-proposal"></span>
## `nwo-proposal` ([`nwo-proposal/template.typ`](https://github.com/kylekahraman/satz/blob/main/nwo-proposal/template.typ))

```text
#let nwo-proposal(
  scheme: "veni", domain: "science", stage: "pre", year: 2026,
  applicant: [], title: [], config: (:), body,
)
```

NWO Talent Programme application layout using an explicit checked profile.

Ordinary headings continue to work. There is no cover, contents, or page
counter reset. Pages have a stable current/total header from page 1. This is
a source-checked authoring aid, not universal submission certification.

```typst
#import "@preview/satz:{{version}}": *
#show: nwo-proposal.with(
  scheme: "veni",
  domain: "science",
  stage: "pre",
  applicant: [Alex Example],
  title: [Example research idea],
)
= Research idea
#nwo-text("research-idea", "A short plain-text response.")
```

- scheme (str): `"veni"` (default), `"vidi"`, or `"vici"`
- domain (str): `"science"` (default), `"ssh"`, `"aes"`, or `"zonmw"`
- stage (str): `"pre"` (default) or `"full"`. In 2026, only Vici full
  proposals are represented; other full-proposal forms fail explicitly
- year (int): source-checked form year; must be 2026
- applicant (content, str): applicant block; defaults to empty
- title (content, str): proposal title; defaults to empty
- body (content): the application sections
- config (dictionary): defaults to `(:)`. Nested overrides merge recursively.
  NWO supports page.header-ascent. Profile typography varies with the selected scheme and stage; explicit config overrides profile values.

**Template defaults**
Only source-checked 2026 profiles; A4 with `25mm` margins; Arial, 9.5pt pre-proposal or 10pt Vici full form; no contents/lists; black text/links. Form profile controls remaining typography and page budget.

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

<span id="nwo-profile"></span>
## `nwo-profile` ([`nwo-proposal/profiles.typ`](https://github.com/kylekahraman/satz/blob/main/nwo-proposal/profiles.typ))

```text
#let nwo-profile(scheme: "veni", domain: "science", stage: "pre", year: 2026)
```

Return the source and constraints for a supported NWO form.

Published 2026 pre-proposals and Vici full proposals are represented.
Unavailable combinations fail explicitly instead of inventing rules.

```typst
#import "@preview/satz:{{version}}": *
#let profile = nwo-profile(scheme: "vici", stage: "full")
#profile.domain-name
```

- scheme (str): `"veni"` (default), `"vidi"`, or `"vici"`
- domain (str): `"science"` (default), `"ssh"`, `"aes"`, or `"zonmw"`
- stage (str): `"pre"` (default) or `"full"`
- year (int): source-checked year; must be 2026
-> dictionary: `scheme`, `domain`, `domain-name`, `stage`, `year`, `source`,
  `size`, and `limits`. `limits` maps each word-limited field to `(min:, max:)`.

<span id="nwo-text"></span>
## `nwo-text` ([`nwo-proposal/components.typ`](https://github.com/kylekahraman/satz/blob/main/nwo-proposal/components.typ))

```text
#let nwo-text(field, response)
```

Check a plain-text response against the chosen form's word limits.

Counts whitespace-separated words, then prints the response and its count.
For rich content with figures or citations, use ordinary markup and verify
the full official word count, including all counted material, externally.
Must be called inside `nwo-proposal`.

```typst
#import "@preview/satz:{{version}}": *
#show: nwo-proposal.with(scheme: "veni", stage: "pre")
#nwo-text("research-idea", "I designed the analysis and wrote the software.")
```

- field (str): a limit key from the active profile. Pre-proposals use
  `academic-profile`, `key-output`, `research-culture`, `research-idea`, or
  `special-circumstances`; Vici full proposals use `scientific-summary`,
  `public-summary-nl`, or `public-summary-en`
- response (str): plain-text response; rich content is rejected

<span id="nwo-key-output"></span>
## `nwo-key-output` ([`nwo-proposal/components.typ`](https://github.com/kylekahraman/satz/blob/main/nwo-proposal/components.typ))

```text
#let nwo-key-output(reference: [], output-type: [], contribution: [], indicators: (), urls: (), open-access: none)
```

A narrative-CV key output with explicit contribution.

Bibliographic reference, URL, type, and indicators are separated from the
narrative so authors can apply the form's exclusions when counting key-output
words. Must be used inside `nwo-proposal`; at most ten key outputs per document.

```typst
#import "@preview/satz:{{version}}": *
#nwo-key-output(
  reference: [Example et al. (2026). Example paper.],
  output-type: [Journal article],
  contribution: [Designed the study and analysed the data.],
  urls: ("https://example.org/paper",),
)
```

- reference (content, str): bibliographic reference; defaults to empty
- output-type (content, str): output type; defaults to empty
- contribution (content, str): explicit contribution; defaults to empty
- indicators (array of content, str): up to three indicators
- urls (array of str): up to two URLs (output and open-access copy)
- open-access (bool, none): open-access status; `none` prints "Yes / No"

<span id="nwo-page-budget"></span>
## `nwo-page-budget` ([`nwo-proposal/components.typ`](https://github.com/kylekahraman/satz/blob/main/nwo-proposal/components.typ))

```text
#let nwo-page-budget(key, max-pages: 14, body)
```

Check a bounded section's vertical extent, including its own headings.

Use a unique key and include every figure or table inside the scope.
Page-wide floats or placed content escaping the scope need separate visual
review. Fractional limits (e.g. Vici impact 2.5 pages) use the configured
text height. Must be called inside `nwo-proposal`.

```typst
#import "@preview/satz:{{version}}": *
#show: nwo-proposal.with()
#nwo-page-budget("summary", max-pages: 1)[
  = Summary
  Describe the project here.
]
```

- key (str): unique, non-empty section key used for the internal labels
- max-pages (int, float): allowed extent; defaults to 14
- body (content): the bounded section, including headings
