<template>
  <div class="page" v-if="g">
    <PageHead>
      <el-button text :icon="ArrowLeft" @click="router.push({ path: '/groups', query: { unit: g.group.unit_id } })" />
      <h2 class="mono">{{ g.group.code }}</h2>
      <span class="muted">{{ g.group.unit?.code }} {{ g.group.unit?.name }}<template v-if="g.group.area"> / {{ g.group.area }}</template><template v-if="g.group.floor"> / {{ g.group.floor }}</template></span>
      <el-tag v-if="g.group.unit?.standard" size="small" effect="plain">{{ label(g.group.unit.standard) }}</el-tag>
      <span class="spacer" />
      <el-upload v-if="can('ledger.write')" :show-file-list="false" accept="image/jpeg,image/png,image/webp" :http-request="uploadPhoto">
        <el-button :loading="uploading" :icon="Upload">{{ activePhoto ? t('更换照片（新版本）') : t('上传照片') }}</el-button>
      </el-upload>
      <el-button v-if="can('ledger.write')" @click="groupForm = true">{{ t('编辑群组') }}</el-button>
    </PageHead>
    <div class="card" style="margin-bottom: 16px">
      <el-descriptions :column="4" size="small">
        <el-descriptions-item :label="t('标签号')">{{ g.group.tag_no || '—' }}</el-descriptions-item>
        <el-descriptions-item :label="t('定位设备')">{{ g.group.locate_equipment || '—' }} {{ g.group.direction }}</el-descriptions-item>
        <el-descriptions-item :label="t('物料')">{{ g.group.material || '—' }}</el-descriptions-item>
        <el-descriptions-item :label="t('工艺描述')">{{ g.group.process_desc || '—' }}</el-descriptions-item>
        <el-descriptions-item :label="t('密封点')">{{ t('{p0} 个', { p0: livePoints.length }) }}<span v-if="removedCount" class="muted">{{ t('（另有已移除 {p0}）', { p0: removedCount }) }}</span></el-descriptions-item>
        <el-descriptions-item :label="t('未修复泄漏')"><span :class="{ leak: g.open_leaks.length }">{{ g.open_leaks.length }}</span></el-descriptions-item>
        <el-descriptions-item :label="t('照片版本')">{{ g.photos.length }}</el-descriptions-item>
      </el-descriptions>
    </div>
    <el-tabs v-model="tab">
      <el-tab-pane :label="t('标点')" name="mark">
        <div v-if="activePhoto" class="card">
          <div v-if="photoChoices.length > 1" class="toolbar">
            <span class="small muted">{{ t('照片') }}</span>
            <el-select v-model="photoId" size="small" style="width: 260px">
              <el-option v-for="p in photoChoices" :key="p.id" :label="t('第 {p0} 版 · {p1}{p2}', { p0: p.version, p1: p.kind === 'detail' ? t('局部') : t('全景'), p2: p.status === 'retired' ? t('（已替换）') : '' })" :value="p.id" />
            </el-select>
          </div>
          <MarkingEditor :group-id="g.group.id" :group-code="g.group.code" :photo="activePhoto" :points="g.points" :default-medium="defaultMedium"
            :editable="can('ledger.write') && activePhoto.status === 'active'" :open-leak-points="g.open_leaks" :unplaced="unplaced" :focus="String(route.query.point ?? '')"
            @saved="load" @edit="editPoint" />
        </div>
        <el-empty v-else :description="t('还没有照片。上传群组全景照片后即可标点。')" />
      </el-tab-pane>
      <el-tab-pane :label="t('密封点清单（{p0}）', { p0: livePoints.length })" name="list">
        <div class="card" style="padding: 0">
          <el-table :data="g.points" size="small" :row-class-name="({ row }: any) => (row.removed ? 'muted' : '')" @row-click="(r: any) => editPoint(r.id)">
            <el-table-column :label="t('编号')" min-width="210"><template #default="{ row }"><span class="mono">{{ row.code }}</span></template></el-table-column>
            <el-table-column :label="t('类型')" width="150"><template #default="{ row }">{{ label(row.component) }}</template></el-table-column>
            <el-table-column :label="t('物料状态')" width="170"><template #default="{ row }">{{ label(row.medium) }}</template></el-table-column>
            <el-table-column :label="t('物料')" prop="material" width="140" />
            <el-table-column :label="t('可达')" width="70"><template #default="{ row }">{{ row.accessible ? t('是') : t('否') }}</template></el-table-column>
            <el-table-column :label="t('状态')" width="110">
              <template #default="{ row }">
                <span v-if="row.removed" class="muted">{{ t('已移除') }}</span>
                <span v-else-if="g.open_leaks.includes(row.id)" class="leak">{{ t('泄漏未修复') }}</span>
                <span v-else-if="row.x == null">{{ t('未标位置') }}</span>
                <el-tag v-if="row.exempt_reason && !row.removed" size="small" type="info" effect="plain" :title="label(row.exempt_reason) + '：' + row.exempt_evidence">{{ t('登记豁免') }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column :label="t('检测周期')" width="190">
              <template #default="{ row }">
                <template v-if="g.cycles[row.id]">
                  <span>{{ t('{p0} 个月', { p0: g.cycles[row.id].extended ? g.cycles[row.id].longer : g.cycles[row.id].months }) }}</span>
                  <el-tag v-if="g.cycles[row.id].longer" size="small" :type="g.cycles[row.id].extended ? 'success' : 'info'" effect="plain" style="margin-left: 6px" :title="cycleHint(g.cycles[row.id])">
                    {{ g.cycles[row.id].extended ? t('可延长') : t('无泄漏 {p0}/{p1}', { p0: Math.min(g.cycles[row.id].clean, g.cycles[row.id].after), p1: g.cycles[row.id].after }) }}
                  </el-tag>
                  <div v-if="g.cycles[row.id].due" class="small" :class="g.cycles[row.id].overdue ? 'leak' : 'muted'">{{ t('最迟 {p0} 检测', { p0: g.cycles[row.id].due }) }}</div>
                </template>
              </template>
            </el-table-column>
            <el-table-column :label="t('来源')" width="80"><template #default="{ row }">{{ { manual: t('手工'), ai: 'AI', import: t('导入') }[row.origin as string] }}</template></el-table-column>
            <el-table-column :label="t('建档时间')" width="150"><template #default="{ row }"><span class="mono small">{{ fmtTime(row.created_at) }}</span></template></el-table-column>
          </el-table>
        </div>
      </el-tab-pane>
      <el-tab-pane :label="t('照片版本（{p0}）', { p0: g.photos.length })" name="photos">
        <div class="photos">
          <div v-for="p in g.photos" :key="p.id" class="photo card">
            <img :src="thumbURL(p.file_sha256, 360)" alt="" @click="photoId = p.id; tab = 'mark'" />
            <div class="small">{{ t('第 {p0} 版 · {p1} ·', { p0: p.version, p1: p.kind === 'detail' ? t('局部') : t('全景') }) }} <span :class="p.status === 'active' ? 'ok' : 'muted'">{{ p.status === 'active' ? t('在用') : t('已替换') }}</span></div>
            <div class="small muted">{{ fmtTime(p.created_at) }} · {{ p.width }}×{{ p.height }}</div>
            <div v-if="p.scope_note" class="small muted">{{ p.scope_note }}</div>
          </div>
        </div>
      </el-tab-pane>
    </el-tabs>
    <EntityForm v-if="session.entities.point_group" v-model="groupForm" :entity="session.entities.point_group" :row="groupRow" @saved="load" />
    <EntityForm v-if="session.entities.point" v-model="pointForm" :entity="session.entities.point" :row="pointRow" @saved="load" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, type UploadRequestOptions } from 'element-plus'
