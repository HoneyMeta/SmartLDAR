// The menu: modules (groups) of pages, filtered by permission. The side menu, the module
// switcher in the top bar, the workbench tiles, the breadcrumbs and Ctrl+K all read it.
import { markRaw, type Component } from 'vue'
import { Files, Aim, Tools, Checked, DataAnalysis, MagicStick, Setting, Grid } from '@element-plus/icons-vue'
import { session, can } from '@/store'
import { t } from '@/i18n'

export interface NavItem {
  path: string
  title: string
  desc?: string
}
export interface NavGroup {
  key: string
  title: string
  desc: string
  icon: Component
  items: NavItem[]
}

// One line under each page title.
const ENTITY_DESC: Record<string, string> = {
  enterprise: '受检企业的基本信息、排污许可和联系人',
  site: '企业下的厂区',
  unit: '工艺装置；执行标准和核算行业按装置设置',
  area: '装置内的区域划分',
  floor: '区域内的楼层和平台',
  material: '物料及其介质状态，决定泄漏认定浓度',
  equipment: '泵、压缩机、换热器等设备',
  pipeline: '工艺管线',
  point: '全部受控密封点，含可达性和豁免认定',
  no_medium_period: '密封点不接触工艺介质的时段，核算时扣除',
  point_change: '密封点新增、拆除和属性变更的记录',
  detect_task: '检测计划下按群组分派的任务',
  detection: '现场检测记录，按点、按次留存',
  instrument: '检测仪器台账和检定有效期',
  calibration_gas: '标准气钢瓶、浓度和有效期',
  response_factor: '各物料对仪器的响应因子',
  instrument_check: '零点、示值误差和漂移核查记录',
  background_record: '检测前的环境本底值',
  weather_record: '检测时的气象条件',
  emission_run: '每次排放核算的结果，留档可追溯',
}

function ent(name: string, title?: string): NavItem | null {
  const e = session.entities[name]
  return e ? { path: `/e/${name}`, title: title ?? e.label, desc: ENTITY_DESC[name] ? t(ENTITY_DESC[name]) : undefined } : null
}
const clean = (xs: (NavItem | null | false | undefined)[]) => xs.filter(Boolean) as NavItem[]

