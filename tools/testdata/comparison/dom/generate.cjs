const { createRequire } = require('node:module')
const load = (parent) => createRequire(require.resolve(parent))('htmlparser2')
const parsers = {
  7: load('posthtml-parser'),
  9: load('juice'),
  10: require('htmlparser2'),
}
const render = require('dom-serializer').default
const { once } = require('node:events')
let state = 53190213
function n(m) {
  state = (Math.imul(state, 1664525) + 1013904223) >>> 0
  return Math.floor((state * m) / 4294967296)
}
function pick(a) {
  return a[n(a.length)]
}
const names =
  'a b input option optgroup select textarea table tr td th col caption form p h1 title style script xmp SVG math svg circle path foreignObject mi desc div ABC abc BR br img meta span custom-x x:y'.split(
    ' ',
  )
const entities = [
  '&amp;',
  '&amp',
  '&lt;',
  '&quot;',
  '&copy;',
  '&copycat',
  '&apos;',
  '&amp=x',
  '&eacute;',
  '&#128;',
  '&#123',
  '&#x4a',
  '&#0;',
  '&nGg;',
  '&nope;',
]
const ascii = Array.from('><&!?; /#-=:[]\n\t"\'\rabcABC01234東京é🙂')
const noise = () =>
  Array.from({ length: 1 + n(16) }, () => pick(ascii)).join('')
const word = () =>
  pick([
    noise(),
    pick(entities),
    'text',
    '你好',
    '<% user %>',
    '{{ x }}',
    'foo-bar',
    '/test?a=2',
  ])
function fragment() {
  const name = pick(names),
    value = word()
  return pick([
    word(),
    noise(),
    '<' + name + '>',
    '</' + name + '>',
    '<' + name + '/>',
    '<' + name + ' data-x=' + value + ' A="a" a=3>',
    '<' + name + " a='" + value + "'>" + word() + '</' + name + '>',
    '<!--' + noise() + '-->',
    '<![CDATA[' + noise() + ']]>',
    '<?xml ' + word() + '?>',
    '</>',
    '<!DOCTYPE html>',
    '<svg viewbox="0"><lineargradient/></svg>',
    '<' + name + ' ' + noise() + '>',
    '<' + name + '>' + word() + '<b>hi</b></' + name + '>',
  ])
}
async function record(suite, source, version, options = {}) {
  const parser = parsers[version]
  const root = parser.parseDocument(source, options)
  const tree = []
  function walk(parent) {
    for (const child of parent.children) {
      if (child.type === 'cdata') tree.push('cdata', child.children[0].data)
      else if (child.attribs) {
        tree.push(
          'open',
          child.name,
          ...Object.entries(child.attribs).flat(),
          '',
        )
        walk(child)
        tree.push('close')
      } else tree.push(child.type, child.data)
    }
  }
  walk(root)
  const want = render(root, options)
  const o = {
    version,
    xml: !!options.xmlMode,
    decode: options.decodeEntities !== false,
    cdata: options.recognizeCDATA,
    selfClosing: options.recognizeSelfClosing,
    keepTags: options.lowerCaseTags === false,
    keepAttrs: options.lowerCaseAttributeNames === false,
    foldTags: options.lowerCaseTags === true,
    foldAttrs: options.lowerCaseAttributeNames === true,
    utf8: options.encodeEntities === 'utf8',
    emptyAttrs: options.emptyAttrs,
    slashVoid: options.selfClosingTags === true,
    expandXML: options.selfClosingTags === false,
  }
  if (
    !process.stdout.write(
      JSON.stringify({ suite, source, o, want, tree }) + '\n',
    )
  )
    await once(process.stdout, 'drain')
}
async function main() {
  for (let i = 0; i < Number(process.argv[2] || 100000); i++) {
    const v = [7, 9, 10][i % 3]
    const source = Array.from({ length: 1 + n(9) }, fragment).join('')
    const options = [
      { xmlMode: true, decodeEntities: false },
      { decodeEntities: false },
      {
        lowerCaseTags: false,
        lowerCaseAttributeNames: false,
        decodeEntities: false,
      },
      { xmlMode: true },
      {},
      { recognizeSelfClosing: true, encodeEntities: 'utf8' },
    ][n(6)]
    await record('random-' + v, source, v, options)
  }
}
if (require.main === module) main()
module.exports = record
