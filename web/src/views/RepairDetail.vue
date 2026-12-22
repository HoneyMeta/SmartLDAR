<template>
  <div class="page" v-if="d">
    <PageHead>
      <el-button text :icon="ArrowLeft" @click="router.push('/repairs')" />
      <h2 class="mono">{{ r.point_code }}</h2>
      <el-tag :type="r.status === 'closed' ? 'success' : overdue ? 'danger' : 'warning'">{{ label(r.status) }}{{ overdue ? t('（超期）') : '' }}</el-tag>
      <span class="muted small">{{ r.unit }} · {{ label(r.component) }} · {{ label(r.medium) }}</span>
      <span class="spacer" />
      <router-link :to="`/groups/${r.group_id}?point=${r.point_id}`">{{ t('在标点图上查看') }}</router-link>
    </PageHead>
    <div class="toolbar">
      <span class="small muted">{{ t('工单号 {p0}', { p0: String(route.params.id).slice(-10).toUpperCase() }) }} · {{ t('打印工单') }}</span>
      <TemplatePrint kind="repair_order" :params="{ repair_id: String(route.params.id) }" size="small" />
    </div>
    <div class="grid" style="grid-template-columns: 1fr 1fr">
      <div class="card">
        <h3>{{ t('泄漏与时限') }}</h3>
        <el-descriptions :column="1" size="small" border>
          <el-descriptions-item :label="t('发现时间')"><span class="mono">{{ fmtTime(r.found_at, true) }}</span></el-descriptions-item>
          <el-descriptions-item :label="t('泄漏检测值')"><span class="leak mono">{{ fmtNum(r.leak?.sv) }}</span> <span class="muted">{{ t('认定浓度 {p0} μmol/mol', { p0: fmtNum(r.leak?.threshold) }) }}</span></el-descriptions-item>
          <el-descriptions-item :label="t('判定依据')">{{ r.leak?.rule_ref }}</el-descriptions-item>
          <el-descriptions-item :label="t('检测人员')">{{ r.leak?.detector }}</el-descriptions-item>
          <el-descriptions-item :label="t('首次维修时限')"><span class="mono">{{ fmtTime(r.first_attempt_due) }}</span></el-descriptions-item>
          <el-descriptions-item :label="t('修复时限')"><span class="mono" :class="{ leak: overdue }">{{ fmtTime(r.repair_due) }}</span></el-descriptions-item>
          <el-descriptions-item :label="t('时限依据')">{{ r.rule_ref }}</el-descriptions-item>
          <el-descriptions-item v-if="r.delay_status" :label="t('延迟修复')">
            {{ label(r.delay_status) }} · {{ r.delay_reason }}<span v-if="r.delay_until">{{ t('（至 {p0}）', { p0: fmtDate(r.delay_until) }) }}</span>
          </el-descriptions-item>
          <el-descriptions-item v-if="r.repaired_at" :label="t('修复完成')"><span class="mono">{{ fmtTime(r.repaired_at) }}</span></el-descriptions-item>
        </el-descriptions>
        <div v-if="r.delay_status === 'requested' && can('repair.approve')" class="toolbar" style="margin-top: 12px">
          <el-button type="primary" @click="review(true)">{{ t('批准延迟修复') }}</el-button>
          <el-button @click="review(false)">{{ t('驳回') }}</el-button>
        </div>
      </div>
      <div class="card">
        <h3>{{ t('维修记录') }}</h3>
        <el-timeline>
          <el-timeline-item v-for="a in d.actions" :key="a.id" :timestamp="fmtTime(a.at)" :type="a.substantive ? 'success' : 'primary'">
            {{ t(a.method) }}<el-tag v-if="a.substantive" size="small" type="success" style="margin-left: 6px">{{ t('实质性维修') }}</el-tag>
            <div class="small muted">{{ a.done_by }} {{ a.note }}</div>
          </el-timeline-item>
          <el-timeline-item v-for="rt in d.retests" :key="rt.id" :timestamp="fmtTime(rt.started_at, true)" :type="rt.is_leak ? 'danger' : 'success'">
            {{ t('复测 {p0} μmol/mol · {p1}', { p0: fmtNum(rt.sv), p1: rt.is_leak ? t('仍泄漏') : t('合格') }) }}<span v-if="rt.voided" class="muted">{{ t('（已作废）') }}</span>
            <div class="small muted">{{ rt.detector }}</div>
          </el-timeline-item>
        </el-timeline>
        <el-empty v-if="!d.actions.length && !d.retests.length" :image-size="60" :description="t('还没有维修记录')" />
        <div v-if="r.status !== 'closed'" class="toolbar" style="margin-top: 8px">
          <el-button v-if="can('repair.write')" type="primary" @click="actionOpen = true">{{ t('记录维修') }}</el-button>
          <el-button v-if="can('detect.write')" @click="retestOpen = true">{{ t('录入复测') }}</el-button>
          <el-button v-if="(can('repair.write') || can('repair.approve')) && ['open', 'attempted'].includes(r.status) && r.delay_status !== 'requested'" @click="delayOpen = true">{{ t('申请延迟修复') }}</el-button>
        </div>
        <div class="help">{{ t('复测合格后自动关闭。只有实质性维修之后的合格复测，才作为泄漏结束时间计入排放核算。') }}</div>
      </div>
    </div>

    <el-dialog v-model="actionOpen" :title="t('记录维修')" width="520px">
      <el-form :model="act" label-width="110px">
        <el-form-item :label="t('维修时间')" required><el-date-picker v-model="act.at" type="datetime" value-format="YYYY-MM-DDTHH:mm:ssZ" /></el-form-item>
        <el-form-item :label="t('维修方法')" required>
          <el-select v-model="act.method" filterable allow-create style="width: 100%">
            <el-option v-for="m in methods" :key="m" :label="t(m)" :value="m" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('实质性维修')"><el-switch v-model="act.substantive" /><span class="help" style="margin-left: 8px">{{ t('更换部件、重新加填料等消除泄漏的维修') }}</span></el-form-item>
        <el-form-item :label="t('维修人员')"><el-input v-model="act.done_by" /></el-form-item>
        <el-form-item :label="t('备注')"><el-input v-model="act.note" type="textarea" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="actionOpen = false">{{ t('取消') }}</el-button><el-button type="primary" :loading="busy" @click="saveAction">{{ t('保存') }}</el-button></template>
    </el-dialog>

    <el-dialog v-model="delayOpen" :title="t('申请延迟修复')" width="520px">
      <el-form :model="delay" label-width="110px">
        <el-form-item :label="t('原因')" required>
          <el-select v-model="delay.kind" style="width: 100%">
            <el-option v-for="c in delayReasons" :key="c" :label="t(c)" :value="c" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('说明')"><el-input v-model="delay.text" type="textarea" :placeholder="t('具体情况')" /></el-form-item>
        <el-form-item :label="t('计划修复')"><el-date-picker v-model="delay.until" type="date" value-format="YYYY-MM-DDT00:00:00Z" :placeholder="t('不晚于最近一次停工检修')" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="delayOpen = false">{{ t('取消') }}</el-button><el-button type="primary" :loading="busy" @click="saveDelay">{{ t('提交') }}</el-button></template>
    </el-dialog>

    <DetectionEntry v-model="retestOpen" :point="{ id: r.point_id, code: r.point_code }" :repair-id="r.id" kind="retest" :title="t('录入复测')" @saved="load" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import dayjs from 'dayjs'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowLeft } from '@element-plus/icons-vue'
