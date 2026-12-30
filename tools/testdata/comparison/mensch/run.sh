#!/usr/bin/env bash
# Run from the Go module root.
set -euo pipefail
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/check" tools/testdata/comparison/mensch/main.go
cp tools/testdata/comparison/mensch/generate.cjs "$tmp/"
cd "$tmp"
npm install --ignore-scripts --no-audit --no-fund mensch@0.3.4
git clone -q --depth=1 --branch v0.3.4 https://github.com/brettstimmerman/mensch.git upstream
test "$(git -C upstream rev-parse HEAD)" = 1bd9f971261be24219c8c84beb370c0b753f51eb
node generate.cjs upstream 100000 > cases.jsonl
test "$(wc -l < cases.jsonl)" -eq 100090
./check < cases.jsonl
