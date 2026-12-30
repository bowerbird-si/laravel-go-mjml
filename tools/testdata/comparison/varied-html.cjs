// Independent generator: many random attributes per component, random CSS and HTML.
const preset = require('mjml-preset-core'),
  compile = require('mjml'),
  { once } = require('events')
const real = Math.random
let calls = 0
Math.random = () => (++calls > 500 ? real() : 0.25)
const T = {}
for (const c of preset.components)
  T[c.getTagName().slice(3)] = c.allowedAttributes || {}
let st = 0
const r = () => {
  st = (st + 0x6d2b79f5) | 0
  let t = Math.imul(st ^ (st >>> 15), 1 | st)
  t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296
}
const p = (a) => a[Math.floor(r() * a.length)],
  ch = (x) => r() < x,
  n = (a, b) => a + Math.floor(r() * (b - a + 1))
const px = () =>
    p([
      '0',
      '0px',
      '0.5px',
      '19px',
      '201px',
      '1px',
      '7px',
      '10px',
      '12.5px',
      '25px',
      '33px',
      '150px',
      '600px',
    ]),
  pc = () => p(['10%', '33.33%', '50%', '100%'])
const col = () =>
  p([
    '#000',
    '#fff',
    '#ABCDEF',
    '#a1b2c3',
    '#abcd',
    '#aabbccdd',
    'RED',
    'rgb(10%,20%,30%)',
    'hsla(1,2%,3%,.4)',
    '#aabbcc',
    'red',
    'transparent',
    'rgb(1,2,3)',
    'rgba(0, 0, 0, .5)',
    'inherit',
    '#FF0000',
    'white',
  ])
const url = () =>
  p([
    'https://e.org/a?b=1&amp;c=2',
    'http://e.org/é.png',
    '//cdn.e.org/x.jpg',
    'mailto:a@example.org',
    '#',
    '/rel path/x.png',
    'https://e.org/{{ id }}',
  ])
