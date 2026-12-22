<template>
  <div class="editor">
    <div class="toolbar">
      <el-radio-group v-model="mode" size="small" :disabled="!editable">
        <el-radio-button value="select">{{ t('选择/移动') }}</el-radio-button>
        <el-radio-button value="add">{{ t('添加密封点') }}</el-radio-button>
      </el-radio-group>
      <template v-if="mode === 'add'">
        <el-select v-model="newComp" size="small" style="width: 170px">
          <el-option v-for="c in components" :key="c" :label="label(c)" :value="c" />
        </el-select>
        <el-select v-model="newMedium" size="small" style="width: 170px">
          <el-option v-for="m in media" :key="m" :label="label(m)" :value="m" />
        </el-select>
        <span class="muted small">{{ t('在照片上点击密封点位置') }}</span>
      </template>
      <span class="spacer" />
      <el-button v-if="editable && can('ai.use')" size="small" :loading="aiLoading" @click="runAI">{{ t('AI 标点（预览）') }}</el-button>
      <el-button v-if="editable && pendingUnplaced.length" size="small" type="warning" plain @click="placeUnplaced">{{ t('放入未标在本照片的点（{p0}）', { p0: pendingUnplaced.length }) }}</el-button>
      <el-button size="small" :disabled="!editable || !pts.length" @click="autoLayout(false)">{{ t('排布未放置的标签') }}</el-button>
      <el-button size="small" :disabled="!editable || !pts.length" @click="autoLayout(true)">{{ t('全部重新排布') }}</el-button>
      <el-button size="small" @click="fit">{{ t('适应窗口') }}</el-button>
      <el-button size="small" :icon="Picture" @click="openRendered">{{ t('标点图') }}</el-button>
      <el-button v-if="editable" size="small" type="primary" :disabled="!dirty" :loading="saving" @click="save">{{ t('保存{p0}', { p0: dirty ? paren(changeCount) : '' }) }}</el-button>
    </div>
    <div class="body">
      <div ref="box" class="canvas" :class="mode" @wheel.prevent="onWheel" @pointerdown="onDown" @pointermove="onMove" @pointerup="onUp" @pointerleave="onUp">
        <svg v-if="W" width="100%" height="100%">
          <g :transform="`translate(${tx},${ty}) scale(${scale})`">
            <image :href="imageURL" :width="W" :height="H" preserveAspectRatio="none" />
            <g v-for="(p, i) in visible" :key="p.key">
              <line :x1="p.x * W" :y1="p.y * H" :x2="edge(p, i)[0]" :y2="edge(p, i)[1]" :stroke="color(p)" :stroke-width="2 / scale" />
              <circle :cx="p.x * W" :cy="p.y * H" :r="R / scale" fill="rgba(255,255,255,0.25)" :stroke="color(p)" :stroke-width="(p.key === selected ? 4 : 2.5) / scale"
                data-kind="marker" :data-key="p.key" />
              <rect :x="lab(p, i)[0] - lw(p) / 2" :y="lab(p, i)[1] - LH / 2 / scale" :width="lw(p)" :height="LH / scale" :rx="3 / scale"
                fill="#fff" fill-opacity="0.92" :stroke="color(p)" :stroke-width="(p.key === selected ? 2.5 : 1.5) / scale" data-kind="label" :data-key="p.key" />
              <text :x="lab(p, i)[0]" :y="lab(p, i)[1]" :font-size="FS / scale" text-anchor="middle" dominant-baseline="central" class="lbl">{{ p.label }}</text>
            </g>
            <g v-for="s in aiPending" :key="'ai' + s.index">
              <circle :cx="s.x * W" :cy="s.y * H" :r="(R + 4) / scale" fill="rgba(105,65,198,0.18)" :stroke="s.confidence >= 0.6 ? '#6941c6' : '#e8590c'"
                :stroke-dasharray="`${5 / scale} ${3 / scale}`" :stroke-width="(aiSel === s.index ? 4 : 2.5) / scale" data-kind="ai" :data-key="String(s.index)" />
              <text :x="s.x * W" :y="s.y * H - (R + 12) / scale" :font-size="12 / scale" text-anchor="middle" :stroke-width="3 / scale" class="ailbl">AI {{ componentLetter[s.component] }}{{ s.confidence < 0.6 ? '?' : '' }}</text>
            </g>
          </g>
        </svg>
        <div v-else class="muted" style="padding: 40px">{{ t('加载照片…') }}</div>
      </div>
      <div class="side">
        <template v-if="aiCur">
          <div class="side-title">{{ t('AI 建议 {p0}/{p1}', { p0: aiDone, p1: aiTotal }) }}</div>
          <el-form label-position="top" size="small">
            <el-form-item :label="t('类型（可改）')">
              <el-select v-model="aiCur.component">
                <el-option v-for="c in components" :key="c" :label="label(c)" :value="c" />
              </el-select>
            </el-form-item>
            <el-form-item :label="t('物料状态')">
              <el-select v-model="newMedium">
                <el-option v-for="m in media" :key="m" :label="label(m)" :value="m" />
              </el-select>
            </el-form-item>
          </el-form>
          <div class="small" style="line-height: 1.7; margin-bottom: 8px">
            <div>{{ t('置信度 {p0}%', { p0: (aiCur.confidence * 100).toFixed(0) }) }}<span v-if="aiCur.confidence < 0.6" class="leak">{{ t('（偏低，请仔细核对）') }}</span></div>
            <div v-if="aiCur.insulated">{{ t('模型判断：有保温') }}</div>
            <div v-if="aiCur.occluded">{{ t('模型判断：部分被遮挡') }}</div>
            <div v-if="aiCur.tag">{{ t('标签牌：{p0}（请核对）', { p0: aiCur.tag }) }}</div>
            <div v-if="aiCur.note" class="muted">{{ aiCur.note }}</div>
          </div>
          <div class="side-actions">
            <el-button size="small" type="primary" @click="aiAccept">{{ t('采用（回车）') }}</el-button>
            <el-button size="small" @click="aiIgnore">{{ t('忽略（Delete）') }}</el-button>
          </div>
          <div class="small muted" style="margin-top: 10px; line-height: 1.6">{{ t('逐点确认：采用后成为待保存的新点，可再拖动调整；保存后才写入台账，并记录“AI 建议 → 人工确认”。') }}</div>
        </template>
        <template v-else-if="sel">
          <div class="side-title">{{ sel.id ? sel.code : t('新密封点（保存后编号）') }}</div>
          <el-form label-position="top" size="small">
            <el-form-item :label="t('类型')">
              <el-select v-model="sel.component" :disabled="!!sel.id || !editable" @change="touch(sel)">
                <el-option v-for="c in components" :key="c" :label="label(c)" :value="c" />
              </el-select>
            </el-form-item>
            <el-form-item :label="t('物料状态')">
              <el-select v-model="sel.medium" :disabled="!!sel.id || !editable" @change="touch(sel)">
                <el-option v-for="m in media" :key="m" :label="label(m)" :value="m" />
              </el-select>
            </el-form-item>
            <template v-if="!sel.id">
              <el-form-item :label="t('公称直径（mm）')"><el-input-number v-model="sel.size_mm" :controls="false" :min="0" /></el-form-item>
              <el-form-item><el-checkbox v-model="sel.insulated">{{ t('保温') }}</el-checkbox></el-form-item>
              <el-form-item><el-checkbox v-model="sel.accessible">{{ t('可达') }}</el-checkbox></el-form-item>
              <el-form-item v-if="!sel.accessible" :label="t('不可达原因（HJ 1230 5.7）')">
                <el-input v-model="sel.reason" type="textarea" :rows="2" />
              </el-form-item>
            </template>
            <div v-else class="small muted" style="margin-bottom: 8px">
              {{ t('已建档的点在这里只能移动位置；类型、物料等属性请用“编辑属性”，改动记入审计日志。') }}
            </div>
          </el-form>
          <div class="side-actions">
            <el-button v-if="sel.id" size="small" @click="emit('edit', sel.id)">{{ t('编辑属性') }}</el-button>
            <el-button v-if="editable" size="small" type="danger" plain @click="removeSelected">{{ sel.id ? t('移除') : t('删除') }}</el-button>
          </div>
        </template>
        <template v-else>
          <div class="side-title">{{ t('标点') }}</div>
          <div class="small muted" style="line-height: 1.7">
            <div>{{ t('滚轮缩放，拖动空白处平移。') }}</div>
            <div>{{ t('拖动圆圈调整密封点位置，拖动标签调整标签位置。') }}</div>
            <div>{{ t('选中后按 Delete 移除。') }}</div>
            <div style="margin-top: 8px">{{ t('本照片上 {p0} 个点', { p0: visible.length }) }}<span v-if="pendingRemoved.length">{{ t('，待移除 {p0} 个', { p0: pendingRemoved.length }) }}</span>{{ t('。') }}</div>
          </div>
          <div v-if="ai" class="small" style="margin-top: 12px; line-height: 1.7">
            <div class="side-title" style="margin-bottom: 4px">{{ t('AI 标点（预览）') }}</div>
            <div>{{ t('模型 {p0} · {p1} 秒', { p0: ai.model, p1: (ai.latency / 1000).toFixed(0) }) }}</div>
            <div>{{ t('建议 {p0} 个，已采用 {p1}，待确认 {p2}', { p0: aiTotal, p1: aiAccepted, p2: aiPending.length }) }}</div>
            <div v-if="aiExisting" class="muted">{{ t('与已有点重合 {p0} 个，已略去', { p0: aiExisting }) }}</div>
            <el-button v-if="aiPending.length" size="small" style="margin-top: 6px" @click="aiSel = aiPending[0].index">{{ t('逐点确认') }}</el-button>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Picture } from '@element-plus/icons-vue'
