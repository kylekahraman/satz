# Satz roadmap

Satz 0.2.0 is published. The manifest and current tutorials target the 0.2.1
development checkout. See the [changelog](CHANGELOG.md),
[0.2.0 release plan](docs/release-0.2.0-plan.md), and
[roadmap history](docs/archive/roadmap-history.md) for completed work.

## 0.2.1 release checklist

Use the [writing checks and architecture review](docs/writing-release.md) to
decide what blocks release. Keep new templates and redesigns in the backlog.

- [ ] Resolve compatibility for the two removed cover helpers and the classic layout.
- [ ] Try the writing checks with ordinary documents and record any workarounds.

- [ ] Compile the eight starters from the exact release commit with the
  [staged package check](examples/latex-parity/check_staged_package.py) and
  verify the minimum supported Typst version, 0.15.0.
- [ ] Push the verified release commit and submit 0.2.1 to Typst Universe.

## Active work

- [ ] **Report typography and parity.** Extend the KOMA-Script comparison to
  bibliography and automatic pagination. Check numbered and unnumbered
  equations and figures by identity across pages. Review contents grouping,
  covers, and floats in representative documents. The verdicts and related
  table groups have been restored in the report specimen.
  See the [report audit](docs/report-parity-audit.md) and [parity plan](docs/latex-parity.md).
- [ ] **Ordinary documents.** Provide a simple unnumbered entry point for
  notes, lists, and link collections, without a generated contents page.
- [ ] **Books and educational components.** Refine the experimental book
  template, exercise blocks, and answer grids. Use the private workbook to
  review printed binding, page flow, and onboarding.
  See the [book API](docs/book-api.md) and [workbook comparison](docs/book-workbook-parity.md).
- [ ] **Journal onboarding.** Test the published starter instructions with a
  fresh journal and check opening pages and running headers in real journals.
  The starter archive, entry templates, and index instructions are available.
  See the [starter guide](docs/journal-starter.md).

## Backlog

- [ ] **Cover API.** Review the optional slots and the global configuration
  question in the [cover decisions](docs/cover-api-decisions.md).
- [ ] **Table authoring.** Add common table recipes and compare caption
  placement, full-width tables, row groups, and numeric alignment before
  choosing any new dependency.
- [ ] **NWO coverage.** Obtain the Vici ZonMw pre-proposal and Veni/Vidi 2026
  full forms. Reproduce the remaining fixed form content and check real
  submissions. See [coverage and gaps](docs/nwo-proposals.md).
- [ ] **Reusable document elements.** Consider standalone abstract and author
  blocks, configurable footnotes, and invoice language support. Keep the letter
  parity work in the [parity plan](docs/latex-parity.md).
- [ ] **Package trials and CI.** Try Tidy for the API manual, Zero and Pillar for
  tables, and Tschich and Meander for optional layouts. Extend the existing
  [Typst checks](.github/workflows/typst-checks.yml) to compile the remaining examples.
- [ ] **Book conversion.** Scope EPUB import for print layout and handling of
  incomplete metadata and inconsistent markup.
- [ ] **Other layout ideas.** Margin notes, automatic type-area margins, and a
  letter signature helper.
