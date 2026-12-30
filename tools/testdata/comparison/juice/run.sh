#!/usr/bin/env bash
# Run from the Go module root.
set -euo pipefail
root=$PWD
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cp tools/testdata/comparison/juice/generate.cjs "$tmp/"
cd "$tmp"
npm install --ignore-scripts --no-audit --no-fund mjml@5.4.1
git clone -q --depth=1 --branch v11.1.1 https://github.com/Automattic/juice.git upstream
test "$(git -C upstream rev-parse HEAD)" = a39341e84aac1dfb0c59c80ff57909ef90095d21
node generate.cjs upstream 100000 > cases.jsonl
test "$(wc -l < cases.jsonl)" -eq 100130
cd "$root"
MJML_JUICE_CASES="$tmp/cases.jsonl" go test -count=1 -v -run '^TestJuiceReference$' .
if [[ ${GOLDEN:-0} == 1 ]]; then
  grep -v '"file":' "$tmp/cases.jsonl" | sed -n '1,40p' >testdata/juice.jsonl
fi
