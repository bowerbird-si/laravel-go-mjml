// Exercise interactions independently of the random attribute distribution.
const compile = require('mjml')
const { once } = require('node:events')
const markup = [
  '<p>A<table><tr><td>cell</td></tr></table>B</p><br>tail',
  '<a href=x>link<p>text<div data-k=v>inside</div></p></a>',
  '<ul><li>one<li><b>two</b></ul><!-- note --><span>東京</span> <em>é</em>',
  '<img src="i.png" width=10><br>tail<!-- note -->',
  '<p style="color:navy" class="d">hello {{ name }}</p><i><b>m</i></b>',
]
const css = [
  '* {width:100%;width:calc(100% - 10px)}',
  'td{color:red;color:green}p{bogus}',
  '.d::before{bogus; padding: 1px}',
  '.d{margin:0} p:first-child{margin:2px}',
  'li + li{padding:1px} [data-k="v"]{display:none!important}',
]
async function main() {
  let i = 0
  for (const html of markup)
    for (const rule of css) {
      const source = `<mjml><mj-head><mj-style>@import url("x.css");/* c */p.a{}p.b{color : red}</mj-style><mj-style inline="inline">${rule}</mj-style><mj-html-attributes><mj-selector path="p"><mj-html-attribute name="data-id">1</mj-html-attribute></mj-selector></mj-html-attributes></mj-head><mj-body><mj-section><mj-column><mj-text>${html}</mj-text></mj-column></mj-section></mj-body></mjml>`
      for (const mode of ['default', 'beautify', 'minify']) {
        const options = { keepComments: true, [mode]: true }
        let result
        try {
          const { html, errors } = await compile(source, options)
          result = {
            html,
            errors: errors.map(({ line, tagName, message }) => ({
              line,
              tagName,
              message,
            })),
          }
        } catch (e) {
          result = { error: e.message }
        }
        if (
          !process.stdout.write(
            JSON.stringify({ i, source, mode, options, ...result }) + '\n',
          )
        )
          await once(process.stdout, 'drain')
      }
      i++
    }
}
main()
