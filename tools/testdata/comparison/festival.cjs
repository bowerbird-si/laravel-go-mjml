// A third corpus. Each source goes through all three modes. Pair an
// independently chosen SVG element with a swatch bearing a preset attribute.
const { once } = require('node:events')
const compile = require('mjml')
const spec = require(process.argv[2])
const tags = Object.keys(spec.elems).reverse()
const fields = [
  ...new Set([
    ...Object.values(spec.attrsGroups).flat(),
    ...Object.values(spec.elems).flatMap((e) => e.attrs || []),
    ...spec.inheritableAttrs,
    ...spec.presentationNonInheritableGroupAttrs,
    ...spec.colorsProps,
    ...spec.referencesProps,
  ]),
].sort()
const fragments = [
  'Balcony <small',
  'Encore <time datetime=16',
  'Admission <label for="open',
  'Seating </sup',
  'Atrium <?',
  'Lobby <!-',
  'Opening <!',
  'Ticket < 94',
  'Gate > 73',
  'Solo <>',
  'Flute </ >',
  '<h3>Doors<p>Open</h3></p>',
  '<address>queue<br / >line',
  '<embed src=/clips/o/>',
  '<x-pass / >Guest',
  '<small data-b=5/v>seat',
  '<abbr aria-label="zone"ARIA-LABEL="aisle">z',
  '<form><button>ticket<button>exit',
  '<ul><li>violet<li>green',
  '<dl><dt>early<dd>full',
  '<select><optgroup><option>a<option>b',
  '<thead><tr><th>time<tbody><tr><td>hall',
  '<hr></hr></br>',
  '<span =a b=""c>d',
  '<sup :x=5 :X=7>day',
  '<>><<>',
  '<ñ>balcón</ñ>',
  '<1st>viola',
  '<éclair/>stage',
  '<![CDATA[applause]]]>',
  '<![CDATA[noise]]',
  '<![CD[box]]>',
  '<!--ticker---->sound',
  '<!--->key<!--note-->',
  '<!--r--!>m-->',
  '<!-- unclosed box',
  '<?show ix?> Act',
  '<!DOCTYPE x>curtain',
  '<script type="text/template"><b>Doors</b></script>',
  '<style>.act{padding:9pt}</style>',
  '<title>Live &hellip; part</title>',
  '<textarea>stage <x> &nbsp;</textarea>',
  'fee &pound &malt; &fjlig;',
  'hall &AElig',
  'seat &#x2B50; &#9836; &#x99',
  '<cite title="&not=cat&amp;p">pause</cite>',
  'duo <&hearts;',
  '<strong>Part</strong x=3>',
]
const formats = [
  '{{ venue.room }}',
  '{{{bannerSrc}}}',
  '{% seat_category %}',
  '*|PASS_CODE|*',
  '%%EncoreLink%%',
  '[[curtainCall]]',
  '[% performance %]',
  '<%= interval %>',
  '${stageDoor}',
  '{{ artist_count | plus: 2 }}',
  '{{#if open}}foyer{{/if}}',
]
let seed = 918273
function next(n) {
  seed = (Math.imul(seed, 1103515245) + 12345) >>> 0
  return Math.floor((seed * n) / 4294967296)
}
async function run() {
  for (let k = 0; k < 4000; k++) {
    const name = tags[k % tags.length],
      field = fields[k % fields.length]
    const fragment = fragments[next(fragments.length)],
      token = formats[next(formats.length)]
    const attribute =
      {
        style: 'color:purple',
        id: 'orchid',
        fill: 'crimson',
        stroke: 'ivory',
        transform: 'translate(8 11)',
        class: 'curtain',
      }[field] || '8.500'
    const swatch =
      '<rect ' +
      (field === 'width' ? '' : 'width="67" ') +
      (field === 'height' ? '' : 'height="83" ') +
      field +
      '="' +
      attribute +
      '"/>'
    const art =
      '<svg xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0,0,93,97"><' +
      name +
      '></' +
      name +
      '>' +
      swatch +
      '</svg>'
    const heading = ['<mj-raw>' + art + '</mj-raw>', ''][k % 2]
    const main = k % 2 ? '<mj-text>' + art + '</mj-text>' : ''
    const style = [
      token,
      ' .refrain{border:3px}' + token,
      token + ' .lobby{margin:8px}',
      '.pass{background-image:url(/events/' + token + ')}',
    ][next(4)]
    const pass =
      '<mj-text><a title="' +
      token +
      '" href="https://festival.invalid/hall/' +
      token +
      '">' +
      token +
      '</a></mj-text>'
    const component = ['mj-button', 'mj-raw', 'mj-text'][next(3)]
    const source =
      '<mjml lang="it"><mj-head>' +
      heading +
      '<mj-style>' +
      style +
      '</mj-style></mj-head><mj-body><mj-section><mj-column>' +
      main +
      pass +
      '<' +
      component +
      '>Programme ' +
      k +
      ' ' +
      fragment +
      '</' +
      component +
      '></mj-column></mj-section></mj-body></mjml>'
    for (const mode of ['default', 'beautify', 'minify']) {
      const options = { actualPath: '/m.mjml', [mode]: true }
      let result
      try {
        const { html, errors } = await compile(source, { ...options })
        result = { html, errors }
      } catch (e) {
        result = { error: e.message, errors: e.errors }
      }
      result.errors = result.errors?.map(({ line, tagName, message }) => ({
        line,
        tagName,
        message,
      }))
      const row = {
        source,
        options,
        i: k,
        mode,
        focus: [name, field, fragment, token],
        ...result,
      }
      if (!process.stdout.write(JSON.stringify(row) + '\n'))
        await once(process.stdout, 'drain')
    }
  }
}
run()
