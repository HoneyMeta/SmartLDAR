<template>
  <div class="page">
    <PageHead>
      <h2>{{ t('审计日志') }}</h2>
      <el-input v-model="entity" :placeholder="t('对象类型，如 detection')" clearable style="width: 200px" @keyup.enter="load()" @clear="load()" />
      <span class="spacer" />
      <el-button :loading="verifying" @click="verify">{{ t('校验哈希链') }}</el-button>
    </PageHead>
    <el-alert v-if="check" :type="check.ok ? 'success' : 'error'" :closable="false" show-icon style="margin-bottom: 12px"
      :title="check.ok ? t('哈希链完整：共 {p0} 条，链头 {p1}…', { p0: check.rows, p1: check.head.slice(0, 16) }) : t('哈希链在第 {p0} 条处断开，日志可能被改动', { p0: check.broken_at })" />
    <div class="card" style="padding: 0">
      <el-table :data="rows" size="small" v-loading="loading">
        <el-table-column :label="t('序号')" prop="seq" width="80" />
        <el-table-column :label="t('时间')" width="160"><template #default="{ row }"><span class="mono small">{{ fmtTime(row.at, true) }}</span></template></el-table-column>
        <el-table-column :label="t('操作人')" width="140"><template #default="{ row }">{{ row.user ?? row.actor }}</template></el-table-column>
        <el-table-column :label="t('动作')" prop="action" width="110" />
        <el-table-column :label="t('对象')" width="150"><template #default="{ row }">{{ session.entities[row.entity]?.label ?? row.entity }}</template></el-table-column>
        <el-table-column :label="t('内容')" min-width="400"><template #default="{ row }"><span class="mono small">{{ short(row.detail) }}</span></template></el-table-column>
      </el-table>
      <div style="padding: 10px; text-align: center"><el-button v-if="rows.length && more" link @click="load(true)">{{ t('加载更多') }}</el-button></div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '@/api'
import { session } from '@/store'
import { fmtTime } from '@/format'
import { t } from '@/i18n'
import PageHead from '@/components/PageHead.vue'

const rows = ref<any[]>([])
const entity = ref('')
const loading = ref(false)
const more = ref(true)
const verifying = ref(false)
const check = ref<any>(null)
const short = (v: unknown) => { const s = JSON.stringify(v ?? {}); return s.length > 160 ? s.slice(0, 160) + '…' : s }

async function load(append = false) {
  loading.value = true
  try {
    const before = append && rows.value.length ? rows.value[rows.value.length - 1].seq : undefined
    const r = await api.get('/api/admin/audit', { limit: 100, entity: entity.value, before })
    rows.value = append ? rows.value.concat(r.items) : r.items
    more.value = r.items.length === 100
  } finally {
    loading.value = false
  }
}

async function verify() {
  verifying.value = true
  try {
    check.value = await api.post('/api/admin/audit/verify')
  } finally {
    verifying.value = false
  }
}

onMounted(() => load())
</script>
