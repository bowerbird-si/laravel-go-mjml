#!/usr/bin/env bash
# Run from the Go module root. The optional gallery stays in temporary storage.
set -euo pipefail
root=$PWD
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp -R tools/testdata/comparison/. "$work/"
go build -o "$work/check" "$work/compare.go"
cd "$work"
npm install --ignore-scripts --no-audit --no-fund mjml@5.4.1
checkout(){
  git init -q "$1"
  git -C "$1" fetch -q --depth=1 "https://github.com/mjmlio/$1.git" "$2"
  git -C "$1" checkout --quiet --detach FETCH_HEAD
  test "$(git -C "$1" rev-parse HEAD)" = "$2"
}
checkout mjml-app 815823cbd13aae72b0e9aa70d710ff03f56711c9
checkout gulp-mjml 44ec51b1537087b87f2421a371c2d1e511fd0712
if [[ ${GALLERY:-0} == 1 ]];then
  checkout email-templates a7230b13086c1746524839768fe0bc15a897d960
  node templates.cjs --local-gallery | ./check 87
else
  node templates.cjs | ./check 12
fi
node settings.cjs | ./check 69
node surface-counts.cjs > counts.md
diff -u "$root/design/surface.md" counts.md
node surface.cjs | ./check 301182