import { api, errMsg } from '@/api'
import { can } from '@/store'
import { label, componentLetter } from '@/labels'
import { layoutLabels } from '@/labelLayout'
import { t, paren } from '@/i18n'

interface Pt {
  key: string
  id?: string
  code?: string
  label: string
  component: string
  medium: string
  x: number
  y: number
  lx: number | null
  ly: number | null
  leak?: boolean
  dirty?: boolean
  size_mm?: number
  insulated?: boolean
  accessible?: boolean
  reason?: string
  origin?: 'manual' | 'ai'
  aiRef?: string
}

interface Sugg {
  index: number
  x: number
  y: number
  component: string
  confidence: number
  insulated: boolean
  occluded: boolean
  tag?: string
  note?: string
  existing?: string
  state?: 'pending' | 'accepted' | 'ignored'
}

const props = defineProps<{
  groupId: string
  groupCode: string
  photo: { id: string; file_sha256: string; width: number; height: number }
  points: any[]
  defaultMedium: string
  editable: boolean
  openLeakPoints?: string[]
  unplaced?: any[]
  focus?: string
}>()
const emit = defineEmits<{ saved: []; edit: [id: string] }>()

const components = ['valve', 'flange', 'connector', 'open_ended', 'pump', 'compressor', 'agitator', 'relief', 'sampling', 'other']
const media = ['gas', 'light_liquid', 'heavy_liquid']
const R = 9 // marker radius, screen px
const FS = 12 // label font size, screen px
const LH = 20 // label height, screen px

