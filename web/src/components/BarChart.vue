<template>
  <div class="chart-wrap">
    <div class="chart-head">
      <span class="t">{{ title }}</span>
      <span class="muted small">{{ subtitle }}</span>
      <span style="flex: 1" />
      <el-button link size="small" @click="asTable = !asTable">{{ asTable ? t('图表') : t('表格') }}</el-button>
    </div>
    <el-table v-if="asTable" :data="rows" size="small" max-height="260">
      <el-table-column :label="xLabel" prop="x" />
      <el-table-column :label="yLabel" prop="y" align="right" />
    </el-table>
    <div v-show="!asTable" ref="el" :style="{ height: height + 'px' }" />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as echarts from 'echarts/core'
import { BarChart } from 'echarts/charts'
import { GridComponent, TooltipComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import { isDark } from '@/theme'
import { t, numLocale } from '@/i18n'

echarts.use([BarChart, GridComponent, TooltipComponent, CanvasRenderer])

// One series per chart: no legend; the title names it. Colour is the first categorical slot.
const props = withDefaults(
  defineProps<{ title: string; subtitle?: string; x: string[]; y: number[]; xLabel?: string; yLabel?: string; horizontal?: boolean; height?: number; unit?: string; whole?: boolean }>(),
  { subtitle: '', xLabel: '', yLabel: t('数量'), horizontal: false, height: 240, unit: '', whole: true },
)
const el = ref<HTMLDivElement>()
const asTable = ref(false)
let chart: echarts.ECharts | null = null
const rows = computed(() => props.x.map((x, i) => ({ x, y: props.y[i] })))

// Light and dark steps are chosen separately; the teal data colour keeps at least 3:1 against the card (light 3.7, dark 7.9).
const light = { ink: '#14262b', ink2: '#6a7d83', grid: '#edf2f4', axis: '#c5d2d7', bar: '#13939d', barHover: '#006e78', shadow: 'rgba(0,110,120,0.06)', tipBg: '#ffffff', tipBorder: '#dfe7ea' }
const dark = { ink: '#e3ecee', ink2: '#8fa0a6', grid: '#223034', axis: '#3a4c51', bar: '#3cc4ce', barHover: '#6fd6dd', shadow: 'rgba(60,196,206,0.10)', tipBg: '#1c272a', tipBorder: '#2a383c' }

function option(): echarts.EChartsCoreOption {
  const c = isDark.value ? dark : light
  const { ink, ink2, grid } = c
  const cat = { type: 'category', data: props.x, axisTick: { show: false }, axisLine: { lineStyle: { color: c.axis } }, axisLabel: { color: ink2, fontSize: 11 } }
  const val = { type: 'value', minInterval: props.whole ? 1 : 0, splitLine: { lineStyle: { color: grid } }, axisLabel: { color: ink2, fontSize: 11 } }
  return {
    animation: false,
    grid: { left: props.horizontal ? 8 : 4, right: 16, top: 12, bottom: 4, containLabel: true },
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'shadow', shadowStyle: { color: c.shadow } },
      backgroundColor: c.tipBg,
      borderColor: c.tipBorder,
      textStyle: { color: ink, fontSize: 12 },
      valueFormatter: (v: unknown) => `${Number(v).toLocaleString(numLocale)}${props.unit}`,
    },
    xAxis: props.horizontal ? val : cat,
    yAxis: props.horizontal ? { ...cat, inverse: true, axisLabel: { ...cat.axisLabel, width: 150, overflow: 'truncate' } } : val,
    series: [
      {
        type: 'bar',
        name: props.yLabel,
        data: props.y,
        barMaxWidth: 22,
        barCategoryGap: '35%',
        itemStyle: { color: c.bar, borderRadius: props.horizontal ? [0, 4, 4, 0] : [4, 4, 0, 0] },
        emphasis: { itemStyle: { color: c.barHover } },
      },
    ],
  }
}

function render() {
  if (!el.value) return
  chart ??= echarts.init(el.value)
  chart.setOption(option(), true)
}
const onResize = () => chart?.resize()
onMounted(() => {
  render()
  window.addEventListener('resize', onResize)
})
onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  chart?.dispose()
})
watch(() => [props.x, props.y], render, { deep: true })
watch(isDark, render)
watch(asTable, (tab) => !tab && setTimeout(() => chart?.resize()))
</script>

<style scoped>
.chart-head { display: flex; align-items: baseline; gap: 8px; margin-bottom: 8px; }
.chart-head .t { font-weight: 600; font-size: 14px; color: var(--sl-text); }
</style>
