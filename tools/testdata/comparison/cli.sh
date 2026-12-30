#!/usr/bin/env bash
# Run in the isolated comparison directory after building the Go CLI.
set -euo pipefail
mkdir -p cli/test
cp upstream/packages/mjml/test/*include*cli.test.js cli/test/
# First run the unmodified tests against the reference executable.
mkdir -p cli/bin
ln -s "$PWD/node_modules/mjml/bin/mjml" cli/bin/mjml
node_modules/.bin/mocha --timeout 15000 'cli/test/*.test.js'
# Only replace the program launched by execFile. Keep arguments and assertions.
sed -i "s/run('node', args,/run(process.env.GO_MJML, args.slice(1),/g" cli/test/*.test.js
GO_MJML="$PWD/go-mjml" node_modules/.bin/mocha --timeout 15000 'cli/test/*.test.js'
