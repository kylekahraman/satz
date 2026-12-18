"""Compile stable public starters against the actual published package."""
from pathlib import Path
import subprocess
import tempfile
import tomllib

import pymupdf


ROOT = Path(__file__).resolve().parents[2]
VERSION = tomllib.loads((ROOT / "typst.toml").read_text())["package"]["version"]


def main():
    with tempfile.TemporaryDirectory(prefix="satz-published-package-") as directory:
        stage = Path(directory)
        project = stage / "project"
        packages = stage / "packages"
        cache = stage / "cache"
        project.mkdir()
        packages.mkdir()
        cache.mkdir()
        sources = {
            "letter": f'''#import "@preview/satz:{VERSION}": letter
#show: letter.with(
  sender: (name: "Published Sender", street: "One Street", postal-code-city: "London"),
  recipient: (name: "Published Recipient", street: "Two Street", postal-code-city: "York"),
  date: "2026-10-22", subject: "Published letter", language: "en",
)
Letter marker.
''',
            "invoice": f'''#import "@preview/satz:{VERSION}": invoice
#show: invoice.with(
  sender: (name: "Published Company", street: "One Street", postal-code-city: "London", tax-number: "TAX-1", iban: "", bank: "Bank"),
  recipient: (name: "Published Customer", street: "Two Street", postal-code-city: "York"),
  date: "22.10.2026", invoice-number: "INV-1", service-date: "22.10.2026",
  subject: "Published invoice", items: (("Work", 1, 10),), qr: false,
)
Invoice marker.
''',
            "report": f'''#import "@preview/satz:{VERSION}": report
#show: report.with()
= Published report
Report marker.
''',
            "journal": f'''#import "@preview/satz:{VERSION}": journal-entry, journal-index
#journal-index()
#journal-entry(title: "Published entry", date: "2026-10-22")[Journal marker.]
''',
            "cover": f'''#import "@preview/satz:{VERSION}": cover-page
#cover-page(layout: "research", title: [Published cover marker.])
''',
        }
        for name, source in sources.items():
            path = project / f"{name}.typ"
            path.write_text(source)
            output = stage / f"{name}.pdf"
            result = subprocess.run(
                [
                    "typst", "compile", "--package-path", str(packages),
                    "--package-cache-path", str(cache), "--root", str(project),
                    str(path), str(output),
                ],
                text=True,
                capture_output=True,
            )
            assert result.returncode == 0, f"Published {VERSION} {name} starter failed:\n{result.stderr}"
            with pymupdf.open(output) as document:
                text = "\n".join(page.get_text() for page in document)
            marker = {
                "letter": "Letter marker.", "invoice": "Invoice marker.",
                "report": "Report marker.", "journal": "Journal marker.",
                "cover": "Published cover marker.",
            }[name]
            assert marker in text, f"Published {VERSION} {name} marker missing from PDF"

    print(f"Passed: letter, invoice, report, journal, and cover compile against isolated @preview/satz:{VERSION}.")


if __name__ == "__main__":
    main()
