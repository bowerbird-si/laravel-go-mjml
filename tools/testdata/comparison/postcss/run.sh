#!/usr/bin/env bash
# Run from the module root. The JavaScript dependencies stay outside the build.
set -euo pipefail
root=$PWD
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
tools=tools/testdata/comparison/postcss
go build -o "$work/check" "$tools/main.go"
cp "$tools"/*.cjs "$work/"
cd "$work"
npm install --ignore-scripts --no-audit --no-fund postcss@8.5.35 cssnano@8.0.10 cssnano-preset-lite@4.0.6 postcss-discard-empty@7.0.3 postcss-discard-comments@7.0.8 postcss-normalize-whitespace@7.0.3 postcss-selector-parser@7.2.1 @babel/parser@7.28.5
while read -r repo ver sha; do
  dir=${repo#*/}-$ver
  git init -q "$dir"
  git -C "$dir" fetch --quiet --depth=1 "https://github.com/$repo.git" "$sha"
  git -C "$dir" checkout --quiet FETCH_HEAD
  test "$(git -C "$dir" rev-parse HEAD)" = "$sha"
done <<'REPOS'
postcss/postcss 8.5.35 7c6320aa2e0b538be78d7a10e1c0668d167df1b8
postcss/postcss-parser-tests 8.10.0 e452b5c3650093c06e3023b7122c9133c4eeaa88
cssnano/cssnano cssnano-preset-lite@4.0.6 ed403dbb66413f54f0f6b6674c5ec720704cea6f
REPOS
node generate.cjs "$work" 100000 > cases.jsonl
test "$(wc -l < cases.jsonl)" -eq 100261
./check < cases.jsonl
if [[ ${GOLDEN:-0} == 1 ]]; then
  sed -n '262,310p;1400p;2451p;4874p;12835p;14186p;20109p;32615p;59815p;93804p' cases.jsonl > "$root/internal/postcss/testdata/lite.jsonl"
fi
