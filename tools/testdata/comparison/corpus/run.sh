#!/usr/bin/env bash
# Run from the Go module root. Source fixtures stay in a temporary directory.
set -euo pipefail
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
tools=tools/testdata/comparison
go build -o "$work/check" "$tools/compare.go"
cp "$tools/corpus/generate.cjs" "$work/"
cd "$work"
npm install --ignore-scripts --no-audit --no-fund mjml@5.4.1 js-beautify@2.0.3
while read -r repo dir sha; do
  git init -q "$dir"
  git -C "$dir" fetch --quiet --depth=1 "https://github.com/$repo.git" "$sha"
  git -C "$dir" checkout --quiet FETCH_HEAD
  test "$(git -C "$dir" rev-parse HEAD)" = "$sha"
  grep -qi 'MIT License' "$dir/LICENSE"
done <<'REPOS'
postcss/postcss-parser-tests postcss-parser-tests-8.10.0 e452b5c3650093c06e3023b7122c9133c4eeaa88
beautifier/js-beautify js-beautify-2.0.3 20ff725dbe9fe28fbf779c3ef38efdd827cea995
svg/svgo svgo-4.1.0 5765cbe4e0a930dca648c6b81d335b1522cd7375
REPOS
node generate.cjs "$work" "$work/svgo-4.1.0" | ./check 79818
