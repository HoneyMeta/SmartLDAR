<template>
  <div class="page">
    <PageHead :title="t('系统设置')" />
    <div class="grid" style="grid-template-columns: minmax(420px, 1fr) minmax(380px, 1fr); align-items: start">
      <div class="card">
        <h3>{{ t('本单位设置') }}</h3>
        <el-form label-width="190px">
          <el-form-item v-for="k in keys" :key="k.key" :label="k.label">
            <el-input-number v-if="k.type === 'number'" v-model="values[k.key]" :min="0" :controls="false" />
            <el-select v-else-if="k.options" v-model="values[k.key]" style="width: 280px">
              <el-option v-for="o in k.options" :key="o.value" :value="o.value" :label="o.label" />
            </el-select>
            <el-input v-else v-model="values[k.key]" />
            <el-button link type="primary" style="margin-left: 8px" @click="save(k.key)">{{ t('保存') }}</el-button>
            <div class="help">{{ k.help }}</div>
          </el-form-item>
        </el-form>
        <template v-if="session.user">
          <h3 style="margin-top: 20px">{{ t('AI 二开') }}</h3>
          <p class="small">{{ session.user.ext_enabled ? t('扩展已启用') : t('扩展未启用') }}</p>
          <div class="help">{{ t('本单位自己的字段、实体、提醒规则、报表和助手技能，用一句话让二开助手起草，或手写，经试运行、批准、发布生效，可回滚。') }}
            <router-link to="/ext">{{ t('去二开变更集') }} →</router-link>
          </div>
        </template>
      </div>
      <div class="card">
        <h3>{{ t('AI 网关') }}</h3>
        <el-descriptions v-if="ai" :column="1" size="small" border>
          <el-descriptions-item :label="t('状态')">{{ ai.gateway.enabled ? t('已启用') : t('未启用') }}</el-descriptions-item>
          <el-descriptions-item :label="t('接口地址')">{{ ai.gateway.endpoint_host || '—' }}</el-descriptions-item>
          <el-descriptions-item :label="t('模型')">{{ ai.gateway.model || '—' }}<span v-if="ai.gateway.vision_model"> {{ t('/ 识图 {p0}', { p0: ai.gateway.vision_model }) }}</span></el-descriptions-item>
          <el-descriptions-item :label="t('本月用量')">{{ Number(ai.used_this_month).toLocaleString() }} tokens<span v-if="ai.gateway.monthly_tokens"> {{ t('/ 上限 {p0}', { p0: Number(ai.gateway.monthly_tokens).toLocaleString() }) }}</span></el-descriptions-item>
        </el-descriptions>
        <div class="help" style="margin-top: 8px">{{ t('AI 网关在服务器的环境变量中配置（SMARTLDAR_AI_*），支持任何 OpenAI 兼容接口，包括本地部署的开源模型。AI 不会生成或修改检测值、检测时间、检测人员、仪器和校准数据。') }}</div>
        <h3 style="margin-top: 20px">{{ t('参数库') }}</h3>
        <el-table :data="params.filter((p) => !p.layer || p.layer === 'national')" size="small" max-height="360">
          <el-table-column :label="t('标准')" prop="key" width="100" />
          <el-table-column :label="t('名称')" min-width="200"><template #default="{ row }">{{ row.title ?? row.name }}</template></el-table-column>
        </el-table>
        <div class="help" style="margin-top: 6px"><router-link to="/packs">{{ t('地方标准、行业要求和模板包见“标准与模板包”') }}</router-link></div>
        <h3 style="margin-top: 20px">{{ t('报告模板与资质章') }}</h3>
        <div class="help">{{ t('上传本单位的 Word 报告模板、选默认模板、上传资质章。') }} <router-link to="/admin/templates">{{ t('去报告模板') }} →</router-link></div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { api, errMsg } from '@/api'
import { t } from '@/i18n'
import { session } from '@/store'
import PageHead from '@/components/PageHead.vue'

const keys: { key: string; label: string; type: string; help: string; options?: { value: string; label: string }[] }[] = [
  { key: 'report.org_name', label: t('报告署名单位'), type: 'text', help: t('出现在台账和报告页眉') },
  { key: 'report.cma_no', label: t('检验检测机构资质证书编号'), type: 'text', help: t('检测机构填写；企业自行检测可留空') },
  { key: 'qc.min_dwell_seconds', label: t('单点最短检测时长（秒）'), type: 'number', help: t('合规自查 C5：短于此时长的记录提示复核（默认 10 秒，约为响应时间的 2 倍）') },
  { key: 'qc.min_gap_seconds', label: t('相邻两点最短间隔（秒）'), type: 'number', help: t('合规自查 C6：同一检测人员相邻两点间隔短于此值时提示（默认 5 秒）') },
  { key: 'qc.frequency_basis', label: t('检测频次怎么算'), type: 'choice',
    options: [
      { value: 'either', label: t('两种都看（默认）') },
      { value: 'interval', label: t('按相邻两次检测的间隔') },
      { value: 'calendar', label: t('按自然周期至少一次') },
    ],
    help: t('合规自查 C2：标准写“每 3 个月（6 个月）检测一次”，没有说明是相邻两次的间隔，还是每个自然季度（半年）至少一次。“两种都看”时，两种都不满足判不合格，只满足一种只提示。主管部门有明确要求的，改成对应的一种。') },
  { key: 'qc.frequency_extension', label: t('连续无泄漏后延长检测周期'), type: 'choice',
    options: [
      { value: 'allow', label: t('按标准允许延长（默认）') },
      { value: 'off', label: t('不延长') },
    ],
    help: t('GB 31570、31571、31572 的 5.3.3 e)：同一密封点连续三个检测周期没有泄漏的，检测周期最多可以延长一倍，再测出泄漏就恢复。影响合规自查 C2、检测计划和密封点清单。排污许可证或主管部门规定了固定频次的，选“不延长”。') },
]
const values = reactive<Record<string, any>>({})
const ai = ref<any>(null)
const params = ref<any[]>([])

async function save(k: string) {
  try {
    await api.put(`/api/admin/settings/${k}`, values[k] ?? '')
    ElMessage.success(t('已保存'))
  } catch (e) {
    ElMessage.error(errMsg(e))
  }
}

onMounted(async () => {
  const s = await api.get('/api/admin/settings')
  Object.assign(values, { 'qc.frequency_basis': 'either', 'qc.frequency_extension': 'allow' }, s.values)
  ai.value = await api.get('/api/admin/ai').catch(() => null)
  params.value = await api.get('/api/params').catch(() => [])
})
</script>