const box = ref<HTMLDivElement>()
const mode = ref<'select' | 'add'>('select')
const newComp = ref('valve')
const newMedium = ref(props.defaultMedium || 'light_liquid')
const pts = ref<Pt[]>([])
const pendingRemoved = ref<string[]>([])
const selected = ref('')
const saving = ref(false)
const scale = ref(1)
const tx = ref(0)
const ty = ref(0)
let seq = 0

const W = computed(() => props.photo.width)
const H = computed(() => props.photo.height)
const imageURL = computed(() => `/api/files/${props.photo.file_sha256}`)
const visible = computed(() => pts.value.filter((p) => !pendingRemoved.value.includes(p.key)))
const sel = computed(() => pts.value.find((p) => p.key === selected.value))
const changeCount = computed(() => pts.value.filter((p) => p.dirty).length + pendingRemoved.value.length)
const dirty = computed(() => changeCount.value > 0)
// AI suggestions: shown as dashed rings, confirmed one by one (plan §5.3 step 5).
const ai = ref<{ draftId: string; model: string; latency: number; points: Sugg[] } | null>(null)
const aiLoading = ref(false)
const aiSel = ref<number | null>(null)
const aiPending = computed(() => ai.value?.points.filter((s) => !s.existing && s.state === 'pending') ?? [])
const aiCur = computed(() => (aiSel.value == null ? null : ai.value?.points.find((s) => s.index === aiSel.value && s.state === 'pending') ?? null))
const aiTotal = computed(() => ai.value?.points.filter((s) => !s.existing).length ?? 0)
const aiAccepted = computed(() => ai.value?.points.filter((s) => s.state === 'accepted').length ?? 0)
const aiDone = computed(() => aiTotal.value - aiPending.value.length + 1)
const aiExisting = computed(() => ai.value?.points.filter((s) => s.existing).length ?? 0)

