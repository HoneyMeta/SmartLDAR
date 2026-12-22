<template>
  <div class="page wb">
    <!-- greeting, today's summary and quick actions -->
    <section class="hero sl-enter">
      <div class="hero-text">
        <div class="hello">{{ t('{p0}，{p1}', { p0: greeting, p1: session.user?.name ?? '' }) }}</div>
        <div class="date">{{ today }}<template v-if="entName"> · {{ entName }}</template></div>
        <p class="sum" :class="{ calm: !urgent }">
          <el-icon><WarningFilled v-if="urgent" /><CircleCheckFilled v-else /></el-icon>
          <span>{{ summary }}</span>
        </p>
        <div class="acts">
          <el-button v-if="can('detect.read')" type="primary" :icon="Aim" @click="router.push('/plans')">{{ t('检测计划') }}</el-button>
          <el-button v-if="can('ledger.read')" :icon="Picture" @click="router.push('/groups')">{{ t('群组与标点') }}</el-button>
          <el-button v-if="can('emission.run')" :icon="DataAnalysis" @click="router.push('/emission')">{{ t('排放核算') }}</el-button>
          <button v-if="can('ai.use')" class="ask" type="button" @click="askAssistant()"><span class="spk" />{{ t('问 AI') }}</button>
        </div>
      </div>
      <HexScene class="hero-art" :leaks="pulse?.repairs_overdue ? 2 : 1" />
    </section>

    <!-- key figures -->
    <section v-if="d" class="kpis">
      <Kpi :label="t('本期检测进度')" :icon="Aim" to="/plans" :value="period?.total ? pct(period.done, period.total) : '—'" :progress="period?.total ? period.done / period.total : undefined"
        :sub="period?.total ? t('已检 {p0} / {p1} 个密封点 · {p2} 个计划', { p0: n(period.done), p1: n(period.total), p2: period.plans }) : t('当前没有进行中的检测计划')" />
      <Kpi :label="t('{p0} 年泄漏率', { p0: d.year })" :icon="Odometer" to="/e/detection" :value="d.leak_rate_year ? (d.leak_rate_year * 100).toFixed(2) : '—'" :unit="d.leak_rate_year ? '%' : ''"
        :sub="t('发现泄漏 {p0} 个 / 检测 {p1} 点次', { p0: n(d.leaks_year), p1: n(d.detections_year) })" />
      <Kpi :label="t('待修复')" :icon="Tools" to="/repairs" :value="n(d.repairs_open)" :tone="d.repairs_overdue > 0 ? 'bad' : d.repairs_open > 0 ? 'warn' : 'ok'">
        <template #sub>
          <span v-if="d.repairs_overdue > 0" class="bad-t"><el-icon><WarningFilled /></el-icon> {{ t('超期 {p0}', { p0: n(d.repairs_overdue) }) }}</span>
          <span v-else>{{ t('没有超期') }}</span>
          <span> · {{ t('延迟修复待批 {p0}', { p0: n(d.delays_pending) }) }}</span>
        </template>
      </Kpi>
      <Kpi :label="t('{p0} 年排放量', { p0: d.year })" :icon="DataAnalysis" to="/emission" :value="emission.value" :unit="emission.unit" :sub="emission.sub" />
    </section>

    <section v-if="d" class="stats">
      <div><span>{{ t('受控密封点') }}</span><b class="sl-num">{{ n(d.points) }}</b><small>{{ t('不可达 {p0}', { p0: n(d.inaccessible) }) }}</small></div>
      <div><span>{{ t('群组 / 装置') }}</span><b class="sl-num">{{ n(d.groups) }} / {{ n(d.units) }}</b><small>{{ t('{p0} 家企业', { p0: n(d.enterprises) }) }}</small></div>
      <div><span>{{ t('{p0} 年检测点次', { p0: d.year }) }}</span><b class="sl-num">{{ n(d.detections_year) }}</b><small>{{ t('本月 {p0}', { p0: n(d.detections_month) }) }}</small></div>
      <div><span>{{ t('未完成检测任务') }}</span><b class="sl-num" :class="{ warn: d.tasks_overdue > 0 }">{{ n(d.tasks_open) }}</b><small>{{ t('逾期 {p0}', { p0: n(d.tasks_overdue) }) }}</small></div>
    </section>

    <h3 class="sec-t">{{ t('模块') }}</h3>
    <ModuleTiles />

    <section v-if="d" class="row2">
      <div class="card todo">
        <h3>{{ t('待办') }}<span class="cnt sl-num" v-if="todos.length">{{ todos.length }}</span></h3>
        <div class="tds">
          <router-link v-for="it in todos" :key="it.key" class="td" :class="it.tone" :to="it.to">
            <span class="dot" /><span class="tl">{{ it.text }}</span><b class="sl-num">{{ n(it.n) }}</b><el-icon class="go"><ArrowRight /></el-icon>
          </router-link>
        </div>
        <div v-if="!todos.length" class="none"><el-icon><CircleCheckFilled /></el-icon>{{ t('没有待办，保持得很好。') }}</div>
      </div>
      <div class="card"><BarChart :title="t('每月检测点次')" :subtitle="t('去年 1 月至今，不含作废记录')" :x="months" :y="monthly.map((m) => m.detections)" :x-label="t('月份')" :y-label="t('检测点次')" :unit="t(' 点次')" /></div>
      <div class="card"><BarChart :title="t('每月发现泄漏')" :subtitle="t('不含复测')" :x="months" :y="monthly.map((m) => m.leaks)" :x-label="t('月份')" :y-label="t('泄漏点数')" :unit="t(' 个')" /></div>
    </section>

    <section v-if="d" class="row3">
      <div class="card">
        <div class="ch"><h3>{{ t('修复时限最近的维修任务') }}</h3><span class="spacer" /><router-link to="/repairs" class="small">{{ t('全部') }}</router-link></div>
        <el-table :data="d.repairs_due" size="small" @row-click="(r: any) => router.push('/repairs/' + r.id)" :empty-text="t('没有待修复的泄漏点')" class="clickable">
          <el-table-column :label="t('密封点')" min-width="190"><template #default="{ row }"><span class="mono small">{{ row.point_code }}</span></template></el-table-column>
          <el-table-column :label="t('状态')" width="100"><template #default="{ row }">{{ label(row.status) }}</template></el-table-column>
          <el-table-column :label="t('修复时限')" width="150">
            <template #default="{ row }"><span :class="{ leak: new Date(row.repair_due) < new Date() }" class="mono small">{{ fmtTime(row.repair_due) }}</span></template>
          </el-table-column>
        </el-table>
      </div>
      <div class="card"><BarChart :title="t('密封点类型')" :subtitle="t('受控且未移除')" horizontal :x="d.by_component.map((c: any) => label(c.component))" :y="d.by_component.map((c: any) => c.count)" :x-label="t('类型')" :y-label="t('数量')" :unit="t(' 个')" :height="280" /></div>
      <div v-if="can('admin.audit')" class="card feed">
        <div class="ch"><h3>{{ t('近期动态') }}</h3><span class="spacer" /><router-link to="/admin/audit" class="small">{{ t('审计日志') }}</router-link></div>
        <div v-for="a in feed" :key="a.seq" class="fi">
          <span class="fd" :class="a.tone" />
          <div class="fx"><div>{{ a.text }}</div><div class="small muted">{{ a.user || t('系统') }} · {{ fmtTime(a.at) }}</div></div>
        </div>
        <div v-if="!feed.length" class="none muted small">{{ t('还没有动态') }}</div>
      </div>
    </section>
    <el-empty v-if="!d && !loading" :description="t('暂无数据')" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { WarningFilled, CircleCheckFilled, Aim, Picture, DataAnalysis, Odometer, Tools, ArrowRight } from '@element-plus/icons-vue'
