# satz — Roadmap & TODO

## ✅ v0.1.0 — Done

- [x] **Letter** — DIN 5008, i18n (de/en), structured recipient, fold/punch marks, Postvermerk, configurable font
- [x] **Invoice** — EPC QR code (GiroCode), line-item table, kleinunternehmer toggle, configurable font
- [x] **Journal** — entries with keywords, running headers, monthly index, checklist (cheq)
- [x] **Report** — numbered headings, bibliography, link styling, auto-generated Table of Contents
- [x] **Cover page** — logos, footer, centered layout
- [x] **Config system** — deep merge, type-safe defaults, per-template defaults
- [x] **Docs** — `///` doc comments on all public functions, MIT license, README
- [x] **Bug fixes** — Typst 0.15 scoping (set/show in if blocks), merge reference mutation, DIN date format
- [x] **Security** — all examples use placeholder text, no PII in repo

## ✅ v0.1.1 — Done (2026-09-01)

- [x] **Letter/invoice unification** — invoice imports absender_block, empfaenger_block, geschaeftszeile_block from letter. Rechnung.typ reduced 254→145 lines.
- [x] **Invoice components extracted** — `invoice/components.typ` (absender_block, posten_table, bank_qr_block, kleinunternehmer_notice, build_epc_string)
- [x] **Shared absender_block** — supports zusatz (c/o), logo (two-column grid), height constraint for window envelopes
- [x] **Structured empfaenger** for invoice — dict with name, zusatz, strasse, plz_ort, land
- [x] **Return address fix** — zusatz included in window-envelope return line (letter + invoice)
- [x] **Font parameter** — letter + invoice: `font: "Inter"` configurable
- [x] **English aliases** — `letter` and `invoice` in lib.typ (alongside `brief` and `rechnung`)
- [x] **kontoinhaber** — separate from absender.name for bank account holder
- [x] **BIC removed** from visible document (SEPA doesn't require it; still in QR code data)
- [x] **Zahlungsziel** merged into bank transfer text
- [x] **Invoice Geschäftszeile** — matches letter's DIN 5008 `stack(spacing: 1fr)` layout
- [x] **Postvermerk alignment** — left-aligned in address field (not right)
- [x] **Kleinunternehmer toggle** — `kleinunternehmer: true/false` shows/hides § 19 UStG
- [x] **8 public exports** in lib.typ: brief/letter, rechnung/invoice, dfg-proposal, klageschrift, gastspielvertrag, journal-entry, journal-index, report, cover-page
- [x] **satz-figure + LoF/Lot compact** — `satz-figure(caption:, short-caption:)` decouples display vs outline via `<satz-long>` metadata; `lof.compact`/`lot.compact` global flag shows only `Figure 1 .... 5`; outline links uniform black
- [x] **Link/outline polish** — ToC/LoF/Lot text `c.colors.text-main` (no fancy red in outlines), body links keep `c.links.color`
- [x] **List spacing** — `decorative.list-spacing` (`list` + `enum` unified, Word-like "Abstand nach Absatz")

## 🚧 v0.2.1 — In development (0.2.0 published)

Work toward 0.2.1 continues from the published 0.2.0. The 0.2.0 scope and
acceptance checks remain in the
[0.2.0 release plan](docs/release-0.2.0-plan.md). The manifest identifies 0.2.1;
this roadmap does not authorize publishing.

### Next priorities

1. **Report as the shared foundation** — keep improving typography and general document behavior for theses, assignments, and ordinary reports. The first native-heading/paragraph-spacing pass is complete; extend automatic-pagination and bibliography coverage next.
2. **Simple document/article entry points** — provide intentional defaults for ordinary documents and inline title/contents behavior without report-specific workarounds. Preserve the existing API while improving the shortest authoring path.
3. **KOMA-inspired book authoring** — refine the new `book(...)` entry point against the RSA workbook, keep cover and page typography easy to tune, and graduate the API only after layout and onboarding review.
4. **Journal quality and onboarding** — validate shared changes in real entries, improve the entry/index workflow, and provide a concise starting point. Letter parity remains secondary backlog work.

See [the quality and usability assessment](docs/document-quality.md) for current coverage, dependency fit, and acceptance criteria.

### Work items

- [x] **Clearer custom-document entry point** — expose `custom()` for author-defined structures that need Satz's shared page and typography rules. Named templates use the internal `document-class()` integration layer and remain the usual starting point when their structure fits; `personal()` is not carried into 0.2.0.
- [x] **Report outlines and palettes** — native section/figure/table numbering, hanging indents, consistent line/item/section gaps, independently enabled LoF/LoT, compact lists respecting custom numbers and page formats, and the existing named palettes for reports (black on white by default; colored accents opt-in). PDF assertions are in `examples/latex-parity/check_outlines.py`.
- [x] **English letter and invoice inputs** — accept English top-level and nested sender, recipient, and invoice-item fields while preserving all German calls; English invoice input retains German output. Paired documents produce identical extracted text; the PyMuPDF regression script is in `examples/latex-parity/check_english_inputs.py`.
- [x] **Appearance precedence** — resolve defaults, template defaults, theme, direct options, and nested config consistently; shared theme application and postal-option validation are checked in `examples/latex-parity/check_appearance_precedence.py`.
- [x] **Versioned configuration reference** — shared defaults, template appearance, exported API arguments, record/array contracts, enums, extension behavior, and version availability are documented in `docs/configuration-reference.md`; candidate and published-version starters compile in isolated package checks.
- [x] **Public input validation** — Satz-owned enums and high-impact records are checked across shared config, article, postal, journal, proposal, DFG/NWO, legal complaint, and guest contract APIs. Focused regression checks require field-specific diagnostics and preserve template/caller extension groups.
- [ ] **Release package verification** — 0.2.0 was published; the manifest now identifies 0.2.1; `tools/**` and local workbook conversions are excluded, and eight starters compile from an isolated staged package. All focused API/PDF regressions pass locally. Bounded visual checks of the article and journal examples passed; the 69-page report review and accepted float differences are recorded in `docs/report-parity-audit.md`. The isolated published-0.1.1 compatibility check passed again on 5 November 2026. Typst 0.15.0 is declared and tested as the minimum; direct dependencies are pinned, the MIT license is present, and tracked examples use placeholders. Repeat the staged package check against the exact release commit before submission.

- [ ] **Basic document entry point** — provide a simple, unnumbered, no-TOC starting point for ordinary documents such as notes, lists, and link collections
- [ ] **Book entry point and educational components** — develop an easy KOMA-inspired `book(...)` path with adjustable cover, binding, heading rhythm, appendices, exercises, and answer grids. The first local API and RSA workbook conversion are under review; see `docs/book-api.md`. The workbook specimen lives next to its source book, outside this repository.
- [x] **Article entry point and native columns** — full-width title/authors/affiliations/abstract, two-column body, one-column option, inline contents, and ordinary page numbering; report front matter stays single-column. See `examples/article.typ` and `examples/latex-parity/check_article.py`.
- [x] **Native heading rhythm** — remove nested heading blocks and the forced h1 gap, increase default space below headings, expose paragraph spacing/indentation, and verify native flow plus page-edge cases in `examples/latex-parity/check_typography.py`
- [x] **Inline config quick start** — README explains optional `config.typ`, inline overrides, and a complete one-file letter using the existing public API
- [ ] **Journal onboarding** — make a new research journal straightforward to set up, with a copyable starter example and clear instructions for entries, the index, and customization
- [x] **Cover page** — one `cover-page` entry point with `layout: "research"` (default) and `"minimal"`, plus `body:` for custom content and seven cover themes. `classic` is no longer an enum value. Decisions, rejected alternatives, and open questions are in [the cover API note](docs/cover-api-decisions.md).
- [ ] **Cover API follow-ups** — decide the fate of the `logos`/`footer`/`footer-left` slots, and whether Satz should offer a global setup-style config instead of per-call `#let shared`. Recorded in [the cover API note](docs/cover-api-decisions.md).
- [ ] **Table authoring and styling** — make attractive tables easy to create with sensible defaults and reusable helpers; include examples for common table layouts
- [x] **Dependency review** — [initial package assessment](docs/package-research.md) and [additional candidates](docs/additional-packages.md); integration remains incremental
- [ ] **LaTeX reference collection** — paired KOMA-Script/satz ordinary document, report/thesis extract, and letter; compare typography and authoring effort using [the parity plan](docs/latex-parity.md)
  - [x] First source/PDF recreations: official KOMA-Script letter and commentary article, with reproducible builds and documented gaps in [examples/latex-parity](examples/latex-parity/README.md)
  - [x] Original 12-page KOMA-Script/satz comparison: headers, front matter, simple top floats, cross-references, and override checks
  - [ ] Extend the report pair with bibliography and automatic pagination cases
- [ ] **Package integration trials** — assess Hydra for running headers, Glossarium for glossary/abbreviations, Tidy for the API manual, and optional Tschich/Meander layouts; see [the package review](docs/package-research.md)
  - [x] Hydra running headers and Glossarium abbreviation-list workflow compiled and checked through satz
  - [ ] Tidy manual generation; compare Zero/Pillar on representative tables before selecting a table API
- [x] **Binding correction (BCOR)** — two-sided layout implemented in `class.typ:79-103` (binding → inside/outside margins, alternating footers, running headers parity fix). Needs visual QA on printed book.
- [x] **Running headers** — Hydra 0.6.3 replaces custom chapter/section state; chapter openings stay blank, sections update on their starting page, section-free chapters fall back correctly. Toggle `page.headers: true` with binding enabled; verified against the paired KOMA-Script report.
- [x] **DFG 53.01 proposal** — 09/26 German/English starters, Arial, four-level numbering, separate 17/8-page checks and verified header resets, publication sizing and exact budget totals; see [proposal guide](docs/proposals.md)
- [x] **Proposal planning tools** — native Gantt groups/tasks/split phases/milestones/resource columns and referenceable WP summaries; see [planning guide](docs/proposal-planning.md)
- [x] **Shared KOMA heading rhythm** — font-metric translation, stacked/wrapped heading checks and measured DFG comparison
- [x] **General research/project proposal** — inline title/summary, configurable structure, current/total page headers and shared budget helper (unreleased)
- [x] **NWO proposal foundation** — Veni/Vidi/Vici 2026 profiles and starters for 15 source-consulted combinations; header, rhythm and limit checks; see [coverage and gaps](docs/nwo-proposals.md)
- [ ] **Remaining NWO forms and visual parity** — obtain Vici ZonMw pre-proposal and Veni/Vidi 2026 full forms; reproduce remaining fixed form content/layout and validate real submissions before claiming full coverage
- [x] **List of Figures (Abbildungsverzeichnis)** — auto-generated from figure captions
- [x] **List of Tables (Tabellenverzeichnis)** — auto-generated from table captions
- [x] **List of Abbreviations (Abkürzungsverzeichnis)** — optional Glossarium 0.5.10 namespace via satz, term dictionaries, first-use expansion, linked references, and printable abbreviation list; see `examples/glossary.typ`
- [x] **Figure/table caption styling** — configurable prefix, numbering, separator, font size
- [x] **Placeholder figures** — native `placeholder(width:, height:, label:)` box, composable with normal `figure` and `satz-figure`; verified dimensions, centering, captions, references, and LoF
- [ ] **Abstract environment** — styled abstract block
- [ ] **Author/affiliation block** — name, affiliation, email, ORCID
- [ ] **Footnote styling** — configurable separator, size, spacing
- [ ] **i18n for invoice** — match letter's `lang: "de"/"en"` pattern
- [x] **Named letter enclosures** — render `anlagenverzeichnis` even when no files are embedded; regression verified in `examples/latex-parity/check_letter.py`
- [x] **Legal complaint (Klageschrift)** — ZPO civil court template with Rubrum, Streitwert, Anlagen
- [x] **Gastspielvertrag** — guest performance contract, fill-in blanks, 3 doc modes, §1–8, transport calc, buy-out

> **Note:** Counter parity fix resolved — `counter(page).update(1)` → `update(2)`, so the first content page after a TOC displays correctly in two-sided layout (see AGENTS.md, "Page counter ordering matters").

## 🧪 Later / Maybe

- [ ] **EPUB-to-book PDF workflow (1.0 candidate)** — make it straightforward to turn an EPUB into a well-typeset book PDF, using Satz's book layout and options for print size, typography, and book structure. Scope the import/conversion path and handling of EPUBs with inconsistent metadata or markup before implementation.
- [ ] **Margin notes** — likely its own package
- [ ] **`\typearea`-style auto-margins** — compute page margins from font size
- [ ] **Signature helper for letters** — `signature(name, rolle: none)` composable block: underline for signing + name + optional role beneath. Support multiple stacked signatures. Currently users must define this themselves with `signatur: false` on brief().
- [ ] **CI/CD** — `typst compile` on all examples in GitHub Actions

## 📦 Publishing

- [ ] Push the verified release commit to GitHub
- [ ] Submit to Typst Universe (`satz` package name confirmed available)


## Report parity checkpoint — 20 October 2026 (unreleased)

See the [current research report audit](docs/report-parity-audit.md) and
[unreleased changelog](CHANGELOG.md). No release or version bump is authorized.

- [x] Add native heading before-spacing controls while preserving `auto` flow.
- [x] Promote corrected breakable callouts and code-line rhythm into Satz.
- [x] Add `scientific-table` with repeatable headings and scientific rules;
  apply it to 20 real main-text tables, retaining 45 ruled appendix tables.
- [x] Honor table font/padding configuration and verify rendered values.
- [ ] Restore dropped source verdict macros in the report conversion, including
  the empty Verdict columns; verify every occurrence rather than infer labels.
- [ ] Restore related-table grouping, shared captions and source references.
- [ ] Compare caption placement, full-width tables, row groups and numeric
  alignment before choosing an additional table dependency.
- [ ] Audit numbered/unnumbered equations and figures by identity across pages.
- [ ] Review final contents/cover/float behavior and real journal consumers.

Subpar work remains shelved. Native rules, repeated headers and breakable
blocks suffice for the current table/callout fixes; no new dependency was added.

- [x] **Journal sharing workflow** — self-contained starter ZIP builder, optional portable entry launcher, shared palette selection, inherited settings and verified opening/running headers; see [starter guide](docs/journal-starter.md)
