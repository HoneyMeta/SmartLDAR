import { numLocale } from './i18n'
import dayjs from 'dayjs'

export function fmtTime(v?: string | null, withSeconds = false) {
  if (!v) return ''
  return dayjs(v).format(withSeconds ? 'YYYY-MM-DD HH:mm:ss' : 'YYYY-MM-DD HH:mm')
}

export function fmtDate(v?: string | null) {
  if (!v) return ''
  return dayjs(v).format('YYYY-MM-DD')
}

export function fmtNum(v: unknown, digits = 3) {
  if (v === null || v === undefined || v === '') return ''
  const n = Number(v)
  if (!isFinite(n)) return String(v)
  return Number(n.toFixed(digits)).toLocaleString(numLocale, { maximumFractionDigits: digits })
}

export function fileURL(sha: string) {
  return `/api/files/${sha}`
}

export function thumbURL(sha: string, max = 480) {
  return `/api/files/${sha}/thumb?max=${max}`
}
