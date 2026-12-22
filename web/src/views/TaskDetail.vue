<template>
  <div class="page" v-if="task">
    <PageHead>
      <el-button text :icon="ArrowLeft" @click="router.push('/plans')" />
      <h2>{{ task.name }}</h2>
      <el-tag size="small" effect="plain">{{ label(task.kind) }}</el-tag>
      <el-tag size="small" :type="task.status === 'done' ? 'success' : 'info'">{{ label(task.status) }}</el-tag>
      <span class="muted small">{{ t('{p0} · 截止 {p1}', { p0: task.plan_id__label, p1: fmtDate(task.due_on) }) }}</span>
      <span class="spacer" />
      <span class="small">{{ t('已检 {p0} / {p1}', { p0: doneCount, p1: points.length }) }}</span>
      <el-progress :percentage="points.length ? Math.round((doneCount / points.length) * 100) : 0" style="width: 160px" />
    </PageHead>
    <div v-if="can('report.make')" class="toolbar">
      <span class="small muted">{{ t('本任务检测报告') }}</span>
      <TemplatePrint kind="detection" :params="{ task_id: task.id }" size="small" />
    </div>
    <div class="toolbar">
      <el-radio-group v-model="filter" size="small">
        <el-radio-button value="all">{{ t('全部') }}</el-radio-button>
        <el-radio-button value="todo">{{ t('未检') }}</el-radio-button>
        <el-radio-button value="leak">{{ t('泄漏') }}</el-radio-button>
        <el-radio-button value="inacc">{{ t('不可达') }}</el-radio-button>
      </el-radio-group>
      <el-input v-model="q" size="small" :placeholder="t('编号')" clearable style="width: 200px" />
      <span class="muted small">{{ t('现场检测请使用移动端（直连仪器，离线可用）。此处用于补录与查看。') }}</span>
    </div>
    <div class="card" style="padding: 0">
      <el-table :data="shown" size="small" height="calc(100vh - 250px)">
        <el-table-column :label="t('序')" prop="seq" width="60" />
        <el-table-column :label="t('密封点编号')" min-width="220">
          <template #default="{ row }"><router-link :to="`/groups/${row.group_id}?point=${row.point_id}`" class="mono">{{ row.code }}</router-link></template>
        </el-table-column>
        <el-table-column :label="t('类型')" width="150"><template #default="{ row }">{{ label(row.component) }}</template></el-table-column>
        <el-table-column :label="t('物料状态')" width="160"><template #default="{ row }">{{ label(row.medium) }}</template></el-table-column>
        <el-table-column :label="t('可达')" width="60"><template #default="{ row }">{{ row.accessible ? '' : t('否') }}</template></el-table-column>
        <el-table-column :label="t('泄漏检测值')" width="110" align="right">
          <template #default="{ row }"><span v-if="row.last" :class="{ leak: row.last.is_leak }" class="mono">{{ fmtNum(row.last.sv) }}</span></template>
        </el-table-column>
        <el-table-column :label="t('检测时间')" width="160"><template #default="{ row }"><span v-if="row.last" class="mono small">{{ fmtTime(row.last.started_at, true) }}</span></template></el-table-column>
        <el-table-column :label="t('检测人员')" width="120"><template #default="{ row }">{{ row.last?.detector }}</template></el-table-column>
        <el-table-column v-if="can('detect.write')" label="" width="90" fixed="right">
          <template #default="{ row }">
            <el-button v-if="row.accessible" link type="primary" @click="entry(row)">{{ row.last ? t('再录') : t('录入') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>
    <DetectionEntry v-model="entryOpen" :point="entryPoint" :task-id="task.id" :kind="task.kind === 'visual' ? 'visual' : task.kind" :title="t('录入检测结果')" @saved="load" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft } from '@element-plus/icons-vue'
import DetectionEntry from '@/components/DetectionEntry.vue'
import TemplatePrint from '@/components/TemplatePrint.vue'
import { api } from '@/api'
import { can } from '@/store'
import { label } from '@/labels'
import { fmtDate, fmtNum, fmtTime } from '@/format'
import { t } from '@/i18n'
import PageHead from '@/components/PageHead.vue'

const route = useRoute()
const router = useRouter()
const task = ref<any>(null)
const points = ref<any[]>([])
const filter = ref('all')
const q = ref('')
const entryOpen = ref(false)
const entryPoint = ref<any>(null)

const doneCount = computed(() => points.value.filter((p) => p.last).length)
const shown = computed(() =>
  points.value.filter((p) => {
    if (q.value && !p.code.includes(q.value.trim())) return false
    if (filter.value === 'todo') return !p.last && p.accessible
    if (filter.value === 'leak') return p.last?.is_leak
    if (filter.value === 'inacc') return !p.accessible
    return true
  }),
)

async function load() {
  const id = String(route.params.id)
  const [t, p] = await Promise.all([api.get(`/api/e/detect_task/${id}`), api.get(`/api/tasks/${id}/points`)])
  task.value = t
  points.value = p.items
}

function entry(row: any) {
  entryPoint.value = { id: row.point_id, code: row.code }
  entryOpen.value = true
}

onMounted(load)
</script>
