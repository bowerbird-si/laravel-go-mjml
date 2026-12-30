// Re-run only script-bearing documents with js-beautify's JavaScript
// callback omitted. Keep MJML's other passes, including template restoration.
const { once } = require('node:events')
const readline = require('node:readline')
const compile = require('mjml')
const formatter = require('mjml-core/lib/helpers/formatHtml')
const html = require('js-beautify/js/src/html')
const { css } = require('js-beautify')
formatter.formatHtml = (
  input,
  options = formatter.DEFAULT_BEAUTIFY_OPTIONS,
) => {
  const start = Math.max(0, input.search(/<!doctype\s/i))
  return input.slice(0, start) + html(input.slice(start), options, null, css)
}
const random = Math.random
async function run() {
  for await (const line of readline.createInterface({ input: process.stdin })) {
    let out = line
    if (line.includes('"beautify"') && /<script\b/i.test(line)) {
      const c = JSON.parse(line)
      if (c.mode === 'beautify' && c.html && /<script\b/i.test(c.html)) {
        let calls = 0
        Math.random = () => (++calls > 500 ? random() : 0.25)
        const alt = await compile(c.source, { ...c.options })
        Math.random = random
        if (alt.html !== c.html) {
          c.scriptAlternative = alt.html
          out = JSON.stringify(c)
        }
      }
    }
    if (!process.stdout.write(out + '\n')) await once(process.stdout, 'drain')
  }
}
run()