async function runAI() {
  aiLoading.value = true
  try {
    const r = await api.post(`/api/photos/${props.photo.id}/ai-marking`)
    ai.value = { draftId: r.draft_id, model: r.model, latency: r.latency_ms, points: r.points.map((s: Sugg) => ({ ...s, state: 'pending' })) }
    selected.value = ''
    aiSel.value = aiPending.value[0]?.index ?? null
    const dup = aiExisting.value ? t('（另有 {p0} 个与已有点重合，已略去）', { p0: aiExisting.value }) : ''
    if (aiTotal.value) ElMessage.success(t('AI 给出 {p0} 个新建议{p1}，请逐点确认', { p0: aiTotal.value, p1: dup }))
    else ElMessage.info(t('AI 没有发现新的密封点{p0}', { p0: dup }))
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    aiLoading.value = false
  }
}

function aiNext() {
  aiSel.value = aiPending.value[0]?.index ?? null
}

function aiAccept() {
  const s = aiCur.value
  if (!s || !ai.value) return
  const key = `ai-${s.index}`
  seq++
  pts.value.push({
    key, label: t('新{p0}{p1}', { p0: seq, p1: componentLetter[s.component] }), component: s.component, medium: newMedium.value, x: s.x, y: s.y, lx: null, ly: null,
    dirty: true, accessible: true, insulated: s.insulated, origin: 'ai', aiRef: `${ai.value.draftId}#${s.index}`,
  })
  s.state = 'accepted'
  relayoutCache()
  aiNext()
}

function aiIgnore() {
  if (!aiCur.value) return
  aiCur.value.state = 'ignored'
  aiNext()
}

const pendingUnplaced = computed(() => (props.unplaced ?? []).filter((u) => !pts.value.some((p) => p.id === u.id)))

// Points registered on an older photo (or imported without a position) are lined up along the
// top edge; drag each to its place and save.
function placeUnplaced() {
  pendingUnplaced.value.forEach((u, i) => {
    pts.value.push({
      key: u.id, id: u.id, code: u.code, label: shortLabel(u.code), component: u.component, medium: u.medium,
      x: clamp(0.04 + (i % 20) * 0.045), y: clamp(0.04 + Math.floor(i / 20) * 0.06), lx: null, ly: null, dirty: true,
      leak: props.openLeakPoints?.includes(u.id),
    })
  })
  relayoutCache()
  ElMessage.info(t('已把这些点排在照片顶部，请逐个拖到实际位置后保存'))
}

function shortLabel(code: string) {
  return code.startsWith(props.groupCode + '-') ? code.slice(props.groupCode.length + 1) : code
}

function load() {
  seq = 0
  pendingRemoved.value = []
  pts.value = props.points
    .filter((p) => !p.removed && p.photo_id === props.photo.id && p.x != null && p.y != null)
    .map((p) => ({
      key: p.id, id: p.id, code: p.code, label: shortLabel(p.code), component: p.component, medium: p.medium,
      x: p.x, y: p.y, lx: p.label_x, ly: p.label_y, leak: props.openLeakPoints?.includes(p.id),
    }))
  if (props.focus) selected.value = props.focus
}

function color(p: Pt) {
  if (p.leak) return '#d92d20'
  if (!p.id) return '#257de0'
  return '#c27c0e'
}

// label width in image px
function lw(p: Pt) {
  return (p.label.length * FS * 0.62 + 10) / scale.value
}

const layoutCache = ref<Record<string, [number, number]>>({})
function lab(p: Pt, _i: number): [number, number] {
  if (p.lx != null && p.ly != null) return [p.lx * W.value, p.ly * H.value]
  const c = layoutCache.value[p.key]
  if (c) return c
  return [p.x * W.value + (R + 8) / scale.value + lw(p) / 2, p.y * H.value]
}

function edge(p: Pt, i: number): [number, number] {
  const [cx, cy] = lab(p, i)
  const hw = lw(p) / 2, hh = LH / 2 / scale.value
  const dx = p.x * W.value - cx, dy = p.y * H.value - cy
  if (!dx && !dy) return [cx, cy]
  const k = Math.min(1, Math.min(hw / Math.max(Math.abs(dx), 1e-9), hh / Math.max(Math.abs(dy), 1e-9)))
  return [cx + dx * k, cy + dy * k]
}

