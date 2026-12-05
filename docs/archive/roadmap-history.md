# Roadmap history through the 0.2.1 development cycle

See [the current roadmap](../../TODO.md) and [changelog](../../CHANGELOG.md).

## 0.1.0

- [x] **Letter** — DIN 5008, i18n (de/en), structured recipient, fold/punch marks, Postvermerk, configurable font
- [x] **Invoice** — EPC QR code (GiroCode), line-item table, kleinunternehmer toggle, configurable font
- [x] **Journal** — entries with keywords, running headers, monthly index, checklist (cheq)
- [x] **Report** — numbered headings, bibliography, link styling, auto-generated Table of Contents
- [x] **Cover page** — logos, footer, centered layout
- [x] **Config system** — deep merge, type-safe defaults, per-template defaults
- [x] **Docs** — `///` doc comments on all public functions, MIT license, README
- [x] **Bug fixes** — Typst 0.15 scoping (set/show in if blocks), merge reference mutation, DIN date format
- [x] **Security** — all examples use placeholder text, no PII in repo

## 0.1.1 (2026-09-01)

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

## Completed during 0.2.0 and 0.2.1 development

- [x] **Clearer custom-document entry point** — expose `custom()` for author-defined structures that need Satz's shared page and typography rules. Named templates use the internal `document-class()` integration layer and remain the usual starting point when their structure fits; `personal()` is not carried into 0.2.0.
- [x] **Report outlines and palettes** — native section/figure/table numbering, hanging indents, consistent line/item/section gaps, independently enabled LoF/LoT, compact lists respecting custom numbers and page formats, and the existing named palettes for reports (black on white by default; colored accents opt-in). PDF assertions are in `examples/latex-parity/check_outlines.py`.
- [x] **English letter and invoice inputs** — accept English top-level and nested sender, recipient, and invoice-item fields while preserving all German calls; English invoice input retains German output. Paired documents produce identical extracted text; the PyMuPDF regression script is in `examples/latex-parity/check_english_inputs.py`.
- [x] **Appearance precedence** — resolve defaults, template defaults, theme, direct options, and nested config consistently; shared theme application and postal-option validation are checked in `examples/latex-parity/check_appearance_precedence.py`.
- [x] **Versioned configuration reference** — shared defaults, template appearance, exported API arguments, record/array contracts, enums, extension behavior, and version availability are documented in `docs/configuration-reference.md`; candidate and published-version starters compile in isolated package checks.
- [x] **Public input validation** — Satz-owned enums and high-impact records are checked across shared config, article, postal, journal, proposal, DFG/NWO, legal complaint, and guest contract APIs. Focused regression checks require field-specific diagnostics and preserve template/caller extension groups.
- [x] **Article entry point and native columns** — full-width title/authors/affiliations/abstract, two-column body, one-column option, inline contents, and ordinary page numbering; report front matter stays single-column. See `examples/article.typ` and `examples/latex-parity/check_article.py`.
- [x] **Native heading rhythm** — remove nested heading blocks and the forced h1 gap, increase default space below headings, expose paragraph spacing/indentation, and verify native flow plus page-edge cases in `examples/latex-parity/check_typography.py`
- [x] **Inline config quick start** — README explains optional `config.typ`, inline overrides, and a complete one-file letter using the existing public API
- [x] **Cover page** — one `cover-page` entry point with `layout: "research"` (default) and `"minimal"`, plus `body:` for custom content and seven cover themes. `classic` is no longer an enum value. Decisions, rejected alternatives, and open questions are in [the cover API note](../cover-api-decisions.md).
- [x] **Dependency review** — [initial package assessment](../package-research.md) and [additional candidates](../additional-packages.md); integration remains incremental
- [x] **Binding correction (BCOR)** — two-sided layout implemented in `class.typ:79-103` (binding → inside/outside margins, alternating footers, running headers parity fix). Needs visual QA on printed book.
- [x] **Running headers** — Hydra 0.6.3 replaces custom chapter/section state; chapter openings stay blank, sections update on their starting page, section-free chapters fall back correctly. Toggle `page.headers: true` with binding enabled; verified against the paired KOMA-Script report.
- [x] **DFG 53.01 proposal** — 09/26 German/English starters, Arial, four-level numbering, separate 17/8-page checks and verified header resets, publication sizing and exact budget totals; see [proposal guide](../proposals.md)
- [x] **Proposal planning tools** — native Gantt groups/tasks/split phases/milestones/resource columns and referenceable WP summaries; see [planning guide](../proposal-planning.md)
- [x] **Shared KOMA heading rhythm** — font-metric translation, stacked/wrapped heading checks and measured DFG comparison
- [x] **General research/project proposal** — inline title/summary, configurable structure, current/total page headers and shared budget helper (unreleased)
- [x] **NWO proposal foundation** — Veni/Vidi/Vici 2026 profiles and starters for 15 source-consulted combinations; header, rhythm and limit checks; see [coverage and gaps](../nwo-proposals.md)
- [x] **List of Figures (Abbildungsverzeichnis)** — auto-generated from figure captions
- [x] **List of Tables (Tabellenverzeichnis)** — auto-generated from table captions
- [x] **List of Abbreviations (Abkürzungsverzeichnis)** — optional Glossarium 0.5.10 namespace via satz, term dictionaries, first-use expansion, linked references, and printable abbreviation list; see `examples/glossary.typ`
- [x] **Figure/table caption styling** — configurable prefix, numbering, separator, font size
- [x] **Placeholder figures** — native `placeholder(width:, height:, label:)` box, composable with normal `figure` and `satz-figure`; verified dimensions, centering, captions, references, and LoF
- [x] **Named letter enclosures** — render `anlagenverzeichnis` even when no files are embedded; regression verified in `examples/latex-parity/check_letter.py`
- [x] **Legal complaint (Klageschrift)** — ZPO civil court template with Rubrum, Streitwert, Anlagen
- [x] **Gastspielvertrag** — guest performance contract, fill-in blanks, 3 doc modes, §1–8, transport calc, buy-out
- [x] Built the first KOMA-Script letter, article and 12-page report comparisons.
  See [the parity fixtures](../../examples/latex-parity/README.md).
- [x] Verified Hydra running headers and Glossarium abbreviation lists in Satz.
- [x] **Journal sharing workflow** — self-contained starter ZIP builder, optional portable entry launcher, shared palette selection, inherited settings and verified opening/running headers; see [starter guide](../journal-starter.md)

## Report parity checkpoint (20 October 2026)

See the [report parity audit](../report-parity-audit.md) for the later corrections and current review.

- [x] Add native heading before-spacing controls while preserving `auto` flow.
- [x] Promote corrected breakable callouts and code-line rhythm into Satz.
- [x] Add `scientific-table` with repeatable headings and scientific rules;
  apply it to 20 real main-text tables, retaining 45 ruled appendix tables.
- [x] Honor table font/padding configuration and verify rendered values.
