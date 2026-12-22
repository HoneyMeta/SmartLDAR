<template>
  <div class="ph" :class="mod ? 'm-' + mod.group.key : ''">
    <span v-if="icon" class="ph-ic" aria-hidden="true"><el-icon><component :is="icon" /></el-icon></span>
    <div class="ph-main">
      <div class="page-head">
        <h2 v-if="title">{{ title }}</h2>
        <slot />
      </div>
      <p v-if="text" class="ph-desc">{{ text }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
// Page title row: the module's icon, the title and the page's own controls (slot), with a
// one-line description of the page under it. Icon and description come from the menu.
import { computed, type Component } from 'vue'
import { useRoute } from 'vue-router'
import { findNav, navPathOf } from '@/layout/nav'

const props = defineProps<{ title?: string; desc?: string; icon?: Component }>()
const route = useRoute()
const mod = computed(() => findNav(route.path))
const icon = computed(() => props.icon ?? mod.value?.group.icon)
// The menu's description fits the list page only; detail pages pass their own or none.
const text = computed(() => {
  if (props.desc) return props.desc
  return mod.value && navPathOf(route.path) === route.path ? (mod.value.item.desc ?? '') : ''
})
</script>

<style scoped>
.ph { display: flex; align-items: flex-start; gap: 12px; margin: var(--sl-sp-1) 0 var(--sl-sp-4); }
.ph-ic { flex: none; width: 38px; height: 38px; margin-top: -2px; border-radius: 11px; display: grid; place-items: center; font-size: 19px;
  color: var(--sl-primary-text); background: var(--sl-primary-soft); box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--sl-primary) 14%, transparent); }
.m-repair .ph-ic { color: var(--sl-leak-ink); background: var(--sl-leak-soft); box-shadow: none; }
.m-qc .ph-ic { color: var(--sl-ok-ink); background: var(--sl-ok-soft); box-shadow: none; }
.m-account .ph-ic { color: var(--sl-warn-ink); background: var(--sl-warn-soft); box-shadow: none; }
.m-ai .ph-ic { color: #fff; background: var(--sl-ai-grad); box-shadow: none; }
.m-ext .ph-ic, .m-system .ph-ic { color: var(--sl-text-2); background: var(--sl-surface-3); box-shadow: none; }
.ph-main { flex: 1; min-width: 0; }
.ph-main .page-head { margin: 0; min-height: 34px; }
.ph-desc { margin: 1px 0 0; color: var(--sl-text-3); font-size: var(--sl-fs-sm); line-height: 1.5; }
@media (max-width: 700px) { .ph-ic { display: none; } }
</style>
