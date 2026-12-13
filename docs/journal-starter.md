# Satz journal starter

The starter is a normal Typst project: a cover, editable identity and style settings, an example entry, and a copy of the Satz source it uses. It does not install a Typst package or require Python, Go, Bash, or Make to edit the journal.

## Start a journal

Install [Visual Studio Code](https://code.visualstudio.com/) and the [Tinymist Typst extension](https://marketplace.visualstudio.com/items?itemName=myriad-dreamin.tinymist). [Download the starter ZIP](https://kylekahraman.github.io/satz/journal-starter.zip), unzip it, open its folder in VS Code, then open `main.typ` and run **Typst: Preview** from the command palette. The project recommends Tinymist when VS Code opens it.

Edit `config.typ` to change the cover title, subtitle, author, theme, cover layout, and paper size. The default `neutral` theme is black on white; `slate` preserves Satz's former blue-gray palette, and optional palettes include `soft-jade`, `soft-slate`, `warm-editorial`, `plum`, and `soft-rose`. Add entries under `entries/` and include them in `journal-entries.typ` above the end marker. Each journal lives in its own folder; you can make as many independent journals as you need.

`main.typ` includes `journal-entries.typ` where the entries appear. If that line is removed, restore `#include "journal-entries.typ"` in `main.typ`. If the end marker is removed from `journal-entries.typ`, restore `// --- end entries ---` on a separate line after the entry includes. The helper stops with an error instead of creating an unregistered entry. Older journals with their entry list directly in `main.typ` remain supported.

The `_satz/` folder contains the Satz source bundled with the starter, so the project does not need a published package or local package cache. The snapshot stays fixed when the journal is created; updating Satz does not change an existing journal. Its revision is recorded in `_satz/VERSION.txt`. To keep the full journal visible while editing an individual entry, open `main.typ` and use Tinymist's **Typst: Pin Main** command. See the [Tinymist VS Code guide](https://myriad-dreamin.github.io/tinymist/frontend/vscode.html).

## Optional `journal` command

[Download Satz Journal 0.2.1](https://github.com/kylekahraman/satz/releases/tag/tools/journal/v0.2.1). Choose `darwin` for macOS, `windows` for Windows or `linux` for Linux. Choose `arm64` for Apple silicon or other ARM64 computers and `amd64` for Intel and AMD x64 computers. Go is only needed to build from source.

Check the ZIP against the release’s `SHA256SUMS`. Use `shasum -a 256 FILE.zip` on macOS, `sha256sum FILE.zip` on Linux or `Get-FileHash FILE.zip -Algorithm SHA256` in PowerShell. The binaries have no publisher signature and the macOS builds are not notarized. Your operating system may warn or block them. The starter ZIP works without the CLI.

Unzip the archive and open a terminal in the extracted folder. Run `./journal version` on macOS or Linux, or `.\journal.exe version` in PowerShell. Put the executable in a folder on your PATH to use `journal` from anywhere.

```sh
journal init my-journal
journal new my-journal
journal check my-journal
```

Open `my-journal/main.typ` to preview the full journal. For an existing starter, run `journal use .` inside the project. The CLI recognizes `main.typ`, `journal.typ` or a uniquely identifiable renamed file with the entry list include or end marker.

### Build from source

The helper can create starter projects, remember journals, and add meeting/session/note entries. To build it yourself, install Go from [go.dev](https://go.dev/dl/) and, from the repository root, run:

```sh
cd tools/journal
GOENV=off GOTOOLCHAIN=local GOCACHE=/tmp/satz-journal-go-cache go test
GOENV=off GOTOOLCHAIN=local GOCACHE=/tmp/satz-journal-go-cache go build -o journal .
```

Then use the executable directly:

```text
./journal init "path/to/My Journal"
./journal use "path/to/My Journal"
./journal
```

These examples run the local executable from `tools/journal` on macOS or Linux. If you install it on your PATH, use `journal` from any folder. On Windows, build or use `journal.exe` and run it from its folder or add that folder to your PATH.

Run `journal` in an interactive terminal to open the journal home screen. The first screen lets you **Create** (`c`) a journal or **Connect** (`a`) an existing one. Create asks for a parent folder, which defaults to the folder you started the command in, and then for the journal name. It creates `<parent>/<name>` and uses the name as the journal title. After setup, the home screen shows the current journal and offers **New entry** (Enter), **Open journal** (`o`), **Manage journals** (`m`), **Editor settings** (`e`), **Help** (`h`), and **Quit** (`q`). Create and Connect return to the home screen with that journal selected. New entry asks for a title, type, and optional keywords, adds the file to the entry list, and opens the chosen editor. Entry types accept `meeting`/`m`, `session`/`s`, or `notes`/`n`.

Manage journals lets you select a different journal, create or connect another, reconnect a moved folder, or remove a journal from the list. Removing it only forgets the registration; its files stay in place. The Open action opens the current journal folder in your editor, where you can open `main.typ` and run **Typst: Preview**. In a non-interactive terminal, use the commands below; with multiple registered journals, the chooser accepts a number, and Enter selects the most recently used journal. A leading `~` in a folder path expands to your home folder, for example `~/Documents/My Journal`.

The first time you open a journal or create an entry interactively, choose VS Code, your shell's `VISUAL` or `EDITOR` setting, or another editor command. You can skip opening; a created entry remains saved. The choice is saved and shown on the home screen. Press `e` there to change it or enter `/clear` to choose again. If an editor cannot be found, choose another or skip. The helper never edits shell startup files. Set `NO_COLOR` to disable color.

Use `journal editor --none` to leave files closed and print their paths. A one-time `journal new --editor "COMMAND"` still opens that entry. Use `journal editor "COMMAND"` to save an editor command, `journal editor` to see it, and `journal editor --clear` to return to environment-based selection. An explicit `journal new --editor "COMMAND"` takes precedence, followed by the saved preference, `VISUAL`, `EDITOR`, and automatic VS Code detection. Quote paths containing spaces inside the command, for example `journal editor '"/path with spaces/editor" --wait'`.

Entries with the same title on the same day get distinct filenames (for example, `-2.typ`); an existing entry is never overwritten.

Type `/cancel` at an entry prompt to stop without creating an entry. In the journal chooser, press `q` to cancel. At a chooser's folder or number prompt, enter `q` or `/cancel`; use `./q` if a folder is literally named `q`.

The helper uses a small `.satz-journal.lock` file to coordinate simultaneous entry creation. The operating system releases the lock if the helper exits; the file itself may remain and is safe to leave in place. Do not delete it while journal commands are running. New starters exclude it from Git.

If a registered journal moves, choose `r` in the journal chooser and enter its new folder, or run `journal reconnect OLD_PATH NEW_PATH`. The new location must be a compatible journal; reconnecting updates the existing registration without touching the journal files or other registered projects. Connecting an existing folder checks for `journal-style.typ` and the entry-registration files; arbitrary Typst projects are not imported automatically.

Run `journal journals` to manage the list even if only one journal is registered. Choose `f` to remove a journal from the list, or use `journal forget PATH`; both leave its files untouched. You can connect it again later.

`journal journals --details` also scans each journal's `entries/` folder and shows its entry count and most recently modified date. The ordinary chooser does not perform this scan. Counts include non-hidden `.typ` files whether or not they are included in the main document; dates are filesystem modification dates.

Use `journal rename PATH "DISPLAY NAME"` to change a journal's name in the chooser. This does not rename or move the journal folder, and the display name is retained when the journal is selected or reconnected.

Run `journal check PATH` for a read-only check of the journal's entry-list connection, directly included entry files, and template files. Omitting the path checks the journal containing the current directory, or the most recently selected journal. This checks the file structure; it does not compile the journal, evaluate custom include expressions, or validate Typst syntax.

New journals include editable `templates/meeting.typ`, `templates/session.typ`, and `templates/notes.typ` files. Edit their headings and text to change future entries; the helper supplies the title, date, and keywords separately, so there are no placeholders to maintain. Templates contain the entry's Typst body after its `#show: journal-entry.with(...)` rule. Before using a customized template, the helper compiles a temporary entry and reports any error without creating or registering the final entry. If a reference is unresolved in the entry alone, it retries with the whole journal so references to other entries can resolve. Each check is limited to 30 seconds. This check requires the [Typst CLI](https://typst.app/open-source/#download) on your PATH; the original templates do not require it. Existing journals without a `templates/` folder continue to use the built-in scaffolds.

Run `journal open [PATH]` to open a journal folder, or `journal template meeting [PATH]` to open a template (also accepts `session` and `notes`). `journal template-default meeting [PATH]` creates `templates/meeting.default.typ` as a separate reference copy. It never replaces an existing copy or customized template; compare and copy the parts you want manually.

`journal entries [PATH]` lists `.typ` files in `entries/` by modification time, `journal search "TEXT" [PATH]` finds case-insensitive matches in filenames or file contents, and `journal recent [PATH]` opens the most recently modified entry. These commands examine files in the folder, including entries that may not be included in the main document. Hidden temporary files are excluded; modification times reflect the filesystem, not necessarily when an entry was written.

To create an optional launcher, run `journal shortcut OUTPUT`, choosing a new filename ending in `.command` on macOS, `.desktop` on Linux, or `.cmd` on Windows. The launcher starts the journal chooser in a terminal and points to the current executable, so recreate it if the executable moves. Desktop environments may require marking a downloaded or newly created launcher as trusted before opening it. Existing files are never overwritten.

Existing journals retain their bundled Satz source. Run `journal update-satz [PATH]` to replace it with the runtime bundled in your CLI; the old folder is kept as a timestamped backup. Use `--check` to compare versions without changing files and `--yes` to skip confirmation. Entries and config are not changed. Automatic background updates are disabled. `journal starter-zip OUTPUT.zip` is a maintainer command for building the editable starter archive from the embedded files.

## Maintainer builds

Go is needed only to build the helper. From `tools/journal`, `./build-release.sh VERSION [OUTPUT_DIR]` creates versioned ZIPs for Windows, macOS, and Linux (amd64 and arm64), plus a `SHA256SUMS` file. Each archive includes the guide, source commit, and dependency licenses. The output directory must be empty and the working tree clean. The build uses the Go terminal libraries specified in `go.mod`; `journal version` displays the embedded version.

Publish the six ZIPs and `SHA256SUMS` together under the CLI tag. Verify the source revision recorded inside each ZIP before publication.
