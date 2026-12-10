import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import en from '../src/i18n/en.js'

// Static guard: every literal tr('key') referenced in components must exist in
// the en dictionary. Dynamic keys (tr('nav.' + kind)) are out of scope here.
function* walk(dir) {
  for (const name of readdirSync(dir)) {
    const path = join(dir, name)
    if (statSync(path).isDirectory()) yield* walk(path)
    else if (/\.(svelte|js)$/.test(path)) yield path
  }
}

const srcRoot = fileURLToPath(new URL('../src/', import.meta.url))
const referenced = new Map() // key -> first file using it
for (const path of walk(srcRoot)) {
  if (path.includes('i18n/')) continue
  const source = readFileSync(path, 'utf8')
  for (const match of source.matchAll(/\btr\(\s*'([^']+)'\s*[,)]/g)) {
    if (!referenced.has(match[1])) referenced.set(match[1], path)
  }
}

test('every literal i18n key referenced in components exists in en.js', () => {
  assert.ok(referenced.size > 100, `suspiciously few keys found (${referenced.size})`)
  const missing = [...referenced.entries()].filter(([key]) => !(key in en))
  assert.deepEqual(missing.map(([key, file]) => `${key} (${file.split('/').pop()})`), [])
})

test('en.js keys are all referenced or intentionally dynamic', () => {
  // Informational safety net: keys never referenced statically are expected
  // for dynamic families (nav.*, dash.*, home.* shared with Focus/Guided).
  // This test only flags keys that look orphaned typos: no static reference
  // AND no dynamic-family prefix.
  const dynamicFamilies = /^(nav|dash|home|guided|exp|assist|gantt|cal|board|capacity)\./
  const orphans = Object.keys(en).filter(key => !referenced.has(key) && !dynamicFamilies.test(key))
  if (orphans.length) console.log(`note: ${orphans.length} en keys have no static reference: ${orphans.slice(0, 10).join(', ')}`)
})