import DetectionEntry from '@/components/DetectionEntry.vue'
import TemplatePrint from '@/components/TemplatePrint.vue'
import { api, errMsg } from '@/api'
import { can, session } from '@/store'
import { label } from '@/labels'
import { fmtDate, fmtNum, fmtTime } from '@/format'
import { t } from '@/i18n'
import PageHead from '@/components/PageHead.vue'

const route = useRoute()
const router = useRouter()
const d = ref<any>(null)
const r = computed(() => d.value?.repair ?? {})
const overdue = computed(() => ['open', 'attempted'].includes(r.value.status) && new Date(r.value.repair_due) < new Date())
const busy = ref(false)
const actionOpen = ref(false)
const delayOpen = ref(false)
const retestOpen = ref(false)
const act = reactive<any>({ at: '', method: '', substantive: false, done_by: '', note: '' })
const delay = reactive<any>({ kind: '', text: '', until: '' })
const methods = ['紧固压盖螺栓', '紧固法兰螺栓', '更换填料', '更换垫片', '更换阀门', '更换密封件', '加注密封脂', '带压堵漏', '加盲板/丝堵']  // stored as written (Chinese); shown translated
const delayReasons = ['装置停车条件下才能修复', '立即修复存在安全风险', '其他特殊情况（须说明）']  // stored as written (Chinese); shown translated

async function load() {
  d.value = await api.get(`/api/repairs/${route.params.id}`)
  act.at = dayjs().second(0).format('YYYY-MM-DDTHH:mm:ssZ')
  act.done_by = session.user?.name ?? ''
}

async function saveAction() {
  if (!act.method || !act.at) return ElMessage.error(t('请填写维修时间和方法'))
  busy.value = true
  try {
    await api.post(`/api/repairs/${r.value.id}/actions`, act)
    actionOpen.value = false
    ElMessage.success(t('已记录'))
    load()
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    busy.value = false
  }
}

async function saveDelay() {
  if (!delay.kind) return ElMessage.error(t('请选择原因'))
  busy.value = true
  try {
    await api.post(`/api/repairs/${r.value.id}/delay`, { reason: delay.text ? `${delay.kind}：${delay.text}` : delay.kind, until: delay.until || null })
    delayOpen.value = false
    ElMessage.success(t('已提交，待审批'))
    load()
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    busy.value = false
  }
}

async function review(approve: boolean) {
  try {
    const { value } = await ElMessageBox.prompt(approve ? t('审批意见（可选）') : t('驳回理由'), approve ? t('批准延迟修复') : t('驳回'), { inputValidator: (v) => approve || !!v?.trim() || t('请填写理由') })
    await api.post(`/api/repairs/${r.value.id}/delay/review`, { approve, note: value ?? '' })
    ElMessage.success(t('已处理'))
    load()
  } catch (e) {
    if (e !== 'cancel' && e !== 'close') ElMessage.error(errMsg(e))
  }
}

onMounted(load)
</script>
