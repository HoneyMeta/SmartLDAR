<template>
  <div class="page">
    <PageHead>
      <h2>{{ t('法规知识库') }}</h2>
      <span class="muted small">{{ t('内置 {p0} 条，来自参数库和整理的要点；本单位资料 {p1} 份', { p0: builtin, p1: docs.length }) }}</span>
    </PageHead>
    <div class="grid two">
      <div class="card">
        <h3>{{ t('检索') }}</h3>
        <el-input v-model="q" :placeholder="t('例如：GB 31570 泄漏认定浓度、延迟修复、不可达')" clearable @keydown.enter="search">
          <template #append><el-button :icon="Search" :loading="searching" @click="search" /></template>
        </el-input>
        <div class="hits">
          <div v-for="h in hits" :key="h.id" class="hit">
            <div class="h-head">
              <b>{{ h.source }}</b> <span>{{ h.clause }}</span>
              <el-tag v-if="!h.builtin" size="small" effect="plain">{{ t('本单位资料') }}</el-tag>
              <span class="spacer" />
              <span class="muted small">{{ h.doc }}</span>
            </div>
            <div class="h-text small">{{ h.text }}</div>
          </div>
          <el-empty v-if="searched && !hits.length" :description="t('没有找到相关条目')" :image-size="60" />
        </div>
        <p class="small muted">{{ t('条目为标准摘录或摘要，标准原文以官方发布文本为准。助手回答法规问题时从这里检索并标注出处。') }}</p>
      </div>
      <div class="card">
        <div class="toolbar">
          <h3 style="margin: 0">{{ t('本单位资料') }}</h3>
          <span class="spacer" style="flex: 1" />
          <el-button v-if="can('admin.settings')" type="primary" :icon="Upload" @click="dlg = true">{{ t('上传') }}</el-button>
        </div>
        <el-table :data="docs" size="small">
          <el-table-column :label="t('标题')" prop="title" min-width="180" />
          <el-table-column :label="t('文号/来源')" prop="source" min-width="120" />
          <el-table-column :label="t('条目')" prop="chunks" width="60" align="right" />
          <el-table-column :label="t('上传时间')" prop="created_at" width="140" />
          <el-table-column v-if="can('admin.settings')" width="60">
            <template #default="{ row }"><el-button link type="danger" @click="remove(row)">{{ t('删除') }}</el-button></template>
          </el-table-column>
        </el-table>
        <p class="small muted">{{ t('可上传企业制度、地方标准、主管部门通知等（.txt、.md、.docx）。按条款切分后只在本单位内检索。') }}</p>
      </div>
    </div>

    <el-dialog v-model="dlg" :title="t('上传资料')" width="480px">
      <el-form label-position="top">
        <el-form-item :label="t('文件')" required>
          <input type="file" accept=".txt,.md,.docx" @change="pick" />
        </el-form-item>
        <el-form-item :label="t('标题')"><el-input v-model="form.title" :placeholder="t('默认用文件名')" /></el-form-item>
        <el-form-item :label="t('文号/来源')"><el-input v-model="form.source" :placeholder="t('例如：豫环办〔2026〕12号')" /></el-form-item>
        <el-form-item :label="t('链接')"><el-input v-model="form.url" placeholder="https://" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dlg = false">{{ t('取消') }}</el-button>
        <el-button type="primary" :loading="uploading" :disabled="!file" @click="upload">{{ t('上传') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Upload } from '@element-plus/icons-vue'
import { api, errMsg } from '@/api'
import { can } from '@/store'
import { t } from '@/i18n'
import PageHead from '@/components/PageHead.vue'

interface Hit { id: string; doc: string; source: string; clause: string; text: string; builtin: boolean }
interface Doc { id: string; title: string; source: string; url: string; chunks: number; created_at: string }

const q = ref('')
const hits = ref<Hit[]>([])
const builtin = ref(0)
const searching = ref(false)
const searched = ref(false)
const docs = ref<Doc[]>([])
const dlg = ref(false)
const file = ref<File | null>(null)
const form = reactive({ title: '', source: '', url: '' })
const uploading = ref(false)

async function search() {
  searching.value = true
  try {
    const r = await api.get<{ items: Hit[]; builtin: number }>('/api/kb/search', { q: q.value, k: 10 })
    hits.value = r.items
    builtin.value = r.builtin
    searched.value = !!q.value.trim()
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    searching.value = false
  }
}

async function loadDocs() {
  try {
    docs.value = (await api.get<{ items: Doc[] }>('/api/kb/docs')).items
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}

function pick(e: Event) {
  file.value = (e.target as HTMLInputElement).files?.[0] ?? null
}

async function upload() {
  if (!file.value) return
  uploading.value = true
  try {
    const fd = new FormData()
    fd.append('file', file.value, file.value.name)
    fd.append('title', form.title)
    fd.append('source', form.source)
    fd.append('url', form.url)
    const r = await api.post<{ chunks: number }>('/api/kb/docs', fd)
    ElMessage.success(t('已入库，切分为 {p0} 条', { p0: r.chunks }))
    dlg.value = false
    file.value = null
    Object.assign(form, { title: '', source: '', url: '' })
    loadDocs()
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    uploading.value = false
  }
}

async function remove(d: Doc) {
  try {
    await ElMessageBox.confirm(t('删除“{p0}”？删除后助手不再引用它。', { p0: d.title }), t('删除资料'), { type: 'warning' })
  } catch {
    return
  }
  try {
    await api.del(`/api/kb/docs/${d.id}`)
    loadDocs()
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}

onMounted(() => {
  search()
  loadDocs()
})
</script>

<style scoped>
.two { grid-template-columns: minmax(0, 3fr) minmax(0, 2fr); }
@media (max-width: 1100px) { .two { grid-template-columns: 1fr; } }
.hits { margin: 12px 0; display: flex; flex-direction: column; gap: 10px; max-height: calc(100vh - 330px); overflow-y: auto; }
.hit { border: 1px solid var(--sl-border); border-radius: 6px; padding: 10px 12px; }
.h-head { display: flex; align-items: center; gap: 6px; margin-bottom: 4px; }
.h-head .spacer { flex: 1; }
.h-text { white-space: pre-wrap; line-height: 1.65; }
</style>
