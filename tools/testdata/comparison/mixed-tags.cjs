// Independent generator: many random attributes per component, random CSS and HTML.
const preset = require('mjml-preset-core'),
  compile = require('./bounded.cjs'),
  { once } = require('events')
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
function val(k, t, bad) {
  if (bad)
    return p([
      ' ',
      '1rem',
      '2vw',
      '12PX',
      '0 0',
      '1px,2px',
      '1/2',
      'é',
      '&lt;',
      '{{ v }}',
      '12px;color:red',
      'url(x)',
      '100',
      '%',
      'px',
      '',
      'oops',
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
  if (k === 'css-class') return p(['row', 'btn is-new', 'col-6', 'B _p'])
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
const variant = process.argv[4]
const vocabulary =
  variant === 'newsletter' || variant === 'newsletter-damage'
    ? require('./newsletter-vocabulary.cjs')
    : require('./tag-vocabulary.cjs')
const { px, pc, col, url, words, html, css } = vocabulary({
  p,
  ch,
  n,
  ws,
  simple: process.argv[4] === 'simple',
})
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
                'youtube',
                'pinterest',
                'xing-noshare',
                'tumblr',
                'web',
                'snapchat',
                'vimeo',
                'medium',
                'soundcloud',
                'dribbble',
                'google',
                'pinterest-noshare',
                'X',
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
    h += `<mj-html-attributes><mj-selector path="${p(['.row', '.btn a', 'a', 'img', '.col-6 td', 'table tr:first-child', '.nope'])}"><mj-html-attribute name="${p(['aria-label', 'data-x', 'class', 'style', 'id'])}">${p(['1', 'q &amp; r', 'é'])}</mj-html-attribute></mj-selector></mj-html-attributes>`
  if (ch(0.15))
    h += `<mj-raw>${p(['<meta name="color-scheme" content="light dark">', '<style>:root{color-scheme:light dark}</style>', '<!--[if mso]><xml><o:OfficeDocumentSettings><o:PixelsPerInch>96</o:PixelsPerInch></o:OfficeDocumentSettings></xml><![endif]-->', '<script>var a = 1 < 2</script>', '<link rel="icon" href="f.ico">', '{{ head }}'])}</mj-raw>`
  return h
}
async function main() {
  const base = +process.argv[2],
    count = +process.argv[3]
  for (let i = 0; i < count; i++) {
    st = Math.imul(base + i, 2654435761) | 0
    let source = `<mjml${ch(0.2) ? ' lang="pt-BR"' : ''}${ch(0.1) ? ' dir="rtl"' : ''}${ch(0.05) ? ' owa="desktop"' : ''}>${ch(0.85) ? `<mj-head>${head()}</mj-head>` : ''}${ws()}${el('body', Array.from({ length: n(1, 4) }, top).join(ws()), {}, 3)}</mjml>`
    let k =
      variant === 'damage' || variant === 'newsletter-damage' ? n(1, 4) : 0
    while (k--) {
      const c = source,
        L = c.length,
        a = n(0, L - 1),
        b = Math.min(L, a + n(1, 12)),
        g = /<[^>]*>/g
      const T = [...c.matchAll(g)]
      const t = T.length ? T[Math.floor(r() * T.length)] : null
      source = p([
        () => c.slice(0, a) + c.slice(b),
        () => c.slice(0, b) + c.slice(a),
        () =>
          c.slice(0, a) +
          p([
            '<',
            '>',
            '/',
            '"',
            "'",
            '=',
            '&',
            ';',
            '}',
            '{',
            '<!--',
            '-->',
            ' ',
            '\n',
            '</',
            '/>',
            '\0',
            '<mj-text>',
            '</mj-column>',
            '<mj-raw>',
            '<b>',
            ']]>',
            '{{',
            '}}',
          ]) +
          c.slice(a),
        () => (t ? c.slice(0, t.index) + c.slice(t.index + t[0].length) : c),
        () => (t ? c.slice(0, t.index) + t[0] + c.slice(t.index) : c),
        () =>
          t
            ? c.slice(0, t.index) +
              t[0].toUpperCase() +
              c.slice(t.index + t[0].length)
            : c,
        () => {
          const u = T[Math.floor(r() * T.length)]
          if (!t || !u || t.index >= u.index) return c
          return (
            c.slice(0, t.index) +
            u[0] +
            c.slice(t.index + t[0].length, u.index) +
            t[0] +
            c.slice(u.index + u[0].length)
          )
        },
        () => (ch(0.2) ? c.slice(0, a) : c),
      ])()
    }
    const o = {
      validationLevel: p(['soft', 'soft', 'skip', 'strict']),
      actualPath: '/m.mjml',
    }
    if (ch(0.2)) o.keepComments = false
    if (ch(0.15)) o.printerSupport = true
    if (ch(0.1)) o.sanitizeStyles = true
    if (ch(0.1)) o.fonts = { Roboto: 'r.css', Lato: 'l.css' }
    if (ch(0.1))
      o.juiceOptions = p([
        { preserveImportant: true },
        { applyWidthAttributes: true },
        { removeStyleTags: false },
        { insertPreservedExtraCss: false },
      ])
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