function relayoutCache() {
  // Free labels follow the automatic layout at the current zoom, so they never pile up.
  const ms = visible.value.map((p) => ({ x: p.x * W.value, y: p.y * H.value, w: lw(p), h: LH / scale.value, lx: p.lx != null ? p.lx * W.value : null, ly: p.ly != null ? p.ly * H.value : null }))
  const pos = layoutLabels(ms, W.value, H.value, R / scale.value)
  const c: Record<string, [number, number]> = {}
  visible.value.forEach((p, i) => { c[p.key] = pos[i] })
  layoutCache.value = c
}

function autoLayout(all: boolean) {
  if (all) for (const p of pts.value) { p.lx = null; p.ly = null }
  relayoutCache()
  for (const p of visible.value) {
    if (p.lx == null || p.ly == null) {
      const [cx, cy] = layoutCache.value[p.key]
      p.lx = clamp(cx / W.value)
      p.ly = clamp(cy / H.value)
      p.dirty = true
    }
  }
}

const clamp = (v: number) => Math.min(1, Math.max(0, v))

function fit() {
  const el = box.value
  if (!el || !W.value) return
  const s = Math.min(el.clientWidth / W.value, el.clientHeight / H.value) * 0.98
  scale.value = s
  tx.value = (el.clientWidth - W.value * s) / 2
  ty.value = (el.clientHeight - H.value * s) / 2
  relayoutCache()
}

function toImage(e: PointerEvent | WheelEvent) {
  const r = box.value!.getBoundingClientRect()
  return [(e.clientX - r.left - tx.value) / scale.value, (e.clientY - r.top - ty.value) / scale.value]
}

function onWheel(e: WheelEvent) {
  const [ix, iy] = toImage(e)
  const f = e.deltaY < 0 ? 1.15 : 1 / 1.15
  const s = Math.min(8, Math.max(0.05, scale.value * f))
  const r = box.value!.getBoundingClientRect()
  scale.value = s
  tx.value = e.clientX - r.left - ix * s
  ty.value = e.clientY - r.top - iy * s
  relayoutCache()
}

let drag: null | { kind: 'pan' | 'marker' | 'label'; key?: string; sx: number; sy: number; ox: number; oy: number; moved: boolean } = null

function onDown(e: PointerEvent) {
  const tgt = e.target as Element
  const kind = tgt.getAttribute('data-kind') as 'marker' | 'label' | 'ai' | null
  const key = tgt.getAttribute('data-key') ?? undefined
  box.value!.setPointerCapture(e.pointerId)
  if (kind === 'ai') {
    if (key) aiSel.value = Number(key)
    selected.value = ''
    return
  }
  aiSel.value = null
  if (kind && key) {
    selected.value = key
    const p = pts.value.find((x) => x.key === key)!
    if (!props.editable) return
    const [lx, ly] = lab(p, 0)
    drag = { kind, key, sx: e.clientX, sy: e.clientY, ox: kind === 'marker' ? p.x * W.value : lx, oy: kind === 'marker' ? p.y * H.value : ly, moved: false }
    return
  }
  if (mode.value === 'add' && props.editable) {
    const [ix, iy] = toImage(e)
    if (ix < 0 || iy < 0 || ix > W.value || iy > H.value) return
    const key = `new-${++seq}`
    pts.value.push({
      key, label: t('新{p0}{p1}', { p0: seq, p1: componentLetter[newComp.value] }), component: newComp.value, medium: newMedium.value,
      x: clamp(ix / W.value), y: clamp(iy / H.value), lx: null, ly: null, dirty: true, accessible: true, insulated: false,
    })
    selected.value = key
    relayoutCache()
    return
  }
  selected.value = ''
  drag = { kind: 'pan', sx: e.clientX, sy: e.clientY, ox: tx.value, oy: ty.value, moved: false }
}

function onMove(e: PointerEvent) {
  if (!drag) return
  const dx = e.clientX - drag.sx, dy = e.clientY - drag.sy
  if (Math.abs(dx) + Math.abs(dy) > 2) drag.moved = true
  if (drag.kind === 'pan') {
    tx.value = drag.ox + dx
    ty.value = drag.oy + dy
    return
  }
  const p = pts.value.find((x) => x.key === drag!.key)
  if (!p || !drag.moved) return
  const nx = clamp((drag.ox + dx / scale.value) / W.value), ny = clamp((drag.oy + dy / scale.value) / H.value)
  if (drag.kind === 'marker') {
    p.x = nx
    p.y = ny
  } else {
    p.lx = nx
    p.ly = ny
  }
  p.dirty = true
}

