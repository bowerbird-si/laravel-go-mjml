// Feed every default-preset plugin fixture through htmlnano with MJML settings.
const fs = require('node:fs')
const path = require('node:path')
const nano = require('htmlnano')
const lite = require('cssnano-preset-lite')
const { once } = require('node:events')
const root = process.argv[2]
const plugins = fs
  .readFileSync(root + '/plugins/preset-default.js', 'utf8')
  .split('plugins: [')[1]
  .split(']')[0]
  .split(',')
  .map((x) => x.trim())
const fixtures = []
for (const file of fs.readdirSync(root + '/test/plugins')) {
  if (!file.endsWith('.svg.txt') || !plugins.includes(file.split('.')[0]))
    continue
  const html = fs
    .readFileSync(root + '/test/plugins/' + file, 'utf8')
    .split(/\s*===\s*/)
    .pop()
    .split(/\s*@@@\s*/)[0]
    .trim()
  fixtures.push({ file, html })
}
const count = 0
async function run() {
  console.error(fixtures.length, 'upstream')
  for (let i = 0; i < fixtures.length + count; i++) {
    const c =
      i < fixtures.length
        ? {
            ...fixtures[i],
            whitespace: true,
            empty: true,
            css: true,
            drop: true,
          }
        : sample()
    try {
      c.want = (
        await nano.process(c.html, {
          collapseWhitespace: c.whitespace,
          minifyCss: c.css ? { preset: lite } : false,
          removeEmptyAttributes: c.empty,
          minifyJs: false,
          removeComments: c.drop ? 'safe' : false,
        })
      ).html
    } catch (e) {
      c.error = e.message
    }
    if (!process.stdout.write(JSON.stringify(c) + '\n'))
      await once(process.stdout, 'drain')
  }
}
run()
