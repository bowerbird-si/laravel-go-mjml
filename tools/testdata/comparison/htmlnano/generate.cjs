const fs = require('node:fs')
const { parse } = require('@babel/parser')
const { once } = require('node:events')
const nano = require('htmlnano')
const lite = require('cssnano-preset-lite')
const root = process.argv[2]
const count = Number(process.argv[3] || 100000)
const fixtures = []
const modules = [
  'collapseAttributeWhitespace',
  'collapseBooleanAttributes',
  'collapseWhitespace',
  'deduplicateAttributeValues',
  'minifyAttributes',
  'minifyCss',
  'minifyHtmlTemplate',
  'minifyJson',
  'minifySvg',
  'normalizeAttributeValues',
  'removeComments',
  'removeEmptyAttributes',
  'sortAttributesWithLists',
]
for (const file of modules) {
  const tree = parse(
    fs.readFileSync(root + '/test/modules/' + file + '.ts', 'utf8'),
    { sourceType: 'module', plugins: ['typescript'] },
  )
  const vars = {}
  function value(x) {
    if (x?.type === 'StringLiteral' || x?.type === 'NumericLiteral')
      return x.value
    if (x?.type === 'Identifier') return vars[x.name]
    if (x?.type === 'TemplateLiteral') {
      let s = x.quasis[0].value.cooked
      for (let i = 0; i < x.expressions.length; i++) {
        const v = value(x.expressions[i])
        if (v === undefined) return
        s += v + x.quasis[i + 1].value.cooked
      }
      return s
    }
    if (x?.type === 'BinaryExpression' && x.operator === '+') {
      const a = value(x.left),
        b = value(x.right)
      if (a !== undefined && b !== undefined) return a + b
    }
  }
  function walk(x) {
    if (!x || typeof x !== 'object') return
    if (x.type === 'VariableDeclarator' && x.id.name)
      vars[x.id.name] = value(x.init)
    if (x.type === 'CallExpression' && x.callee.name === 'init') {
      const html = value(x.arguments[0])
      if (typeof html === 'string') fixtures.push({ file, html })
      else console.error('dynamic', file, x.loc.start.line)
    }
    for (const child of Object.values(x)) walk(child)
  }
  walk(tree)
}
let state = 910213
function n(m) {
  state = (Math.imul(state, 1664525) + 1013904223) >>> 0
  return Math.floor((state * m) / 4294967296)
}
function pick(a) {
  return a[n(a.length)]
}
const repeat = (max, fn) => Array.from({ length: 1 + n(max) }, fn).join('')
const attrs =
  'class CLASS id style href href http-equiv charset content type target src alt title disabled checked allow download rel role for accept method crossorigin autoplay media lang dir clear itemscope sizes draggable loading value name autocomplete data-a DATA-Z hidden translate width border referrerpolicy sandbox srcset'.split(
    ' ',
  )
const tags =
  'div html head body main input a textarea script style area col b IMG link form td ul p span option button video select BR meta table iframe audio object label template h3 pre code hr track section SOURCE'.split(
    ' ',
  )
const space = () => pick(['', ' ', '  ', '\r\n', '\n \t', '\t'])
const val = () =>
  pick([
    '',
    'A',
    'a  a  b',
    'x',
    'A B A',
    'DISABLED',
    'hidden',
    'false',
    'true',
    '  GET ',
    '0',
    'text/css',
    'TEXT/HTML',
    'Hello &quot;',
    '&amp;',
    '{{x}}',
    '&nbsp;',
    space(),
    'a\rb',
    ' no-referrer ',
    'UTF-8',
    'YES',
    'rtl',
    'GET',
    '"wait"',
  ])
function attr() {
  const name = pick(attrs)
  const v =
    name === 'style'
      ? pick([
          'color:  red;',
          'a: b; c: d !important',
          'x : ;',
          ' /* xyz */ ',
          '',
        ])
      : space() + val() + space()
  return ' ' + name + pick(['="' + v + '"', "='" + v + "'", '', '="' + v + '"'])
}
const text = () =>
  space() +
  pick([
    '',
    'foo',
    'a\nb  c',
    '<!-- x -->',
    '<!--[if mso]> x <![endif]-->',
    '&nbsp;',
    '&quot;',
    '<![CDATA[x]]>',
    '<%= name %>',
    '{{ x }}',
    '京',
    '<!--!keep-->',
    '1 < 3',
  ]) +
  space()
function tag(depth) {
  const t = pick(tags)
  const inside =
    t === 'style'
      ? 'a { color: red; }'
      : depth && n(3)
        ? tag(depth - 1)
        : text()
  return (
    '<' +
    t +
    repeat(4, attr) +
    pick(['>', '>', ' />']) +
    inside +
    (n(6) ? '</' + t + '>' : '')
  )
}
function sample() {
  return {
    html: text() + repeat(3, () => tag(2) + text()),
    drop: n(2) === 0,
    whitespace: n(5) !== 0,
    empty: n(4) !== 0,
    css: n(6) !== 0,
  }
}
async function run() {
  console.error(fixtures.length, 'upstream')
  for (let i = 0; i < fixtures.length + count; i++) {
    const c =
      i < fixtures.length
        ? {
            ...fixtures[i],
            whitespace: true,
            empty: true,
            css: true,
            drop: true,
          }
        : sample()
    try {
      c.want = (
        await nano.process(c.html, {
          collapseWhitespace: c.whitespace,
          minifyCss: c.css ? { preset: lite } : false,
          removeEmptyAttributes: c.empty,
          minifyJs: false,
          removeComments: c.drop ? 'safe' : false,
        })
      ).html
    } catch (e) {
      c.error = e.message
    }
    if (!process.stdout.write(JSON.stringify(c) + '\n'))
      await once(process.stdout, 'drain')
  }
}
run()
