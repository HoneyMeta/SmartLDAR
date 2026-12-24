<template>
  <div class="page">
    <PageHead>
      <h2>{{ t('报告与导出') }}</h2>
      <el-select v-model="ent" :placeholder="t('选择企业')" filterable style="width: 240px">
        <el-option v-for="e in session.enterprises" :key="e.id" :label="e.name" :value="e.id" />
      </el-select>
      <el-input-number v-model="year" :min="2020" :max="2100" :controls="false" style="width: 90px" />
      <el-button :disabled="!ent" :loading="loading" @click="load">{{ t('刷新统计') }}</el-button>
    </PageHead>

    <div class="grid" style="grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); margin-bottom: 16px">
      <div class="card">
        <h3>{{ t('密封点台账') }}</h3>
        <p class="muted small">{{ t('HJ 1230 修改单附录 B：表 B.1 基础台账、表 B.2 检测台账（{p0} 年）、表 B.3 未接触工艺介质台账，一个 Excel 文件三张表。', { p0: year }) }}</p>
        <el-button type="primary" :disabled="!ent" @click="download('ledger.xlsx')">{{ t('下载台账（Excel）') }}</el-button>
      </div>
      <div class="card">
        <h3>{{ t('年度 LDAR 报告') }}</h3>
        <p class="muted small">{{ t('HJ 1230 第 9.2 条与表 D.3：企业信息、装置统计、类型统计、未修复泄漏点、排放核算、质控与数据来源。数字全部由记录取数。') }}</p>
        <el-button type="primary" :disabled="!ent || !can('report.make')" @click="download('annual.docx')">{{ t('下载 Word') }}</el-button>
        <el-button :disabled="!ent || !can('report.make')" :loading="pdfLoading" @click="downloadPdf">{{ t('下载 PDF') }}</el-button>
      </div>
      <div v-if="tplInfo?.can.detection" class="card">
        <h3>{{ t('检测报告') }}</h3>
        <p class="muted small">{{ t('按 Word 模板出一个期间的检测报告：受控点数、检测点次、泄漏点清单、所用仪器和检测人员，数字全部由记录取数。按任务出报告在检测任务页。') }}</p>
        <el-date-picker v-model="range" type="daterange" value-format="YYYY-MM-DD" :start-placeholder="t('起')" :end-placeholder="t('止')" style="width: 260px; margin-bottom: 8px" />
        <TemplatePrint kind="detection" :params="{ enterprise_id: ent, from: range?.[0], to: range?.[1] }" :disabled="!ent || !range" />
        <div class="help"><router-link to="/admin/templates">{{ t('报告模板与资质章') }} →</router-link></div>
      </div>
      <div v-if="tplInfo?.can.qc_records" class="card">
        <h3>{{ t('仪器与本底记录') }}</h3>
        <p class="muted small">{{ t('期间内的仪器检查、环境本底和气象记录。未指定企业的仪器检查，只有当天该仪器在本企业检测过才列入。') }}</p>
        <el-date-picker v-model="range" type="daterange" value-format="YYYY-MM-DD" :start-placeholder="t('起')" :end-placeholder="t('止')" style="width: 260px; margin-bottom: 8px" />
        <TemplatePrint kind="qc_records" :params="{ enterprise_id: ent, from: range?.[0], to: range?.[1] }" :disabled="!ent || !range" />
      </div>
      <component :is="pro.RegExport" v-if="pro.RegExport && tplInfo?.can.detection" :ent="ent" />
      <div v-if="can('ledger.write')" class="card">
        <h3>{{ t('台账导入') }}</h3>
        <p class="muted small">{{ t('按表头对列（与表 B.1 同名的列），先预览后导入；有错误的行一律不写入。物料须已在物料库建档。') }}</p>
        <div style="display: flex; gap: 8px; flex-wrap: wrap">
          <el-upload :show-file-list="false" accept=".xlsx" :auto-upload="false" :disabled="!ent" :on-change="pick">
            <el-button :disabled="!ent">{{ t('选择 Excel 文件预览') }}</el-button>
          </el-upload>
          <el-upload :show-file-list="false" accept=".xlsx" :auto-upload="false" :disabled="!ent" :on-change="pickOwn">
            <el-button :disabled="!ent" :icon="MagicStick">{{ t('列名不同的表格') }}</el-button>
          </el-upload>
        </div>
      </div>
      <HistoryImport :ent="ent" @changed="load" />
    </div>

    <el-dialog v-model="mapDlg" :title="t('对应列：{p0}', { p0: ownName })" width="760px" top="6vh">
      <template v-if="mapData">
        <div class="toolbar">
          <span class="small muted">{{ t('工作表“{p0}”，第 {p1} 行是表头，下面 {p2} 行数据', { p0: mapData.sample.sheet, p1: mapData.sample.header_row + 1, p2: mapData.sample.rows }) }}</span>
          <span style="flex: 1" />
          <el-button v-if="aiOn" :icon="MagicStick" :loading="mapping" @click="aiMap">{{ t('AI 识别列') }}</el-button>
        </div>
        <div v-if="mapNotes" class="notice" style="margin-bottom: 8px">{{ t('AI 说明：') }}{{ mapNotes }}</div>
        <el-table :data="mapData.fields" size="small" max-height="46vh">
          <el-table-column :label="t('标准列（表 B.1）')" width="190">
            <template #default="{ row }">{{ t(row.name) }}<span v-if="row.required" class="leak"> *</span></template>
          </el-table-column>
          <el-table-column :label="t('你的表格中的列')" min-width="280">
            <template #default="{ row }">
              <el-select :model-value="colOf(row.field)" clearable filterable :placeholder="t('不导入')" style="width: 100%" @update:model-value="(v: number | '') => setCol(row.field, v)">
                <el-option v-for="(h, j) in mapData.sample.headers" :key="j" :value="j" :label="colLabel(j)" />
              </el-select>
            </template>
          </el-table-column>
          <el-table-column :label="t('取值对应')" min-width="230">
            <template #default="{ row }">
              <template v-if="row.kind !== 'text' && colOf(row.field) !== ''">
                <div v-for="v in valuesOf(row.field)" :key="v" class="vmap">
                  <span class="small">{{ v }}</span> →
                  <el-select size="small" :model-value="valueMap(row.field, v)" :placeholder="t('原样')" clearable style="width: 130px" @update:model-value="(c: string) => setValue(row.field, v, c)">
                    <el-option v-for="o in choices(row.kind)" :key="o.value" :value="o.value" :label="o.label" />
                  </el-select>
                </div>
              </template>
            </template>
          </el-table-column>
        </el-table>
        <p class="small muted">{{ t('只做列和取值的对应，单元格内容原样搬到标准表；转换后照常预览，有错误的行不会写入。') }}</p>
      </template>
      <template #footer>
        <span v-if="missingNames.length" class="leak small" style="margin-right: 12px">{{ t('还缺：{p0}', { p0: missingNames.join(listSep) }) }}</span>
        <el-button @click="mapDlg = false">{{ t('取消') }}</el-button>
        <el-button type="primary" :disabled="missingNames.length > 0" :loading="converting" @click="convert">{{ t('转换并预览') }}</el-button>
      </template>
    </el-dialog>

    <div v-if="imp" class="card" style="margin-bottom: 16px">
      <div style="display: flex; align-items: center; gap: 8px; margin-bottom: 8px; flex-wrap: wrap">
        <h3 style="margin: 0">{{ t('导入预览') }}</h3>
        <span class="muted small">{{ t('工作表“{p0}” · {p1}', { p0: imp.sheet, p1: fileName }) }}</span>
        <el-tag v-for="(n, k) in imp.summary" :key="k" size="small" :type="String(k) === 'error' ? 'danger' : String(k) === 'create' ? 'success' : 'info'">{{ actionName(String(k)) }} {{ n }}</el-tag>
        <span class="spacer" />
        <el-button v-if="!imp.committed" type="primary" :disabled="!!imp.summary.error || !file" :loading="importing" @click="commit">{{ t('确认导入') }}</el-button>
        <StatusText v-else kind="ok">{{ t('已导入') }}</StatusText>
      </div>
      <div class="small" :class="imp.summary.error ? 'leak' : 'muted'" style="margin-bottom: 8px">{{ imp.message }}</div>
      <el-table :data="impRows" size="small" max-height="360">
        <el-table-column :label="t('行')" prop="row" width="60" />
        <el-table-column :label="t('处理')" width="90"><template #default="{ row }">{{ actionName(row.action) }}</template></el-table-column>
        <el-table-column :label="t('密封点编号')" min-width="220"><template #default="{ row }"><span class="mono">{{ row.code }}</span></template></el-table-column>
        <el-table-column :label="t('说明')" min-width="360">
          <template #default="{ row }">
            <div v-for="e in row.errors ?? []" :key="e" class="leak small">{{ e }}</div>
            <div v-for="w in row.warnings ?? []" :key="w" class="muted small">{{ w }}</div>
          </template>
        </el-table-column>
      </el-table>
      <el-radio-group v-model="impFilter" size="small" style="margin-top: 8px">
        <el-radio-button value="problem">{{ t('只看错误和提示') }}</el-radio-button>
        <el-radio-button value="all">{{ t('全部行') }}</el-radio-button>
      </el-radio-group>
    </div>

    <div v-if="a" class="card" style="padding: 0">
      <div style="padding: 12px 16px 0; display: flex; align-items: baseline; gap: 8px">
        <h3 style="margin: 0">{{ t('{p0} 年度 LDAR 统计', { p0: year }) }}</h3>
        <span class="muted small">{{ t('表 D.3 · 受控密封点数截至 {p0}', { p0: asOf }) }}</span>
      </div>
      <el-table :data="[...a.units, a.total]" size="small" style="margin-top: 8px">
        <el-table-column :label="t('装置名称')" min-width="180"><template #default="{ row }">{{ t(row.name) }}</template></el-table-column>
        <el-table-column :label="t('受控密封点数 a')" prop="controlled" align="right" min-width="100" />
        <el-table-column :label="t('检测密封点次 b')" prop="detected" align="right" min-width="100" />
        <el-table-column :label="t('泄漏点次 c')" prop="leaks" align="right" min-width="80" />
        <el-table-column :label="t('≥10000 点次 d')" prop="severe" align="right" min-width="90" />
        <el-table-column :label="t('多次 ≥10000 e')" prop="recurring" align="right" min-width="90" />
        <el-table-column :label="t('平均泄漏率 f')" align="right" min-width="90"><template #default="{ row }">{{ pct(row.leaks, row.detected) }}</template></el-table-column>
        <el-table-column :label="t('严重泄漏率 g')" align="right" min-width="90"><template #default="{ row }">{{ pct(row.severe, row.detected) }}</template></el-table-column>
        <el-table-column :label="t('累计修复')" prop="repaired" align="right" min-width="80" />
        <el-table-column :label="t('累计延迟修复')" prop="delayed" align="right" min-width="90" />
        <el-table-column :label="t('实际年排放量 kg')" align="right" min-width="110"><template #default="{ row }">{{ row.emission_kg == null ? '—' : row.emission_kg.toFixed(2) }}</template></el-table-column>
      </el-table>
      <div class="help" style="padding: 8px 16px 12px">
        {{ t('f = c / b，g = d / b。') }}{{ a.emission ? (a.emission.kind === 'annual' ? t('排放量取自年度核算。') : t('排放量取自暂估核算，年终以年度核算为准。')) : t('本年度尚未核算排放量。') }}
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import dayjs from 'dayjs'
import { ElMessage } from 'element-plus'
import type { UploadFile } from 'element-plus'
import StatusText from '@/components/StatusText.vue'
import TemplatePrint from '@/components/TemplatePrint.vue'
import { reportTemplates } from '@/templates'
import { api, errMsg, saveFile } from '@/api'
import { session, can } from '@/store'
import { t, tMsg, listSep } from '@/i18n'
import { label } from '@/labels'
import { MagicStick } from '@element-plus/icons-vue'
import pro from '@pro'
import PageHead from '@/components/PageHead.vue'
import HistoryImport from '@/components/HistoryImport.vue'

