// Keep the reference compiler in a worker and enforce a per-document deadline.
const { Worker, isMainThread, parentPort } = require('node:worker_threads')
if (isMainThread) {
  const worker = new Worker(__filename)
  worker.unref()
  module.exports = (source, options) =>
    new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        console.error('Reference timeout', JSON.stringify({ source, options }))
        process.exit(1)
      }, 10000)
      worker.once('message', ({ result, error }) => {
        clearTimeout(timer)
        worker.unref()
        if (error) reject(error)
        else resolve(result)
      })
      worker.ref()
      worker.postMessage({ source, options })
    })
} else {
  const compile = require('mjml')
  const random = Math.random
  let calls
  Math.random = () => (++calls > 500 ? random() : 0.25)
  parentPort.on('message', async ({ source, options }) => {
    calls = 0
    try {
      const { html, errors } = await compile(source, options)
      parentPort.postMessage({ result: { html, errors } })
    } catch ({ message, errors }) {
      parentPort.postMessage({ error: { message, errors } })
    }
  })
}
