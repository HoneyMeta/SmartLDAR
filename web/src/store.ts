import { reactive } from 'vue'
import { api } from './api'
import { isEn, t } from './i18n'

export interface User {
  id: string
  org_id: string
  org_kind: 'agency' | 'enterprise'
  username: string
  name: string
  roles: string[]
  enterprises: string[]
  perms: Record<string, boolean>
  must_change_password: boolean
  ext_enabled?: boolean // the organization's extensions are on
}

export interface Field {
  name: string
  type: string
  label: string
  label_en: string
  ref?: string
  enum?: string[]
  options?: string
  required?: boolean
  readonly?: boolean
  list?: boolean
  search?: boolean
  hidden?: boolean
  help?: string
  sensitive?: boolean
  ext?: boolean // an extension field of a built-in entity
}

export interface Entity {
  name: string
  label: string
  label_en: string
  scope: string
  read_perm: string
  write_perm: string
  display: string
  fields: Field[]
  no_create?: boolean
  no_update?: boolean
  no_delete?: boolean
  archive?: boolean
  group: string
  runtime?: boolean // defined by an extension
}

export const session = reactive({
  user: null as User | null,
  entities: {} as Record<string, Entity>,
  health: null as null | { ok: boolean; version: string; ai: boolean; demo: boolean; edition?: 'open' | 'commercial' },
  // enterprise chosen in the header; '' = all enterprises in scope
  enterprise: localStorage.getItem('smartldar.enterprise') ?? '',
  enterprises: [] as { id: string; name: string }[],
})

export function can(perm: string) {
  return !!session.user?.perms?.[perm]
}

export async function loadSession() {
  const me = await api.get<{ user: User }>('/api/auth/me')
  session.user = me.user
  const m = await api.get<{ entities: Entity[] }>('/api/meta')
  if (isEn) {
    for (const e of m.entities) {
      e.label = e.label_en || e.label
      for (const f of e.fields) {
        f.label = f.label_en || f.label
        if (f.help) f.help = t(f.help)
      }
    }
  }
  session.entities = Object.fromEntries(m.entities.map((e) => [e.name, e]))
  await loadEnterprises()
}

export async function loadEnterprises() {
  const r = await api.get<{ items: any[] }>('/api/e/enterprise', { size: 500 })
  session.enterprises = r.items.map((e) => ({ id: e.id, name: e.name }))
  if (session.enterprise && !session.enterprises.some((e) => e.id === session.enterprise)) setEnterprise('')
  if (!session.enterprise && session.enterprises.length === 1) setEnterprise(session.enterprises[0].id)
}

export function setEnterprise(id: string) {
  session.enterprise = id
  localStorage.setItem('smartldar.enterprise', id)
}