import BarChart from '@/components/BarChart.vue'
import Kpi from '@/components/Kpi.vue'
import HexScene from '@/components/HexScene.vue'
import ModuleTiles from '@/layout/ModuleTiles.vue'
import { shell } from '@/layout/shell'
import { api } from '@/api'
import { session, can } from '@/store'
import { askAssistant } from '@/assistant'
import { label } from '@/labels'
import { fmtTime } from '@/format'
import { t, numLocale, isEn } from '@/i18n'

const router = useRouter()
const d = ref<any>(null)
const loading = ref(true)
const feedRaw = ref<any[]>([])
const pulse = computed(() => shell.pulse)
const period = computed(() => pulse.value?.period)
const n = (v: unknown) => Number(v ?? 0).toLocaleString(numLocale)
const pct = (a: number, b: number) => (b ? Math.floor((a / b) * 1000) / 10 + '%' : '—')
const entName = computed(() => session.enterprises.find((e) => e.id === session.enterprise)?.name ?? '')

const now = new Date()
const greeting = (() => {
  const h = now.getHours()
  return h < 11 ? t('上午好') : h < 13 ? t('中午好') : h < 18 ? t('下午好') : t('晚上好')
})()
const today = now.toLocaleDateString(numLocale, { year: 'numeric', month: 'long', day: 'numeric', weekday: 'long' })

