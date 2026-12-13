---
title: "Reports, articles and covers"
---

[All functions](/satz/reference/api/) · [Configuration](/satz/reference/configuration/) · [Development setup](/satz/guides/development/)

These signatures describe Satz 0.2.1 in development. The [tutorials](/satz/) use published 0.2.0.

<span id="report"></span>
## `report` ([`report/template.typ`](https://github.com/kylekahraman/satz/blob/main/report/template.typ))

```text
#let report(body, config: (:), theme: report-defaults.theme)
```

#### Complete function documentation

<!-- Source docstring included -->



A report document class.

- body (content): your text
- config (dictionary): partial nested overrides, deep-merged with the report defaults.
  The shared schema and baseline values are documented once on the exported
  `defaults` dictionary; hover `satz.defaults` when using a namespace import.
  Reports disable the contents, figure list, and table list by default; set each
  `toc.depth`, `lof.depth`, or `lot.depth` to `none` to enable it.
  Reports default `figures.placement` to `auto`; use `figures: (placement: none)`
  to keep figures in source order. The report consumes shared page, typography,
  heading, line-number, link, caption, list, and bibliography settings; table
  settings are limited to inset and font-size. It validates but ignores `journal.*`,
  `decorative.*`, `page-footer.format`, the other table fields, `callouts.*`,
  `colors.bg-subtle`, and `colors.brand-accent`. See the [configuration reference](/satz/reference/configuration/) for the full shared schema and effective defaults.
- theme (str): palette applied before `config`, so explicit `config.colors`
  values take precedence. Choices: `neutral` (default), `slate`, `soft-jade`,
  `soft-slate`, `warm-editorial`, `plum`, `soft-rose`; `none` skips the
  named palette.

```example
#show: report.with(
  theme: "neutral",
  config: (
    page: (paper: "a4", margin: (x: 2.5cm, y: 2.5cm)),
    typography: (font: "Libertinus Serif", math-font: auto, size: 11pt),
    headings: (h1-size: 14pt),
    page-footer: (weight: "regular"),
    links: (url-color: blue),
    colors: (brand-primary: navy),
  ),
)
= Introduction
#lorem(100)
```

<span id="article"></span>
## `article` ([`article/template.typ`](https://github.com/kylekahraman/satz/blob/main/article/template.typ))

```text
#let article(title: none, authors: (), affiliations: (), abstract: none, date: none, config: (:), theme: "neutral", body)
```

#### Complete function documentation

<!-- Source docstring included -->



An article with a full-width title/author/abstract block and native columns.

Defaults to two columns, ordinary page numbering, and no automatic front
matter. Set `config: (page: (columns: 1))` for a one-column assignment or
article. Figures can span both columns with `scope: "parent", placement: top`.

```example
#show: article.with(
  title: [A short article],
  authors: ((name: "Alex Example", affiliations: (1,)),),
  affiliations: ("Example Institute",),
  abstract: [We test a small example.],
)
= Introduction
#lorem(80)
```

- title (str, content, none): article title
- authors (dictionary or array): one author record may be passed directly,
  e.g. `authors: (name: "Alex Example")`; multiple authors use an array of
  records, e.g. `authors: ((name: "Alex Example"), (name: "Sam Example"))`.
  Each record has a `name` and optional `affiliations`.
- affiliations (array of str, content): displayed in order. Author records
  reference them with one-based indices, e.g. `affiliations: (1, 2)`.
- abstract (content, none): full-width abstract
- date (str, content, none): optional date beneath the authors
- config (dictionary): partial nested overrides, deep-merged with article and shared
  defaults. The shared schema and baseline values are documented once on the exported
  `defaults` dictionary; hover `satz.defaults` when using a namespace import. Article
  defaults are two columns, 10pt body text, and unnumbered headings. See the
  [configuration reference](/satz/reference/configuration/) for other article-specific defaults.
- theme (str, none): `neutral` (default), `slate`, `soft-jade`, `soft-slate`,
  `warm-editorial`, `plum`, or `soft-rose`; explicit `config.colors` wins
- body (content): the article

<span id="custom"></span>
## `custom` ([`class.typ`](https://github.com/kylekahraman/satz/blob/main/class.typ))

```text
#let custom(
  kind: "report",
  theme: "neutral",
  config: (:),
  header: none,
  footer: none,
  body,
)
```

#### Complete function documentation

<!-- Source docstring included -->



Apply Satz's shared document styling to a document structure you write.

