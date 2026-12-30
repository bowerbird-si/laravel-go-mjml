#!/usr/bin/env bash
# Run from the module root. The JavaScript dependencies stay outside the build.
set -euo pipefail
root=$PWD
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
tools=tools/testdata/comparison/dom
go build -o "$work/check" "$tools/main.go"
cp "$tools"/*.cjs "$work/"
cd "$work"
npm install --ignore-scripts --no-audit --no-fund mjml@5.4.1 @babel/parser@7.28.5
while read -r repo ver sha; do
  dir=${repo#*/}-$ver
  git init -q "$dir"
  git -C "$dir" fetch --quiet --depth=1 "https://github.com/$repo.git" "$sha"
  git -C "$dir" checkout --quiet FETCH_HEAD
  test "$(git -C "$dir" rev-parse HEAD)" = "$sha"
done <<'REPOS'
fb55/htmlparser2 7.2.0 e7cf231a6d2b3e139e231a284bf85c3c0ea34221
fb55/htmlparser2 9.1.0 e2939a6c7b05d5c4845b4a2e458a4fc0a65a321d
fb55/htmlparser2 10.1.0 57ace50bf6eb3bfab0468deafe10d0a8a2f233aa
fb55/domhandler 5.0.3 767c031b7db3ed79cde865dc368b2de930ae1934
cheeriojs/dom-serializer 2.0.0 add044a9615207b80a389b44619e2ad4cc4b8cae
fb55/entities 3.0.1 98bb8e14c59a61473a6725a7fec10d600ac914da
fb55/entities 4.5.0 61afd4701eaa736978b13c7351cd3de9a96b04bc
fb55/entities 7.0.1 994259f32eba1c822c16da075656f745c493c560
REPOS
node fixtures.cjs "$work" > fixtures.jsonl
test "$(wc -l < fixtures.jsonl)" -eq 13950
./check < fixtures.jsonl
node generate.cjs 300000 > generated.jsonl
test "$(wc -l < generated.jsonl)" -eq 300000
./check < generated.jsonl
if [[ ${GOLDEN:-0} == 1 ]]; then
  sed -n '1,45p;176386p;184928p;206944p;232732p;242662p;278190p;278611p;299993,300000p' generated.jsonl > "$root/internal/dom/testdata/roundtrip.jsonl"
fi
