// Theme: 'light' | 'dark'. First load follows the OS preference; the user's
// explicit choice is persisted in localStorage.
const KEY = 'thoughtcompass-theme'

export function currentTheme() {
  const stored = localStorage.getItem(KEY)
  if (stored === 'dark' || stored === 'light') return stored
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export function applyTheme(t) {
  document.documentElement.dataset.theme = t
  // Native window frame follows the theme (best effort; service exists after startup).
  import('../../bindings/thoughtcompass/taskservice.js').then(m => m.SetThemeMode(t === 'dark')).catch(() => {})
}

export function toggleTheme() {
  const next = currentTheme() === 'dark' ? 'light' : 'dark'
  localStorage.setItem(KEY, next)
  applyTheme(next)
  return next
}

export function initTheme() {
  applyTheme(currentTheme())
  // If the user has never chosen explicitly, follow the OS live.
  window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', e => {
    if (!localStorage.getItem(KEY)) applyTheme(e.matches ? 'dark' : 'light')
  })
}
