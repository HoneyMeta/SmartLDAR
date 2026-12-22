<template>
  <!-- App shell: top bar / side menu / main area (breadcrumbs + page) / AI panel / status strip.
       A CSS grid: the collapsed AI panel keeps a 30 px strip and the open one its width, so it never
       covers the page; below 1600 px wide the open panel floats over the page instead (ledger tables and
       the marking editor need the width); on phones the menu becomes a drawer. -->
  <div class="shell" :class="{ mobile, overlay, 'dock-open': assistant.open }" :style="vars">
    <a class="skip" href="#sl-main">{{ t('跳到主要内容') }}</a>
    <TopBar :nav-collapsed="navCollapsed && !mobile" :mobile="mobile" :nav-drawer="shell.navDrawer" @palette="assistant.palette = true" @burger="shell.navDrawer = !shell.navDrawer" @ai="toggleDock" />
    <div id="sl-nav" class="nav-cell" :class="{ drawer: mobile, show: shell.navDrawer }" :inert="mobile && !shell.navDrawer">
      <SideNav :collapsed="navCollapsed && !mobile" @toggle="toggleNav" @navigate="shell.navDrawer = false" />
    </div>
    <div v-if="mobile && shell.navDrawer" class="mask" @click="shell.navDrawer = false" />
    <main id="sl-main" ref="main" class="main sl-grid-bg" tabindex="-1">
      <div class="crumbs" :aria-label="t('当前位置')">
        <template v-for="(c, i) in crumbs" :key="i">
          <span v-if="i" class="sl" aria-hidden="true">/</span>
          <router-link v-if="c.to && i < crumbs.length - 1" :to="c.to">{{ c.label }}</router-link>
          <span v-else :class="{ last: i === crumbs.length - 1 }">{{ c.label }}</span>
        </template>
        <span class="grow" />
        <el-tag v-if="session.health?.demo" type="warning" effect="plain" size="small" class="demo">{{ t('演示环境 · 数据均为虚构') }}</el-tag>
      </div>
      <router-view :key="routeKey" />
    </main>
    <AiDock v-if="can('ai.use')" :overlay="overlay || mobile" @toggle="toggleDock" />
    <div v-else class="dock-none" />
    <StatusStrip />
    <CommandBar />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { session, can } from '@/store'
import { t } from '@/i18n'
import { assistant } from '@/assistant'
import CommandBar from '@/components/CommandBar.vue'
import TopBar from './TopBar.vue'
import SideNav from './SideNav.vue'
import AiDock from './AiDock.vue'
import StatusStrip from './StatusStrip.vue'
import { shell, setNavCollapsed, dockPref, saveDockPref, startShell, stopShell, refreshPulse } from './shell'
import { crumbsOf } from './nav'

const route = useRoute()
const main = ref<HTMLElement>()
const mobile = computed(() => shell.vw <= 700)
const tablet = computed(() => shell.vw < 1280)
const overlay = computed(() => shell.vw < 1600)
const navCollapsed = computed(() => (tablet.value ? !shell.navTabletOpen : shell.navCollapsed))
const hasDock = computed(() => can('ai.use'))
const vars = computed(() => ({
  '--nav-col': mobile.value ? '0px' : navCollapsed.value ? 'var(--sl-nav-w-collapsed)' : 'var(--sl-nav-w)',
  '--dock-col': mobile.value || !hasDock.value ? '0px' : assistant.open && !overlay.value ? shell.dockWidth + 'px' : 'var(--sl-dock-tab-w)',
}))

function toggleNav() {
  if (tablet.value) shell.navTabletOpen = !shell.navTabletOpen
  else setNavCollapsed(!shell.navCollapsed)
}
function toggleDock() {
  assistant.open = !assistant.open
  if (!overlay.value) saveDockPref(assistant.open)
}
// Wide screens open the AI panel by default (or as last left); narrower ones start with it collapsed.
if (!overlay.value && can('ai.use') && session.health?.ai) assistant.open = dockPref() ?? true

