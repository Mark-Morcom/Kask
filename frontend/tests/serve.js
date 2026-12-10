import { createServer } from 'vite'
import { fileURLToPath } from 'node:url'

const root = fileURLToPath(new URL('../', import.meta.url))
const mock = fileURLToPath(new URL('./mock-api.js', import.meta.url))
const server = await createServer({
  root,
  resolve: { alias: [
    { find: /^\.\.?\/lib\/api\.js$/, replacement: mock },
    { find: /^\.\/api\.js$/, replacement: mock },
    { find: /.*\/bindings\/thoughtcompass\/taskservice\.js$/, replacement: mock },
  ] },
  plugins: [{
    name: 'foundation-browser-checks',
    transformIndexHtml() {
      return [{ tag: 'script', attrs: { type: 'module' }, children: `
        import { runChecks } from '/tests/browser-checks.js'
        window.confirm = () => true
        if (!new URLSearchParams(location.search).has('restore-check')) {
          window.foundationResults = await runChecks()
          console.table(window.foundationResults)
        }
      `, injectTo: 'body' }]
    },
  }],
  server: { host: '127.0.0.1', port: 5174, strictPort: true },
})
await server.listen()
server.printUrls()
