# Cover page API

## Satz 0.2.1

```typst
#cover-page(title: [Field notes])
#cover-page(title: [Field notes], layout: "minimal")
#cover-page(body: [My own cover])
```

Use `cover-page` for new documents. With `layout: auto`, a title gets the
left-aligned research layout and a custom body gets the centered classic
layout. A body takes precedence over generated fields. The classic layout
requires a body. The minimal layout centers a generated title.

Satz still exports `cover-themes`, `research-cover` and `minimal-cover`.
The two shortcuts preserve 0.2.0 calls. Both generated and custom covers
accept `logos`, `footer` and `footer-left`.

## Open questions

1. **The `body:` slots.** `logos`, `footer`, and `footer-left` survive. Decide
   later whether to keep them, or delete them and publish a short `body:`
   recipe instead. Cost of keeping: about 12 lines.
2. **No implicit inheritance.** A cover cannot read a later `report`'s `theme`
   or `config`. Typst state cannot fix this: the cover precedes the state
   update, and `state.get()` reads the value at that point in document order.
   Only a wrapper that renders both, such as `report(cover: ...)`, could. That
   couples the component to one template and loses "cover anywhere".
   Current answer: pass `theme` and `config` explicitly to both.
3. **Global configuration.** `#let shared = (...)` passed to every call is real
   boilerplate. Typst has no global configuration and a package cannot inject
   `set` rules. A `setup` show rule that stores config in state is possible,
   but it conflicts with a cover that must set its own page and it breaks
   `#show` composition. Not scheduled.
4. **Preprint and IEEE presets.** The "arXiv look" is Computer Modern, single
   column, roughly one-inch margins. It is reproducible with
   `article(config: (page: (columns: 1), typography: (font: "New Computer
   Modern")))`. IEEE needs a real template: Times metrics, fixed margins,
   `Abstract—` run-in, Index Terms, Roman-numeral headings, caption rules.
   Build either one only when a document actually needs it.

## Known rough edges

- A cover does not match its report unless both receive the same `theme` and
  the same `config`. A mismatched font or margin is easy to miss.
- `#let shared = (...)` plus `config: (: ..shared, key: ...)` is enough. The
  exported `merge` is not required for the common case.
- `tools/journal/runtime/` is a pinned snapshot with a recorded source revision.
  It still contains the old cover API. Regenerate it or leave it pinned on
  purpose; do not hand-edit it.
- `docs/archive/research-connectome.typ` refers to the old `research-cover` in a
  comment. Archived, ignored.

## Files that describe this API

`cover.typ`, `lib.typ`, `README.md`, `CHANGELOG.md`,
`docs/site/getting-started/cover-page.md`,
`docs/site/reference/api.md`, `docs/site/reference/templates.md`,
`docs/site/reference/configuration.md`, `docs/configuration-reference.md`.

Change one, check the others.
