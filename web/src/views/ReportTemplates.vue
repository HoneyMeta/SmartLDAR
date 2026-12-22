<template>
  <div class="page">
    <PageHead>
      <h2>{{ t('报告模板') }}</h2>
      <span class="muted small">{{ t('检测报告、维修工单、仪器与本底记录按 Word 模板生成：模板只决定版式，数字全部由记录取数。') }}</span>
      <span class="spacer" />
      <el-button v-if="info?.can.manage" type="primary" :icon="Upload" @click="openUpload">{{ t('上传模板') }}</el-button>
    </PageHead>

    <el-tabs v-if="info" v-model="kind">
      <el-tab-pane v-for="k in info.kinds" :key="k.key" :name="k.key" :label="kindName(k)">
        <div class="card" style="padding: 0">
          <el-table :data="itemsOf(k.key)" size="small">
            <el-table-column :label="t('模板')" min-width="260">
              <template #default="{ row }">
                <span>{{ templateName(row, info.kinds) }}</span>
                <el-tag v-if="row.default" size="small" type="success" style="margin-left: 6px">{{ t('默认') }}</el-tag>
                <el-tag v-if="row.archived" size="small" type="info" style="margin-left: 6px">{{ t('已停用') }}</el-tag>
                <div v-if="row.broken" class="leak small">{{ t('不可用：') }}{{ tMsg(row.broken) }}</div>
                <div v-if="row.origin" class="muted small">{{ row.origin }}<span v-if="row.license"> · {{ row.license }}</span></div>
              </template>
            </el-table-column>
            <el-table-column :label="t('来源')" width="190">
              <template #default="{ row }">
                <span v-if="row.source === 'builtin'">{{ t('内置') }}</span>
                <span v-else-if="row.source === 'pack'">{{ t('模板包 {p0}', { p0: row.pack_name || row.pack }) }}<el-tag v-if="!row.signed" size="small" type="warning" effect="plain" style="margin-left: 4px">{{ t('未签名') }}</el-tag></span>
                <span v-else>{{ t('本单位上传') }}</span>
              </template>
            </el-table-column>
            <el-table-column :label="t('占位符')" width="80" align="right">
              <template #default="{ row }">{{ row.placeholders?.length ?? 0 }}</template>
            </el-table-column>
            <el-table-column label="SHA-256" width="120">
              <template #default="{ row }"><span class="mono small" :title="row.sha256">{{ row.sha256?.slice(0, 12) }}</span></template>
            </el-table-column>
            <el-table-column :label="t('上传人')" width="170">
              <template #default="{ row }"><span v-if="row.created_at" class="small">{{ row.created_by }} {{ fmtDate(row.created_at) }}</span></template>
            </el-table-column>
            <el-table-column label="" width="210" fixed="right">
              <template #default="{ row }">
                <el-button v-if="info.can.manage && !row.default && !row.archived && !row.broken" link type="primary" @click="choose(row)">{{ t('设为默认') }}</el-button>
                <el-button v-if="!row.broken" link @click="download(row)">{{ t('下载') }}</el-button>
                <el-button v-if="info.can.manage && row.source === 'upload'" link :type="row.archived ? 'primary' : 'danger'" @click="archive(row, !row.archived)">
                  {{ row.archived ? t('恢复') : t('停用') }}
                </el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>

        <div class="card" style="margin-top: 12px">
          <h3>{{ t('数据字典') }}</h3>
          <ul class="small syntax">
            <li v-for="(x, i) in syntax" :key="i">{{ x }}</li>
          </ul>
          <el-table :data="k.fields" size="small" max-height="520">
            <el-table-column :label="t('占位符')" min-width="250">
              <template #default="{ row }">
                <span class="mono" :class="{ item: row.kind === 'item' }">{{ code(row) }}</span>
                <el-button link size="small" @click="copy(code(row))">{{ t('复制') }}</el-button>
              </template>
            </el-table-column>
            <el-table-column :label="t('含义')" min-width="220">
              <template #default="{ row }">{{ isEn ? row.label_en : row.label }}<span v-if="row.kind === 'list'" class="muted small"> {{ t('（列表）') }}</span></template>
            </el-table-column>
            <el-table-column :label="t('示例')" min-width="220">
              <template #default="{ row }"><span class="small muted">{{ row.example }}</span></template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>
    </el-tabs>

    <div v-if="info?.can.manage" class="card" style="margin-top: 12px">
      <h3>{{ t('资质章') }}</h3>
      <div class="seal-row">
        <div class="seal-box">
          <img v-if="sealUrl" :src="sealUrl" :alt="t('资质章')" />
          <span v-else class="muted small">{{ t('还没有上传资质章') }}</span>
        </div>
        <div>
          <div v-if="info.seal" class="small">{{ t('{p0}×{p1} 像素 · {p2} 更新于 {p3}', { p0: info.seal.width, p1: info.seal.height, p2: info.seal.updated_by, p3: fmtTime(info.seal.updated_at) }) }}</div>
          <div class="toolbar" style="margin-top: 8px">
            <el-button :icon="Upload" @click="sealInput?.click()">{{ info.seal ? t('更换') : t('上传') }}</el-button>
            <el-popconfirm v-if="info.seal" :title="t('删除后报告不能再加盖资质章，确定？')" @confirm="deleteSeal">
              <template #reference><el-button type="danger" plain>{{ t('删除') }}</el-button></template>
            </el-popconfirm>
            <input ref="sealInput" type="file" accept=".png,.jpg,.jpeg" style="display: none" @change="uploadSeal" />
          </div>
          <div class="help">{{ t('PNG 或 JPEG，16～2000 像素，建议透明底 PNG。图片存在数据库里，不进入文件库。只有拥有“加盖资质章”权限的账号能在报告上加盖，每次加盖都记入审计日志，含模板和输出文件的 SHA-256。') }}</div>
        </div>
      </div>
    </div>

    <el-dialog v-model="upDlg" :title="t('上传模板')" width="620px">
      <el-form label-width="110px">
        <el-form-item :label="t('报告种类')" required>
          <el-select v-model="up.kind" style="width: 100%">
            <el-option v-for="k in info?.kinds ?? []" :key="k.key" :value="k.key" :label="kindName(k)" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('模板名称')" required><el-input v-model="up.name" maxlength="100" /></el-form-item>
        <el-form-item :label="t('Word 文件')" required>
          <input type="file" accept=".docx" @change="(e: Event) => (up.file = (e.target as HTMLInputElement).files?.[0] ?? null)" />
          <div class="help">{{ t('.docx，上限 10 MB。可以先下载内置模板改版式，再上传。') }}</div>
        </el-form-item>
      </el-form>
      <div v-if="problems.length" class="problems">
        <div class="leak small"><b>{{ t('模板没有通过检查（{p0} 项）：', { p0: problems.length }) }}</b></div>
        <div v-for="(p, i) in problems" :key="i" class="small">
          <span v-if="p.part" class="mono muted">{{ p.part }}</span> {{ p.text ? t(p.text) : p.code }}<span v-if="p.detail" class="mono">{{ paren(p.detail) }}</span>
        </div>
      </div>
      <template #footer>
        <el-button @click="upDlg = false">{{ t('取消') }}</el-button>
        <el-button type="primary" :loading="busy" :disabled="!up.kind || !up.name.trim() || !up.file" @click="upload">{{ t('检查并上传') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Upload } from '@element-plus/icons-vue'
import { api, errMsg, saveFile, ApiError } from '@/api'
import { t, tMsg, isEn, paren } from '@/i18n'
import { fmtDate, fmtTime } from '@/format'
import { reportTemplates, kindName, templateName } from '@/templates'
import PageHead from '@/components/PageHead.vue'

const info = ref<any>(null)
const kind = ref('detection')
const sealUrl = ref('')
const sealInput = ref<HTMLInputElement | null>(null)
const upDlg = ref(false)
const busy = ref(false)
const up = reactive<{ kind: string; name: string; file: File | null }>({ kind: '', name: '', file: null })
const problems = ref<any[]>([])

const syntax = [
  t('单个取值写 {{键}}，例如 {{enterprise.name}}；写在正文、表格、页眉页脚、文本框里都可以。'),
  t('列表写在表格行里：{{#列表}} 放在第一行的开头，{{/列表}} 放在最后一行的结尾，中间的行按每条记录复制一次；行内用列表项的键和序号 {{n}}。列表为空时输出一行“无”。'),
  t('{{%seal}} 独占一个段落，是加盖资质章的位置；不勾选加盖时这个段落清空。'),
  t('上传时逐项检查：不接受宏、嵌入对象、外部链接、修订、批注和页码以外的域；不在字典里的键会列出来。上传后保存的是清理后的文件。'),
]

const itemsOf = (k: string) => (info.value?.items ?? []).filter((it: any) => it.kind === k)

function code(f: any) {
  if (f.kind === 'list') return `{{#${f.key}}} … {{/${f.key}}}`
  return `{{${f.key}}}`
}

async function copy(s: string) {
  try {
    await navigator.clipboard.writeText(s)
    ElMessage.success(t('已复制'))
  } catch {
    ElMessage.info(s)
  }
}

async function load() {
  info.value = await reportTemplates(true)
  await loadSeal()
}

async function loadSeal() {
  if (sealUrl.value) URL.revokeObjectURL(sealUrl.value)
  sealUrl.value = ''
  if (!info.value?.seal) return
  const res = await fetch('/api/report-templates/seal', { credentials: 'same-origin' })
  if (res.ok) sealUrl.value = URL.createObjectURL(await res.blob())
}

function openUpload() {
  Object.assign(up, { kind: kind.value, name: '', file: null })
  problems.value = []
  upDlg.value = true
}

async function upload() {
  if (!up.file) return
  busy.value = true
  problems.value = []
  try {
    const fd = new FormData()
    fd.append('kind', up.kind)
    fd.append('name', up.name.trim())
    fd.append('file', up.file, up.file.name)
    await api.post('/api/report-templates', fd)
    ElMessage.success(t('模板已通过检查并保存'))
    upDlg.value = false
    kind.value = up.kind
    await load()
  } catch (e) {
    if (e instanceof ApiError && e.problems?.length) problems.value = e.problems
    else ElMessage.error(errMsg(e))
  } finally {
    busy.value = false
  }
}

async function choose(row: any) {
  try {
    await api.put('/api/report-templates/default', { kind: row.kind, ref: row.ref })
    ElMessage.success(t('已设为默认'))
    await load()
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}

async function archive(row: any, archived: boolean) {
  try {
    await api.post(`/api/report-templates/${row.ref.slice('upload:'.length)}/archive`, { archived })
    ElMessage.success(archived ? t('已停用') : t('已恢复'))
    await load()
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}

async function download(row: any) {
  try {
    await saveFile('/api/report-templates/file', { ref: row.ref })
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}

async function uploadSeal(e: Event) {
  const input = e.target as HTMLInputElement
  const f = input.files?.[0]
  input.value = ''
  if (!f) return
  try {
    const fd = new FormData()
    fd.append('file', f, f.name)
    await api.put('/api/report-templates/seal', fd)
    ElMessage.success(t('资质章已保存'))
    await load()
  } catch (err) {
    ElMessage.error(errMsg(err))
  }
}

async function deleteSeal() {
  try {
    await api.del('/api/report-templates/seal')
    ElMessage.success(t('已删除'))
    await load()
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}

onMounted(() => load().catch((e) => ElMessage.error(errMsg(e))))
</script>

<style scoped>
.syntax {
  margin: 0 0 10px;
  padding-left: 18px;
  line-height: 1.7;
}
.item {
  padding-left: 18px;
}
.seal-row {
  display: flex;
  gap: 16px;
  align-items: flex-start;
}
.seal-box {
  width: 140px;
  height: 140px;
  border: 1px dashed var(--el-border-color);
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: repeating-conic-gradient(#f4f4f5 0% 25%, #fff 0% 50%) 50% / 16px 16px;
  flex: none;
}
.seal-box img {
  max-width: 128px;
  max-height: 128px;
}
.problems {
  border: 1px solid var(--el-color-danger-light-5);
  background: var(--el-color-danger-light-9);
  border-radius: 6px;
  padding: 8px 12px;
  max-height: 260px;
  overflow: auto;
  line-height: 1.7;
}
</style>
