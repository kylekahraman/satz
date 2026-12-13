---
title: "DFG and NWO forms"
---

[All functions](/satz/reference/api/) · [Configuration](/satz/reference/configuration/) · [Development setup](/satz/guides/development/)

These signatures describe Satz 0.2.1 in development. The [tutorials](/satz/) use published 0.2.0.

<span id="dfg-proposal"></span>
## `dfg-proposal` ([`dfg-proposal/dfg.typ`](https://github.com/kylekahraman/satz/blob/main/dfg-proposal/dfg.typ))

```text
#let dfg-proposal(
  applicant: [], project: [], language: "english", max-pages: 17,
  form-date: "09/26", check-pages: true, config: (:), doc,
)
```

#### Complete function documentation

<!-- Source docstring included -->



DFG form 53.01 project description, revision 09/26, in German or English.

Uses Arial 11pt, four numbered heading levels, and no contents or cover page.
`dfg-supplement()` starts the separately counted eight-page second part.
By default compilation fails when either part exceeds its allowance.

```example
#show: dfg-proposal.with(
  applicant: [Alex Example, Example University],
  project: [A small example project],
  doc: [
    = 1 Starting point
    ...
    #dfg-supplement()
    = 4 Project plan
  ],
)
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
- config (dictionary): overrides applied after the DFG form preset; explicit values win.
  The exported `defaults` dictionary documents the shared schema once. Hover
  `satz.defaults` with a namespace import for keys, accepted forms, meanings, and
  baseline values. DFG overrides A4 page geometry, Arial 11pt, four-level numbering,
  black text/links, white paper, left-aligned 11pt captions, and form-specific heading
  and list spacing. It adds `page.header-ascent` and `decorative.list-indent`,
  `list-body-indent`, `list-spacing`, and `list-block-spacing`. Preserve these form
  values for submission; see the [configuration reference](/satz/reference/configuration/)
  for effective values and DFG-specific extension fields.

<span id="dfg-supplement"></span>
## `dfg-supplement` ([`dfg-proposal/dfg.typ`](https://github.com/kylekahraman/satz/blob/main/dfg-proposal/dfg.typ))

```text
#let dfg-supplement()
```

#### Complete function documentation

<!-- Source docstring included -->



Begin the separately counted second part of a DFG project description.

Place this call exactly once inside `doc`, immediately before the level-one
heading for section 4. It inserts a page break and resets the displayed page
number to 1 for sections 4–5. Heading numbering continues from section 3;
the DFG running header and page-limit check switch to the fixed eight-page
supplement allowance. The `dfg-proposal` wrapper checks both parts when
`check-pages` is enabled.

```typst
#show: dfg-proposal.with(doc: [
  = 1 Starting point
  ...
  = 3 Project plan
  ...
  #dfg-supplement()
  = 4 Research data
  ...
  = 5 Ethics
])
```

- arguments: none
-> content: page break and metadata marker used by `dfg-proposal`

<span id="dfg-publications"></span>
## `dfg-publications` ([`dfg-proposal/dfg.typ`](https://github.com/kylekahraman/satz/blob/main/dfg-proposal/dfg.typ))

```text
#let dfg-publications(source: none, size: 9pt, style: "apa", ..args)
```

#### Complete function documentation

<!-- Source docstring included -->



Render the publications bibliography without adding another heading.

Place it under the ordinary level-one publications heading. With
`proposal-citations`, omit `source` and this delegates to
`proposal-publications()`, preserving highlighted entries.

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

#### Complete function documentation

<!-- Source docstring included -->



NWO Talent Programme application layout using an explicit checked profile.

Ordinary headings continue to work. There is no cover, contents, or page
counter reset. Pages have a stable current/total header from page 1. This is
a source-checked authoring aid, not universal submission certification.

```example
#show: nwo-proposal.with(
  scheme: "veni",
  domain: "science",
  stage: "pre",
  applicant: [Alex Example],
  title: [Example research idea],
)
= Key output
#nwo-text("key-output", "A short plain-text response.")
```

- scheme (str): `"veni"` (default), `"vidi"`, or `"vici"`
- domain (str): `"science"` (default), `"ssh"`, `"aes"`, or `"zonmw"`
- stage (str): `"pre"` (default) or `"full"`. In 2026, only Vici full
  proposals are represented; other full-proposal forms fail explicitly
- year (int): source-checked form year; must be 2026
- applicant (content, str): applicant block; defaults to empty
- title (content, str): proposal title; defaults to empty
- config (dictionary): nested Satz overrides merged after shared defaults, NWO defaults,
  and selected profile typography. Explicit values win over profile values. The shared
  schema is documented once on the exported `defaults` dictionary; hover `satz.defaults`
  with a namespace import. Page, typography, heading, list, color, and link defaults vary
  by supported 2026 profile. NWO also supports `page.header-ascent`; see the
  [configuration reference](/satz/reference/configuration/) for effective values.
- body (content): the application sections

<span id="nwo-profile"></span>
## `nwo-profile` ([`nwo-proposal/profiles.typ`](https://github.com/kylekahraman/satz/blob/main/nwo-proposal/profiles.typ))

```text
#let nwo-profile(scheme: "veni", domain: "science", stage: "pre", year: 2026)
```

#### Complete function documentation

<!-- Source docstring included -->



Return the source and constraints for a supported NWO form.

Published 2026 pre-proposals and Vici full proposals are represented.
Unavailable combinations fail explicitly instead of inventing rules.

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

#### Complete function documentation

<!-- Source docstring included -->



Check a plain-text response against the chosen form's word limits.

Counts whitespace-separated words, then prints the response and its count.
For rich content with figures or citations, use ordinary markup and verify
the full official word count, including all counted material, externally.
Must be called inside `nwo-proposal`.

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

#### Complete function documentation

<!-- Source docstring included -->



A narrative-CV key output with explicit contribution.

Bibliographic reference, URL, type, and indicators are separated from the
narrative so authors can apply the form's exclusions when counting key-output
words. Must be used inside `nwo-proposal`; at most ten key outputs per document.

```example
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

#### Complete function documentation

<!-- Source docstring included -->



Check a bounded section's vertical extent, including its own headings.

Use a unique key and include every figure or table inside the scope.
Page-wide floats or placed content escaping the scope need separate visual
review. Fractional limits (e.g. Vici impact 2.5 pages) use the configured
text height. Must be called inside `nwo-proposal`.

- key (str): unique, non-empty section key used for the internal labels
- max-pages (int, float): allowed extent; defaults to 14
- body (content): the bounded section, including headings
