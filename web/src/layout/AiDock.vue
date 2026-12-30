<template>
  <aside class="dock" :class="{ open: assistant.open }" :aria-label="t('AI 助手')" @keydown.esc="overlay && close()">
    <!-- Collapsed: a thin strip at the edge; the shell keeps a column for it, so it never covers the page. -->
    <button v-if="!assistant.open" class="edge" type="button" :class="{ off: !aiReady }" :title="t('打开 AI 面板')" data-test="assistant-edge" @click="emit('toggle')">
      <span class="spk" aria-hidden="true" />
      <span class="vt"><b>AI</b>{{ t('助手') }}</span>
      <em v-if="shell.pulse?.ai_drafts" class="cnt sl-num" :title="t('AI 待批')">{{ shell.pulse.ai_drafts }}</em>
    </button>

    <div v-else class="panel" data-test="assistant-panel">
      <div class="rz" role="separator" aria-orientation="vertical" :aria-label="t('拖动调整宽度')" :title="t('拖动调整宽度，双击恢复')" @pointerdown="startResize" @dblclick="setDockWidth(400)" />
      <div class="ph">
        <span class="spk big" aria-hidden="true" />
        <b class="ttl">{{ t('AI 助手') }}</b>
        <span class="mode" :class="aiReady ? 'on' : 'off'">{{ aiReady ? t('已连接模型') : t('未启用') }}</span>
        <span class="spacer" />
        <el-tooltip :content="t('新对话')" placement="bottom">
          <el-button text size="small" :aria-label="t('新对话')" :disabled="busy || !assistant.messages.length" @click="newChat"><el-icon><Plus /></el-icon></el-button>
        </el-tooltip>
        <el-tooltip :content="t('收起到右边')" placement="bottom">
          <el-button text size="small" :aria-label="t('收起到右边')" data-test="dock-collapse" @click="close"><el-icon><DArrowRight /></el-icon></el-button>
        </el-tooltip>
      </div>

      <div v-if="!aiReady" class="offbar">
        <div class="ob1"><el-icon><Lock /></el-icon><b>{{ t('AI 功能未启用') }}</b></div>
        <div class="muted small">{{ t('没有配置模型时，其他功能照常使用。可以用顶部的搜索框（Ctrl K）查找密封点、任务和页面。') }}</div>
        <el-button v-if="can('admin.settings')" size="small" type="primary" plain @click="router.push('/admin/settings')">{{ t('去配置模型') }}</el-button>
        <span v-else class="muted small">{{ t('请联系管理员配置模型。') }}</span>
      </div>

      <div ref="scroller" class="body">
        <div v-if="!assistant.messages.length" class="hello">
          <div class="hh"><BrandMark :size="26" :animated="busy" />{{ t('我是蜂元智能LDAR 的 AI 助手。') }}</div>
          <ul class="how">
            <li>{{ t('可以问台账、检测、维修、排放和法规问题，回答带出处。') }}</li>
            <li>{{ t('只查询和解释，不改记录；看到的数据和你的权限一致。') }}</li>
            <li>{{ t('检测值、时间、检测人和仪器由现场记录，AI 不生成也不修改。') }}</li>
          </ul>
          <div v-if="aiReady" class="hints">
            <button v-for="q in suggestions" :key="q" class="hint" type="button" @click="send(q)">{{ q }}</button>
          </div>
        </div>

        <div v-for="(m, i) in assistant.messages" :key="i" class="msg" :class="m.role">
          <div v-if="m.role === 'user'" class="bubble">{{ m.text }}</div>
          <div v-else class="answer">
            <div v-if="m.error" class="err">{{ m.error }}</div>
            <template v-else-if="m.answer">
              <div v-if="m.answer.steps.length" class="steps small muted">
                <el-icon><Search /></el-icon>
                <span v-for="(s, k) in m.answer.steps" :key="k" :class="{ bad: !s.ok }">{{ k ? listSep : '' }}{{ t(s.title || s.tool) }}</span>
              </div>
              <div class="text">
                <template v-for="(b, bi) in blocks(m.answer.text)" :key="bi">
                  <table v-if="b.rows" class="md-table">
                    <tr v-for="(row, ri) in b.rows" :key="ri">
                      <component :is="ri === 0 ? 'th' : 'td'" v-for="(c, ci) in row" :key="ci">{{ c }}</component>
                    </tr>
                  </table>
                  <div v-else :class="b.heading ? 'md-h' : 'md-p'">
                    <template v-for="(seg, k) in segments(b.text)" :key="k">
                      <sup v-if="seg.ref" class="cite" :class="{ dead: !m.answer.sources[seg.ref - 1] }" role="button" tabindex="0" @click="toggleSrc(i, seg.ref)" @keydown.enter="toggleSrc(i, seg.ref)">[{{ seg.ref }}]</sup>
                      <span v-else>{{ seg.text }}</span>
                    </template>
                  </div>
                </template>
              </div>
              <div v-if="m.answer.links.length" class="links">
                <button v-for="l in m.answer.links" :key="l.path" class="chip-link" type="button" @click="go(l.path)"><el-icon><Position /></el-icon>{{ t(l.title) }}</button>
              </div>
              <div v-if="m.answer.sources.length" class="sources">
                <div v-for="(s, k) in m.answer.sources.slice(0, 6)" :key="k" class="src" :class="{ open: openSrc === i + ':' + (k + 1) }">
                  <div class="src-head" role="button" tabindex="0" @click="toggleSrc(i, k + 1)" @keydown.enter="toggleSrc(i, k + 1)">
                    <span class="n">[{{ k + 1 }}]</span>
                    <span class="src-name">{{ s.source }} {{ s.clause }}</span>
                    <el-tag v-if="!s.builtin" size="small" effect="plain">{{ t('本单位资料') }}</el-tag>
                  </div>
                  <div v-if="openSrc === i + ':' + (k + 1)" class="src-text small">{{ s.text }}</div>
                </div>
              </div>
              <div class="foot small muted">
                <span>{{ t('AI 生成，仅供参考；数字来自系统数据，标准以官方文本为准') }}</span>
                <span class="spacer" />
                <el-button text size="small" :type="m.feedback === 1 ? 'primary' : ''" :aria-label="t('有用')" @click="feedback(m, 1)">👍</el-button>
                <el-button text size="small" :type="m.feedback === -1 ? 'danger' : ''" :aria-label="t('没用')" @click="feedback(m, -1)">👎</el-button>
              </div>
            </template>
          </div>
        </div>
        <div v-if="busy" class="msg assistant">
          <div class="answer thinking muted small"><BrandMark :size="18" animated /> {{ t('正在查询…') }}</div>
        </div>
      </div>

      <div class="input">
        <div class="ctx small muted">
          <el-icon><Location /></el-icon><span>{{ t('当前页面：{p0}', { p0: pageTitle }) }}</span>
          <template v-if="entName"><span class="dot">·</span><span>{{ entName }}</span></template>
        </div>
        <div class="box" :class="{ disabled: !aiReady }">
          <el-input v-model="draft" type="textarea" :autosize="{ minRows: 2, maxRows: 6 }" resize="none" :placeholder="t('输入问题，Enter 发送，Shift+Enter 换行')"
            :disabled="busy || !aiReady" @keydown.enter.exact.prevent="send()" />
          <el-button class="send" type="primary" circle :icon="Promotion" :loading="busy" :disabled="!draft.trim() || !aiReady" :aria-label="t('发送')" @click="send()" />
        </div>
      </div>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Plus, DArrowRight, Lock, Search, Promotion, Position, Location } from '@element-plus/icons-vue'
