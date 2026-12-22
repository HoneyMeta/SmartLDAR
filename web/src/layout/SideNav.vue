<template>
  <nav class="nav" :class="{ collapsed }" :aria-label="t('主菜单')" data-test="side-nav">
    <div v-if="!collapsed" class="search">
      <el-icon class="si"><Search /></el-icon>
      <input ref="inp" v-model="q" class="sq" :placeholder="t('筛选菜单')" :aria-label="t('筛选菜单')" @keydown.enter.prevent="goFirst" @keydown.esc="q = ''" />
      <kbd v-if="!q" class="kh">/</kbd>
      <button v-else class="clr" type="button" :aria-label="t('清空')" @click="q = ''"><el-icon><Close /></el-icon></button>
    </div>

    <el-scrollbar class="scroll">
      <div v-if="!collapsed && q" class="results">
        <router-link v-for="h in hits" :key="h.item.path" class="item" :to="h.item.path" :class="{ active: isActive(h.item.path) }" @click="picked">
          <span class="lbl" v-html="mark(h.item.title)" /><span class="grp">{{ h.group.title }}</span>
        </router-link>
        <div v-if="!hits.length" class="none">{{ t('没有匹配的菜单。') }}<kbd>Ctrl</kbd>+<kbd>K</kbd> {{ t('可以搜索记录或提问。') }}</div>
      </div>

      <template v-else-if="!collapsed">
        <router-link class="item home" to="/" :class="{ active: route.path === '/' }" @click="picked"><el-icon><HomeFilled /></el-icon><span class="lbl">{{ t('工作台') }}</span></router-link>
        <section v-for="g in groups" :key="g.key" class="sec" :class="{ open: openSet.has(g.key), cur: g.key === curGroup }">
          <button class="gh" type="button" :aria-expanded="openSet.has(g.key)" @click="toggle(g.key)">
            <el-icon class="gi"><component :is="g.icon" /></el-icon><span class="gl">{{ g.title }}</span><el-icon class="chev"><ArrowRight /></el-icon>
          </button>
          <div v-show="openSet.has(g.key)" class="items">
            <router-link v-for="it in g.items" :key="it.path" class="item" :to="it.path" :class="{ active: isActive(it.path) }" @click="picked">
              <span class="lbl">{{ it.title }}</span>
            </router-link>
          </div>
        </section>
      </template>

      <template v-else>
        <el-tooltip :content="t('工作台')" placement="right">
          <router-link class="rail" to="/" :class="{ cur: route.path === '/' }" :aria-label="t('工作台')"><el-icon><HomeFilled /></el-icon></router-link>
        </el-tooltip>
        <el-popover v-for="g in groups" :key="g.key" placement="right-start" :width="210" trigger="hover" :show-after="60" :hide-after="120" popper-class="sl-nav-pop" :offset="6">
          <template #reference>
            <button class="rail" type="button" :class="{ cur: g.key === curGroup }" :aria-label="g.title" @click="router.push(g.items[0].path)"><el-icon><component :is="g.icon" /></el-icon></button>
          </template>
          <div class="pop-h">{{ g.title }}</div>
          <router-link v-for="it in g.items" :key="it.path" class="item" :to="it.path" :class="{ active: isActive(it.path) }"><span class="lbl">{{ it.title }}</span></router-link>
        </el-popover>
      </template>
    </el-scrollbar>

    <button class="fold" type="button" :aria-label="collapsed ? t('展开菜单') : t('收起菜单')" :title="collapsed ? t('展开菜单') : t('收起菜单')" data-test="nav-fold" @click="$emit('toggle')">
      <el-icon><Expand v-if="collapsed" /><Fold v-else /></el-icon><span v-if="!collapsed">{{ t('收起菜单') }}</span>
    </button>
  </nav>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Search, Close, HomeFilled, ArrowRight, Expand, Fold } from '@element-plus/icons-vue'
import { session } from '@/store'
import { t } from '@/i18n'
import { findNav, navGroups, navPathOf } from './nav'

const props = defineProps<{ collapsed: boolean }>()
const emit = defineEmits<{ toggle: []; navigate: [] }>()
const route = useRoute()
const router = useRouter()
const q = ref('')
const inp = ref<HTMLInputElement>()
const groups = computed(() => (session.user, session.entities, navGroups()))
const curGroup = computed(() => findNav(route.path, groups.value)?.group.key ?? '')

