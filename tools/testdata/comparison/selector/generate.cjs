const parse = require('@babel/parser').parse
const fs = require('node:fs')
const { parseDocument } = require('htmlparser2')
const { select } = require('cheerio-select')
const { once } = require('node:events')
const root = process.argv[2]
const read = (f) => fs.readFileSync(root + '/' + f, 'utf8')
function walk(x, f) {
  if (!x || typeof x !== 'object') return
  f(x)
  for (const y of Object.values(x)) walk(y, f)
}
function literal(x) {
  if (x?.type === 'StringLiteral') return x.value
  if (x?.type === 'TemplateLiteral' && !x.expressions.length)
    return x.quasis[0].value.cooked
  if (x?.type === 'BinaryExpression' && x.operator === '+') {
    const left = literal(x.left),
      right = literal(x.right)
    if (left !== undefined && right !== undefined) return left + right
  }
}
const fixtures = []
const sample =
  '<html><body><form><input type="text" name="foo"><button disabled>Go</button></form><div id="a" class="x"><h1>Title</h1><p class="a b">one <span>two</span></p><p id="b">three</p><a href="/news">link</a></div><ul><li class="a">A</li><li>B</li></ul></body></html>'
function extract(file, defaultHTML = sample) {
  const tree = parse(read(file), {
    sourceType: 'module',
    plugins: ['typescript'],
  })
  let html = defaultHTML
  function add(s, h = html) {
    if (typeof s === 'string') fixtures.push({ file, source: h, selector: s })
  }
  walk(tree, (x) => {
    if (x.type === 'VariableDeclarator' && x.init?.type === 'ArrayExpression') {
      const list = x.init.elements
      switch (x.id.name) {
        case 'tests':
          for (const row of list) add(literal(row.elements?.[0]))
          break
        case 'testCases':
          for (const row of list)
            add(literal(row.elements?.[2]), literal(row.elements?.[1]))
          break
        case 'broken':
          for (const sel of list) add(literal(sel))
          break
        case 'valid':
        case 'invalid':
          for (const row of list) {
            const f = literal(row.elements?.[0] || row)
            if (f !== undefined) add('p:nth-child(' + f + ')')
          }
      }
    }
    if (x.type !== 'CallExpression') return
    const name = x.callee.name || x.callee.property?.name
    const first = literal(x.arguments[0])
    if (['parseDocument', 'parseDOM'].includes(name) && first !== undefined)
      html = first
    if (
      [
        'selectAll',
        'selectOne',
        'select',
        't',
        'filter',
        'compile',
        'test_valid_selector',
        'test_invalid_selector',
        'parse',
      ].includes(name)
    )
      add(first)
    if (name === 'is') add(literal(x.arguments[1]))
  })
}
const css = 'css-select-5.2.2/test/'
const cheerio = 'cheerio-select-2.1.0/'
for (const file of ['sizzle', 'nwmatcher', 'qwery'])
  extract(css + file + '.ts', read(css + 'fixtures/' + file + '.html'))
for (const file of ['api', 'attributes', 'pseudo-classes'])
  extract(css + file + '.ts')
extract(
  cheerio + 'test/sizzle.spec.ts',
  read(cheerio + 'test/fixtures/sizzle.html'),
)
extract(cheerio + 'test/advanced-selectors.spec.ts')
extract(cheerio + 'src/index.spec.ts')
extract('nth-check-2.1.1/src/__fixtures__/rules.ts')
for (const file of ['__fixtures__/tests', 'parse.spec', 'wpt.spec'])
  extract('css-what-6.2.2/src/' + file + '.ts')
for (const selector of Object.keys(
  JSON.parse(read('css-what-6.2.2/src/__fixtures__/out.json')),
))
  fixtures.push({ file: 'collected', source: sample, selector })
let state = 273194
function n(m) {
  state = (Math.imul(state, 1664525) + 1013904223) >>> 0
  return Math.floor((state * m) / 4294967296)
}
function pick(a) {
  return a[n(a.length)]
}
const tags =
  'div p input span article table a DIV h1 li select option td label em strong'.split(
    ' ',
  )
const cls = 'a b foo bar x y'.split(' ')
function node(depth) {
  const tag = pick(tags)
  const content =
    depth && n(3)
      ? node(depth - 1)
      : pick(['', 'hello', 'A B', '<!-- skip -->', ' '])
  return (
    '<' +
    tag +
    ' id="' +
    pick(cls) +
    '" class="' +
    pick(cls) +
    ' ' +
    pick(cls) +
    '" ' +
    pick([
      '',
      'checked',
      'name=x',
      'href="#"',
      'type=TEXT',
      'disabled',
      'data-x="a-b"',
      'title="a b"',
    ]) +
    '>' +
    content +
    '</' +
    tag +
    '>'
  )
}
const combinator = () => pick([' ', ' + ', ' ~ ', ' > ', ' < ', '>'])
const simple = () =>
  pick([
    pick(tags),
    '.' + pick(cls),
    '#' + pick(cls),
    '*',
    '[class~="foo"]',
    '[type=text]',
    '[id!=b]',
    '[title^="a" i]',
    '[name]',
    '[data-x|=a]',
    '[class$=x]',
    '[class*=b]',
    '[disabled]',
    '[href]',
    '[title="a b"]',
  ])
const pseudo = () =>
  pick([
    ':empty',
    ':root',
    ':first-child',
    ':last-child',
    ':only-child',
    ':nth-child(2n+1)',
    ':nth-of-type(-n+2)',
    ':nth-last-child(odd)',
    ':nth-last-of-type(3)',
    ':not(' + simple() + ')',
    ':is(' + simple() + ',' + simple() + ')',
    ':where(' + simple() + ')',
    ':has(' + pick(['', '> ', '+ ', '~ ']) + simple() + ')',
    ':contains(hello)',
    ':icontains("a")',
    ':header',
    ':input',
    ':checked',
    ':disabled',
    ':selected',
    ':enabled',
    ':link',
    ':eq(1)',
    ':first',
    ':odd',
    ':last',
    ':lt(2)',
    ':gt(0)',
    ':hover',
  ])
function expression() {
  return Array.from(
    { length: 1 + n(3) },
    (_, i) =>
      (i ? combinator() : '') +
      pick([simple(), simple(), simple() + pseudo(), pseudo()]),
  ).join('')
}
function random() {
  let selector = expression()
  if (!n(8)) selector += ', ' + expression()
  if (!n(9))
    selector += pick([
      ':bad',
      '[',
      ',',
      ':nth-child(foo)',
      '+',
      ')',
      '/*',
      '::after',
      '#',
      ' + > a',
    ])
  const source = Array.from({ length: 1 + n(6) }, () => node(3)).join('')
  return { selector, source, xml: !n(4) }
}
let last, doc, index
async function run() {
  const count = Number(process.argv[3] || 100000)
  for (let i = 0; i < fixtures.length + count; i++) {
    const c = i < fixtures.length ? fixtures[i] : random()
    const opts = { xmlMode: !!c.xml, decodeEntities: false }
    if (last !== c.source || c.xml) {
      doc = parseDocument(c.source, opts)
      last = c.xml ? null : c.source
      index = new Map()
      function walk(n) {
        if (n.attribs) index.set(n, index.size)
        for (const child of n.children || []) walk(child)
      }
      walk(doc)
    }
    try {
      c.want = select(c.selector, doc, opts).map((n) => index.get(n))
    } catch (e) {
      c.invalid = true
    }
    if (!process.stdout.write(JSON.stringify(c) + '\n'))
      await once(process.stdout, 'drain')
  }
}
run()
