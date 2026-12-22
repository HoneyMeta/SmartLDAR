import en from './locales/en'

// Chinese is the source language: t() takes the Chinese text itself as the key and returns it,
// or its English translation when English is chosen. Placeholders look like {p0} or {name}.
// Switching the language reloads the page, so module-level labels are evaluated once.
export type Locale = 'zh' | 'en'

const KEY = 'smartldar.locale'
export const locale: Locale = localStorage.getItem(KEY) === 'en' ? 'en' : 'zh'
export const isEn = locale === 'en'
document.documentElement.lang = isEn ? 'en' : 'zh-CN'

const missing = new Set<string>()

export function t(zh: string, params?: Record<string, unknown>): string {
  let s = zh
  if (isEn) {
    const hit = en[zh]
    if (hit !== undefined) s = hit
    else if (import.meta.env.DEV && !missing.has(zh)) {
      missing.add(zh)
      console.warn('[i18n] missing:', zh)
    }
  }
  if (params) s = s.replace(/\{(\w+)\}/g, (m, k) => (k in params ? String(params[k] ?? '') : m))
  return s
}

export function setLocale(l: Locale) {
  if (l === locale) return
  localStorage.setItem(KEY, l)
  location.reload()
}

// Number and date formatting follow the language.
export const numLocale = isEn ? 'en-US' : 'zh-CN'

// Punctuation that differs between the languages.
export const listSep = isEn ? ', ' : '、'
export const colon = isEn ? ': ' : '：'
export const paren = (v: unknown) => (isEn ? ` (${v})` : `（${v}）`)

// Server messages: an exact match, or a known prefix ending in a colon ("扩展号重复：001HV").
const prefixes = isEn ? Object.keys(en).filter((k) => k.endsWith('：')).sort((a, b) => b.length - a.length) : []
export function tMsg(msg: string): string {
  if (!isEn) return msg
  if (en[msg] !== undefined) return en[msg]
  const p = prefixes.find((k) => msg.startsWith(k))
  return p ? en[p] + msg.slice(p.length) : msg
}
