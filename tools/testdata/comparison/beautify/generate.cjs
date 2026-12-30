const path = require('node:path')
const beautify = require('js-beautify')
const { once } = require('node:events')
const root = path.resolve(process.argv[2])
const kind = process.argv[3]
const count = Number(process.argv[4] || 100000)
const opt = {
  indent_size: 2,
  indent_char: ' ',
  max_preserve_newlines: 0,
  preserve_newlines: false,
  unformatted: [],
  wrap_line_length: 0,
  wrap_attributes: 'auto',
}
const cases = new Set()
const collect = {
  test_function() {},
  expect(s) {
    if (typeof s === 'string') cases.add(s)
    return true
  },
}
require(root + '/js/test/generated/beautify-' + kind + '-tests.js')[
  'run_' + kind + '_tests'
](collect, { run_tests() {} }, beautify.js, beautify.html, beautify.css)
let state = 812045
function n(m) {
  state = (Math.imul(state, 1664525) + 1013904223) >>> 0
  return Math.floor((state * m) / 4294967296)
}
function pick(a) {
  return a[n(a.length)]
}
const repeat = (max, fn) => Array.from({ length: 1 + n(max) }, fn).join('')
const space = () => pick(['', ' ', ' ', '\t', '\r\n', '\n \n ', '  '])
const noise = () =>
  repeat(17, () =>
    pick(Array.from('abc🙃京*\\/{}<>\t\n\r\f :0=\';@!.,[]()"+$#')),
  )
function css() {
  const selector = () =>
    pick([
      'a',
      'div h1',
      '#x > .a:hover',
      '@font-face',
      '@media screen and (min-width: 20px)',
      '@page :first',
      'a::before, b',
      noise(),
    ])
  const v = () =>
    pick([
      'red',
      '12px',
      noise(),
      'url("data:x;a=b")',
      'calc(1px + 20%)',
      'var(--x, rgb(1,2,3))',
      'url( x.png )',
      '1px 2px !important',
      '"content"',
      '{{x}}',
    ])
  const decl = () =>
    pick([
      'a',
      'color',
      '--x',
      'font-family',
      'grid-template',
      'width',
      noise(),
    ]) +
    space() +
    ':' +
    space() +
    v() +
    pick([';', '', ';\n', '; '])
  const rule = () =>
    selector() + space() + '{' + space() + repeat(3, decl) + space() + '}'
  return (
    space() +
    repeat(
      3,
      () =>
        pick([
          noise(),
          rule(),
          rule(),
          '/* hello */',
          '// test\n',
          '@supports (a:b) {' + rule() + '}',
        ]) + space(),
    )
  )
}
const tags =
  'html head body style section h1 form dl dt dd div b a span button img input iframe link meta BR br pre script textarea code svg title label table tr th td select option ul li p em main footer custom-name'.split(
    ' ',
  )
const text = () =>
  space() +
  pick([
    '',
    'Text',
    'a\nb  c',
    '<!-- x -->',
    '<!--[if mso]> x <![endif]-->',
    '&nbsp;',
    '&quot;',
    '<![CDATA[x]]>',
    '<%= name %>',
    '{{ x }}',
    '京',
    '1 < 3',
    noise(),
  ]) +
  space()
function tag(depth) {
  const t = pick(tags)
  const inside =
    t === 'style'
      ? css()
      : t === 'script'
        ? 'const x = 1;'
        : depth && n(3)
          ? tag(depth - 1)
          : text()
  const a = () =>
    space() +
    pick([
      ' class="a b"',
      ' id = x',
      ' checked',
      ' href="a\nb"',
      ' title=""q""',
      ' style="a: b"',
      '',
      noise(),
    ])
  return (
    '<' +
    t +
    repeat(3, a) +
    pick(['>', '>', ' />']) +
    inside +
    (n(5) ? '</' + t + '>' : '')
  )
}
function html() {
  return text() + repeat(3, () => tag(2) + text())
}
function javascript() {
  const name = () =>
    pick(['panel', 'row', '_v', '$item', '値', 'count', 'ready', 'root', 'obj'])
  const atom = () =>
    pick([
      name(),
      '21',
      '.14',
      'true',
      'null',
      '"open"',
      "'flag'",
      '/x[ab]+/gi',
      '`user ${row.id}`',
      '1.2e-6',
      '0xAA',
      '3n',
    ])
  const expr = () =>
    atom() +
    space() +
    pick(['+', '===', '??', '&&', '**', '<', '=>', '|', '!=', '/']) +
    space() +
    atom()
  const statement = () =>
    pick([
      'const ' + name() + '=' + expr() + ';',
      'if(' + expr() + '){' + name() + '()}else{throw ' + atom() + '}',
      'for(let i=0;i<4;i++){' + name() + '[i]++;}',
      'function ' + name() + '(a,b){return ' + expr() + ';}',
      name() + '={a:' + atom() + ',b:[' + atom() + ',' + expr() + ']};',
      '// key\n' + name() + '?.' + name() + '(' + expr() + ');',
      'try{' + name() + '()}catch(err){log(err)}',
      '/* offset */' +
        name() +
        '=' +
        atom() +
        '?' +
        expr() +
        ':' +
        atom() +
        ';',
    ])
  return repeat(4, () => statement() + space())
}
async function run() {
  const inputs = Array.from(cases)
  console.error(kind, inputs.length, 'fixtures')
  for (let i = 0; i < inputs.length + count; i++) {
    const src =
      i < inputs.length
        ? inputs[i]
        : kind === 'css'
          ? css()
          : kind === 'javascript'
            ? javascript()
            : html()
    const want = beautify[kind === 'javascript' ? 'js' : kind](src, opt)
    const c = { src, want, fixture: i < inputs.length }
    if (!process.stdout.write(JSON.stringify(c) + '\n'))
      await once(process.stdout, 'drain')
  }
}
run()
