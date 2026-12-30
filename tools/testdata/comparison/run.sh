#!/usr/bin/env bash
# Run from the Go module root. Keep the reference installation isolated.
set -euo pipefail
root=$PWD
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp -R tools/testdata/comparison/. "$work/"
go build -o "$work/go-mjml" ./cmd/mjml
go build -o "$work/check" "$work/compare.go"
go build -o "$work/all" "$work/all.go"
cd "$work"
npm install --ignore-scripts --no-audit --no-fund mjml@5.4.1 mocha@11.7.5 chai@4.5.0 chai-spies@1.1.0
git clone --quiet --depth 1 --branch v5.4.1 https://github.com/mjmlio/mjml.git upstream
test "$(git -C upstream rev-parse HEAD)" = 1c434fcbfd042ddfcb9fa4e0496f7eedf1d90bc7
bash cli.sh
cp -R upstream/packages/mjml/test suite/
sed -i 's|../../mjml-core/lib/index|mjml-core|g;s/export function extractStyle/exports.extractStyle = function extractStyle/' suite/test/*.js
node_modules/.bin/mocha --timeout 10000 'suite/test/*.test.js' --exclude '**/*cli.test.js'
./check 100 < upstream.jsonl
mkdir parser
cp -R upstream/packages/mjml-parser-xml/test parser/
cp parser-proxy.cjs parser/lib.js
(cd parser && ../node_modules/.bin/mocha --timeout 10000 "test/*.test.js" && ../check 9 < parser.jsonl)
node examples.cjs | ./check 49
node attributes.cjs | ./check 851
node options.cjs | ./check 16
node interactions.cjs | ./check 75
node pairs.cjs | ./check 2883
node edges.cjs | ./check 324
node tokenizer.cjs | ./check 603
node endings.cjs | ./check 621
node svgo/documents.cjs | ./check 88
node dispatch.cjs "$root/internal/htmlnano/svgo.json" | ./check 6017
node coverage.cjs > components.toml
diff -u <(sed -n '/^# Component inventory/,$p' "$root/design/parity.toml" | tail -n +2) components.toml
node all.cjs | ./all
# Combine seeds so a difference in the first batch does not hide later batches.
for seed in 7 100007 200007 300007; do
  node varied.cjs "$seed" 5000
done | ./check 20000
node varied.cjs 8978791 2000 | ./check 2000
if [[ ${VARIED_HTML:-0} == 1 ]]; then
  for seed in 777000111 778000114 779000117 780000120; do
    node varied-html.cjs "$seed" 5000
  done | ./check 20000
fi
if [[ ${MIXED_MAIL:-0} == 1 ]]; then
  node observatory.cjs "$root/internal/htmlnano/svgo.json" | ./check 20000
  node festival.cjs "$root/internal/htmlnano/svgo.json" | ./check 12000
fi
if [[ ${SEMANTIC:-0} == 1 ]]; then
  for seed in 903017 913019 923021 933023; do
    node semantic.cjs "$seed" 5000
  done | ./check 20000
fi
if [[ ${BENCH:-0} == 1 ]]; then
  (cd "$root" && go run "$work/bench/bench.go" "$work/bench/sample.mjml")
  node bench/bench.cjs
  node bench/large.cjs
  (cd "$root" && go run "$work/bench/bench.go" "$work/bench/large.mjml" large)
  node bench/bench.cjs bench/large.mjml
  cp bench/Cargo.toml.txt bench/Cargo.toml
  cargo run --release --manifest-path bench/Cargo.toml
fi

if [[ ${MAIL_VOCABULARY:-0} == 1 ]]; then
  for variant in full plain; do
    base=712044511
    if [[ $variant == plain ]]; then base=383650912; fi
    for i in 0 1 2 3; do
      node mail.cjs "$((base + i * 1000003))" 5000 "$variant"
    done | ./check 20000
  done
fi
if [[ ${MIXED_TAGS:-0} == 1 ]]; then
  for variant in full simple damage; do
    pids=()
    for shard in 0 1 2 3; do
      (node mixed-tags.cjs "$((651022013+shard*1000003))" 5000 "$variant" | ./check 5000) &
      pids+=("$!")
    done
    for pid in "${pids[@]}"; do wait "$pid"; done
  done
fi
if [[ ${NEWSLETTERS:-0} == 1 ]]; then
  for variant in newsletter newsletter-damage; do
    seeds=(823080025 735020014 736020017 796612024)
    if [[ $variant == newsletter-damage ]]; then
      seeds=(843080029 735020014 736020017 737020020)
    fi
    pids=()
    for seed in "${seeds[@]}"; do
      (node mixed-tags.cjs "$seed" 10000 "$variant" | ./check 10000) &
      pids+=("$!")
    done
    for pid in "${pids[@]}"; do wait "$pid"; done
  done
fi
