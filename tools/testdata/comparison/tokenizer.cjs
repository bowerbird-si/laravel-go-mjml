const compile = require('mjml')
const { once } = require('node:events')

const cases = [
  '<!-->',
  '<!----!>c',
  '<!--[',
  '<!---',
  '<!----!><m>',
  '<!><i>',
  '<frame><isindex><keygen><basefont><command><mj-text>',
  '<noscript><p>',
  '<noembed><mj-column>',
  '<noframes><mj-image>',
  '<mj-text a/j b/">',
  '<mj-text l/i :// p//>',
  '<mj-navbar ico-padding-left=/>',
  '<mj-sty\0le>',
  '<mj-navbar base-url=e><MJ-NAVBAR-LINK>',
  '<mj-accordion><mj-column><mj-accordion-element>',
  '<mj-raw></b </mj-raw',
  '<mj-text><svg><title></mj-text',
  '<mj-raw><svg id="a"><P href="#a"></mj-raw>',
  '<mj-raw><svg opacity="0"></svg></mj-raw>',
  '<mj-raw><svg>&nbsp;</svg></mj-raw>',
  '<mj-raw><svg stroke=B></svg></mj-raw>',
  '<mj-raw><script type="application/json">{"a":0,"42":true,"1":-0,"b":1e9,"a":[{"x":0,"x":1}]}</script></mj-raw>',
  ...[')', 't', '1', ''].map(
    (value) => '<mj-raw><svg transform="' + value + '"></svg></mj-raw>',
  ),
].map((body) => '<mjml><mj-body>' + body)
cases.push(
  '<!--[',
  '<!---',
  '<!----!><m>',
  '<!><i>',
  '<mjml><mj-style></mj-style/><mj-body>',
  '<mjml><mj-body width=2><mj-group width="2%"><mj-group>',
  '<mjml><mj-head><mj-style inline="inline"><e>{0;</mj-style></mj-head><mj-body>',
  ...['', ' path="p"'].map(
    (attr) =>
      '<mjml><mj-head><mj-html-attributes><mj-selector' +
      attr +
      '></mj-head><mj-body>',
  ),
  ...require('mjml-preset-core').components.map(
    (c) => '<mjml><mj-head><' + c.getTagName() + '/>',
  ),
)
async function run() {
  let i = 0
  for (const source of cases)
    for (const validationLevel of ['soft', 'strict', 'skip'])
      for (const mode of ['default', 'beautify', 'minify']) {
        const options = {
          actualPath: '/m.mjml',
          [mode]: true,
          validationLevel,
          sanitizeStyles: true,
        }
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
        if (
          !process.stdout.write(
            JSON.stringify({ source, options, i: i++, mode, ...x }) + '\n',
          )
        )
          await once(process.stdout, 'drain')
      }
}
Math.random = () => 0.25
run()
