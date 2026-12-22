<template>
  <div class="page">
    <PageHead>
      <h2>{{ t('标准与模板包') }}</h2>
      <span class="muted small">{{ t('参数库 {p0} · 已加载 {p1} 个包', { p0: version, p1: packs.length }) }}</span>
      <span class="spacer" />
      <el-button v-if="canInstall" type="primary" :icon="Upload" @click="dlg = true">{{ t('安装包') }}</el-button>
    </PageHead>
    <div class="card intro">
      <p>{{ t('标准包把地方标准和行业要求叠加在国家标准之上。企业在“台账 › 企业”中选用适用的地方标准后，每条规则都在装置执行的国家标准与这些地方标准之间就严取值：') }}</p>
      <el-table :data="rules" size="small" style="max-width: 760px">
        <el-table-column :label="t('规则')" prop="rule" width="160" />
        <el-table-column :label="t('就严方式')" prop="how" />
      </el-table>
      <p class="small muted">{{ t('包内每个数值都注明标准号和条款，并按官方发布的原文核对；尚未核对原文的要求列为“待核对”，只展示，不参与判定。') }}</p>
      <p class="small muted">{{ t('模板包不含任何标准取值，只带报告模板、装置模板（常见区域划分）和设备类别库。报告模板在“报告模板”页选用；装置模板在“台账 › 装置”里“从模板新建”时选用。') }}</p>
    </div>

    <el-empty v-if="!loading && !packs.length" :description="t('还没有加载标准包')" />
    <div v-for="p in packs" :key="p.key" class="card pack">
      <div class="p-head">
        <h3>{{ isEn && p.name_en ? p.name_en : p.name }}</h3>
        <el-tag size="small" effect="plain">{{ p.kind === 'province' ? t('地方标准') : p.kind === 'template' ? t('模板包') : t('行业要求') }}</el-tag>
        <el-tag v-if="p.region" size="small" type="info" effect="plain">{{ p.region }}</el-tag>
        <el-tag v-if="p.builtin" size="small" type="success" effect="plain">{{ t('内置') }}</el-tag>
        <el-tag v-else-if="p.signed" size="small" type="success" effect="plain">{{ t('已签名') }}</el-tag>
        <el-tag v-else size="small" type="warning" effect="plain">{{ t('未签名（自定义）') }}</el-tag>
        <span class="spacer" />
        <span class="muted small mono">v{{ p.version }}<span v-if="p.checked"> · {{ t('核对于 {p0}', { p0: p.checked }) }}</span></span>
        <el-button v-if="canInstall && !p.builtin" link type="danger" @click="uninstall(p)">{{ t('卸载') }}</el-button>
      </div>
      <p v-if="p.summary" class="small">{{ p.summary }}</p>
      <template v-if="p.kind === 'template'">
        <div v-if="p.reports?.length" class="small sub">{{ t('报告模板') }}</div>
        <el-table v-if="p.reports?.length" :data="p.reports" size="small">
          <el-table-column :label="t('名称')" prop="name" min-width="200" />
          <el-table-column :label="t('报告种类')" width="140"><template #default="{ row }">{{ reportKind(row.kind) }}</template></el-table-column>
          <el-table-column :label="t('版式来源')" min-width="220">
            <template #default="{ row }">{{ row.source }}<span v-if="row.license" class="muted"> · {{ row.license }}</span><div v-if="row.broken" class="leak small">{{ t('不可用：') }}{{ tMsg(row.broken) }}</div></template>
          </el-table-column>
        </el-table>
        <div v-if="p.unit_types?.length" class="small sub">{{ t('装置模板（{p0} 种）', { p0: p.unit_types.length }) }}</div>
        <div v-if="p.unit_types?.length" class="small">{{ p.unit_types.map(pick).join(listSep) }}</div>
        <div v-if="p.equipment_kinds?.length" class="small sub">{{ t('设备类别库（{p0} 种）', { p0: p.equipment_kinds.length }) }}</div>
        <div v-if="p.equipment_kinds?.length" class="small">{{ p.equipment_kinds.map(pick).join(listSep) }}</div>
      </template>
      <el-table v-else :data="p.standards" size="small" row-key="key">
        <el-table-column type="expand">
          <template #default="{ row }">
            <pre class="rules">{{ row.rules }}</pre>
            <a v-if="row.url" :href="row.url" target="_blank" rel="noopener" class="small">{{ t('原文发布页') }}</a>
          </template>
        </el-table-column>
        <el-table-column :label="t('标准号')" prop="code" min-width="160" />
        <el-table-column :label="t('名称')" prop="title" min-width="240" />
        <el-table-column :label="t('状态')" width="100">
          <template #default="{ row }">
            <el-tag v-if="row.status === 'verified'" size="small" type="success">{{ t('已核对') }}</el-tag>
            <el-tag v-else size="small" type="info">{{ t('仅收录') }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('叠加于')" min-width="160">
          <template #default="{ row }">{{ row.applies_to_codes?.length ? row.applies_to_codes.join(listSep) : t('全部装置') }}</template>
        </el-table-column>
        <el-table-column :label="t('选用企业')" width="90" align="right">
          <template #default="{ row }">{{ row.used_by || '' }}</template>
        </el-table-column>
      </el-table>
      <div v-if="p.pending?.length" class="pending">
        <div class="small"><b>{{ t('待核对（不参与判定）') }}</b></div>
        <div v-for="(x, i) in p.pending" :key="i" class="small">
          <span class="mono">{{ x.code }}</span> {{ x.title }}<span v-if="x.text">{{ colon }}{{ x.text }}</span>
          <a v-if="x.url" :href="x.url" target="_blank" rel="noopener"> ↗</a>
        </div>
      </div>
    </div>

    <el-dialog v-model="dlg" :title="t('安装包')" width="520px">
      <el-form label-position="top">
        <el-form-item :label="t('包文件（pack.yaml，或带报告模板的 .zip）')" required>
          <input type="file" accept=".yaml,.yml,.zip" @change="(e: Event) => (file = (e.target as HTMLInputElement).files?.[0] ?? null)" />
        </el-form-item>
        <el-form-item v-if="!file?.name.toLowerCase().endsWith('.zip')" :label="t('签名文件（pack.yaml.sig，可选）')">
          <input type="file" accept=".sig" @change="(e: Event) => (sig = (e.target as HTMLInputElement).files?.[0] ?? null)" />
        </el-form-item>
      </el-form>
      <p class="small muted">{{ t('标准包对本服务器上的所有单位生效。安装同名的包即升级；新版本不能去掉企业在用的地方标准。有签名文件时必须验签通过。') }}</p>
      <p class="small muted">{{ t('zip 包内只能有 pack.yaml、pack.yaml.sig 和 reports/*.docx；每个模板文件都要在 pack.yaml 里登记 SHA-256，并逐个通过模板检查。设为默认的模板所在的包不能卸载，升级也不能去掉它。') }}</p>
      <template #footer>
        <el-button @click="dlg = false">{{ t('取消') }}</el-button>
        <el-button type="primary" :loading="busy" :disabled="!file" @click="install">{{ t('安装') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Upload } from '@element-plus/icons-vue'
import { api, errMsg } from '@/api'
import { t, tMsg, isEn, listSep, colon } from '@/i18n'
import { pick } from '@/templates'
import PageHead from '@/components/PageHead.vue'

const packs = ref<any[]>([])
const version = ref('')
const loading = ref(true)
const canInstall = ref(false)
const dlg = ref(false)
const busy = ref(false)
const file = ref<File | null>(null)
const sig = ref<File | null>(null)
const reportKind = (k: string) => ({ detection: t('检测报告'), repair_order: t('维修工单'), qc_records: t('仪器与本底记录') })[k] ?? k
const rules = [
  { rule: t('泄漏认定浓度'), how: t('取最低值；数值相同时“大于等于”严于“超过”') },
  { rule: t('检测频次'), how: t('取最短周期；周期相同时，明文规定替换本系统的取值假设') },
  { rule: t('修复时限'), how: t('首次维修、完成修复各取最短，可能来自不同标准；延迟修复条款跟随完成修复时限所在的标准') },
  { rule: t('首次检测时限'), how: t('取最短') },
  { rule: t('记录保存年限'), how: t('取最长（不少于 5 年）') },
]

async function load() {
  try {
    const r = await api.get('/api/params/packs')
    packs.value = r.items
    version.value = r.version
    canInstall.value = r.can_install
  } finally {
    loading.value = false
  }
}

async function install() {
  if (!file.value) return
  busy.value = true
  try {
    const fd = new FormData()
    fd.append('file', file.value, file.value.name)
    if (sig.value) fd.append('sig', sig.value, sig.value.name)
    const r = await api.post<{ key: string; version: string; signed: boolean }>('/api/params/packs', fd)
    ElMessage.success(t('已安装 {p0} v{p1}', { p0: r.key, p1: r.version }))
    dlg.value = false
    file.value = sig.value = null
    load()
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    busy.value = false
  }
}

async function uninstall(p: any) {
  try {
    const msg = p.kind === 'template' ? t('卸载“{p0}”？包里的报告模板和装置模板将不能再选用。', { p0: p.name }) : t('卸载“{p0}”？包里的地方标准将不再参与判定。', { p0: p.name })
    await ElMessageBox.confirm(msg, t('卸载'), { type: 'warning' })
  } catch {
    return
  }
  try {
    await api.del(`/api/params/packs/${p.key}`)
    ElMessage.success(t('已卸载'))
    load()
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}

onMounted(load)
</script>

<style scoped>
.intro p {
  margin: 0 0 10px;
}
.pack {
  margin-top: 14px;
}
.p-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}
.p-head h3 {
  margin: 0;
}
.spacer {
  flex: 1;
}
.page-head .spacer {
  flex: 1;
}
.rules {
  white-space: pre-wrap;
  font-family: inherit;
  font-size: 12px;
  margin: 4px 0 6px 12px;
}
.sub {
  margin: 10px 0 4px;
  font-weight: 600;
}
.pending {
  margin-top: 10px;
  padding: 8px 12px;
  border-left: 3px solid var(--el-color-warning);
  background: var(--el-fill-color-lighter);
}
</style>
