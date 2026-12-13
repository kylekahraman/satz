---
title: "Figures, tables and text"
---

[All functions](/satz/reference/api/) · [Configuration](/satz/reference/configuration/) · [Development setup](/satz/guides/development/)

These signatures describe Satz 0.2.1 in development. The [tutorials](/satz/) use published 0.2.0.

<span id="satz-figure"></span>
## `satz-figure` ([`class.typ`](https://github.com/kylekahraman/satz/blob/main/class.typ))

```text
#let satz-figure(body, caption: none, short-caption: none, ..args)
```

#### Complete function documentation

<!-- Source docstring included -->



Show a long caption under the figure, a short one in the List of Figures.

Typst's List of Figures normally repeats the full caption. This component
stores the long text as `<satz-long>` metadata and gives the figure the short
caption, so the list stays compact. Satz's document class restores the long
caption when it draws the figure. Without `short-caption`, it behaves like a
normal `figure`.

- body (content): visible figure content
- caption (content, none): long caption shown below the figure
- short-caption (content, none): compact title for the List of Figures
- ..args: native `figure` arguments, including `placement` and `kind`. Pass
  `kind: table` when the body is a table so it enters the List of Tables.

```example
#satz-figure(
  rect(width: 8cm, height: 4cm, fill: luma(230)),
  caption: [Full description spanning several lines.],
  short-caption: [Empirical verification of Picard ICA],
) <fig:results>
```

<span id="scientific-table"></span>
## `scientific-table` ([`tables.typ`](https://github.com/kylekahraman/satz/blob/main/tables.typ))

```text
#let scientific-table(columns: 1, header: (), config: (:), ..args)
```

#### Complete function documentation

<!-- Source docstring included -->



Scientific table with repeated column headings and booktabs-style rules.

```example
#scientific-table(
  columns: 2,
  header: ([Method], [Score]),
  [Baseline], [0.71],
  [Proposed], [0.84],
)
```

- columns (positive int or non-empty array): column count or native Typst column widths, such as `(1fr, auto)`; defaults to 1
- header (array): non-empty array of header cells, one per column
- config (dictionary): partial overrides merged over the shared defaults.
  Hover the exported `defaults` dictionary for shared keys, types, meanings, and
  baseline values. This helper reads `tables.stroke`, `tables.inset`, and
  `tables.font-size`; other accepted values do not affect it. The merge helper
  does not validate unknown values.
- ..args: body cells positionally, plus native `table` arguments. Use
  `table.hline()` among the cells for deliberate group separators.

Inside a multi-page figure, also make the enclosing figure block breakable.

<span id="scientific-tables"></span>
## `scientific-tables` ([`tables.typ`](https://github.com/kylekahraman/satz/blob/main/tables.typ))

```text
#let scientific-tables(body, breakable: false, config: (:))
```

#### Complete function documentation

<!-- Source docstring included -->



Apply scientific table-figure layout with a document-level show rule.

Native figures and their labels retain numbering, references, and outlines.

```example
#show: scientific-tables.with(breakable: true)
#figure(table(...), caption: [Long table]) <tab:long>
```

- body (content): the document section whose table figures should be styled
- breakable (bool): allow table figures to continue across pages; defaults
  to false
- config (dictionary): partial overrides merged over the shared defaults.
  Hover the exported `defaults` dictionary for the shared schema. This rule reads
  `tables.caption-gap`, `tables.caption-position`, and `captions.size`; `breakable`
  independently controls whether matching table figures may span pages. Other
  accepted values do not affect this rule. The merge helper does not validate them.

<span id="placeholder"></span>
## `placeholder` ([`figures.typ`](https://github.com/kylekahraman/satz/blob/main/figures.typ))

```text
#let placeholder(width: 100%, height: 4cm, label: [Placeholder], config: (:))
```

#### Complete function documentation

<!-- Source docstring included -->



An empty labeled box for a figure that has not been drawn yet.

Use inside `figure` or `satz-figure` for a caption, numbering, and references.
The box itself does not create a figure or a List of Figures entry.

- width (relative, length): box width; defaults to 100%
- height (length): box height; defaults to 4cm
- label (content, str): centered text; defaults to "Placeholder"
- config (dictionary): nested style overrides. The box reads
  `colors.bg-subtle` (white), `colors.text-muted` (black),
  `colors.brand-primary` (black), and `captions.size` (10pt). For example,
  use `config: (colors: (brand-primary: blue), captions: (size: 9pt))`.
  Other valid shared and extension fields are accepted by the merge but do
  not affect the placeholder. The inner inset is fixed at 8pt.

```example
#figure(
  placeholder(width: 80%, height: 4cm, label: [Planned result plot]),
  caption: [Results will be inserted here.],
) <fig:planned>
```

The shared schema and baseline values are documented on the exported `defaults` dictionary. This helper uses only the four fields listed above.

<span id="callout"></span>
## `callout` ([`callouts.typ`](https://github.com/kylekahraman/satz/blob/main/callouts.typ))

