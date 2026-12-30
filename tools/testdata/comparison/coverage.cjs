// Inventory of the seeded generator only. Run in a fresh process.
const generate = require('./all.cjs')
const {components} = require('mjml-preset-core')
const counts = new Map()
const attrs = new Map()
for (let i=0;i<100000;i++) {
  for (const [,tag,rest] of generate(i).matchAll(/<(mjml|mj-[a-z-]+)\b([^>]*)>/g)) {
    counts.set(tag,(counts.get(tag)||0)+1)
    if (!attrs.has(tag)) attrs.set(tag,new Set())
    for(const [,key] of rest.matchAll(/([\w-]+)="/g)) attrs.get(tag).add(key)
  }
}
function record(tag,allowed={},defaults={}) {
  const keys = [...attrs.get(tag)||[]].sort()
  console.log('\n[[component]]')
  console.log('name =',JSON.stringify(tag))
  console.log('occurrences =',counts.get(tag)||0)
  console.log('attributes =',JSON.stringify(Object.keys(allowed).sort()))
  console.log('default_keys =',JSON.stringify(Object.keys(defaults||{}).sort()))
  console.log('generated_attributes =',JSON.stringify(keys))
  console.log('outside_generator =',JSON.stringify(Object.keys(allowed).filter(k=>!keys.includes(k)).sort()))
}
for(const c of components) record(c.getTagName(),c.allowedAttributes,c.defaultAttributes)
record('mjml',{lang:1,dir:1,owa:1})
record('mj-class',{name:1})
record('mj-all')
record('mj-selector',{'path':1})
record('mj-html-attribute',{name:1})
record('mj-include',{path:1,type:1,'css-inline':1})
record('mj-unknown',{bad:1})
