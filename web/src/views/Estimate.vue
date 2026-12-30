<template>
  <div class="page">
    <PageHead>
      <h2>{{ t('排放量试算') }}</h2>
      <span class="spacer" />
      <el-select v-if="session.enterprises.length > 1" v-model="ent" :placeholder="t('企业')" filterable style="width: 200px">
        <el-option v-for="e in session.enterprises" :key="e.id" :label="e.name" :value="e.id" />
      </el-select>
      <el-button v-if="session.enterprises.length" :disabled="!ent" :loading="filling" @click="fill">{{ t('带入台账数量') }}</el-button>
      <el-button @click="reset">{{ t('清空') }}</el-button>
    </PageHead>
    <div class="est">
      <div class="card flush">
        <div class="opts">
          <label><span>{{ t('核算行业') }}</span>
            <el-radio-group v-model="f.industry">
              <el-radio-button value="other">{{ t('其他行业') }}</el-radio-button>
              <el-radio-button value="refining">{{ label('refining') }}</el-radio-button>
            </el-radio-group>
          </label>
          <label><span>{{ t('年接触工艺介质时间') }}</span><span class="un"><el-input-number v-model="f.hours" :min="1" :max="8784" :controls="false" style="width: 90px" /> {{ t('小时') }}</span></label>
          <label><span>{{ t('物料中甲烷') }}</span><span class="un"><el-input-number v-model="f.methane_pct" :min="0" :max="100" :controls="false" style="width: 70px" /> %</span></label>
        </div>
        <div class="tb">
          <table>
            <thead>
              <tr>
                <th>{{ t('密封点类型') }}</th><th>{{ t('物料状态') }}</th><th class="r">{{ t('数量') }}</th>
                <th class="r">{{ t('检测值 μmol/mol') }}<el-tooltip :content="t('不填：按平均排放系数法。填了：这一行的点都按这个检测值、用相关方程法算。检测值差别大的分成几行填。')" placement="top"><el-icon class="q"><QuestionFilled /></el-icon></el-tooltip></th>
                <th class="r">{{ t('单点 kg/年') }}</th><th class="r">{{ t('合计 kg/年') }}</th><th />
              </tr>
            </thead>
            <tbody>
              <tr v-for="(r, i) in f.rows" :key="r.id" :class="{ off: !r.count }">
                <td><el-select v-model="r.component" size="small" style="width: 158px"><el-option v-for="c in COMPONENTS" :key="c" :label="label(c)" :value="c" /></el-select></td>
                <td><el-select v-model="r.medium" size="small" style="width: 116px"><el-option v-for="m in MEDIA" :key="m" :label="mediumShort[m]" :value="m" /></el-select></td>
                <td class="r"><el-input-number v-model="r.count" size="small" :min="0" :max="1000000" :precision="0" :controls="false" :aria-label="t('数量')" style="width: 82px" /></td>
                <td class="r"><el-input-number v-model="r.sv" size="small" :min="0" :max="1000000" :controls="false" :placeholder="t('不填')" :aria-label="t('检测值 μmol/mol')" style="width: 84px" /></td>
                <td class="r sl-num">{{ line(i) ? fmtNum(line(i).kg_per_point, line(i).kg_per_point < 0.1 ? 4 : 2) : '' }}</td>
                <td class="r sl-num"><b>{{ line(i) ? fmtNum(line(i).kg, 1) : '' }}</b><el-tooltip v-if="line(i)?.note" :content="tMsg(line(i).note)" placement="top"><el-icon class="q"><InfoFilled /></el-icon></el-tooltip></td>
                <td class="r"><el-button link size="small" :icon="Close" :aria-label="t('删除这一行')" @click="f.rows.splice(i, 1)" /></td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="add"><el-button size="small" :icon="Plus" :disabled="f.rows.length >= 100" @click="add">{{ t('加一行') }}</el-button></div>
      </div>

      <div class="card out">
        <h3>{{ t('试算结果') }}</h3>
        <div v-if="err" class="notice">{{ err }}</div>
        <template v-else-if="r?.points">
          <div class="big"><span class="sl-num">{{ big.v }}</span><small>{{ big.u }}</small></div>
          <div class="muted small">{{ t('{p0} 个密封点，全年 {p1} 小时', { p0: fmtNum(r.points, 0), p1: fmtNum(r.hours, 0) }) }}</div>
          <dl>
            <dt>{{ t('按平均排放系数法') }}</dt><dd class="sl-num">{{ fmtNum(r.average_kg, 1) }} kg</dd>
            <dt>{{ t('按相关方程法') }}</dt><dd class="sl-num">{{ fmtNum(r.measured_kg, 1) }} kg</dd>
            <dt>{{ t('污染当量数') }}</dt><dd class="sl-num">{{ fmtNum(r.tax.equivalents, 1) }}</dd>
          </dl>
          <h3>{{ t('环境保护税估算') }}</h3>
          <div class="opts tax">
            <label><span>{{ t('税额标准') }}</span><span class="un"><el-input-number v-model="f.tax_rate" size="small" :min="8" :max="12" :controls="false" placeholder="8～12" style="width: 70px" />{{ t(' 元/当量') }}</span></label>
            <label><span>{{ t('绩效等级') }}</span>
              <el-select v-model="f.grade" size="small" :empty-values="[null, undefined]" style="width: 110px"><el-option :label="t('其他')" value="" /><el-option :label="t('A 级')" value="A" /><el-option :label="t('B 级')" value="B" /></el-select>
            </label>
          </div>
          <div class="yuan sl-num">{{ r.tax.tax_yuan != null ? t('{p0} 元', { p0: fmtNum(r.tax.tax_yuan, 0) }) : t('{p0} ～ {p1} 元', { p0: fmtNum(r.tax.tax_range_yuan[0], 0), p1: fmtNum(r.tax.tax_range_yuan[1], 0) }) }}</div>
          <div v-if="!r.tax.applies" class="small muted">{{ t('密封点不足 {p0} 个，不适用', { p0: r.tax.threshold }) }}</div>
          <ul class="help">
            <li>{{ t('试算结果不保存。') }}{{ tMsg(r.tax.disclaimer) }}</li>
            <li>{{ t('按相关方程法核算，要求检测数据满足修改单 10.1 的条件；不满足的点，实际核算时按平均排放系数法。') }}</li>
            <li>{{ t('没有扣除苯、甲苯等 18 种单项物质的排放量。') }}</li>
            <li>{{ t('方法：{p0}（{p1}）', { p0: tMsg(r.method_title), p1: tMsg(r.method_source) }) }}</li>
          </ul>
        </template>
        <div v-else class="muted">{{ t('填上各类密封点的数量，这里就会显示一年的排放量。') }}</div>
      </div>
    </div>
  </div>
