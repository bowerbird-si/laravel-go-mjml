// One primary declared attribute per source. Reproducible at arbitrary offsets.
const preset = require('mjml-preset-core'),
  compile = require('mjml')
const fs = require('fs'),
  os = require('os'),
  path = require('path'),
  { once } = require('events')
const attrs = preset.components.flatMap((c) =>
  Object.entries(c.allowedAttributes || {}).map(([k, t]) => [
    c.getTagName().slice(3),
    k,
    t,
  ]),
)
const seed = 5412026
const partials = {
  'body.mjml': '<mj-text>Partial</mj-text>',
  'extra.css': '.box b{color:#345;}',
  'extra.html': '<p>Merci &amp; gracias</p>',
}
const styles = [
  '.box b {color:#123456 !important; padding: 2px 3px;}',
  '@media only screen and (max-width:480px) { .box { display:none !important; } } .box b {color: red;}',
  '.box:hover {color:blue} .box [data-k="v"]{font-weight:bold; -webkit-text-size-adjust:none}',
  '.box b { color:red; margin:0 2px } b {color:blue!important; font-size:12px}',
  '@supports (display:grid) { @media (min-width:320px) { .box b{display:grid} } } b{line-height:1.5}',
  '.box b {bogus; padding: 4px; color: green;}',
  'b {font-family: Arial, sans-serif; border: 1px solid #fff;}',
  '.box b:first-child {text-decoration:underline;}',
]
function generate(i) {
  let state = seed + i
  function pick(values) {
    state = (Math.imul(state, 1664525) + 1013904223) >>> 0
    return values[Math.floor((state / 4294967296) * values.length)]
  }
  const [tag, key, type] = attrs[i % attrs.length],
    round = Math.floor(i / attrs.length),
    bad = round % 5 === 4
  function value() {
    if (bad && type !== 'string') return 'invalid'
    if (type.startsWith('enum')) return pick(type.slice(5, -1).split(','))
    if (type === 'color') return pick(['#abc', 'red', 'transparent', '#123456'])
    if (type === 'integer') return pick(['0', '2', '12'])
    if (type === 'boolean') return pick(['false', 'true'])
    if (type.startsWith('unit'))
      return pick([
        '0',
        '12px',
        '2.5px',
        ...(type.includes('%') ? ['40%'] : []),
        ...(type.includes('auto') ? ['auto'] : []),
        ...(type.includes('em') ? ['-1em'] : []),
        ...(type.includes('{') ? ['4px 8px'] : []),
      ])
    if (key === 'name' && tag === 'social-element')
      return pick(['github', 'x', 'facebook'])
    if (key === 'name' && tag === 'font') return 'Mono'
    if (key === 'inline') return 'inline'
    if (key === 'mode' && tag === 'hero') return 'fluid-height'
    if (key === 'hamburger') return 'hamburger'
    if (key.includes('src') || key.includes('href') || key.includes('url'))
      return 'https://example.org/a'
    if (key.includes('border')) return '1px solid red'
    if (key === 'font-family') return 'Mono'
    return pick(['value', 'Sample', '0', ''])
  }
  const attr = value()
  const el = (name, a = {}, text = '') => {
    if (name === tag) a[key] = attr
    return (
      '<mj-' +
      name +
      Object.entries(a)
        .map(([k, v]) => ' ' + k + '="' + v + '"')
        .join('') +
      '>' +
      text +
      '</mj-' +
      name +
      '>'
    )
  }
  const raw = (s) => el('raw', {}, s)
  const texts = [
    'Café &amp; 東京',
    'Hi {{user}} [[date]]',
    '<b data-k="v">Hello</b>',
    '<b>unclosed',
    '<p>A</div>B',
    '<i>open <b>bold</i>',
  ]
  const content = texts[i % 17 === 0 ? 3 + (i % 3) : i % 3]
  const note = '<!--[if mso]><span>Outlook</span><![endif]-->'
  const sep = round % 6 === 1 ? raw('<!-- part -->') : ''
  const parent =
    {
      'accordion-element': 'accordion',
      'accordion-title': 'accordion',
      'accordion-text': 'accordion',
      'social-element': 'social',
      'navbar-link': 'navbar',
      'carousel-image': 'carousel',
    }[tag] || tag
  const repeated = (fn) => [0, 1].map(fn).join(parent === 'carousel' ? '' : sep)
  const make = {
    accordion: () =>
      el(
        'accordion',
        {},
        repeated((j) =>
          el(
            'accordion-element',
            {},
            el('accordion-title', {}, 'Title ' + j) +
              sep +
              el('accordion-text', {}, 'Text ' + j),
          ),
        ),
      ),
    social: () =>
      el(
        'social',
        {},
        repeated((j) =>
          el(
            'social-element',
            { name: j ? 'github' : 'x', href: 'https://example.org' },
            'Item ' + j,
          ),
        ),
      ),
    navbar: () =>
      el(
        'navbar',
        {},
        repeated((j) => el('navbar-link', { href: '/page' + j }, 'Link ' + j)),
      ),
    carousel: () =>
      el(
        'carousel',
        {},
        repeated((j) => el('carousel-image', { src: 'item' + j + '.png' })),
      ),
    text: () =>
      el('text', { 'css-class': 'box', 'mj-class': 'theme' }, content),
    button: () => el('button', { href: 'https://example.org' }, 'Open'),
    image: () => el('image', { src: 'img.png' }),
    divider: () => el('divider'),
    spacer: () => el('spacer'),
    table: () => el('table', {}, '<tr><td>12</td></tr>'),
    raw: () => raw(content),
  }
  const leaf = make[parent] ? parent : 'text'
  let inner = make[leaf]()
  if (i % 13 === 0) inner += raw(note)
  const include = i % 23 === 0
  if (include)
    inner +=
      '<mj-include path="body.mjml"/><mj-include type="html" path="extra.html"/><mj-include type="css" path="extra.css"/>'
  if (bad && type === 'string') inner += '<mj-unknown/>'
  const col = el('column', {}, inner)
  const hero =
    tag === 'hero' ||
    (make[parent] && round % 4 === 2) ||
    (tag === 'wrapper' && round % 2 === 1)
  const group = tag === 'group' || (!hero && round % 7 === 1)
  let body = hero
    ? el('hero', { height: '240px' }, inner)
    : el(
        'section',
        {},
        (group ? el('group', {}, col + sep + el('column')) : col) + sep,
      )
  if (tag === 'wrapper' || round % 6 === 3) body = el('wrapper', {}, sep + body)
  const defs =
    round % 8 === 0
      ? preset.components.map((c) => '<' + c.getTagName() + '/>').join('')
      : ''
  let head =
    el('title', {}, 'Case ' + i) +
    el(
      'attributes',
      {},
      defs +
        el('all', { 'font-size': '13px' }) +
        el('text', { color: '#123456' }) +
        el('class', { name: 'theme', color: '#abc' }),
    )
  if (tag === 'breakpoint' || i % 19 === 0)
    head += el('breakpoint', { width: '500px' })
  if (tag === 'font' || i % 29 === 0)
    head += el('font', { name: 'Mono', href: 'font.css' })
  if (tag === 'style' || i % 11 === 0)
    head += el(
      'style',
      i % 3 ? { inline: 'inline' } : {},
      styles[Math.floor(i / 11) % styles.length],
    )
  if (i % 31 === 0)
    head += el(
      'html-attributes',
      {},
      el(
        'selector',
        { path: '.box div' },
        el('html-attribute', { name: 'data-x' }, 'Hello'),
      ),
    )
  if (i % 7 === 0) head += el('preview', {}, 'Prêt')
  if (i % 37 === 0) head += raw('<meta name="sample" content="ok">')
  const start =
    i % 43 === 0 ? el('raw', { position: 'file-start' }, '<!-- file -->') : ''
  if (i >= 100000) body = raw(note) + body
  const source =
    '<mjml>' +
    start +
    el('head', {}, head) +
    el('body', {}, '<!-- comment -->' + body) +
    '</mjml>'
  const options = {
    keepComments: i % 8 !== 0,
    printerSupport: i % 9 === 0,
    validationLevel: ['soft', 'strict', 'skip'][round % 3],
    actualPath: '/message.mjml',
  }
  if (i % 17 === 1) options.fonts = { Ubuntu: 'custom.css' }
  if (i % 29 === 3) options.fonts = {}
  if (i % 11 === 0 && i % 2 === 0)
    options.juiceOptions = { preserveImportant: true }
  if (i % 13 === 2) options.sanitizeStyles = true
  if (i % 17 === 3) options.allowMixedSyntax = true
  if (i % 23 === 4) options.templateSyntax = [{ prefix: '{{', suffix: '}}' }]
  if (include) options.ignoreIncludes = i % 2 === 0
  return {
    source,
    options,
    focus: [tag, key, attr],
    preprocess: i % 41 === 0,
    ...(include && !options.ignoreIncludes ? { partials } : {}),
  }
}
module.exports = { generate, attrs }
Math.random = () => 0.25
if (require.main === module)
  (async () => {
    const root = fs.mkdtempSync(path.join(os.tmpdir(), 'mjml-replay-'))
    try {
      for (const [name, value] of Object.entries(partials))
        fs.writeFileSync(path.join(root, name), value)
      const start = Number(process.argv[2] || 0),
        count = Number(process.argv[3] || 100394)
      for (let i = start; i < start + count; i++) {
        const c = generate(i),
          opts = { ...c.options }
        // The compiler adds mj-font entries to the options object. Keep each
        // invocation independent and record the original input, not its mutations.
        const fresh = () => opts.fonts ? { ...opts, fonts: { ...opts.fonts } } : { ...opts }
        if (c.partials) opts.filePath = root
        if (c.preprocess)
          opts.preprocessors = [(s) => s.replace('Case ', 'Email ')]
        let valid
        if (opts.validationLevel === 'skip') {
          try {
            valid =
              (await compile(c.source, { ...fresh(), validationLevel: 'soft' }))
                .errors.length === 0
          } catch {
            valid = false
          }
        }
        for (const mode of ['default', 'beautify', 'minify']) {
          const options = { ...fresh(), [mode]: true }
          let r
          try {
            const { html, errors } = await compile(c.source, options)
            r = { html, errors }
          } catch (e) {
            r = { error: e.message, errors: e.errors }
          }
          if (mode === 'default' && valid === undefined)
            valid = !r.error && !r.errors?.length
          const errors = r.errors?.map(({ line, tagName, message }) => ({
            line,
            tagName,
            message,
          }))
          const out = {
            ...c,
            i,
            valid,
            mode,
            options: { ...c.options, [mode]: true },
            ...r,
            errors,
          }
          if (!process.stdout.write(JSON.stringify(out) + '\n'))
            await once(process.stdout, 'drain')
        }
      }
    } finally {
      fs.rmSync(root, { recursive: true, force: true })
    }
  })()
