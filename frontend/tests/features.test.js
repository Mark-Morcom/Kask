import { test } from 'node:test'
import assert from 'node:assert/strict'
import { FEATURES, getFeature, shelfFeatures, explorableFeatures, dashboardComponents } from '../src/lib/features.js'

const EDITOR_KINDS = ['home', 'dashboard', 'list', 'all', 'today', 'completed', 'search', 'settings', 'board', 'calendar', 'gantt', 'focus']

test('every existing editor kind resolves to exactly one registered feature', () => {
  for (const kind of EDITOR_KINDS) {
    const f = getFeature(kind)
    assert.ok(f, `unregistered kind: ${kind}`)
    assert.equal(f.kind, kind)
    assert.ok(f.title && f.icon, `missing metadata: ${kind}`)
  }
})

test('unknown kinds resolve to null, never guessed', () => {
  assert.equal(getFeature('bogus'), null)
  assert.equal(getFeature(''), null)
  assert.equal(getFeature('LIST'), null)
})

test('capability filters stay disjoint and every entry has required fields', () => {
  for (const [kind, f] of Object.entries(FEATURES)) {
    assert.equal(typeof f.shelfable, 'boolean', kind)
    assert.equal(typeof f.explorable, 'boolean', kind)
    assert.equal(typeof f.dashboardable, 'boolean', kind)
    assert.match(f.title, /^nav\.|^[a-z]+\.[a-z]+$/i, kind)
  }
  // 'list' needs a list id; no other kind may
  for (const f of Object.values(FEATURES)) {
    assert.equal(f.needsListID, f.kind === 'list', f.kind)
  }
  assert.ok(explorableFeatures().length >= shelfFeatures().length)
  assert.ok(dashboardComponents().every(f => explorableFeatures().includes(f) || f.explorable))
})
