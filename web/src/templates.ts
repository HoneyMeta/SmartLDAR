// Report templates and unit templates: the server's lists, fetched once per page load.
import { api } from './api'
import { isEn, t } from './i18n'

let reportCache: Promise<any> | null = null
let unitCache: Promise<any> | null = null

// reportTemplates is GET /api/report-templates: items, kinds (dictionaries), can, seal.
export function reportTemplates(refresh = false): Promise<any> {
  if (!reportCache || refresh) {
    reportCache = api.get('/api/report-templates').catch((e) => {
      reportCache = null
      throw e
    })
  }
  return reportCache
}

// unitTemplates is GET /api/unit-templates: unit_types and equipment_kinds.
export function unitTemplates(): Promise<any> {
  if (!unitCache) {
    unitCache = api.get('/api/unit-templates').catch((e) => {
      unitCache = null
      throw e
    })
  }
  return unitCache
}

export const kindName = (k: any) => (k ? (isEn ? k.name_en : k.name) : '')

export function templateName(it: any, kinds: any[]): string {
  if (it.source === 'builtin') return t('通用{p0}', { p0: kindName(kinds.find((k) => k.key === it.kind)) })
  return it.name
}

export const pick = (o: any) => (isEn && o.name_en ? o.name_en : o.name)
