// Pick a reproducible UTF-16 position in the source, then damage a delimiter,
// a run of text or a complete markup boundary. Each case has its own seed.
module.exports = function damage(source, index) {
  let state = Math.imul(index + 935711, 2654435761)
  function draw(size) {
    state = (Math.imul(state, 1664525) + 1013904223) >>> 0
    return Math.floor((state / 4294967296) * size)
  }
  const fragments = [
    '<',
    '>',
    '</',
    '/>',
    '"',
    "'",
    '<!--',
    '-->',
    '<![CDATA[',
    ']]>',
    '\0',
    '\r\n',
    '/',
    '=',
    '{{',
    '}}',
    '&amp;',
  ]
  const count = 1 + draw(6)
  for (let i = 0; i < count; i++) {
    const original = source
    const pos = draw(source.length)
    const end = pos + 1 + draw(8)
    const left = source.slice(0, pos),
      right = source.slice(pos)
    const chunk = source.slice(pos, end)
    const fragment = fragments[draw(fragments.length)]
    switch (draw(6)) {
      case 0:
        source = left + source.slice(end)
        break
      case 1:
        source = left + chunk + right
        break
      case 2:
        source = left + fragment + right
        break
      case 3:
        source = left + fragment + source.slice(end)
        break
      case 4:
        source = left + right.replace(/[<>="'/]/, fragment)
        break
      case 5:
        source = left + right.replace(/<[^>]*>/, (m) => m.toUpperCase())
        break
    }
    if (source === original) source = left + fragment + right
  }
  return source.toWellFormed()
}
