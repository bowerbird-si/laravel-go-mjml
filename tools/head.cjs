const compile=require('mjml')
const fs=require('fs')
Math.random=()=>0.25
;(async()=>{
let cases=[]
for(const head of ['<mj-html-attributes><mj-selector path=".box div"><mj-html-attribute name="data-id">abc</mj-html-attribute></mj-selector></mj-html-attributes>', '<mj-style inline="inline">.box div {color: red !important; padding: 3px;}</mj-style>','<mj-style inline="inline">.box {background:blue;} b{color:red}</mj-style>', '<mj-style>p {color:red}</mj-style><mj-preview>Hello</mj-preview><mj-title>Hi</mj-title>', '<mj-attributes><mj-all font-size="15px"/><mj-text color="#abc"/><mj-class name="foo" font-family="Lato"/></mj-attributes>']){
const source='<mjml><mj-head>'+head+'</mj-head><mj-body><mj-section><mj-column><mj-text css-class="box" mj-class="foo">Hello <b>email</b></mj-text></mj-column></mj-section></mj-body></mjml>'
cases.push({source,html:(await compile(source)).html})
}
fs.writeFileSync('testdata/head.json',JSON.stringify(cases,null,2)+'\n')
for(const mode of ["minify","beautify"])fs.writeFileSync("testdata/"+mode+".html",(await compile(cases[3].source,{[mode]:true})).html)
})()
