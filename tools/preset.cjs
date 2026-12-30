// Run beside an isolated npm installation of mjml@5.4.1.
const preset = require('mjml-preset-core')
const colors = require('mjml-core/lib/types/helpers/colors')
const quote = JSON.stringify
const dict = obj => 'Attributes{' + Object.entries(obj || {}).filter(([,v])=>v!=null&&typeof v!=="object").map(([k,v])=>quote(k)+':'+quote(String(v))).join(',') + '}'
console.log('// Code generated from mjml-preset-core and mjml-core 5.4.1 (MIT) by preset.cjs. DO NOT EDIT.\n\npackage mjml\n\nvar preset = map[string]Component{')
for (const c of preset.components) {
 const name=c.getTagName()
 const parents=Object.entries(preset.dependencies).filter(([k,v])=>v.some(x=>x===name||x instanceof RegExp && x.test(name))).map(([k])=>quote(k))
 console.log(quote(name)+': {Ending:'+!!c.endingTag+', Allowed:'+dict(c.allowedAttributes)+', Defaults:'+dict(c.defaultAttributes)+', Parents: []string{'+parents+'}},')
}
console.log('}\nvar colors = map[string]bool{'+(colors.default||colors).map(v=>quote(v)+':true').join(',')+'}')
