const { components } = require('mjml-preset-core'),
  compile = require('mjml'),
  { once } = require('events')
const tags = components.map((c) => c.getTagName())
let calls = 0
const real = Math.random
Math.random = () => (++calls > 500 ? real() : 0.25)
async function run() {
  let i = 0
  for (const a of tags)
    for (const b of tags) {
      const child = '<' + b + '/>'
      const parent = '<' + a + '>' + child + '</' + a + '>'
      const source =
        '<mjml>' +
        (a === 'mj-head'
          ? parent + '<mj-body/>'
          : a === 'mj-body'
            ? parent
            : '<mj-body>' + parent + '</mj-body>') +
        '</mjml>'
      for (const mode of ['default', 'beautify', 'minify']) {
        calls = 0
        const options = { actualPath: '/m.mjml', [mode]: true }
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
            JSON.stringify({
              source,
              options,
              i: i++,
              mode,
              focus: [a, b],
              ...x,
            }) + '\n',
          )
        )
          await once(process.stdout, 'drain')
      }
    }
}
run()
