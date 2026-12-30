const compile = require('mjml')
const { BodyComponent } = require('mjml-core')
Math.random = () => 0.25
class Sample extends BodyComponent {
  static componentName = 'mj-sample'
  static endingTag = true
  render() {
    return '<span>' + this.getContent() + '</span>'
  }
}
const keys = [
  { fonts: { Ubuntu: 'font.css' } },
  { keepComments: false },
  { printerSupport: true },
  { validationLevel: 'skip' },
  { validationLevel: 'strict' },
  { validationLevel: 'soft' },
  { actualPath: '/nested/input.mjml' },
  { preprocess: true },
  { skeleton: true },
  { presets: true },
  { juicePreserveTags: { liquid: { start: '{%', end: '%}' } } },
  { juiceOptions: { preserveImportant: true } },
  {
    juiceOptions: {
      applyWidthAttributes: false,
      applyHeightAttributes: false,
      applyAttributesTableElements: false,
    },
  },
  { juiceOptions: { extraCss: 'b {color:green}' } },
  { sanitizeStyles: true },
  { allowMixedSyntax: true },
  { templateSyntax: [{ prefix: '<%', suffix: '%>' }] },
  { minifyOptions: { minifyCss: false } },
  { minifyOptions: { removeComments: true } },
  { minifyOptions: { collapseWhitespace: false } },
  { minifyOptions: { removeEmptyAttributes: false } },
  { ignoreIncludes: true },
  {
    fonts: {},
    printerSupport: true,
    keepComments: false,
    preprocess: true,
    validationLevel: 'strict',
    sanitizeStyles: true,
    allowMixedSyntax: true,
  },
]
;(async () => {
  for (const [i, settings] of keys.entries()) {
    for (const mode of ['default', 'beautify', 'minify']) {
      const { skeleton, presets, preprocess, ...options } = settings
      if (mode !== 'default') options[mode] = true
      const source =
        '<mjml><mj-head><mj-title>Case ' +
        i +
        '</mj-title><mj-style inline="inline">b {color:red !important} td {background-color:#fff;} img {width:12px; height:15px}</mj-style></mj-head><mj-body><!-- note --><mj-section><mj-column><mj-text><b>Word</b></mj-text><mj-image src="img.png"/></mj-column></mj-section>' +
        (presets ? '<mj-sample>Sample</mj-sample>' : '') +
        (settings.juicePreserveTags
          ? '<mj-raw><p {% if x %} title="{{a > b}}" {% endif %}>x</p></mj-raw>'
          : '') +
        '</mj-body></mjml>'
      const opts = { ...options }
      if (skeleton)
        opts.skeleton = ({ content }) => '<main>' + content + '</main>'
      if (preprocess) opts.preprocessors = [(s) => s.replace('Case ', 'Email ')]
      if (presets)
        opts.presets = [
          { components: [Sample], dependencies: { 'mj-body': ['mj-sample'] } },
        ]
      const result = {
        i,
        mode,
        focus: Object.keys(settings),
        source,
        options,
        preprocess,
        skeleton,
        presets,
      }
      try {
        const { html, errors } = await compile(source, opts)
        result.html = html
        result.errors = errors
      } catch (e) {
        result.error = e.message
      }
      console.log(JSON.stringify(result))
    }
  }
})()
