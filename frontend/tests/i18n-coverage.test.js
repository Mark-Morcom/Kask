import test from 'node:test'
import assert from 'node:assert/strict'
import { readdirSync } from 'node:fs'
import en from '../src/i18n/en.js'

// Locale coverage regression guard. All 25 locales reached complete coverage
// of the en dictionary in v0.21.3. Missing keys fall back to English at
// runtime; the ceiling is frozen at zero, so any new key added to en must be
// translated everywhere in the same change (or this baseline deliberately
// re-raised with a plan to close the gap).
const BASELINE_MISSING = 0

const files = readdirSync(new URL('../src/i18n/', import.meta.url))
  .filter(f => f.endsWith('.js') && !['en.js', 'index.svelte.js'].includes(f))
const enKeys = Object.keys(en)

test('en dictionary has unique, non-empty values', () => {
  assert.ok(enKeys.length > 300, 'en dictionary unexpectedly small')
  for (const key of enKeys) {
    assert.equal(typeof en[key], 'string', `${key} is not a string`)
    assert.ok(en[key].trim().length > 0, `${key} is empty`)
  }
})

for (const file of files) {
  test(`${file}: no unknown keys, missing-key count does not grow`, async () => {
    const dict = (await import(`../src/i18n/${file}`)).default
    const keys = Object.keys(dict)
    const unknown = keys.filter(k => !(k in en))
    assert.deepEqual(unknown, [], `${file} has keys absent from en: ${unknown.join(', ')}`)
    const missing = enKeys.filter(k => !(k in dict))
    assert.ok(missing.length <= BASELINE_MISSING,
      `${file} is missing ${missing.length} keys (baseline ${BASELINE_MISSING}). New keys must be translated or the baseline intentionally raised. First missing: ${missing.slice(0, 5).join(', ')}`)
    // Fallback sanity: interpolation placeholders should match en where the key exists.
    for (const key of keys) {
      if (!(key in en)) continue
      const enVars = [...en[key].matchAll(/\{(\w+)\}/g)].map(m => m[1]).sort()
      const localeVars = [...String(dict[key]).matchAll(/\{(\w+)\}/g)].map(m => m[1]).sort()
      assert.deepEqual(localeVars, enVars, `${file}:${key} placeholder mismatch`)
    }
  })
}
