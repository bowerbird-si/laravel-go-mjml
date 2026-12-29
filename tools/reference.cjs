const compile=require('mjml')
const readline=require('node:readline')
async function run(){
for await (const line of readline.createInterface({input:process.stdin})) {
const {source,options}=JSON.parse(line)
try {
const {html,errors}=await compile(source,options)
console.log(JSON.stringify({html,errors:errors.map(({line,tagName,message})=>({line,tagName,message}))}))
} catch(e) {console.log(JSON.stringify({error:e.message}))}
}}
run()
