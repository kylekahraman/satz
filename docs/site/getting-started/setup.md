---
title: "Start writing with Satz"
---

Open a blank project in the [Typst web app](https://typst.app/) or create `main.typ` with the [Typst CLI](https://github.com/typst/typst#installation). Paste this into the file:

```typst
#import "@preview/satz:{{version}}": report
#show: report.with()

= First notes

Write your first paragraph here.
```

Typst downloads the published package on first use. The web app shows the PDF automatically. You can keep writing in this file. To try unreleased features, follow [development setup](/satz/guides/development/).

New to the API? [How Satz functions fit together](/satz/guides/how-satz-works/) explains the difference between document templates, content components, and setting overrides.

## What to learn first

Typst is a markup language with commands prefixed by `#`. Start with these conventions:

| Syntax | Meaning |
| --- | --- |
| `= Main heading` | Creates a level-one heading. Use more `=` signs for lower levels. |
| A blank line | Starts a new paragraph. |
| `*important*` | Bold text. |
| `_emphasis_` | Emphasized text. |
| `- An item` | A bulleted list item. |
| `#strong[important]` | Calls a Typst function in the text. |

For now, leave the import and `#show` line in place; the show rule applies Satz's document layout to the content that follows. Learn more in the official [Typst writing tutorial](https://typst.app/docs/tutorial/writing-in-typst/).

## Compile from a terminal

Open a terminal in the project folder and run:

```sh
typst compile main.typ
```

This creates `main.pdf`. During writing, `typst watch main.typ` recompiles when the source changes. If compilation fails, start with the first reported error; later errors can be consequences of that one. See [Troubleshooting](/satz/guides/troubleshooting/) for common package, font, and file-path problems.

## Choose a document

Follow the tutorials in order: [write a letter](/satz/getting-started/letter/), [write a report](/satz/getting-started/report/), [keep a research journal](/satz/guides/journals/), then [typeset a thesis or book](/satz/getting-started/thesis-book/). The [complete-document course](/satz/getting-started/complete-document/) covers longer report writing; the [template index](/satz/reference/templates/) lists other document types.
