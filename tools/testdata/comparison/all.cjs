// Run with mjml@5.4.1. Write one reference result per line.
const compile=require('mjml'), {once}=require('events')
let state=541
function pick(xs){state=(Math.imul(state,1664525)+1013904223)>>>0;return xs[Math.floor(state/4294967296*xs.length)]}
function generate(i){
 const width=pick(['450px','600px','700px','525px','320px','820px'])
 const column=pick(['',' width="50%"',' width="33.33%"',' width="185px"',' width="80%" padding="2px"',' width="bad"'])
 const color=pick(['#abc','red','transparent','#123456','rgb(20, 2, 0)','nope'])
 const pad=pick(['0','10px','2px 3px','10% 5px 1px','8px 0 2px 4px','bad','-2px'])
 const align=pick(['center','left','right','wrong'])
 const attrs=' padding="'+pad+'" align="'+align+'"'
 const value=pick(['42%','0','12.5px','100px','auto','oops'])
 const content=['<mj-text color="'+color+'"'+attrs+'>Item '+i+'</mj-text>','<mj-button href="https://example.org/'+i+'" width="'+value+'"'+attrs+'>Open</mj-button>','<mj-image src="item'+i+'" width="'+value+'"'+attrs+'/>','<mj-divider width="'+value+'" border-color="'+color+'"'+attrs+'/>','<mj-spacer height="'+value+'"/>','<mj-table width="'+value+'"'+attrs+'><tr><td>'+i+'</td></tr></mj-table>','<mj-social mode="'+pick(['horizontal','vertical'])+'"><mj-social-element name="'+pick(['x','github','twitter-noshare','web'])+'" href="x">'+i+'</mj-social-element></mj-social>','<mj-accordion><mj-accordion-element><mj-accordion-text>'+i+'</mj-accordion-text></mj-accordion-element></mj-accordion>','<mj-navbar><mj-navbar-link href="x">'+i+'</mj-navbar-link></mj-navbar>','<mj-carousel><mj-carousel-image src="x'+i+'"/></mj-carousel>','<mj-unknown bad="x"/>','<mj-text color="bad" invalid="x">unclosed','<mj-raw><b>raw '+i+'</b></mj-raw>','<mj-text mj-class="a">class</mj-text>'][i%14]
 const section='<mj-section background-color="'+color+'" padding="'+pad+'"'+pick(['',' gutter="9px"',' direction="rtl"',' full-width="full-width"',' background-url="bg"'])+'>'
 const col='<mj-column'+column+'>'+content+'</mj-column>'
 const other=pick(['','<mj-column/>','<mj-column/><mj-column/>','<!-- note -->'])
 const body=pick([section+col+other+'</mj-section>','<mj-wrapper>'+section+col+'</mj-section></mj-wrapper>',section+'<mj-group>'+col+other+'</mj-group></mj-section>','<mj-hero height="200px">'+content+'</mj-hero>',section+col+'</mj-section>',col])
 return '<mjml lang="'+pick(['en','nl','de'])+'"><mj-head><mj-title>Message '+i+'</mj-title><mj-attributes><mj-class name="a" color="'+color+'"/></mj-attributes></mj-head><mj-body width="'+width+'">'+body+'</mj-body></mjml>'
}
Math.random=()=>0.25
function diagnostics(errors){return errors?.map(({line,tagName,message})=>({line,tagName,message}))||[]}
async function result(source,options){
 try{const {html,errors}=await compile(source,options);return {html,errors:diagnostics(errors)}}
 catch(e){return {error:e.message,errors:diagnostics(e.errors)}}
}
module.exports = generate
if(require.main === module) (async()=>{
 for(let i=0;i<Number(process.argv[2]||100000);i++){
  const source=generate(i), options={actualPath:'/input.mjml',printerSupport:i%7===0,keepComments:i%4!==0}
  const outcomes=[]
  for(const validationLevel of ['soft','strict','skip']){
   const got=await result(source,{...options,validationLevel})
   if(got.html!==undefined&&got.html===outcomes[0]?.html){delete got.html;got.sameHTML=true}
   outcomes.push(got)
  }
  if(!process.stdout.write(JSON.stringify({source,options,outcomes})+'\n'))await once(process.stdout,'drain')
 }
})()