const ent = ref(session.enterprise || (session.enterprises.length === 1 ? session.enterprises[0].id : ''))
const year = ref(new Date().getFullYear())
const range = ref<[string, string] | null>([dayjs().startOf('year').format('YYYY-MM-DD'), dayjs().format('YYYY-MM-DD')])
const tplInfo = ref<any>(null)
reportTemplates()
  .then((r) => (tplInfo.value = r))
  .catch(() => null)
const a = ref<any>(null)
const loading = ref(false)
const pdfLoading = ref(false)
const imp = ref<any>(null)
const file = ref<File | null>(null)
const fileName = ref('')
const importing = ref(false)
const impFilter = ref<'problem' | 'all'>('problem')

const asOf = computed(() => (a.value ? dayjs(a.value.as_of).subtract(1, 'second').format('YYYY-MM-DD') : ''))
const impRows = computed(() => (imp.value?.rows ?? []).filter((r: any) => impFilter.value === 'all' || r.errors?.length || r.warnings?.length))
const pct = (x: number, y: number) => (y ? ((x * 100) / y).toFixed(2) + '%' : '—')
const actionName = (k: string) =>
  ({ create: t('新建'), update: t('更新'), unchanged: t('无变化'), skip: t('跳过'), error: t('错误'), area_created: t('新建区域'), floor_created: t('新建楼层'), group_created: t('新建群组') })[k] ?? k

