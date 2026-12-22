<template>
  <div class="page">
    <PageHead>
      <h2>{{ t('自定义报表') }}</h2>
      <el-tag type="warning" effect="plain" size="small">{{ t('自定义报表，非法定口径') }}</el-tag>
      <span class="spacer" />
      <router-link v-if="can('admin.settings')" to="/ext" class="small">{{ t('二开变更集') }} →</router-link>
    </PageHead>
    <div class="grid" style="grid-template-columns: 240px minmax(0, 1fr); align-items: start">
      <div class="card list" v-loading="loadingList">
        <div v-for="r in reports" :key="r.name" class="rep" :class="{ on: r.name === name }" @click="router.push('/ext/reports/' + r.name)">
          <div>{{ title(r) }}</div>
          <div class="small muted">
            {{ entityLabel(r.from) }}<el-tag v-if="r.skill" size="small" effect="plain" style="margin-left: 6px">{{ t('助手可用') }}</el-tag>
          </div>
        </div>
        <el-empty v-if="!loadingList && !reports.length" :image-size="60" :description="t('还没有自定义报表')" />
      </div>
      <div class="card" style="padding: 0" v-loading="running">
        <template v-if="result">
          <div class="head">
            <b>{{ title(result) }}</b>
            <span class="small muted">{{ session.enterprise ? enterpriseName : t('全部企业') }} · {{ t('{p0} 行', { p0: result.rows.length }) }} · {{ result.ms }} ms</span>
            <span class="spacer" />
            <el-button size="small" :disabled="!result.rows.length" @click="exportCsv">{{ t('导出 CSV') }}</el-button>
            <el-button size="small" @click="run">{{ t('刷新') }}</el-button>
          </div>
          <div v-if="result.truncated" class="notice" style="margin: 0 12px 10px">{{ t('只显示前 {p0} 行', { p0: result.rows.length }) }}</div>
          <el-table :data="result.rows" size="small" max-height="calc(100vh - 230px)">
            <el-table-column v-for="c in result.columns" :key="c.key" :label="c.label" :align="c.kind === 'measure' ? 'right' : 'left'" min-width="120" sortable :sort-by="c.key">
              <template #default="{ row }"><span :class="{ muted: row[c.key] == null && c.kind === 'group' }">{{ cellText(c, row[c.key]) }}</span></template>
            </el-table-column>
          </el-table>
          <el-empty v-if="!result.rows.length" :description="t('没有数据')" />
        </template>
        <div v-else-if="error" class="notice" style="margin: 12px">{{ error }}</div>
        <el-empty v-else-if="!running" :description="t('选择左侧的报表')" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, errMsg } from '@/api'
import { session, can } from '@/store'
import { isEn, t } from '@/i18n'
import { type ReportColumn, type ReportResult, entityLabel, cellText } from '@/ext'
import PageHead from '@/components/PageHead.vue'

interface Info { name: string; title: string; title_en?: string; from: string; columns: ReportColumn[]; skill?: string }

const route = useRoute()
const router = useRouter()
const reports = ref<Info[]>([])
const loadingList = ref(false)
const running = ref(false)
const result = ref<ReportResult | null>(null)
const error = ref('')
const name = computed(() => String(route.params.name ?? ''))
const enterpriseName = computed(() => session.enterprises.find((e) => e.id === session.enterprise)?.name ?? '')
const title = (r: { title: string; title_en?: string }) => (isEn && r.title_en ? r.title_en : r.title)

async function run() {
  if (!name.value) return
  running.value = true
  error.value = ''
  try {
    result.value = await api.get<ReportResult>(`/api/ext/reports/${name.value}`, { enterprise_id: session.enterprise })
  } catch (e) {
    result.value = null
    error.value = errMsg(e)
  } finally {
    running.value = false
  }
}

function exportCsv() {
  const r = result.value
  if (!r) return
  const esc = (s: string) => (/[",\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s)
  const lines = [r.columns.map((c) => esc(c.label)).join(',')]
  for (const row of r.rows) lines.push(r.columns.map((c) => esc(row[c.key] == null ? '' : String(row[c.key]))).join(','))
  lines.push(esc(t('自定义报表，非法定口径')))
  const blob = new Blob(['\ufeff' + lines.join('\n')], { type: 'text/csv;charset=utf-8' })
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = `${r.name}.csv`
  a.click()
  URL.revokeObjectURL(a.href)
}

onMounted(async () => {
  loadingList.value = true
  try {
    reports.value = (await api.get<{ items: Info[] }>('/api/ext/reports')).items
  } catch (e) {
    error.value = errMsg(e)
  } finally {
    loadingList.value = false
  }
  if (!name.value && reports.value.length) {
    router.replace('/ext/reports/' + reports.value[0].name)
    return
  }
  await run()
})
</script>

<style scoped>
.list { padding: 6px; }
.rep { padding: 8px 10px; border-radius: 6px; cursor: pointer; }
.rep:hover { background: var(--sl-surface-2); }
.rep.on { background: var(--el-color-primary-light-9); }
.head { display: flex; align-items: center; gap: 10px; padding: 12px; }
.head .spacer { flex: 1; }
</style>
