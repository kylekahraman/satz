# Journal CLI post-MVP roadmap

The journal helper remains a separate executable in the Satz repository. The general Satz CLI remains an open future decision. Journal files stay usable without the executable.

## Implemented

- Home screen, highlighted keyboard chooser, plain-input fallback, no-color mode and entry-prompt cancellation.
- Multiple registered journals, reconnecting, list-only rename and removal, read-only setup check, and editor preferences.
- Open journal and template shortcuts; a separate default template copy that never overwrites a customization.
- List, search and reopen entry files; optional chooser counts and filesystem modification dates; optional platform launcher generation.
- The bundled Satz runtime is a checked release artifact. `tools/journal/sync-runtime.sh` copies the current package into `tools/journal/runtime/`, and `go test` fails when the bundle or its version stamp is stale. New journals receive that snapshot; existing journals keep their own `_satz/` copy.
- Versioned platform archives with checksums, documentation and dependency licenses. `journal update-satz` replaces a journal's bundled runtime from the CLI and saves a timestamped backup; automatic background updates remain disabled.

See [the starter guide](journal-starter.md) for commands and their limitations.

## Planned

- **CLI self-update.** Add an explicit `journal self-update` command that reads the latest GitHub Release, chooses the archive for the current OS and architecture, verifies `SHA256SUMS`, and replaces the running binary. Keep it opt-in; do not check for updates in the background. Windows needs a small replace-after-exit helper. Add signature verification after the release process is stable.

## Verification and release gates

- The Go suite includes customized-template compilation, cross-entry references, concurrent writes, editor preference, entry discovery, and a subprocess executable workflow. Run `cd tools/journal && go test -count=1 ./...` and `go vet ./...`.
- The suite checks that `tools/journal/runtime/` matches the package source and that `runtime/VERSION.txt` matches `typst.toml`. After any package source change, run `tools/journal/sync-runtime.sh`, then `tools/journal/sync-runtime.sh --check`, and commit the synced runtime with the package change.
- `update-satz` tests cover backup creation, check and no-op behavior, symlink refusal, and unchanged config and entry list.
- Run `go test -race -count=1 ./...` on a supported local toolchain.
- Exercise the terminal interface, cancellation and a generated launcher on macOS. The most recent local macOS arm64 run passed; rerun against the final build before release.
- Build versioned archives with `tools/journal/build-release.sh VERSION OUTPUT_DIR` and verify every file with `shasum -a 256 -c SHA256SUMS` or `sha256sum -c SHA256SUMS`.
- Local verification on macOS arm64: the Go suite and race checks passed, the chooser scrolled and cancelled in a 40-by-10 pseudo-terminal with 20 journals, and all six `0.2.0-dev4` archive checksums passed. The extracted macOS arm64 binary reported its embedded version. These archives are unsigned development artifacts.
- Native Linux, Windows and macOS tests passed in [CI run 42295544505](https://github.com/kylekahraman/satz/actions/runs/42295544505) for source `f3ca453e82d24dcad1b7332d7228033f8cc14800`. Windows additionally repeated the concurrent-entry checks five times. The `0.2.0-dev6` archives were built locally from that exact commit and their six checksums verified; they remain unsigned development artifacts.

## Public distribution review

[Satz Journal CLI 0.2.1](https://github.com/kylekahraman/satz/releases/tag/tools/journal/v0.2.1) uses the separate tag `tools/journal/v0.2.1`. Its six archives contain the executable, installation guide, source revision and licenses. Check `journal version` for the CLI and bundled Satz versions. Existing journals retain their own snapshot.

The executables have no publisher signature or notarization. Checksums verify archive integrity. Publisher signing and self-update remain future work.
