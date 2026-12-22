<template>
  <component :is="to ? 'router-link' : 'div'" class="kpi" :class="[tone && 'tone-' + tone, { link: !!to }]" :to="to">
    <div class="top">
      <span v-if="icon" class="ic"><el-icon><component :is="icon" /></el-icon></span>
      <span class="label">{{ label }}</span>
      <slot name="extra" />
    </div>
    <div class="val">
      <span class="v sl-num">{{ value }}</span><span v-if="unit" class="u">{{ unit }}</span>
    </div>
    <div v-if="progress !== undefined" class="bar" role="progressbar" :aria-valuenow="Math.round(progress * 100)" aria-valuemin="0" aria-valuemax="100">
      <i :style="{ width: Math.min(100, Math.max(0, progress * 100)) + '%' }" />
    </div>
    <div v-if="sub || $slots.sub" class="sub"><slot name="sub">{{ sub }}</slot></div>
  </component>
</template>

<script setup lang="ts">
import type { Component } from 'vue'

// A key figure: label, big tabular number with its unit, an optional progress bar and a line of context.
// tone colours the accent (and the number for warn/bad); the state is always also said in words.
defineProps<{ label: string; value: string | number; unit?: string; sub?: string; tone?: '' | 'ok' | 'warn' | 'bad' | 'ai'; icon?: Component; to?: string; progress?: number }>()
</script>

<style scoped>
.kpi { position: relative; display: flex; flex-direction: column; gap: 6px; background: var(--sl-surface); border: 1px solid var(--sl-border); border-radius: var(--sl-r-lg); padding: 14px 16px 13px;
  box-shadow: var(--sl-e1); color: var(--sl-text); text-decoration: none !important; overflow: hidden; min-width: 0;
  transition: box-shadow var(--sl-dur-2) var(--sl-ease), border-color var(--sl-dur-1), transform var(--sl-dur-2) var(--sl-ease); }
.kpi::after { content: ''; position: absolute; left: 0; right: 0; top: 0; height: 3px; background: linear-gradient(90deg, var(--sl-primary), var(--sl-cyan)); opacity: 0.85; }
.kpi.link:hover { box-shadow: var(--sl-e2); border-color: var(--sl-border-strong); transform: translateY(-1px); }
.top { display: flex; align-items: center; gap: 8px; min-width: 0; }
.ic { width: 26px; height: 26px; border-radius: 7px; display: grid; place-items: center; flex: none; font-size: 14px; color: var(--sl-primary-text); background: var(--sl-primary-soft); }
.label { color: var(--sl-text-2); font-size: var(--sl-fs-sm); flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.val { display: flex; align-items: baseline; gap: 4px; }
.v { font-size: var(--sl-fs-3xl); font-weight: 600; line-height: 1.1; letter-spacing: -0.01em; }
.u { font-size: var(--sl-fs-sm); color: var(--sl-text-3); }
.sub { font-size: var(--sl-fs-xs); color: var(--sl-text-3); line-height: 1.5; }
.bar { height: 6px; border-radius: 3px; background: var(--sl-surface-3); overflow: hidden; }
.bar i { display: block; height: 100%; border-radius: 3px; background: linear-gradient(90deg, var(--sl-primary), var(--sl-cyan)); transition: width var(--sl-dur-3) var(--sl-ease); }
.tone-warn::after { background: var(--sl-warn); }
.tone-warn .v { color: var(--sl-warn-ink); }
.tone-warn .ic { color: var(--sl-warn-ink); background: var(--sl-warn-soft); }
.tone-bad::after { background: var(--sl-leak); }
.tone-bad .v { color: var(--sl-leak-ink); }
.tone-bad .ic { color: var(--sl-leak-ink); background: var(--sl-leak-soft); }
.tone-ok::after { background: var(--sl-ok); }
.tone-ok .ic { color: var(--sl-ok-ink); background: var(--sl-ok-soft); }
.tone-ai::after { background: var(--sl-ai-grad); }
</style>
