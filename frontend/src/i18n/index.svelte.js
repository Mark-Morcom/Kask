// Minimal dependency-free i18n. Keys live in per-locale dictionaries;
// t() is reactive — components re-render when the locale changes.
import en from './en.js'
import es from './es.js'
import fr from './fr.js'
import de from './de.js'
import af from './af.js'

export const locales = [
  { id: 'en', label: 'English' },
  { id: 'es', label: 'Español' },
  { id: 'fr', label: 'Français' },
  { id: 'de', label: 'Deutsch' },
  { id: 'af', label: 'Afrikaans' },
]

const dicts = { en, es, fr, de, af }

let locale = $state('en')

export function setLocale(l) {
  if (dicts[l]) locale = l
}
export function getLocale() { return locale }

// t('key', {name: value}) — {placeholders} interpolated.
export function t(key, vars) {
  let s = dicts[locale]?.[key] ?? en[key] ?? key
  if (vars) for (const [k, v] of Object.entries(vars)) s = s.replaceAll(`{${k}}`, String(v))
  return s
}
