<template>
  <div class="page">
    <PageHead>
      <h2>{{ t('维修任务') }}</h2>
      <el-radio-group v-model="status" size="small" @change="reload(1)">
        <el-radio-button value="open">{{ t('待维修') }}</el-radio-button>
        <el-radio-button value="attempted">{{ t('已尝试维修') }}</el-radio-button>
        <el-radio-button value="delayed">{{ t('延迟修复') }}</el-radio-button>
        <el-radio-button value="closed">{{ t('已关闭') }}</el-radio-button>
        <el-radio-button value="">{{ t('全部') }}</el-radio-button>
      </el-radio-group>
      <span class="spacer" />
      <span class="muted small">{{ t('修复时限按执行标准从发现之日起算（发现当日不计）') }}</span>
    </PageHead>
    <div class="card" style="padding: 0">
      <el-table :data="rows" v-loading="loading" @row-click="(r: any) => router.push('/repairs/' + r.id)">
        <el-table-column :label="t('密封点')" min-width="220"><template #default="{ row }"><span class="mono">{{ row.point_id__label }}</span></template></el-table-column>
        <el-table-column v-if="!session.enterprise" :label="t('企业')" min-width="150"><template #default="{ row }">{{ row.enterprise_id__label }}</template></el-table-column>
        <el-table-column :label="t('发现时间')" width="150"><template #default="{ row }"><span class="mono small">{{ fmtTime(row.found_at) }}</span></template></el-table-column>
        <el-table-column :label="t('首次维修时限')" width="150">
          <template #default="{ row }"><span class="mono small" :class="{ leak: late(row.first_attempt_due) && row.status === 'open' }">{{ fmtTime(row.first_attempt_due) }}</span></template>
        </el-table-column>
        <el-table-column :label="t('修复时限')" width="150">
          <template #default="{ row }"><span class="mono small" :class="{ leak: late(row.repair_due) && ['open', 'attempted'].includes(row.status) }">{{ fmtTime(row.repair_due) }}</span></template>
        </el-table-column>
        <el-table-column :label="t('状态')" width="120">
          <template #default="{ row }">
            {{ label(row.status) }}<el-tag v-if="row.delay_status === 'requested'" size="small" type="warning" style="margin-left: 4px">{{ t('待审批') }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('修复完成')" width="150"><template #default="{ row }"><span class="mono small">{{ fmtTime(row.repaired_at) }}</span></template></el-table-column>
      </el-table>
      <div style="padding: 10px 12px; display: flex; justify-content: flex-end">
        <el-pagination v-model:current-page="page" :page-size="50" :total="total" layout="total, prev, pager, next" @current-change="reload" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '@/api'
import { session } from '@/store'
import { label } from '@/labels'
import { fmtTime } from '@/format'
import { t } from '@/i18n'
import PageHead from '@/components/PageHead.vue'

const router = useRouter()
const rows = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const status = ref('open')
const loading = ref(false)
const late = (s: string) => s && new Date(s) < new Date()

async function reload(p = 1) {
  page.value = p
  loading.value = true
  try {
    const r = await api.get('/api/e/repair', { page: p, size: 50, 'f.status': status.value, 'f.enterprise_id': session.enterprise || undefined })
    rows.value = r.items
    total.value = r.total
  } finally {
    loading.value = false
  }
}
onMounted(() => reload(1))
</script>
