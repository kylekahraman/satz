---
title: "Research journals"
---

[All functions](/satz/reference/api/) · [Configuration](/satz/reference/configuration/) · [Development setup](/satz/guides/development/)

These signatures describe Satz 0.2.1 in development. The [tutorials](/satz/) use published 0.2.0.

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

#### Complete function documentation

<!-- Source docstring included -->



One journal entry: title, date, keywords, and notes.

You get a heading, date and keyword badges, and a running header that keeps
showing the title and date on later pages. Checklists work with
`- [ ] todo` and `- [x] done`. Journal entries use ISO B5 paper by default.

```example
#journal-index()
#journal-entry(
  title: [Pilot run],
  date: "2026-10-27",
  keywords: "DCM, working memory",
)[
  - [ ] Check the model comparison.
]
```

- title (str): entry title; inserted verbatim
- date (str): `YYYY-MM-DD` or `DD/MM/YY` / `DD/MM/YYYY`, optionally
  preceded by a weekday; empty is allowed for drafts
- keywords (str): comma-separated keywords, e.g. `"MEG, ICA"`; inserted
  verbatim
- body (content): your notes
- config (dictionary): partial nested overrides, deep-merged with journal and shared
  defaults. The shared schema and baseline values are documented once on the exported
  `defaults` dictionary; hover `satz.defaults` when using a namespace import. Journal
  entries use ISO B5 paper, 2cm side margins, and journal-specific metadata and heading
  defaults. See the [configuration reference](/satz/reference/configuration/) for other journal-specific defaults.
- theme (str, none): `neutral` (default), `slate`, `soft-jade`, `soft-slate`, `warm-editorial`,
  `plum`, or `soft-rose`; explicit config overrides win

<span id="journal-index"></span>
## `journal-index` ([`journal/template.typ`](https://github.com/kylekahraman/satz/blob/main/journal/template.typ))

```text
#let journal-index(config: (:), theme: "neutral")
```

#### Complete function documentation

<!-- Source docstring included -->



The index of all entries, grouped by month.

Every `journal-entry` contributes a `<journal-item>`; the index lists date,
title, and page with a dotted line and clickable link. Put the index before
your entries. Typst resolves them at compile time. The fixed heading is
English "Index"; undated entries appear under "Undated"; month headings gain
a year only when the journal spans multiple years.

- config (dictionary): partial nested overrides, deep-merged with journal and shared
  defaults. The shared schema and baseline values are documented once on the exported
  `defaults` dictionary; hover `satz.defaults` when using a namespace import. The index
  uses ISO B5 paper and 2cm side margins; see the [configuration reference](/satz/reference/configuration/) for effective
  values and journal-specific defaults.
- theme (str, none): `neutral` (default), `slate`, `soft-jade`, `soft-slate`, `warm-editorial`,
  `plum`, or `soft-rose`; explicit config overrides win

<span id="remember"></span>
## `remember` ([`journal/components.typ`](https://github.com/kylekahraman/satz/blob/main/journal/components.typ))

```text
#let remember(body)
```

#### Complete function documentation

<!-- Source docstring included -->



A blue box for things you want to keep in mind.

The label and colors are fixed for now, so the box is not theme-aware.

```example
#remember[ICA needs raw, non-interpolated data.]
```

- body (content): the note to retain

<span id="question"></span>
## `question` ([`journal/components.typ`](https://github.com/kylekahraman/satz/blob/main/journal/components.typ))

```text
#let question(body)
```

#### Complete function documentation

<!-- Source docstring included -->



An orange box for open questions.

The label and colors are fixed for now, so the box is not theme-aware. Use it
to keep unresolved questions visible during review.

```example
#question[Why did the EOG check flag component 3?]
```

- body (content): the unresolved question
