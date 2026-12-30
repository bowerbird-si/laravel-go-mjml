// Independent full-document comparison. Traverse the SVG vocabulary, then
// rotate through malformed HTML families and mail merge syntaxes.
const compile = require('mjml')
const { once } = require('node:events')
const spec = require(process.argv[2])
const { elems, elemsGroups, attrsGroups } = spec
const routes = new Map([['svg', []]])
for (const [parent, ancestors] of routes) {
  const e = elems[parent]
  for (const child of [
    ...(e.content || []),
    ...(e.contentGroups || []).flatMap((g) => elemsGroups[g]),
  ]) {
    if (elems[child] && !routes.has(child))
      routes.set(child, [parent, ...ancestors])
  }
}
const values = {
  class: 'voucher',
  style: 'color:teal',
  id: 'emblem',
  d: 'M23 17H39V28Z',
  fill: 'maroon',
  stroke: 'silver',
  transform: 'translate(13 17)',
  points: '7,4 19,11 29,3',
  'xlink:href': '#tile-71',
  href: '#ticket-83',
  viewBox: '1,2,47.00,51.000',
  opacity: '.625',
  'stroke-width': '1.750',
  version: '1.1',
  'xml:space': 'preserve',
  type: 'text/css',
  preserveAspectRatio: 'xMaxYMid meet',
}
function* pictures() {
  const keys = new Set([
    ...Object.values(attrsGroups).flat(),
    ...spec.colorsProps,
    ...spec.referencesProps,
    ...spec.inheritableAttrs,
    ...spec.presentationNonInheritableGroupAttrs,
  ])
  for (const [name, e] of Object.entries(elems)) {
    const attrs = new Set([
      '',
      ...(e.attrs || []),
      ...(e.attrsGroups || []).flatMap((g) => attrsGroups[g] || []),
    ])
    for (const key of attrs) {
      keys.delete(key)
      const data = {
        ...({
          rect: { width: 31, height: 23 },
          circle: { r: 11 },
          ellipse: { rx: 9, ry: 7 },
          path: { d: 'M31,7l9,3v14z' },
          polygon: { points: '11,6 27,7 13,24' },
          polyline: { points: '18,22 17,3 22,14' },
          use: { href: '#external-symbol' },
        }[name] || {}),
      }
      if (key) data[key] = values[key] || '7.000'
      let tag =
        '<' +
        name +
        Object.entries(data)
          .map(([k, v]) => ' ' + k + '="' + v + '"')
          .join('') +
        '></' +
        name +
        '>'
      for (const parent of routes.get(name) || []) {
        if (parent !== 'svg')
          tag = '<' + parent + '>' + tag + '</' + parent + '>'
      }
      yield [
        name,
        key,
        '<svg xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="1 2 47 51">' +
          tag +
          '<circle cx="23" cy="14" r="7"/></svg>',
      ]
    }
  }
  // Some global events and shorthand properties have no element group.
  for (const key of keys) {
    yield [
      'line',
      key,
      '<svg><line x2="38" y2="21" ' + key + '="voucher"/></svg>',
    ]
  }
}
const malformed = [
  '>£< 23',
  'fee <q',
  'fee <samp role=hint',
  'due <mark data-v="71',
  'sum </span',
  'sum <?inspect',
  'sum <!x',
  'sum <!-',
  '<ol><li>alpha<li>omega</ol>',
  '<p>lot<section>bay</section></p></br>',
  '<hr / >dock',
  '<i / >pier',
  '<img src=art/873/>pier',
  '<dd slot=pan/>rack',
  '<span itemprop="lot"itemprop="bay" hidden>aisle',
  '<kbd / status= / / >tag',
  '<var count="38"TOTAL=31 total=11>row',
  '<address>site</br >',
  '<select><optgroup><option>steel<option>tin</select>',
  '<table><tr><th>code<td>r3<tr><td>h4</table>',
  '<textarea>ink &euro; <s>mark</textarea>',
  '<title>stamp &#8364; &reg</title>',
  '<script type="text/template"><aside>zone</aside></script>',
  '<style>.bay{margin:11px}</style>',
  '<!---->bag<!--tag---->',
  '<![CDATA[bay<raft/>]]]]>',
  '<![CDAT[ferry]]>',
  '<!doctype html>parcel',
  '<?manifest count="18"?>dock',
  '<!--cargo--!>next-->',
  '<!!>ship',
  '<étiquette>bac</étiquette>',
  '<><<>>',
  '</ >tag',
  '<:value code=x>aisle',
  '&reg &trade; &notable &frac14;',
  '&#128745; &#x1F6A2 &#x00; &copysr;',
  '<a href="?r=&reg=1&amp;j=3">ledger</a>',
  '<u title="&lt;&#36;&gt;">amount</u>',
  '<svg><desc>crate</desc><path d="M17 3v18"/></svg>',
  '<math><mi>cost</mi></math>',
  '<p>hold <&pound;',
  '<basefont>yard</basefont>',
  '<x-ticket DATA-R="19" data-r=33 />arrivals',
  '<li>bin<!--pending',
  '<code>AB &#x6',
  '<abbr>crt &cent',
  '<strong>bag</strong attr=none >',
]
const merges = [
  '{{ shipment.code }}',
  '{{{trackingPage}}}',
  '{% depot_token %}',
  '*|ORDER_NUMBER|*',
  '%%DispatchRef%%',
  '[[consignment]]',
  '[% invoice_no %]',
  '<%= berth %>',
  '${loadingBay}',
  '{{ pallet | upcase }}',
  '{{ contact.zipcode }}',
  '{{#if paid}}paid{{/if}}',
]
const modes = ['default', 'minify', 'beautify']
async function main() {
  let i = 0
  async function emit(mode, fragment, header, focus) {
    const source =
      '<mjml lang="en-GB"><mj-head>' +
      header +
      '</mj-head><mj-body><mj-section><mj-column>' +
      fragment +
      '<mj-text>Dispatch ' +
      i +
      '</mj-text></mj-column></mj-section></mj-body></mjml>'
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
    const line = JSON.stringify({
      source,
      options,
      i: i++,
      mode,
      focus,
      ...result,
    })
    if (!process.stdout.write(line + '\n')) await once(process.stdout, 'drain')
  }
  for (const [name, key, pic] of pictures()) {
    const raw = '<mj-raw>' + pic + '</mj-raw>'
    const [body, head] = [
      [raw, ''],
      ['', raw],
      ['<mj-text>' + pic + '</mj-text>', ''],
      ['<mj-table><tr><td>' + pic + '</td></tr></mj-table>', ''],
    ][i % 4]
    await emit('minify', body, head, [name, key])
  }
  const count = i
  for (const mode of modes) {
    for (const f of malformed)
      for (const tag of ['mj-raw', 'mj-text', 'mj-button', 'mj-table'])
        await emit(mode, '<' + tag + '>' + f + '</' + tag + '>', '', [tag, f])
    for (const merge of merges)
      for (const css of [
        merge,
        merge + ' .receipt{padding:7px}',
        '.receipt{color:' + merge + '}',
        '.receipt{background:url(/dock/' + merge + ')}',
      ]) {
        await emit(
          mode,
          '<mj-text><a data-slot="' +
            merge +
            '" href="https://dispatch.invalid/status/' +
            merge +
            '">' +
            merge +
            '</a></mj-text>',
          '<mj-style>' + css + '</mj-style>',
          [merge, css],
        )
      }
  }
  console.error(count, 'SVG,', i - count, 'markup and merge,', i, 'total')
}
main()
