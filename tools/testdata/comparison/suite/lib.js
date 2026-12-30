const compile=require("mjml"),fs=require("fs")
Math.random=()=>.25
module.exports=async function(source,options={}){
 const x={source,options}
 try{const result=await compile(source,options); x.html=result.html;x.errors=result.errors.map(({line,tagName,message})=>({line,tagName,message}));return result}
 catch(e){x.error=e.message;throw e}
 finally{if(typeof source==="string")fs.appendFileSync('upstream.jsonl',JSON.stringify(x)+'\n')}
}