const title = computed(() => (route.path.startsWith('/e/') ? session.entities[String(route.params.entity)]?.label ?? '' : String(route.meta.title ?? '')))
const crumbs = computed(() => (session.entities, crumbsOf(route.path, title.value)))
// Re-mount pages when the enterprise filter changes.
const routeKey = computed(() => route.fullPath + '|' + session.enterprise)

watch(() => route.fullPath, () => {
  shell.navDrawer = false
  main.value?.scrollTo?.({ top: 0 })
  if (mobile.value) assistant.open = false
})
watch(() => session.enterprise, refreshPulse)

function onKey(e: KeyboardEvent) {
  if ((e.ctrlKey || e.metaKey) && !e.shiftKey && !e.altKey && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    assistant.palette = !assistant.palette
  }
}
onMounted(() => {
  startShell()
  window.addEventListener('keydown', onKey)
})
onBeforeUnmount(() => {
  stopShell()
  window.removeEventListener('keydown', onKey)
})
</script>

<style scoped>
.shell { display: grid; height: 100vh; height: 100dvh; overflow: hidden; background: var(--sl-canvas);
  grid-template-areas: 'top top top' 'nav main dock' 'status status status';
  grid-template-rows: var(--sl-top-h) minmax(0, 1fr) var(--sl-status-h);
  grid-template-columns: var(--nav-col) minmax(0, 1fr) var(--dock-col);
  transition: grid-template-columns var(--sl-dur-3) var(--sl-ease); }
:global(body.sl-resizing) .shell { transition: none; }
.skip { position: absolute; left: -999px; top: 4px; z-index: 5000; background: var(--sl-surface); padding: 6px 10px; border-radius: 6px; }
.skip:focus { left: 8px; }
.nav-cell { grid-area: nav; min-height: 0; overflow: hidden; position: relative; z-index: calc(var(--sl-z-shell) - 1); }
.main { grid-area: main; min-width: 0; min-height: 0; overflow: auto; position: relative; outline: none; }
.dock-none { grid-area: dock; }
.crumbs { display: flex; align-items: center; gap: 6px; height: calc(36px * var(--sl-scale)); padding: 0 var(--sl-sp-6); font-size: var(--sl-fs-xs); color: var(--sl-text-3); position: sticky; top: 0; z-index: 5;
  background: linear-gradient(var(--sl-canvas) 70%, transparent); }
.crumbs a { color: var(--sl-text-3); }
.crumbs a:hover { color: var(--sl-primary-text); text-decoration: none; }
.crumbs .last { color: var(--sl-text-2); font-weight: 600; }
.crumbs .sl { color: var(--sl-border-strong); }
.crumbs .grow { flex: 1; }

/* open AI panel floats over the page below 1600 px */
.overlay :deep(.dock.open) { position: fixed; top: var(--sl-top-h); bottom: var(--sl-status-h); right: 0; width: min(420px, 100vw); box-shadow: var(--sl-e3); }
.overlay :deep(.dock.open .panel) { background: var(--sl-surface); backdrop-filter: none; }

/* phones: menu drawer, AI panel full screen, no edge strip (the AI button in the top bar opens it) */
.nav-cell.drawer { position: fixed; top: var(--sl-top-h); bottom: 0; left: 0; width: 264px; transform: translateX(-100%); transition: transform var(--sl-dur-3) var(--sl-ease); z-index: 2500;
  box-shadow: var(--sl-e3); }
.nav-cell.drawer.show { transform: none; }
.mask { position: fixed; inset: var(--sl-top-h) 0 0 0; background: rgba(10, 30, 36, 0.28); z-index: 2400; }
.mobile { grid-template-rows: var(--sl-top-h) minmax(0, 1fr) 0; }
.mobile :deep(.dock .edge) { display: none; }
.mobile :deep(.dock.open) { position: fixed; inset: var(--sl-top-h) 0 0 0; width: 100vw; }
.mobile .crumbs { padding: 0 12px; }
.mobile .demo { display: none; }
</style>
