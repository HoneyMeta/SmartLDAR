<template>
  <!-- The SmartLDAR mark: a honeycomb cell, a detector reticle, the amber leak point and rising vapour.
       Colours follow the theme (--sl-mark-*). "solid" is the simplified mark for 16-32 px. -->
  <svg class="sl-mark" :class="{ animated }" :width="size" :height="size" viewBox="0 0 64 64" role="img" :aria-label="label" xmlns="http://www.w3.org/2000/svg">
    <template v-if="variant === 'solid'">
      <path :d="CELL" class="f-cell" />
      <path d="M12.5 32H19M45 32h6.5M32 45v6.5" stroke="#fff" stroke-width="4.4" stroke-linecap="round" />
      <circle cx="32" cy="32" r="8.6" fill="none" stroke="#fff" stroke-width="3" />
      <path d="M32.4 19.2C29.8 16.8 34.8 14.6 32.4 11.2" fill="none" stroke="#fff" stroke-width="3.4" stroke-linecap="round" />
      <circle cx="32" cy="32" r="4.6" class="f-leak" />
    </template>
    <template v-else>
      <defs>
        <linearGradient :id="gid" x1="0" y1="27" x2="0" y2="8" gradientUnits="userSpaceOnUse">
          <stop offset="0" class="s-vap" />
          <stop offset="1" class="s-vap" stop-opacity="0" />
        </linearGradient>
      </defs>
      <path :d="CELL" class="k-cell" fill="none" stroke-width="3.4" stroke-linejoin="round" />
      <path d="M13.5 32H20M44 32h6.5M32 44v6.5" class="k-cell" stroke-width="3" stroke-linecap="round" />
      <g class="vapour">
        <path d="M31.2 25.2C27.4 21.6 35.2 18.6 31 13c-1.6-2.1-.4-3.6.6-4.4" fill="none" :stroke="`url(#${gid})`" stroke-width="2.4" stroke-linecap="round" />
        <path d="M35 26c-2.4-2.6 3.6-5 .8-9.4" fill="none" :stroke="`url(#${gid})`" stroke-width="2" stroke-linecap="round" opacity=".75" />
      </g>
      <circle class="halo k-leak" cx="32" cy="32" r="7.6" fill="none" stroke-width="1.6" opacity=".45" />
      <circle cx="32" cy="32" r="4" class="f-leak" />
    </template>
  </svg>
</template>

<script setup lang="ts">
import { useId } from 'vue'

withDefaults(defineProps<{ size?: number | string; variant?: 'line' | 'solid'; animated?: boolean; label?: string }>(), {
  size: 32,
  variant: 'line',
  animated: false,
  label: '',
})
const gid = 'slv-' + useId()
// Rounded pointy-top hexagon, circumradius 27.5, corner radius 5.5.
const CELL =
  'M34.75 6.09L53.07 16.66A5.5 5.5 0 0 1 55.82 21.43V42.57A5.5 5.5 0 0 1 53.07 47.34L34.75 57.91A5.5 5.5 0 0 1 29.25 57.91L10.93 47.34A5.5 5.5 0 0 1 8.18 42.57V21.43A5.5 5.5 0 0 1 10.93 16.66L29.25 6.09A5.5 5.5 0 0 1 34.75 6.09Z'
</script>

<style scoped>
.sl-mark { flex: none; display: block; }
.f-cell { fill: var(--sl-mark-cell); }
.k-cell { stroke: var(--sl-mark-cell); }
.f-leak { fill: var(--sl-mark-leak); }
.k-leak { stroke: var(--sl-mark-leak); }
.s-vap { stop-color: var(--sl-mark-vapour); }
.animated .halo { transform-origin: 32px 32px; animation: halo 1.8s var(--sl-ease) infinite; }
.animated .vapour { animation: rise 2.4s ease-in-out infinite; }
@keyframes halo { 0% { transform: scale(0.7); opacity: 0.7; } 100% { transform: scale(1.7); opacity: 0; } }
@keyframes rise { 0%, 100% { transform: translateY(0); opacity: 1; } 50% { transform: translateY(-2px); opacity: 0.7; } }
@media (prefers-reduced-motion: reduce) { .animated .halo, .animated .vapour { animation: none; } }
</style>
