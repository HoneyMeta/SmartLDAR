<template>
  <el-dialog :model-value="modelValue" :title="(row?.id ? t('编辑') : t('新建')) + (isEn ? ' ' : '') + entity.label" width="640px" destroy-on-close @update:model-value="(v: boolean) => emit('update:modelValue', v)">
    <el-form ref="formRef" :model="data" label-width="140px" @submit.prevent>
      <el-form-item v-for="f in fields" :key="f.name" :label="f.label" :required="f.required" :error="errors[f.name]">
        <template v-if="f.type === 'ref'">
          <RefSelect v-model="data[f.name]" :entity="f.ref!" :filters="refFilters(f)" :initial-label="row?.[f.name + '__label']" />
        </template>
        <el-select v-else-if="f.type === 'enum'" v-model="data[f.name]" clearable style="width: 100%">
          <el-option v-for="v in f.enum" :key="v" :label="v === '' ? t('（无）') : label(v)" :value="v" />
        </el-select>
        <el-switch v-else-if="f.type === 'bool'" v-model="data[f.name]" />
        <el-input-number v-else-if="f.type === 'num' || f.type === 'int'" v-model="data[f.name]" :precision="f.type === 'int' ? 0 : undefined" :controls="false" style="width: 220px" />
        <el-date-picker v-else-if="f.type === 'date'" v-model="data[f.name]" type="date" value-format="YYYY-MM-DD" />
        <el-date-picker v-else-if="f.type === 'datetime'" v-model="data[f.name]" type="datetime" value-format="YYYY-MM-DDTHH:mm:ssZ" />
        <el-input v-else-if="f.type === 'json'" v-model="data[f.name]" type="textarea" :rows="4" class="mono" placeholder='{"toluene": 0.95}' />
        <el-select v-else-if="f.type === 'uuids'" v-model="data[f.name]" multiple filterable style="width: 100%">
          <el-option v-for="u in users" :key="u.id" :label="u.display_name" :value="u.id" />
        </el-select>
        <el-select v-else-if="f.type === 'tags'" v-model="data[f.name]" multiple filterable clearable style="width: 100%" :placeholder="t('不选用')">
          <el-option-group v-for="g in tagGroups()" :key="g.label" :label="g.label">
            <el-option v-for="o in g.options" :key="o.key" :label="o.code + ' ' + o.title" :value="o.key">
              <span>{{ o.code }} {{ o.title }}</span>
              <el-tag v-if="o.status === 'reference'" size="small" type="info" style="margin-left: 6px">{{ t('仅收录') }}</el-tag>
            </el-option>
          </el-option-group>
        </el-select>
        <el-input v-else-if="f.type === 'longtext'" v-model="data[f.name]" type="textarea" :rows="3" />
        <el-autocomplete v-else-if="entity.name === 'equipment' && f.name === 'kind'" v-model="data[f.name]" :fetch-suggestions="equipmentKinds" clearable style="width: 100%" :placeholder="t('可从设备类别库选用，也可直接填写')" />
        <el-input v-else v-model="data[f.name]" />
        <div v-if="f.help || f.sensitive" class="help">
          <el-tag v-if="f.sensitive" size="small" type="warning" effect="plain" style="margin-right: 6px">{{ t('影响泄漏判定或核算') }}</el-tag>{{ f.help }}
        </div>
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="emit('update:modelValue', false)">{{ t('取消') }}</el-button>
      <el-button type="primary" :loading="busy" @click="save">{{ t('保存') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage, ElNotification } from 'element-plus'
import RefSelect from './RefSelect.vue'
import { api, ApiError, errMsg } from '@/api'
import { session, type Entity, type Field } from '@/store'
import { label } from '@/labels'
import { isEn, t } from '@/i18n'
import { unitTemplates, pick } from '@/templates'

const props = defineProps<{ modelValue: boolean; entity: Entity; row?: Record<string, any> | null; defaults?: Record<string, any> }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean]; saved: [row: any] }>()
const data = reactive<Record<string, any>>({})
const errors = reactive<Record<string, string>>({})
const busy = ref(false)
const formRef = ref()
const users = ref<{ id: string; display_name: string }[]>([])
interface LocalStd { key: string; code: string; title: string; region: string; status: string }
const localStds = ref<LocalStd[]>([])

const fields = computed(() => props.entity.fields.filter((f) => !f.readonly && !f.hidden && f.name !== 'created_at' && f.name !== 'archived'))

