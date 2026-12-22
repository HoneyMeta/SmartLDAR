<template>
  <footer class="strip" data-test="status-strip">
    <span class="it" :class="shell.online ? 'good' : 'bad'">
      <i class="pd" />{{ shell.online ? t('服务正常') : t('连接中断') }}
      <span class="sl-num muted">{{ clock }}</span>
    </span>
    <template v-if="p?.period">
      <span class="sep" />
      <span class="it" :title="t('已检测 {p0} 个，共 {p1} 个（{p2} 个检测计划）', { p0: p.period.done, p1: p.period.total, p2: p.period.plans })">
        <el-icon><Aim /></el-icon>{{ t('本期检测') }}
        <template v-if="p.period.total">
          <span class="bar"><i :style="{ width: pct + '%' }" /></span><b class="sl-num">{{ pct }}%</b>
          <span class="sl-num muted">{{ n(p.period.done) }}/{{ n(p.period.total) }}</span>
        </template>
        <span v-else class="muted">{{ t('当前没有进行中的计划') }}</span>
      </span>
    </template>
    <template v-if="p?.repairs_overdue !== undefined">
      <span class="sep" />
      <span class="it" :class="{ bad: p.repairs_overdue }">
        <el-icon><Tools /></el-icon>{{ t('超期待修') }} <b class="sl-num">{{ p.repairs_overdue }}</b>
        <span class="muted">· {{ t('3 天内到期') }} <b class="sl-num">{{ p.repairs_due_soon ?? 0 }}</b></span>
      </span>
    </template>
    <template v-if="p?.tasks_overdue">
      <span class="sep" />
      <span class="it warn"><el-icon><Calendar /></el-icon>{{ t('逾期任务') }} <b class="sl-num">{{ p.tasks_overdue }}</b></span>
    </template>
    <span class="grow" />
    <span class="it" :class="ai ? 'ai' : 'muted'"><span class="spk" />{{ ai ? t('AI 已启用') : t('AI 未启用') }}</span>
    <span class="sep" />
    <span class="it muted">SmartLDAR {{ session.health?.version }} · {{ edition }}</span>
  </footer>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Aim, Tools, Calendar } from '@element-plus/icons-vue'
import { session } from '@/store'
import { t, numLocale } from '@/i18n'
import { shell, now } from './shell'

const p = computed(() => shell.pulse)
const ai = computed(() => !!session.health?.ai)
const pct = computed(() => (p.value?.period?.total ? Math.floor((p.value.period.done / p.value.period.total) * 100) : 0))
const n = (v: number) => v.toLocaleString(numLocale)
const clock = computed(() => now.value.toLocaleString(numLocale, { hour12: false, year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }))
const edition = computed(() => (session.health?.edition === 'commercial' ? t('商业版') : t('开源版')))
</script>

<style scoped>
.strip { grid-area: status; display: flex; align-items: center; gap: 10px; height: var(--sl-status-h); padding: 0 12px; font-size: var(--sl-fs-2xs); color: var(--sl-text-2);
  background: var(--sl-glass-strong); border-top: 1px solid var(--sl-border); white-space: nowrap; overflow: hidden; z-index: var(--sl-z-shell); }
.it { display: inline-flex; align-items: center; gap: 5px; }
.it .el-icon { font-size: 12px; color: var(--sl-text-3); }
.it b { color: var(--sl-text); font-weight: 700; }
.sep { width: 1px; height: 12px; background: var(--sl-border); }
.grow { flex: 1; }
.muted { color: var(--sl-text-3); }
.pd { width: 6px; height: 6px; border-radius: 50%; background: var(--sl-off); }
.good .pd { background: var(--sl-ok); }
.bad .pd { background: var(--sl-leak); }
.it.bad, .it.bad b, .it.bad .el-icon { color: var(--sl-leak-ink); }
.it.warn, .it.warn b, .it.warn .el-icon { color: var(--sl-warn-ink); }
.bar { width: 64px; height: 5px; border-radius: 3px; background: var(--sl-surface-3); overflow: hidden; }
.bar i { display: block; height: 100%; background: linear-gradient(90deg, var(--sl-primary), var(--sl-cyan)); border-radius: 3px; }
.spk { width: 10px; height: 10px; background: var(--sl-ai-grad); clip-path: polygon(50% 0, 62% 38%, 100% 50%, 62% 62%, 50% 100%, 38% 62%, 0 50%, 38% 38%); }
.muted .spk { background: var(--sl-text-3); }
.it.ai { color: var(--sl-ai-ink); }
@media (max-width: 1100px) { .strip .it:nth-of-type(n + 3) .muted { display: none; } }
</style>
