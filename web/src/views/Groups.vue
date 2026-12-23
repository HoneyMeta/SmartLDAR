<template>
  <div class="page">
    <div class="layout">
      <div class="card tree">
        <div class="tree-head">
          <span style="font-weight: 600">{{ t('装置') }}</span>
          <span class="spacer" />
          <router-link v-if="can('ledger.write')" to="/e/unit" class="small">{{ t('管理') }}</router-link>
        </div>
        <el-tree :data="tree" node-key="id" :props="{ label: 'label', children: 'children' }" highlight-current :current-node-key="selKey" default-expand-all
          :expand-on-click-node="false" @node-click="pick" :empty-text="t('还没有装置')" />
      </div>
      <div class="main-col">
        <PageHead>
          <h2>{{ unit ? unit.code + ' ' + unit.name : t('全部群组') }}</h2>
          <el-tag v-if="unit" size="small" effect="plain">{{ label(unit.standard) }}</el-tag>
          <span class="spacer" />
          <el-input v-model="q" :placeholder="t('群组编号/标签号')" clearable style="width: 200px" @keyup.enter="reload(1)" @clear="reload(1)" />
          <el-button v-if="can('ledger.write')" type="primary" :disabled="!unit" @click="openCreate">{{ t('新建群组') }}</el-button>
        </PageHead>
        <div v-if="stats" class="grid kpi" style="margin-bottom: 12px">
          <div class="kpi-tile"><div class="k">{{ t('群组') }}</div><div class="v">{{ stats.groups }}</div></div>
          <div class="kpi-tile"><div class="k">{{ t('受控密封点') }}</div><div class="v">{{ stats.points }}</div></div>
          <div class="kpi-tile" :class="{ warn: stats.inaccessible_ratio > stats.ratio_limit }">
            <div class="k">{{ t('不可达比例') }}</div>
            <div class="v">{{ (stats.inaccessible_ratio * 100).toFixed(2) }}%</div>
            <div class="small muted" :title="stats.ratio_ref">{{ t('{p0} 个；新建装置不宜超过 3%', { p0: stats.inaccessible }) }}</div>
          </div>
          <div v-if="stats.exempt" class="kpi-tile"><div class="k">{{ t('登记豁免') }}</div><div class="v">{{ stats.exempt }}</div></div>
        </div>
        <div class="card" style="padding: 0">
          <el-table :data="rows" v-loading="loading" @row-click="(r: any) => router.push('/groups/' + r.id)" style="width: 100%">
            <el-table-column :label="t('群组编号')" min-width="190"><template #default="{ row }"><span class="mono">{{ row.code }}</span></template></el-table-column>
            <el-table-column :label="t('区域')" min-width="110"><template #default="{ row }">{{ row.area_id__label }}</template></el-table-column>
            <el-table-column :label="t('楼层/平台')" min-width="110"><template #default="{ row }">{{ row.floor_id__label }}</template></el-table-column>
            <el-table-column :label="t('标签号')" prop="tag_no" min-width="110" />
            <el-table-column :label="t('定位设备')" prop="locate_equipment" min-width="100" />
            <el-table-column :label="t('物料')" min-width="110"><template #default="{ row }">{{ row.material_id__label }}</template></el-table-column>
            <el-table-column :label="t('工艺描述')" prop="process_desc" min-width="140" />
          </el-table>
          <div style="padding: 10px 12px; display: flex; justify-content: flex-end">
            <el-pagination v-model:current-page="page" :page-size="50" :total="total" layout="total, prev, pager, next" @current-change="reload" />
          </div>
        </div>
      </div>
    </div>
    <el-dialog v-model="createOpen" :title="t('新建群组')" width="560px">
      <el-form :model="form" label-width="110px">
        <el-form-item :label="t('装置')"><span>{{ unit?.code }} {{ unit?.name }}</span></el-form-item>
        <el-form-item :label="t('区域')" required><RefSelect v-model="form.area_id" entity="area" :filters="{ unit_id: unit?.id ?? '' }" /></el-form-item>
        <el-form-item :label="t('楼层/平台')"><RefSelect v-model="form.floor_id" entity="floor" :filters="{ unit_id: unit?.id ?? '', area_id: form.area_id }" /></el-form-item>
        <el-form-item :label="t('物料')"><RefSelect v-model="form.material_id" entity="material" :filters="{ enterprise_id: unit?.enterprise_id ?? '' }" /></el-form-item>
        <el-form-item :label="t('标签号')"><el-input v-model="form.tag_no" :placeholder="t('现场挂牌、二维码或 NFC 编号')" /></el-form-item>
        <el-form-item :label="t('定位设备')"><el-input v-model="form.locate_equipment" :placeholder="t('如 P-101A、E-102')" /></el-form-item>
        <el-form-item :label="t('方位与距离')">
          <el-input v-model="form.direction" :placeholder="t('东/南/西/北')" style="width: 120px; margin-right: 8px" />
          <el-input-number v-model="form.distance_m" :controls="false" :min="0" :placeholder="t('米')" style="width: 120px" />
        </el-form-item>
        <el-form-item :label="t('工艺描述')"><el-input v-model="form.process_desc" /></el-form-item>
      </el-form>
      <div class="help">{{ t('群组编号按“装置-区域-楼层-流水号”自动生成；密封点编号在标点保存时生成。') }}</div>
      <template #footer>
        <el-button @click="createOpen = false">{{ t('取消') }}</el-button>
        <el-button type="primary" :loading="busy" @click="create">{{ t('创建并去标点') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import RefSelect from '@/components/RefSelect.vue'
import { api, errMsg } from '@/api'
import { session, can } from '@/store'
import { label } from '@/labels'
import { t } from '@/i18n'
import PageHead from '@/components/PageHead.vue'

const route = useRoute()
const router = useRouter()
const units = ref<any[]>([])
const areas = ref<any[]>([])
const rows = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const q = ref('')
const loading = ref(false)
const stats = ref<any>(null)
const selUnit = ref(String(route.query.unit ?? ''))
const selArea = ref(String(route.query.area ?? ''))
const createOpen = ref(false)
const busy = ref(false)
const form = reactive<any>({})

const unit = computed(() => units.value.find((u) => u.id === selUnit.value))
const selKey = computed(() => selArea.value || selUnit.value)
const tree = computed(() =>
  units.value.map((u) => ({
    id: u.id, label: `${u.code} ${u.name}`, unit: u.id,
    children: areas.value.filter((a) => a.unit_id === u.id).map((a) => ({ id: a.id, label: `${a.code} ${a.name}`, unit: u.id, area: a.id })),
  })),
)

async function loadTree() {
  const f = session.enterprise ? { 'f.enterprise_id': session.enterprise } : {}
  const [u, a] = await Promise.all([api.get('/api/e/unit', { size: 500, ...f }), api.get('/api/e/area', { size: 500, ...f })])
  units.value = u.items
  areas.value = a.items
  if (!selUnit.value && units.value.length) selUnit.value = units.value[0].id
}

async function reload(p = 1) {
  page.value = p
  loading.value = true
  try {
    const params: Record<string, unknown> = { page: p, size: 50, q: q.value }
    if (selUnit.value) params['f.unit_id'] = selUnit.value
    if (selArea.value) params['f.area_id'] = selArea.value
    if (session.enterprise) params['f.enterprise_id'] = session.enterprise
    const r = await api.get('/api/e/point_group', params)
    rows.value = r.items
    total.value = r.total
    stats.value = selUnit.value ? await api.get(`/api/units/${selUnit.value}/stats`).catch(() => null) : null
  } finally {
    loading.value = false
  }
}

function pick(n: any) {
  selUnit.value = n.unit
  selArea.value = n.area ?? ''
  router.replace({ query: { unit: selUnit.value, area: selArea.value || undefined } })
  reload(1)
}

function openCreate() {
  for (const k of Object.keys(form)) delete form[k]
  Object.assign(form, { area_id: selArea.value, floor_id: '', material_id: '', tag_no: '', locate_equipment: '', direction: '', distance_m: undefined, process_desc: '' })
  createOpen.value = true
}

async function create() {
  if (!form.area_id) return ElMessage.error(t('请选择区域'))
  busy.value = true
  try {
    const r = await api.post('/api/groups', { ...form, enterprise_id: unit.value.enterprise_id, unit_id: unit.value.id, distance_m: form.distance_m ?? null })
    ElMessage.success(t('已创建群组 {p0}', { p0: r.code }))
    router.push(`/groups/${r.id}`)
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    busy.value = false
  }
}

onMounted(async () => {
  await loadTree()
  reload(1)
})
</script>

<style scoped>
.layout { display: flex; gap: 16px; align-items: flex-start; }
.tree { width: 260px; flex-shrink: 0; }
.tree-head { display: flex; align-items: center; margin-bottom: 8px; }
.spacer { flex: 1; }
.main-col { flex: 1; min-width: 0; }
</style>
