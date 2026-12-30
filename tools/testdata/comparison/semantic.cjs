// A separate vocabulary drawn from HTML's text-level semantics and grouping
// content, CSS Text, Fonts, Writing Modes and Selectors. No fixture inputs.
const compile = require('mjml')
const { once } = require('node:events')
const base = Number(process.argv[2])
const count = Number(process.argv[3])
let state
function pick(values) {
  state = (Math.imul(state, 1103515245) + 12345) >>> 0
  return values[Math.floor((state * values.length) / 4294967296)]
}
function sample() {
  const noun = pick(['Solstice', 'Aurora', 'Crescent', 'Equinox', 'Perihelion'])
  const date = pick(['2030-04-15', '2031-07-26', '2029-11-23'])
  const lang = pick(['fr-CA', 'pt-BR', 'es-MX'])
  const term = pick(['samp', 'dfn', 'kbd', 'cite', 'abbr', 'bdi', 'mark'])
  const element = pick(['article', 'aside', 'figure', 'address'])
  const sep = pick([' ', '\n    ', '\r\n', '  '])
  const content = [
    '<time datetime="' + date + '">' + date + '</time>',
    '<' + term + ' translate="no">' + noun + '</' + term + '>',
    '<data value="' + state + '">Transit</data>',
    '<ruby>月<rt>lune</rt></ruby>',
  ]
  const caption =
    element === 'figure' ? '<figcaption>Observations</figcaption>' : ''
  const body =
    '<' +
    element +
    ' lang="' +
    lang +
    '" class="ephemeris">' +
    caption +
    content.join(sep) +
    '</' +
    element +
    '>'
  const selector = () =>
    pick([
      element + ' > ' + term,
      '.ephemeris [datetime]',
      element + '[lang|="' + lang.slice(0, 2) + '"]',
      term + ' + data',
      'data[value] ~ ruby',
      'time:first-of-type',
      term + '[translate="no"]',
      'ruby > rt',
      '.ephemeris :not(ruby)',
      element + ' time, ' + term,
    ])
  const declaration = () =>
    pick([
      'font-variant-numeric: tabular-nums',
      'writing-mode: vertical-rl',
      'text-indent: 1.75em',
      'word-spacing: .35em',
      'text-transform: full-width',
      'line-break: anywhere',
      'hyphens: manual',
      'font-kerning: normal',
      'text-underline-offset: 0.18em',
    ])
  const rule = () =>
    selector() +
    ' {' +
    sep +
    declaration() +
    '; ' +
    declaration() +
    pick([';', ' !important;', '']) +
    ' }'
  const styles = Array.from({ length: pick([1, 2, 3, 4]) }, rule).join(sep)
  const head =
    '<mj-style>' +
    rule() +
    '</mj-style>' +
    pick(['', '<mj-style inline="inline">' + styles + '</mj-style>'])
  const col = '<mj-column><mj-text>' + body + '</mj-text></mj-column>'
  const section = '<mj-section>' + col + pick(['', col]) + '</mj-section>'
  return (
    '<mjml><mj-head>' +
    head +
    '</mj-head><mj-body>' +
    pick([section, '<mj-wrapper>' + section + '</mj-wrapper>']) +
    '</mj-body></mjml>'
  )
}
async function run() {
  for (let i = 0; i < count; i++) {
    state = Math.imul(base + i, 2246822507) >>> 0
    const source = sample()
    const mode = ['default', 'beautify', 'minify'][i % 3]
    const options = { validationLevel: 'strict', [mode]: true }
    const { html, errors } = await compile(source, options)
    if (errors.length)
      throw Error('Unexpected diagnostic in semantic generator')
    if (
      !process.stdout.write(
        JSON.stringify({
          source,
          mode,
          options,
          html,
          errors,
          valid: true,
          i: base + i,
        }) + '\n',
      )
    )
      await once(process.stdout, 'drain')
  }
}
run()
