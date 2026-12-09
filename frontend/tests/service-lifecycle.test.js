import test from 'node:test'
import assert from 'node:assert/strict'
import { trackService, awaitServiceIdle } from '../src/lib/service-lifecycle.js'

const deferred = () => { let resolve; const promise = new Promise(done => resolve = done); return { promise, resolve } }

test('navigation waits for in-flight service work and chained refresh', async () => {
  const write = deferred()
  const read = deferred()
  const service = trackService({ Write: () => write.promise, Read: () => read.promise })
  const work = service.Write().then(() => service.Read())
  let idle = false
  const waiting = awaitServiceIdle().then(() => idle = true)
  await Promise.resolve()
  assert.equal(idle, false)
  write.resolve()
  await Promise.resolve()
  assert.equal(idle, false)
  read.resolve()
  await Promise.all([work, waiting])
  assert.equal(idle, true)
})

test('failed calls retain rejection semantics without permanently blocking navigation', async () => {
  const service = trackService({ Write: () => Promise.reject(new Error('save failed')) })
  await assert.rejects(service.Write(), /save failed/)
  await awaitServiceIdle()
})

test('session writes do not deadlock editor deactivation', async () => {
  const save = deferred()
  const service = trackService({ SaveWorkspaceSession: () => save.promise, SaveEnvironmentSession: () => save.promise })
  const work = Promise.all([service.SaveWorkspaceSession(), service.SaveEnvironmentSession('personal', '{}', 0)])
  await awaitServiceIdle()
  save.resolve()
  await work
})
