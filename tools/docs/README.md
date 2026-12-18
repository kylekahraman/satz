# Documentation maintenance

Public site: https://kylekahraman.github.io/satz/

The site uses Astro Starlight. With Node.js 24 and Go 1.24 or newer installed, run:

```sh
npm ci
npm run build
python3 tools/docs/check.py  # Python 3.11 or newer
```

The production build includes `site/journal-starter.zip` from the CLI’s embedded starter. Use `npm run preview` to test the download. The Astro dev server only serves the pages.

Run `python3 tools/docs/api_reference.py` after editing function comments or regenerating hovers. Its `--check` mode detects stale example and argument text on the eight API pages. Maintain signatures and section anchors in Markdown.

Run `python3 tools/docs/changelog.py` after editing the repository `CHANGELOG.md`. It regenerates `docs/site/changelog.md`; `--check` detects a stale site page.

Run `python3 tools/docs/config_hover.py` after changing shared config descriptions or template defaults, and `python3 tools/docs/config_hover.py --check` to check generated hovers. Shared descriptions live in `defaults.typ`; template-specific defaults are drawn from `docs/configuration-reference.md`, and scope notes are maintained in the generator.

Package version strings in `docs/site` come from `typst.toml`: use `{{version}}` in Markdown and `{{version-footer}}` for the repeated published-package note. The Sätteri plugin in `tools/docs/satteri-plugin.mjs` expands both during the Astro build, and `check.py` expands `{{version}}` before compiling examples. Generated API pages use the same tokens, so a version bump in `typst.toml` updates the site on the next build.

The check compiles complete `@preview/satz:{version}` examples from the published
package and any `@local` examples from this checkout in a temporary package directory.
It requires the Typst CLI and access to uncached packages. It checks internal
links, anchors, document language and top-level headings in the built site.
When promoting a release, update the published import in the checker and
tutorials together. Keep unreleased settings in the development guide.

The GitHub Actions workflow builds pull requests and deploys main-branch pushes
or manual runs to GitHub Pages. The repository's Pages setting must use GitHub
Actions. Do not commit the generated `site/` directory or compiled PDFs.

Keep beginner examples on the published API. Label development-only features,
keep multi-file setup optional, and use descriptive links and ordered setup
steps. Review navigation and search in the browser after structural changes.
