<template>
  <div class="page">
    <PageHead :title="t('我的账号')" :desc="t('修改密码和管理 API 令牌')" />
    <div class="grid cols">
      <div class="card">
        <h3>{{ t('修改密码') }}</h3>
        <el-alert v-if="route.query.first" :title="t('首次登录或密码已重置，请先设置新密码')" type="warning" :closable="false" style="margin-bottom: 12px" />
        <el-form :model="form" label-width="96px" @submit.prevent="submit">
          <el-form-item :label="t('当前密码')"><el-input v-model="form.old" type="password" show-password /></el-form-item>
          <el-form-item :label="t('新密码')"><el-input v-model="form.new1" type="password" show-password /></el-form-item>
          <el-form-item :label="t('确认新密码')"><el-input v-model="form.new2" type="password" show-password /></el-form-item>
          <el-form-item>
            <el-button type="primary" native-type="submit" :loading="busy">{{ t('保存') }}</el-button>
          </el-form-item>
        </el-form>
        <div class="help">{{ t('密码至少 8 位。修改后其他设备上的登录不受影响。') }}</div>
      </div>

      <div v-if="!route.query.first" class="card">
        <div class="toolbar">
          <h3 style="margin: 0">{{ t('API 令牌') }}</h3>
          <span style="flex: 1" />
          <el-button :icon="Plus" @click="dlg = true">{{ t('创建令牌') }}</el-button>
        </div>
        <p class="help" style="margin-top: 0">{{ t('给脚本或 MCP 客户端（例如桌面 AI 助手）用。令牌拥有你账号的全部权限和数据范围，请像密码一样保管；不用时撤销。') }}</p>
        <el-table :data="tokens" size="small">
          <el-table-column :label="t('名称')" prop="name" min-width="140" />
          <el-table-column :label="t('最近使用')" width="140"><template #default="{ row }">{{ fmtTime(row.last_seen) }}</template></el-table-column>
          <el-table-column :label="t('到期')" width="110"><template #default="{ row }">{{ fmtDate(row.expires_at) }}</template></el-table-column>
          <el-table-column width="70"><template #default="{ row }"><el-button link type="danger" @click="revoke(row)">{{ t('撤销') }}</el-button></template></el-table-column>
        </el-table>
        <details class="help mcp">
          <summary>{{ t('如何接入 MCP 客户端') }}</summary>
          <p>{{ t('支持 HTTP 的客户端直接连接：') }}<code>{{ origin }}/api/mcp</code>{{ t('，请求头 Authorization: Bearer <令牌>。') }}</p>
          <p>{{ t('只支持 stdio 的客户端用命令行转接：') }}</p>
          <pre>{{ stdioExample }}</pre>
        </details>
      </div>
    </div>

    <el-dialog v-model="dlg" :title="t('创建 API 令牌')" width="440px" @closed="reset">
      <template v-if="!created">
        <el-form label-position="top" @submit.prevent="create">
          <el-form-item :label="t('名称')"><el-input v-model="tf.name" :placeholder="t('例如：MCP 客户端')" maxlength="60" /></el-form-item>
          <el-form-item :label="t('有效期')">
            <el-select v-model="tf.days" style="width: 160px">
              <el-option v-for="d in [7, 30, 90, 365]" :key="d" :value="d" :label="t('{p0} 天', { p0: d })" />
            </el-select>
          </el-form-item>
          <el-form-item :label="t('当前密码')"><el-input v-model="tf.password" type="password" show-password /></el-form-item>
        </el-form>
      </template>
      <template v-else>
        <el-alert type="warning" :closable="false" :title="t('令牌只显示这一次，请现在复制保存。')" />
        <el-input :model-value="created" readonly class="mono" style="margin-top: 12px">
          <template #append><el-button :icon="CopyDocument" @click="copy">{{ t('复制') }}</el-button></template>
        </el-input>
      </template>
      <template #footer>
        <el-button v-if="!created" @click="dlg = false">{{ t('取消') }}</el-button>
        <el-button v-if="!created" type="primary" :loading="creating" :disabled="!tf.name.trim() || !tf.password" @click="create">{{ t('创建') }}</el-button>
        <el-button v-else type="primary" @click="dlg = false">{{ t('完成') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, CopyDocument } from '@element-plus/icons-vue'
import { api, errMsg } from '@/api'
import { loadSession } from '@/store'
import { fmtDate, fmtTime } from '@/format'
import { t } from '@/i18n'
import PageHead from '@/components/PageHead.vue'

interface Token { id: string; name: string; created_at: string; expires_at: string; last_seen: string }

const route = useRoute()
const router = useRouter()
const form = reactive({ old: '', new1: '', new2: '' })
const busy = ref(false)
const tokens = ref<Token[]>([])
const dlg = ref(false)
const tf = reactive({ name: '', days: 90, password: '' })
const creating = ref(false)
const created = ref('')
const origin = location.origin
const stdioExample = `SMARTLDAR_URL=${location.origin} SMARTLDAR_TOKEN=<…> smartldar mcp`

async function submit() {
  if (form.new1 !== form.new2) return ElMessage.error(t('两次输入的新密码不一致'))
  busy.value = true
  try {
    await api.post('/api/auth/password', { old: form.old, new: form.new1 })
    ElMessage.success(t('密码已修改'))
    await loadSession()
    if (route.query.first) router.replace('/')
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    busy.value = false
  }
}

async function loadTokens() {
  try {
    tokens.value = (await api.get<{ items: Token[] }>('/api/auth/tokens')).items
  } catch {
    tokens.value = []
  }
}

async function create() {
  creating.value = true
  try {
    const r = await api.post<{ token: string }>('/api/auth/tokens', { name: tf.name.trim(), password: tf.password, days: tf.days })
    created.value = r.token
    tf.password = ''
    loadTokens()
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    creating.value = false
  }
}

async function copy() {
  try {
    await navigator.clipboard.writeText(created.value)
    ElMessage.success(t('已复制'))
  } catch {
    ElMessage.info(t('请手动选中复制'))
  }
}

function reset() {
  created.value = ''
  Object.assign(tf, { name: '', days: 90, password: '' })
}

async function revoke(row: Token) {
  try {
    await ElMessageBox.confirm(t('撤销令牌“{p0}”？使用它的客户端将无法再连接。', { p0: row.name }), t('撤销令牌'), { type: 'warning' })
  } catch {
    return
  }
  try {
    await api.del(`/api/auth/tokens/${row.id}`)
    loadTokens()
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}

onMounted(() => {
  if (!route.query.first) loadTokens()
})
</script>

<style scoped>
.cols { grid-template-columns: repeat(auto-fill, minmax(420px, 1fr)); align-items: start; max-width: 1100px; }
.mcp { margin-top: 12px; }
.mcp summary { cursor: pointer; }
.mcp code, .mcp pre { font-family: ui-monospace, Consolas, monospace; background: var(--sl-surface-2); border: 1px solid var(--sl-border); border-radius: 4px; padding: 1px 5px; }
.mcp pre { padding: 8px 10px; white-space: pre-wrap; word-break: break-all; }
</style>
