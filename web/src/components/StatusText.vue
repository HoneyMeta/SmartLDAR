<template>
  <span class="status-text" :class="kind">
    <el-icon><component :is="icon" /></el-icon>
    <slot />
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { CircleCheckFilled, CircleCloseFilled, WarningFilled, RemoveFilled } from '@element-plus/icons-vue'

// Status is never colour alone: every state carries its own icon and text.
const props = defineProps<{ kind: 'ok' | 'bad' | 'warn' | 'off' }>()
const icon = computed(() => ({ ok: CircleCheckFilled, bad: CircleCloseFilled, warn: WarningFilled, off: RemoveFilled })[props.kind])
</script>

<style scoped>
.status-text { display: inline-flex; align-items: center; gap: 4px; }
.status-text.ok { color: var(--el-color-success); }
.status-text.bad { color: var(--el-color-danger); }
.status-text.warn { color: var(--el-color-warning); }
.status-text.off { color: var(--el-text-color-secondary); }
</style>