export function navGroups(): NavGroup[] {
  const groups: NavGroup[] = [
    {
      key: 'ledger', title: t('台账与标点'), desc: t('装置和密封点台账，群组拍照与标点'), icon: markRaw(Files),
      items: clean([ent('enterprise', t('企业')), ent('site'), ent('unit'), ent('area'), ent('floor'), ent('material'), ent('equipment'), ent('pipeline'),
        can('ledger.read') && { path: '/groups', title: t('群组与标点'), desc: t('按群组拍照，在照片上标出每个密封点') }, ent('point'), ent('no_medium_period'), ent('point_change')]),
    },
    {
      key: 'detect', title: t('检测'), desc: t('检测计划、任务和检测记录'), icon: markRaw(Aim),
      items: clean([can('detect.read') && { path: '/plans', title: t('检测计划'), desc: t('按周期下达检测计划，分派到群组和检测员') }, ent('detect_task'), ent('detection')]),
    },
    {
      key: 'repair', title: t('维修'), desc: t('泄漏修复、复测和延迟修复'), icon: markRaw(Tools),
      items: clean([can('detect.read') && { path: '/repairs', title: t('维修任务'), desc: t('发现泄漏即生成维修任务，按修复时限跟踪到复测合格') },
        can('detect.read') && { path: '/leaks', title: t('泄漏分析'), desc: t('各类密封点的泄漏率、反复泄漏的点、修复是否按期') }]),
    },
    {
      key: 'qc', title: t('质控'), desc: t('仪器检查、标气、本底和气象记录'), icon: markRaw(Checked),
      items: clean([can('qc.write') && { path: '/qc', title: t('仪器检查与本底'), desc: t('检测前的仪器检查、漂移核查和环境本底') }, ent('instrument'), ent('calibration_gas'), ent('response_factor'),
        ent('instrument_check'), ent('background_record'), ent('weather_record')]),
    },
    {
      key: 'account', title: t('核算与报告'), desc: t('合规自查、排放核算、报告与导出'), icon: markRaw(DataAnalysis),
      items: clean([can('detect.read') && { path: '/selfcheck', title: t('合规自查'), desc: t('按明示规则检查检测数据是否完整、可信') }, can('emission.run') && { path: '/emission', title: t('排放核算'), desc: t('用相关方程法和平均排放系数法核算年度排放量') },
        can('emission.run') && { path: '/estimate', title: t('排放量试算'), desc: t('没有台账也能算：填各类密封点的数量，估出一年的排放量和环保税范围') },
        ent('emission_run', t('核算记录')), can('ledger.read') && { path: '/reports', title: t('报告与导出'), desc: t('检测报告、年度 LDAR 报告、台账和记录导出') }]),
    },
    {
      key: 'ai', title: 'AI', desc: t('数字员工、AI 待批和法规知识库'), icon: markRaw(MagicStick),
      items: clean([(can('ai.use') || can('ai.approve')) && { path: '/ai/drafts', title: t('AI 待批'), desc: t('AI 提交的草稿，逐条审批后才生效') }, can('ai.use') && { path: '/ai/workers', title: t('数字员工'), desc: t('各岗位的 AI 助手及其工作量') },
        { path: '/ai/kb', title: t('法规知识库'), desc: t('国家和地方 LDAR 标准条文，可检索、可引用') }]),
    },
    {
      // runtime entities, custom reports, and (system admins) the change sets
      key: 'ext', title: t('扩展'), desc: t('自定义实体和报表，二开变更集'), icon: markRaw(Grid),
      items: clean([...Object.values(session.entities).filter((e) => e.group === 'ext').map((e) => ent(e.name)),
        !!session.user?.ext_enabled && { path: '/ext/reports', title: t('自定义报表'), desc: t('经变更集发布的自定义报表') }, can('admin.settings') && { path: '/ext', title: t('二开变更集'), desc: t('字段、实体和报表的变更，试运行、批准后发布') }]),
    },
    {
      key: 'system', title: t('系统'), desc: t('账号、审计、标准包、报告模板和设置'), icon: markRaw(Setting),
      items: clean([can('admin.users') && { path: '/admin/users', title: t('账号与角色'), desc: t('账号、角色、数据范围和手机终端') }, can('admin.audit') && { path: '/admin/audit', title: t('审计日志'), desc: t('所有写操作的哈希链日志，可以校验') },
        can('ledger.read') && { path: '/packs', title: t('标准与模板包'), desc: t('叠加在国家标准之上的地方标准和行业模板') }, (can('admin.settings') || can('report.make')) && { path: '/admin/templates', title: t('报告模板'), desc: t('检测报告、维修工单等 Word 模板') },
        can('admin.settings') && { path: '/admin/settings', title: t('系统设置'), desc: t('本单位设置、AI 网关、参数库和报告资质章') }]),
    },
  ]
  return groups.filter((g) => g.items.length)
}

// The menu entry a route belongs to: detail pages count as their list page.
export function navPathOf(path: string): string {
  if (path.startsWith('/groups/')) return '/groups'
  if (path.startsWith('/repairs/')) return '/repairs'
  if (path.startsWith('/tasks/')) return '/plans'
  if (path.startsWith('/ext/reports')) return '/ext/reports'
  return path
}

export function findNav(path: string, groups = navGroups()): { group: NavGroup; item: NavItem } | null {
  const p = navPathOf(path)
  for (const g of groups) {
    const item = g.items.find((it) => it.path === p)
    if (item) return { group: g, item }
  }
  return null
}

export interface Crumb {
  label: string
  to?: string
}

export function crumbsOf(path: string, pageTitle: string, groups = navGroups()): Crumb[] {
  if (path === '/') return [{ label: t('工作台') }]
  const hit = findNav(path, groups)
  if (!hit) return [{ label: pageTitle || path }]
  const out: Crumb[] = [{ label: hit.group.title, to: hit.group.items[0].path }, { label: hit.item.title, to: hit.item.path }]
  if (navPathOf(path) !== path) out.push({ label: pageTitle && pageTitle !== hit.item.title ? pageTitle : t('详情') })
  return out
}
