// SVG placement in MJML, including XML fallback and references outside the SVG.
const compile = require('mjml')
const { once } = require('node:events')
const items = [
  '<path d="M0,0 l0,0 l5,5"/>',
  '<path d="M1e1 1L2 2M3 3"/>',
  '<path transform="translate(2 5)" d="m0 0h8v7z"/>',
  '<rect width="10" height="10" opacity="1" stroke="red" stroke-width="0" fill-rule="nonzero"/>',
  '<desc>Created with an editor</desc><metadata>draft</metadata><clipPath id="unused"><circle r="3"/></clipPath>',
  '<use href="#g1"/>',
  '<use xlink:href="#g1"/>',
  '<defs><linearGradient id="lg"><stop stop-color="red"/></linearGradient></defs><rect width="8" height="9" fill="url(#lg)"/>',
  '<style>.mark{fill:blue}</style><circle class="mark" r="4"/>',
  '<g transform="translate(5,2)"><path d="M4 4L6 10"/></g>',
  '<title>Chart</title><text x="1" y="12">Range</text>',
]
async function main() {
  let i = 0
  for (const item of items)
    for (const ns of ['', ' xmlns:xlink="http://www.w3.org/1999/xlink"']) {
      const svg =
        '<svg role="img" aria-hidden="true" viewBox="0,0,10.0,10"' +
        ns +
        '>' +
        item +
        '</svg>'
      const raw = '<mj-raw>' + svg + '</mj-raw>'
      for (const [head, body] of [
        [raw, '<mj-text>body</mj-text>'],
        ['', raw],
        ['', '<mj-table><tr><td>' + svg + '</td></tr></mj-table>'],
        ['', '<mj-text>' + svg + '</mj-text>'],
      ]) {
        const source =
          '<mjml><mj-head>' +
          head +
          '</mj-head><mj-body><mj-section><mj-column>' +
          body +
          '</mj-column></mj-section></mj-body></mjml>'
        const options = { minify: true, actualPath: '/m.mjml' }
        const { html, errors } = await compile(source, options)
        if (
          !process.stdout.write(
            JSON.stringify({
              source,
              options,
              mode: 'minify',
              i: i++,
              focus: [item],
              html,
              errors,
            }) + '\n',
          )
        )
          await once(process.stdout, 'drain')
      }
    }
}
main()
