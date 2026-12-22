<template>
  <div class="page">
    <PageHead :title="t('仪器检查与本底')" />
    <div class="grid" style="grid-template-columns: minmax(420px, 1fr) minmax(380px, 1fr); align-items: start">
      <div class="card">
        <el-tabs v-model="kind">
          <el-tab-pane :label="t('零点与示值误差')" name="zero_span" />
          <el-tab-pane :label="t('漂移核查')" name="drift" />
          <el-tab-pane :label="t('检测前准备')" name="prep" />
          <el-tab-pane :label="t('环境本底')" name="background" />
        </el-tabs>
        <el-form :model="f" label-width="120px">
          <el-form-item :label="t('检测仪器')" required>
            <el-select v-model="f.instrument_id" style="width: 100%">
              <el-option v-for="i in instruments" :key="i.id" :label="i.__display" :value="i.id" />
            </el-select>
          </el-form-item>
          <el-form-item :label="kind === 'background' ? t('测量时间') : t('检查时间')">
            <el-date-picker v-model="f.at" type="datetime" value-format="YYYY-MM-DDTHH:mm:ssZ" />
          </el-form-item>
          <template v-if="kind === 'zero_span'">
            <el-form-item :label="t('零点示值')"><el-input-number v-model="f.zero" :controls="false" /><span class="help" style="margin-left: 8px">{{ t('不超过 ±10 μmol/mol') }}</span></el-form-item>
            <el-form-item v-for="(s, i) in f.spans" :key="i" :label="t('标气 {p0}', { p0: i + 1 })">
              <el-input-number v-model="s.standard" :controls="false" :placeholder="t('标准值')" style="width: 120px" />
              <span style="margin: 0 8px">{{ t('示值') }}</span>
              <el-input-number v-model="s.reading" :controls="false" style="width: 120px" />
              <el-button v-if="f.spans.length > 1" link type="danger" style="margin-left: 8px" @click="f.spans.splice(i, 1)">{{ t('删除') }}</el-button>
            </el-form-item>
            <el-form-item><el-button link type="primary" @click="f.spans.push({ standard: undefined, reading: undefined })">{{ t('添加标气') }}</el-button></el-form-item>
          </template>
          <template v-if="kind === 'drift'">
            <el-form-item :label="t('标气标准值')"><el-input-number v-model="f.drift_standard" :controls="false" /></el-form-item>
            <el-form-item :label="t('仪器示值')"><el-input-number v-model="f.drift_reading" :controls="false" /></el-form-item>
            <el-form-item :label="t('泄漏认定浓度')"><el-input-number v-model="f.ldc" :controls="false" /><span class="help" style="margin-left: 8px">{{ t('用于计算须复测的区间') }}</span></el-form-item>
            <el-form-item :label="t('企业')">
              <el-select v-model="f.enterprise_id" clearable style="width: 100%"><el-option v-for="e in session.enterprises" :key="e.id" :label="e.name" :value="e.id" /></el-select>
            </el-form-item>
          </template>
          <template v-if="kind === 'prep'">
            <el-form-item :label="t('响应时间（秒）')">
              <el-input v-model="f.times" :placeholder="t('多次测量，用逗号分隔，如 4.2, 4.6, 4.1')" />
              <div class="help">{{ t('平均响应时间不大于 10 秒（HJ 1230 6.1.1.2）') }}</div>
            </el-form-item>
          </template>
          <template v-if="kind === 'background'">
            <el-form-item :label="t('装置')" required><RefSelect v-model="f.unit_id" entity="unit" :filters="{ enterprise_id: session.enterprise }" /></el-form-item>
            <el-form-item :label="t('各点读数')">
              <el-input v-model="f.values" :placeholder="t('至少 5 点，逗号分隔')" />
              <div class="help">{{ t('在装置上风向、距离密封点 25 cm 以外取样，取平均值（HJ 1230 6.1.5.2）') }}</div>
            </el-form-item>
          </template>
          <el-form-item><el-button type="primary" :loading="busy" @click="submit">{{ t('提交') }}</el-button></el-form-item>
        </el-form>
        <el-alert v-if="result" :type="result.passed === false ? 'error' : 'success'" :closable="false" show-icon>
          <template #title>{{ result.passed === false ? t('不合格') : result.passed === true ? t('合格') : t('已保存') }}</template>
          <pre class="mono small" style="margin: 0; white-space: pre-wrap">{{ JSON.stringify(result.result ?? result, null, 1) }}</pre>
          <div v-if="result.retest?.length" class="small">{{ t('漂移超限：当日 {p0} 个检测值落在复测区间，已生成复测任务。', { p0: result.retest.length }) }}</div>
        </el-alert>
      </div>
      <div class="card">
        <h3>{{ t('最近的仪器检查') }}</h3>
        <el-table :data="recent" size="small">
          <el-table-column :label="t('时间')" width="150"><template #default="{ row }"><span class="mono small">{{ fmtTime(row.checked_at) }}</span></template></el-table-column>
          <el-table-column :label="t('仪器')" min-width="140"><template #default="{ row }">{{ row.instrument_id__label }}</template></el-table-column>
          <el-table-column :label="t('类型')" width="130"><template #default="{ row }">{{ label(row.kind) }}</template></el-table-column>
          <el-table-column :label="t('结果')" width="80"><template #default="{ row }"><StatusText :kind="row.passed ? 'ok' : 'bad'">{{ row.passed ? t('合格') : t('不合格') }}</StatusText></template></el-table-column>
        </el-table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import dayjs from 'dayjs'
