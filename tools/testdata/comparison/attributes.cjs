const compile=require("mjml"),preset=require("mjml-preset-core")
Math.random=()=>.25
function element(tag,attrs='',content=''){return '<'+tag+attrs+'>'+content+'</'+tag+'>'}
const special={"mj-accordion-element":"mj-accordion","mj-accordion-title":"mj-accordion-element","mj-accordion-text":"mj-accordion-element","mj-carousel-image":"mj-carousel","mj-navbar-link":"mj-navbar","mj-social-element":"mj-social","mj-column":"mj-section","mj-group":"mj-section","mj-section":"mj-body","mj-wrapper":"mj-body","mj-hero":"mj-body","mj-body":"mjml","mj-head":"mjml"}
function source(tag,key,value){
 let content=['mj-text','mj-button','mj-accordion-title','mj-accordion-text','mj-navbar-link','mj-social-element','mj-raw','mj-preview','mj-title'].includes(tag)?'Content':''
 if(tag=='mj-carousel')content='<mj-carousel-image src="a"/><mj-carousel-image src="b"/>'
 if(tag=='mj-navbar')content='<mj-navbar-link href="x">Go</mj-navbar-link>'
 if(tag=='mj-social')content='<mj-social-element name="github" href="x">X</mj-social-element>'
 if(tag=='mj-accordion')content='<mj-accordion-element/>'
 if(tag=='mj-section'||tag=='mj-group')content='<mj-column/><mj-column/>'
 if(tag=='mj-wrapper')content='<mj-section/><mj-section/>'
 let s=element(tag,' '+key+'="'+value+'"',content)
 while(tag!=='mjml'){
  tag=special[tag]||(preset.dependencies['mj-head'].includes(tag)&&tag!=='mj-raw'?'mj-head':'mj-column')
  s=element(tag,'',s)
  if(tag==='mj-head')s+='<mj-body/>'
 }
 return s
}
;(async()=>{
for(const c of preset.components){
 const tag=c.getTagName()
 for(const [key,t] of Object.entries({...c.allowedAttributes,'css-class':'string'})){
 const values=t.startsWith('enum')?t.slice(5,-1).split(','):t.startsWith('unit')?['12px','20%','0']:t=='color'?['#abc','red']:t=='integer'?['2']:t=='boolean'?['true','false']:['value']
 if(key==='hamburger')values.push('hamburger')
 if(key==='mode'&&tag==='mj-hero')values.push('fluid-height')
 for(const v of values){
 const input=source(tag,key,v),res={source:input}
 try{const {html,errors}=await compile(input);res.html=html;res.errors=errors.map(({line,tagName,message})=>({line,tagName,message}))}
 catch(e){res.error=e.message}
 console.log(JSON.stringify(res))
 }
 }
}
})()
