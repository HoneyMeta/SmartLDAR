<template>
  <div v-if="info && info.can[kind]" class="tpl-print">
    <el-select v-model="tpl" :size="size" :disabled="disabled" style="width: 220px" :placeholder="t('模板')">
      <el-option v-for="it in choices" :key="it.ref" :value="it.ref" :label="templateName(it, info.kinds)">
        <span>{{ templateName(it, info.kinds) }}</span><span v-if="it.default" class="muted small"> · {{ t('默认') }}</span>
      </el-option>
    </el-select>
    <el-checkbox v-if="info.can.seal" v-model="seal" :size="size" :disabled="disabled">{{ t('加盖资质章') }}</el-checkbox>
    <el-button type="primary" :size="size" :disabled="disabled" :loading="busy === 'docx'" @click="go('docx')">{{ t('下载 Word') }}</el-button>
    <el-button :size="size" :disabled="disabled" :loading="busy === 'pdf'" @click="go('pdf')">{{ t('下载 PDF') }}</el-button>
  </div>
</template>

<script setup lang="ts">
// Fills a report template with the records of a scope (an enterprise and period, a task or a
// repair) and downloads it as Word or PDF.
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { errMsg, saveFile } from '@/api'
import { t } from '@/i18n'
import { reportTemplates, templateName } from '@/templates'

const props = withDefaults(defineProps<{ kind: string; params: Record<string, unknown>; disabled?: boolean; size?: 'small' | 'default' }>(), { disabled: false, size: 'default' })

const info = ref<any>(null)
const tpl = ref('')
const seal = ref(false)
const busy = ref('')

const choices = computed(() => (info.value?.items ?? []).filter((it: any) => it.kind === props.kind && !it.archived && !it.broken))

async function go(fmt: 'docx' | 'pdf') {
  busy.value = fmt
  try {
    await saveFile(`/api/reports/template.${fmt}`, { ...props.params, kind: props.kind, template: tpl.value, seal: seal.value ? 1 : undefined })
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    busy.value = ''
  }
}

onMounted(async () => {
  info.value = await reportTemplates().catch(() => null)
  tpl.value = choices.value.find((it: any) => it.default)?.ref ?? choices.value[0]?.ref ?? ''
})
</script>

<style scoped>
.tpl-print {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
}
</style>
