// Feed the JSON lines from surface.cjs to record representative CI examples.
const readline = require('node:readline')
const wanted = new Set(
  process.argv.includes('--endings')
    ? [
        0, 1, 2, 3, 7, 17, 18, 19, 20, 42, 60, 80, 100, 120, 140, 160, 180, 200,
        201, 202, 203, 205,
      ]
    : process.argv.includes('--interactions')
      ? [0, 6, 14, 18, 22]
      : [7, 17, 55, 136, 143, 280, 318, 367, 572, 7099],
)
;(async () => {
  const groups = new Map()
  for await (const line of readline.createInterface({ input: process.stdin })) {
    const c = JSON.parse(line)
    if (!wanted.has(c.i)) continue
    if (!groups.has(c.i))
      groups.set(c.i, {
        source: c.source,
        options: c.options,
        partials: c.partials,
        outputs: {},
      })
    groups.get(c.i).outputs[c.mode] = { html: c.html, error: c.error }
  }
  if (groups.size !== wanted.size) throw Error('missing input')
  console.log(JSON.stringify([...groups.values()], null, 2))
})()