import { ArrowLeft, Upload } from '@element-plus/icons-vue'
import MarkingEditor from '@/components/MarkingEditor.vue'
import EntityForm from '@/components/EntityForm.vue'
import { api, errMsg } from '@/api'
import { session, can } from '@/store'
import { label } from '@/labels'
import { fmtTime, thumbURL } from '@/format'
import { t } from '@/i18n'
import PageHead from '@/components/PageHead.vue'

const route = useRoute()
const router = useRouter()
const g = ref<any>(null)
const tab = ref('mark')
const photoId = ref('')
const uploading = ref(false)
const groupForm = ref(false)
const groupRow = ref<any>(null)
const pointForm = ref(false)
const pointRow = ref<any>(null)
const defaultMedium = ref('light_liquid')

const photoChoices = computed(() => (g.value?.photos ?? []) as any[])
const activePhoto = computed(() => photoChoices.value.find((p) => p.id === photoId.value) ?? null)
const livePoints = computed(() => (g.value?.points ?? []).filter((p: any) => !p.removed))
const removedCount = computed(() => (g.value?.points ?? []).length - livePoints.value.length)
const cycleHint = (c: any) => t('连续 {p0} 个检测周期没有泄漏的，检测周期可以从 {p1} 个月延长到 {p2} 个月（{p3}）', { p0: c.after, p1: c.months, p2: c.longer, p3: c.ref })
const unplaced = computed(() => livePoints.value.filter((p: any) => p.photo_id !== photoId.value || p.x == null))

async function load() {
  try {
    g.value = await api.get(`/api/groups/${route.params.id}`)
    const active = g.value.photos.find((p: any) => p.status === 'active' && p.kind === 'overview') ?? g.value.photos[0]
    if (!photoChoices.value.some((p) => p.id === photoId.value)) photoId.value = active?.id ?? ''
    if (g.value.group.material_id) {
      const m = await api.get(`/api/e/material/${g.value.group.material_id}`).catch(() => null)
      if (m?.state) defaultMedium.value = m.state
    }
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}

async function uploadPhoto(opt: UploadRequestOptions) {
  uploading.value = true
  try {
    const f = await api.upload(opt.file)
    if (!f.width) throw new Error(t('无法识别图片尺寸，请上传 JPEG、PNG 或 WebP 照片'))
    const r = await api.post(`/api/groups/${route.params.id}/photos`, { sha256: f.sha256, kind: 'overview' })
    photoId.value = r.id
    ElMessage.success(t('已上传第 {p0} 版照片。旧照片上的点保留原位置，需要时请在新照片上重新标点。', { p0: r.version }))
    await load()
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    uploading.value = false
  }
}

watch(groupForm, async (o) => {
  if (o) groupRow.value = await api.get(`/api/e/point_group/${route.params.id}`)
})

async function editPoint(id: string) {
  pointRow.value = await api.get(`/api/e/point/${id}`)
  pointForm.value = true
}

onMounted(load)
</script>

<style scoped>
.photos { display: grid; grid-template-columns: repeat(auto-fill, minmax(240px, 1fr)); gap: 12px; }
.photo img { width: 100%; border-radius: 4px; cursor: pointer; display: block; margin-bottom: 6px; }
.photo.card + .photo.card { margin-top: 0; }
</style>