const urgent = computed(() => (d.value?.repairs_overdue ?? 0) + (d.value?.tasks_overdue ?? 0) > 0)
const summary = computed(() => {
  if (!d.value) return t('正在加载…')
  if (!urgent.value) return t('没有超期的维修和逾期的检测任务。')
  return t('有 {p0} 个超期维修、{p1} 个逾期检测任务需要处理。', { p0: d.value.repairs_overdue, p1: d.value.tasks_overdue })
})

const emission = computed(() => {
  const e = d.value?.emission_year
  if (!e) return { value: '—', unit: '', sub: t('今年还没有核算记录') }
  const kg = Number(e.kg)
  const big = kg >= 1000
  return {
    value: (big ? kg / 1000 : kg).toLocaleString(numLocale, { maximumFractionDigits: big ? 2 : 1 }),
    unit: big ? 't' : 'kg',
    sub: t('{p0} 家企业的最新核算 · {p1}', { p0: e.enterprises, p1: fmtTime(e.as_of).slice(0, 10) }),
  }
})

interface Todo { key: string; text: string; n: number; to: string; tone: 'bad' | 'warn' | 'info' | 'ai' }
const todos = computed<Todo[]>(() => {
  const x = d.value ?? {}
  const p = pulse.value ?? ({} as any)
  const all: Todo[] = [
    { key: 'ro', text: t('超期未修复的泄漏点'), n: x.repairs_overdue, to: '/repairs', tone: 'bad' },
    { key: 'ce', text: t('检定已过期的仪器'), n: p.calibration_expired, to: '/e/instrument', tone: 'bad' },
    { key: 'rs', text: t('3 天内到修复时限'), n: p.repairs_due_soon, to: '/repairs', tone: 'warn' },
    { key: 'to', text: t('逾期的检测任务'), n: x.tasks_overdue, to: '/e/detect_task', tone: 'warn' },
    { key: 'cd', text: t('30 天内检定到期的仪器'), n: p.calibration_due, to: '/e/instrument', tone: 'warn' },
    { key: 'gx', text: t('30 天内过期的标气'), n: p.gas_expiring, to: '/e/calibration_gas', tone: 'warn' },
    { key: 'dp', text: t('待审批的延迟修复'), n: x.delays_pending, to: '/repairs', tone: 'info' },
    { key: 'ai', text: t('待批的 AI 草稿'), n: p.ai_drafts ?? x.ai_drafts, to: '/ai/drafts', tone: 'ai' },
    { key: 'dv', text: t('超过 24 小时未同步的终端'), n: p.devices_stale, to: '/admin/users', tone: 'info' },
  ]
  return all.filter((it) => Number(it.n) > 0)
})

