// Regenerate with node formatting.cjs > ../../../testdata/formatting.json.
const compile = require('./bounded.cjs')
const sources = [
  '<m><mj-body><mj-raw><SCRIPT TYPE="TEXT/TEMPLATE"></mj-raw',
  '<ml><mj-body><mj-group inner-border=1c"><mj-carousel-image>',
  '<mjml><mj-body><mj-raw><mj-raw></mj-raw></mj-button><mj-button ',
  '<mjml><mj-body><mj-accordion-text><svg><path d="M0,-1t.5 3.14159265t0.0001 -.25h1e-7H0.0001T1e1 3.14159265"/></mj-accordion-text>',
  '<l><mj-body><mj-raw><style><!--</style></mj-raw>',
  '<l><mj-body><mj-text><svg fill="rgb(12 4 6)"></mj-text>',
  '<m><mj-body><mj-table><svg transform=rotate(4g)></mj-table>',
  '<m><mj-body><mj-raw><svg flood-color="rgb(2 4 5)"></mj-raw>',
  '<ml><mj-body><mj-raw><svg transform=translate(1x)"></mj-raw>',
  '<s><mj-body><mj-accordion-text><svg>&iexcl;</mj-accordion-text>',
  '<l><mj-body><mj-table><svg transform="translate(1x)"/></mj-table>',
  '<m><mj-body><mj-raw><svg><l style="i:non!"fil-rule="ev"/></mj-raw>',
  '<mjml><mj-body><mj-raw><svg><path d="M2 0 1 1 5" transform=")"></mj-raw>',
  '<s><mj-body><mj-table><svg id="p1"><foreignObject><e href="#p1"/></mj-table>',
  '<ml><mj-body><mj-accordion-text><svg><path d="m0,2L ,+4,5,2,0,5"/></mj-accordion-text>',
  '<mjml><mj-body><mj-raw><svg><path d=" M -3,-3L1.,0 z 2412 12V0L  1.5 0 0 1 1aN"/></mj-raw>',
  '<mjml><mj-body><mj-accordion-text><svg transform="translate(10px 5px)"/></mj-accordion-text>',
  '<mjml><mj-head><mj-style inline="inline">[data-ogsc]{}*{width:lab(29% 20);</mj-style></mj-head><mj-body><mj-raw><svg></mj-raw>',
  '<t><mj-body><mj-raw><svg><!----</mj-raw',
  '<m><mj-body><mj-text><svg visibility="hidden"></mj-text>',
  '<l><mj-body><mj-hero background-color=""background-url=c>',
  '<j><mj-body><mj-text><svg style="display:none"></mj-text>',
  '<l><mj-body><mj-text><svg style="display:none"></mj-text>',
  '<m><mj-body><mj-raw><svg flood-color="rgb(1 3 6)"></mj-raw>',
  '<l><mj-body><mj-table><svg color="rgb(2 34 56)"></mj-table>',
  '<m><mj-body><mj-raw>m</mj-carousel-image><mj-carousel-image ',
  '<l><mj-head><mj-font name></mj-head><mj-body><mj-navbar-link>',
  '<ml><mj-body><mj-text><svg transform="rotate(4eg)"/></mj-text>',
  '<ml><mj-body><mj-table><svg transform="rotate(45g)"></mj-table>',
  '<ml><mj-body><mj-column></mj-column><p><mj-table><p><table></p><e>',
  '<o><mj-body><mj-raw><svg onclick=a("><radialGradient id="d"></mj-raw>',
  '<j><mj-head><mj-html-attributes><mj-selector path==><t></mj-head><mj-body>',
  '<mjml><mj-body><mj-text><svg><path d="m1e2, 1s67-0,0,0 LL H2,2"/></mj-text>',
  '<l><mj-body><mj-accordion-text><svg style="display:none"></mj-accordion-text>',
  '<mj-ates><mj-body><mj-accordion-text><svg onclick="a()"><path d="M-0,5,-0.0005.5 z0,00.5t.5" id="Layer_1"></mj-accordion-text>',
  '<jt><mj-body><mj-social-element text-decoration=He;e" color="{{or}}">os</mj-social-element>',
  '<mjml><mj-head><mj-style inline="inline">@supports{}*:not(.q){paght:(a)a}</mj-style></mj-head><mj-body><mj-text><svg></mj-text>',
  '<mjml><mj-body><mj-text><svg>&Amp;&spades;&euro;</svg></mj-text>',
  '<mjml><mj-head><mj-style>:A|*/**/A{e:o}</mj-style></mj-head><mj-body>',
  '<l><mj-body><mj-section background-position-x="{{}}"background-url="ht">',
  '<mjml><mj-body><mj-raw><svg><marker id="m"><script>a()</script></marker><mask id="m"><switch><path id="p" d="M1 1L2 2"/></switch></mask></svg></mj-raw>',
  '<mjml><mj-body><mj-raw><svg><foreignObject style="filter:blur(0px)"><div style="filter:blur(0px)">x</div></foreignObject></svg></mj-raw>',
  '<m><mj-body width=".66"><mj-hero padding="320px">',
  '<m><mj-head><mj-font></mj-head><mj-body><mj-table>',
  '<l><mj-body><mj-carousel><mj-carousel-image src>',
  '<l><mj-head><mj-section background-url></mj-head><mj-body>',
  '<mjml><mj-body><mj-raw><svg><path transform="skewX(0)" d="M0 .25A12 4 30 1 1 .5 12"/></svg></mj-raw>',
  '<mjml><mj-body><mj-text><svg><style>path:not(.st0){fill:red}</style></svg></mj-text>',
  '<mjml><mj-body><mj-raw><svg style="display:-webkit-box;display:flex"><path d="M0 0L1 2"/></svg></mj-raw>',
  '<mjml><mj-body><mj-raw><svg style="fill:none!important"><path fill="none" d="M0 0h24v24H0z"/></svg></mj-raw>',
  '<mjml><mj-head><mj-style inline="inline">:first-child{color:var(--a, var(--b, var(--brand,#fff)}</mj-style></mj-head><mj-body>',
  '<mjml><mj-body><mj-text><svg><path d="M1 0L2 &.3"/></svg></mj-text>',
  '</p>',
]
async function main() {
  const cases = []
  for (const source of sources) {
    const options = {
      actualPath: '/m.mjml',
      keepComments: false,
      sanitizeStyles: true,
    }
    const outputs = {}
    for (const mode of ['default', 'beautify', 'minify']) {
      try {
        const { html } = await compile(source, { ...options, [mode]: true })
        outputs[mode] = { html }
      } catch (e) {
        outputs[mode] = { error: e.message }
      }
    }
    cases.push({ source, options, outputs })
  }
  console.log(JSON.stringify(cases, null, 2))
}
main()
