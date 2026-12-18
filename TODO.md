# Satz roadmap

The tutorials use published Satz 0.2.1. See the [changelog](CHANGELOG.md),
[0.2.0 release plan](docs/release-0.2.0-plan.md), and
[roadmap history](docs/archive/roadmap-history.md) for completed work.

## 0.2.1 published

- [x] Preserve both cover shortcuts and classic custom covers.
- [x] Compile all eight starters with Typst 0.15.0 and 0.15.1, run the
  release workflow locally and compile an existing research notebook.
- [x] Push the [GitHub release](https://github.com/kylekahraman/satz/releases/tag/v0.2.1)
  and open [Typst Universe submission #6686](https://github.com/typst/packages/pull/6686).
- [x] Resolve package review and verify the published archive before switching
  tutorials and the published-package check to 0.2.1.

## Proposed 0.2.2 maintenance

Collect fixes from [ordinary writing sessions](docs/writing-release.md).
Release a patch when a concrete problem warrants one.

- [x] Put arguments before shared settings and compile all 46 reference examples.
- [x] **Journal onboarding.** Offer a downloadable starter, a one-file example
  and a CLI walkthrough. Verify the starter and a fresh CLI project.
  See the [starter guide](docs/journal-starter.md).
- [x] **Template starter.** Add a `[template]` entry and report starter with
  `config.typ` for `typst init`. Verify the thumbnail and instantiate the
  starter with the staged package check; publish with the next Satz release.

## Proposed 0.3.0 API changes

- [ ] Agree on the English input migration before removing German aliases.
  Keep German document output and test migrated examples.
- [ ] Make theme and config precedence consistent across templates and
  document which settings apply to each template.
- [ ] **Ordinary documents.** Provide a simple unnumbered entry point for
  notes, lists, and link collections, without a generated contents page.
- [ ] **Books and educational components.** Refine the experimental book
  template, exercise blocks, and answer grids. Use the private workbook to
  review printed binding, page flow, and onboarding.
  See the [book API](docs/book-api.md) and [workbook comparison](docs/book-workbook-parity.md).
## Backlog

- [ ] **Report typography and parity.** Extend the KOMA-Script comparison to
  bibliography and automatic pagination. Check numbered and unnumbered
  equations and figures by identity across pages. Review contents grouping,
  covers, and floats in representative documents. The verdicts and related
  table groups have been restored in the report specimen.
  See the [report audit](docs/report-parity-audit.md) and [parity plan](docs/latex-parity.md).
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
