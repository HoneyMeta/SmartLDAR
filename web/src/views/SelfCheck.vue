<template>
  <div class="page">
    <PageHead>
      <h2>{{ t('合规自查') }}</h2>
      <el-select v-model="ent" :placeholder="t('选择企业')" filterable style="width: 240px">
        <el-option v-for="e in session.enterprises" :key="e.id" :label="e.name" :value="e.id" />
      </el-select>
      <el-input-number v-model="year" :min="2020" :max="2100" :controls="false" style="width: 90px" />
      <el-button type="primary" :loading="loading" :disabled="!ent" @click="run">{{ t('自查') }}</el-button>
      <el-button v-if="r && aiOn" :icon="MagicStick" @click="explain">{{ t('AI 解读') }}</el-button>
      <span class="spacer" />
      <span v-if="r" class="muted small">{{ t('规则 {p0}', { p0: r.rules_version }) }}</span>
    </PageHead>
    <div v-if="r">
      <div class="notice" style="margin-bottom: 12px">{{ t('{p0} 不满足 HJ 1230 修改单 10.1 条件的密封点按平均排放系数法核算。', { p0: t(r.note) }) }}</div>
      <div class="grid kpi" style="margin-bottom: 16px">
        <div class="kpi-tile"><div class="k">{{ t('受控密封点') }}</div><div class="v">{{ r.points }}</div></div>
        <div class="kpi-tile"><div class="k">{{ t('按相关方程法') }}</div><div class="v">{{ r.summary.correlation ?? 0 }}</div></div>
        <div class="kpi-tile" :class="{ warn: r.summary.average }"><div class="k">{{ t('按平均排放系数法') }}</div><div class="v">{{ r.summary.average ?? 0 }}</div></div>
        <div v-for="p in r.process" :key="p.rule" class="kpi-tile" :class="{ warn: p.count > 0 }"><div class="k">{{ p.rule }} {{ msg(p) }}</div><div class="v">{{ p.count }}</div></div>
      </div>
      <div class="card" style="padding: 0">
        <div class="toolbar" style="padding: 12px 12px 0">
          <el-radio-group v-model="rule" size="small" @change="page(0)">
            <el-radio-button value="">{{ t('全部（{p0}）', { p0: r.items_all }) }}</el-radio-button>
            <el-radio-button v-for="k in ruleKeys" :key="k" :value="k">{{ ruleName(k) }}{{ paren(r.summary[k]) }}</el-radio-button>
          </el-radio-group>
        </div>
        <el-table v-loading="paging" :data="r.items" size="small" max-height="calc(100vh - 400px)">
          <el-table-column :label="t('密封点')" min-width="210"><template #default="{ row }"><span class="mono">{{ row.code }}</span></template></el-table-column>
          <el-table-column :label="t('装置')" prop="unit_name" width="150" />
          <el-table-column :label="t('类型')" width="130"><template #default="{ row }">{{ label(row.component) }}</template></el-table-column>
          <el-table-column :label="t('检测次数')" prop="detections" width="80" align="right" />
          <el-table-column :label="t('核算方法')" width="110"><template #default="{ row }">{{ row.method === 'average' ? t('平均系数法') : t('相关方程法') }}</template></el-table-column>
          <el-table-column :label="t('发现')" min-width="380">
            <template #default="{ row }">
              <div v-for="f in row.findings" :key="f.rule" class="small" style="white-space: normal">
                <el-tag size="small" :type="f.severity === 'fail' ? 'danger' : f.severity === 'warn' ? 'warning' : 'info'" effect="plain">{{ ruleName(f.rule) }}</el-tag>
                {{ msg(f) }} <span class="muted">{{ t(f.ref) }}</span>
                <el-tag v-if="f.override" size="small" type="info">{{ t('已复核：{p0}', { p0: f.override === 'accept' ? t('采信') : t('不采信') }) }}</el-tag>
                <el-button v-else-if="can('qc.review')" link size="small" type="primary" @click="override(row, f)">{{ t('复核') }}</el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>
        <div v-if="r.items_total > r.limit" class="toolbar" style="padding: 8px 12px; justify-content: flex-end">
          <el-pagination layout="total, prev, pager, next" :total="r.items_total" :page-size="r.limit" :current-page="r.offset / r.limit + 1"
            @current-change="(n: number) => page((n - 1) * r.limit)" />
        </div>
      </div>
    </div>
    <el-empty v-else-if="!loading" :description="t('选择企业和年度后开始自查')" />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api, errMsg } from '@/api'
import { session, can } from '@/store'
import { label } from '@/labels'
import { t, colon, paren } from '@/i18n'
import { MagicStick } from '@element-plus/icons-vue'
import { askAssistant } from '@/assistant'
import PageHead from '@/components/PageHead.vue'

const ent = ref(session.enterprise || (session.enterprises.length === 1 ? session.enterprises[0].id : ''))
const year = ref(new Date().getFullYear())
const aiOn = computed(() => !!session.health?.ai && can('ai.use'))
function explain() {
  askAssistant(t('解读 {p0} 年的合规自查结果：哪些规则命中最多、原因可能是什么、应优先处理什么？', { p0: year.value }), ent.value)
}
const r = ref<any>(null)
const loading = ref(false)
const rule = ref('')
const ruleName = (k: string) => (k === 'inaccessible' ? t('不可达') : k === 'exempt' ? t('免检') : k)
// Findings carry a message template and its values (key, args); older stored runs only have the Chinese text.
const msg = (x: { message: string; key?: string; args?: string[] }) =>
  x.key ? t(x.key, Object.fromEntries((x.args ?? []).map((v, i) => ['p' + i, v]))) : t(x.message)
const ruleKeys = computed(() => Object.keys(r.value?.summary ?? {}).filter((k) => /^C\d|^exempt$/.test(k)).sort())
const paging = ref(false)

async function run() {
  loading.value = true
  try {
    r.value = await api.get('/api/selfcheck', { enterprise_id: ent.value, year: year.value, rule: rule.value })
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    loading.value = false
  }
}

// Pages and the rule filter come from the server's copy of the run; an expired run is recomputed.
async function page(offset: number) {
  if (!r.value) return
  paging.value = true
  try {
    r.value = await api.get('/api/selfcheck', { run: r.value.run, enterprise_id: ent.value, year: year.value, rule: rule.value, offset })
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    paging.value = false
  }
}

async function override(row: any, f: any) {
  try {
    const action = await ElMessageBox.confirm(`${row.code}${colon}${msg(f)}`, t('复核 {p0}', { p0: f.rule }), {
      distinguishCancelAndClose: true, confirmButtonText: t('采信该点数据'), cancelButtonText: t('不采信'),
    }).then(() => 'accept').catch((a) => (a === 'cancel' ? 'reject' : ''))
    if (!action) return
    const { value } = await ElMessageBox.prompt(t('复核理由（必填，记入审计日志并写入报告）'), t('复核理由'), { inputValidator: (v) => !!v?.trim() || t('请填写理由') })
    await api.post('/api/selfcheck/overrides', { point_id: row.point_id, year: year.value, rule: f.rule, decision: action, reason: value })
    ElMessage.success(t('已记录'))
    run()
  } catch (e) {
    if (e !== 'cancel' && e !== 'close') ElMessage.error(errMsg(e))
  }
}
</script>