Prefer a named template when its structure fits: `report`, `article`,
`book`, or the journal and proposal templates. Use `custom` when you want
to write the structure yourself while reusing Satz's page, typography,
heading, link, and outline settings.

```example
#show: custom.with(
  kind: "thesis",
  config: (
    typography: (font: "STIX Two Text", math-font: "STIX Two Math", size: 11pt),
    page: (paper: "a5"),
  ),
)
= My document
I choose the structure and content.
```

- kind (str): behavior preset. `"report"` and `"thesis"` support page
  numbering and optional contents/LoF/LoT; `"thesis"` is currently
  otherwise identical to `"report"`. `"journal"` disables heading numbering
  and colored internal links. `"article"`, `"book"`, and `"proposal"` add no
  front matter. Defaults to `"report"`.
- config (dictionary): partial nested overrides, deep-merged with the shared defaults.
  The shared schema and baseline values are documented once on the exported `defaults`
  dictionary; hover `satz.defaults` when using a namespace import. Custom documents
  default to no contents, figure list, or table list; set their depth to `none` to
  enable them. The selected `kind` changes front matter, numbering, and other behavior; see the [configuration reference](/satz/reference/configuration/)
  for kind-specific defaults.
- theme (str, none): `neutral` (default), `slate`, `soft-jade`, `soft-slate`,
  `warm-editorial`, `plum`, or `soft-rose`. Explicit `config.colors` and
  `config.links` values override the selected palette.
- header (none, content): replaces Satz's automatic running header
- footer (none, content): replaces Satz's automatic alternating page footer
- body (content): your document structure

<span id="cover-page"></span>
## `cover-page` ([`cover.typ`](https://github.com/kylekahraman/satz/blob/main/cover.typ))

```text
#let cover-page(
  config: (:),
  logos: none,
  body: none,
  footer: none,
  footer-left: none,
  layout: auto,
  theme: "neutral",
  title: none,
  subtitle: none,
  author: none,
  date: none,
  keywords: none,
  supervisors: none,
)
```

#### Complete function documentation

<!-- Source docstring included -->



Build an optional cover page, either from title fields or from custom content.

This is a component, not a document template: place it before `report`, or
anywhere else a cover is wanted. It has no implicit connection to another
template's `config` or `theme`; pass those values explicitly when the cover
should share the document appearance.

Your arguments choose the mode. Pass `title:` to generate a title page from
fields, or pass `body:` to supply the whole cover yourself. `body:` wins when
both are given. Passing neither fails the call.

`layout` selects the generated title template:

- `"research"` aligns the title block left and adds a vertical accent rule.
  This is the default for generated titles. A custom body defaults to the centered classic layout.
- `"minimal"` centers a spare title block.

Appearance precedence is cover defaults, then the selected cover `theme`,
then `config`. `config` may contain normal shared Satz settings, but the
cover consumes only `page.paper`, `page.margin`, `typography.font`,
`typography.size`, and `colors.bg-paper`, `brand-primary`, `brand-accent`,
`text-main`, and `text-muted`. Other valid shared settings are accepted and
ignored. Known config groups are validated for misspelled keys.

```typst
#let theme = "soft-jade"
#let shared = (typography: (font: "EB Garamond"),)
#cover-page(title: [Field notes], layout: "research", theme: theme, config: shared)
#show: report.with(theme: theme, config: shared)
= Introduction
```

- title (content, str): required for a generated cover
- subtitle (content, str, none): optional line beneath the title
- author (content, str, none): optional author line
- date (content, str, none): date in the title block; a centered cover also
  places it at the bottom unless `footer` replaces it
- keywords (content, str, none): optional keywords in the title block
- supervisors (array of str, none): optional names at bottom left
- logos (content, none): optional content at the top left
- body (content, none): your own cover content; replaces generated fields
- footer (content, none): optional bottom-center content
- footer-left (content, none): optional bottom-left content; replaces
  `supervisors`
- layout (str, auto): `auto` chooses `"research"` for titles and `"classic"` for custom bodies. Use `"minimal"` for centered titles.
- theme (str): `neutral` (default), `slate`, `soft-jade`, `soft-slate`,
  `warm-editorial`, `plum`, or `soft-rose`
- config (dictionary): partial nested overrides merged after cover defaults and
  selected theme colors. The exported `defaults` dictionary documents the shared
  schema and baseline values. Covers use `page.paper`, `page.margin`,
  `typography.font`, `typography.size`, and the five cover color keys; other
  shared keys are accepted and ignored. See the
  [configuration reference](/satz/reference/configuration/)
  for effective cover values.
