const mensch = require('mensch')
const { once } = require('node:events')
const path = require('node:path')
const inputs = []
if (process.argv[2]) {
  const dir = path.resolve(process.argv[2])
  const upstream = require(dir)
  for (const op of ['lex', 'parse']) {
    const orig = upstream[op]
    upstream[op] = function (css, ...args) {
      if (typeof css === 'string') inputs.push(css)
      return orig(css, ...args)
    }
  }
  // The pinned suite consists entirely of synchronous tests.
  global.describe = global.it = (_, test) => test()
  for (const file of [
    'api',
    'comments',
    'escapes',
    'position',
    'real-world',
    'syntax',
  ])
    require(path.join(dir, 'test', file + '.js'))
}
let state = 3301907
function n(m) {
  state = (Math.imul(state, 1664525) + 1013904223) >>> 0
  return Math.floor((state * m) / 4294967296)
}
function pick(a) {
  return a[n(a.length)]
}
const repeat = (max, fn) => Array.from({ length: 1 + n(max) }, fn).join('')
const noise = () =>
  repeat(13, () => pick(Array.from('a-🙂京*/{}\t\n\r\f :0=\';@!.,[]()\\"')))
const value = () =>
  pick([
    noise(),
    'url("data:x;a=b")',
    'red !important',
    'var(--a, rgb(1,2,3))',
    '12.5px',
    '  ',
    '/*note*/',
    '"a;b"',
    '',
  ])
const decl = () =>
  pick([
    'color',
    '--x',
    'x',
    'margin',
    noise(),
    '/* juice ignore next */width',
  ]) +
  pick([':', ': ', ':', ' ']) +
  value() +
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
  '{' +
  repeat(4, decl) +
  '}'
function css() {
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
  const count = Number(process.argv[3] || 100000)
  for (let i = 0; i < inputs.length + count; i++) {
    const source = i < inputs.length ? inputs[i] : css()
    const want = mensch.parse(source, { position: true, comments: true })
      .stylesheet.rules
    const printed = mensch.stringify(
      { stylesheet: { rules: want } },
      { indentation: '  ', comments: true },
    )
    if (
      !process.stdout.write(
        JSON.stringify({ source, want, printed, fixture: i < inputs.length }) +
          '\n',
      )
    )
      await once(process.stdout, 'drain')
  }
}
run()
