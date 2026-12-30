const postcss = require('postcss')
const nano = require('cssnano')
const lite = require('cssnano-preset-lite')
const { parse } = require('@babel/parser')
const fs = require('node:fs')
const { once } = require('node:events')
const root = process.argv[2]
const read = (f) => fs.readFileSync(root + '/' + f, 'utf8')
const inputs = []
require(root + '/postcss-parser-tests-8.10.0/each-test.js')((file, css) =>
  inputs.push({ file, css }),
)
function walk(x, f) {
  if (!x || typeof x !== 'object') return
  f(x)
  for (const y of Object.values(x)) walk(y, f)
}
function lit(x, v) {
  if (x?.type === 'StringLiteral') return x.value
  if (x?.type === 'Identifier') return v[x.name]
  if (x?.type === 'TemplateLiteral' && !x.expressions.length)
    return x.quasis[0].value.cooked
  if (x?.type === 'BinaryExpression' && x.operator === '+') {
    const a = lit(x.left, v),
      b = lit(x.right, v)
    if (a !== undefined && b !== undefined) return a + b
  }
}
function extract(file) {
  const vars = {}
  walk(
    parse(read(file), { sourceType: 'unambiguous', plugins: ['typescript'] }),
    (x) => {
      if (x.type === 'VariableDeclarator') vars[x.id.name] = lit(x.init, vars)
      if (x.type !== 'CallExpression') return
      if (
        !['parse', 'run', 'tokenize', 'processCSS', 'passthroughCSS'].includes(
          x.callee.name,
        )
      )
        return
      const css = lit(x.arguments[0], vars)
      if (typeof css === 'string') inputs.push({ file, css })
    },
  )
}
for (const file of [
  'parse.test.ts',
  'tokenize.test.js',
  'stringify.test.ts',
  'stringifier.test.js',
  'at-rule.test.ts',
  'declaration.test.ts',
  'comment.test.ts',
  'rule.test.ts',
])
  extract('postcss-8.5.35/test/' + file)
const dir = 'cssnano-cssnano-preset-lite@4.0.6/packages/'
for (const pkg of [
  'cssnano-preset-lite',
  'postcss-discard-comments',
  'postcss-discard-empty',
  'postcss-normalize-whitespace',
])
  extract(dir + pkg + '/test/index.js')
const real = dir + 'cssnano-preset-lite/test/integrations/'
for (const file of fs.readdirSync(root + '/' + real))
  if (file.endsWith('.css') && !file.endsWith('.min.css'))
    inputs.push({ file, css: read(real + file) })
let state = 3847291
function n(m) {
  state = (Math.imul(state, 1664525) + 1013904223) >>> 0
  return Math.floor((state * m) / 4294967296)
}
function pick(a) {
  return a[n(a.length)]
}
const repeat = (max, fn) => Array.from({ length: 1 + n(max) }, fn).join('')
const space = () =>
  pick(['', ' ', ' ', '  ', '\t', '\n', '\r\n', '/*a*/', '/*!b*/'])
const noise = () =>
  repeat(11, () => pick(Array.from('abc🙃京*\\/{}\t\n\r\f :0=\';@!.,[]()"')))
const value = () =>
  pick([
    noise(),
    'url("data:x;a=b")',
    'red !important',
    'var( --a , rgb(1,2,3) )',
    '12.5px',
    '  ',
    '/*note*/',
    '"a;b"',
    '1px  2px / 3px',
    'calc( 2 * var(--x, 1px) )',
    'url( img.jpg )',
    '! IMPORTANT',
    '',
  ])
const decl = () =>
  pick(['color', '--x', 'x', 'margin', noise(), 'width']) +
  space() +
  pick([':', ': ', ':', ' ']) +
  space() +
  value() +
  space() +
  pick([';', ';', ';\n', ''])
const rule = () =>
  pick([
    'div a',
    '.x, #y:hover',
    'a:nth-child(2n + 1)',
    '*',
    noise(),
    '[foo="a,b"]',
  ]) +
  space() +
  '{' +
  repeat(3, decl) +
  '}'
function sample() {
  return repeat(3, () =>
    pick([
      rule(),
      rule(),
      noise(),
      pick([
        '@media screen',
        '@supports (a:b)',
        '@-webkit-keyframes ex',
        '@page',
        '@font-face',
      ]) +
        '{' +
        rule() +
        '}',
      "@import 'x';",
      '/*a*/',
    ]),
  )
}
async function run() {
  const processor = postcss([nano({ preset: lite })])
  const count = Number(process.argv[3] || 100000)
  for (let i = 0; i < inputs.length + count; i++) {
    const c = i < inputs.length ? inputs[i] : { css: sample() }
    try {
      c.raw = postcss.parse(c.css).toString()
      c.want = (
        await processor.process(c.css, { from: undefined, map: false })
      ).css
    } catch (e) {
      c.error = e.message
    }
    if (!process.stdout.write(JSON.stringify(c) + '\n'))
      await once(process.stdout, 'drain')
  }
}
run()