```text
#let callout(body, title: none, config: (:), fill: auto, stroke: auto)
```

#### Complete function documentation

<!-- Source docstring included -->



Breakable explanatory box that retains the surrounding body line rhythm.

```example
#callout(title: [Note])[
  This paragraph keeps the document's baseline rhythm.
]
```

- body (content): box content
- title (content, none): optional bold heading inside the box
- config (dictionary): partial overrides merged over the shared defaults.
  Hover the exported `defaults` dictionary for shared keys, types, meanings, and
  baseline values. This helper reads `colors.bg-subtle`, `colors.brand-primary`,
  and `callouts.*`; other accepted values do not affect the callout. The merge
  helper does not validate unknown values.
- fill (color, auto): box fill. `auto` uses `config.colors.bg-subtle`.
- stroke (color, dictionary, none, auto): border. `auto` uses
  `config.colors.brand-primary` with the configured `callouts.stroke`;
  `none` removes the border; a color or stroke dictionary sets it directly.

<span id="citepre"></span>
## `citepre` ([`citation.typ`](https://github.com/kylekahraman/satz/blob/main/citation.typ))

```text
#let citepre(key, pre: none)
```

#### Complete function documentation

<!-- Source docstring included -->



Cite without brackets — `Author Year`, not `(Author, Year)`.

`@key` produces the bracketed form. `citepre` uses only the author and year
parts, optionally preceded by custom content. A `bibliography()` must exist in
the document for the citation to resolve.

```example
#citepre(<smith2020>, pre: [see ])
```

- key (label, str): bibliography key, e.g. `<smith2020>` or `"smith2020"`
- pre (none, content): optional content before the citation, e.g. `[see ]`

<span id="chapter-numbering"></span>
## `chapter-numbering` ([`chapter-numbering.typ`](https://github.com/kylekahraman/satz/blob/main/chapter-numbering.typ))

```text
#let chapter-numbering(body, chapter: 1, appendix: false)
```

#### Complete function documentation

<!-- Source docstring included -->



Scope figure, table, and equation numbers to a chapter or appendix.

The chapter number is captured in each element's numbering function, so a
reference from another chapter keeps the target's prefix. Put a chapter's
headings and content inside the scope. `chapter` is manual: nothing reads
the visible heading counter, so pass the chapter number yourself. Heading
numbering and chapter page breaks remain the document class's responsibility.

```example
#chapter-numbering(chapter: 1)[
  = Methods
  #figure(rect(), caption: [First figure]) <fig:methods>
]
#chapter-numbering(chapter: 2)[
  = Results
  See @fig:methods.
]
```

- body (content): headings and content belonging to this chapter
- chapter (int): positive chapter number used in prefixes; defaults to 1
- appendix (bool): use `"A.N"` figure/table prefixes and `"(A.N)"`
  equations, regardless of `chapter`; defaults to false

Only image figures, table figures, and equations are reset. Headings are not
renumbered by this component.

<span id="unnumbered-heading"></span>
## `unnumbered-heading` ([`headings.typ`](https://github.com/kylekahraman/satz/blob/main/headings.typ))

```text
#let unnumbered-heading(body, level: 1, outlined: true)
```

#### Complete function documentation

<!-- Source docstring included -->



Create an unnumbered heading while keeping Satz's normal heading style.

The heading remains in the outline by default, so it appears in the table
of contents. Pass `outlined: false` to keep it out of the outline.

```example
#unnumbered-heading(level: 1)[Acknowledgements]
```

- body (content): the heading text
- level (int): heading level from 1 to 6; defaults to 1
- outlined (bool): include the heading in outlines; defaults to true

<span id="theme-config"></span>
## `theme-config` ([`themes.typ`](https://github.com/kylekahraman/satz/blob/main/themes.typ))

```text
#let theme-config(name, config: (:))
```

#### Complete function documentation

<!-- Source docstring included -->



Select a document palette for any Satz template accepting `config`.

This returns a document palette, not a cover palette. A cover keeps its own
tinted paper unless its `config` explicitly overrides `colors.bg-paper`.

```typst
#let config = theme-config("soft-jade", config: (typography: (size: 11pt)))
```

- name (str, none): one of `neutral`, `slate`, `soft-jade`, `soft-slate`,
  `warm-editorial`, `plum`, or `soft-rose`; `none` returns `config` unchanged
- config (dictionary): nested overrides applied after the palette, so they
  win on matching keys. For example,
  `theme-config("soft-jade", config: (typography: (font: "STIX Two Text"),
  colors: (brand-primary: blue)))`. Theme colors replace the default
  document colors. Non-color keys and groups in `config` pass through
  unchanged; this function does not validate or alter them.

Neutral adds blue links (`#0563C1`); other themes match links to their
primary color. Unknown names fail with the list location.

The shared schema and baseline values are documented once on the exported `defaults` dictionary. This helper passes non-color config fields through unchanged.