async function load() {
  if (!ent.value) return
  loading.value = true
  try {
    a.value = await api.get('/api/reports/annual', { enterprise_id: ent.value, year: year.value })
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    loading.value = false
  }
}
watch([ent, year], load, { immediate: true })

function url(kind: string) {
  return `/api/reports/${kind}?enterprise_id=${encodeURIComponent(ent.value)}&year=${year.value}`
}
function download(kind: string) {
  const link = document.createElement('a')
  link.href = url(kind)
  link.click()
}
async function downloadPdf() {
  // The PDF takes a few seconds (LibreOffice); fetch it so errors show as messages instead of a broken tab.
  pdfLoading.value = true
  try {
    const res = await fetch(url('annual.pdf'), { credentials: 'same-origin' })
    if (!res.ok) {
      const body = await res.json().catch(() => null)
      throw new Error(body?.error?.message ?? `HTTP ${res.status}`)
    }
    const blob = await res.blob()
    const name = decodeURIComponent((res.headers.get('Content-Disposition') ?? '').split("''")[1] ?? 'report.pdf')
    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = name
    link.click()
    setTimeout(() => URL.revokeObjectURL(link.href), 10000)
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    pdfLoading.value = false
  }
}

// Non-standard sheets: map columns (AI suggestion or by hand), convert to 表 B.1, then preview.
const aiOn = computed(() => !!session.health?.ai && can('ai.use'))
const mapDlg = ref(false)
const ownFile = ref<File | null>(null)
const ownName = ref('')
const mapData = ref<any>(null)
const mapNotes = ref('')
const mapping = ref(false)
const converting = ref(false)
const colOf = (f: string): number | '' => mapData.value?.mapping.columns?.[f] ?? ''
function setCol(f: string, v: number | '') {
  const cols = mapData.value.mapping.columns
  if (v === '' || v === undefined || v === null) delete cols[f]
  else {
    for (const k of Object.keys(cols)) if (cols[k] === v) delete cols[k]
    cols[f] = v
  }
}
function colLabel(j: number) {
  const h = mapData.value.sample.headers[j] || t('（无表头）')
  const ex = (mapData.value.sample.samples ?? []).map((r: string[]) => r[j]).filter(Boolean).slice(0, 2)
  return `${t('第 {p0} 列', { p0: j + 1 })}：${h}${ex.length ? ' · ' + ex.join(listSep) : ''}`
}
const valuesOf = (f: string): string[] => ((mapData.value?.sample.values ?? {})[String(colOf(f))] ?? []).slice().sort()
const valueMap = (f: string, v: string) => mapData.value?.mapping.values?.[f]?.[v] || ''
function setValue(f: string, v: string, c: string) {
  const vals = (mapData.value.mapping.values[f] ??= {})
  if (c) vals[v] = c
  else delete vals[v]
}
function choices(kind: string) {
  if (kind === 'component') return ['pump', 'compressor', 'agitator', 'valve', 'relief', 'sampling', 'open_ended', 'flange', 'connector', 'other'].map((c) => ({ value: c, label: label(c) }))
  if (kind === 'medium') return ['gas', 'light_liquid', 'heavy_liquid'].map((c) => ({ value: c, label: label(c) }))
  return [{ value: '是', label: t('是') }, { value: '否', label: t('否') }]
}
const missingNames = computed(() => (mapData.value?.fields ?? []).filter((f: any) => f.required && colOf(f.field) === '').map((f: any) => t(f.name)))
function ownForm() {
  const fd = new FormData()
  fd.append('enterprise_id', ent.value)
  fd.append('file', ownFile.value!)
  return fd
}
async function pickOwn(f: UploadFile) {
  if (!f.raw) return
  ownFile.value = f.raw
  ownName.value = f.name
  mapNotes.value = ''
  try {
    mapData.value = await api.post('/api/import/ledger/sample', ownForm())
    mapDlg.value = true
    if (aiOn.value && mapData.value.missing.length) aiMap()
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}
async function aiMap() {
  mapping.value = true
  try {
    const r = await api.post('/api/import/ledger/ai-map', ownForm())
    mapData.value = { ...mapData.value, mapping: r.mapping, missing: r.missing }
    mapNotes.value = r.notes
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    mapping.value = false
  }
}
async function convert() {
  converting.value = true
  try {
    const fd = ownForm()
    fd.append('mapping', JSON.stringify(mapData.value.mapping))
    const res = await fetch('/api/import/ledger/convert', { method: 'POST', body: fd, credentials: 'same-origin', headers: { 'X-SmartLDAR': '1' } })
    if (!res.ok) {
      const body = await res.json().catch(() => null)
      throw new Error(tMsg(body?.error?.message ?? `HTTP ${res.status}`))
    }
    const blob = await res.blob()
    file.value = new File([blob], ownName.value.replace(/\.xlsx$/i, '') + t('（已转换）') + '.xlsx', { type: blob.type })
    fileName.value = file.value.name
    mapDlg.value = false
    await send(false)
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    converting.value = false
  }
}

async function send(commit: boolean) {
  if (!file.value) return
  const fd = new FormData()
  fd.append('enterprise_id', ent.value)
  fd.append('file', file.value)
  if (commit) fd.append('commit', '1')
  imp.value = await api.post('/api/import/ledger', fd)
}
async function pick(f: UploadFile) {
  if (!f.raw) return
  file.value = f.raw
  fileName.value = f.name
  try {
    await send(false)
  } catch (e) {
    imp.value = null
    ElMessage.error(errMsg(e))
  }
}
async function commit() {
  importing.value = true
  try {
    await send(true)
    if (imp.value?.committed) {
      ElMessage.success(t('已导入'))
      load()
    }
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    importing.value = false
  }
}
</script>

<style scoped>
.vmap { display: flex; align-items: center; gap: 6px; margin: 2px 0; }
</style>
