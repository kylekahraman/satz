---
title: "How Satz functions fit together"
description: "Understand show-rule templates, components, and helpers so you know where settings belong."
---

Satz uses a few call shapes. The shape tells you where to put appearance
settings and where the call belongs in the file.

## Three kinds of calls

| Kind | What it does | Examples | Typical call |
| --- | --- | --- | --- |
| Document template | Applies page layout, heading styles, and document furniture to the content that follows | `report`, `article`, `letter`, `journal-entry`, `research-proposal`, `dfg-proposal`, `nwo-proposal`, `complaint`, `guest-contract`, `book`, `custom` | `#show: report.with(config: (...))` |
| Content component | Returns content to place at the call site | `cover-page`, `callout`, `satz-figure`, `scientific-table`, `placeholder`, `journal-index`, `book-contents`, `proposal-budget`, `proposal-gantt`, `exercise` | `#callout[Read this note.]` |
| Show-rule helper | Changes how matching content in its scope is rendered | `scientific-tables` | `#show: scientific-tables.with(breakable: true)` |

A few helpers return data instead of content or layout. `merge`, `defaults`,
`theme-config`, and `nwo-profile` are used inside settings, show rules, or code
expressions.

## Start with one document template

A document template is a show rule. It receives the content below it and sets
the document-wide layout for that content:

```typst
#import "@preview/satz:{{version}}": report

#show: report.with(
  config: (toc: (depth: 2)),
)

= Introduction

The show rule styles this heading and the paragraphs that follow.
```

Keep one document template per document. Put content components before the show
rule when they belong outside its body, such as a cover page. Put components
inside the body when they are part of the text, such as a callout, table, or
figure.

Use `custom` instead of a named template when you supply your own structure
but still want Satz's shared page, heading, and paragraph styling.

## Components do not inherit document settings

A component has its own arguments. It does not read the settings from a
document template unless you pass matching values to both. This matters for
covers and journal indexes in particular:

```typst
#let theme = "soft-jade"
#let shared = (typography: (font: "EB Garamond"),)

#cover-page(
  layout: "research",
  title: [Field Notes],
  theme: theme,
  config: shared,
)

#show: report.with(theme: theme, config: shared)
```

If the appearance should match, pass the same `theme` and `config` to the
component and the document template. See the
[cover page guide](/satz/getting-started/cover-page/) and the
[configuration reference](/satz/reference/configuration/) for the fields each
component consumes.

## Show-rule helpers stay inside a template

A show-rule helper changes how existing content renders. It does not create a
page layout or a document class, so place it inside a document template:

```typst
#import "@preview/satz:{{version}}": report, scientific-tables

#show: report.with()
#show: scientific-tables.with(breakable: true)

= Results

#figure(
  table(columns: (auto, auto), table.header([Measure], [Value]), [A], [0.8]),
  caption: [Measured values.],
)
```

The helper styles matching table figures below it. The `breakable` argument
lets the figure continue across pages; omit it to keep figures together.

## Where settings go

| Setting | Put it here |
| --- | --- |
| Document title, author, date, subject, or sender | Named arguments of the document template or component |
| Font, size, margins, heading spacing, colors | `theme` and `config` on the document template |
| Matching component appearance | The same `theme` and `config` on the component |
| Local choice for one figure, table, or callout | Direct arguments of that component |
| Contents, figure lists, table lists | `config` on the document template |

Nested `config` dictionaries are deep-merged with defaults. Arrays, scalars,
and non-dictionary values replace the default value. Known config groups reject
misspelled keys. The [API reference](/satz/reference/api/) lists exact function
arguments, and the [configuration reference](/satz/reference/configuration/)
lists shared fields and defaults.

## Next steps

- [Choose a template](/satz/reference/templates/) for the full list of document types.
- [Add a cover page](/satz/getting-started/cover-page/) for a component placed before the document show rule.
- [Update a document to Satz 0.2.1](/satz/guides/migrating-to-0-2-1/) when moving an existing project.
- [Read the changelog](/satz/changelog/) for release history.
