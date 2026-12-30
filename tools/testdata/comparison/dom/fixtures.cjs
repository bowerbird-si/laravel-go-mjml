// Extract data only. Do not execute test files from the upstream checkouts.
const { parse } = require('@babel/parser')
const fs = require('node:fs')
const record = require('./generate.cjs')
const base = process.argv[2]
const read = (f) => fs.readFileSync(base + '/' + f, 'utf8')
function walk(node, fn) {
  if (!node || typeof node !== 'object') return
  if (fn(node) === false) return
  for (const x of Object.values(node)) walk(x, fn)
}
function literal(x, vars = {}) {
  if (!x) return
  if (x.type === 'Identifier') return vars[x.name]
  if (x.type === 'TemplateLiteral' && !x.expressions.length)
    return x.quasis[0].value.cooked
  if (x.type === 'ObjectExpression')
    return Object.fromEntries(
      x.properties.map((p) => [p.key?.name, literal(p.value, vars)]),
    )
  if (x.type === 'BinaryExpression' && x.operator === '+')
    return literal(x.left, vars) + literal(x.right, vars)
  return x.value
}
function fromSpec(file, v) {
  const tree = parse(read(file), {
    sourceType: 'module',
    plugins: ['typescript'],
  })
  const suite = file.split('/')[0]
  let shared = false
  walk(tree, (n) => {
    if (n.type === 'FunctionDeclaration' && n.id?.name === 'testBody')
      shared = true
    if (n.type !== 'CallExpression' || !['it', 'test'].includes(n.callee.name))
      return
    const vars = {}
    let count = 0
    walk(n.arguments[1], (x) => {
      if (x.type === 'VariableDeclarator')
        vars[x.id.name] = literal(x.init, vars)
      if (x.type !== 'CallExpression') return
      const name = x.callee.name || x.callee.property?.name
      if (
        ![
          'runTest',
          'tokenize',
          'parseDocument',
          'parseDOM',
          'htmlFunc',
          'html',
          'xml',
          'end',
          'write',
          'parseChunk',
          'parse',
        ].includes(name)
      )
        return
      const args = x.arguments.map((y) => literal(y, vars))
      let [source, options = {}] = args
      if (name === 'html' && typeof source === 'object') {
        options = { ...source, ...args[2] }
        source = args[1]
      }
      if (typeof source !== 'string') {
        if (['runTest', 'tokenize', 'xml', 'html', 'htmlFunc'].includes(name))
          throw Error(file + ':' + x.loc.start.line)
        return
      }
      if (name === 'xml') options.xmlMode = true
      cases.push([suite, source, v, options])
      count++
      if (shared)
        cases.push([suite, source, v, { ...options, decodeEntities: false }])
    })
    if (!count)
      console.error(
        file,
        n.loc.start.line,
        literal(n.arguments[0]),
        '— JS API, events or stream state only',
      )
    return false
  })
}
const cases = []
function json(dir, fn) {
  for (const f of fs
    .readdirSync(base + '/' + dir)
    .filter((f) => f.endsWith('.json')))
    fn(JSON.parse(read(dir + '/' + f)))
}
for (const [v, ver] of [
  [7, '7.2.0'],
  [9, '9.1.0'],
  [10, '10.1.0'],
]) {
  const suite = 'htmlparser2-' + ver
  const src = suite + '/src/'
  if (v === 7)
    json(src + '__fixtures__/Events', (x) =>
      cases.push([suite, x.input, v, x.options?.parser]),
    )
  else
    fromSpec(
      src + (v === 9 ? '__tests__/events.ts' : 'Parser.events.spec.ts'),
      v,
    )
  for (const name of ['Tokenizer', 'Parser', 'index'])
    fromSpec(src + name + '.spec.ts', v)
  const dir = src + '__fixtures__/Documents/'
  for (const file of fs.readdirSync(base + '/' + dir))
    cases.push([suite, read(dir + file), v, { xmlMode: file.endsWith('.xml') }])
}
json('domhandler-5.0.3/src/__fixtures__', (x) =>
  cases.push(['domhandler', x.html, 10, x.options]),
)
fromSpec('domhandler-5.0.3/src/node.spec.ts', 10)
fromSpec('dom-serializer-2.0.0/src/index.spec.ts', 10)
async function run() {
  for (const args of cases) await record(...args)
}
for (const [v, ver] of [
  [7, '3.0.1'],
  [9, '4.5.0'],
  [10, '7.0.1'],
]) {
  const suite = 'entities-' + ver
  const maps = suite + (v === 7 ? '/src' : '') + '/maps/'
  const inputs = new Set()
  for (const name of ['entities', 'legacy', 'xml']) {
    const table = JSON.parse(read(maps + name + '.json'))
    for (const key of Object.keys(table))
      inputs.add('&' + key + (name === 'legacy' ? '' : ';'))
  }
  for (const spec of ['decode', 'encode', 'escape', 'index']) {
    const file = suite + '/src/' + spec + '.spec.ts'
    if (!fs.existsSync(base + '/' + file)) continue
    const tree = parse(read(file), {
      sourceType: 'module',
      plugins: ['typescript', 'importAttributes'],
    })
    walk(tree, (x) => {
      if (
        x.type === 'ObjectProperty' &&
        x.key.name === 'input' &&
        typeof literal(x.value) === 'string'
      )
        inputs.add(literal(x.value))
      if (
        x.type === 'CallExpression' &&
        /^(decode|escape|encode)/.test(x.callee.property?.name) &&
        typeof literal(x.arguments[0]) === 'string'
      )
        inputs.add(literal(x.arguments[0]))
    })
  }
  for (const value of inputs) {
    if (!value.isWellFormed()) {
      console.error(
        suite,
        'encodeHTML lone surrogate — invalid Unicode scalar, cannot occur in UTF-8',
      )
      continue
    }
    const source =
      '<a t="' + value.replaceAll('"', '&quot;') + '">' + value + '</a>'
    cases.push([suite, source, v], [suite, source, v, { xmlMode: true }])
  }
}
run()
