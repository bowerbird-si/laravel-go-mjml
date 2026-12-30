// Fixture inputs come from the three MIT-licensed repositories pinned in run.sh.
// Recompile each document so the expectations use MJML's own formatter settings.
const fs = require('node:fs')
const path = require('node:path')
const { once } = require('node:events')
const shard = process.argv[4]
const compile =
  shard === undefined ? require('mjml') : require('../bounded.cjs')
const damage = require('./damage.cjs')
const beautify = require('js-beautify')
const tags = require('mjml-preset-core').components.map((c) => c.getTagName())
const root = path.resolve(process.argv[2])
const svg = path.resolve(process.argv[3])
let calls = 0
const random = Math.random
Math.random = () => (++calls > 500 ? random() : 0.25)
const fixtures = []
for (const kind of ['javascript', 'css', 'html']) {
  const inputs = new Set()
  const collect = {
    test_function() {},
    expect(value) {
      if (typeof value === 'string') inputs.add(value)
      return true
    },
  }
  require(
    root +
      '/js-beautify-2.0.3/js/test/generated/beautify-' +
      kind +
      '-tests.js',
  )['run_' + kind + '_tests'](
    collect,
    { run_tests() {} },
    beautify.js,
    beautify.html,
    beautify.css,
  )
  for (const value of inputs) fixtures.push([kind, value])
}
require(root + '/postcss-parser-tests-8.10.0/each-test.js')((file, css) =>
  fixtures.push(['postcss', css]),
)
const plugins = fs
  .readFileSync(svg + '/plugins/preset-default.js', 'utf8')
  .split('plugins: [')[1]
  .split(']')[0]
  .split(',')
  .map((s) => s.trim())
for (const file of fs.readdirSync(svg + '/test/plugins').sort()) {
  if (!file.endsWith('.svg.txt') || !plugins.includes(file.split('.')[0]))
    continue
  const value = fs
    .readFileSync(svg + '/test/plugins/' + file, 'utf8')
    .split(/\s*===\s*/)
    .pop()
    .split(/\s*@@@\s*/)[0]
    .trim()
  fixtures.push(['svg', value])
}
const parents = {
  'mj-column': 'mj-section',
  'mj-group': 'mj-section',
  'mj-carousel-image': 'mj-carousel',
  'mj-accordion-element': 'mj-accordion',
  'mj-accordion-title': 'mj-accordion-element',
  'mj-accordion-text': 'mj-accordion-element',
  'mj-social-element': 'mj-social',
  'mj-navbar-link': 'mj-navbar',
}
const head = tags.slice(tags.indexOf('mj-head'), tags.indexOf('mj-hero'))
function document(tag, attr, content) {
  let result = '<' + tag + attr + '>' + content + '</' + tag + '>'
  if (head.includes(tag))
    return (
      '<mjml>' +
      (tag === 'mj-head' ? result : '<mj-head>' + result + '</mj-head>') +
      '<mj-body/></mjml>'
    )
  if (tag === 'mj-body') return '<mjml>' + result + '</mjml>'
  while (parents[tag]) {
    tag = parents[tag]
    result = '<' + tag + '>' + result + '</' + tag + '>'
  }
  if (!['mj-section', 'mj-wrapper', 'mj-hero'].includes(tag))
    result = '<mj-section><mj-column>' + result + '</mj-column></mj-section>'
  return '<mjml><mj-body>' + result + '</mj-body></mjml>'
}
async function run() {
  let i = 0
  console.error(fixtures.length, 'inputs', tags.length, 'components')
  const damaged = shard !== undefined
  const start = damaged ? Number(shard) * 10000 : 0
  for (
    let index = start;
    index < (damaged ? start + 10000 : fixtures.length);
    index++
  ) {
    const [kind, value] = fixtures[index % fixtures.length]
    const tag = tags[index % tags.length]
    const body =
      kind === 'javascript'
        ? '<script>' + value + '</script>'
        : ['postcss', 'css'].includes(kind)
          ? '<style>' + value + '</style>'
          : value
    const attr = ' css-class="' + value.replaceAll('"', '&quot;') + '"'
    for (const [where, original] of [
      ['content', document(tag, '', body)],
      ['attribute', document(tag, attr, '')],
    ]) {
      if (damaged && where !== (index % 2 ? 'content' : 'attribute')) continue
      const source = damaged ? damage(original, index) : original
      const modes = ['default', 'beautify', 'minify']
      for (const mode of damaged ? [modes[index % 3]] : modes) {
        calls = 0
        const options = { actualPath: '/m.mjml', [mode]: true }
        if (damaged)
          options.validationLevel = ['soft', 'strict', 'skip'][
            Math.floor(index / 3) % 3
          ]
        let x
        try {
          const { html, errors } = await compile(source, { ...options })
          x = { html, errors }
        } catch (e) {
          x = { error: e.message, errors: e.errors }
        }
        x.errors = x.errors?.map(({ line, tagName, message }) => ({
          line,
          tagName,
          message,
        }))
        const out = {
          source,
          options,
          i: damaged ? index : i++,
          mode,
          focus: [kind, tag, where],
          valid: !x.error && !x.errors?.length,
          ...x,
        }
        if (!process.stdout.write(JSON.stringify(out) + '\n'))
          await once(process.stdout, 'drain')
      }
    }
  }
}
run()
