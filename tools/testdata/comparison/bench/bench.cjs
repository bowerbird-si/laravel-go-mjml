const compile=require("mjml"),input=require("fs").readFileSync(__dirname+"/sample.mjml","utf8")
;(async()=>{for(let r=0;r<4;r++){const start=process.hrtime.bigint();let n=0;for(let i=0;i<1000;i++)n+=(await compile(input)).html.length;console.log("mjml",Number(process.hrtime.bigint()-start)/1000,"us",n)}})()
