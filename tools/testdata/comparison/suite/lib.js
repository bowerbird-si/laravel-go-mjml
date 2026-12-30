const compile=require("mjml"),fs=require("fs")
const path=require('path')
const written=new Map()
const write=fs.writeFileSync
fs.writeFileSync=function(file,data,...args){
 if(typeof file==='string' && typeof data==='string')written.set(file,data)
 return write.call(this,file,data,...args)
}
Math.random=()=>.25
module.exports=async function(source,options={}){
 const x={source,options}
 if(options.ignoreIncludes===false){
 const base=path.dirname(options.filePath)
 const relative=file=>path.relative(base,file)
 x.base=relative(options.filePath)
 x.allowed=(options.includePath||[]).map(relative)
 x.partials=Object.fromEntries([...written].filter(([file])=>[options.filePath,...options.includePath||[]].some(dir=>file.startsWith(dir+'/'))).map(([file,data])=>[relative(file),data]))
 }
 try{const result=await compile(source,options); x.html=result.html;x.errors=result.errors.map(({line,tagName,message})=>({line,tagName,message}));return result}
 catch(e){x.error=e.message;throw e}
 finally{if(typeof source==="string")fs.appendFileSync('upstream.jsonl',JSON.stringify(x)+'\n')}
}
