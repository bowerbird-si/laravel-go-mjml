const { generate, attrs } = require('./surface.cjs')
const preset = require('mjml-preset-core')
const components = new Map(),
  attributes = new Map(),
  edges = new Map()
function incr(m, k) {
  m.set(k, (m.get(k) || 0) + 1)
}
for (let i = 0; i < 100394; i++) {
  const { source } = generate(i)
  const stack = []
  for (const [, end, name, rest] of source.matchAll(
    /<(\/?)(mjml|mj-[a-z-]+)\b([^>]*)>/g,
  )) {
    if (end) {
      if (stack.pop() !== name) throw Error('tree mismatch')
      continue
    }
    incr(components, name)
    if (stack.length) incr(edges, stack.at(-1) + ' ' + name)
    if (!rest.endsWith('/')) stack.push(name)
    for (const [, key] of rest.matchAll(/([\w-]+)="/g))
      incr(attributes, name + ' ' + key)
  }
}
function table(title, rows) {
  console.log('\n## ' + title + '\n\n| Name | Occurrences |\n| --- | ---: |')
  for (const [name, n] of rows) {
    console.log('| ' + name + ' | ' + n + ' |')
    if (n < 100) process.exitCode = 1
  }
}
console.log(
  '# Surface generator counts\n\nOpening tags and explicit attributes across 100,394 distinct inputs at seed 5412026. Each source counts once across output modes. Include contents are excluded. The dependency table expands the mj-attributes wildcard over preset components.',
)
table('Tags', [...components].sort())
table(
  'Declared attributes',
  attrs
    .map(([tag, key]) => 'mj-' + tag + ' ' + key)
    .sort()
    .map((key) => [key, attributes.get(key) || 0]),
)
const pairs = []
for (const [parent, deps] of Object.entries(preset.dependencies)) {
  for (const child of deps) {
    const names =
      typeof child === 'string'
        ? [child]
        : preset.components.map((c) => c.getTagName())
    for (const name of names) {
      const key = parent + ' ' + name
      pairs.push([key, edges.get(key) || 0])
    }
  }
}
table('Allowed parent and child pairs', pairs.sort())
