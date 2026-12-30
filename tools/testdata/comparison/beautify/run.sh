#!/usr/bin/env bash
# Run from the Go module root.
set -euo pipefail
root=$PWD
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
tools=tools/testdata/comparison/beautify
go build -o "$work/check" "$tools/main.go"
cp "$tools/generate.cjs" "$work/"
cd "$work"
npm install --ignore-scripts --no-audit --no-fund js-beautify@2.0.3
git init -q upstream
git -C upstream fetch --quiet --depth=1 https://github.com/beautifier/js-beautify.git 20ff725dbe9fe28fbf779c3ef38efdd827cea995
git -C upstream checkout --quiet FETCH_HEAD
for kind in css html javascript; do
  node generate.cjs upstream "$kind" 100000 > "$kind.jsonl"
  case $kind in
    css) expected=101013 ;;
    html) expected=104076 ;;
    javascript) expected=107899 ;;
  esac
  test "$(wc -l < "$kind.jsonl")" -eq "$expected"
  ./check "$kind" < "$kind.jsonl"
  if [[ ${GOLDEN:-0} == 1 ]]; then
    tail -n 100000 "$kind.jsonl" | sed -n '1,45p;1705p;8602p;35019p;99873p' > "$root/internal/beautify/testdata/$kind.jsonl"
  fi
done