const KEY = 'smartldar.nav.open'
const openSet = reactive(new Set<string>((() => {
  try {
    return JSON.parse(localStorage.getItem(KEY) ?? '["ledger","detect","repair"]') as string[]
  } catch {
    return ['ledger']
  }
})()))
function save() {
  localStorage.setItem(KEY, JSON.stringify([...openSet]))
}
function toggle(k: string) {
  if (openSet.has(k)) openSet.delete(k)
  else openSet.add(k)
  save()
}
watch(curGroup, (g) => {
  if (g && !openSet.has(g)) {
    openSet.add(g)
    save()
  }
}, { immediate: true })

const isActive = (p: string) => navPathOf(route.path) === p
function picked() {
  q.value = ''
  emit('navigate')
}

const norm = (s: string) => s.toLowerCase().replace(/\s+/g, '')
const hits = computed(() => {
  const k = norm(q.value)
  if (!k) return []
  return groups.value
    .flatMap((g) => g.items.map((item) => ({ group: g, item })))
    .map((h) => {
      const l = norm(h.item.title)
      return { h, score: l.startsWith(k) ? 3 : l.includes(k) ? 2 : (norm(h.group.title) + h.item.path).includes(k) ? 1 : 0 }
    })
    .filter((x) => x.score)
    .sort((a, b) => b.score - a.score)
    .map((x) => x.h)
    .slice(0, 30)
})
const esc = (s: string) => s.replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c] as string)
function mark(label: string) {
  const k = q.value.trim()
  const i = k ? label.toLowerCase().indexOf(k.toLowerCase()) : -1
  return i < 0 ? esc(label) : esc(label.slice(0, i)) + '<mark>' + esc(label.slice(i, i + k.length)) + '</mark>' + esc(label.slice(i + k.length))
}
function goFirst() {
  const h = hits.value[0]
  if (h) {
    router.push(h.item.path)
    picked()
  }
}

// "/" focuses the menu filter when the cursor is not in a field.
function onKey(e: KeyboardEvent) {
  if (e.key !== '/' || e.ctrlKey || e.metaKey || e.altKey || props.collapsed) return
  const el = e.target as HTMLElement | null
  if (el?.closest('input, textarea, [contenteditable=true]')) return
  e.preventDefault()
  inp.value?.focus()
}
onMounted(() => document.addEventListener('keydown', onKey))
onBeforeUnmount(() => document.removeEventListener('keydown', onKey))
</script>

<style scoped>
.nav { display: flex; flex-direction: column; min-height: 0; height: 100%; background: var(--sl-glass-strong); backdrop-filter: var(--sl-glass-blur); border-right: 1px solid var(--sl-border); }
.search { position: relative; margin: 10px 10px 6px; }
.si { position: absolute; left: 9px; top: 50%; transform: translateY(-50%); color: var(--sl-text-3); font-size: 14px; }
.sq { width: 100%; box-sizing: border-box; height: 30px; border: 1px solid var(--sl-border); border-radius: var(--sl-r-md); background: var(--sl-surface-2); padding: 0 26px 0 30px;
  font: inherit; font-size: var(--sl-fs-sm); color: var(--sl-text); outline: none; transition: border-color var(--sl-dur-1), box-shadow var(--sl-dur-1), background var(--sl-dur-1); }
.sq:focus { border-color: var(--sl-primary); background: var(--sl-surface); box-shadow: var(--sl-focus); }
.kh { position: absolute; right: 8px; top: 50%; transform: translateY(-50%); }
.clr { position: absolute; right: 4px; top: 50%; transform: translateY(-50%); border: 0; background: transparent; color: var(--sl-text-3); cursor: pointer; display: grid; place-items: center;
  width: 22px; height: 22px; border-radius: 50%; }
.clr:hover { background: var(--sl-surface-3); }
.scroll { flex: 1; min-height: 0; }
.scroll :deep(.el-scrollbar__view) { padding: 2px 8px 10px; }

