<template>
  <div class="page">
    <PageHead>
      <h2>{{ t('泄漏分析') }}</h2>
      <el-radio-group v-model="years">
        <el-radio-button :value="1">{{ t('近 1 年') }}</el-radio-button>
        <el-radio-button :value="2">{{ t('近 2 年') }}</el-radio-button>
        <el-radio-button :value="3">{{ t('近 3 年') }}</el-radio-button>
        <el-radio-button :value="5">{{ t('近 5 年') }}</el-radio-button>
      </el-radio-group>
      <el-button v-if="d?.total.leaks && aiOn" :icon="MagicStick" @click="explain">{{ t('AI 解读') }}</el-button>
      <span class="spacer" />
      <span v-if="d" class="muted small">{{ t('{p0} 至 {p1}，仪器检测，不含复测和作废记录', { p0: fmtDate(d.from), p1: fmtDate(d.to) }) }}</span>
    </PageHead>
    <div v-if="d && (d.total.detected || d.repairs.total)" v-loading="loading">
      <div class="grid kpi">
        <div class="kpi-tile"><div class="k">{{ t('泄漏率') }}</div><div class="v">{{ rate(d.total) }}</div><div class="small muted">{{ t('{p0} 点次检测，{p1} 点次泄漏', { p0: n(d.total.detected), p1: n(d.total.leaks) }) }}</div></div>
        <div class="kpi-tile" :class="{ warn: d.repeat_total }"><div class="k">{{ t('反复泄漏的密封点') }}</div><div class="v">{{ n(d.repeat_total) }}</div><div class="small muted">{{ t('统计期内泄漏两次以上') }}</div></div>
        <div class="kpi-tile"><div class="k">{{ t('按期修复率') }}</div><div class="v">{{ closed ? pct(d.repairs.in_time, closed) : '—' }}</div><div class="small muted">{{ t('已修复 {p0} 个，其中 {p1} 个超过时限', { p0: n(closed), p1: n(d.repairs.late + d.repairs.late_delayed) }) }}</div></div>
        <div class="kpi-tile"><div class="k">{{ t('修复用时中位数') }}</div><div class="v">{{ d.repairs.median_days == null ? '—' : t('{p0} 天', { p0: fmtNum(d.repairs.median_days, 1) }) }}</div><div class="small muted">{{ t('从发现泄漏到修复完成') }}</div></div>
        <div class="kpi-tile" :class="{ bad: d.repairs.overdue }"><div class="k">{{ t('未修复') }}</div><div class="v">{{ n(d.repairs.open + d.repairs.overdue + d.repairs.delayed) }}</div><div class="small muted">{{ t('超期 {p0} 个，已批准延迟 {p1} 个', { p0: n(d.repairs.overdue), p1: n(d.repairs.delayed) }) }}</div></div>
      </div>

      <div class="grid two">
        <div class="card"><BarChart :title="t('各季度泄漏率')" :subtitle="t('泄漏点次 ÷ 检测点次')" :x="quarters.map((q: any) => q.key)" :y="quarters.map(share)" :x-label="t('季度')" :y-label="t('泄漏率')" unit="%" :whole="false" :height="260" /></div>
        <div class="card"><BarChart :title="t('各类密封点的泄漏率')" :subtitle="t('检测不足 {p0} 点次的不画，见下表', { p0: FEW })" horizontal :x="ranked.map((c: any) => label(c.key))" :y="ranked.map(share)" :x-label="t('类型')" :y-label="t('泄漏率')" unit="%" :whole="false" :height="260" /></div>
      </div>

      <div class="card flush">
        <div class="hd"><h3>{{ t('反复泄漏的密封点') }}</h3><span class="muted small">{{ d.repeat_total > d.repeats.length ? t('共 {p0} 个，列出泄漏次数最多的 {p1} 个', { p0: n(d.repeat_total), p1: d.repeats.length }) : t('修复并复测合格之后，又测出泄漏的点') }}</span></div>
        <el-table :data="d.repeats" size="small" max-height="440" :empty-text="t('统计期内没有这样的密封点')">
          <el-table-column :label="t('密封点')" min-width="200"><template #default="{ row }"><router-link :to="`/groups/${row.group_id}?point=${row.point_id}`" class="mono">{{ row.code }}</router-link></template></el-table-column>
          <el-table-column v-if="!session.enterprise" :label="t('企业')" prop="enterprise" min-width="140" show-overflow-tooltip />
          <el-table-column :label="t('装置')" prop="unit" min-width="150" show-overflow-tooltip />
          <el-table-column :label="t('类型')" width="150"><template #default="{ row }">{{ label(row.component) }}</template></el-table-column>
          <el-table-column :label="t('泄漏次数')" width="90" align="right"><template #default="{ row }"><b class="sl-num">{{ row.leaks }}</b></template></el-table-column>
          <el-table-column :label="t('最近一次泄漏')" width="120"><template #default="{ row }">{{ fmtDate(row.last_at) }}</template></el-table-column>
          <el-table-column :label="t('最高检测值')" width="132" align="right"><template #default="{ row }">{{ fmtNum(row.max_sv, 0) || '—' }}</template></el-table-column>
          <el-table-column :label="t('最近的维修方法')" min-width="130" show-overflow-tooltip><template #default="{ row }">{{ row.last_method || '—' }}</template></el-table-column>
          <el-table-column :label="t('状态')" width="100"><template #default="{ row }"><el-tag size="small" effect="plain" :type="row.open ? 'danger' : 'success'">{{ row.open ? t('未修复') : t('已修复') }}</el-tag></template></el-table-column>
        </el-table>
      </div>

      <div class="grid two">
        <div class="card flush">
          <div class="hd"><h3>{{ t('按密封点类型') }}</h3></div>
          <el-table :data="d.components" size="small">
            <el-table-column :label="t('类型')" min-width="140"><template #default="{ row }">{{ label(row.key) }}</template></el-table-column>
            <el-table-column v-for="c in countCols" :key="c.k" :label="c.t" :width="c.w" align="right"><template #default="{ row }">{{ c.f(row) }}</template></el-table-column>
          </el-table>
        </div>
        <div class="card flush">
          <div class="hd"><h3>{{ t('按装置') }}</h3></div>
          <el-table :data="d.units" size="small" max-height="440">
            <el-table-column :label="t('装置')" min-width="140" show-overflow-tooltip><template #default="{ row }">{{ row.name }}<span v-if="!session.enterprise" class="muted"> · {{ row.enterprise }}</span></template></el-table-column>
            <el-table-column v-for="c in countCols" :key="c.k" :label="c.t" :width="c.w" align="right"><template #default="{ row }">{{ c.f(row) }}</template></el-table-column>
          </el-table>
        </div>
      </div>

      <div v-if="d.methods.length" class="card flush">
        <div class="hd"><h3>{{ t('维修方法的效果') }}</h3><span class="muted small">{{ t('按修复前最后一次实质性维修统计；修复之后又检测过的点，才能看出有没有再次泄漏') }}</span></div>
        <el-table :data="d.methods" size="small">
          <el-table-column :label="t('维修方法')" prop="method" min-width="200" show-overflow-tooltip />
          <el-table-column :label="t('修复次数')" width="110" align="right"><template #default="{ row }">{{ n(row.closed) }}</template></el-table-column>
          <el-table-column :label="t('之后又检测过')" width="130" align="right"><template #default="{ row }">{{ n(row.checked) }}</template></el-table-column>
          <el-table-column :label="t('其中再次泄漏')" width="150" align="right"><template #default="{ row }">{{ n(row.again) }}<span v-if="row.checked" class="muted">{{ paren(pct(row.again, row.checked)) }}</span></template></el-table-column>
        </el-table>
      </div>
      <div class="help" style="margin-top: 10px">{{ t('检测点次少的类型和装置，泄漏率波动大，只作参考。') }}</div>
    </div>
    <el-empty v-else-if="!loading" :description="t('这段时间没有检测记录')" />
    <div v-else v-loading="true" style="height: 240px" />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { MagicStick } from '@element-plus/icons-vue'
