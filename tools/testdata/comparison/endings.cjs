const compile = require('mjml')
const { once } = require('node:events')
const cases = []
for (const body of [
  'text',
  'button',
  'table',
  'accordion-text',
  'navbar-link',
  'social-element',
  'raw',
  'title',
  'preview',
]) {
  for (const val of [
    'a<b',
    'a<b x=1',
    'a<b title="open',
    'a</b',
    'a<!',
    'a<!-',
    'a<?',
    'a<!DOCTYPE html>tail',
    'a<q',
    'a<<',
    'a<1',
    'a<!-- no end',
    'a<em>word',
    'a<b/>',
    'a<![CDATA[x]]>',
    'a <?php echo 1 ?> b',
    ' <?php echo 1 ?> ',
    ' <!-- x --> ',
    ' <!----> ',
    ' <!DOCTYPE html> ',
  ]) {
    let x = '<mj-' + body + '>' + val + '</mj-' + body + '>'
    if (body == 'accordion-text')
      x =
        '<mj-accordion><mj-accordion-element>' +
        x +
        '</mj-accordion-element></mj-accordion>'
    if (body == 'navbar-link') x = '<mj-navbar>' + x + '</mj-navbar>'
    if (body == 'social-element') x = '<mj-social>' + x + '</mj-social>'
    const head = ['title', 'preview'].includes(body)
    cases.push([head ? x : '', head ? '<mj-text>body</mj-text>' : x, body, val])
    if (body === 'table')
      cases.push([
        '',
        '<mj-table><tr><td>' + val + '</td></tr></mj-table>',
        body + '-cell',
        val,
      ])
  }
}
for (const val of [
  '{{ css }}',
  '{{ css }} DIV { color: red }',
  '{{ css }} @import "reset.css";',
  'a { {{ declarations }} }',
  '[[ rules ]]',
  '{{ a }} {{ b }}',
  '{{ css }}; .blue { color: blue }',
])
  cases.push([
    '<mj-style>' + val + '</mj-style>',
    '<mj-text>body</mj-text>',
    'style',
    val,
  ])
async function main() {
  let i = 0
  for (const [h, b, t, v] of cases)
    for (const mode of ['default', 'beautify', 'minify']) {
      Math.random = () => 0.25
      const options = {
        [mode]: true,
        sanitizeStyles: true,
        keepComments: false,
        actualPath: '/m.mjml',
      }
      const source =
        '<mjml><mj-head>' +
        h +
        '</mj-head><mj-body><mj-section><mj-column>' +
        b +
        '</mj-column></mj-section></mj-body></mjml>'
      let result
      try {
        const { html, errors } = await compile(source, options)
        result = { html, errors }
      } catch (e) {
        result = { error: e.message, errors: e.errors }
      }
      if (
        !process.stdout.write(
          JSON.stringify({
            source,
            mode,
            i: Math.floor(i++ / 3),
            focus: [t, v],
            options,
            ...result,
          }) + '\n',
        )
      )
        await once(process.stdout, 'drain')
    }
}
main()
