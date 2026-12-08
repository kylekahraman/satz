#!/bin/sh
set -eu

# Keep tools/journal/runtime in sync with the Satz package source.
# Usage:
#   tools/journal/sync-runtime.sh          update the bundled runtime
#   tools/journal/sync-runtime.sh --check  fail if the bundled runtime is stale

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
root=$(CDPATH= cd -- "$script_dir/../.." && pwd)
runtime="$script_dir/runtime"
check=false
if [ "${1:-}" = "--check" ]; then
	check=true
fi

version=$(sed -n 's/^version = "\([^"]*\)"$/\1/p' "$root/typst.toml")
if [ -z "$version" ]; then
	printf 'Cannot read version from %s/typst.toml\n' "$root" >&2
	exit 1
fi
revision=$(git -C "$root" rev-parse HEAD)
if [ -n "$(git -C "$root" status --porcelain --untracked-files=no -- '*.typ' typst.toml ':(exclude)tools/journal/**')" ]; then
	revision="$revision-dirty"
fi

stage=$(mktemp -d "${TMPDIR:-/tmp}/satz-journal-runtime.XXXXXX")
trap 'rm -rf "$stage"' EXIT HUP INT TERM

for file in "$root"/*.typ "$root"/LICENSE; do
	cp "$file" "$stage/"
done
for dir in article book dfg-proposal gastspielvertrag invoice journal legal-complaint letter nwo-proposal proposal report; do
	mkdir -p "$stage/$dir"
	find "$root/$dir" -maxdepth 1 -type f -name '*.typ' \
		! -name 'example*.typ' ! -name 'heading-test.typ' \
		-exec cp {} "$stage/$dir/" \;
done
printf 'Satz %s\nSource revision: %s\n' "$version" "$revision" > "$stage/VERSION.txt"

if $check; then
	if ! diff -r -x VERSION.txt "$stage" "$runtime"; then
		printf 'Journal runtime is stale. Run tools/journal/sync-runtime.sh and commit the result.\n' >&2
		exit 1
	fi
	if [ "$(head -n 1 "$runtime/VERSION.txt")" != "Satz $version" ]; then
		printf 'Journal runtime version stamp is stale. Run tools/journal/sync-runtime.sh and commit the result.\n' >&2
		exit 1
	fi
	printf 'Journal runtime matches Satz %s.\n' "$version"
	exit 0
fi

if command -v rsync >/dev/null 2>&1; then
	rsync -a --delete "$stage/" "$runtime/"
else
	find "$runtime" -mindepth 1 -maxdepth 1 -exec rm -rf {} +
	cp -R "$stage"/. "$runtime"/
fi
printf 'Journal runtime synced to Satz %s (%s).\n' "$version" "$revision"
