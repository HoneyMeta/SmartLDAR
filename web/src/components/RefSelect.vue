<template>
  <el-select :model-value="modelValue" filterable remote clearable :remote-method="search" :loading="loading" :placeholder="placeholder" :disabled="disabled"
    style="width: 100%" @update:model-value="(v: string) => emit('update:modelValue', v ?? '')" @visible-change="(o: boolean) => o && !options.length && search('')">
    <el-option v-for="o in options" :key="o.id" :label="o.label" :value="o.id" />
  </el-select>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { api } from '@/api'

const props = defineProps<{ modelValue: string; entity: string; filters?: Record<string, string>; placeholder?: string; disabled?: boolean; initialLabel?: string }>()
const emit = defineEmits<{ 'update:modelValue': [v: string] }>()
const options = ref<{ id: string; label: string }[]>([])
const loading = ref(false)

async function search(q: string) {
  loading.value = true
  try {
    const params: Record<string, string> = { q, size: '50' }
    for (const [k, v] of Object.entries(props.filters ?? {})) if (v) params['f.' + k] = v
    const r = await api.get<{ items: any[] }>(`/api/e/${props.entity}`, params)
    options.value = r.items.map((x) => ({ id: x.id, label: x.__display ?? x.name ?? x.code ?? x.id }))
    ensureCurrent()
  } finally {
    loading.value = false
  }
}

function ensureCurrent() {
  if (props.modelValue && !options.value.some((o) => o.id === props.modelValue)) {
    options.value.unshift({ id: props.modelValue, label: props.initialLabel || props.modelValue })
  }
}

watch(() => props.modelValue, ensureCurrent, { immediate: true })
watch(() => JSON.stringify(props.filters), () => { options.value = []; ensureCurrent() })
</script>
