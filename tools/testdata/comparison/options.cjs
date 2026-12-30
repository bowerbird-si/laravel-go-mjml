const compile=require('mjml')
Math.random=()=>.25
const head='<mj-breakpoint width="500px"/><mj-font name="Mono" href="fonts.css"/><mj-preview>Preview</mj-preview><mj-attributes><mj-all color="red"/><mj-class name="group"><mj-text color="#abc"/></mj-class></mj-attributes>'
const body='<mj-section><mj-column mj-class="group"><mj-text css-class="target" font-family="Mono">Hello <b>email</b>!</mj-text><mj-image src="logo.png"/></mj-column></mj-section>'
async function emit(extra,options={},inner=body){
 const source='<mjml lang="fr" dir="rtl" owa="desktop"><mj-raw position="file-start">HEADER</mj-raw><mj-head>'+head+extra+'</mj-head><mj-body><!-- useful -->'+inner+'</mj-body></mjml>'
 const result={source,options}
 try{const {html,errors}=await compile(source,options);Object.assign(result,{html,errors})}
 catch(e){result.error=e.message}
 console.log(JSON.stringify(result))
}
;(async()=>{
 for(const options of [{},{printerSupport:true},{keepComments:false},{minify:true},{beautify:true},{minify:true,keepComments:false},{minify:true,minifyOptions:{minifyCSS:false}}])await emit('',options)
 for(const css of ['.target div {color:blue !important}','b {color:blue}', 'b {padding:2px 3px;color:#abc}', '.target b {display:block}', 'td {background-color:#fff}', 'img {width:50px;height:20px}', 'b {font-weight:bold !important}']){
 await emit('<mj-style inline="inline">'+css+'</mj-style>')
 }
 await emit('<mj-html-attributes><mj-selector path=".target b"><mj-html-attribute name="data-kind">example</mj-html-attribute></mj-selector></mj-html-attributes>')
 await emit('<mj-style>div {color:blue}</mj-style>',{},'<mj-accordion><mj-accordion-element><mj-accordion-title>Help</mj-accordion-title><mj-accordion-text>Details</mj-accordion-text></mj-accordion-element></mj-accordion>')
})()
