<template>
  <el-dialog v-model="assistant.palette" :show-close="false" width="600px" top="12vh" class="cmd-dialog" append-to-body @open="focus" @opened="focus" @closed="reset">
    <div class="cmd">
      <el-input ref="input" v-model="q" size="large" :prefix-icon="Search" :placeholder="t('搜索群组、密封点编号、任务、页面，或直接提问')" @keydown="onKey" />
      <div class="results" role="listbox">
        <template v-for="(sec, si) in sections" :key="sec.title">
          <div v-if="sec.items.length" class="sec small muted">{{ sec.title }}</div>
          <div v-for="(it, k) in sec.items" :key="si + ':' + k" class="item" :class="{ active: flat.indexOf(it) === cursor }" role="option"
            :aria-selected="flat.indexOf(it) === cursor" @mouseenter="cursor = flat.indexOf(it)" @click="pick(it)">
            <el-icon class="ico"><component :is="it.icon" /></el-icon>
            <span class="title" :class="{ mono: it.mono }">{{ it.title }}</span>
            <span class="sub muted small">{{ it.sub }}</span>
          </div>
        </template>
        <div v-if="loading" class="small muted empty">{{ t('搜索中…') }}</div>
        <div v-else-if="q.trim() && !flat.length" class="small muted empty">{{ t('没有找到') }}</div>
      </div>
      <div class="hint small muted">
        <span><kbd>↑</kbd><kbd>↓</kbd> {{ t('选择') }}</span>
        <span><kbd>Enter</kbd> {{ t('打开') }}</span>
        <span><kbd>Esc</kbd> {{ t('关闭') }}</span>
      </div>
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, markRaw, nextTick, ref, watch, type Component } from 'vue'
import { useRouter } from 'vue-router'
import { Search, Document, Location, Aim, Tools, MagicStick, Promotion } from '@element-plus/icons-vue'
import { api } from '@/api'
import { session, can } from '@/store'
import { assistant, askAssistant } from '@/assistant'
import { label } from '@/labels'
import { t } from '@/i18n'

interface Item {
  title: string
  sub?: string
  icon: Component
  mono?: boolean
  path?: string
  ask?: string
}

const router = useRouter()
const input = ref<{ focus: () => void }>()
const q = ref('')
const cursor = ref(0)
const loading = ref(false)
const found = ref<Item[]>([])

const kindIcon: Record<string, Component> = { group: markRaw(Location), point: markRaw(Location), task: markRaw(Aim), repair: markRaw(Tools) }
const kindName = computed<Record<string, string>>(() => ({ group: t('群组'), point: t('密封点'), task: t('检测任务'), repair: t('维修任务') }))

// Pages in menu order.
const navOrder = ['/', '/groups', '/plans', '/repairs', '/leaks', '/qc', '/selfcheck', '/emission', '/estimate', '/reports', '/ai/drafts', '/ai/workers', '/ai/kb', '/packs', '/admin/users', '/admin/audit', '/admin/settings', '/account']
const pages = computed<Item[]>(() => {
  const out: Item[] = []
  const routes = router.getRoutes().filter((r) => r.meta?.title && !r.path.includes(':') && r.path !== '/login')
  routes.sort((a, b) => (navOrder.indexOf(a.path) + 1 || 99) - (navOrder.indexOf(b.path) + 1 || 99))
  for (const r of routes) out.push({ title: r.meta.title as string, sub: r.path, icon: markRaw(Document), path: r.path })
  for (const e of Object.values(session.entities)) {
    if (can(e.read_perm)) out.push({ title: e.label, sub: `/e/${e.name}`, icon: markRaw(Document), path: `/e/${e.name}` })
  }
  return out
})

const sections = computed(() => {
  const s = q.value.trim().toLowerCase()
  const pg = s ? pages.value.filter((p) => p.title.toLowerCase().includes(s) || (p.sub ?? '').includes(s)).slice(0, 6) : pages.value.slice(0, 6)
  const ask: Item[] = s && session.health?.ai && can('ai.use') ? [{ title: t('问 AI 助手：{p0}', { p0: q.value.trim() }), icon: markRaw(MagicStick), ask: q.value.trim() }] : []
  if (!s && session.health?.ai && can('ai.use')) ask.push({ title: t('打开 AI 助手'), icon: markRaw(Promotion), ask: '' })
  return [
    { title: t('记录'), items: found.value },
    { title: t('页面'), items: pg },
    { title: 'AI', items: ask },
  ]
})
const flat = computed(() => sections.value.flatMap((s) => s.items))

let timer = 0
let seq = 0
watch(q, (v) => {
  cursor.value = 0
  clearTimeout(timer)
  const s = v.trim()
  if (s.length < 2) {
    found.value = []
    return
  }
  timer = window.setTimeout(async () => {
    const my = ++seq
    loading.value = true
    try {
      const r = await api.get<{ items: { kind: string; title: string; sub: string; path: string }[] }>('/api/search', { q: s, enterprise_id: session.enterprise })
      if (my !== seq) return
      found.value = r.items.map((x) => ({
        title: x.title,
        sub: `${kindName.value[x.kind] ?? x.kind} · ${x.kind === 'point' ? label(x.sub) : x.kind === 'repair' ? label(x.sub) : x.sub}`,
        icon: kindIcon[x.kind] ?? markRaw(Document),
        mono: x.kind === 'group' || x.kind === 'point' || x.kind === 'repair',
        path: x.path,
      }))
    } catch {
      if (my === seq) found.value = []
    } finally {
      if (my === seq) loading.value = false
    }
  }, 220)
})

function onKey(e: Event) {
  const k = (e as KeyboardEvent).key
  if (k === 'ArrowDown') {
    e.preventDefault()
    cursor.value = Math.min(cursor.value + 1, flat.value.length - 1)
  } else if (k === 'ArrowUp') {
    e.preventDefault()
    cursor.value = Math.max(cursor.value - 1, 0)
  } else if (k === 'Enter') {
    e.preventDefault()
    const it = flat.value[cursor.value]
    if (it) pick(it)
    else if (q.value.trim() && session.health?.ai) pick({ title: '', icon: MagicStick, ask: q.value.trim() })
  }
}

function pick(it: Item) {
  assistant.palette = false
  if (it.ask !== undefined) askAssistant(it.ask)
  else if (it.path) router.push(it.path)
}

function focus() {
  nextTick(() => input.value?.focus())
}
function reset() {
  q.value = ''
  found.value = []
  cursor.value = 0
}
</script>

<style scoped>
.cmd { display: flex; flex-direction: column; gap: 8px; }
.results { max-height: 52vh; overflow-y: auto; }
.sec { padding: 8px 8px 4px; }
.item { display: flex; align-items: center; gap: 10px; padding: 8px 10px; border-radius: 6px; cursor: pointer; }
.item.active { background: var(--el-color-primary-light-9); }
.item .ico { color: var(--sl-muted); }
.item .title { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.item .sub { margin-left: auto; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; max-width: 45%; }
.empty { padding: 14px 10px; }
.hint { display: flex; gap: 14px; border-top: 1px solid var(--sl-border); padding-top: 8px; }
kbd { font-family: inherit; font-size: 11px; border: 1px solid var(--sl-border); border-bottom-width: 2px; border-radius: 4px; padding: 0 4px; margin-right: 2px; background: var(--sl-surface-2); }
</style>

<style>
.cmd-dialog .el-dialog__header { display: none; }
.cmd-dialog .el-dialog__body { padding: 14px; }
</style>
