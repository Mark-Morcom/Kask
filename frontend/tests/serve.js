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
        window.__confirmHook = () => true
        // Make it unmistakable that this is the automated check runner, not the app.
        const notice = document.createElement('div')
        notice.textContent = 'TEST HARNESS — automated checks are driving this interface. Use the installed Thought Studio app instead.'
        notice.style.cssText = 'position:fixed;bottom:0;left:0;right:0;z-index:9999;background:#7a4a00;color:#fff;font:12px/1.6 monospace;padding:4px 12px;pointer-events:none'
        document.body.append(notice)
        window.__errors = []
        window.addEventListener('error', e => window.__errors.push(String(e.error?.stack || e.message).slice(0, 400)))
        window.addEventListener('unhandledrejection', e => window.__errors.push('rejection: ' + String(e.reason?.stack || e.reason).slice(0, 400)))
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
