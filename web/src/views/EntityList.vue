<template>
  <div class="page" v-if="entity">
    <PageHead>
      <h2>{{ entity.label }}</h2>
      <span class="muted small">{{ t('{p0} 条', { p0: total }) }}</span>
      <span class="spacer" />
      <el-input v-if="hasSearch" v-model="q" :placeholder="t('搜索')" clearable style="width: 220px" @keyup.enter="reload(1)" @clear="reload(1)" />
      <el-checkbox v-if="entity.archive" v-model="showArchived" @change="reload(1)">{{ t('含已归档') }}</el-checkbox>
      <el-button v-if="canCreate && entity.name === 'unit'" @click="tplOpen = true">{{ t('从模板新建') }}</el-button>
      <el-button v-if="canCreate" type="primary" @click="openForm(null)">{{ t('新建') }}</el-button>
    </PageHead>
    <div v-if="activeFilters.length" class="toolbar">
      <el-tag v-for="f in activeFilters" :key="f.key" closable @close="dropFilter(f.key)">{{ f.label }}{{ colon }}{{ f.value }}</el-tag>
    </div>
    <div class="card" style="padding: 0">
      <el-table :data="rows" v-loading="loading" stripe @row-click="onRow" :row-class-name="rowClass" style="width: 100%">
        <el-table-column v-for="f in columns" :key="f.name" :label="f.label" :min-width="colWidth(f)" :sortable="false">
          <template #default="{ row }">
            <span v-if="f.type === 'bool'">{{ row[f.name] ? t('是') : '' }}</span>
            <span v-else-if="f.type === 'ref'">{{ row[f.name + '__label'] ?? '' }}</span>
            <span v-else-if="f.type === 'enum'">{{ label(row[f.name]) }}</span>
            <span v-else-if="f.type === 'datetime'" class="mono small">{{ fmtTime(row[f.name], entity.name === 'detection') }}</span>
            <span v-else-if="f.type === 'date'" class="mono small">{{ fmtDate(row[f.name]) }}</span>
            <span v-else-if="f.type === 'json'" class="mono small">{{ short(row[f.name]) }}</span>
            <span v-else-if="f.type === 'uuids'">{{ (row[f.name] ?? []).length || '' }}</span>
            <span v-else-if="f.type === 'tags'" class="small">{{ (row[f.name] ?? []).join(listSep) }}</span>
            <span v-else-if="f.name === 'sv' || f.name === 'reading'" :class="{ leak: row.is_leak && f.name === 'sv' }" class="mono">{{ fmtNum(row[f.name]) }}</span>
            <span v-else :class="{ mono: f.name === 'code' }">{{ row[f.name] }}</span>
          </template>
        </el-table-column>
        <el-table-column v-if="canUpdate || canDelete" label="" width="120" fixed="right">
          <template #default="{ row }">
            <el-button v-if="canUpdate" link type="primary" @click.stop="openForm(row)">{{ t('编辑') }}</el-button>
            <el-popconfirm v-if="canDelete" :title="entity.archive ? t('归档后不再出现在列表中，可勾选“含已归档”查看。确定？') : t('确定删除？')" @confirm="remove(row)">
              <template #reference>
                <el-button link type="danger" @click.stop>{{ entity.archive ? t('归档') : t('删除') }}</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
      <div style="padding: 10px 12px; display: flex; justify-content: flex-end">
        <el-pagination v-model:current-page="page" :page-size="size" :total="total" layout="prev, pager, next" @current-change="reload" />
      </div>
    </div>
    <EntityForm v-model="formOpen" :entity="entity" :row="editRow" :defaults="defaults" @saved="reload(page)" />
    <UnitFromTemplate v-if="entity.name === 'unit' && canCreate" v-model="tplOpen" @saved="reload(1)" />
    <el-drawer v-model="drawer" :title="entity.label" size="520px">
      <el-descriptions v-if="current" :column="1" border size="small">
        <el-descriptions-item v-for="f in entity.fields" :key="f.name" :label="f.label">
          <span v-if="f.type === 'ref'">{{ current[f.name + '__label'] ?? current[f.name] }}</span>
          <span v-else-if="f.type === 'bool'">{{ current[f.name] ? t('是') : t('否') }}</span>
          <span v-else-if="f.type === 'enum'">{{ label(current[f.name]) }}</span>
          <span v-else-if="f.type === 'datetime'" class="mono">{{ fmtTime(current[f.name], true) }}</span>
          <pre v-else-if="f.type === 'json'" class="mono small" style="margin: 0; white-space: pre-wrap">{{ JSON.stringify(current[f.name], null, 1) }}</pre>
          <span v-else>{{ current[f.name] }}</span>
        </el-descriptions-item>
      </el-descriptions>
      <div v-if="entity.name === 'detection' && current && !current.voided && can('detect.void')" style="margin-top: 16px">
        <el-button type="danger" plain @click="voidDetection">{{ t('作废这条记录') }}</el-button>
        <div class="help">{{ t('检测记录不能修改或删除。作废须说明原因，记录保留在台账中并标记为作废。') }}</div>
      </div>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import EntityForm from '@/components/EntityForm.vue'