import BrandMark from '@/components/BrandMark.vue'
import { api, errMsg } from '@/api'
import { session, can } from '@/store'
import { assistant, type Answer, type Message } from '@/assistant'
import { t, listSep } from '@/i18n'
import { shell, setDockWidth, DOCK_MIN, DOCK_MAX } from './shell'
import { crumbsOf } from './nav'

const props = defineProps<{ overlay: boolean }>()
const emit = defineEmits<{ toggle: [] }>()
const route = useRoute()
const router = useRouter()
const draft = ref('')
const busy = ref(false)
const scroller = ref<HTMLElement>()
const openSrc = ref('')
const aiReady = computed(() => !!session.health?.ai)
const entID = computed(() => assistant.enterprise || session.enterprise)
const entName = computed(() => session.enterprises.find((e) => e.id === entID.value)?.name ?? '')
const pageTitle = computed(() => {
  const c = crumbsOf(route.path, String(route.meta.title ?? ''))
  return c[c.length - 1]?.label ?? ''
})

function close() {
  if (assistant.open) emit('toggle')
}
function newChat() {
  assistant.messages = []
  assistant.enterprise = ''
}

const suggestions = computed(() => {
  const p = route.path
  if (p.startsWith('/repairs')) return [t('哪些维修任务已经超期或 3 天内到期？'), t('延迟修复要满足什么条件？')]
  if (p.startsWith('/leaks')) return [t('近 3 年哪些密封点反复泄漏？'), t('哪类密封点的泄漏率最高？')]
  if (p.startsWith('/estimate')) return [t('没有检测值的密封点怎么算排放量？'), t('检测数据满足什么条件才能用相关方程法？')]
  if (p.startsWith('/selfcheck')) return [t('解读今年的合规自查结果，优先处理什么？'), t('什么情况下要按平均排放系数法核算？')]
  if (p.startsWith('/emission')) return [t('今年排放最大的是哪些密封点和装置？'), t('泄漏和未泄漏的排放量分别是怎么算的？')]
  if (p.startsWith('/plans') || p.startsWith('/tasks')) return [t('哪些检测任务逾期或进度落后？'), t('不同密封点的检测频次要求是什么？')]
  if (p.startsWith('/qc')) return [t('哪些仪器的检定快到期了？'), t('仪器检查的漂移要求是什么？')]
  return [t('今年的泄漏率是多少？哪些装置泄漏最多？'), t('有哪些维修快到期了？'), t('不可达密封点怎么认定？'), t('GB 31570 的泄漏认定浓度是多少？')]
})

