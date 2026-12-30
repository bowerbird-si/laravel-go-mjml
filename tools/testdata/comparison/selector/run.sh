#!/usr/bin/env bash
# Run from the module root. The JavaScript dependencies stay outside the build.
set -euo pipefail
root=$PWD
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
tools=tools/testdata/comparison/selector
go build -o "$work/check" "$tools/main.go"
cp "$tools"/*.cjs "$work/"
cd "$work"
npm install --ignore-scripts --no-audit --no-fund css-select@5.2.2 css-what@6.2.2 cheerio-select@2.1.0 nth-check@2.1.1 htmlparser2@10.1.0 @babel/parser@7.28.5
while read -r repo ver sha; do
  dir=${repo#*/}-$ver
  git init -q "$dir"
  git -C "$dir" fetch --quiet --depth=1 "https://github.com/$repo.git" "$sha"
  git -C "$dir" checkout --quiet FETCH_HEAD
  test "$(git -C "$dir" rev-parse HEAD)" = "$sha"
done <<'REPOS'
fb55/css-what 6.2.2 78f5e94fd0126e8574002444bd55d422533fd661
fb55/css-select 5.2.2 93caad96c807da1d48f08166ef14cf26916b9364
cheeriojs/cheerio-select 2.1.0 ef063a6ca4c3f0d02d2fc3505e750b6fb81c448d
fb55/nth-check 2.1.1 639fd2a4000b69f82350aad8c34cb43f77e483ba
REPOS
node generate.cjs "$work" 100000 > cases.jsonl
test "$(wc -l < cases.jsonl)" -eq 102456
./check < cases.jsonl