import UnitFromTemplate from '@/components/UnitFromTemplate.vue'
import { api, errMsg } from '@/api'
import { session, can, type Field } from '@/store'
import { label } from '@/labels'
import { fmtTime, fmtDate, fmtNum } from '@/format'
import { t, colon, listSep } from '@/i18n'
import PageHead from '@/components/PageHead.vue'

const route = useRoute()
const router = useRouter()
const entity = computed(() => session.entities[String(route.params.entity)])
const rows = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const size = 50
const q = ref('')
const loading = ref(false)
const showArchived = ref(false)
const formOpen = ref(false)
const tplOpen = ref(false)
const editRow = ref<any>(null)
const drawer = ref(false)
const current = ref<any>(null)

const columns = computed(() => entity.value.fields.filter((f) => f.list && !f.hidden && !(f.name === 'enterprise_id' && session.enterprise)))
const hasSearch = computed(() => entity.value.fields.some((f) => f.search))
const canCreate = computed(() => !entity.value.no_create && can(entity.value.write_perm))
const canUpdate = computed(() => !entity.value.no_update && can(entity.value.write_perm))
const canDelete = computed(() => !entity.value.no_delete && can(entity.value.write_perm))
const hasEnterprise = computed(() => entity.value.fields.some((f) => f.name === 'enterprise_id'))

const routeFilters = computed(() => {
  const out: Record<string, string> = {}
  for (const [k, v] of Object.entries(route.query)) if (k.startsWith('f.') && typeof v === 'string') out[k] = v
  return out
})
const activeFilters = computed(() =>
  Object.entries(routeFilters.value).map(([k, v]) => {
    const f = entity.value.fields.find((x) => x.name === k.slice(2))
    return { key: k, label: f?.label ?? k.slice(2), value: f?.type === 'enum' || f?.type === 'bool' ? label(v) : v.length > 20 ? t('已选') : v }
  }),
)
const defaults = computed(() => Object.fromEntries(Object.entries(routeFilters.value).map(([k, v]) => [k.slice(2), v])))

function colWidth(f: Field) {
  if (f.type === 'datetime') return entity.value.name === 'detection' ? 170 : 150
  if (f.type === 'bool') return 70
  if (f.name === 'code' || f.ref === 'point' || f.ref === 'group') return 210
  if (f.type === 'json') return 220
  return 120
}

function short(v: unknown) {
  if (v == null) return ''
  const s = JSON.stringify(v)
  return s.length > 60 ? s.slice(0, 60) + '…' : s
}

function rowClass({ row }: { row: any }) {
  return row.voided || row.archived || row.removed ? 'muted' : ''
}

async function reload(p = 1) {
  page.value = p
  loading.value = true
  try {
    const params: Record<string, unknown> = { page: p, size, q: q.value, all: showArchived.value ? 1 : undefined, ...routeFilters.value }
    if (hasEnterprise.value && session.enterprise) params['f.enterprise_id'] = session.enterprise
    const r = await api.get<{ items: any[]; total: number }>(`/api/e/${entity.value.name}`, params)
    rows.value = r.items
    total.value = r.total
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    loading.value = false
  }
}

function dropFilter(k: string) {
  const qy = { ...route.query }
  delete qy[k]
  router.replace({ query: qy })
}

function openForm(row: any) {
  editRow.value = row
  formOpen.value = true
}

async function remove(row: any) {
  try {
    await api.del(`/api/e/${entity.value.name}/${row.id}`)
    ElMessage.success(entity.value.archive ? t('已归档') : t('已删除'))
    reload(page.value)
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}

function onRow(row: any) {
  const n = entity.value.name
  if (n === 'point_group') return router.push(`/groups/${row.id}`)
  if (n === 'point') return router.push(`/groups/${row.group_id}?point=${row.id}`)
  if (n === 'detect_task') return router.push(`/tasks/${row.id}`)
  if (n === 'repair') return router.push(`/repairs/${row.id}`)
  if (n === 'emission_run') return router.push(`/emission?run=${row.id}`)
  if (n === 'unit') return router.push(`/groups?unit=${row.id}`)
  current.value = row
  drawer.value = true
}

async function voidDetection() {
  try {
    const { value } = await ElMessageBox.prompt(t('作废原因（必填，将记入审计日志）'), t('作废检测记录'), { inputValidator: (v) => !!v?.trim() || t('请填写原因') })
    await api.post(`/api/detections/${current.value.id}/void`, { reason: value })
    ElMessage.success(t('已作废'))
    drawer.value = false
    reload(page.value)
  } catch (e) {
    if (e !== 'cancel' && e !== 'close') ElMessage.error(errMsg(e))
  }
}

onMounted(() => entity.value && reload(1))
</script>
