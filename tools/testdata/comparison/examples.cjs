const compile=require("mjml"),fs=require("fs"),path=require("path")
Math.random=()=>.25
async function emit(source,file){
 let result={source,file}
 try{const {html,errors}=await compile(source);result.html=html;result.errors=errors.map(({line,tagName,message})=>({line,tagName,message}))}
 catch(e){result.error=e.message}
 console.log(JSON.stringify(result))
}
;(async()=>{
 const root=path.join(__dirname,'upstream')
 for(const file of fs.readdirSync(root,{recursive:true}).sort()){
 if(!file.endsWith('.md')||file.includes('.git/'))continue
 const text=fs.readFileSync(path.join(root,file),'utf8')
 for(const block of text.matchAll(/<mjml(?:\s[^>]*)?>[\s\S]*?<\/mjml>/gi))await emit(block[0],file)
 }
 for(const test of require('./upstream/packages/mjml-parser-xml/test/test-values.js'))await emit(test.mjml,test.test)
})()
