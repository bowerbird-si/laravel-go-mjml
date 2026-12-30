// Test every SVG attribute name alongside a separate vocabulary of HTML
// tokenizer edge cases and mail merge expressions. No reference fixtures.
const { once } = require('node:events')
const mjml = require('mjml')
const tables = require(process.argv[2])
const elements = Object.keys(tables.elems)
const names = [
  ...new Set([
    ...Object.values(tables.elems).flatMap((e) => e.attrs || []),
    ...Object.values(tables.attrsGroups).flat(),
    ...tables.inheritableAttrs,
    ...tables.presentationNonInheritableGroupAttrs,
    ...tables.referencesProps,
    ...tables.colorsProps,
  ]),
]
const snippets = [
  'Zenith <abbr',
  'Zenith </meter',
  'Zenith <rt size=72',
  'Zenith <ruby dir="auto',
  'Zenith <!',
  'Zenith <!----',
  'Zenith <?plot',
  'Zenith <<rt',
  'Zenith < 0°',
  'Zenith <>',
  'Zenith </>',
  '☄<br/ >☀',
  '<p>moon</p></p></br>',
  '<img width=19 src=/constellation/9/>',
  '<output data-k=3/>23',
  '<p>ice<p>stone',
  '<dl><dt>azimuth<dd>hour angle<dt>elevation',
  '<picture><source media="print"><img alt=axis></source></picture>',
  '<q cite="line"cite="star">pole',
  '<sub xml:lang=sv a= b=/>4',
  '<option selected>east<option>west',
  '<summary><details open>night</summary>',
  '<th>peak<tr><th>noon',
  '<meter LOW=5 low=4>signal',
  '<bad-name / >wave',
  '<光>glow</光>',
  '<~r>angle',
  '<>ray</>',
  '<!--rift----->glow',
  '<![CDATA[trial <!--x-->]]]]>',
  '<![CD[orbit]>',
  '<?orbit?> outer ',
  '<!DOCTYPE svg>planet',
  '<!-->sky<!--cloud-->',
  '<!---->ion<?orbit?> dust',
  '<script type="text/x-template"><meter>80</meter></script>',
  '<title>Sol &radic; 21</title>',
  '<xmp>flux<z></xmp>',
  '<textarea>&ast; <kbd></textarea>',
  'ray &divide; &yen &#8706 &#x22C6;',
  '&#x1f311; &CounterClockwiseContourIntegral;',
  '<bdi title="&times=β&amp;q">τ</bdi>',
  'lunar <&deg;',
  'orbit &frac12',
  'ray &#x2A',
  'star &#9733',
  'blue <!-- moon',
  'title <object classid=pin',
]
const tokens = [
  '*|STAR_ID|*',
  '[[night_span]]',
  '{{ forecast.pressure }}',
  '{{{stationLabel}}}',
  '%%TelescopeName%%',
  '{% visibility %}',
  '<%= meridian %>',
  '${isophote}',
  '[% angle_unit %]',
  '{{ peak | round }}',
  '{{#unless daylight}}dusk{{/unless}}',
]
const wrap = (tag, body) => '<mj-' + tag + '>' + body + '</mj-' + tag + '>'
function dial(i) {
  const name = elements[i % elements.length],
    attr = names[i % names.length]
  const literal =
    attr === 'style'
      ? 'color:indigo'
      : attr === 'd'
        ? 'M9 29l13 17'
        : attr === 'id'
          ? 'summit'
          : attr === 'class'
            ? 'nadir'
            : '13.250'
  const node = '<' + name + ' ' + attr + '="' + literal + '"></' + name + '>'
  const line = '<path d="M' + (13 + (i % 47)) + ' 61h17v29z" fill="#6a5acd"/>'
  return (
    '<svg xmlns:xlink="http://www.w3.org/1999/xlink" width="79" height="89">' +
    node +
    line +
    '</svg>'
  )
}
async function run() {
  for (let i = 0; i < 20000; i++) {
    const j = Math.floor(i / 3),
      mode = ['minify', 'default', 'beautify'][i % 3]
    const token = tokens[j % tokens.length],
      shard = snippets[(j * 19 + Math.floor(j / 47)) % snippets.length]
    const event =
      '<mark data-axis="' +
      token +
      '"><a href="https://sky.invalid/chart?key=' +
      token +
      '">' +
      token +
      '</a></mark>'
    const css = [
      token,
      ' .eclipse{padding:3pt} ' + token,
      token + ' .umbra{margin:4pt}',
      '.phase{background:url(https://sky.invalid/plates/' + token + ')}',
    ][j % 4]
    const chart = dial(j)
    const body =
      wrap('text', event) +
      (j % 2
        ? wrap('raw', chart)
        : wrap('table', '<tr><th>' + chart + '</th></tr>')) +
      wrap(['text', 'button', 'raw'][j % 3], 'Lens ' + j + ' ' + shard)
    const source =
      '<mjml lang="sv"><mj-head>' +
      wrap('style', css) +
      '</mj-head><mj-body><mj-section><mj-column>' +
      body +
      '</mj-column></mj-section></mj-body></mjml>'
    const options = { actualPath: '/m.mjml', [mode]: true }
    let x
    try {
      const { html, errors } = await mjml(source, { ...options })
      x = { html, errors }
    } catch (e) {
      x = { error: e.message, errors: e.errors }
    }
    x.errors = x.errors?.map(({ line, tagName, message }) => ({
      line,
      tagName,
      message,
    }))
    const row = { source, options, i, mode, focus: [shard, token, chart], ...x }
    if (!process.stdout.write(JSON.stringify(row) + '\n'))
      await once(process.stdout, 'drain')
  }
}
run()
