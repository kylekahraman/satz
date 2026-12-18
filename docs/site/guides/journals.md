---
title: "Keep a research journal"
description: "Start a useful research journal in Typst, write entries you can return to, and build a linked index as it grows."
---

Use a research journal to keep meeting notes, record what you tried and remember why you changed course. Satz builds a linked index from dated entries.

## Choose a starting point

| If you want to… | Start here |
| --- | --- |
| Write on your computer without installing a helper | [Download the starter ZIP](/satz/journal-starter.zip) |
| Try a single entry in the Typst web app | [Paste the one-file example](#try-one-entry) |
| Create dated files from a terminal | [Use the journal CLI](#use-the-journal-cli) |
| Build your own folder structure | [Follow the manual tutorial](#1-create-the-journal-files) |

## Start with the ZIP

1. [Download the starter](/satz/journal-starter.zip), unzip it and rename the extracted folder for your project. It includes a copy of Satz. Typst may download dependencies the first time you compile.
2. Open the folder in VS Code with [Tinymist](https://marketplace.visualstudio.com/items?itemName=myriad-dreamin.tinymist). Open `main.typ`, run **Typst: Preview** and then **Typst: Pin Main**. With the Typst CLI, run `typst watch main.typ` from that folder instead.
3. You should see a cover, an index and a “Getting started” entry. In `config.typ`, change the title and author. The starter uses A4. Change `paper` to `"iso-b5"` for a smaller notebook.
4. Open the file in `entries/`. Replace the sample title, date and text with your own notes. The sample date comes from the day the ZIP was built. Save and click the new title in the index.

For your next entry, copy the first file to `entries/2026-10-23-follow-up.typ`, change the title and date, and add this line **above** `// --- end entries ---` in `journal-entries.typ`:

```typst
#include "entries/2026-10-23-follow-up.typ"
```

Keep `main.typ` as the preview file. If an entry is missing, check its filename and include line. Keep the end marker for the CLI. The starter already shares styles across files, so you can skip the manual setup below.

## Try one entry

Paste this into a blank [Typst project](https://typst.app/). Add another `journal-entry` block for each new note.

```typst
#import "@preview/satz:{{version}}": journal-index, journal-entry

#journal-index()
#pagebreak()
#journal-entry(title: "Pilot session", date: "2026-10-21", keywords: "timing")[
  == What changed
  I replaced the trigger cable and repeated the test.

  == Next session
  - [ ] Check timing over a full recording.
]
```

## Use the journal CLI

The optional `journal` command creates a project like the ZIP and manages filenames and includes. [Download Satz Journal CLI 0.2.1](https://github.com/kylekahraman/satz/releases/tag/tools/journal/v0.2.1) and choose the ZIP for your computer.

| System | Intel or AMD x64 | ARM64 |
| --- | --- | --- |
| macOS | `darwin-amd64` | `darwin-arm64` (Apple silicon) |
| Windows | `windows-amd64` | `windows-arm64` |
| Linux | `linux-amd64` | `linux-arm64` |

The binaries have no publisher signature. macOS builds are not notarized. See [checksum and installation instructions](https://github.com/kylekahraman/satz/blob/tools/journal/v0.2.1/docs/journal-starter.md#optional-journal-command). You can also use the [starter ZIP](#start-with-the-zip) without running an executable.

Unzip the CLI and place `journal` (Windows: `journal.exe`) on your PATH. Run `journal version` to check the installation. Use `journal editor --none` to save entries without launching an editor and `journal editor --clear` to restore automatic selection.

For a new project, run these commands from the parent folder:

```sh
journal init my-journal
cd my-journal
journal new .
journal check .
```

If you already unzipped the starter, open a terminal in its folder and run `journal use .` followed by `journal new .`. Keep your existing files. Choose meeting (`m`), session (`s`) or notes (`n`) and enter optional keywords. The command creates the file and adds its include. Open `main.typ` to see the full journal. Use `journal entries .` to find the newest file if no editor opens.

Edit the files in `templates/` to change future entries. Existing entries stay as written. The bundled copy in `_satz/` stays fixed when you update the CLI.

## Start without the CLI

The rest of this guide builds a project manually using published Satz {{version}}. Here you add includes directly to `main.typ`. The ZIP and CLI use `journal-entries.typ` instead. For shared formatting, see [optional appearance settings](#5-optional-shared-appearance-settings).

## 1. Create the journal files

Keep the assembly in `main.typ` and put each entry in its own file under `entries/`. Start with this small project:

```text
my-journal/
├── main.typ
└── entries/
    └── 2026-10-21-equipment-check.typ
```

Write the entry in `entries/2026-10-21-equipment-check.typ`:

```typst
#import "@preview/satz:{{version}}": journal-entry, remember, question

#show: journal-entry.with(
  title: "Pilot recording: first equipment check",
  date: "2026-10-21",
  keywords: "pilot, equipment, MEG",
)

== Question

Can we record the planned task reliably with the current setup?

== What I did

I checked the trigger cable and recorded a short test run. The trigger
appeared in the event channel on every trial.

== What I learned

The current setup is suitable for a longer pilot. I have not checked
whether the event timing stays stable across a full session.

#remember[Keep the cable configuration from this test for the next session.]

#question[Does the event timing drift during a full recording?]

== Next time

- [ ] Record a complete pilot session.
- [ ] Compare event timing at the beginning and end.
```

The `journal-entry` show rule puts the title, date, and keywords in the entry header, then styles everything that follows. It also enables checklists. The journal templates default to ISO B5 with the journal typography in `journal/defaults.typ`; pass `config` only when you want to change those values. On later pages of a long entry, the title and date stay in the running header. The `remember` and `question` callouts mark something to keep visible or investigate; they do not create a separate task system.

Journal lists use the shared `typography.list-spacing` setting. It measures the
extra gap as a fraction of the calculated body baseline distance, so it scales
with the font and line spacing:

```typst
#show: journal-entry.with(config: (
  typography: (list-spacing: 0.5),
))
```

The default `0.5` adds half a line of space between items. Set it to `0` for no
extra gap. Other templates that use the shared document class read the same
setting.

Now make `main.typ` the file you preview and compile. **Needs the entry file:** Create `entries/2026-10-21-equipment-check.typ` from step 1 before compiling this snippet.

```typst
#import "@preview/satz:{{version}}": journal-index

#journal-index()
#include "entries/2026-10-21-equipment-check.typ"
```

The index can find entries in included files. Keep each entry as a separate file; `main.typ` assembles them and provides the index.

You choose the headings that fit your work. A useful entry often answers these questions in some form:

1. What were you trying to find out?
2. What did you do, using which data, materials, settings, or version?
3. What happened, including unexpected results?
4. What did you decide, and why?
5. What will you try or check next?

Record enough detail to make an important result interpretable later. For a meeting, that might mean the decision and who owns the next step. For an analysis, it might mean the input files, code revision, parameters, and a path to the output. A short note such as “reran the model” is hard to use later; “reran `pilot-03` with the 21 October filter settings; the artifact count fell from 14 to 9” gives you something to follow up.

## 2. Choose and enter dates

The date is a string that you provide; Satz does not timestamp entries automatically. You can write `2026-10-21`, `21/10/26`, or `21/10/2026`. An optional weekday prefix is allowed, for example `Wednesday, 21/10/26`. Blank dates are allowed while drafting and appear under “Undated” in an index. Impossible dates, such as `31/02/2026`, fail with an error.

Use one date convention throughout a journal so entries are easy to scan. The date shown in an entry stays as you typed it; the index parses it to choose its month and year group.

## 3. Add entries and update the index

Create another file under `entries/`, import `journal-entry` there, and include it from `main.typ`:

```typst
#import "@preview/satz:{{version}}": journal-entry

#show: journal-entry.with(
  title: "Pilot recording: timing follow-up",
  date: "2026-10-23",
  keywords: "pilot, timing",
)

== Question
Does event timing stay stable during a full session?

== Result
The timing was stable from the first block to the last.
```

Add the new file to `main.typ`:

```typst
#include "entries/2026-10-23-timing-follow-up.typ"
```

The index finds included entries even though it comes before them. It sorts dated entries chronologically, groups them by month and year, and links each title to its entry page. Undated drafts appear after dated entries under “Undated.” You can include an older entry anywhere in `main.typ`; the index still places it by date.

Each entry's keywords are displayed in its header. The index lists the date, title, and page number; it does not filter or search by keyword. The link targets are generated when Typst compiles the document, so compile or preview the main file to refresh the page numbers and links.

Each entry file contains its metadata and body together. That keeps entry editing independent while `main.typ` remains the one document you compile.

## 4. Keep entries readable and useful

An entry body is normal Typst content: paragraphs, headings, lists, equations, code, figures, and tables can all be used. Start with plain text and add structure only when it helps you find or compare information.

- Give an entry one descriptive title: “ICA threshold comparison” is easier to revisit than “Notes”.
- Put a question or purpose near the beginning so the observations have context.
- Separate what you observed from what you infer or decide. This helps when you reinterpret the result later.
- Add file names, paths, software versions, and parameter values when they affect whether someone can reproduce the work.
- Use a small, consistent set of keywords for topics you expect to revisit. They are labels for readers, not automatic tags.
- Leave open questions and unchecked tasks in the entry. They make unfinished work visible when you return.

The template does not impose a fixed scientific method or a required entry type. A meeting note, field observation, experiment log, analysis record, or personal research reflection can each use headings suited to the work.

## 5. Optional shared appearance settings

You can start without a style file: `journal-entry` and `journal-index` use Satz's journal defaults. Add `journal-style.typ` only if you want custom settings shared by the index and all entries. Separate Typst files have separate module scopes, so entries cannot read config variables from `main.typ`.

Create `journal-style.typ` with the settings you want to override and bind the Satz functions once:

```typst
#import "@preview/satz:{{version}}": journal-entry as base-entry, journal-index as base-index

#let journal-config = (
  page: (paper: "iso-b5"),
  typography: (font: "Libertinus Serif", size: 11pt),
)

#let journal-entry = base-entry.with(config: journal-config)
#let journal-index = base-index.with(config: journal-config)
```

Then import the preconfigured functions from `journal-style.typ` in `main.typ` and each entry. Satz supplies every setting omitted from `journal-config`; this is a short list of overrides, not a copy of Satz's defaults. If you do not need custom settings, skip this module and import the relevant Satz function directly in each file.

In `main.typ`, import the index and include the entry files:

```typst
#import "journal-style.typ": journal-index

#journal-index()
#include "entries/2026-10-21-equipment-check.typ"
```

For example, an entry file starts with:

```typst
#import "../journal-style.typ": journal-entry

#show: journal-entry.with(
  title: "Pilot recording",
  date: "2026-10-21",
)

== What I did
Checked the trigger cable and recorded a short test run.
```

See the [configuration reference](/satz/reference/configuration/) for each field and the [API reference](/satz/reference/api/#journal-entry) for the function arguments.

Keep your journal folder in your normal backup or version-control routine. A compiled PDF is convenient to read, while the `.typ` files preserve the editable entries, their structure, and the index source.

## 6. Optional project starter and launcher

For automatic filenames and includes, [use the journal CLI](#use-the-journal-cli). If you built the manual example above, keep adding includes yourself or copy your notes into a [new starter project](#start-with-the-zip). The CLI expects a shared style module and an entry marker.
