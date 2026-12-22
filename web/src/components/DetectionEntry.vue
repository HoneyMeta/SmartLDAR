<template>
  <el-dialog :model-value="modelValue" :title="title" width="560px" destroy-on-close @update:model-value="(v: boolean) => emit('update:modelValue', v)">
    <div v-if="point" class="mono" style="margin-bottom: 12px">{{ point.code }}</div>
    <el-alert type="info" :closable="false" show-icon style="margin-bottom: 12px"
      :title="t('手工录入用于纸质记录补录或仪器无法直连的情况，来源记为“手工录入”。泄漏检测值和是否泄漏由服务器按执行标准计算。')" />
    <el-form :model="f" label-width="120px">
      <el-form-item :label="t('检测方式')">
        <el-radio-group v-model="f.method">
          <el-radio value="instrument">{{ t('仪器检测') }}</el-radio>
          <el-radio value="visual">{{ t('目视检查') }}</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item :label="t('检测开始时间')" required>
        <el-date-picker v-model="f.started_at" type="datetime" value-format="YYYY-MM-DDTHH:mm:ssZ" :disabled-date="(d: Date) => d > new Date()" />
      </el-form-item>
      <el-form-item :label="t('检测时长（秒）')"><el-input-number v-model="f.seconds" :min="1" :max="3600" /></el-form-item>
      <template v-if="f.method === 'instrument'">
        <el-form-item :label="t('检测仪器')" required>
          <el-select v-model="f.instrument_id" style="width: 100%">
            <el-option v-for="i in instruments" :key="i.id" :label="i.__display" :value="i.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('仪器示值')" required><el-input-number v-model="f.reading" :min="0" :controls="false" /> <span class="muted small" style="margin-left: 8px">μmol/mol</span></el-form-item>
        <el-form-item :label="t('环境本底值')"><el-input-number v-model="f.background" :min="0" :controls="false" /> <span class="muted small" style="margin-left: 8px">μmol/mol</span></el-form-item>
        <el-form-item :label="t('响应因子')"><el-input-number v-model="f.response_factor" :min="0" :controls="false" /><span class="muted small" style="margin-left: 8px">{{ t('≤3 不修正；3～10 乘以响应因子') }}</span></el-form-item>
        <el-form-item :label="t('稀释倍数')"><el-input-number v-model="f.dilution" :min="1" :controls="false" /></el-form-item>
        <el-form-item><el-checkbox v-model="f.flameout">{{ t('仪器熄火') }}</el-checkbox></el-form-item>
      </template>
      <el-form-item v-else :label="t('目视结果')">
        <el-radio-group v-model="f.visual_leak">
          <el-radio :value="false">{{ t('无可见泄漏') }}</el-radio>
          <el-radio :value="true">{{ t('可见泄漏') }}</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item :label="t('备注')"><el-input v-model="f.note" /></el-form-item>
    </el-form>
    <el-alert v-if="result" :type="result.status === 'rejected' ? 'error' : result.is_leak ? 'warning' : 'success'" :closable="false" show-icon>
      <template #title>
        <span v-if="result.status === 'rejected'">{{ t('未保存：{p0}', { p0: result.error }) }}</span>
        <span v-else>{{ t('已保存。泄漏检测值 {p0}，认定浓度 {p1}，{p2}', { p0: result.sv ?? '—', p1: result.threshold ?? '—', p2: result.is_leak ? t('判定为泄漏，已生成维修任务') : t('未泄漏') }) }}</span>
      </template>
      <div v-if="result.rule_ref" class="small">{{ result.rule_ref }}</div>
      <div v-for="w in result.warnings ?? []" :key="w" class="small">· {{ w }}</div>
    </el-alert>
    <template #footer>
      <el-button @click="emit('update:modelValue', false)">{{ result && result.status !== 'rejected' ? t('关闭') : t('取消') }}</el-button>
      <el-button v-if="!result || result.status === 'rejected'" type="primary" :loading="busy" @click="submit">{{ t('提交') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import dayjs from 'dayjs'
import { ElMessage } from 'element-plus'
import { api, errMsg, uuid } from '@/api'
import { t } from '@/i18n'

const props = defineProps<{ modelValue: boolean; point: { id: string; code: string } | null; taskId?: string; repairId?: string; kind: string; title?: string }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean]; saved: [r: any] }>()
const instruments = ref<any[]>([])
const busy = ref(false)
const result = ref<any>(null)
const f = reactive<any>({})

watch(
  () => props.modelValue,
  async (o) => {
    if (!o) return
    result.value = null
    const last = JSON.parse(localStorage.getItem('smartldar.entry') ?? '{}')
    Object.assign(f, {
      method: props.kind === 'visual' ? 'visual' : 'instrument', started_at: dayjs().second(0).format('YYYY-MM-DDTHH:mm:ssZ'), seconds: 20,
      instrument_id: last.instrument_id ?? '', reading: undefined, background: last.background, response_factor: undefined, dilution: 1,
      flameout: false, visual_leak: false, note: '',
    })
    if (!instruments.value.length) instruments.value = (await api.get('/api/e/instrument', { size: 200 })).items.filter((i: any) => i.status !== 'retired')
    if (!f.instrument_id && instruments.value.length === 1) f.instrument_id = instruments.value[0].id
  },
)

async function submit() {
  if (!props.point) return
  if (f.method === 'instrument' && (f.reading == null || !f.instrument_id)) return ElMessage.error(t('请选择仪器并填写仪器示值'))
  busy.value = true
  try {
    const start = dayjs(f.started_at)
    const item: Record<string, unknown> = {
      id: uuid(), point_id: props.point.id, task_id: props.taskId || undefined, repair_id: props.repairId || undefined,
      kind: props.kind, method: f.method, started_at: start.toISOString(), ended_at: start.add(f.seconds, 'second').toISOString(),
      source_level: 'manual', note: f.note, device_time: new Date().toISOString(),
    }
    if (f.method === 'instrument') {
      Object.assign(item, { instrument_id: f.instrument_id, reading: f.reading, background: f.background ?? undefined, response_factor: f.response_factor ?? undefined, dilution: f.dilution || 1, flameout: f.flameout })
      localStorage.setItem('smartldar.entry', JSON.stringify({ instrument_id: f.instrument_id, background: f.background }))
    } else {
      item.visual_leak = f.visual_leak
    }
    const r = await api.post('/api/detections', { items: [item] })
    result.value = r.results[0]
    if (result.value.status !== 'rejected') emit('saved', result.value)
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    busy.value = false
  }
}
</script>