// Recent activity from the audit log, in words.
const ACTIONS: Record<string, string> = {
  'detect detection': '完成一次检测',
  'void detection': '作废检测记录',
  'open repair': '发现泄漏，生成维修任务',
  'action repair': '记录维修措施',
  'close repair': '泄漏修复完成',
  'delay_request repair': '申请延迟修复',
  'delay_review repair': '审批延迟修复',
  'create detect_plan': '新建检测计划',
  'update detect_task': '更新检测任务',
  'run emission_run': '运行排放核算',
  'create point_group': '新建群组',
  'photo point_group': '上传群组照片',
  'marking point_group': '保存标点',
  'import ledger': '导入台账',
  'update point': '修改密封点',
  'override point': '调整密封点认定',
  'check instrument_check': '仪器检查',
  'create background_record': '记录环境本底',
  'register device': '注册终端',
  'revoke device': '停用终端',
  'suggest ai_draft': 'AI 提交草稿',
  'approve ai_draft': '批准 AI 草稿',
  'reject ai_draft': '退回 AI 草稿',
  'upload report_template': '上传报告模板',
  'ext.publish ext_changeset': '发布二开变更',
}
const feed = computed(() =>
  feedRaw.value.slice(0, 8).map((a) => {
    const k = `${a.action} ${a.entity}`
    const zh = ACTIONS[k]
    const ent = session.entities[a.entity]?.label ?? a.entity
    return {
      seq: a.seq,
      at: a.at ?? a.created_at,
      user: a.user ?? a.actor,
      text: zh ? t(zh) : isEn ? `${a.action} · ${ent}` : `${ent} · ${a.action}`,
      tone: a.entity === 'repair' || a.action === 'void' ? 'warn' : a.entity === 'ai_draft' ? 'ai' : 'ok',
    }
  }),
)

// Every month from January of last year to this month, zero where nothing was recorded.
const monthly = computed(() => {
  const got = new Map<string, any>((d.value?.monthly ?? []).map((m: any) => [m.month, m]))
  const out: { month: string; detections: number; leaks: number }[] = []
  for (let m0 = new Date(now.getFullYear() - 1, 0, 1); m0 <= now; m0.setMonth(m0.getMonth() + 1)) {
    const k = `${m0.getFullYear()}-${String(m0.getMonth() + 1).padStart(2, '0')}`
    const m = got.get(k)
    out.push({ month: k, detections: Number(m?.detections ?? 0), leaks: Number(m?.leaks ?? 0) })
  }
  return out
})
const months = computed(() => monthly.value.map((m) => m.month))

onMounted(async () => {
  if (can('admin.audit')) api.get('/api/admin/audit', { limit: 12 }).then((r) => (feedRaw.value = r.items ?? [])).catch(() => {})
  try {
    d.value = await api.get('/api/dashboard', { enterprise_id: session.enterprise })
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.wb { display: flex; flex-direction: column; gap: var(--sl-gap); }
.hero { position: relative; display: flex; align-items: stretch; min-height: calc(176px * var(--sl-scale)); border-radius: 16px; overflow: hidden; border: 1px solid var(--sl-border);
  background: radial-gradient(120% 140% at 100% 0%, color-mix(in srgb, var(--sl-cyan) 16%, transparent), transparent 55%),
    linear-gradient(135deg, var(--sl-surface) 0%, color-mix(in srgb, var(--sl-primary-soft) 70%, var(--sl-surface)) 100%);
  box-shadow: var(--sl-e1); }
.hero-text { position: relative; z-index: 1; padding: 22px 26px; display: flex; flex-direction: column; gap: 4px; min-width: 0; flex: 1; }
.hello { font-size: var(--sl-fs-xl); font-weight: 800; letter-spacing: 0.01em; }
.date { color: var(--sl-text-3); font-size: var(--sl-fs-sm); }
.sum { display: flex; align-items: center; gap: 6px; margin: 10px 0 12px; font-size: var(--sl-fs-md); color: var(--sl-leak-ink); font-weight: 600; }
.sum.calm { color: var(--sl-ok-ink); }
.acts { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; }
.acts .el-button { margin: 0; }
.ask { display: inline-flex; align-items: center; gap: 6px; height: 32px; padding: 0 14px; border-radius: var(--sl-r-pill); border: 1px solid transparent; cursor: pointer; font: inherit; font-weight: 700;
  color: var(--sl-ai-ink); background: linear-gradient(var(--sl-surface), var(--sl-surface)) padding-box, var(--sl-ai-grad) border-box; }
.ask .spk { width: 13px; height: 13px; background: var(--sl-ai-grad); clip-path: polygon(50% 0, 62% 38%, 100% 50%, 62% 62%, 50% 100%, 38% 62%, 0 50%, 38% 38%); }
.hero-art { position: absolute; right: 0; top: 0; bottom: 0; width: min(46%, 520px); }

.kpis { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--sl-gap); }
.bad-t { color: var(--sl-leak-ink); font-weight: 600; display: inline-flex; align-items: center; gap: 3px; }
.stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); background: var(--sl-surface); border: 1px solid var(--sl-border); border-radius: var(--sl-r-lg); box-shadow: var(--sl-e1); }
.stats > div { display: flex; align-items: baseline; gap: 8px; padding: 10px 16px; min-width: 0; flex-wrap: wrap; }
.stats > div + div { border-left: 1px solid var(--sl-hairline); }
.stats span { color: var(--sl-text-3); font-size: var(--sl-fs-xs); }
.stats b { font-size: var(--sl-fs-lg); font-weight: 600; }
.stats b.warn { color: var(--sl-warn-ink); }
.stats small { color: var(--sl-text-3); font-size: var(--sl-fs-2xs); }
.sec-t { margin: 6px 0 -4px; font-size: var(--sl-fs-sm); color: var(--sl-text-2); font-weight: 700; letter-spacing: 0.04em; }

