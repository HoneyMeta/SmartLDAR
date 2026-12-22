<template>
  <div class="page">
    <PageHead>
      <h2>{{ t('AI 待批') }}</h2>
      <el-radio-group v-model="status" size="small" @change="load">
        <el-radio-button value="pending">{{ t('待处理') }}</el-radio-button>
        <el-radio-button value="done">{{ t('已处理') }}</el-radio-button>
        <el-radio-button value="all">{{ t('全部') }}</el-radio-button>
      </el-radio-group>
      <el-select v-model="worker" :placeholder="t('全部数字员工')" clearable style="width: 160px" @change="load">
        <el-option v-for="w in workers" :key="w.key" :label="t(w.name)" :value="w.key" />
      </el-select>
      <span class="spacer" />
      <span class="muted small">{{ t('共 {p0} 条', { p0: total }) }}</span>
    </PageHead>
    <div class="notice" style="margin-bottom: 12px">{{ t('AI 只起草，不直接改记录。每条草稿要逐条批准；涉及介质状态、受控范围、不可达认定的草稿不提供批量操作。') }}</div>
    <div class="card" style="padding: 0">
      <el-table v-loading="loading" :data="items" size="small" max-height="calc(100vh - 250px)" highlight-current-row @row-click="open">
        <el-table-column :label="t('草稿')" min-width="300">
          <template #default="{ row }">
            <span>{{ row.title }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="t('数字员工')" width="110"><template #default="{ row }">{{ workerName(row.worker) }}</template></el-table-column>
        <el-table-column :label="t('类型')" width="140"><template #default="{ row }">{{ featureName(row.feature) }}</template></el-table-column>
        <el-table-column v-if="!session.enterprise" :label="t('企业')" prop="enterprise" min-width="140" />
        <el-table-column :label="t('生成时间')" width="150"><template #default="{ row }">{{ dt(row.created_at) }}</template></el-table-column>
        <el-table-column :label="t('状态')" width="110">
          <template #default="{ row }">
            <el-tag v-if="row.ext_status" size="small" :type="row.status === 'pending' ? 'warning' : 'info'" effect="plain">{{ extStatusName(row.ext_status) }}</el-tag>
            <el-tag v-else size="small" :type="statusType(row.status)" effect="plain">{{ statusName(row.status) }}</el-tag>
          </template>
        </el-table-column>
      </el-table>
      <el-empty v-if="!loading && !items.length" :description="status === 'pending' ? t('没有待处理的草稿') : t('没有草稿')" />
    </div>

    <el-drawer v-model="show" :size="drawerSize" :title="cur?.title" destroy-on-close>
      <template v-if="cur">
        <div class="meta small muted">
          {{ workerName(cur.worker) }} · {{ featureName(cur.feature) }} · {{ dt(cur.created_at) }}<template v-if="cur.enterprise"> · {{ cur.enterprise }}</template>
        </div>

        <!-- 介质状态更正 -->
        <template v-if="cur.feature === 'medium_fix'">
          <el-descriptions :column="1" border size="small" class="block">
            <el-descriptions-item :label="t('密封点')"><span class="mono">{{ cur.payload.code }}</span> · {{ label(cur.payload.component) }}</el-descriptions-item>
            <el-descriptions-item :label="t('物料')">{{ cur.payload.material }}</el-descriptions-item>
            <el-descriptions-item :label="t('介质状态')">{{ label(cur.payload.from) }} → <b>{{ label(cur.payload.to) }}</b></el-descriptions-item>
          </el-descriptions>
          <div class="notice block">{{ t(cur.basis.impact ?? '') }}</div>
          <el-button v-if="cur.payload.group_id" link type="primary" @click="router.push('/groups/' + cur.payload.group_id)">{{ t('查看群组') }} →</el-button>
        </template>

        <!-- 派工 -->
        <template v-else-if="cur.feature === 'assign_task'">
          <el-descriptions :column="1" border size="small" class="block">
            <el-descriptions-item :label="t('检测任务')">{{ cur.payload.task }}</el-descriptions-item>
            <el-descriptions-item :label="t('截止日期')">{{ cur.payload.due_on }}</el-descriptions-item>
            <el-descriptions-item :label="t('点数')">{{ cur.payload.points }}</el-descriptions-item>
            <el-descriptions-item :label="t('检测员')">
              <el-select v-if="editable" v-model="edit.assignees" multiple style="width: 100%">
                <el-option v-for="c in cur.basis.candidates ?? []" :key="c.id" :value="c.id" :label="c.name">
                  <span>{{ c.name }}</span><span class="muted small" style="float: right">{{ t('未完成 {p0} 点', { p0: c.load }) }}{{ c.cert ? ' · ' + t('持证') : '' }}</span>
                </el-option>
              </el-select>
              <span v-else>{{ (cur.payload.names ?? []).join(listSep) }}</span>
            </el-descriptions-item>
          </el-descriptions>
          <p class="small muted">{{ t('依据：{p0}', { p0: cur.basis.reason }) }}</p>
        </template>

        <!-- 年报分析 -->
        <template v-else-if="cur.feature === 'report_analysis'">
          <div v-if="(cur.basis.unchecked_numbers ?? []).length" class="notice block">
            {{ t('以下数字没能在统计数据里找到，请逐个核对或删去：') }}
            <el-tag v-for="n in cur.basis.unchecked_numbers" :key="n" size="small" type="warning" style="margin: 2px">{{ n }}</el-tag>
          </div>
          <el-input v-if="editable" v-model="edit.text" type="textarea" :autosize="{ minRows: 12, maxRows: 30 }" class="block" />
          <div v-else class="prose block">{{ cur.payload.text }}</div>
          <p class="small muted">{{ t('批准后写入 {p0} 年度报告“年度分析与建议”一节，并注明审定人。', { p0: cur.payload.year }) }}</p>
        </template>

        <!-- AI 标点 -->
        <template v-else-if="cur.feature === 'auto_marking'">
          <p>{{ t('AI 标点建议要在标点编辑器里逐点确认后保存。') }}</p>
          <el-button v-if="cur.link" type="primary" plain @click="router.push(cur.link)">{{ t('去标点编辑器') }} →</el-button>
        </template>

        <template v-else>
          <pre class="json block">{{ JSON.stringify(cur.payload, null, 2) }}</pre>
        </template>

        <div v-if="cur.basis.model" class="small muted block">{{ t('模型：{p0}', { p0: cur.basis.model }) }}</div>

        <template v-if="cur.status === 'pending'">
          <el-input v-model="note" :placeholder="t('处理意见（可选）')" maxlength="500" class="block" />
          <div class="actions">
            <el-button v-if="cur.approvable && can('ai.approve')" type="primary" :loading="saving" @click="review('approve')">{{ changed ? t('按修改后的内容批准') : t('批准') }}</el-button>
            <el-button v-if="can('ai.approve')" :loading="saving" @click="review('reject')">{{ t('驳回') }}</el-button>
            <span v-if="!can('ai.approve')" class="small muted">{{ t('需要“批准 AI 草稿”权限') }}</span>
          </div>
        </template>
        <div v-else class="block">
          <el-tag :type="statusType(cur.status)" effect="plain">{{ statusName(cur.status) }}</el-tag>
          <span class="small muted" style="margin-left: 8px">{{ cur.reviewer }} {{ dt(cur.reviewed_at) }}</span>
          <p v-if="cur.review_note" class="small">{{ cur.review_note }}</p>
        </div>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import pro from '@pro'
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { api, errMsg } from '@/api'
import { session, can } from '@/store'
import { label } from '@/labels'
import { fmtTime as dt } from '@/format'
import { t, listSep } from '@/i18n'
import { extStatusNames } from '@/ext'
import PageHead from '@/components/PageHead.vue'

interface Draft {
  id: string
  enterprise: string
  worker: string
  feature: string
  title: string
  target: string
  payload: any
  basis: any
  status: string
  created_at: string
  reviewer: string
  reviewed_at: string | null
  review_note: string
  link: string
  approvable: boolean
  editable: string[]
  ext_status?: string // an AI change set (docs/design-ai-customization.md): reviewed on the change-set page
}

const route = useRoute()
const router = useRouter()
const status = ref(String(route.query.status ?? 'pending'))
const worker = ref(String(route.query.worker ?? ''))
const items = ref<Draft[]>([])
const total = ref(0)
const loading = ref(false)
const show = ref(false)
const cur = ref<Draft | null>(null)
const edit = reactive<Record<string, any>>({})
const note = ref('')
const saving = ref(false)
const drawerSize = computed(() => (window.innerWidth < 760 ? '100%' : '560px'))

const workers = [
  { key: 'archivist', name: '档案员' },
  { key: 'dispatcher', name: '调度员' },
  { key: 'qc', name: '质控员' },
  { key: 'accountant', name: '核算员' },
  // The customizer (二开助手) is in the commercial edition only.
  ...(pro.edition === 'commercial' ? [{ key: 'customizer', name: '二开助手' }] : []),
]
const workerName = (k: string) => t(workers.find((w) => w.key === k)?.name ?? k)
const featureNames: Record<string, string> = { auto_marking: 'AI 标点', medium_fix: '介质状态更正', assign_task: '派工建议', report_analysis: '年报分析段落', ext_changeset: '二开变更集' }
const featureName = (f: string) => t(featureNames[f] ?? f)
const statusNames: Record<string, string> = { pending: '待处理', applied: '已采纳', modified: '修改后采纳', approved: '已批准', rejected: '已驳回', expired: '已失效' }
const statusName = (s: string) => t(statusNames[s] ?? s)
const extStatusName = (s: string) => t(extStatusNames[s] ?? s)
const statusType = (s: string) => (s === 'pending' ? 'warning' : s === 'applied' || s === 'modified' || s === 'approved' ? 'success' : 'info')

const editable = computed(() => cur.value?.status === 'pending' && cur.value.approvable && can('ai.approve'))
const changed = computed(() => cur.value && cur.value.editable.some((k) => JSON.stringify(edit[k]) !== JSON.stringify(cur.value!.payload[k])))

// AI change sets belong to the whole organization and need admin.settings; they are listed here
// and reviewed on the change-set page.
const extOpen = ['draft', 'trial_passed', 'approved']
async function changeSets(): Promise<Draft[]> {
  if (pro.edition !== 'commercial' || !can('admin.settings') || (worker.value && worker.value !== 'customizer')) return []
  const r = await api.get<{ items: any[] }>('/api/ext/changesets').catch(() => ({ items: [] }))
  return r.items
    .filter((c) => c.source === 'ai')
    .filter((c) => (status.value === 'pending' ? extOpen.includes(c.status) : status.value === 'done' ? !extOpen.includes(c.status) : true))
    .map((c) => ({
      id: c.id, enterprise: '', worker: 'customizer', feature: 'ext_changeset', title: c.title, target: '', payload: {}, basis: {},
      status: extOpen.includes(c.status) ? 'pending' : 'done', created_at: c.created_at, reviewer: '', reviewed_at: null, review_note: '',
      link: '/ext?id=' + c.id, approvable: false, editable: [], ext_status: c.status,
    }))
}

async function load() {
  loading.value = true
  try {
    const [r, xs] = await Promise.all([
      api.get<{ items: Draft[]; total: number }>('/api/ai/drafts', { status: status.value, worker: worker.value, enterprise_id: session.enterprise }),
      changeSets(),
    ])
    items.value = [...xs, ...r.items]
    total.value = r.total + xs.length
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    loading.value = false
  }
}

function open(row: Draft) {
  if (row.ext_status) {
    router.push(row.link)
    return
  }
  cur.value = row
  for (const k of Object.keys(edit)) delete edit[k]
  for (const k of row.editable) edit[k] = JSON.parse(JSON.stringify(row.payload[k] ?? null))
  note.value = ''
  show.value = true
}

async function review(action: 'approve' | 'reject') {
  if (!cur.value) return
  saving.value = true
  try {
    const payload: Record<string, any> = {}
    if (action === 'approve') for (const k of cur.value.editable) payload[k] = edit[k]
    const d = await api.post<Draft>(`/api/ai/drafts/${cur.value.id}/review`, { action, payload, note: note.value })
    ElMessage.success(action === 'approve' ? t('已批准') : t('已驳回'))
    cur.value = d
    const i = items.value.findIndex((x) => x.id === d.id)
    if (i >= 0) {
      if (status.value === 'pending') {
        items.value.splice(i, 1)
        total.value--
        const next = items.value[i] ?? items.value[i - 1]
        if (next) open(next)
        else show.value = false
      } else items.value[i] = d
    }
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.meta { margin-bottom: 14px; }
.block { margin-bottom: 14px; }
.prose { white-space: pre-wrap; line-height: 1.8; background: var(--sl-surface-2); border: 1px solid var(--sl-border); border-radius: 6px; padding: 12px 14px; }
.json { background: var(--sl-surface-2); border: 1px solid var(--sl-border); border-radius: 6px; padding: 10px; font-size: 12px; overflow: auto; }
.actions { display: flex; gap: 8px; align-items: center; }
</style>
