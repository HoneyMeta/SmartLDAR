<template>
  <div class="page">
    <PageHead>
      <h2>{{ t('账号与角色') }}</h2>
      <span class="spacer" />
      <el-button type="primary" @click="open(null)">{{ t('新建账号') }}</el-button>
    </PageHead>
    <div class="card" style="padding: 0">
      <el-table :data="users" v-loading="loading">
        <el-table-column :label="t('用户名')" prop="username" width="160" />
        <el-table-column :label="t('姓名')" prop="display_name" width="160" />
        <el-table-column :label="t('角色')" min-width="220"><template #default="{ row }">{{ row.roles.map((r: string) => roleLabels[r] ?? r).join(listSep) }}</template></el-table-column>
        <el-table-column :label="t('数据范围')" min-width="200">
          <template #default="{ row }">{{ row.enterprise_ids.length ? row.enterprise_ids.map(entName).join(listSep) : t('全部企业') }}</template>
        </el-table-column>
        <el-table-column :label="t('上岗证号')" prop="cert_no" width="120" />
        <el-table-column :label="t('状态')" width="120">
          <template #default="{ row }">
            <StatusText v-if="!row.active" kind="off">{{ t('已停用') }}</StatusText>
            <StatusText v-else-if="row.locked_until && new Date(row.locked_until) > new Date()" kind="bad">{{ t('已锁定') }}</StatusText>
            <StatusText v-else kind="ok">{{ t('正常') }}</StatusText>
          </template>
        </el-table-column>
        <el-table-column label="" width="170" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="open(row)">{{ t('编辑') }}</el-button>
            <el-popconfirm :title="t('生成新的临时密码，并使该账号所有登录失效？')" @confirm="reset(row)">
              <template #reference><el-button link>{{ t('重置密码') }}</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </div>
    <div class="page-head" style="margin-top: 20px">
      <h3>{{ t('手机终端') }}</h3>
      <span class="spacer" />
      <span class="help">{{ t('检测员在手机上登录时自动登记。手机丢失或转给别人时请吊销，吊销后这台手机签名的记录不再接收。') }}</span>
    </div>
    <div class="card" style="padding: 0">
      <el-table :data="devices" v-loading="devLoading" :empty-text="t('还没有手机登记')">
        <el-table-column :label="t('手机名称')" prop="name" min-width="160" />
        <el-table-column :label="t('使用人')" min-width="160"><template #default="{ row }">{{ row.user }}（{{ row.username }}）</template></el-table-column>
        <el-table-column :label="t('登记时间')" width="170"><template #default="{ row }">{{ fmtTime(row.registered_at) }}</template></el-table-column>
        <el-table-column :label="t('最近联网')" width="170"><template #default="{ row }">{{ fmtTime(row.last_seen_at) }}</template></el-table-column>
        <el-table-column :label="t('已上传记录')" prop="records" width="110" align="right" />
        <el-table-column :label="t('状态')" width="100">
          <template #default="{ row }">
            <StatusText v-if="row.revoked" kind="off">{{ t('已吊销') }}</StatusText>
            <StatusText v-else kind="ok">{{ t('正常') }}</StatusText>
          </template>
        </el-table-column>
        <el-table-column label="" width="90" fixed="right">
          <template #default="{ row }">
            <el-button v-if="!row.revoked" link type="danger" @click="revoke(row)">{{ t('吊销') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>
    <el-dialog v-model="formOpen" :title="form.id ? t('编辑账号') : t('新建账号')" width="560px">
      <el-form :model="form" label-width="100px">
        <el-form-item :label="t('用户名')" required><el-input v-model="form.username" :disabled="!!form.id" /></el-form-item>
        <el-form-item :label="t('姓名')" required><el-input v-model="form.display_name" /></el-form-item>
        <el-form-item :label="t('角色')" required>
          <el-checkbox-group v-model="form.roles">
            <el-checkbox v-for="r in roleOrder" :key="r" :value="r">{{ roleLabels[r] }}</el-checkbox>
          </el-checkbox-group>
        </el-form-item>
        <el-form-item :label="t('数据范围')">
          <el-select v-model="form.enterprise_ids" multiple filterable :placeholder="t('不选则可见全部企业')" style="width: 100%">
            <el-option v-for="e in session.enterprises" :key="e.id" :label="e.name" :value="e.id" />
          </el-select>
          <div class="help">{{ t('企业门户账号必须绑定企业。检测机构的员工通常不限范围。') }}</div>
        </el-form-item>
        <el-form-item :label="t('手机')"><el-input v-model="form.phone" /></el-form-item>
        <el-form-item :label="t('上岗证号')"><el-input v-model="form.cert_no" /></el-form-item>
        <el-form-item v-if="form.id" :label="t('启用')"><el-switch v-model="form.active" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="formOpen = false">{{ t('取消') }}</el-button>
        <el-button type="primary" :loading="busy" @click="save">{{ t('保存') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import StatusText from '@/components/StatusText.vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api, errMsg } from '@/api'
import { session } from '@/store'
import { roleLabels } from '@/labels'
import { t, listSep } from '@/i18n'
import { fmtTime } from '@/format'
import PageHead from '@/components/PageHead.vue'

const roleOrder = ['admin', 'manager', 'archivist', 'detector', 'qc', 'repairer', 'reporter', 'viewer', 'client']
const users = ref<any[]>([])
const loading = ref(false)
const devices = ref<any[]>([])
const devLoading = ref(false)
const formOpen = ref(false)
const busy = ref(false)
const form = reactive<any>({})
const entName = (id: string) => session.enterprises.find((e) => e.id === id)?.name ?? id.slice(0, 8)

async function load() {
  loading.value = true
  try {
    users.value = (await api.get('/api/admin/users')).items
  } finally {
    loading.value = false
  }
}

async function loadDevices() {
  devLoading.value = true
  try {
    devices.value = (await api.get('/api/admin/devices')).items
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    devLoading.value = false
  }
}

async function revoke(row: any) {
  let reason = ''
  try {
    const r = await ElMessageBox.prompt(t('吊销 {p0} 的手机“{p1}”？吊销后不能恢复。请写明原因：', { p0: row.user, p1: row.name || row.id.slice(0, 8) }), t('吊销手机'), {
      confirmButtonText: t('吊销'),
      cancelButtonText: t('取消'),
      inputValidator: (v: string) => !!v?.trim() || t('须写明吊销原因'),
    })
    reason = r.value.trim()
  } catch {
    return
  }
  try {
    await api.post(`/api/admin/devices/${encodeURIComponent(row.id)}/revoke`, { reason })
    ElMessage.success(t('已吊销'))
    loadDevices()
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}

function open(row: any) {
  Object.assign(form, row
    ? { id: row.id, username: row.username, display_name: row.display_name, roles: [...row.roles], enterprise_ids: [...row.enterprise_ids], phone: row.phone, cert_no: row.cert_no, active: row.active }
    : { id: '', username: '', display_name: '', roles: ['detector'], enterprise_ids: [], phone: '', cert_no: '', active: true })
  formOpen.value = true
}

async function save() {
  busy.value = true
  try {
    if (form.id) {
      await api.patch(`/api/admin/users/${form.id}`, { display_name: form.display_name, roles: form.roles, enterprise_ids: form.enterprise_ids, phone: form.phone, cert_no: form.cert_no, active: form.active })
      ElMessage.success(t('已保存。该账号需要重新登录。'))
    } else {
      const r = await api.post('/api/admin/users', { username: form.username, display_name: form.display_name, roles: form.roles, enterprise_ids: form.enterprise_ids, phone: form.phone, cert_no: form.cert_no })
      showPassword(form.username, r.initial_password)
    }
    formOpen.value = false
    load()
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    busy.value = false
  }
}

async function reset(row: any) {
  try {
    const r = await api.post(`/api/admin/users/${row.id}/reset-password`)
    showPassword(row.username, r.initial_password)
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}

function showPassword(user: string, pw: string) {
  ElMessageBox.alert(t('账号 {p0} 的临时密码：{p1}\n\n只显示这一次。请当面或通过安全渠道告知本人，首次登录须修改密码。', { p0: user, p1: pw }), t('临时密码'), { confirmButtonText: t('我已记下') })
}

onMounted(() => {
  load()
  loadDevices()
})
</script>
