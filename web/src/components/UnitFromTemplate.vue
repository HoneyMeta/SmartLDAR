<template>
  <el-dialog :model-value="modelValue" :title="t('从模板新建装置')" width="720px" top="6vh" @update:model-value="(v: boolean) => emit('update:modelValue', v)" @open="open">
    <el-form label-width="130px" @submit.prevent>
      <el-form-item v-if="!session.enterprise" :label="t('企业')" required>
        <el-select v-model="ent" filterable style="width: 100%">
          <el-option v-for="e in session.enterprises" :key="e.id" :label="e.name" :value="e.id" />
        </el-select>
      </el-form-item>
      <el-form-item :label="t('装置模板')" required>
        <el-select v-model="key" filterable style="width: 100%" @change="apply">
          <el-option v-for="u in types" :key="u.pack + '/' + u.key" :value="u.pack + '/' + u.key" :label="pick(u)" />
        </el-select>
        <div v-if="tpl" class="help">{{ tpl.source }}</div>
      </el-form-item>
      <el-form-item :label="fieldLabel('code', t('装置编号'))" required><el-input v-model="unit.code" /></el-form-item>
      <el-form-item :label="fieldLabel('name', t('装置名称'))" required><el-input v-model="unit.name" /></el-form-item>
      <el-form-item v-for="f in enumFields" :key="f.name" :label="f.label" required>
        <el-select v-model="unit[f.name]" :placeholder="t('请选择')" style="width: 100%">
          <el-option v-for="v in f.enum" :key="v" :label="label(v)" :value="v" />
        </el-select>
        <div v-if="f.name !== 'unit_type'" class="help">
          <el-tag size="small" type="warning" effect="plain" style="margin-right: 6px">{{ t('影响泄漏判定或核算') }}</el-tag>{{ t('模板不预填，按装置实际选择') }}
        </div>
      </el-form-item>
      <el-form-item :label="t('区域')">
        <el-table :data="areas" size="small" style="width: 100%">
          <el-table-column :label="t('区域编号')" width="140">
            <template #default="{ row }"><el-input v-model="row.code" size="small" /></template>
          </el-table-column>
          <el-table-column :label="t('区域名称')">
            <template #default="{ row }"><el-input v-model="row.name" size="small" /></template>
          </el-table-column>
          <el-table-column label="" width="60">
            <template #default="{ $index }"><el-button link type="danger" @click="areas.splice($index, 1)">{{ t('删除') }}</el-button></template>
          </el-table-column>
        </el-table>
        <el-button link type="primary" @click="areas.push({ code: nextCode(), name: '' })">{{ t('添加区域') }}</el-button>
      </el-form-item>
      <el-form-item v-if="tpl?.equipment_kinds?.length" :label="t('常见设备')">
        <el-tag v-for="k in tpl.equipment_kinds" :key="k" size="small" effect="plain" style="margin: 0 6px 6px 0">{{ equipmentName(k) }}</el-tag>
        <div class="help">{{ t('设备建档时“类别”可从设备类别库选用。') }}</div>
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="emit('update:modelValue', false)">{{ t('取消') }}</el-button>
      <el-button type="primary" :loading="busy" :disabled="!ready" @click="save">{{ t('新建') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
// A unit and its areas from a unit template of a template pack. The template suggests the areas
// and the usual equipment; the emission standard and the accounting industry are always chosen
// here, never taken from the template.
import { computed, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { api, errMsg } from '@/api'
import { session } from '@/store'
import { label } from '@/labels'
import { t } from '@/i18n'
import { unitTemplates, pick } from '@/templates'

defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean]; saved: [] }>()

const types = ref<any[]>([])
const kinds = ref<any[]>([])
const ent = ref('')
const key = ref('')
const unit = reactive<Record<string, string>>({})
const areas = ref<{ code: string; name: string }[]>([])
const busy = ref(false)

const tpl = computed(() => types.value.find((u) => u.pack + '/' + u.key === key.value))
const unitEntity = computed(() => session.entities['unit'])
const enumFields = computed(() => (unitEntity.value?.fields ?? []).filter((f) => ['unit_type', 'accounting_industry', 'standard'].includes(f.name)))
const ready = computed(() => !!(session.enterprise || ent.value) && !!tpl.value && !!unit.code?.trim() && !!unit.name?.trim() && enumFields.value.every((f) => !!unit[f.name]))

const fieldLabel = (name: string, fallback: string) => unitEntity.value?.fields.find((f) => f.name === name)?.label ?? fallback
const equipmentName = (k: string) => {
  const e = kinds.value.find((x) => x.key === k)
  return e ? pick(e) : k
}

function nextCode() {
  const n = areas.value.reduce((m, a) => Math.max(m, Number(a.code) || 0), 0) + 1
  return String(n).padStart(2, '0')
}

async function open() {
  try {
    const r = await unitTemplates()
    types.value = r.unit_types ?? []
    kinds.value = r.equipment_kinds ?? []
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
  ent.value = session.enterprise || (session.enterprises.length === 1 ? session.enterprises[0].id : '')
  key.value = ''
  for (const k of Object.keys(unit)) delete unit[k]
  areas.value = []
}

function apply() {
  const u = tpl.value
  if (!u) return
  areas.value = (u.areas ?? []).map((a: any) => ({ code: a.code, name: a.name }))
  if (!unit.name) unit.name = pick(u)
  unit.unit_type = u.unit_type || ''
}

async function save() {
  const u = tpl.value
  if (!u) return
  busy.value = true
  try {
    const body = {
      pack: u.pack,
      template: u.key,
      unit: { ...unit, code: unit.code.trim(), name: unit.name.trim(), enterprise_id: session.enterprise || ent.value },
      areas: areas.value.map((a) => ({ code: a.code.trim(), name: a.name.trim() })),
    }
    await api.post('/api/units/from-template', body)
    ElMessage.success(t('已新建装置和 {p0} 个区域', { p0: body.areas.length }))
    emit('update:modelValue', false)
    emit('saved')
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    busy.value = false
  }
}
</script>
