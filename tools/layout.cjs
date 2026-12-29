const compile=require('mjml')
const fs=require('fs')
;(async()=>{
let cases=[]
for(const body of ['','<mj-section/>','<mj-section><mj-column/></mj-section>','<mj-wrapper gap="3px"><mj-section/><mj-section/></mj-wrapper>','<mj-section background-url="bg" full-width="full-width"><mj-column padding="2px"><mj-raw><b>X</b></mj-raw></mj-column></mj-section>','<mj-section direction="rtl" gutter="11px"><mj-group><mj-column/><mj-column/></mj-group><mj-column width="200px"/></mj-section>','<mj-hero/>','<mj-hero mode="fluid-height" background-width="300px" background-height="200px" background-url="a"/>']){
const source='<mjml><mj-body>'+body+'</mj-body></mjml>'
cases.push({source,html:(await compile(source)).html})
}
fs.writeFileSync('testdata/layout.json',JSON.stringify(cases,null,2)+'\n')
})()
