// Run beside the pinned checkout directories. Never copy input files to the Go module.
const fs = require('fs'),
  path = require('path'),
  os = require('os'),
  compile = require('mjml')
Math.random = () => 0.25
const cases = []
for (const name of [
  'data/defaultMJML',
  'templates/single-basic',
  'templates/separated-header-footer',
]) {
  const js = fs.readFileSync('mjml-app/src/' + name + '.js', 'utf8')
  const partials = Object.fromEntries(
    [...js.matchAll(/name: '([^']+)',\s*content: `([^`]+)`/g)].map(
      ([, k, v]) => [k, v],
    ),
  )
  const source = js.match(/<mjml>[\s\S]*?<\/mjml>/)[0]
  delete partials['index.mjml']
  cases.push({ name, source, partials })
}
cases.push({
  name: 'gulp',
  source: fs.readFileSync('gulp-mjml/examples/test.mjml', 'utf8'),
})
if (process.argv.includes('--local-gallery')) {
  for (const name of fs.readdirSync('email-templates/templates').sort()) {
    if (name.endsWith('.mjml'))
      cases.push({
        name,
        source: fs.readFileSync('email-templates/templates/' + name, 'utf8'),
      })
  }
}
;(async () => {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'mjml-examples-'))
  try {
    for (const [i, { name, source, partials }] of cases.entries()) {
      for (const [filename, content] of Object.entries(partials || {}))
        fs.writeFileSync(path.join(root, path.basename(filename)), content)
      for (const mode of ['default', 'beautify', 'minify']) {
        const options = { [mode]: true },
          result = { i, mode, focus: [name], source, options, partials }
        try {
          const { html, errors } = await compile(source, {
            ...options,
            ...(partials ? { filePath: root, ignoreIncludes: false } : {}),
          })
          result.html = html
          result.errors = errors
        } catch (e) {
          result.error = e.message
        }
        console.log(JSON.stringify(result))
      }
    }
  } finally {
    fs.rmSync(root, { recursive: true, force: true })
  }
})()
