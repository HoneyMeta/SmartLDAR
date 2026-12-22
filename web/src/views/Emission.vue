<template>
  <div class="page">
    <PageHead>
      <h2>{{ t('排放核算') }}</h2>
      <el-select v-model="form.enterprise_id" :placeholder="t('企业')" filterable style="width: 220px">
        <el-option v-for="e in session.enterprises" :key="e.id" :label="e.name" :value="e.id" />
      </el-select>
      <el-input-number v-model="form.year" :min="2020" :max="2100" :controls="false" style="width: 90px" />
      <el-radio-group v-model="form.kind">
        <el-radio-button value="provisional">{{ t('暂估') }}</el-radio-button>
        <el-radio-button value="annual">{{ t('年度') }}</el-radio-button>
      </el-radio-group>
      <el-button type="primary" :loading="busy" :disabled="!form.enterprise_id" @click="run">{{ t('核算') }}</el-button>
      <span class="spacer" />
      <el-button v-if="d && aiOn" :icon="MagicStick" @click="explain">{{ t('AI 解读') }}</el-button>
      <el-select v-model="runId" :placeholder="t('历次核算')" style="width: 300px" @change="openRun">
        <el-option v-for="x in runs" :key="x.id" :label="`${x.year} ${label(x.kind)} · ${fmtTime(x.created_at)}${session.enterprise ? '' : ' · ' + (x.enterprise_id__label ?? '')}`" :value="x.id" />
      </el-select>
    </PageHead>
    <div v-if="d">
      <div class="grid kpi">
        <div class="kpi-tile"><div class="k">{{ t('合计（kg/年）') }}</div><div class="v">{{ fmtNum(tot.total_kg, 1) }}</div><div class="small muted">{{ t('{p0} 个密封点', { p0: tot.points }) }}</div></div>
        <div class="kpi-tile"><div class="k">{{ t('可达未泄漏') }}</div><div class="v">{{ fmtNum(tot.no_leak_kg, 1) }}</div></div>
        <div class="kpi-tile"><div class="k">{{ t('可达泄漏') }}</div><div class="v">{{ fmtNum(tot.leak_kg, 1) }}</div></div>
        <div class="kpi-tile"><div class="k">{{ t('平均系数法（不可达/数据不采信）') }}</div><div class="v">{{ fmtNum(tot.average_kg, 1) }}</div></div>
        <div class="kpi-tile"><div class="k">{{ t('18 种单项物质') }}</div><div class="v">{{ fmtNum(tot.deductible_substances_kg, 1) }}</div></div>
      </div>
      <div class="grid" style="grid-template-columns: repeat(auto-fit, minmax(420px, 1fr)); margin-top: 16px">
        <div class="card">
          <BarChart :title="t('按密封点类型')" :subtitle="t('kg/年')" horizontal :x="d.by_component.map((c: any) => label(c.component))" :y="d.by_component.map((c: any) => Number(c.kg.toFixed(2)))"
            :x-label="t('类型')" :y-label="t('排放量（kg）')" unit=" kg" :height="260" />
        </div>
        <div class="card">
          <h3>{{ t('按装置') }}</h3>
          <el-table :data="units" size="small">
            <el-table-column :label="t('装置')" prop="name" min-width="160" />
            <el-table-column :label="t('合计 kg')" align="right"><template #default="{ row }">{{ fmtNum(row.totals.TotalKG ?? row.totals.total_kg, 2) }}</template></el-table-column>
            <el-table-column :label="t('泄漏 kg')" align="right"><template #default="{ row }">{{ fmtNum(row.totals.LeakKG ?? row.totals.leak_kg, 2) }}</template></el-table-column>
            <el-table-column :label="t('平均系数法 kg')" align="right"><template #default="{ row }">{{ fmtNum(row.totals.AverageKG ?? row.totals.average_kg, 2) }}</template></el-table-column>
          </el-table>
          <h3 style="margin-top: 16px">{{ t('环境保护税估算') }}</h3>
          <div v-if="tax">
            <el-descriptions :column="2" size="small" border>
              <el-descriptions-item :label="t('应税排放量')">{{ fmtNum(tax.taxable_kg, 2) }} kg</el-descriptions-item>
              <el-descriptions-item :label="t('污染当量数')">{{ fmtNum(tax.equivalents, 2) }}</el-descriptions-item>
              <el-descriptions-item :label="t('税额标准')">{{ tax.rate != null ? tax.rate + t(' 元/当量') : t('未设置（按 8～12 元估算）') }}</el-descriptions-item>
              <el-descriptions-item :label="t('绩效等级')">{{ t('{p0}（系数 {p1}）', { p0: tax.performance_grade || '—', p1: tax.factor }) }}</el-descriptions-item>
              <el-descriptions-item :label="t('估算税额')" :span="2">
                <strong v-if="tax.tax_yuan != null">{{ t('{p0} 元', { p0: fmtNum(tax.tax_yuan, 2) }) }}</strong>
                <strong v-else>{{ t('{p0} ～ {p1} 元', { p0: fmtNum(tax.tax_range_yuan[0], 2), p1: fmtNum(tax.tax_range_yuan[1], 2) }) }}</strong>
                <el-tag v-if="!tax.applies" size="small" type="info" style="margin-left: 8px">{{ t('密封点不足 {p0} 个，不适用', { p0: tax.threshold }) }}</el-tag>
              </el-descriptions-item>
            </el-descriptions>
            <div class="help" style="margin-top: 6px">{{ tMsg(tax.disclaimer) }}</div>
          </div>
        </div>
      </div>
      <div class="card" style="margin-top: 16px; padding: 0">
        <h3 style="padding: 12px 16px 0">{{ t('排放量最大的 50 个密封点') }}</h3>
        <el-table :data="d.top" size="small" max-height="420">
          <el-table-column :label="t('密封点')" min-width="210">
            <template #default="{ row }"><router-link :to="`/groups/${row.group_id}?point=${row.point_id}`" class="mono">{{ row.code }}</router-link></template>
          </el-table-column>
          <el-table-column :label="t('类型')" width="140"><template #default="{ row }">{{ label(row.component) }}</template></el-table-column>
          <el-table-column :label="t('核算类别')" width="140"><template #default="{ row }">{{ catLabel[row.category] ?? row.category }}</template></el-table-column>
          <el-table-column :label="t('排放时间 h')" width="100" align="right"><template #default="{ row }">{{ fmtNum(row.hours, 1) }}</template></el-table-column>
          <el-table-column :label="t('排放量 kg')" width="110" align="right"><template #default="{ row }">{{ fmtNum(row.kg, 3) }}</template></el-table-column>
          <el-table-column :label="t('说明')" min-width="260"><template #default="{ row }"><span class="small muted">{{ (row.notes ?? []).map(tMsg).join(t('；')) }}</span></template></el-table-column>
        </el-table>
      </div>
      <div class="card" style="margin-top: 16px">
        <h3>{{ t('方法与假设') }}</h3>
        <div class="small">{{ t('核算方法：{p0}（{p1}）；参数库 {p2}；自查规则 {p3}', { p0: p.method_title ?? p.method, p1: p.method_source, p2: p.params_version, p3: p.check_rules }) }}</div>
        <div class="small">{{ t('SV < {p0} 取默认零值排放速率；SV ≥ {p1} 取限定排放速率；WF_TOC 取 {p2}；石油炼制甲烷质量分数上限 {p3}', { p0: p.zero_below, p1: p.pegged_from, p2: p.fixed_wf_toc, p3: p.methane_cap }) }}</div>
        <ul class="small" style="margin: 8px 0 0; padding-left: 18px">
          <li v-for="a in p.assumptions" :key="a">{{ tMsg(a) }}</li>
        </ul>
        <div class="small muted" style="margin-top: 6px">{{ t('输入指纹') }} <span class="mono">{{ runRow.input_hash }}</span> · {{ runRow.created_by_name }} · {{ fmtTime(runRow.created_at, true) }}</div>
      </div>
    </div>
    <el-empty v-else :description="t('选择企业和年度后核算，或打开一次历史核算')" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import BarChart from '@/components/BarChart.vue'
