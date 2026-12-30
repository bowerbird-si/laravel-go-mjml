// Adapted from SVGO 4.1.0 _collections and removeUnknownsAndDefaults (MIT).
import path from 'node:path'
const c = await import(path.resolve(process.argv[2], 'plugins/_collections.js'))
const names = [
  'elems',
  'elemsGroups',
  'attrsGroups',
  'attrsGroupsDefaults',
  'attrsGroupsDeprecated',
  'inheritableAttrs',
  'presentationNonInheritableGroupAttrs',
  'editorNamespaces',
  'referencesProps',
  'colorsProps',
  'textElems',
]
console.log(
  JSON.stringify(Object.fromEntries(names.map((k) => [k, c[k]])), (k, v) =>
    v instanceof Set ? [...v] : v,
  ),
)
