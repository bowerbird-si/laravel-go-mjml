#!/usr/bin/env bash
# Run from the module root with Node 22.13 or newer.
set -euo pipefail
root=$PWD
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
tools=tools/testdata/comparison/htmlnano
go build -o "$work/check" "$tools/main.go"
cp "$tools"/*.cjs "$work/"
cd "$work"
npm install --ignore-scripts --no-audit --no-fund mjml@5.4.1 htmlnano@3.3.1 svgo@4.1.0 @babel/parser@7.28.5
git init -q upstream
git -C upstream fetch --quiet --depth=1 https://github.com/maltsev/htmlnano.git 3ce27d34229076a4ecf5d1a6877afa227d0a0ad7
git -C upstream checkout --quiet FETCH_HEAD
node tables.cjs >tables.json
cmp tables.json "$root/internal/htmlnano/tables.json"
node generate.cjs upstream 100000 > cases.jsonl
test "$(wc -l < cases.jsonl)" -eq 100136
./check < cases.jsonl
if [[ ${GOLDEN:-0} == 1 ]]; then
  sed -n '137,178p;1674p;5272p;38977p;53867p;76807p' cases.jsonl > "$root/internal/htmlnano/testdata/minify.jsonl"
fi
