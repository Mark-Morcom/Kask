import test from 'node:test'
import assert from 'node:assert/strict'
import { newEditor, parseEditorSession, closeEditor, moveEditor, duplicateContext, hasEditorDraft } from '../src/lib/editor-state.js'
import { shellSnapshot } from '../src/lib/shell-state.js'

function session(editors = [newEditor('calendar')]) {
  return { version: 2, sidebar: { visible: false, width: 300 }, editors, activeId: editors[0]?.id ?? null, closed: [] }
}

test('v1 migrates to one stable editor without copying resource data', () => {
  const restored = parseEditorSession(JSON.stringify(shellSnapshot('list', 42, 'planned', false, 300)))
  assert.equal(restored.version, 2)
  assert.equal(restored.editors[0].id, 'main-editor')
  assert.equal(restored.editors[0].listID, 42)
  assert.equal(restored.activeId, 'main-editor')
})

test('independent instances round trip with their own contexts', () => {
  const first = newEditor('calendar')
  const second = newEditor('calendar')
  first.context.calendar = { mode: 'week', cursor: '2026-12-01' }
  second.context.calendar = { mode: 'month', cursor: '2027-02-01' }
  const state = session([first, second])
  assert.notEqual(first.id, second.id)
  assert.deepEqual(parseEditorSession(JSON.stringify(state)), state)
})

test('close chooses a predictable neighbour and permits an empty workspace', () => {
  const editors = [newEditor('home'), newEditor('calendar'), newEditor('board')]
  const closed = closeEditor(editors, editors[1].id, [], editors[1].id)
  assert.equal(closed.activeId, editors[2].id)
  assert.equal(closed.closed[0].id, editors[1].id)
  assert.equal(editors.length, 3)
  const background = closeEditor(editors, editors[0].id, [], editors[2].id)
  assert.equal(background.activeId, editors[0].id)
  const empty = closeEditor([editors[0]], editors[0].id, [], editors[0].id)
  assert.equal(empty.activeId, null)
  assert.deepEqual(parseEditorSession(JSON.stringify({ ...session([]), closed: empty.closed })).editors, [])
})

test('recently closed descriptors are bounded and retain unfinished input', () => {
  const editor = newEditor('home')
  editor.context.home = { capture: 'Remember this' }
  const result = closeEditor([editor], editor.id, Array.from({ length: 10 }, () => newEditor('calendar')), editor.id)
  assert.equal(result.closed.length, 10)
  assert.equal(result.closed[0].context.home.capture, 'Remember this')
  assert.equal(hasEditorDraft(result.closed[0].context), true)
})

test('reordering is immutable and bounded', () => {
  const editors = [newEditor('home'), newEditor('calendar'), newEditor('board')]
  assert.deepEqual(moveEditor(editors, editors[1].id, -1).map(e => e.id), [editors[1].id, editors[0].id, editors[2].id])
  assert.equal(moveEditor(editors, editors[0].id, -1), editors)
  assert.equal(moveEditor(editors, 'missing', 1), editors)
})

test('another instance copies view position, not pending submissions', () => {
  const original = { calendar: { mode: 'week', cursor: '2026-12-01', newTitle: 'Pending', addingDay: '2026-12-01' }, home: { capture: 'Original only' }, inspector: { dirty: true }, board: { columnDrafts: { 1: 'Name' } } }
  const clone = duplicateContext(original)
  assert.equal(clone.calendar.mode, 'week')
  assert.equal(clone.calendar.newTitle, '')
  assert.equal(clone.inspector, null)
  assert.equal(hasEditorDraft(clone), false)
  assert.equal(original.calendar.newTitle, 'Pending')
  clone.calendar.mode = 'agenda'
  assert.equal(original.calendar.mode, 'week')
})

test('invalid sessions are rejected while unknown tools remain recoverable descriptors', () => {
  const state = session()
  for (const mutate of [
    s => s.version = 99,
    s => s.activeId = 'missing',
    s => s.closed.push(s.editors[0]),
    s => s.editors[0].context = [],
    s => s.editors[0].groupId = 'split',
    s => s.editors[0].listID = -1,
    s => s.editors = Array.from({ length: 65 }, () => newEditor('home')),
  ]) {
    const copy = structuredClone(state)
    mutate(copy)
    assert.throws(() => parseEditorSession(JSON.stringify(copy)))
  }
  state.editors[0].kind = 'future-tool'
  state.editors[0].context = { futureValue: 'preserve me' }
  assert.deepEqual(parseEditorSession(JSON.stringify(state)), state)
})
