// Minimal dependency-free i18n. Keys live in per-locale dictionaries;
// t() is reactive — components re-render when the locale changes.
import en from './en.js'
import es from './es.js'
import fr from './fr.js'
import de from './de.js'
import af from './af.js'
import it from './it.js'
import pt from './pt.js'
import nl from './nl.js'
import sv from './sv.js'
import nb from './nb.js'
import da from './da.js'
import fi from './fi.js'
import pl from './pl.js'
import cs from './cs.js'
import sk from './sk.js'
import hu from './hu.js'
import ro from './ro.js'
import bg from './bg.js'
import el from './el.js'
import tr from './tr.js'
import uk from './uk.js'
import ru from './ru.js'
import ar from './ar.js'
import zh from './zh.js'
import ja from './ja.js'

export const locales = [
  { id: 'en', label: 'English' },
  { id: 'af', label: 'Afrikaans' },
  { id: 'ar', label: 'العربية' },
  { id: 'bg', label: 'Български' },
  { id: 'cs', label: 'Čeština' },
  { id: 'da', label: 'Dansk' },
  { id: 'de', label: 'Deutsch' },
  { id: 'el', label: 'Ελληνικά' },
  { id: 'es', label: 'Español' },
  { id: 'fi', label: 'Suomi' },
  { id: 'fr', label: 'Français' },
  { id: 'hu', label: 'Magyar' },
  { id: 'it', label: 'Italiano' },
  { id: 'ja', label: '日本語' },
  { id: 'nb', label: 'Norsk bokmål' },
  { id: 'nl', label: 'Nederlands' },
  { id: 'pl', label: 'Polski' },
  { id: 'pt', label: 'Português' },
  { id: 'ro', label: 'Română' },
  { id: 'ru', label: 'Русский' },
  { id: 'sk', label: 'Slovenčina' },
  { id: 'sv', label: 'Svenska' },
  { id: 'tr', label: 'Türkçe' },
  { id: 'uk', label: 'Українська' },
  { id: 'zh', label: '简体中文' },
]

const dicts = { en, es, fr, de, af, it, pt, nl, sv, nb, da, fi, pl, cs, sk, hu, ro, bg, el, tr, uk, ru, ar, zh, ja }

let locale = $state('en')

export function setLocale(l) {
  if (dicts[l]) locale = l
}
export function getLocale() { return locale }

export function t(key, vars) {
  let s = dicts[locale]?.[key] ?? en[key] ?? key
  if (vars) for (const [k, v] of Object.entries(vars)) s = s.replaceAll(`{${k}}`, v)
  return s
}