function onUp() {
  if (drag && drag.kind !== 'pan' && drag.moved) relayoutCache()
  drag = null
}

function touch(p: Pt) {
  p.dirty = true
  if (!p.id) p.label = p.label.replace(/[A-Z]$/, componentLetter[p.component])
}

async function removeSelected() {
  const p = sel.value
  if (!p) return
  if (!p.id) {
    pts.value = pts.value.filter((x) => x.key !== p.key)
  } else {
    pendingRemoved.value.push(p.key)
  }
  selected.value = ''
  relayoutCache()
}

function onKey(e: KeyboardEvent) {
  const typing = e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement
  if (aiCur.value && !typing) {
    if (e.key === 'Enter') return aiAccept()
    if (e.key === 'Delete' || e.key === 'Backspace') return aiIgnore()
  }
  if ((e.key === 'Delete' || e.key === 'Backspace') && selected.value && props.editable && !(e.target instanceof HTMLInputElement) && !(e.target instanceof HTMLTextAreaElement)) removeSelected()
  if (e.key === 'Escape') mode.value = 'select'
}

async function save() {
  let reason = ''
  if (pendingRemoved.value.length) {
    try {
      const r = await ElMessageBox.prompt(t('将永久移除 {p0} 个密封点（保留历史记录）。请填写原因：', { p0: pendingRemoved.value.length }), t('移除密封点'), { inputValidator: (v) => !!v?.trim() || t('请填写原因') })
      reason = r.value
    } catch {
      return
    }
  }
  for (const p of pts.value) {
    if (!p.id && p.accessible === false && !p.reason?.trim()) {
      selected.value = p.key
      return ElMessage.error(t('不可达密封点须写明原因'))
    }
  }
  saving.value = true
  try {
    const points = pts.value
      .filter((p) => p.dirty && !pendingRemoved.value.includes(p.key))
      .map((p) => (p.id
        ? { id: p.id, x: p.x, y: p.y, label_x: p.lx, label_y: p.ly }
        : { component: p.component, medium: p.medium, x: p.x, y: p.y, label_x: p.lx, label_y: p.ly, size_mm: p.size_mm ?? null,
            insulated: !!p.insulated, accessible: p.accessible !== false, inaccessible_reason: p.reason ?? '', origin: p.origin ?? 'manual', ai_ref: p.aiRef ?? '' }))
    const r = await api.post(`/api/groups/${props.groupId}/marking`, { photo_id: props.photo.id, points, removed: pendingRemoved.value, reason })
    ElMessage.success(t('已保存：新增 {p0}，移动 {p1}，移除 {p2}', { p0: r.created.length, p1: r.updated, p2: r.removed }))
    emit('saved')
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    saving.value = false
  }
}

function openRendered() {
  window.open(`/api/photos/${props.photo.id}/marked.jpg?max=3000`, '_blank')
}

watch(() => [props.points, props.photo.id], () => { load(); nextTick(fit) })
watch(() => props.photo.id, () => { ai.value = null; aiSel.value = null })
onMounted(() => {
  load()
  nextTick(fit)
  window.addEventListener('keydown', onKey)
  window.addEventListener('resize', fit)
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKey)
  window.removeEventListener('resize', fit)
})
defineExpose({ dirty })
</script>

<style scoped>
.editor { display: flex; flex-direction: column; gap: 8px; }
.toolbar { margin: 0; }
.spacer { flex: 1; }
.body { display: flex; gap: 12px; }
.canvas { flex: 1; height: 620px; background: #2a2f37; border-radius: 6px; overflow: hidden; position: relative; touch-action: none; user-select: none; cursor: grab; }
.canvas.add { cursor: crosshair; }
.canvas circle, .canvas rect { cursor: move; }
.ailbl { font-family: ui-monospace, Consolas, monospace; font-weight: 700; fill: #fff; paint-order: stroke; stroke: #6941c6; pointer-events: none; }
.canvas circle[data-kind='ai'] { cursor: pointer; }
.lbl { font-family: ui-monospace, Consolas, monospace; font-weight: 600; fill: #1a1a1a; pointer-events: none; }
.side { width: 240px; flex-shrink: 0; background: var(--sl-surface-2); border: 1px solid var(--sl-border); border-radius: 6px; padding: 12px; }
.side-title { font-weight: 600; margin-bottom: 10px; font-family: ui-monospace, Consolas, monospace; word-break: break-all; }
.side-actions { display: flex; gap: 8px; }
</style>