.item { display: flex; align-items: center; gap: 8px; padding: 5px 8px 5px 14px; border-radius: var(--sl-r-sm); color: var(--sl-text-2); font-size: var(--sl-fs-sm); text-decoration: none !important;
  position: relative; line-height: 20px; cursor: pointer; }
.item:hover { background: var(--sl-surface-3); color: var(--sl-text); }
.item.active { background: var(--sl-primary-soft); color: var(--sl-primary-text); font-weight: 600; }
.item.active::before { content: ''; position: absolute; left: -2px; top: 6px; bottom: 6px; width: 3px; border-radius: 2px; background: var(--sl-primary); }
.item .lbl { flex: 1; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.item.home { padding-left: 8px; margin: 2px 0 4px; font-weight: 600; }
.item.home .el-icon { font-size: 16px; color: var(--sl-text-3); }
.item.home.active .el-icon { color: var(--sl-primary-text); }
.item.home.active::before { display: none; }

.sec { margin-top: 2px; }
.gh { width: 100%; display: flex; align-items: center; gap: 9px; border: 0; background: transparent; cursor: pointer; padding: 7px 8px; border-radius: var(--sl-r-md);
  font: inherit; font-size: var(--sl-fs-sm); color: var(--sl-text-2); font-weight: 600; letter-spacing: 0.02em; }
.gh:hover { background: var(--sl-surface-3); color: var(--sl-text); }
.gi { font-size: 16px; color: var(--sl-text-3); }
.cur .gi { color: var(--sl-primary-text); }
.cur .gh { color: var(--sl-text); }
.gl { flex: 1; text-align: left; }
.chev { font-size: 11px; color: var(--sl-text-3); transition: transform var(--sl-dur-2) var(--sl-ease); }
.open .chev { transform: rotate(90deg); }
.items { padding: 1px 0 4px 18px; position: relative; }
.items::before { content: ''; position: absolute; left: 16px; top: 2px; bottom: 6px; width: 1px; background: var(--sl-border); }

.results .item { padding-left: 10px; flex-wrap: wrap; }
.results .item .lbl { white-space: normal; }
.results .grp { margin-left: auto; font-size: var(--sl-fs-2xs); color: var(--sl-text-3); }
.results :deep(mark) { background: color-mix(in srgb, var(--sl-amber) 25%, transparent); color: inherit; border-radius: 2px; padding: 0 1px; }
.none { font-size: var(--sl-fs-xs); color: var(--sl-text-3); padding: 10px 8px; line-height: 1.8; }

.rail { width: 40px; height: 38px; margin: 2px auto; display: grid; place-items: center; border: 0; background: transparent; border-radius: var(--sl-r-md); color: var(--sl-text-2);
  cursor: pointer; font-size: 18px; }
.rail:hover { background: var(--sl-surface-3); color: var(--sl-text); }
.rail.cur { background: var(--sl-primary-soft); color: var(--sl-primary-text); }
.collapsed .scroll :deep(.el-scrollbar__view) { padding: 8px 0; display: flex; flex-direction: column; align-items: center; }

.fold { display: flex; align-items: center; gap: 8px; margin: 6px 8px 8px; padding: 6px 10px; border: 0; background: transparent; border-radius: var(--sl-r-md); color: var(--sl-text-3);
  cursor: pointer; font: inherit; font-size: var(--sl-fs-xs); }
.fold:hover { background: var(--sl-surface-3); color: var(--sl-text); }
.collapsed .fold { justify-content: center; margin: 6px auto 8px; width: 40px; padding: 6px 0; }
</style>

<style>
.sl-nav-pop.el-popper { padding: 6px !important; border-radius: 10px !important; }
.sl-nav-pop .pop-h { font-size: 11px; color: var(--sl-text-3); padding: 4px 8px 6px; letter-spacing: 0.06em; }
.sl-nav-pop .item { display: flex; align-items: center; padding: 5px 8px; border-radius: 5px; color: var(--sl-text-2); font-size: 13px; text-decoration: none; cursor: pointer; }
.sl-nav-pop .item:hover { background: var(--sl-surface-3); color: var(--sl-text); }
.sl-nav-pop .item.active { background: var(--sl-primary-soft); color: var(--sl-primary-text); font-weight: 600; }
</style>
