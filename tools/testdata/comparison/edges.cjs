const compile = require('mjml')
const { once } = require('node:events')

const raw = (html) => '<mj-raw>' + html + '</mj-raw>'
const cases = [
  raw('<script>if(a){b()}</script>'),
  raw('<script type="application/json">{"x":[1,2]}</script>'),
  raw('<script type="application/ld+json">{"@type":"Thing"}</script>'),
  raw('<script>const s = `x ${value ? `y ${z}` : ""}`</script>'),
  '<mj-text>\ufeffx\ufeff</mj-text>',
  '<mj-text>\u0085x\u0085</mj-text>',
  '<mj-text><plaintext></mj-text><mj-image>',
  '</p><mj-column>',
  '<mj-carousel><unknown/> </mj-carousel>',
  '<mj-carousel-image border-radius=;e>',
  '<mj-group width=%><mj-text>',
  '<mj-group><mj-column></mj-column><mj-social>',
  '<mj-column border-radius="H; e">',
  '<mj-section padding-top={{}}>',
  '<mj-section border-radius={{}}>',
  raw('<svg'),
  raw('<svg><'),
  '<mj-table><svg o</mj-table>',
  '<mj-accordion-text><svg o</mj-accordion-text>',
  raw('<svg viewBox=""></svg>'),
  raw('<svg viewBox="  "></svg>'),
  raw(
    '<svg><foreignObject><div>x</div></foreignObject><g font-family="Arial"><a><g opacity=".5">  </g></a></g></svg>',
  ),
  raw('<svg><e(>'),
  raw('<svg ">'),
  raw('<svg ->'),
  '<mj-text><svg>&</mj-text>',
  '<mj-text><svg "></mj-text>',
  raw('<svg><script>'),
  raw('<svg><style><{p{l:f}}</style></svg>'),
  raw('<svg><style>@a{h{l:f}}</style></svg>'),
].map((body) => '<mjml><mj-body>' + body + '</mj-body></mjml>')
cases.push(
  '<mjml><mj-body><!--',
  '<mjml><mj-body><!--[',
  '<mjml><mj-body width=""><mj-section/><mj-hero/></mj-body></mjml>',
  '<plaintext><m>',
  '<mjml><mj-head><mj-title>\ufeffx\ufeff</mj-title></mj-head><mj-body/></mjml>',
  '<mjml><mj-head><mj-style>{{}}p:}{{}}</mj-style></mj-head><mj-body/></mjml>',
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
