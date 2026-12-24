<template>
  <div v-if="canImport || canVoid" class="card">
    <h3>{{ t('历史检测记录导入') }}</h3>
    <p class="muted small">{{ t('把以往年度的检测记录（表 B.2 格式的 Excel）带进来，用于核算和自查。先预览后导入；数值和时间照原表，系统不补、不改，每条都标明“表格导入”。') }}</p>
    <div style="display: flex; gap: 8px; flex-wrap: wrap">
      <el-button :disabled="!ent" @click="show">{{ canImport ? t('导入检测记录') : t('已导入的批次') }}</el-button>
      <el-button v-if="canImport" @click="template">{{ t('下载空白表') }}</el-button>
    </div>

    <el-dialog v-model="open" :title="t('历史检测记录导入')" width="980px" top="5vh" :close-on-click-modal="false">
      <el-tabs v-model="tab">
        <el-tab-pane v-if="canImport" name="new" :label="t('导入')">
          <div class="toolbar">
            <el-upload :show-file-list="false" accept=".xlsx" :auto-upload="false" :disabled="busy" :on-change="pick">
              <el-button :type="res ? 'default' : 'primary'" :loading="busy && !committing">{{ res ? t('换一个文件') : t('选择 Excel 文件预览') }}</el-button>
            </el-upload>
            <span v-if="!res" class="small muted">{{ t('密封点须已在台账里；检测开始时间必须有时刻。一次最多 10 万行、30 MB。') }}</span>
            <span v-else class="small muted">{{ t('工作表“{p0}” · {p1}', { p0: res.sheet, p1: file?.name }) }}<template v-if="res.first_at"> · {{ period(res.first_at, res.last_at) }}</template></span>
          </div>

          <template v-if="res">
            <div class="tags">
              <el-tag v-for="s in counts" :key="s.key" :type="s.type" size="small">{{ s.name }} {{ s.n }}</el-tag>
            </div>
            <div class="small" :class="res.summary.error ? 'leak' : 'muted'" style="margin: 8px 0">{{ message }}</div>
            <div v-for="n in res.notes ?? []" :key="n" class="notice" style="margin-bottom: 8px">{{ n }}</div>
            <template v-if="res.sample?.length">
              <div class="small" style="margin-bottom: 4px"><b>{{ t('前几条读成这样，请核对各列有没有对错位置：') }}</b></div>
              <el-table :data="res.sample" size="small" style="margin-bottom: 12px">
                <el-table-column :label="t('行')" prop="row" width="50" />
                <el-table-column :label="t('密封点编号')" min-width="180"><template #default="{ row }"><span class="mono">{{ row.code }}</span></template></el-table-column>
                <el-table-column :label="t('检测开始')" width="175"><template #default="{ row }">{{ dayjs(row.started_at).format('YYYY-MM-DD HH:mm:ss') }}</template></el-table-column>
                <el-table-column :label="t('检测人')" prop="detector" width="95" show-overflow-tooltip />
                <el-table-column :label="t('仪器')" min-width="160" show-overflow-tooltip><template #default="{ row }">{{ [row.model, row.serial].filter(Boolean).join(' / ') || '—' }}</template></el-table-column>
                <el-table-column :label="t('示值')" align="right" width="80"><template #default="{ row }">{{ row.reading ?? '—' }}</template></el-table-column>
                <el-table-column :label="t('本底值')" align="right" width="95"><template #default="{ row }">{{ row.background ?? '—' }}</template></el-table-column>
                <el-table-column :label="t('泄漏检测值')" align="right" width="100"><template #default="{ row }">{{ row.sv ?? '—' }}</template></el-table-column>
              </el-table>
            </template>
            <template v-if="res.rows.length">
              <el-table :data="res.rows" size="small" max-height="30vh">
                <el-table-column :label="t('行')" prop="row" width="70" />
                <el-table-column :label="t('处理')" width="80"><template #default="{ row }">{{ actions[row.action] ?? row.action }}</template></el-table-column>
                <el-table-column :label="t('密封点编号')" min-width="200"><template #default="{ row }"><span class="mono">{{ row.code }}</span></template></el-table-column>
                <el-table-column :label="t('说明')" min-width="440">
                  <template #default="{ row }">
                    <div v-for="e in row.errors ?? []" :key="e" class="leak small">{{ e }}</div>
                    <div v-for="w in row.warnings ?? []" :key="w" class="muted small">{{ w }}</div>
                  </template>
                </el-table-column>
              </el-table>
              <div v-if="res.truncated" class="small muted" style="margin-top: 6px">{{ t('只列出前 {p0} 行，另有 {p1} 行也有错误或提示。', { p0: res.rows.length, p1: res.truncated }) }}</div>
            </template>

            <el-form v-if="ready" label-position="top" style="margin-top: 14px">
              <div class="two">
                <el-form-item :label="t('原检测单位')" required>
                  <el-input v-model="provider" maxlength="100" :placeholder="t('当时做检测的单位；自行检测填本企业')" />
                </el-form-item>
                <el-form-item :label="t('备注')">
                  <el-input v-model="note" maxlength="300" :placeholder="t('如 原始记录的存放位置')" />
                </el-form-item>
              </div>
              <div class="decl">
                <el-checkbox v-model="checks">{{ t('我已核对当日仪器检查（示值检查、漂移核查）的原始记录，结果合格') }}</el-checkbox>
                <p class="small muted">{{ t('不勾选时，这些记录在自查 C4 中不合格，按平均排放系数法核算。') }}</p>
                <el-checkbox v-if="res.summary.leak" v-model="substantive">{{ t('表中的修复完成时间都是实质性维修的完成时间') }}</el-checkbox>
                <p v-if="res.summary.leak" class="small muted">{{ t('不勾选时，复测合格也不用来缩短泄漏时间（修改单 10.1）。') }}</p>
                <p class="small muted">{{ t('以上声明连同您的姓名记入审计日志，并写入自查结果。拿不准就不要勾选。') }}</p>
              </div>
            </el-form>
          </template>
        </el-tab-pane>

        <el-tab-pane name="list" :label="t('已导入的批次')">
          <el-table :data="batches" size="small" max-height="56vh" :empty-text="t('还没有导入过')">
            <el-table-column :label="t('导入时间')" width="150"><template #default="{ row }">{{ time(row.created_at) }}<div class="small muted">{{ row.created_by_name }}</div></template></el-table-column>
            <el-table-column :label="t('原检测单位')" min-width="150"><template #default="{ row }">{{ row.provider }}<div v-if="row.note" class="small muted">{{ row.note }}</div></template></el-table-column>
            <el-table-column :label="t('文件')" min-width="170"><template #default="{ row }"><span class="small">{{ row.file_name }}</span></template></el-table-column>
            <el-table-column :label="t('检测期间')" width="190"><template #default="{ row }">{{ period(row.first_at, row.last_at) }}</template></el-table-column>
            <el-table-column :label="t('记录')" prop="records" align="right" width="80" />
            <el-table-column :label="t('泄漏')" prop="leaks" align="right" width="70" />
            <el-table-column width="150">
              <template #default="{ row }">
                <template v-if="row.voided"><StatusText kind="off">{{ t('已撤销') }}</StatusText><div class="small muted">{{ row.void_reason }}</div></template>
                <el-button v-else-if="canVoid" link type="danger" @click="undo(row)">{{ t('撤销这批') }}</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
      <template #footer>
        <el-button @click="open = false">{{ t('关闭') }}</el-button>
        <el-button v-if="tab === 'new' && ready" type="primary" :disabled="!provider.trim()" :loading="committing" @click="commit">{{ t('导入 {p0} 条检测记录', { p0: res.summary.create }) }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
// Past detection records from a sheet in the layout of 表 B.2: preview, declarations, import,
// and the list of batches with the option to void one as a whole.
import { computed, ref, watch } from 'vue'
import dayjs from 'dayjs'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { UploadFile } from 'element-plus'
import StatusText from '@/components/StatusText.vue'
import { api, errMsg, saveFile } from '@/api'
import { can } from '@/store'
import { t, tMsg } from '@/i18n'

const props = defineProps<{ ent: string }>()
const emit = defineEmits<{ changed: [] }>()

// Importing changes the ledger's history, taking a batch back voids detections: different rights.
const canImport = computed(() => can('ledger.write') && can('qc.review'))
const canVoid = computed(() => can('detect.void') && can('qc.review'))
const open = ref(false)
const tab = ref<'new' | 'list'>('new')
const file = ref<File | null>(null)
const res = ref<any>(null)
const busy = ref(false)
const committing = ref(false)
const provider = ref('')
const note = ref('')
const checks = ref(false)
const substantive = ref(false)
const batches = ref<any[]>([])

const actions: Record<string, string> = { create: t('新建'), unchanged: t('无变化'), skip: t('跳过'), error: t('错误') }
const counts = computed(() => {
  const s = res.value?.summary ?? {}
  const list: { key: string; name: string; type: 'success' | 'info' | 'danger' | 'warning' }[] = [
    { key: 'error', name: t('错误'), type: 'danger' },
    { key: 'create', name: t('检测记录'), type: 'success' },
    { key: 'leak', name: t('其中泄漏'), type: 'warning' },
    { key: 'retest', name: t('复测'), type: 'info' },
    { key: 'mismatch', name: t('检测值对不上'), type: 'warning' },
    { key: 'unchanged', name: t('系统里已有'), type: 'info' },
    { key: 'skip', name: t('不导入（目视）'), type: 'info' },
  ]
  return list.filter((x) => s[x.key]).map((x) => ({ ...x, n: s[x.key] }))
})
const ready = computed(() => !!res.value && !res.value.committed && !res.value.summary.error && res.value.summary.create > 0)
const message = computed(() => (res.value?.summary.error ? t('有 {p0} 行错误，改正后重新选择文件；没有写入任何数据。', { p0: res.value.summary.error }) : tMsg(res.value?.message ?? '')))

const time = (v: string) => dayjs(v).format('YYYY-MM-DD HH:mm')
const period = (a: string, b: string) => {
  const [x, y] = [dayjs(a).format('YYYY-MM-DD'), dayjs(b).format('YYYY-MM-DD')]
  return x === y ? x : `${x} ~ ${y}`
}

function reset() {
  file.value = null
  res.value = null
  provider.value = note.value = ''
  checks.value = substantive.value = false
}
watch(() => props.ent, reset)

async function show() {
  open.value = true
  tab.value = canImport.value ? 'new' : 'list'
  await loadBatches()
}
async function loadBatches() {
  try {
    batches.value = (await api.get('/api/import/detections', { enterprise_id: props.ent })).items ?? []
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}
async function template() {
  try {
    await saveFile('/api/import/detections/template.xlsx')
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}
async function send(write: boolean) {
  const fd = new FormData()
  fd.append('enterprise_id', props.ent)
  fd.append('provider', provider.value)
  fd.append('note', note.value)
  if (checks.value) fd.append('checks_confirmed', '1')
  if (substantive.value) fd.append('substantive_confirmed', '1')
  if (write) fd.append('commit', '1')
  fd.append('file', file.value!)
  return api.post('/api/import/detections', fd)
}
async function pick(f: UploadFile) {
  if (!f.raw) return
  // A new file is a new statement: the declarations never carry over.
  checks.value = substantive.value = false
  res.value = null
  file.value = f.raw
  busy.value = true
  try {
    res.value = await send(false)
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    busy.value = false
  }
}
async function commit() {
  committing.value = busy.value = true
  try {
    const r = await send(true)
    if (r.committed) {
      ElMessage.success(t('已导入 {p0} 条检测记录', { p0: r.summary.create }))
      reset()
      tab.value = 'list'
      await loadBatches()
      emit('changed')
    } else res.value = r // the ledger or the records changed since the preview
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    committing.value = busy.value = false
  }
}
async function undo(row: any) {
  let reason = ''
  try {
    const r = await ElMessageBox.prompt(t('这批 {p0} 条记录将全部作废，由它们开出的维修单一并取消；记录保留可查。请写明原因：', { p0: row.records }), t('撤销导入'), {
      inputValidator: (v) => !!v?.trim() || t('请填写原因'),
    })
    reason = r.value
  } catch {
    return
  }
  try {
    await api.post(`/api/import/detections/${row.id}/void`, { reason })
    ElMessage.success(t('已撤销'))
    await loadBatches()
    emit('changed')
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}
</script>

<style scoped>
.tags { display: flex; gap: 6px; flex-wrap: wrap; margin-top: 10px; }
.two { display: grid; grid-template-columns: 1fr 1fr; gap: 0 16px; }
.decl { border: 1px solid var(--sl-border); border-radius: 6px; padding: 10px 14px; }
.decl p { margin: 0 0 6px 22px; }
.decl p:last-child { margin: 8px 0 0; }
.decl :deep(.el-checkbox) { height: auto; white-space: normal; align-items: flex-start; }
@media (max-width: 700px) { .two { grid-template-columns: 1fr; } }
</style>
