"""Stage the manifest-selected package tree and compile representative starters."""
from pathlib import Path, PurePosixPath
import re
import shutil
import struct
import subprocess
import tempfile
import tomllib


ROOT = Path(__file__).resolve().parents[2]


def included(path, patterns):
    value = PurePosixPath(path).as_posix()
    for pattern in patterns:
        prefix = pattern.removesuffix("/**").rstrip("/")
        if value == pattern or value == prefix or value.startswith(prefix + "/"):
            return False
        if "/" not in pattern and PurePosixPath(value).name == pattern:
            return False
        if PurePosixPath(value).match(pattern):
            return False
    return True


def main():
    manifest = tomllib.loads((ROOT / "typst.toml").read_text())["package"]
    version = manifest["version"]
    patterns = manifest.get("exclude", [])
    files = subprocess.run(
        ["git", "ls-files", "-co", "--exclude-standard", "-z"],
        cwd=ROOT,
        check=True,
        capture_output=True,
    ).stdout.decode().split("\0")
    files = [path for path in files if path and included(path, patterns)]
    assert manifest["entrypoint"] in files
    assert "LICENSE" in files
    assert not any(path == "tools" or path.startswith("tools/") for path in files), "tools/** leaked into package"
    assert not any(path == "workbook-conversion" or path.startswith("workbook-conversion/") for path in files), "workbook conversion leaked into package"

    with tempfile.TemporaryDirectory(prefix="satz-staged-package-") as directory:
        stage = Path(directory)
        packages = stage / "packages"
        package_dir = packages / "local" / manifest["name"] / version
        for relative in files:
            source = ROOT / relative
            if source.is_file():
                destination = package_dir / relative
                destination.parent.mkdir(parents=True, exist_ok=True)
                shutil.copy2(source, destination)

        project = stage / "project"
        project.mkdir()
        starters = {
            "report": f'''#import "@local/{manifest['name']}:{version}": report
#show: report.with()
= Release candidate
Report body.
''',
            "article": f'''#import "@local/{manifest['name']}:{version}": article
#show: article.with(title: [Candidate article])
= Methods
Article body.
''',
            "journal": f'''#import "@local/{manifest['name']}:{version}": journal-entry, journal-index
#journal-index()
#journal-entry(title: "Candidate entry", date: "2026-10-22")[Journal body]
''',
            "letter": f'''#import "@local/{manifest['name']}:{version}": letter
#show: letter.with(sender: (name: "Sender", street: "One Street", postal-code-city: "City"), recipient: (name: "Recipient", street: "Two Street", postal-code-city: "City"))
Letter body.
''',
            "invoice": f'''#import "@local/{manifest['name']}:{version}": invoice
#show: invoice.with(items: ((description: "Work", quantity: 1, unit-price: 10),), qr: false)
Invoice body.
''',
            "cover": f'''#import "@local/{manifest['name']}:{version}": cover-page, research-cover, minimal-cover
#cover-page(title: "Candidate cover")
#cover-page(layout: "classic", body: [Custom])
#cover-page(body: [Default slots])
#research-cover(title: "Research")
#minimal-cover(title: "Minimal")
''',
            "configuration": f'''#import "@local/{manifest['name']}:{version}": custom
#show: custom.with(config: (
  typography: (font: "Libertinus Serif", size: 12pt),
  colors: (brand-primary: rgb("#355D50")),
))
= Candidate configuration
Configuration marker.
''',
            "proposal": f'''#import "@local/{manifest['name']}:{version}": research-proposal
#show: research-proposal.with(title: "Candidate proposal", applicants: ("Researcher",), institution: ("Institute",))
= Aims
Proposal body.
''',
        }
        # Test each README block independently, as the Universe checker does.
        preview = packages / "preview" / manifest["name"] / version
        preview.parent.mkdir(parents=True)
        shutil.copytree(package_dir, preview)
        readme = (preview / "README.md").read_text()
        examples = re.findall(r"^```typst\n(.*?)^```", readme, re.M | re.S)
        assert examples, "No README examples found"
        for index, code in enumerate(examples, 1):
            starters[f"readme-{index}"] = code

        for name, source in starters.items():
            path = project / f"{name}.typ"
            path.write_text(source)
            output = stage / f"{name}.pdf"
            result = subprocess.run(
                ["typst", "compile", "--package-path", str(packages), "--root", str(project), str(path), str(output)],
                text=True,
                capture_output=True,
            )
            assert result.returncode == 0, f"{name} starter failed from staged package:\n{result.stderr}"

        removed_name = project / "removed-personal.typ"
        removed_name.write_text(f'''#import "@local/{manifest['name']}:{version}": personal
= Removed API
''')
        result = subprocess.run(
            ["typst", "compile", "--package-path", str(packages), "--root", str(project), str(removed_name), str(stage / "removed-personal.pdf")],
            text=True,
            capture_output=True,
        )
        assert result.returncode != 0, f"personal unexpectedly remains in the {version} public API"

        template = manifest.get("template")
        if template:
            template_dir = package_dir / template["path"]
            assert template_dir.is_dir(), "Missing template path in staged package"
            entrypoint = template_dir / template["entrypoint"]
            assert entrypoint.is_file(), "Missing template entrypoint"
            thumbnail = ROOT / template["thumbnail"]
            assert thumbnail.is_file(), "Missing template thumbnail"
            data = thumbnail.read_bytes()
            assert data.startswith(b"\x89PNG\r\n\x1a\n"), "Template thumbnail must be a PNG"
            width, height = struct.unpack(">II", data[16:24])
            assert max(width, height) >= 1080, "Template thumbnail longer edge must be at least 1080 px"
            assert len(data) <= 3 * 1024 * 1024, "Template thumbnail must not exceed 3 MiB"
            published_import = f'@preview/{manifest["name"]}:{version}'
            template_sources = list(template_dir.rglob("*.typ"))
            assert any(published_import in source.read_text() for source in template_sources), (
                f"Template must import {published_import}"
            )
            starter = stage / "template-starter"
            result = subprocess.run(
                [
                    "typst", "init", "--package-path", str(packages),
                    f'@local/{manifest["name"]}:{version}', str(starter),
                ],
                text=True,
                capture_output=True,
            )
            assert result.returncode == 0, f"typst init failed for template:\n{result.stderr}"
            for source in starter.rglob("*.typ"):
                text = source.read_text()
                assert "@local/" not in text, "Template must not use local package imports"
                source.write_text(text.replace(published_import, f'@local/{manifest["name"]}:{version}'))
            result = subprocess.run(
                [
                    "typst", "compile", "--package-path", str(packages),
                    "--root", str(starter),
                    str(starter / template["entrypoint"]), str(stage / "template.pdf"),
                ],
                text=True,
                capture_output=True,
            )
            assert result.returncode == 0, f"Template starter failed:\n{result.stderr}"

    print(f"Passed: staged {len(files)} files as isolated Satz {version}; report, article, journal, letter, invoice, cover, proposal, configuration, and template starters compile.")


if __name__ == "__main__":
    main()
