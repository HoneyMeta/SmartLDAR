<template>
  <div class="page">
    <PageHead>
      <h2>{{ t('检测计划') }}</h2>
      <span class="spacer" />
      <el-button v-if="can('plan.write')" type="primary" @click="openCreate">{{ t('新建计划') }}</el-button>
    </PageHead>
    <div class="card" style="padding: 0">
      <el-table :data="plans" v-loading="loading" row-key="id" @expand-change="loadTasks">
        <el-table-column type="expand">
          <template #default="{ row }">
            <el-table :data="tasks[row.id] ?? []" size="small" style="margin: 0 0 0 48px; width: calc(100% - 48px)" @row-click="(tk: any) => router.push('/tasks/' + tk.id)">
              <el-table-column :label="t('任务')" prop="name" min-width="220" />
              <el-table-column :label="t('类型')" width="100"><template #default="{ row: tk }">{{ label(tk.kind) }}</template></el-table-column>
              <el-table-column :label="t('截止')" width="110"><template #default="{ row: tk }">{{ fmtDate(tk.due_on) }}</template></el-table-column>
              <el-table-column :label="t('状态')" width="100"><template #default="{ row: tk }">{{ label(tk.status) }}</template></el-table-column>
            </el-table>
          </template>
        </el-table-column>
        <el-table-column :label="t('计划')" prop="name" min-width="240" />
        <el-table-column v-if="!session.enterprise" :label="t('企业')" min-width="160"><template #default="{ row }">{{ row.enterprise_id__label }}</template></el-table-column>
        <el-table-column :label="t('周期')" prop="period" width="100" />
        <el-table-column :label="t('开始')" width="110"><template #default="{ row }">{{ fmtDate(row.starts_on) }}</template></el-table-column>
        <el-table-column :label="t('截止')" width="110"><template #default="{ row }">{{ fmtDate(row.due_on) }}</template></el-table-column>
        <el-table-column :label="t('状态')" width="90"><template #default="{ row }">{{ label(row.status) }}</template></el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="createOpen" :title="t('新建检测计划')" width="620px">
      <el-form :model="form" label-width="120px">
        <el-form-item :label="t('企业')" required>
          <el-select v-model="form.enterprise_id" filterable style="width: 100%" @change="loadUnits">
            <el-option v-for="e in session.enterprises" :key="e.id" :label="e.name" :value="e.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('装置')" required>
          <el-select v-model="form.unit_ids" multiple style="width: 100%">
            <el-option v-for="u in units" :key="u.id" :label="`${u.code} ${u.name}${paren(label(u.standard))}`" :value="u.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('类型')">
          <el-radio-group v-model="form.kind">
            <el-radio value="periodic">{{ t('定期检测（仪器）') }}</el-radio>
            <el-radio value="visual">{{ t('目视检查') }}</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="form.kind === 'periodic'" :label="t('本轮包含')">
          <el-checkbox-group v-model="form.months">
            <el-checkbox :value="3">{{ t('每季度检测的点') }}</el-checkbox>
            <el-checkbox :value="6">{{ t('每半年检测的点') }}</el-checkbox>
            <el-checkbox :value="12">{{ t('每年检测的点') }}</el-checkbox>
          </el-checkbox-group>
          <div class="help">{{ t('检测频次按各装置执行标准和密封点类型自动判断（如 GB 31570：泵、阀门等每季度，法兰、连接件每半年）。不勾选则包含全部受控密封点。') }}</div>
        </el-form-item>
        <el-form-item v-if="form.kind === 'periodic'" :label="t('免检点')">
          <el-checkbox v-model="form.include_exempt">{{ t('免检点也检测') }}</el-checkbox>
          <div class="help">{{ t('免检点默认不排。自愿检测后，排放量可以按检测值核算，不必用平均排放系数法。') }}</div>
        </el-form-item>
        <el-form-item v-if="form.kind === 'periodic' && (preview?.longer || form.skip_extended)" :label="t('可延长周期的点')">
          <el-checkbox v-model="form.skip_extended">{{ t('本轮不排') }}</el-checkbox>
          <div class="help">
            {{ t('连续三个检测周期没有泄漏的点，标准允许把检测周期延长一倍（GB 31570 等 5.3.3 e)）。') }}
            <template v-if="preview?.can_wait">{{ t('本轮有 {p0} 个点可以不测，其中最早的要在 {p1} 前检测。', { p0: preview.can_wait, p1: preview.can_wait_until }) }}</template>
            <template v-else-if="preview">{{ t('本轮没有这样的点。') }}</template>
            {{ t('排污许可证或主管部门规定了固定频次的，不要勾选。') }}
          </div>
        </el-form-item>
        <el-form-item :label="t('周期')"><el-input v-model="form.period" :placeholder="t('如 2027Q1')" style="width: 160px" /></el-form-item>
        <el-form-item :label="t('起止日期')" required>
          <el-date-picker v-model="form.range" type="daterange" value-format="YYYY-MM-DD" :start-placeholder="t('开始')" :end-placeholder="t('截止')" />
        </el-form-item>
        <el-form-item :label="t('任务拆分')">
          <el-radio-group v-model="form.split_by">
            <el-radio value="">{{ t('按装置') }}</el-radio>
            <el-radio value="area">{{ t('按区域') }}</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item :label="t('检测人员')">
          <el-select v-model="form.assignees" multiple filterable style="width: 100%" :placeholder="t('不选则所有检测员可领取')">
            <el-option v-for="u in detectors" :key="u.id" :label="u.display_name" :value="u.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('计划名称')"><el-input v-model="form.name" :placeholder="t('留空自动生成')" /></el-form-item>
      </el-form>
      <template #footer>
        <span v-if="preview" class="muted small" style="float: left; line-height: 32px">{{ t('{p0} 个任务，{p1} 个密封点', { p0: preview.tasks, p1: preview.points })
          }}<template v-if="preview.exempt">{{ t('，免检 {p0} 个不排', { p0: preview.exempt }) }}</template></span>
        <el-button @click="createOpen = false">{{ t('取消') }}</el-button>
        <el-button type="primary" :loading="busy" @click="create">{{ t('生成计划和任务') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import dayjs from 'dayjs'
import { ElMessage } from 'element-plus'
import { api, errMsg } from '@/api'
import { session, can } from '@/store'
import { label } from '@/labels'
import { fmtDate } from '@/format'
import { t, paren } from '@/i18n'
import PageHead from '@/components/PageHead.vue'

const router = useRouter()
const plans = ref<any[]>([])
const tasks = reactive<Record<string, any[]>>({})
const loading = ref(false)
const createOpen = ref(false)
const busy = ref(false)
const units = ref<any[]>([])
const detectors = ref<any[]>([])
const form = reactive<any>({})

async function load() {
  loading.value = true
  try {
    const r = await api.get('/api/e/detect_plan', { size: 200, 'f.enterprise_id': session.enterprise || undefined })
    plans.value = r.items
  } finally {
    loading.value = false
  }
}

async function loadTasks(row: any) {
  if (tasks[row.id]) return
  tasks[row.id] = (await api.get('/api/e/detect_task', { size: 500, 'f.plan_id': row.id })).items
}

async function loadUnits() {
  form.unit_ids = []
  units.value = form.enterprise_id ? (await api.get('/api/e/unit', { size: 500, 'f.enterprise_id': form.enterprise_id })).items : []
  form.unit_ids = units.value.map((u) => u.id)
}

async function openCreate() {
  const q = Math.floor(dayjs().month() / 3)
  const start = dayjs().month(q * 3).startOf('month')
  Object.assign(form, {
    enterprise_id: session.enterprise || (session.enterprises.length === 1 ? session.enterprises[0].id : ''), unit_ids: [], kind: 'periodic',
    months: [3], period: `${start.year()}Q${q + 1}`, range: [start.format('YYYY-MM-DD'), start.add(3, 'month').subtract(1, 'day').format('YYYY-MM-DD')],
    split_by: '', assignees: [], name: '', include_exempt: false, skip_extended: false,
  })
  await loadUnits()
  detectors.value = (await api.get('/api/users/lookup').catch(() => ({ items: [] }))).items.filter((u: any) => u.roles.includes('detector'))
  createOpen.value = true
}

const input = () => ({
  enterprise_id: form.enterprise_id, name: form.name, year: dayjs(form.range[0]).year(), period: form.period, starts_on: form.range[0], due_on: form.range[1],
  unit_ids: form.unit_ids, kind: form.kind, months: form.kind === 'periodic' ? form.months : [], split_by: form.split_by, assignees: form.assignees,
  include_exempt: form.kind === 'periodic' && !!form.include_exempt, skip_extended: form.kind === 'periodic' && !!form.skip_extended,
})

// What the plan would contain, for the choices made so far.
const preview = ref<any>(null)
let timer = 0
let asked = 0
watch(() => createOpen.value && form.enterprise_id && form.unit_ids?.length && form.range
  && JSON.stringify([form.enterprise_id, form.unit_ids, form.kind, form.months, form.range, form.split_by, form.include_exempt, form.skip_extended]), (key) => {
  window.clearTimeout(timer)
  const n = ++asked
  if (!key) {
    preview.value = null
    return
  }
  timer = window.setTimeout(async () => {
    const r = await api.post('/api/plans/preview', input()).catch(() => null)
    if (n === asked) preview.value = r
  }, 300)
})

async function create() {
  if (!form.enterprise_id || !form.unit_ids.length || !form.range) return ElMessage.error(t('请选择企业、装置和起止日期'))
  busy.value = true
  try {
    const r = await api.post('/api/plans', input())
    ElMessage.success(t('已生成 {p0} 个检测任务', { p0: r.tasks }))
    createOpen.value = false
    load()
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    busy.value = false
  }
}

onMounted(load)
</script>
