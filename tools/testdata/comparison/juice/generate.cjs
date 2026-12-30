// Use Juice's in-memory APIs. No resource loader is invoked.
const fs = require('node:fs')
const path = require('node:path')
const { once } = require('node:events')
const juice = require('juice')
const root = path.resolve(process.argv[2])
const inputs = []
const dir = path.join(root, 'test/cases')
function read(name) {
  return fs.existsSync(name) ? fs.readFileSync(name, 'utf8') : ''
}
for (const sub of ['', 'juice-content']) {
  for (const file of fs.readdirSync(path.join(dir, sub)).sort()) {
    if (!file.endsWith('.html')) continue
    const base = path.join(dir, sub, file.slice(0, -5))
    const html = read(base + '.html')
    const opt = JSON.parse(read(base + '.json') || '{}')
    const css = read(base + '.css')
    if (!sub) inputs.push({ html, css, opt, inline: true, file })
    else inputs.push({ html, opt, file: sub + '/' + file })
  }
}
// Capture calls while the pinned unit tests run against the installed package.
const orig = juice.inlineContent
function capture(html, opt = {}) {
  inputs.push({
    html,
    opt: { ...opt, excludedProperties: [...juice.excludedProperties] },
    file: 'juice.test.js',
  })
  return juice(html, opt)
}
Object.assign(capture, juice)
Object.defineProperty(capture, 'excludedProperties', {
  get: () => juice.excludedProperties,
  set: (x) => (juice.excludedProperties = x),
})
capture.inlineContent = (html, css, opt = {}) => {
  inputs.push({ html, css, opt, inline: true, file: 'juice.test.js' })
  return orig(html, css, opt)
}
const specs = []
capture.Selector = function (raw, attr) {
  const sel = new juice.Selector(raw, attr)
  specs.push({
    selector: raw,
    spec: sel.specificity().slice(1),
    file: 'selector',
  })
  return sel
}
require.cache[require.resolve(root)] = { exports: capture, loaded: true }
require.cache[require.resolve(root + '/lib/utils')] = {
  exports: juice.utils,
  loaded: true,
}
global.it = (name, fn) => fn()
require(root + '/test/juice.test.js')
inputs.push(...specs)
inputs.push({
  html: '<p>Hello</p>',
  css: 'p{font-weight:bold;}',
  inline: true,
  opt: {},
  file: 'test.js',
})
inputs.push({
  html: '<style>div{color:red;}</style><div/>',
  opt: {},
  file: 'run.js',
})
let state = 739174
function n(m) {
  state = (Math.imul(state, 1664525) + 1013904223) >>> 0
  return Math.floor((state * m) / 4294967296)
}
function pick(a) {
  return a[n(a.length)]
}
const repeat = (max, fn) => Array.from({ length: 1 + n(max) }, fn).join('')
const selectors = [
  '*',
  'div',
  'a',
  'td',
  'img',
  'div > a',
  'div a',
  '.a',
  '.b',
  '#x',
  '[data-n]',
  '[class~=a]',
  'div,td',
  'div:hover',
  'a:first-child',
  'td:not(.b)',
  'a:after',
  'a::before',
  'p + a',
  'p ~ a',
  'p:nth-child(2)',
  'table td',
  'span:not(#x)',
  'a.b',
  'div#x',
  '.a.a',
]
const values = [
  'red',
  '10px',
  'auto',
  '0',
  '12.5%',
  '1px 2px',
  'rgba(0,0,0,.4)',
  'url("x.jpg")',
  'url(t.png)',
  'linear-gradient(red,blue)',
  '"abc"',
  'var(--main)',
  'var(--missing, blue)',
  'calc(2px + 3px)',
  'left',
  'RED',
  '1.5em',
  'blue!important',
  'red !important',
  'red !important ',
  '',
  '/* note */ blue',
]
const names = [
  'color',
  'color',
  'display',
  'background-color',
  'background-image',
  'text-align',
  'vertical-align',
  'height',
  'width',
  'margin',
  'border',
  '--main',
  'padding',
  'content',
  'font-family',
  'COLOR',
]
function decl() {
  const key = pick(names)
  return (
    pick(['', '', '', '/* juice ignore next */', '\n']) +
    key +
    ': ' +
    (key === '--main' ? pick(['blue', '15px', 'auto']) : pick(values)) +
    ';'
  )
}
function rule() {
  return (
    pick(['', '', '', '/* juice ignore next */', '/* explanation */']) +
    pick(selectors) +
    '{' +
    repeat(4, decl) +
    '}'
  )
}
function sample() {
  const text = pick([
    'text',
    '<%= name %>',
    '{{title}}',
    '&quot;',
    '©',
    '<br>',
    '',
  ])
  const attrs = () =>
    pick([
      '',
      ' class="a b"',
      ' class=a data-n=x',
      ' id=x',
      " STYLE='color: green'",
      " style='" + repeat(2, decl) + "'",
    ])
  const html =
    '<div' +
    attrs() +
    '><p' +
    attrs() +
    '>' +
    text +
    '</p><a' +
    attrs() +
    '>' +
    text +
    '</a><table><tr><td' +
    attrs() +
    '><img' +
    attrs() +
    '></td></tr></table></div>'
  const css = repeat(5, rule)
  const opt = {
    extraCss: css,
    applyStyleTags: false,
    removeStyleTags: false,
    insertPreservedExtraCss: false,
    preserveImportant: n(3) === 0,
    inlineDuplicateProperties: n(4) === 0,
    resolveCSSVariables: n(5) !== 0,
    applyHeightAttributes: n(3) !== 0,
    applyWidthAttributes: n(3) !== 0,
    applyAttributesTableElements: n(3) !== 0,
  }
  return { html, opt }
}
function record(c) {
  if (c.selector !== undefined) return c
  const { html, css, opt, inline } = c
  const old = juice.excludedProperties
  juice.excludedProperties = opt.excludedProperties || []
  try {
    c.want = inline ? orig(html, css, opt) : juice(html, opt)
  } catch (e) {
    c.error = e.message
  } finally {
    juice.excludedProperties = old
  }
  const o = inline ? opt : juice.utils.getDefaultOptions(opt)
  c.opt = {
    ...o,
    extraCss: inline ? css : o.extraCss,
    applyStyleTags: !inline && !!o.applyStyleTags,
    removeStyleTags: !inline && !!o.removeStyleTags,
    insertPreservedExtraCss: !inline && o.insertPreservedExtraCss === true,
    insertPreservedExtraCssInto:
      typeof o.insertPreservedExtraCss === 'string'
        ? o.insertPreservedExtraCss
        : '',
    disableWidthAttributes: !o.applyWidthAttributes,
    disableHeightAttributes: !o.applyHeightAttributes,
    disableTableAttributes: !o.applyAttributesTableElements,
    disableCSSVariables: !o.resolveCSSVariables,
    disablePreserveMediaQueries: !o.preserveMediaQueries,
    disablePreserveFontFaces: !o.preserveFontFaces,
    disablePreserveKeyFrames: !o.preserveKeyFrames,
    disablePreservePseudos: !o.preservePseudos,
  }
  return c
}
async function run() {
  const count = Number(process.argv[3] || 100000)
  for (let i = 0; i < inputs.length + count; i++) {
    const c = record(i < inputs.length ? inputs[i] : sample())
    if (!process.stdout.write(JSON.stringify(c) + '\n'))
      await once(process.stdout, 'drain')
  }
}
run()