// Models often answer in Markdown. Headings and tables are rendered as such (built as elements, never as HTML);
// everything else stays plain text, where list markers read fine.
type Block = { text: string; heading?: boolean; rows?: string[][] }
function blocks(text: string): Block[] {
  const out: Block[] = []
  let para: string[] = []
  const flush = () => {
    const s = para.join('\n').replace(/^\n+|\n+$/g, '')
    if (s) out.push({ text: s })
    para = []
  }
  const lines = text.replace(/\r/g, '').split('\n')
  for (let i = 0; i < lines.length; i++) {
    const l = lines[i]
    const h = l.match(/^#{1,6}\s+(.*)$/)
    if (h) {
      flush()
      out.push({ text: h[1].replace(/\*\*/g, ''), heading: true })
      continue
    }
    if (/^\s*\|.*\|\s*$/.test(l) && i + 1 < lines.length && /^\s*\|?\s*:?-{2,}/.test(lines[i + 1])) {
      flush()
      const rows: string[][] = []
      for (; i < lines.length && /^\s*\|/.test(lines[i]); i++) {
        if (/^\s*\|?[\s:|-]+\|?\s*$/.test(lines[i])) continue
        rows.push(lines[i].trim().replace(/^\||\|$/g, '').split('|').map((c) => c.trim().replace(/\*\*/g, '')))
      }
      i--
      out.push({ text: '', rows })
      continue
    }
    if (/^\s*(-{3,}|\*{3,})\s*$/.test(l)) continue
    para.push(l)
  }
  flush()
  return out
}

function segments(text: string) {
  const out: { text?: string; ref?: number }[] = []
  const re = /\[(\d{1,2})\]/g
  let last = 0
  let m: RegExpExecArray | null
  const clean = text.replace(/\*\*/g, '').replace(/\n{3,}/g, '\n\n')
  while ((m = re.exec(clean))) {
    if (m.index > last) out.push({ text: clean.slice(last, m.index) })
    out.push({ ref: Number(m[1]) })
    last = m.index + m[0].length
  }
  if (last < clean.length) out.push({ text: clean.slice(last) })
  return out
}

function toggleSrc(i: number, n: number) {
  const k = i + ':' + n
  openSrc.value = openSrc.value === k ? '' : k
}

function go(path: string) {
  router.push(path)
  if (props.overlay) close()
}

async function scrollDown() {
  await nextTick()
  scroller.value?.scrollTo({ top: scroller.value.scrollHeight, behavior: 'smooth' })
}

async function send(q?: string) {
  const question = (q ?? draft.value).trim()
  if (!question || busy.value) return
  const history = assistant.messages
    .filter((m) => !m.error)
    .slice(-8)
    .map((m) => ({ role: m.role, text: m.role === 'user' ? m.text : m.answer?.text ?? '' }))
  assistant.messages.push({ role: 'user', text: question })
  draft.value = ''
  busy.value = true
  scrollDown()
  try {
    const a = await api.post<Answer>('/api/assistant', { question, history, enterprise_id: entID.value, page: route.path })
    assistant.messages.push({ role: 'assistant', text: a.text, answer: a })
  } catch (e) {
    assistant.messages.push({ role: 'assistant', text: '', error: errMsg(e) })
  } finally {
    busy.value = false
    scrollDown()
  }
}

async function feedback(m: Message, v: number) {
  if (!m.answer || m.feedback === v) return
  try {
    await api.post(`/api/assistant/${m.answer.id}/feedback`, { value: v })
    m.feedback = v
  } catch {
    /* feedback is best effort */
  }
}

// A question handed over by a page ("AI 解读" buttons) is sent once the panel is open.
function takePending() {
  if (assistant.pending && assistant.open && !busy.value && aiReady.value) {
    const q = assistant.pending
    assistant.pending = ''
    nextTick(() => send(q))
  }
}
watch(() => [assistant.pending, assistant.open], takePending, { immediate: true })

// Drag the left edge to resize; the main area reflows as the column changes.
function startResize(e: PointerEvent) {
  const x0 = e.clientX
  const w0 = shell.dockWidth
  const el = e.currentTarget as HTMLElement
  el.setPointerCapture(e.pointerId)
  document.body.classList.add('sl-resizing')
  const move = (ev: PointerEvent) => {
    shell.dockWidth = Math.min(DOCK_MAX, Math.max(DOCK_MIN, w0 + x0 - ev.clientX))
  }
  const up = () => {
    el.removeEventListener('pointermove', move)
    el.removeEventListener('pointerup', up)
    document.body.classList.remove('sl-resizing')
    setDockWidth(shell.dockWidth)
  }
  el.addEventListener('pointermove', move)
  el.addEventListener('pointerup', up)
}
</script>

<style scoped>
.dock { grid-area: dock; min-width: 0; min-height: 0; position: relative; z-index: calc(var(--sl-z-shell) - 2); }
.edge { width: 100%; height: 100%; display: flex; flex-direction: column; align-items: center; gap: 10px; padding: 14px 0; border: 0; border-left: 1px solid var(--sl-border); cursor: pointer;
  background: var(--sl-glass-strong); backdrop-filter: var(--sl-glass-blur); color: var(--sl-text-2); font: inherit; }
.edge:hover { background: var(--sl-surface); color: var(--sl-text); }
.edge.off { color: var(--sl-text-3); }
.spk { width: 14px; height: 14px; flex: none; background: var(--sl-ai-grad); clip-path: polygon(50% 0, 62% 38%, 100% 50%, 62% 62%, 50% 100%, 38% 62%, 0 50%, 38% 38%); }
.spk.big { width: 18px; height: 18px; }
.off .spk { background: var(--sl-text-3); }
.vt { writing-mode: vertical-rl; font-size: var(--sl-fs-xs); letter-spacing: 0.2em; }
.vt b { font-weight: 800; letter-spacing: 0.06em; margin-bottom: 4px; background: var(--sl-ai-grad); -webkit-background-clip: text; background-clip: text; color: transparent; }
.cnt { font-style: normal; font-size: 10.5px; background: var(--sl-amber); color: #fff; border-radius: var(--sl-r-pill); min-width: 18px; text-align: center; line-height: 17px; }

.panel { position: relative; height: 100%; display: flex; flex-direction: column; background: var(--sl-glass-strong); backdrop-filter: var(--sl-glass-blur); border-left: 1px solid var(--sl-border); }
.panel::before { content: ''; position: absolute; left: -1px; top: 0; bottom: 0; width: 2px; background: var(--sl-ai-grad); opacity: 0.55; pointer-events: none; }
.rz { position: absolute; left: -4px; top: 0; bottom: 0; width: 8px; cursor: col-resize; z-index: 2; }
.ph { display: flex; align-items: center; gap: 8px; padding: 10px 8px 10px 14px; border-bottom: 1px solid var(--sl-border); }
.ttl { font-size: var(--sl-fs-md); }
.mode { font-size: var(--sl-fs-2xs); padding: 0 7px; line-height: 18px; border-radius: var(--sl-r-pill); }
.mode.on { color: var(--sl-ok-ink); background: var(--sl-ok-soft); }
.mode.off { color: var(--sl-text-3); background: var(--sl-off-soft); }
.ph .el-button { margin: 0; }

.offbar { margin: 12px 14px 0; padding: 12px; border-radius: var(--sl-r-md); background: var(--sl-surface-2); border: 1px dashed var(--sl-border-strong); display: flex; flex-direction: column; gap: 6px; align-items: flex-start; }
.ob1 { display: flex; align-items: center; gap: 6px; color: var(--sl-text); }

.body { flex: 1; overflow-y: auto; padding: 14px; }
.hello { padding: 4px 2px 8px; }
.hh { display: flex; align-items: center; gap: 10px; font-weight: 700; font-size: var(--sl-fs-md); margin-bottom: 10px; }
.how { margin: 0 0 14px; padding-left: 18px; color: var(--sl-text-2); font-size: var(--sl-fs-sm); line-height: 1.75; }
.hints { display: flex; flex-direction: column; gap: 8px; }
.hint { text-align: left; border: 1px solid var(--sl-border); background: var(--sl-surface); border-radius: var(--sl-r-md); padding: 8px 12px; font: inherit; font-size: var(--sl-fs-sm);
  color: var(--sl-text-2); cursor: pointer; line-height: 1.45; transition: border-color var(--sl-dur-1), background var(--sl-dur-1); }
.hint:hover { border-color: transparent; background: linear-gradient(var(--sl-surface), var(--sl-surface)) padding-box, var(--sl-ai-grad) border-box; color: var(--sl-text); }

.msg { margin-bottom: 14px; display: flex; }
.msg.user { justify-content: flex-end; }
.bubble { background: var(--sl-primary); color: #fff; padding: 8px 12px; border-radius: 12px 12px 3px 12px; max-width: 85%; white-space: pre-wrap; line-height: 1.55; }
.answer { width: 100%; background: var(--sl-surface); border: 1px solid var(--sl-border); border-radius: 3px 12px 12px 12px; padding: 10px 12px; box-shadow: var(--sl-e1); }
.answer.thinking { display: flex; align-items: center; gap: 8px; width: auto; }
.answer .text { line-height: 1.7; }
.md-p { white-space: pre-wrap; margin: 0 0 8px; }
.md-h { font-weight: 700; margin: 10px 0 4px; }
.md-table { border-collapse: collapse; margin: 4px 0 10px; font-size: 12px; width: 100%; }
.md-table th, .md-table td { border: 1px solid var(--sl-border); padding: 3px 6px; text-align: left; vertical-align: top; }
.md-table th { background: var(--sl-surface-2); font-weight: 600; }
.steps { display: flex; align-items: center; gap: 4px; flex-wrap: wrap; margin-bottom: 6px; }
.steps .bad { text-decoration: line-through; }
.cite { color: var(--sl-primary-text); cursor: pointer; font-weight: 700; padding: 0 1px; }
.cite.dead { color: var(--sl-text-3); cursor: default; }
.links { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 10px; }
.chip-link { display: inline-flex; align-items: center; gap: 4px; border: 1px solid var(--sl-border); background: var(--sl-primary-soft); color: var(--sl-primary-text); border-radius: var(--sl-r-pill);
  padding: 2px 10px; font: inherit; font-size: var(--sl-fs-xs); cursor: pointer; }
.chip-link:hover { border-color: var(--sl-primary); }
.sources { margin-top: 10px; border-top: 1px dashed var(--sl-border); padding-top: 8px; }
.src-head { display: flex; align-items: center; gap: 6px; cursor: pointer; padding: 3px 0; font-size: 12px; }
.src-head .n { color: var(--sl-primary-text); font-weight: 700; }
.src-text { background: var(--sl-surface-2); border: 1px solid var(--sl-border); border-radius: 6px; padding: 8px 10px; margin: 4px 0 6px; white-space: pre-wrap; line-height: 1.6; }
.foot { display: flex; align-items: center; margin-top: 8px; }
.foot .el-button { margin: 0; padding: 4px; }
.err { color: var(--sl-leak); }

.input { border-top: 1px solid var(--sl-border); padding: 8px 12px 12px; display: flex; flex-direction: column; gap: 6px; }
.ctx { display: flex; align-items: center; gap: 4px; min-width: 0; white-space: nowrap; overflow: hidden; }
.ctx span { overflow: hidden; text-overflow: ellipsis; }
.ctx .dot { color: var(--sl-border-strong); }
.box { position: relative; border-radius: var(--sl-r-md); padding: 1px; background: var(--sl-ai-grad); }
.box.disabled { background: var(--sl-border); }
.box :deep(.el-textarea__inner) { border-radius: 7px; box-shadow: none; padding-right: 44px; background: var(--sl-surface); }
.send { position: absolute; right: 8px; bottom: 8px; }
</style>

<style>
body.sl-resizing { cursor: col-resize; user-select: none; }
</style>