.row2 { display: grid; grid-template-columns: minmax(260px, 0.9fr) minmax(0, 1.2fr) minmax(0, 1.2fr); gap: var(--sl-gap); }
.row3 { display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: var(--sl-gap); }
.row2 > .card, .row3 > .card { margin: 0; min-width: 0; }
.card h3 { display: flex; align-items: center; gap: 8px; }
.ch { display: flex; align-items: baseline; margin-bottom: 8px; }
.ch h3 { margin: 0; }
.cnt { font-size: var(--sl-fs-2xs); background: var(--sl-leak); color: #fff; border-radius: var(--sl-r-pill); padding: 0 7px; line-height: 17px; }
.td { display: flex; align-items: center; gap: 10px; padding: 9px 10px; border-radius: var(--sl-r-md); color: var(--sl-text); text-decoration: none !important; border: 1px solid transparent; }
.tds { display: grid; gap: 4px; }
.td:hover { background: var(--sl-surface-2); border-color: var(--sl-hairline); }
.td .dot { width: 8px; height: 8px; border-radius: 50%; flex: none; background: var(--sl-info); }
.td.bad .dot { background: var(--sl-leak); }
.td.warn .dot { background: var(--sl-warn); }
.td.ai .dot { background: var(--sl-ai-grad); }
.td .tl { flex: 1; min-width: 0; font-size: var(--sl-fs-sm); }
.td b { font-size: var(--sl-fs-md); }
.td.bad b { color: var(--sl-leak-ink); }
.td.warn b { color: var(--sl-warn-ink); }
.td .go { color: var(--sl-text-3); font-size: 12px; }
.none { display: flex; align-items: center; gap: 6px; color: var(--sl-ok-ink); padding: 12px 4px; }
.clickable :deep(tr) { cursor: pointer; }
.fi { display: flex; gap: 10px; padding: 7px 2px; }
.fi + .fi { border-top: 1px dashed var(--sl-hairline); }
.fd { width: 8px; height: 8px; border-radius: 50%; margin-top: 6px; flex: none; background: var(--sl-ok); }
.fd.warn { background: var(--sl-warn); }
.fd.ai { background: var(--sl-ai-grad); }
.fx { min-width: 0; font-size: var(--sl-fs-sm); }

@media (max-width: 1500px) { .row2 { grid-template-columns: 1fr 1fr; } .row2 .todo { grid-column: 1 / -1; } .tds { grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); column-gap: 10px; } }
@media (max-width: 1100px) { .kpis, .stats { grid-template-columns: 1fr 1fr; } .stats > div:nth-child(3) { border-left: 0; } .hero-art { opacity: 0.35; } }
@media (max-width: 700px) { .kpis, .stats, .row2 { grid-template-columns: 1fr; } .stats > div + div { border-left: 0; border-top: 1px solid var(--sl-hairline); } .hero-art { display: none; } }
</style>