watch(
  () => props.modelValue,
  async (open) => {
    if (!open) return
    for (const k of Object.keys(data)) delete data[k]
    for (const k of Object.keys(errors)) delete errors[k]
    for (const f of fields.value) {
      let v = props.row?.[f.name] ?? props.defaults?.[f.name]
      if (v === undefined) v = f.type === 'bool' ? (f.name === 'controlled' || f.name === 'accessible') : f.type === 'uuids' || f.type === 'tags' ? [] : f.type === 'num' || f.type === 'int' ? undefined : ''
      if (f.type === 'json' && v !== '' && typeof v !== 'string') v = JSON.stringify(v, null, 1)
      if (f.type === 'num' && typeof v === 'string' && v !== '') v = Number(v)
      data[f.name] = v
    }
    if (!props.row?.id && 'enterprise_id' in data && !data.enterprise_id) data.enterprise_id = session.enterprise
    if (fields.value.some((f) => f.type === 'uuids')) users.value = (await api.get('/api/users/lookup').catch(() => ({ items: [] }))).items
    if (fields.value.some((f) => f.options === 'local_standards')) localStds.value = (await api.get('/api/params/local').catch(() => ({ items: [] }))).items
  },
  { immediate: true },
)

// Local standards: the enterprise's own province first, then the others by region.
// equipmentKinds suggests the equipment kinds of the template packs (free text stays allowed).
async function equipmentKinds(q: string, cb: (items: { value: string }[]) => void) {
  const r = await unitTemplates().catch(() => null)
  const names: string[] = (r?.equipment_kinds ?? []).map((k: any) => pick(k))
  const s = (q ?? '').trim().toLowerCase()
  cb(names.filter((n) => !s || n.toLowerCase().includes(s)).map((value) => ({ value })))
}

function tagGroups() {
  const prov = String(data.province ?? '').trim()
  const own = (r: string) => !!prov && !!r && (prov.startsWith(r) || r.startsWith(prov))
  const groups: { label: string; options: LocalStd[] }[] = []
  const mine = localStds.value.filter((o) => own(o.region))
  if (mine.length) groups.push({ label: t('本省（{p0}）', { p0: prov }), options: mine })
  const byRegion = new Map<string, LocalStd[]>()
  for (const o of localStds.value) {
    if (own(o.region)) continue
    const k = o.region || t('其他')
    byRegion.set(k, [...(byRegion.get(k) ?? []), o])
  }
  for (const [label, options] of byRegion) groups.push({ label, options })
  return groups
}

function refFilters(f: Field) {
  const out: Record<string, string> = {}
  if (f.ref !== 'enterprise' && data.enterprise_id && session.entities[f.ref!]?.fields.some((x) => x.name === 'enterprise_id')) out.enterprise_id = data.enterprise_id
  if (f.ref === 'area' || f.ref === 'floor' || f.ref === 'pipeline' || f.ref === 'point_group') if (data.unit_id) out.unit_id = data.unit_id
  if (f.ref === 'floor' && data.area_id) out.area_id = data.area_id
  return out
}

async function save() {
  for (const k of Object.keys(errors)) delete errors[k]
  const body: Record<string, any> = {}
  for (const f of fields.value) {
    let v = data[f.name]
    if (f.type === 'json') {
      if (v === '' || v === undefined) continue
      try {
        v = JSON.parse(v)
      } catch {
        errors[f.name] = t('JSON 格式不正确')
        return
      }
    }
    if ((f.type === 'num' || f.type === 'int') && (v === undefined || v === null)) v = null
    if (f.type === 'ref' && v === '') v = null
    if (f.type === 'enum' && (v === '' || v == null) && !f.enum?.includes('')) continue
    if (!props.row?.id && (v === null || v === '') && !f.required) continue
    body[f.name] = v
  }
  busy.value = true
  try {
    const name = props.entity.name
    const saved = props.row?.id ? await api.patch(`/api/e/${name}/${props.row.id}`, body) : await api.post(`/api/e/${name}`, body)
    // Reminder rules of extensions: the row is saved, the warnings are shown.
    const ws: { rule: string; message: string }[] = saved?.__warnings ?? []
    if (ws.length) ElNotification({ type: 'warning', title: t('已保存，有 {p0} 条提醒', { p0: ws.length }), message: ws.map((w) => w.message).join('\n'), duration: 8000, customClass: 'pre-line' })
    else ElMessage.success(t('已保存'))
    emit('saved', saved)
    emit('update:modelValue', false)
  } catch (e) {
    if (e instanceof ApiError && e.field) errors[e.field] = e.message
    else ElMessage.error(errMsg(e))
  } finally {
    busy.value = false
  }
}
</script>
