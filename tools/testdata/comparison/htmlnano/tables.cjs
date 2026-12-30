// Extract data tables from the pinned htmlnano distribution.
const fs = require('node:fs')
const path = require('node:path')
const { Module } = require('node:module')
const dir = path.join(path.dirname(require.resolve('htmlnano')), '_modules')
const tables = {}
for (const [file, names] of Object.entries({
  normalizeAttributeValues: [
    'caseInsensitiveAttributes',
    'invalidValueDefault',
  ],
  collapseAttributeWhitespace: [
    'attributesWithLists',
    'attributesWithSingleValue',
  ],
  collapseBooleanAttributes: ['htmlBooleanAttributes'],
  removeEmptyAttributes: ['safeToRemoveAttrs'],
})) {
  const filename = path.join(dir, file + '.js')
  const mod = new Module(filename)
  mod.filename = filename
  mod.paths = Module._nodeModulePaths(dir)
  mod._compile(
    fs.readFileSync(filename, 'utf8') +
      '\nmodule.exports={' +
      names.join(',') +
      '}',
    filename,
  )
  Object.assign(tables, mod.exports)
}
const svg = path.join(
  path.dirname(require.resolve('svgo')),
  '../plugins/_collections.js',
)
const { colorsNames, colorsShortNames, elems, attrsGroups } = require(svg)
const svgAttrs = [
  ...elems.svg.attrs,
  ...[...elems.svg.attrsGroups].flatMap((k) => [...attrsGroups[k]]),
]
Object.assign(tables, { colorsNames, colorsShortNames, svgAttrs })
console.log(
  JSON.stringify(
    tables,
    (_, x) =>
      x instanceof Set ? [...x] : x instanceof Map ? Object.fromEntries(x) : x,
    2,
  ),
)
