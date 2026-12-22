// Runtime extensions and AI customization (docs/design-ai-customization.md): shared labels.
import { t } from './i18n'
import { session } from './store'

export const extStatusNames: Record<string, string> = {
  draft: '草稿', trial_passed: '试运行通过', approved: '已批准', published: '已发布', rolled_back: '已回滚', discarded: '已放弃',
}
export const extStatusType = (s: string) =>
  s === 'published' ? 'success' : s === 'approved' || s === 'trial_passed' ? 'primary' : s === 'draft' ? 'warning' : 'info'

export const opNames: Record<string, string> = {
  add_field: '新增字段', update_field: '修改字段', remove_field: '停用字段',
  add_entity: '新增实体', update_entity: '修改实体', remove_entity: '停用实体',
  add_rule: '新增规则', update_rule: '修改规则', remove_rule: '停用规则',
  add_report: '新增报表', update_report: '修改报表', remove_report: '停用报表',
  add_skill: '开放技能', remove_skill: '关闭技能',
}

export const fieldTypeNames: Record<string, string> = {
  text: '文本', longtext: '长文本', int: '整数', num: '数值', bool: '是/否', date: '日期', enum: '枚举', ref: '引用',
}

export const ruleLevelNames: Record<string, string> = { warn: '提醒', block: '拦截' }

export const trialKindNames: Record<string, string> = { test: '测试', entity: '实体', field: '字段', rule: '规则', report: '报表', skill: '技能' }

export interface ExtOp {
  op: string
  entity?: string
  name?: string
  field?: { name: string; type: string; label: string; label_en?: string; enum?: string[]; ref?: string; required?: boolean; list?: boolean; search?: boolean; help?: string }
  entity_def?: { name: string; label: string; label_en?: string; read_perm: string; write_perm: string; fields?: any[] }
  rule?: { name: string; when: string; level: string; message: string }
  report?: { name: string; title: string; title_en?: string; from: string; [k: string]: any }
  skill?: { name: string; report: string }
}

export interface ExtProblem { code: string; where: string; field?: string; message: string }

export interface ExtTest { create: string; values?: Record<string, any>; expect: { warning?: string; blocked?: string; invalid?: boolean } }

export interface ChangeSet {
  id: string
  title: string
  request: string
  source: 'human' | 'ai'
  ops: ExtOp[]
  tests: ExtTest[]
  content_hash: string
  base_generation: number
  status: string
  trial: { ok: boolean; generation: number; version: string; problems: ExtProblem[]; items: TrialItem[] } | null
  trial_valid: boolean
  trial_at: string | null
  ticks: number[]
  created_by: string
  created_at: string
  approved_by?: string
  approved_at?: string
  published_by?: string
  published_at?: string
  rolled_back_by?: string
  rolled_back_at?: string
  problems: ExtProblem[]
  need_ticks: number[]
  notes: string[]
}

export interface TrialItem { kind: string; name: string; ok: boolean; code?: string; rows?: number; ms: number; message?: string }

export interface ReportColumn { key: string; label: string; kind: 'group' | 'measure'; type: string }

export interface ReportResult {
  name: string
  title: string
  title_en?: string
  columns: ReportColumn[]
  rows: Record<string, any>[]
  truncated: boolean
  note: string
  ms: number
}

export interface TrialResult {
  ok: boolean
  generation: number
  version: string
  problems: ExtProblem[]
  items: TrialItem[]
  previews?: Record<string, ReportResult>
  changeset?: ChangeSet
}

// entityLabel names an entity of the catalog, or gives the name back.
export function entityLabel(name?: string) {
  if (!name) return ''
  return session.entities[name]?.label ?? name
}

// opTarget is the one-line subject of an operation.
export function opTarget(o: ExtOp) {
  switch (o.op) {
    case 'add_field':
    case 'update_field':
      return `${entityLabel(o.entity)} · ${o.field?.label ?? ''}（${o.field?.name ?? ''}）`
    case 'add_entity':
    case 'update_entity':
      return `${o.entity_def?.label ?? ''}（${o.entity_def?.name ?? ''}）`
    case 'add_rule':
    case 'update_rule':
      return `${entityLabel(o.entity)} · ${o.rule?.name ?? ''}`
    case 'add_report':
    case 'update_report':
      return `${o.report?.title ?? ''}（${o.report?.name ?? ''}）`
    case 'add_skill':
      return `${o.skill?.name ?? ''} → ${o.skill?.report ?? ''}`
    case 'remove_field':
    case 'remove_rule':
      return `${entityLabel(o.entity)} · ${o.name ?? ''}`
    default:
      return o.name ?? ''
  }
}

// tickReason says why an operation must be ticked on its own before approval.
export function tickReason(o: ExtOp) {
  if (o.op === 'add_field') return t('新建必填字段：已有记录不受影响，新建和修改记录时必须填写')
  if (o.op === 'add_rule') return t('拦截规则：触发时拒绝保存')
  if (o.op === 'add_skill') return t('开放技能：所有有 AI 权限的人和外部 MCP 客户端都能调用')
  return ''
}

// opNotes are the reviewer's notes on a change set (the server sends the same in Chinese).
export function opNotes(ops: ExtOp[]) {
  const out: string[] = []
  for (const o of ops) {
    if (o.op === 'add_entity' && o.entity_def)
      out.push(t('新实体 {p0} 的读权限是 {p1}：委托企业的门户用户（client 角色）也有这个权限，能看到本企业的这类记录。', { p0: o.entity_def.label, p1: o.entity_def.read_perm }))
    if (o.op === 'add_skill' && o.skill) out.push(t('技能 {p0} 会出现在本单位所有有 AI 权限的用户的助手和外部 MCP 客户端里。', { p0: o.skill.name }))
    if (o.op === 'add_field' && o.field?.required)
      out.push(t('必填字段 {p0}：之后新建{p1}都要填它；已有记录在修改到该字段时才校验。', { p0: o.field.label, p1: entityLabel(o.entity) }))
  }
  return out
}

// cellText formats a report cell; an empty group is "unspecified".
export function cellText(c: ReportColumn, v: any) {
  if (v === null || v === undefined || v === '') return c.kind === 'group' ? t('未指定') : '—'
  if (typeof v === 'number') return Number.isInteger(v) ? v.toLocaleString() : v.toLocaleString(undefined, { maximumFractionDigits: 2 })
  if (typeof v === 'boolean') return v ? t('是') : t('否')
  return String(v)
}