import { api, errMsg } from '@/api'
import { session } from '@/store'
import { label } from '@/labels'
import { fmtNum, fmtTime } from '@/format'
import { t, tMsg } from '@/i18n'
import { MagicStick } from '@element-plus/icons-vue'
import { can } from '@/store'
import { askAssistant } from '@/assistant'
import PageHead from '@/components/PageHead.vue'

const route = useRoute()
const router = useRouter()
const form = reactive({ enterprise_id: session.enterprise || (session.enterprises.length === 1 ? session.enterprises[0].id : ''), year: new Date().getFullYear(), kind: 'provisional' })
const runs = ref<any[]>([])
const runId = ref(String(route.query.run ?? ''))
const d = ref<any>(null)
const tax = ref<any>(null)
const busy = ref(false)
const runRow = computed(() => d.value?.run ?? {})
const aiOn = computed(() => !!session.health?.ai && can('ai.use'))
function explain() {
  const r = runRow.value
  askAssistant(t('解读 {p0} 年的排放核算结果：三部分各占多少、排放最大的装置和密封点是哪些、下一步优先处理什么？', { p0: r.year }), r.enterprise_id)
}
const tot = computed(() => runRow.value.totals ?? {})
const p = computed(() => runRow.value.params ?? {})
const units = computed(() => Object.values(runRow.value.by_unit ?? {}) as any[])
const catLabel: Record<string, string> = { accessible_no_leak: t('可达未泄漏'), accessible_leak: t('可达泄漏'), average: t('平均排放系数法') }

async function loadRuns() {
  runs.value = (await api.get('/api/e/emission_run', { size: 100, 'f.enterprise_id': session.enterprise || undefined })).items
}

async function openRun(id: string) {
  if (!id) return
  router.replace({ query: { run: id } })
  d.value = await api.get(`/api/emission/runs/${id}`)
  tax.value = await api.get(`/api/emission/runs/${id}/tax`).catch(() => null)
}

async function run() {
  busy.value = true
  try {
    const r = await api.post('/api/emission/runs', form)
    await loadRuns()
    runId.value = r.id
    await openRun(r.id)
    ElMessage.success(t('核算完成'))
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    busy.value = false
  }
}

onMounted(async () => {
  await loadRuns()
  if (runId.value) openRun(runId.value)
})
</script>
