# A release you can write with

A document should go from first paragraph to PDF without editing Satz. A failed
example, lost content, a misleading default or an undocumented setup step blocks
the affected workflow. Record personal style preferences separately. If a
document-level override works, keep writing and revisit the default later.

## Before submitting one release

Use the published version as the baseline and the staged candidate for comparison.
Keep private documents outside the repository. Record the smallest failing example,
the expected result and the workaround, if any.

| Try this | Check the result |
| --- | --- |
| Start a report in a blank project. Add two headings, a figure and a reference. | The starter needs no config file. Page one reads 1, the reference resolves and no contents page appears until requested. |
| Add a cover and enable contents. Try a bound report. | Check the first body page, chapter openings, outer page numbers and a section continuing onto a new page. |
| Create a disposable journal with the CLI. Add two entries and compile twice. | Each entry appears once, dates sort correctly, links work and the second build needs no manual edits. |
| Compile an existing research notebook. | Check the index, a long entry and the next entry's header. Preserve the existing journal and its package version. |
| Paste the published letter and invoice starters. | Change sender details using English names. Check address placement and the invoice total in the PDF. |
| Change a font, page margin and accent color in a report and a journal. | Each documented setting takes effect. The journal index needs the same config passed separately. |

The development cover API removed `research-cover`, `minimal-cover` and the
`"classic"` layout. For a patch, prefer retaining compatibility and testing old
calls. Otherwise document the break and plan a minor release. Generated covers
use `cover-page(layout: "research", title: [...])` or `layout: "minimal"`.
For a hand-drawn cover, pass `body: [...]`.

Keep everyday examples in English. Before removing German inputs, inventory
existing documents, publish a field mapping and compile migrated examples.
Output language remains a separate choice. Keep specialist forms and experimental
book features out of the first writing tutorial.

## Shared class review

| Boundary | Finding | Next change if needed |
| --- | --- | --- |
| Config and themes | The report merges defaults before applying the theme. Journal entries apply the theme to explicit config first. A new template color can therefore change precedence. | Test neutral, named and disabled themes with an explicit color before standardizing merge order. |
| Page furniture | Footer alignment and running headers use counter parity. The front matter resets the counter and suppresses furniture. | Keep these decisions together. Test covers and independent contents, figure and table lists before changing counters. |
| Heading selection | Hydra selects outlined headings. A query checks chapter openings on each eligible page. | Measure a long document before optimizing. Preserve chapter resets and unnumbered outlined headings. |
| Content styling | The shared class styles links, citations, floats and outline entries. Outline links have their own scope. | Keep native Typst content working. Extract a helper only when a second layout needs identical behavior. |
| Journal index | It validates shared config but reads seven fields. It is independent of entry styling. | Keep its hover short. Test index and entry pages together whenever a shared setting changes. |

The CLI and template share the starter, entry markers and runtime snapshot.
Keep them in one repository with separate releases. Verify a fresh CLI project
against its bundled snapshot before distributing a binary. A CLI-only change
does not require a Typst Universe submission.
