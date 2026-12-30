const parse = require('mjml-parser-xml')
const compile = require('mjml')
const fs = require('fs')
const calls = []
module.exports = (source, options) => {
  const tree = parse(source, options)
  for (const fn of options.preprocessors || []) source = fn(source)
  calls.push({tree, source})
  return tree
}
after(async () => {
  for (const {tree, source} of calls) {
    const {html, errors, error} = await compile(tree).catch(e => ({error:e.message}))
    const partials = {'test/incl.mjml':fs.readFileSync('test/incl.mjml','utf8')}
    fs.appendFileSync('parser.jsonl', JSON.stringify({source,partials,html,errors,error})+'\n')
  }
})
