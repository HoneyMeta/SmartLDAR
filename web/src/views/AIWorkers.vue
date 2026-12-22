<template>
  <div class="page">
    <PageHead>
      <h2>{{ t('数字员工') }}</h2>
      <span class="muted small">{{ t('近 30 天') }}</span>
      <span class="spacer" />
      <el-tag v-if="data && !data.ai" type="info" effect="plain">{{ t('AI 未启用：只有不依赖模型的技能可用') }}</el-tag>
      <el-button :icon="Refresh" @click="load">{{ t('刷新') }}</el-button>
    </PageHead>
    <div v-if="data" class="grid kpi" style="margin-bottom: 16px">
      <div class="kpi-tile"><div class="k">{{ t('待处理草稿') }}</div><div class="v">{{ pendingTotal }}</div></div>
      <div class="kpi-tile"><div class="k">{{ t('助手问答') }}</div><div class="v">{{ data.assistant.turns }}</div></div>
      <div class="kpi-tile"><div class="k">{{ t('有用 / 没用') }}</div><div class="v">{{ data.assistant.helpful }} / {{ data.assistant.unhelpful }}</div></div>
      <div class="kpi-tile"><div class="k">{{ t('本月 AI 用量（tokens）') }}</div><div class="v">{{ fmtInt(data.tokens_month) }}</div></div>
    </div>
    <div v-loading="loading" class="grid workers">
      <div v-for="w in data?.workers ?? []" :key="w.key" class="card worker">
        <div class="w-head">
          <div class="avatar">{{ t(w.name).slice(0, 1) }}</div>
          <div>
            <div class="w-name">{{ t(w.name) }}</div>
            <div class="small muted">{{ t(w.about) }}</div>
          </div>
        </div>
        <div class="stats">
          <div><span class="muted small">{{ t('待处理') }}</span><b :class="{ warn: w.pending }">{{ w.pending }}</b></div>
          <div><span class="muted small">{{ t('采纳') }}</span><b>{{ w.applied + w.modified }}</b></div>
          <div><span class="muted small">{{ t('驳回') }}</span><b>{{ w.rejected }}</b></div>
          <div><span class="muted small">{{ t('采纳率') }}</span><b>{{ w.adoption === null ? '—' : pct(w.adoption) }}</b></div>
        </div>
        <el-button v-if="w.pending" link type="primary" @click="router.push({ path: '/ai/drafts', query: { worker: w.key } })">{{ t('去处理 {p0} 条草稿', { p0: w.pending }) }} →</el-button>
        <div class="skills">
          <div v-for="s in w.skills" :key="s.name" class="skill">
            <div class="s-head">
              <el-tag size="small" :type="s.level === 'L1' ? 'warning' : 'info'" effect="plain">{{ s.level === 'L1' ? t('起草') : t('查询') }}</el-tag>
              <span class="s-title">{{ t(s.title) }}</span>
              <span class="spacer" />
              <template v-if="s.level === 'L1'">
                <el-input-number v-if="s.name === 'draft_report_analysis'" v-model="year" :min="2020" :max="2100" :controls="false" size="small" style="width: 72px" />
                <el-button size="small" type="primary" plain :loading="running === s.name" :disabled="!entReady" @click="run(s.name)">{{ t('运行') }}</el-button>
              </template>
            </div>
            <div class="small muted s-desc">{{ t(s.description) }}</div>
          </div>
        </div>
      </div>
    </div>
    <p v-if="!entReady" class="small muted">{{ t('运行起草类技能前先在页眉选择企业。') }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Refresh } from '@element-plus/icons-vue'
import { api, errMsg } from '@/api'
import { session } from '@/store'
import { t, tMsg, numLocale } from '@/i18n'
import PageHead from '@/components/PageHead.vue'

interface Skill { name: string; title: string; level: string; description: string }
interface WorkerStats { key: string; name: string; about: string; skills: Skill[]; pending: number; applied: number; modified: number; rejected: number; expired: number; adoption: number | null }
interface Stats { workers: WorkerStats[]; assistant: { turns: number; helpful: number; unhelpful: number }; tokens_month: number; ai: boolean }

const router = useRouter()
const data = ref<Stats | null>(null)
const loading = ref(false)
const running = ref('')
const year = ref(new Date().getFullYear())
const entReady = computed(() => !!session.enterprise || session.enterprises.length === 1)
const pendingTotal = computed(() => (data.value?.workers ?? []).reduce((s, w) => s + w.pending, 0))
const pct = (v: number) => `${Math.round(v * 100)}%`
const fmtInt = (v: number) => v.toLocaleString(numLocale)

async function load() {
  loading.value = true
  try {
    data.value = await api.get<Stats>('/api/ai/workers', { enterprise_id: session.enterprise })
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    loading.value = false
  }
}

async function run(name: string) {
  running.value = name
  try {
    const args = name === 'draft_report_analysis' ? { year: year.value } : {}
    const r = await api.post<{ data: { drafts: number; message: string } }>(`/api/ai/skills/${name}/run`, { enterprise_id: session.enterprise, args })
    const msg = r.data.drafts ? t('已生成 {p0} 条草稿，请到“AI 待批”逐条审阅', { p0: r.data.drafts }) : tMsg(r.data.message)
    ElMessage({ type: r.data.drafts ? 'success' : 'info', message: msg, duration: 5000 })
    await load()
  } catch (e) {
    ElMessage.error(errMsg(e))
  } finally {
    running.value = ''
  }
}

onMounted(load)
</script>

<style scoped>
.workers { grid-template-columns: repeat(auto-fill, minmax(340px, 1fr)); }
.worker { display: flex; flex-direction: column; gap: 12px; }
.w-head { display: flex; gap: 12px; align-items: center; }
.avatar { width: 40px; height: 40px; border-radius: 50%; background: var(--el-color-primary-light-8); color: var(--el-color-primary-dark-2); display: flex; align-items: center; justify-content: center; font-weight: 600; font-size: 17px; flex: none; }
.w-name { font-weight: 600; font-size: 15px; }
.stats { display: grid; grid-template-columns: repeat(4, 1fr); gap: 8px; background: var(--sl-surface-2); border-radius: 6px; padding: 8px 10px; }
.stats > div { display: flex; flex-direction: column; gap: 2px; }
.stats b { font-size: 18px; font-variant-numeric: tabular-nums; }
.stats b.warn { color: var(--sl-warn); }
.skills { display: flex; flex-direction: column; gap: 10px; border-top: 1px solid var(--sl-border); padding-top: 10px; }
.s-head { display: flex; align-items: center; gap: 8px; }
.s-title { font-weight: 500; }
.s-desc { margin-top: 3px; line-height: 1.5; }
.spacer { flex: 1; }
</style>
