<template>
  <div class="tiles" :class="{ compact }">
    <button v-for="g in groups" :key="g.key" class="tile" :class="['m-' + g.key, { cur: g.key === current }]" type="button" @click="open(g)">
      <span class="ic"><el-icon><component :is="g.icon" /></el-icon></span>
      <span class="tx">
        <b>{{ g.title }}</b>
        <small>{{ g.desc }}</small>
      </span>
      <span class="n sl-num" :title="t('{p0} 个功能', { p0: g.items.length })">{{ g.items.length }}</span>
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { session } from '@/store'
import { t } from '@/i18n'
import { findNav, navGroups, type NavGroup } from './nav'

defineProps<{ compact?: boolean }>()
const emit = defineEmits<{ picked: [] }>()
const route = useRoute()
const router = useRouter()
const groups = computed(() => (session.user, session.entities, navGroups()))
const current = computed(() => findNav(route.path, groups.value)?.group.key ?? '')

function open(g: NavGroup) {
  router.push(g.items[0].path)
  emit('picked')
}
</script>

<style scoped>
.tiles { display: grid; grid-template-columns: repeat(auto-fill, minmax(calc(230px * var(--sl-scale)), 1fr)); gap: var(--sl-sp-3); }
.tiles.compact { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--sl-sp-2); }
.tile { position: relative; display: flex; align-items: flex-start; gap: 12px; padding: 14px 14px 14px 12px; text-align: left; border: 1px solid var(--sl-border); border-radius: var(--sl-r-lg);
  background: var(--sl-surface); cursor: pointer; font: inherit; color: var(--sl-text); box-shadow: var(--sl-e1);
  transition: border-color var(--sl-dur-1), box-shadow var(--sl-dur-2) var(--sl-ease), transform var(--sl-dur-2) var(--sl-ease); }
.tile:hover { border-color: color-mix(in srgb, var(--sl-primary) 45%, var(--sl-border)); box-shadow: var(--sl-e2); transform: translateY(-1px); }
.tile.cur { border-color: var(--sl-primary); background: linear-gradient(var(--sl-primary-soft), var(--sl-surface) 70%); }
.compact .tile { padding: 10px; box-shadow: none; gap: 10px; }
.compact .tile:hover { transform: none; }
.ic { flex: none; width: 38px; height: 38px; border-radius: 10px; display: grid; place-items: center; font-size: 19px; color: var(--sl-primary-text);
  background: var(--sl-primary-soft); }
.compact .ic { width: 32px; height: 32px; font-size: 16px; border-radius: 8px; }
.m-repair .ic { color: var(--sl-leak-ink); background: var(--sl-leak-soft); }
.m-qc .ic { color: var(--sl-ok-ink); background: var(--sl-ok-soft); }
.m-account .ic { color: var(--sl-warn-ink); background: var(--sl-warn-soft); }
.m-ai .ic { color: #fff; background: var(--sl-ai-grad); }
.m-ext .ic, .m-system .ic { color: var(--sl-text-2); background: var(--sl-surface-3); }
.tx { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 2px; }
.tx b { font-size: var(--sl-fs-md); font-weight: 700; }
.tx small { font-size: var(--sl-fs-xs); color: var(--sl-text-3); line-height: 1.45; }
.compact .tx small { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.n { flex: none; font-size: var(--sl-fs-xs); color: var(--sl-text-3); background: var(--sl-surface-2); border: 1px solid var(--sl-hairline); border-radius: var(--sl-r-pill); padding: 0 7px; line-height: 18px; }
@media (max-width: 700px) { .tiles.compact { grid-template-columns: 1fr 1fr; } }
</style>