function val(k, t, bad) {
  if (bad)
    return p([
      '',
      'oops',
      '12',
      '-3px',
      '#12',
      '1px 2px 3px 4px 5px',
      '&quot;x&quot;',
      '50 %',
      '10em',
      '1.5',
      '+5px',
      '10px !important',
      'calc(1px + 2px)',
      '#GGG',
      'auto',
      ' 10px ',
      '10PX',
      '1e2px',
      'none',
      '--',
    ])
  if (t.startsWith('enum')) return p(t.slice(5, -1).split(','))
  if (t === 'color') return col()
  if (t === 'integer') return String(n(0, 9))
  if (t === 'boolean') return p(['true', 'false'])
  if (t.startsWith('unit')) {
    const m = /\{(\d+),(\d+)\}/.exec(t),
      u = () => (t.includes('%') && ch(0.35) ? pc() : px())
    return m ? Array.from({ length: n(+m[1], +m[2]) }, u).join(' ') : u()
  }
  if (/src|href|url/.test(k)) return url()
  if (k.includes('border') && !k.includes('radius'))
    return p(['none', '1px solid #ccc', '2px dashed red', '0', '1px solid'])
  if (k === 'font-family')
    return p(
      ['Arial, sans-serif', 'Roboto', 'Lato, Helvetica', '"Open Sans"'].map(
        (s) => s.replace(/"/g, '&quot;'),
      ),
    )
  if (k === 'font-weight') return p(['bold', '400', '700'])
  if (k === 'line-height') return p(['1', '1.5', '22px', '120%'])
  if (k === 'css-class') return p(['a', 'b c', 'a d', 'x-y'])
  if (k === 'mj-class') return p(['k1', 'k2', 'k1 k2', 'none'])
  if (/size|position/.test(k))
    return p([
      'cover',
      'contain',
      'auto',
      '100% 50%',
      'top center',
      'left',
      '50px 20px',
      'bottom right',
    ])
  return p(['v', 'Hello &amp; bye', 'é東', '0', 'a b'])
}
const over = { social: {} }
function el(t, body = '', extra = {}, max = 5) {
  const a = { ...extra },
    ks = Object.keys(T[t] || {})
  const cnt = n(0, max)
  for (let i = 0; i < cnt && ks.length; i++) {
    const k = p(ks)
    if (k in extra) continue
    a[k] = val(k, T[t][k], ch(0.03))
  }
  if (ch(0.25) && !['head', 'attributes', 'class', 'selector'].includes(t))
    a['css-class'] = val('css-class', 'string')
  if (ch(0.2)) a['mj-class'] = val('mj-class', 'string')
  return `<mj-${t}${Object.entries(a)
    .map(([k, v]) =>
      ch(0.05) && !v.includes("'") ? ` ${k}='${v}'` : ` ${k}="${v}"`,
    )
    .join(
      '',
    )}${body === null ? p([' />', '/>', `></mj-${t}>`]) : `>${ws()}${body}${ws()}</mj-${t}>`}`
}
const ws = () => p(['', '', ' ', '\n', '\n  ', '\t'])
const words = () =>
  p([
    'Hello',
    'naïve café',
    'a &amp; b',
    '&nbsp;',
    '&copy; 2026',
    'x &lt; y',
    '5 > 3',
    '{{ name }}',
    '{% if a %}yes{% endif %}',
    '東京',
    '&#8217;',
    '🎉',
    '  spaced   out ',
    'tail ',
    '&',
    '&#x1F600;',
    '&notit;',
    '&amp;amp;',
    '\u00a0x',
    'a\r\nb',
    '\"q\"',
    '&lt;b&gt;',
    '&eacute',
    'مرحبا',
    '- -- ---',
    'x\ty',
  ])
function html(d = 0) {
  let o = ''
  for (let i = 0; i < n(1, 3); i++)
    o += p([
      () => words(),
      () => words(),
      () => `<b>${words()}</b>`,
      () => '<br>',
      () => '<br/>',
      () =>
        d < 3
          ? `<p class="${p(['a', 'b', 'c d'])}" style="${p(['color:red', 'margin : 0', 'font-size:12px;;', 'COLOR:Blue; padding:1px 2px'])}">${html(d + 1)}</p>`
          : words(),
      () =>
        d < 3 ? `<div id="i${n(0, 3)}" data-k=v>${html(d + 1)}</div>` : 'x',
      () => `<a href="${url()}">${words()}</a>`,
      () => `<img src="i.png" alt='q' width=10>`,
      () => `<ul><li>${words()}<li>${words()}</ul>`,
      () => '<!-- note -->',
      () => '<!--[if mso]><i>m</i><![endif]-->',
      () =>
        ch(0.3)
          ? p([
              '<b>open',
              '</span>',
              '<p>x<p>y',
              '<i><b>m</i></b>',
              '<td>c</td>',
              '<a href=x>q',
            ])
          : words(),
      () => `<table><tr><td>${words()}</td></tr></table>`,
      () => `<pre> a\n  b </pre>`,
      () => `<h1 class=a STYLE='color:red'>${words()}</h1>`,
      () => `<h2 class="a b"><span>${words()}</span></h2>`,
      () => `<textarea> x\n y</textarea>`,
      () => `<svg viewBox="0 0 1 1"><path d="M0 0"/></svg>`,
      () => `<BR CLEAR=all>`,
      () => `<script>if(a<b){x="</b>"}</script>`,
      () => `<style>.q > p{color:red}</style>`,
      () => `<table width=1><tbody><tr><td>${words()}<td>2</table>`,
      () => `<select><option selected>${words()}<option>b</select>`,
      () => '<![CDATA[ raw & data ]]>',
      () => '<input disabled value="a>b">',
      () => `<dl><dt>${words()}<dd>${words()}</dl>`,
      () => '<%= user.name %>',
      () => '{{#if a}}<i>q</i>{{/if}}',
      () => `<span>${words()}</span> <em>${words()}</em>`,
    ])()
  return o
}
const sel = () =>
  p([
    '.a',
    '.b',
    '.c',
    'p',
    'b',
    'div',
    'a',
    'td',
    '.a div',
    '.b > p',
    '.a, .c',
    '#i1',
    'a[href]',
    '[data-k="v"]',
    'p:first-child',
    'li + li',
    '.a:hover',
    'a:not(.b)',
    '*',
    '.a *',
    'table td',
    'p.a',
    'img[width]',
    '.d::before',
    'li:nth-child(2n+1)',
    'h1',
    'h2.a > span',
    'td > *',
    'a.b.c',
    'div#i2',
    'p:last-child',
    'span:only-child',
    '[class~="d"]',
    'a[href^="https"]',
    'img[alt$=q i]',
    'b ~ i',
    'li:nth-last-child(1)',
    'P',
    '.É',
    '.a\\:b',
    'p::after',
    'a:visited',
    'div:has(p)',
    '.a,,.b',
    'td:nth-of-type(2)',
  ])
const decl = () =>
  p([
    `color:${col()}`,
    'margin:0 auto',
    'padding: 4px 2px 0',
    'font-size:14px !important',
    'background:url(x.png) no-repeat',
    'border:1px solid #CCCCCC',
    'display:none!important',
    'font-family:"Open Sans", Arial',
    'line-height:1.50',
    'width:100.0%',
    '-webkit-box-shadow:none',
    'bogus',
    'margin-top:0px',
    'background-color:#FFFFFF',
    'font-weight:bold',
    'color : RED',
    'content:"\\201C"',
    'mso-table-lspace:0pt',
    'transition:all .20s ease-in-out',
    'width:calc(100% - 10px)',
    'height:20PX',
    'margin:-5px auto 0 .5em',
    'padding-left:010px',
    'background:#FfF url("a b.png") 0 0/cover',
    'font:italic bold 12px/30px Georgia, serif',
    'color:rgb(255,0,0)',
    'color:hsl(120,100%,50%)',
    'border-radius:0px 0px 4px 4px',
    'margin:1px 1px 1px 1px',
    '--x: 1px',
    'width:var(--x)',
    'opacity:0.50',
    'font-weight:normal',
    'background-position:0% 0%',
    'color:',
    'margin:0 0 0 0;margin-left:3px',
    "filter:progid:DXImageTransform.Microsoft.gradient(startColorstr='#80000000')",
    'text-align:LEFT',
    'height:1e3px',
    "content:'a;b}c'",
  ])
const rule = () =>
  `${sel()}${p(['{', ' {', ' {\n'])}${Array.from({ length: n(0, 4) }, decl).join(p([';', '; ', ';\n']))}${p(['', ';'])}}`
const css = () =>
  Array.from({ length: n(1, 5) }, () =>
    p([
      rule,
      rule,
      rule,
      rule,
      () =>
        `@media ${p(['(max-width:480px)', 'only screen and (min-width: 600px)', 'print', 'screen, print'])} { ${rule()} ${rule()} }`,
      () => '/* c */',
      () => '@font-face{font-family:X;src:url(a.woff2) format("woff2")}',
      () => '@import url("x.css");',
      () => '@keyframes k{from{opacity:0}to{opacity:1.0}}',
      () => `@supports (display:flex){${rule()}}`,
    ])(),
  ).join(p(['', '\n', ' ']))
const leaf = () =>
  p([
    () => el('text', html()),
    () => el('text', html()),
    () => el('button', words(), ch(0.7) ? { href: url() } : {}),
    () => el('image', null, { src: url() }, 8),
    () => el('divider', null),
    () => el('spacer', null),
    () =>
      el(
        'table',
        `<tr><th>${words()}</th><td style="padding:0">${html(2)}</td></tr>`,
      ),
    () => el('raw', html(), {}, 0),
    () =>
      el(
        'social',
        Array.from({ length: n(0, 4) }, () =>
          el(
            'social-element',
            words(),
            {
              name: p([
                'facebook',
                'x',
                'github',
                'twitter-noshare',
                'linkedin',
                'custom',
                'instagram',
              ]),
            },
            6,
          ),
        ).join(ws()),
      ),
    () =>
      el(
        'navbar',
        Array.from({ length: n(1, 4) }, () =>
          el('navbar-link', words(), { href: url() }),
        ).join(ws()),
      ),
    () =>
      el(
        'accordion',
        Array.from({ length: n(1, 3) }, () =>
          el(
            'accordion-element',
            (ch(0.9) ? el('accordion-title', words()) : '') +
              (ch(0.9) ? el('accordion-text', html(1)) : ''),
          ),
        ).join(ws()),
      ),
    () =>
      el(
        'carousel',
        Array.from({ length: n(1, 4) }, () =>
          el('carousel-image', null, { src: url() }),
        ).join(ws()),
      ),
    () => '<!-- c -->',
  ])()
const column = () =>
  el('column', Array.from({ length: n(0, 4) }, leaf).join(ws()))
const section = () =>
  el(
    'section',
    Array.from({ length: n(0, 4) }, () =>
      ch(0.15)
        ? el('group', Array.from({ length: n(1, 3) }, column).join(''))
        : ch(0.05)
          ? el('raw', html(2), {}, 0)
          : column(),
    ).join(ws()),
    {},
    6,
  )
const top = () =>
  p([
    section,
    section,
    section,
    () => el('wrapper', Array.from({ length: n(1, 3) }, section).join(ws())),
    () =>
      el(
        'hero',
        Array.from({ length: n(0, 3) }, () =>
          p([
            () => el('text', html()),
            () => el('button', words()),
            () => el('image', null, { src: url() }),
          ])(),
        ).join(ws()),
        {},
        8,
      ),
    () => el('raw', html(1), {}, 0),
  ])()
function head() {
  let h = ''
  if (ch(0.6)) h += el('title', words(), {}, 0)
  if (ch(0.4)) h += el('preview', words(), {}, 0)
  if (ch(0.6))
    h += el(
      'attributes',
      (ch(0.5)
        ? el(
            'all',
            null,
            {
              [p(['padding', 'color', 'font-family', 'font-size', 'align'])]: p(
                ['5px', 'red', 'Lato, Arial', 'center'],
              ),
            },
            0,
          )
        : '') +
        Array.from({ length: n(0, 4) }, () =>
          el(
            p([
              'text',
              'section',
              'column',
              'button',
              'image',
              'social',
              'social-element',
              'navbar-link',
              'wrapper',
              'hero',
              'table',
              'divider',
            ]),
            null,
          ),
        ).join('') +
        ['k1', 'k2']
          .filter(() => ch(0.6))
          .map(
            (k) =>
              `<mj-class name="${k}" ${p(['color', 'padding', 'background-color', 'align', 'width', 'font-size'])}="${p(['red', '4px', '50%', 'left', '18px'])}"/>`,
          )
          .join(''),
      {},
      0,
    )
  for (let i = 0; i < n(0, 3); i++)
    h += ch(0.5)
      ? `<mj-style inline="inline">${css()}</mj-style>`
      : `<mj-style>${css()}</mj-style>`
  if (ch(0.3))
    h += `<mj-font name="${p(['Roboto', 'Lato', 'X'])}" href="https://f.org/?a=1&amp;b=2"/>`
  if (ch(0.2))
    h += `<mj-breakpoint width="${p(['320px', '500px', 'abc', '480', '700px'])}"/>`
  if (ch(0.25))
    h += `<mj-html-attributes><mj-selector path="${p(['.a', '.b div', 'td', 'p', '.c > *'])}"><mj-html-attribute name="${p(['data-id', 'title', 'width'])}">${p(['1', 'q &amp; r', 'é'])}</mj-html-attribute></mj-selector></mj-html-attributes>`
  if (ch(0.15))
    h += `<mj-raw>${p(['<meta name="x" content="y">', '<style>.z{color:red}</style>', '<!-- h -->'])}</mj-raw>`
  return h
}
async function main() {
  const base = +process.argv[2],
    count = +process.argv[3]
  for (let i = 0; i < count; i++) {
    calls = 0
    st = Math.imul(base + i, 2654435761) | 0
    const source = `<mjml${ch(0.2) ? ' lang="nl"' : ''}${ch(0.1) ? ' dir="rtl"' : ''}${ch(0.05) ? ' owa="desktop"' : ''}>${ch(0.85) ? `<mj-head>${head()}</mj-head>` : ''}${ws()}${el('body', Array.from({ length: n(1, 4) }, top).join(ws()), {}, 3)}</mjml>`
    const o = {
      validationLevel: p(['soft', 'soft', 'skip', 'strict']),
      actualPath: '/m.mjml',
    }
    if (ch(0.2)) o.keepComments = false
    if (ch(0.15)) o.printerSupport = true
    if (ch(0.1)) o.sanitizeStyles = true
    if (ch(0.1)) o.fonts = { Roboto: 'r.css', Lato: 'l.css' }
    if (ch(0.1)) o.juiceOptions = { preserveImportant: true }
    const mode = ['default', 'beautify', 'minify'][i % 3],
      opts = () => ({
        ...o,
        ...(o.fonts ? { fonts: { ...o.fonts } } : {}),
        [mode]: true,
      })
    let x
    try {
      const q = await compile(source, opts())
      x = { html: q.html, errors: q.errors }
    } catch (e) {
      x = { error: e.message, errors: e.errors }
    }
    x.errors = x.errors?.map(({ line, tagName, message }) => ({
      line,
      tagName,
      message,
    }))
    const out = {
      source,
      options: { ...o, [mode]: true },
      mode,
      i: base + i,
      valid: !x.error && !x.errors?.length,
      ...x,
    }
    if (!process.stdout.write(JSON.stringify(out) + '\n'))
      await once(process.stdout, 'drain')
  }
}
main()