import { ElMessage } from 'element-plus'
import RefSelect from '@/components/RefSelect.vue'
import StatusText from '@/components/StatusText.vue'
import { api, errMsg } from '@/api'
import { session } from '@/store'
import { label } from '@/labels'
import { fmtTime } from '@/format'
import { t } from '@/i18n'
import PageHead from '@/components/PageHead.vue'

const kind = ref('zero_span')
const instruments = ref<any[]>([])
const recent = ref<any[]>([])
const busy = ref(false)
const result = ref<any>(null)
const f = reactive<any>({
  instrument_id: '', at: '', zero: undefined, spans: [{ standard: 2000, reading: undefined }], drift_standard: 2000, drift_reading: undefined, ldc: 2000,
  enterprise_id: session.enterprise, times: '', unit_id: '', values: '',
})

const nums = (s: string) => s.split(/[,，\s]+/).filter(Boolean).map(Number).filter((n) => isFinite(n))

async function submit() {
  if (!f.instrument_id) return ElMessage.error(t('请选择仪器'))
  busy.value = true
  result.value = null
  try {
    if (kind.value === 'background') {
      result.value = await api.post('/api/qc/background', { unit_id: f.unit_id, instrument_id: f.instrument_id, measured_at: f.at, values: nums(f.values) })
    } else {
      const body: any = { instrument_id: f.instrument_id, enterprise_id: f.enterprise_id || session.enterprise || '', kind: kind.value, checked_at: f.at }
      if (kind.value === 'zero_span') Object.assign(body, { zero: f.zero, spans: f.spans.filter((s: any) => s.standard && s.reading != null) })
      if (kind.value === 'drift') Object.assign(body, { drift: { standard: f.drift_standard, reading: f.drift_reading }, ldc: f.ldc })
      if (kind.value === 'prep') body.response_times = nums(f.times)
      result.value = await api.post('/api/qc/checks', body)
    }
    loadRecent()
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    busy.value = false
  }
}

async function loadRecent() {
  recent.value = (await api.get('/api/e/instrument_check', { size: 15 })).items
}

watch(kind, () => { result.value = null; f.at = dayjs().second(0).format('YYYY-MM-DDTHH:mm:ssZ') })
onMounted(async () => {
  f.at = dayjs().second(0).format('YYYY-MM-DDTHH:mm:ssZ')
  instruments.value = (await api.get('/api/e/instrument', { size: 200 })).items
  if (instruments.value.length === 1) f.instrument_id = instruments.value[0].id
  loadRecent()
})
</script>