import BarChart from '@/components/BarChart.vue'
import PageHead from '@/components/PageHead.vue'
import { api, errMsg } from '@/api'
import { session, can } from '@/store'
import { label } from '@/labels'
import { fmtDate, fmtNum } from '@/format'
import { t, numLocale, paren } from '@/i18n'
import { askAssistant } from '@/assistant'

const FEW = 30 // fewer detections than this: the rate is noise, so it is not drawn
const years = ref(1)
const d = ref<any>(null)
const loading = ref(false)
const aiOn = computed(() => !!session.health?.ai && can('ai.use'))
const n = (v: unknown) => Number(v ?? 0).toLocaleString(numLocale)
const pct = (a: number, b: number) => (b ? ((a / b) * 100).toFixed(1) + '%' : '—')
const share = (c: any) => (c.detected ? Number(((c.leaks / c.detected) * 100).toFixed(2)) : 0)
const rate = (c: any) => (c.detected ? ((c.leaks / c.detected) * 100).toFixed(2) + '%' : '—')
const closed = computed(() => d.value.repairs.in_time + d.value.repairs.late + d.value.repairs.late_delayed)
// From the first quarter with records on: a young system would otherwise show mostly empty years.
const quarters = computed(() => d.value.quarters.slice(Math.max(0, d.value.quarters.findIndex((q: any) => q.detected))))
const ranked = computed(() => d.value.components.filter((c: any) => c.detected >= FEW).sort((a: any, b: any) => share(b) - share(a)))
const countCols = [
  { k: 'd', t: t('检测点次'), w: 106, f: (r: any) => n(r.detected) },
  { k: 'l', t: t('泄漏点次'), w: 96, f: (r: any) => n(r.leaks) },
  { k: 'r', t: t('泄漏率'), w: 76, f: rate },
  { k: 'p', t: t('反复泄漏点'), w: 86, f: (r: any) => n(r.repeat) },
]

let seq = 0
async function load() {
  const my = ++seq
  loading.value = true
  try {
    const r = await api.get('/api/analysis/leaks', { years: years.value, enterprise_id: session.enterprise || undefined })
    if (my === seq) d.value = r
  } catch (e) {
    if (my === seq) ElMessage.error(errMsg(e))
  } finally {
    if (my === seq) loading.value = false
  }
}
watch([years, () => session.enterprise], load, { immediate: true })

function explain() {
  askAssistant(t('看看近 {p0} 年的泄漏分析：哪类密封点和哪些装置漏得多、哪些点反复泄漏、维修上该先做什么？', { p0: years.value }), session.enterprise)
}
</script>

<style scoped>
.grid.two { grid-template-columns: repeat(auto-fit, minmax(min(460px, 100%), 1fr)); margin-top: var(--sl-gap); }
.card.flush { padding: 0; margin-top: var(--sl-gap); overflow: hidden; }
.grid > .card.flush { margin-top: 0; }
.hd { display: flex; align-items: baseline; gap: 10px; flex-wrap: wrap; padding: 12px 16px 8px; }
.hd h3 { margin: 0; }
</style>
