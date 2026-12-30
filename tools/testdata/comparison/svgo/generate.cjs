// Feed every default-preset plugin fixture through htmlnano with MJML settings.
const fs = require('node:fs')
const nano = require('htmlnano')
const lite = require('cssnano-preset-lite')
const { once } = require('node:events')
const root = process.argv[2]
const plugins = fs
  .readFileSync(root + '/plugins/preset-default.js', 'utf8')
  .split('plugins: [')[1]
  .split(']')[0]
  .split(',')
  .map((x) => x.trim())
const fixtures = []
for (const file of fs.readdirSync(root + '/test/plugins')) {
  if (!file.endsWith('.svg.txt') || !plugins.includes(file.split('.')[0]))
    continue
  const html = fs
    .readFileSync(root + '/test/plugins/' + file, 'utf8')
    .split(/\s*===\s*/)
    .pop()
    .split(/\s*@@@\s*/)[0]
    .trim()
  fixtures.push({ file, html })
}
const count = Number(process.argv[3] || 100000)
let state = 0xc5431321
function draw(n) {
  state = (Math.imul(state, 1664525) + 1013904223) >>> 0
  return Math.floor((state / 4294967296) * n)
}
const choose = (a) => a[draw(a.length)]
function shape() {
  const x = draw(60),
    y = draw(60),
    r = 1 + draw(12)
  const paint = choose([
    'fill="none"',
    'fill="rgb(255,0,0)"',
    'stroke="#000000" stroke-width="0"',
    'fill-rule="nonzero"',
    'transform="translate(' + x + ' ' + y + ')"',
    'transform="scale(2)"',
    'opacity="1"',
    'style="fill: blue"',
    'id="symbol"',
    'fill="url(#ink)"',
    'class="c"',
    'stroke="black"',
    'clip-path="url(#cut)"',
    'fill="#abcdef"',
    'fill="black"',
    'stroke="navy" stroke-linecap="round"',
    'fill-opacity="0"',
  ])
  const path =
    'M' +
    x +
    ',' +
    y +
    choose([
      ' l0,0 l5,5',
      'L2 2M3 3',
      'h10v20H0Z',
      'L3.23 6.218',
      'Q1 2 3 4',
      ' c5 5 10 10 15 15',
      'L2 2L3 3',
      'L10 0L10 10L0 0',
      '',
      'a3 3 0 0 0 6 0',
      ' L0 0',
      'z',
      'L.5 .5Z',
    ])
  const tag = choose([
    'path d="' + path + '"',
    'rect width="' + r + '" x="0" height="9"',
    'circle r="' + r + '"',
    'use href="#symbol"',
    'path d="' + path + '"',
    'ellipse rx="2" ry="2"',
    'path d="' + path + '"',
    'polygon points="0,0 2,2 0,3"',
  ])
  return choose([
    '<' + tag + ' ' + paint + '/>',
    '<g ' + paint + '><' + tag + '/></g>',
    '<' + tag + ' ' + paint + '/>',
    '<text ' + paint + '>point ' + r + '</text>',
    '<use xlink:href="#outside"/>',
  ])
}
function sample() {
  const attrs = choose([
    'viewBox="0,0,10.0,10"',
    'role="img" aria-hidden="true"',
    'xmlns:xlink="http://www.w3.org/1999/xlink"',
    'width="10px" height="10px"',
    'xmlns="http://www.w3.org/2000/svg"',
  ])
  const def = choose([
    '',
    '<desc>Description</desc>',
    '<defs><clipPath id="cut"><rect width="3" height="4"/></clipPath></defs>',
    '<metadata>draft</metadata>',
    '<style>.c{fill:red}</style>',
    '<linearGradient id="ink"><stop stop-color="#fff"/></linearGradient>',
  ])
  const html = '<svg ' + attrs + '>' + def + shape() + shape() + '</svg>'
  return { html, whitespace: true, css: true, empty: true, drop: true }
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
