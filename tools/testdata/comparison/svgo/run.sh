#!/usr/bin/env bash
# Run from the module root. Use the same options as htmlnano's safe preset.
set -euo pipefail
root=$PWD
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
tools=tools/testdata/comparison
go build -o "$work/check" "$tools/htmlnano/main.go"
cp "$tools"/svgo/{tables.mjs,generate.cjs} "$work/"
cd "$work"
npm install --ignore-scripts --no-audit --no-fund mjml@5.4.1 htmlnano@3.3.1 svgo@4.1.0
git init -q upstream
git -C upstream fetch --quiet --depth=1 https://github.com/svg/svgo.git 5765cbe4e0a930dca648c6b81d335b1522cd7375
git -C upstream checkout --quiet FETCH_HEAD
node tables.mjs upstream >svgo.json
cmp svgo.json "$root/internal/htmlnano/svgo.json"
node generate.cjs upstream >cases.jsonl
test "$(wc -l < cases.jsonl)" -eq 100283
./check <cases.jsonl
if [[ ${GOLDEN:-0} == 1 ]]; then
  sed -n '284,315p' cases.jsonl >"$root/internal/htmlnano/testdata/svg.jsonl"
fi