</template>

<script lang="ts">
import { reactive } from 'vue'

interface Row { id: number; component: string; medium: string; count?: number; sv?: number }
const COMPONENTS = ['valve', 'flange', 'connector', 'pump', 'compressor', 'agitator', 'relief', 'open_ended', 'sampling', 'other']
const MEDIA = ['gas', 'light_liquid', 'heavy_liquid']
let next = 0
const row = (component: string, medium: string, count?: number): Row => ({ id: ++next, component, medium, count })
const blank = () => ({
  industry: 'other', hours: 8760 as number | undefined, methane_pct: 0 as number | undefined, tax_rate: undefined as number | undefined, grade: '',
  rows: [row('valve', 'gas'), row('valve', 'light_liquid'), row('valve', 'heavy_liquid'), row('flange', 'light_liquid'), row('connector', 'light_liquid'), row('pump', 'light_liquid'), row('pump', 'heavy_liquid'),
    row('compressor', 'gas'), row('relief', 'gas'), row('open_ended', 'light_liquid'), row('sampling', 'light_liquid')],
})
// Kept while the app is open, so that looking something up on another page does not lose the input.
const f = reactive(blank())
</script>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Close, InfoFilled, Plus, QuestionFilled } from '@element-plus/icons-vue'
import PageHead from '@/components/PageHead.vue'
import { api, errMsg } from '@/api'
import { session } from '@/store'
import { label } from '@/labels'
import { fmtNum } from '@/format'
import { t, tMsg } from '@/i18n'

