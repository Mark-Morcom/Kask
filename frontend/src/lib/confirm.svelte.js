// Promise-based in-app confirmation, replacing window.confirm (which blocks
// automation, cannot be styled, and clashes with the calm design language).
// One question at a time; a newer question supersedes and cancels the old.
// Test hook: window.__confirmHook, when set, answers without showing the
// dialog — the browser harness uses it exactly like the old confirm stub.
export const confirmState = $state({ message: '', open: false })
let resolvePending = null

export function askConfirm(message) {
  if (typeof window !== 'undefined' && typeof window.__confirmHook === 'function') {
    return Promise.resolve(Boolean(window.__confirmHook(message)))
  }
  if (resolvePending) resolvePending(false)
  confirmState.message = message
  confirmState.open = true
  return new Promise(resolve => { resolvePending = resolve })
}

export function answerConfirm(answer) {
  if (!confirmState.open) return
  confirmState.open = false
  confirmState.message = ''
  const resolve = resolvePending
  resolvePending = null
  if (resolve) resolve(answer)
}
