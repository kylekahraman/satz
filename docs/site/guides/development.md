---
title: "Development versions and updates"
---

Use `@preview/satz:{{version}}` for the published tutorials. Follow these steps only to test local edits to the Satz source. Changes in a linked checkout affect every document that uses it.

## Make the local package available

1. Install the [Typst CLI](https://github.com/typst/typst#installation) and clone or locate the Satz repository. The checkout's `typst.toml` identifies it as version `{{version}}`.
2. Create a document project folder and a local package directory inside it:

   ```sh
   mkdir -p packages/local/satz
   ln -s /absolute/path/to/satz packages/local/satz/{{version}}
   ```

   Replace `/absolute/path/to/satz` with the path to the repository checkout. On Windows, create a directory symlink to the checkout with the equivalent command for your shell.

3. Create `main.typ` in the project folder. Local examples import the package as `@local/satz:{{version}}`.
4. Compile from the project folder and pass the package directory:

   ```sh
   typst compile --package-path packages main.typ
   ```

Keep images, bibliography files, and included section files in the project folder so their relative paths work when you move or share the project. You can also open the project in VS Code with Tinymist and use its preview; make sure its package path points to `packages`.

## Import directly from the repository

If you do not want to set up a local Typst package directory, clone the Satz repository into a folder called `satz` inside your document project. Import the checked-out implementation directly:

```typst
#import "satz/lib.typ": letter
#show: letter.with(sender: (name: "Alex Example", street: "One Street", postal-code-city: "12345 City"))
Hello,

This example uses the Satz source checkout in the project folder.
```

Compile from the project folder with `typst compile --root . main.typ`, or preview `main.typ` in your editor. Record the repository commit you use if you need to reproduce the same layout later. Source changes can change your output.

## Live local package or copied runtime?

The `@local` namespace is a Typst convention for packages available on your computer. It is not a package your colleagues can download from Universe. Use the `@preview` namespace after the release is published.

The journal starter's `_satz` directory is a copied runtime. It makes a project portable and remains at that snapshot. Check `journal --help` for the update options in your installed version.

## Where is the source for a feature?

Use [the repository](https://github.com/kylekahraman/satz) for development code and detailed technical guides. The public site keeps beginner paths separate from API design and parity audits.
