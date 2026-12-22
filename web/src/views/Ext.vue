<template>
  <div class="page">
    <PageHead>
      <h2>{{ t('二开变更集') }}</h2>
      <el-switch v-if="state" :model-value="state.enabled" :loading="toggling" :active-text="t('启用扩展')" @update:model-value="toggle" />
      <span v-if="state" class="muted small">{{ t('扩展版本 {p0}', { p0: state.generation }) }}</span>
      <span class="spacer" />
      <el-button @click="openEditor(null)">{{ t('手写变更集') }}</el-button>
    </PageHead>
    <div class="notice" style="margin-bottom: 12px">
      {{ t('扩展只能增加字段、实体、提醒或拦截规则、报表和助手技能，不能改动检测值、检测时间、检测人员、仪器和校准数据，也不能改变法定报表和排放核算的口径。每个变更集都要试运行、批准、发布三步，发布后可以回滚，数据不删。') }}
    </div>
    <div v-if="state && !state.enabled" class="notice warn" style="margin-bottom: 12px">{{ t('扩展未启用：已发布的扩展项对所有人隐藏，数据保留。变更集仍可起草和试运行。') }}</div>

    <div class="grid" style="grid-template-columns: minmax(360px, 2fr) minmax(300px, 1fr); align-items: start">
      <div class="card" style="padding: 0">
        <el-table v-loading="loading" :data="items" size="small" max-height="calc(100vh - 300px)" highlight-current-row @row-click="(r: ChangeSet) => openSet(r.id)">
          <el-table-column :label="t('变更集')" min-width="260">
            <template #default="{ row }">
              <el-tag v-if="row.source === 'ai'" size="small" effect="plain" style="margin-right: 6px">AI</el-tag>
              <span>{{ row.title }}</span>
            </template>
          </el-table-column>
          <el-table-column :label="t('操作数')" width="80" align="right"><template #default="{ row }">{{ row.ops.length }}</template></el-table-column>
          <el-table-column :label="t('创建时间')" width="150"><template #default="{ row }">{{ dt(row.created_at) }}</template></el-table-column>
          <el-table-column :label="t('状态')" width="110">
            <template #default="{ row }"><el-tag size="small" :type="extStatusType(row.status)" effect="plain">{{ statusName(row.status) }}</el-tag></template>
          </el-table-column>
        </el-table>
        <el-empty v-if="!loading && !items.length" :description="t('还没有变更集')" />
      </div>

      <div>
        <component :is="pro.ExtDraft" v-if="pro.ExtDraft" @drafted="onDrafted" />
        <div v-else class="card">
          <h3>{{ t('二开助手（商业版）') }}</h3>
          <p class="help">{{ t('商业版可以用一句话让二开助手起草变更集并自动试运行；开源版请用“手写变更集”，同样经试运行、批准、发布生效。') }}</p>
        </div>
        <div v-if="state" class="card" style="margin-top: 12px">
          <h3>{{ t('当前启用的扩展项（{p0}）', { p0: state.items.length }) }}</h3>
          <el-table :data="state.items" size="small" max-height="320">
            <el-table-column :label="t('类型')" width="64"><template #default="{ row }">{{ t(trialKindNames[row.kind] ?? row.kind) }}</template></el-table-column>
            <el-table-column :label="t('所属')" width="96" show-overflow-tooltip><template #default="{ row }">{{ entityLabel(row.entity) }}</template></el-table-column>
            <el-table-column :label="t('名称')" min-width="100" show-overflow-tooltip><template #default="{ row }"><span class="mono">{{ row.name }}</span></template></el-table-column>
            <el-table-column label="v" width="44" align="right" prop="version" />
          </el-table>
        </div>
      </div>
    </div>

    <el-drawer v-model="show" :size="drawerSize" :title="cur?.title" destroy-on-close>
      <template v-if="cur">
        <div class="meta small muted">
          <el-tag size="small" :type="extStatusType(cur.status)" effect="plain">{{ statusName(cur.status) }}</el-tag>
          · {{ cur.source === 'ai' ? t('二开助手起草') : t('人工编写') }} · {{ dt(cur.created_at) }} · {{ t('基线版本 {p0}', { p0: cur.base_generation }) }}
        </div>
        <p v-if="cur.request" class="block"><span class="muted">{{ t('需求：') }}</span>{{ cur.request }}</p>

        <div v-if="cur.problems.length" class="block">
          <el-alert v-for="(p, i) in cur.problems" :key="i" type="error" :closable="false" show-icon class="row-gap">
            <template #title><span class="mono">{{ p.where }}{{ p.field ? ' · ' + p.field : '' }} [{{ p.code }}]</span> {{ tMsg(p.message) }}</template>
          </el-alert>
        </div>
        <div v-if="opNotes(cur.ops).length" class="block">
          <el-alert v-for="(n, i) in opNotes(cur.ops)" :key="i" type="info" :closable="false" :title="n" class="row-gap" />
        </div>

        <h4>{{ t('操作（{p0}）', { p0: cur.ops.length }) }}</h4>
        <div v-for="(o, i) in cur.ops" :key="i" class="op">
          <div class="op-head">
            <span class="muted mono">#{{ i }}</span>
            <el-tag size="small" effect="plain">{{ t(opNames[o.op] ?? o.op) }}</el-tag>
            <b>{{ opTarget(o) }}</b>
            <el-tag v-if="cur.need_ticks.includes(i)" size="small" type="warning" effect="plain">{{ t('需逐项勾选') }}</el-tag>
            <span class="spacer" />
            <el-button v-if="editableSet" link size="small" type="danger" @click="dropOp(i)">{{ t('删去') }}</el-button>
          </div>
          <div class="op-body small">
            <template v-if="o.field">
              {{ t(fieldTypeNames[o.field.type] ?? o.field.type) }}<template v-if="o.field.ref"> → {{ entityLabel(o.field.ref) }}</template>
              <template v-if="o.field.required"> · {{ t('必填') }}</template><template v-if="o.field.list"> · {{ t('列表显示') }}</template><template v-if="o.field.search"> · {{ t('可搜索') }}</template>
              <template v-if="o.field.enum?.length"> · {{ o.field.enum.join(listSep) }}</template>
              <div v-if="o.field.help" class="muted">{{ o.field.help }}</div>
            </template>
            <template v-if="o.entity_def">
              {{ t('读权限 {p0}，写权限 {p1}', { p0: o.entity_def.read_perm, p1: o.entity_def.write_perm }) }}
              <div v-if="o.entity_def.fields?.length">{{ o.entity_def.fields.map((f: any) => `${f.label}（${t(fieldTypeNames[f.type] ?? f.type)}${f.required ? '，' + t('必填') : ''}）`).join(listSep) }}</div>
            </template>
            <template v-if="o.rule">
              <el-tag size="small" :type="o.rule.level === 'block' ? 'danger' : 'warning'" effect="plain">{{ t(ruleLevelNames[o.rule.level] ?? o.rule.level) }}</el-tag>
              <span class="mono"> {{ o.rule.when }}</span>
              <div>{{ t('提示：{p0}', { p0: o.rule.message }) }}</div>
            </template>
            <template v-if="o.report">{{ t('数据来自 {p0}', { p0: entityLabel(o.report.from) }) }}</template>
            <el-collapse v-if="o.report || o.entity_def" class="json-collapse">
              <el-collapse-item :title="t('查看定义')"><pre class="json">{{ JSON.stringify(o.report ?? o.entity_def, null, 2) }}</pre></el-collapse-item>
            </el-collapse>
          </div>
          <el-checkbox v-if="cur.status === 'trial_passed' && cur.need_ticks.includes(i)" v-model="ticks[i]" class="tick">{{ t('已逐项核对') }}：{{ tickReason(o) }}</el-checkbox>
        </div>

        <template v-if="cur.tests.length">
          <h4>{{ t('测试（{p0}）', { p0: cur.tests.length }) }}</h4>
          <el-table :data="cur.tests" size="small" class="block">
            <el-table-column :label="t('新建')" width="120"><template #default="{ row }">{{ entityLabel(row.create) }}</template></el-table-column>
            <el-table-column :label="t('取值')" min-width="200"><template #default="{ row }"><span class="mono small">{{ JSON.stringify(row.values ?? {}) }}</span></template></el-table-column>
            <el-table-column :label="t('期望')" width="180"><template #default="{ row }">{{ expectText(row) }}</template></el-table-column>
          </el-table>
        </template>

        <h4>{{ t('试运行') }}</h4>
        <template v-if="trial">
          <el-alert :type="trial.ok ? 'success' : 'error'" :closable="false" show-icon class="block"
            :title="trial.ok ? t('试运行通过（扩展版本 {p0}）', { p0: trial.generation }) : t('试运行未通过')" />
          <div v-if="editableSet && !fresh && !cur.trial_valid" class="notice warn block">{{ t('试运行已失效：变更集内容、扩展版本或程序版本变了，请重新试运行。') }}</div>
          <el-table :data="trial.items" size="small" class="block">
            <el-table-column :label="t('类型')" width="70"><template #default="{ row }">{{ t(trialKindNames[row.kind] ?? row.kind) }}</template></el-table-column>
            <el-table-column :label="t('项目')" min-width="140"><template #default="{ row }"><span class="mono">{{ row.name }}</span></template></el-table-column>
            <el-table-column :label="t('结果')" min-width="160">
              <template #default="{ row }">
                <el-tag size="small" :type="row.ok ? 'success' : 'danger'" effect="plain">{{ row.ok ? t('通过') : t('未通过') }}</el-tag>
                <span v-if="row.code" class="mono small"> {{ row.code }}</span>
                <div v-if="row.message" class="small muted">{{ tMsg(row.message) }}</div>
              </template>
            </el-table-column>
            <el-table-column :label="t('行数')" width="70" align="right"><template #default="{ row }">{{ row.rows ?? '' }}</template></el-table-column>
            <el-table-column :label="t('耗时')" width="80" align="right"><template #default="{ row }">{{ row.ms }} ms</template></el-table-column>
          </el-table>
          <template v-for="(pv, name) in fresh?.previews ?? {}" :key="name">
            <div class="small" style="margin: 6px 0">
              <b>{{ pv.title }}</b> <span class="muted">{{ t('预览前 {p0} 行，按您的数据范围计算，只给您看，不保存', { p0: pv.rows.length }) }}</span>
            </div>
            <el-table :data="pv.rows" size="small" max-height="260" class="block">
              <el-table-column v-for="c in pv.columns" :key="c.key" :label="c.label" :align="c.kind === 'measure' ? 'right' : 'left'" min-width="110">
                <template #default="{ row }">{{ cellText(c, row[c.key]) }}</template>
              </el-table-column>
            </el-table>
          </template>
        </template>
        <p v-else class="small muted">{{ t('还没有试运行。试运行在一个事务里建测试数据、跑测试和报表，然后整体回滚，不留数据。') }}</p>

        <div v-if="cur.approved_at" class="small muted">{{ t('批准：{p0} {p1}', { p0: cur.approved_by, p1: dt(cur.approved_at) }) }}</div>
        <div v-if="cur.published_at" class="small muted">{{ t('发布：{p0} {p1}', { p0: cur.published_by, p1: dt(cur.published_at) }) }}</div>
        <div v-if="cur.rolled_back_at" class="small muted">{{ t('回滚：{p0} {p1}', { p0: cur.rolled_back_by, p1: dt(cur.rolled_back_at) }) }}</div>

        <div class="actions footer">
          <template v-if="editableSet">
            <el-button :loading="busy === 'trial'" :type="cur.status === 'draft' ? 'primary' : ''" @click="runTrial">{{ cur.trial ? t('重新试运行') : t('试运行') }}</el-button>
            <el-button v-if="cur.status === 'trial_passed'" type="primary" :loading="busy === 'approve'" :disabled="!ticksDone" @click="approve">{{ t('批准') }}</el-button>
            <el-button v-if="cur.status === 'approved'" type="primary" :loading="busy === 'publish'" :disabled="!cur.trial_valid" @click="publish">{{ t('发布') }}</el-button>
            <el-button @click="openEditor(cur)">{{ t('编辑') }}</el-button>
            <el-button :loading="busy === 'discard'" @click="discard">{{ t('放弃') }}</el-button>
          </template>
          <el-button v-if="cur.status === 'published'" type="danger" plain :loading="busy === 'rollback'" @click="rollback">{{ t('回滚') }}</el-button>
          <span v-if="cur.status === 'trial_passed' && !ticksDone" class="small muted">{{ t('先逐项勾选标黄的操作') }}</span>
          <span v-if="cur.status === 'approved' && !cur.trial_valid" class="small muted">{{ t('试运行已失效，重新试运行后要再次批准') }}</span>
        </div>
      </template>
    </el-drawer>

    <el-dialog v-model="editing" :title="editId ? t('编辑变更集') : t('手写变更集')" width="760px" destroy-on-close>
      <el-form label-width="70px">
        <el-form-item :label="t('标题')"><el-input v-model="draft.title" maxlength="200" /></el-form-item>
        <el-form-item :label="t('需求')"><el-input v-model="draft.request" type="textarea" :rows="2" maxlength="1000" /></el-form-item>
        <el-form-item :label="t('内容')">
          <el-input v-model="draft.body" type="textarea" :rows="18" class="mono" spellcheck="false" />
          <div class="help">{{ t('JSON：{"ops": [...], "tests": [...]}。格式见 docs/design-ai-customization.md。保存后变更集回到草稿，要重新试运行。') }}</div>
        </el-form-item>
      </el-form>
      <div v-if="draftProblems.length" class="block">
        <el-alert v-for="(p, i) in draftProblems" :key="i" type="error" :closable="false" class="row-gap">
          <template #title><span class="mono">{{ p.where }}{{ p.field ? ' · ' + p.field : '' }} [{{ p.code }}]</span> {{ tMsg(p.message) }}</template>
        </el-alert>
      </div>
      <el-alert v-else-if="checked" type="success" :closable="false" :title="t('校验通过')" class="block" />
      <template #footer>
        <el-button @click="editing = false">{{ t('取消') }}</el-button>
        <el-button :loading="busy === 'validate'" @click="validate">{{ t('校验') }}</el-button>
        <el-button type="primary" :loading="busy === 'save'" @click="saveDraft">{{ t('保存') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import pro from '@pro'
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api, errMsg } from '@/api'
import { session, loadSession } from '@/store'
import { fmtTime as dt } from '@/format'
import { t, tMsg, listSep } from '@/i18n'
import PageHead from '@/components/PageHead.vue'
import {
  type ChangeSet, type ExtProblem, type ExtTest, type TrialResult, extStatusNames, extStatusType, opNames, fieldTypeNames, ruleLevelNames,
  trialKindNames, entityLabel, opTarget, tickReason, cellText, opNotes,
} from '@/ext'

interface State { enabled: boolean; generation: number; items: { id: string; kind: string; entity: string; name: string; version: number }[] }

const route = useRoute()
const router = useRouter()
const state = ref<State | null>(null)
const items = ref<ChangeSet[]>([])
const loading = ref(false)
const toggling = ref(false)
const show = ref(false)
const cur = ref<ChangeSet | null>(null)
const fresh = ref<TrialResult | null>(null) // the trial run in this session, with messages and previews
const ticks = reactive<Record<number, boolean>>({})
const busy = ref('')
const editing = ref(false)
const editId = ref('')
const draft = reactive({ title: '', request: '', body: '' })
const draftProblems = ref<ExtProblem[]>([])
const checked = ref(false)
const drawerSize = computed(() => (window.innerWidth < 900 ? '100%' : '760px'))

const statusName = (s: string) => t(extStatusNames[s] ?? s)
const editableSet = computed(() => !!cur.value && ['draft', 'trial_passed', 'approved'].includes(cur.value.status))
const trial = computed(() => fresh.value ?? cur.value?.trial ?? null)
const ticksDone = computed(() => !!cur.value && cur.value.need_ticks.every((i) => ticks[i]))

function expectText(x: ExtTest) {
  if (x.expect.blocked) return t('被规则 {p0} 拦截', { p0: x.expect.blocked })
  if (x.expect.warning) return t('保存并提醒 {p0}', { p0: x.expect.warning })
  if (x.expect.invalid) return t('校验不通过')
  return t('保存成功，无提醒')
}

async function load() {
  loading.value = true
  try {
    const [s, r] = await Promise.all([api.get<State>('/api/ext'), api.get<{ items: ChangeSet[] }>('/api/ext/changesets')])
    state.value = s
    items.value = r.items
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    loading.value = false
  }
}

function setCurrent(cs: ChangeSet, tr: TrialResult | null = null) {
  cur.value = cs
  fresh.value = tr
  for (const k of Object.keys(ticks)) delete ticks[Number(k)]
  const i = items.value.findIndex((x) => x.id === cs.id)
  if (i >= 0) items.value[i] = cs
  else items.value.unshift(cs)
}

async function openSet(id: string) {
  try {
    setCurrent(await api.get<ChangeSet>(`/api/ext/changesets/${id}`))
    show.value = true
    if (route.query.id !== id) router.replace({ query: { id } })
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}

async function toggle(on: boolean | string | number) {
  const enabled = !!on
  if (!enabled) {
    const ok = await ElMessageBox.confirm(t('停用后，已发布的扩展字段、实体、规则、报表和技能对所有人隐藏，数据保留，再次启用即恢复。'), t('停用扩展'), { type: 'warning' }).catch(() => false)
    if (!ok) return
  }
  toggling.value = true
  try {
    state.value = await api.post<State>('/api/ext/enabled', { enabled })
    await loadSession()
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    toggling.value = false
  }
}

function onDrafted(cs: ChangeSet, trial: TrialResult | null) {
  setCurrent(cs, trial)
  show.value = true
}

async function act(kind: string, f: () => Promise<void>) {
  busy.value = kind
  try {
    await f()
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    busy.value = ''
  }
}

const runTrial = () =>
  act('trial', async () => {
    const r = await api.post<TrialResult>(`/api/ext/changesets/${cur.value!.id}/trial`)
    setCurrent(r.changeset ?? (await api.get<ChangeSet>(`/api/ext/changesets/${cur.value!.id}`)), r)
    if (r.ok) ElMessage.success(t('试运行通过'))
    else ElMessage.warning(t('试运行未通过'))
  })

const approve = () =>
  act('approve', async () => {
    const ts = cur.value!.need_ticks.filter((i) => ticks[i])
    setCurrent(await api.post<ChangeSet>(`/api/ext/changesets/${cur.value!.id}/approve`, { ticks: ts }), fresh.value)
    ElMessage.success(t('已批准'))
  })

const publish = () =>
  act('publish', async () => {
    const ok = await ElMessageBox.confirm(t('发布后扩展项立即对本单位所有人生效。确定发布？'), t('发布'), { type: 'warning' }).catch(() => false)
    if (!ok) return
    setCurrent(await api.post<ChangeSet>(`/api/ext/changesets/${cur.value!.id}/publish`))
    ElMessage.success(t('已发布'))
    await Promise.all([load(), loadSession()])
  })

const rollback = () =>
  act('rollback', async () => {
    const ok = await ElMessageBox.confirm(t('回滚把这次发布的扩展项切回上一版本或停用，已录入的数据保留，重新发布即恢复。只能回滚最近一次发布。'), t('回滚'), { type: 'warning' }).catch(() => false)
    if (!ok) return
    setCurrent(await api.post<ChangeSet>(`/api/ext/changesets/${cur.value!.id}/rollback`))
    ElMessage.success(t('已回滚'))
    await Promise.all([load(), loadSession()])
  })

const discard = () =>
  act('discard', async () => {
    const ok = await ElMessageBox.confirm(t('放弃这个变更集？'), t('放弃'), { type: 'warning' }).catch(() => false)
    if (!ok) return
    await api.post(`/api/ext/changesets/${cur.value!.id}/discard`)
    show.value = false
    await load()
  })

// Removing one operation is an edit: the change set goes back to draft and needs a new trial.
const dropOp = (i: number) =>
  act('save', async () => {
    const c = cur.value!
    const ok = await ElMessageBox.confirm(t('删去操作 #{p0}？变更集会回到草稿，要重新试运行。', { p0: i }), t('删去'), { type: 'warning' }).catch(() => false)
    if (!ok) return
    const ops = c.ops.filter((_, j) => j !== i)
    setCurrent(await api.put<ChangeSet>(`/api/ext/changesets/${c.id}`, { title: c.title, request: c.request, ops, tests: c.tests }))
  })

function openEditor(c: ChangeSet | null) {
  editId.value = c?.id ?? ''
  draft.title = c?.title ?? ''
  draft.request = c?.request ?? ''
  draft.body = JSON.stringify({ ops: c?.ops ?? [], tests: c?.tests ?? [] }, null, 2)
  draftProblems.value = []
  checked.value = false
  editing.value = true
}

function parseBody(): { ops: any[]; tests: any[] } | null {
  try {
    const v = JSON.parse(draft.body)
    if (!v || !Array.isArray(v.ops)) throw new Error()
    return { ops: v.ops, tests: Array.isArray(v.tests) ? v.tests : [] }
  } catch {
    draftProblems.value = [{ code: 'json', where: '', message: t('JSON 格式不正确，需要 {"ops": [...], "tests": [...]}') }]
    return null
  }
}

const validate = () =>
  act('validate', async () => {
    checked.value = false
    const b = parseBody()
    if (!b) return
    const r = await api.post<{ problems: ExtProblem[] }>('/api/ext/validate', b)
    draftProblems.value = r.problems ?? []
    checked.value = true
  })

const saveDraft = () =>
  act('save', async () => {
    const b = parseBody()
    if (!b) return
    const body = { title: draft.title, request: draft.request, ...b }
    const cs = editId.value ? await api.put<ChangeSet>(`/api/ext/changesets/${editId.value}`, body) : await api.post<ChangeSet>('/api/ext/changesets', body)
    editing.value = false
    setCurrent(cs)
    show.value = true
    ElMessage.success(t('已保存'))
  })

onMounted(async () => {
  await load()
  if (route.query.id) openSet(String(route.query.id))
})
</script>

<style scoped>
.meta { margin-bottom: 12px; display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.block { margin-bottom: 14px; }
.row-gap { margin-bottom: 6px; }
h4 { margin: 18px 0 8px; }
.op { border: 1px solid var(--sl-border); border-radius: 6px; padding: 8px 12px; margin-bottom: 8px; }
.op-head { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.op-head .spacer { flex: 1; }
.op-body { margin-top: 4px; line-height: 1.7; }
.tick { margin-top: 6px; white-space: normal; height: auto; }
.json-collapse { border: none; margin-top: 2px; }
.json-collapse :deep(.el-collapse-item__header) { height: 28px; font-size: 12px; border: none; }
.json-collapse :deep(.el-collapse-item__wrap) { border: none; }
.json { background: var(--sl-surface-2); border: 1px solid var(--sl-border); border-radius: 6px; padding: 10px; font-size: 12px; overflow: auto; margin: 0; }
.actions { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.footer { margin-top: 18px; padding-top: 12px; border-top: 1px solid var(--sl-border); }
.notice.warn { border-color: var(--el-color-warning-light-5); background: var(--el-color-warning-light-9); }
</style>
