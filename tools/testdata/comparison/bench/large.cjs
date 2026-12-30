const fs = require('fs')
const sample = fs.readFileSync(__dirname+'/sample.mjml','utf8')
fs.writeFileSync(__dirname+'/large.mjml',sample.replace(/<mj-section>.*<\/mj-section>/, section=>section.repeat(100)))
