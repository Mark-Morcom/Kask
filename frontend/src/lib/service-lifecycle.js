import { tick } from 'svelte'

const pending = new Set()
export function trackService(service) {
  return Object.fromEntries(Object.entries(service).map(([name, call]) => [name, (...args) => {
    const promise = Promise.resolve().then(() => call(...args))
    if (!['SaveWorkspaceSession', 'WorkspaceSession', 'SaveEnvironmentSession', 'EnvironmentSession'].includes(name)) {
      pending.add(promise)
      promise.then(() => pending.delete(promise), () => pending.delete(promise))
    }
    return promise
  }]))
}
export async function awaitServiceIdle() {
  do {
    await Promise.allSettled([...pending])
    await tick()
  } while (pending.size)
}
