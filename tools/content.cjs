Math.random = () => 0.25
const compile=require('mjml')
const fs=require('fs')
;(async()=>{
let cases=[]
for(const body of ['<mj-text>Hi</mj-text>', '<mj-button>Go</mj-button>', '<mj-button width="200px" border="2px solid red" href="link">Link</mj-button>','<mj-text height="32px" color="#abc" align="center">Hi</mj-text>', '<mj-spacer/><mj-divider/>','<mj-table cellspacing="2"><tr><td>Hi</td></tr></mj-table>', '<mj-image src="img" />', '<mj-image width="80px" height="70px" href="link" fluid-on-mobile="true" />', '<mj-accordion><mj-accordion-element><mj-accordion-title>Title</mj-accordion-title><mj-accordion-text>Text</mj-accordion-text></mj-accordion-element></mj-accordion>', '<mj-social><mj-social-element name="facebook" href="x">Share</mj-social-element></mj-social>', '<mj-navbar><mj-navbar-link href="x">Home</mj-navbar-link></mj-navbar>', '<mj-carousel><mj-carousel-image src="a"/><mj-carousel-image src="b"/></mj-carousel>']){
const source='<mjml><mj-body><mj-section><mj-column>'+body+'</mj-column></mj-section></mj-body></mjml>'
cases.push({source,html:(await compile(source)).html})
}
fs.writeFileSync('testdata/content.json',JSON.stringify(cases,null,2)+'\n')
})()
