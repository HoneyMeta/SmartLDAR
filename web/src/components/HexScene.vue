<template>
  <svg class="hex-scene" :viewBox="`0 0 ${W} ${H}`" preserveAspectRatio="xMaxYMid slice" aria-hidden="true" focusable="false">
    <defs>
      <linearGradient :id="`${uid}-fade`" x1="0" x2="1" y1="0" y2="0">
        <stop offset="0" stop-color="#fff" stop-opacity="0" />
        <stop offset="0.38" stop-color="#fff" stop-opacity="0.55" />
        <stop offset="1" stop-color="#fff" stop-opacity="1" />
      </linearGradient>
      <mask :id="`${uid}-mask`">
        <rect :width="W" :height="H" :fill="`url(#${uid}-fade)`" />
      </mask>
      <radialGradient :id="`${uid}-glow`">
        <stop offset="0" class="glow-in" />
        <stop offset="1" class="glow-out" />
      </radialGradient>
    </defs>
    <g :mask="`url(#${uid}-mask)`">
      <path v-for="(h, i) in cells" :key="i" :d="h.d" class="cell" :class="h.kind" />
      <path :d="routeD" class="route-base" />
      <path :d="routeD" class="route" :class="{ still: reduced }" />
      <g v-for="(p, i) in stops" :key="`s${i}`" :transform="`translate(${p.x} ${p.y})`">
        <circle r="3.2" class="stop" />
      </g>
      <g v-for="(p, i) in leakAt" :key="`l${i}`" :transform="`translate(${p.x} ${p.y})`">
        <circle r="26" :fill="`url(#${uid}-glow)`" />
        <circle r="11" class="halo" :class="{ still: reduced }" :style="{ animationDelay: `${i * 0.9}s` }" />
        <circle r="5" class="leak" />
      </g>
      <g v-if="!reduced" class="walker">
        <circle r="9" class="walker-ring" />
        <circle r="4.2" class="walker-dot" />
        <animateMotion :path="routeD" dur="14s" repeatCount="indefinite" rotate="0" />
      </g>
    </g>
  </svg>
</template>

<script setup lang="ts">
// Decorative honeycomb for the workbench hero: a plant drawn as cells, a patrol
// route walked by an inspector, and the open leaks pulsing amber. Purely visual;
// every number on the page comes from the API, never from this picture.
import { computed, onBeforeUnmount, ref, useId } from 'vue'

const props = withDefaults(defineProps<{ leaks?: number }>(), { leaks: 1 })
const uid = `hx${useId().replace(/[^a-zA-Z0-9_-]/g, '')}`

const W = 520
const H = 176
const R = 21 // circumradius of a pointy-top cell
const DX = Math.sqrt(3) * R
const DY = 1.5 * R

function center(col: number, row: number) {
  return { x: 40 + col * DX + (row % 2 ? DX / 2 : 0), y: 10 + row * DY }
}
function hexPath(cx: number, cy: number, r: number) {
  const pts = Array.from({ length: 6 }, (_, k) => {
    const a = (Math.PI / 180) * (60 * k - 90)
    return `${(cx + r * Math.cos(a)).toFixed(1)} ${(cy + r * Math.sin(a)).toFixed(1)}`
  })
  return `M${pts.join('L')}Z`
}

// Cells that stand for equipment are filled; a fixed pattern keeps the picture stable.
const EQUIP = new Set(['7,1', '8,1', '9,2', '10,2', '8,3', '11,3', '9,4', '10,4', '12,1', '6,3'])
const cells = computed(() => {
  const out: { d: string; kind: string }[] = []
  for (let row = 0; row < 6; row++)
    for (let col = 0; col < 13; col++) {
      const c = center(col, row)
      const k = `${col},${row}`
      out.push({ d: hexPath(c.x, c.y, R - 2.2), kind: EQUIP.has(k) ? 'equip' : (col + row) % 4 === 0 ? 'soft' : '' })
    }
  return out
})

// The patrol: centre to centre through the equipment, then back to the start.
const ROUTE: [number, number][] = [[5, 2], [6, 3], [7, 2], [8, 1], [9, 2], [10, 2], [11, 3], [10, 4], [9, 4], [8, 3], [7, 4], [6, 3]]
const routePts = ROUTE.map(([c, r]) => center(c, r))
const routeD = `M${routePts.map((p) => `${p.x.toFixed(1)} ${p.y.toFixed(1)}`).join('L')}Z`
const stops = routePts.filter((_, i) => i % 3 === 1)
const LEAKS = [center(10, 2), center(8, 3), center(11, 3)]
const leakAt = computed(() => LEAKS.slice(0, Math.max(0, Math.min(3, props.leaks))))

const mq = typeof window !== 'undefined' ? window.matchMedia('(prefers-reduced-motion: reduce)') : null
const reduced = ref(!!mq?.matches)
const onMq = (e: MediaQueryListEvent) => (reduced.value = e.matches)
mq?.addEventListener('change', onMq)
onBeforeUnmount(() => mq?.removeEventListener('change', onMq))
</script>

<style scoped>
.hex-scene { display: block; width: 100%; height: 100%; pointer-events: none; }
.cell { fill: none; stroke: var(--sl-primary); stroke-opacity: 0.16; stroke-width: 1; }
.cell.soft { fill: var(--sl-primary); fill-opacity: 0.035; }
.cell.equip { fill: var(--sl-primary); fill-opacity: 0.1; stroke-opacity: 0.34; }
.route-base { fill: none; stroke: var(--sl-primary); stroke-opacity: 0.18; stroke-width: 3; stroke-linejoin: round; }
.route {
  fill: none; stroke: var(--sl-cyan, #1aa5af); stroke-width: 2; stroke-linecap: round; stroke-linejoin: round;
  stroke-dasharray: 2 7; animation: sl-hex-march 1.6s linear infinite;
}
.stop { fill: var(--sl-surface); stroke: var(--sl-primary); stroke-width: 1.6; }
.leak { fill: var(--sl-amber, #e8912d); }
.halo { fill: none; stroke: var(--sl-amber, #e8912d); stroke-width: 1.6; transform-box: fill-box; transform-origin: center; animation: sl-hex-halo 2.6s ease-out infinite; }
.glow-in { stop-color: var(--sl-amber, #e8912d); stop-opacity: 0.32; }
.glow-out { stop-color: var(--sl-amber, #e8912d); stop-opacity: 0; }
.walker-ring { fill: var(--sl-primary); fill-opacity: 0.14; }
.walker-dot { fill: var(--sl-primary); stroke: var(--sl-surface); stroke-width: 1.6; }
.still { animation: none !important; }
@keyframes sl-hex-march { to { stroke-dashoffset: -18; } }
@keyframes sl-hex-halo {
  0% { transform: scale(0.55); opacity: 0.9; }
  100% { transform: scale(1.9); opacity: 0; }
}
@media (prefers-reduced-motion: reduce) { .route, .halo { animation: none; } }
</style>