const mediumShort: Record<string, string> = { gas: t('气体'), light_liquid: t('轻液'), heavy_liquid: t('重液') }
const ent = ref(session.enterprise || (session.enterprises.length === 1 ? session.enterprises[0].id : ''))
const r = ref<any>(null)
const err = ref('')
const filling = ref(false)
// The answer lists only the rows with a count; map them back by position.
const lines = ref<Record<number, any>>({})
const line = (i: number) => lines.value[f.rows[i]?.id]
const big = computed(() => {
  const kg = r.value.total_kg
  return kg >= 1000 ? { v: fmtNum(kg / 1000, 2), u: t('吨/年') } : { v: fmtNum(kg, 1), u: t('kg/年') }
})

let timer = 0
let seq = 0
watch(f, () => {
  window.clearTimeout(timer)
  timer = window.setTimeout(calc, 250)
}, { deep: true })

async function calc() {
  const my = ++seq
  const rows = f.rows.filter((x) => x.count)
  try {
    const out = await api.post('/api/emission/estimate', { industry: f.industry, hours: f.hours ?? 0, methane_pct: f.methane_pct ?? 0, tax_rate: f.tax_rate ?? null, grade: f.grade,
      rows: rows.map((x) => ({ component: x.component, medium: x.medium, count: x.count, sv: x.sv ?? null })) })
    if (my !== seq) return
    r.value = out
    lines.value = Object.fromEntries(rows.map((x, i) => [x.id, out.rows[i]]))
    err.value = ''
  } catch (e) {
    if (my === seq) err.value = errMsg(e)
  }
}
calc()

function add() {
  const last = f.rows[f.rows.length - 1]
  f.rows.push(row(last?.component ?? 'valve', last?.medium ?? 'gas'))
}
function reset() {
  Object.assign(f, blank())
}
async function fill() {
  filling.value = true
  try {
    const x = await api.get('/api/emission/estimate/ledger', { enterprise_id: ent.value })
    if (!x.points) {
      ElMessage.info(t('这家企业的台账里还没有受控密封点'))
      return
    }
    f.industry = x.industry
    f.rows = x.rows.map((y: any) => row(y.component, y.medium, y.count))
    ElMessage.success(x.mixed ? t('已带入 {p0} 个受控密封点。装置分属两种核算行业，先按点数多的试算。', { p0: x.points }) : t('已带入 {p0} 个受控密封点', { p0: x.points }))
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    filling.value = false
  }
}
</script>

<style scoped>
.est { display: grid; grid-template-columns: minmax(0, 1fr) 320px; gap: var(--sl-gap); align-items: start; }
.est > .card + .card { margin-top: 0; }
.card.flush { padding: 0; overflow: hidden; }
.opts { display: flex; flex-wrap: wrap; gap: 14px 28px; padding: 14px 16px; }
.opts label { display: flex; align-items: center; gap: 8px; font-size: var(--sl-fs-sm); color: var(--sl-text-2); }
.opts.tax { padding: 0 0 8px; gap: 8px 16px; }
.un { white-space: nowrap; }
.tb { overflow-x: auto; border-top: 1px solid var(--sl-border); }
table { width: 100%; border-collapse: collapse; font-size: var(--sl-fs-sm); }
th { text-align: left; font-weight: 600; color: var(--sl-text-2); background: var(--sl-surface-2); padding: 8px; line-height: 1.35; vertical-align: bottom; }
td { padding: 5px 8px; border-top: 1px solid var(--sl-border); white-space: nowrap; }
.r { text-align: right; }
.off td { color: var(--sl-text-3); }
.q { margin-left: 4px; color: var(--sl-text-3); vertical-align: -2px; cursor: help; }
.add { padding: 10px; }
.out { position: sticky; top: 12px; }
.big { display: flex; align-items: baseline; gap: 6px; color: var(--sl-primary-text); }
.big span { font-size: 38px; font-weight: 650; line-height: 1.1; }
dl { display: grid; grid-template-columns: 1fr auto; gap: 6px 12px; margin: 14px 0 18px; font-size: var(--sl-fs-sm); }
dt { color: var(--sl-text-2); }
dd { margin: 0; text-align: right; }
.yuan { font-size: 22px; font-weight: 600; }
ul.help { margin: 12px 0 0; padding-left: 16px; }
ul.help li + li { margin-top: 4px; }
@media (max-width: 1180px) { .est { grid-template-columns: minmax(0, 1fr); } .out { position: static; } }
</style>
