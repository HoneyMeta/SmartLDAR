<template>
  <header class="top" data-test="top-bar">
    <div class="brand" :class="{ narrow: navCollapsed }">
      <button v-if="mobile" class="burger" type="button" :aria-label="t('菜单')" :aria-expanded="navDrawer" aria-controls="sl-nav" @click="$emit('burger')">
        <el-icon><Menu /></el-icon>
      </button>
      <router-link class="logo" to="/" :aria-label="t('蜂元智能LDAR 首页')">
        <BrandMark :size="30" />
        <span v-if="!navCollapsed" class="wm">
          <b v-if="isEn">Smart<em>LDAR</em></b>
          <b v-else>蜂元智能<em>LDAR</em></b>
          <small>{{ t('泄漏检测与修复') }}</small>
        </span>
      </router-link>
    </div>

    <el-popover v-model:visible="shell.switcher" placement="bottom-start" :width="760" trigger="click" popper-class="sl-switch-pop">
      <template #reference>
        <button class="sysw" type="button" data-test="module-switcher" :aria-label="t('所有模块')">
          <el-icon class="swi"><Grid /></el-icon>
          <span class="swl">{{ t('所有模块') }}</span>
          <b v-if="current" class="swc">{{ current }}</b>
          <el-icon class="dd"><ArrowDown /></el-icon>
        </button>
      </template>
      <div class="sw-h"><b>{{ t('所有模块') }}</b><span class="muted small">{{ t('选一个模块，打开它的第一个页面') }}</span></div>
      <ModuleTiles compact @picked="shell.switcher = false" />
    </el-popover>

    <button class="cmd" type="button" data-test="cmd-bar" :aria-label="t('搜索或提问')" @click="$emit('palette')">
      <el-icon class="ci"><Search /></el-icon>
      <span class="ph">{{ t('搜索密封点、任务、页面，或让 AI 帮你查…') }}</span>
      <span class="ai-mark" :class="{ off: !aiReady }" aria-hidden="true">AI</span>
      <kbd>{{ isMac ? '⌘' : 'Ctrl' }}</kbd><kbd>K</kbd>
    </button>

    <div class="right">
      <el-select v-if="session.enterprises.length > 1" class="ent" :model-value="session.enterprise" :placeholder="t('全部企业')" clearable filterable size="default"
        @update:model-value="(id: string) => setEnterprise(id ?? '')">
        <template #prefix><el-icon><OfficeBuilding /></el-icon></template>
        <el-option v-for="e in session.enterprises" :key="e.id" :label="e.name" :value="e.id" />
      </el-select>
      <span v-else-if="session.enterprises.length === 1" class="ent-one" :title="session.enterprises[0].name"><el-icon><OfficeBuilding /></el-icon>{{ session.enterprises[0].name }}</span>

      <el-tooltip :content="shell.online ? t('服务器连接正常') : t('连不上服务器，数据可能不是最新')" placement="bottom">
        <span class="clock" :class="shell.online ? 'live' : 'stale'" data-test="clock">
          <i class="pd" :class="{ 'sl-pulse': shell.online }" />
          <span class="tm sl-num">{{ clock }}</span>
          <span class="dt sl-num">{{ date }}</span>
        </span>
      </el-tooltip>

      <template v-if="p">
        <el-tooltip v-if="p.repairs_overdue !== undefined" :content="repairTip" placement="bottom">
          <button class="chip" type="button" :class="p.repairs_overdue ? 'bad' : 'good'" data-test="chip-repairs" @click="router.push('/repairs')">
            <el-icon><WarningFilled v-if="p.repairs_overdue" /><CircleCheckFilled v-else /></el-icon>
            <span class="cl">{{ t('超期待修') }}</span><b class="sl-num">{{ p.repairs_overdue }}</b>
          </button>
        </el-tooltip>
        <el-tooltip v-if="p.calibration_due !== undefined" :content="calTip" placement="bottom">
          <button class="chip" type="button" :class="calCls" data-test="chip-calibration" @click="router.push('/e/instrument')">
            <el-icon><Odometer /></el-icon>
            <span class="cl">{{ t('校准到期') }}</span><b class="sl-num">{{ (p.calibration_due ?? 0) + (p.calibration_expired ?? 0) }}</b>
          </button>
        </el-tooltip>
        <el-tooltip v-if="p.devices" :content="t('超过 24 小时未同步的终端 {p0} 台，共 {p1} 台', { p0: p.devices_stale ?? 0, p1: p.devices })" placement="bottom">
          <span class="chip" :class="p.devices_stale ? 'warn' : 'good'" data-test="chip-devices">
            <el-icon><Iphone /></el-icon>
            <span class="cl">{{ t('终端同步') }}</span><b class="sl-num">{{ p.devices - (p.devices_stale ?? 0) }}/{{ p.devices }}</b>
          </span>
        </el-tooltip>
      </template>

      <el-tooltip :content="isEn ? '切换到中文' : 'Switch to English'" placement="bottom">
        <button class="ib lang" type="button" :aria-label="isEn ? '切换到中文' : 'Switch to English'" @click="setLocale(isEn ? 'zh' : 'en')">{{ isEn ? '中' : 'EN' }}</button>
      </el-tooltip>
      <el-tooltip :content="isDark ? t('切换到浅色') : t('切换到深色')" placement="bottom">
        <button class="ib" type="button" :aria-label="t('切换主题')" @click="toggleTheme"><el-icon><Sunny v-if="isDark" /><Moon v-else /></el-icon></button>
      </el-tooltip>
      <button v-if="can('ai.use')" class="ai-btn" type="button" :class="{ on: assistant.open, off: !aiReady }" :aria-pressed="assistant.open" data-test="ai-toggle"
        :title="assistant.open ? t('收起 AI 面板') : t('打开 AI 面板')" @click="$emit('ai')">
        <span class="sp" aria-hidden="true" /><span>AI</span>
        <em v-if="p?.ai_drafts" class="sl-num" :title="t('AI 待批')">{{ p.ai_drafts }}</em>
      </button>
      <el-dropdown trigger="click" @command="onCommand">
        <button class="user" type="button" data-test="user-menu" :aria-label="session.user?.name">
          <span class="av">{{ session.user?.name?.slice(0, 1) }}</span>
          <span class="un">{{ session.user?.name }}</span>
          <el-icon class="dd"><ArrowDown /></el-icon>
        </button>
        <template #dropdown>
          <el-dropdown-menu>
            <div class="uh">
              <b>{{ session.user?.name }}</b>
              <span>{{ session.user?.roles.map((r) => roleLabels[r] ?? r).join(listSep) }}</span>
            </div>
            <el-dropdown-item command="account" divided><el-icon><User /></el-icon>{{ t('我的账号') }}</el-dropdown-item>
            <el-dropdown-item v-if="can('admin.settings')" command="settings"><el-icon><Setting /></el-icon>{{ t('系统设置') }}</el-dropdown-item>
            <el-dropdown-item command="theme"><el-icon><Sunny v-if="isDark" /><Moon v-else /></el-icon>{{ isDark ? t('切换到浅色') : t('切换到深色') }}</el-dropdown-item>
            <el-dropdown-item command="logout" divided><el-icon><SwitchButton /></el-icon>{{ t('退出登录') }}</el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Menu, Grid, ArrowDown, Search, OfficeBuilding, WarningFilled, CircleCheckFilled, Odometer, Iphone, Sunny, Moon, User, Setting, SwitchButton } from '@element-plus/icons-vue'
import BrandMark from '@/components/BrandMark.vue'
import { session, can, setEnterprise } from '@/store'
import { api } from '@/api'
import { roleLabels } from '@/labels'
import { t, isEn, setLocale, listSep, numLocale } from '@/i18n'
import { isDark, toggleTheme } from '@/theme'
import { assistant } from '@/assistant'
import { shell, now } from './shell'
import { findNav } from './nav'
import ModuleTiles from './ModuleTiles.vue'

defineProps<{ navCollapsed: boolean; mobile: boolean; navDrawer: boolean }>()
defineEmits<{ palette: []; burger: []; ai: [] }>()
const route = useRoute()
const router = useRouter()
const isMac = /Mac|iPhone|iPad/.test(navigator.platform)
const p = computed(() => shell.pulse)
const aiReady = computed(() => !!session.health?.ai)
const current = computed(() => (session.entities, findNav(route.path)?.group.title ?? ''))
const clock = computed(() => now.value.toLocaleTimeString(numLocale, { hour12: false }))
const date = computed(() => now.value.toLocaleDateString(numLocale, { month: '2-digit', day: '2-digit' }))

const repairTip = computed(() => t('超期未修复 {p0} 个，3 天内到期 {p1} 个', { p0: p.value?.repairs_overdue ?? 0, p1: p.value?.repairs_due_soon ?? 0 }))
const calTip = computed(() =>
  t('检定已过期 {p0} 台，30 天内到期 {p1} 台；30 天内过期的标气 {p2} 瓶', { p0: p.value?.calibration_expired ?? 0, p1: p.value?.calibration_due ?? 0, p2: p.value?.gas_expiring ?? 0 }),
)
const calCls = computed(() => (p.value?.calibration_expired ? 'bad' : p.value?.calibration_due || p.value?.gas_expiring ? 'warn' : 'good'))

async function onCommand(c: string) {
  if (c === 'account') router.push('/account')
  if (c === 'settings') router.push('/admin/settings')
  if (c === 'theme') toggleTheme()
  if (c === 'logout') {
    await api.post('/api/auth/logout').catch(() => {})
    session.user = null
    router.replace('/login')
  }
}
</script>

<style scoped>
.top { grid-area: top; display: flex; align-items: center; gap: 10px; height: var(--sl-top-h); padding: 0 12px 0 0; background: var(--sl-glass-strong); backdrop-filter: var(--sl-glass-blur);
  border-bottom: 1px solid var(--sl-border); position: relative; z-index: var(--sl-z-shell); min-width: 0; }
.top::after { content: ''; position: absolute; left: 0; right: 0; bottom: -1px; height: 1px; pointer-events: none;
  background: linear-gradient(90deg, transparent, color-mix(in srgb, var(--sl-cyan) 45%, transparent) 30%, color-mix(in srgb, var(--sl-amber) 35%, transparent) 62%, transparent); }
.brand { width: var(--sl-nav-w); flex: none; display: flex; align-items: center; padding-left: 14px; height: 100%; transition: width var(--sl-dur-3) var(--sl-ease); }
.brand.narrow { width: var(--sl-nav-w-collapsed); padding-left: 15px; }
.burger { display: grid; place-items: center; width: 34px; height: 38px; border: 0; background: transparent; font-size: 20px; color: var(--sl-text-2); cursor: pointer; margin-right: 2px; }
.logo { display: flex; align-items: center; gap: 10px; text-decoration: none !important; color: var(--sl-text); min-width: 0; }
.wm { display: flex; flex-direction: column; line-height: 1.12; white-space: nowrap; }
.wm b { font-size: calc(15.5px * var(--sl-scale)); font-weight: 800; letter-spacing: 0.04em; color: var(--sl-text); }
.wm b em { font-style: normal; color: var(--sl-primary-text); margin-left: 1px; }
.wm small { font-size: calc(10.5px * var(--sl-scale)); color: var(--sl-text-3); letter-spacing: 0.18em; }
:global(html[lang='en']) .wm small { letter-spacing: 0.02em; }

.sysw { flex: none; display: inline-flex; align-items: center; gap: 6px; height: 34px; padding: 0 10px; border: 1px solid var(--sl-border); border-radius: var(--sl-r-md); background: var(--sl-surface);
  cursor: pointer; font: inherit; font-size: var(--sl-fs-sm); color: var(--sl-text-2); max-width: 280px; min-width: 0; }
.sysw:hover { border-color: var(--sl-primary); color: var(--sl-text); }
.swi { color: var(--sl-primary-text); font-size: 16px; }
.swl { white-space: nowrap; }
.swc { color: var(--sl-text); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; min-width: 0; font-weight: 700; }
.swc::before { content: '·'; color: var(--sl-text-3); margin-right: 6px; font-weight: 400; }
.sysw .dd { font-size: 11px; color: var(--sl-text-3); }
.sw-h { display: flex; align-items: baseline; gap: 10px; padding: 2px 2px 10px; }

.cmd { flex: 1 1 180px; max-width: 520px; height: 34px; display: flex; align-items: center; gap: 8px; padding: 0 8px 0 12px; border: 1px solid var(--sl-border); border-radius: var(--sl-r-md);
  background: var(--sl-surface-2); cursor: text; font: inherit; color: var(--sl-text-3); min-width: 0; transition: border-color var(--sl-dur-1), background var(--sl-dur-1); }
.cmd:hover { border-color: var(--sl-border-strong); background: var(--sl-surface); }
.ci { font-size: 15px; flex: none; }
.ph { flex: 1; text-align: left; font-size: var(--sl-fs-sm); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.ai-mark { font-size: 10px; font-weight: 800; letter-spacing: 0.08em; color: #fff; background: var(--sl-ai-grad); border-radius: 4px; padding: 0 5px; line-height: 16px; flex: none; }
.ai-mark.off { background: var(--sl-surface-3); color: var(--sl-text-3); }

.right { margin-left: auto; display: flex; align-items: center; gap: 4px; flex: none; min-width: 0; }
.ent { width: 220px; margin-right: 4px; }
.ent-one { display: inline-flex; align-items: center; gap: 5px; max-width: 200px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: var(--sl-fs-sm); color: var(--sl-text-2); margin-right: 6px; }
.clock { display: inline-flex; align-items: baseline; gap: 6px; padding: 4px 10px; border-radius: var(--sl-r-md); background: var(--sl-surface-2); border: 1px solid var(--sl-border); margin-right: 2px; }
.clock .tm { font-size: calc(15px * var(--sl-scale)); font-weight: 600; color: var(--sl-text); letter-spacing: 0.02em; }
.clock .dt { font-size: var(--sl-fs-2xs); color: var(--sl-text-3); }
.pd { width: 7px; height: 7px; border-radius: 50%; display: inline-block; align-self: center; background: var(--sl-off); }
.live .pd { background: var(--sl-ok); color: color-mix(in srgb, var(--sl-ok) 45%, transparent); }
.stale .pd { background: var(--sl-leak); }

.chip { display: inline-flex; align-items: center; gap: 5px; height: 28px; padding: 0 9px; border-radius: var(--sl-r-pill); font: inherit; font-size: var(--sl-fs-xs); cursor: pointer;
  border: 1px solid var(--sl-border); background: var(--sl-surface); color: var(--sl-text-2); white-space: nowrap; }
.chip .el-icon { font-size: 14px; }
.chip b { font-weight: 700; font-size: var(--sl-fs-sm); color: var(--sl-text); }
.chip:hover { border-color: var(--sl-border-strong); }
.chip.good .el-icon { color: var(--sl-ok); }
.chip.warn { background: var(--sl-warn-soft); border-color: color-mix(in srgb, var(--sl-warn) 35%, transparent); }
.chip.warn .el-icon, .chip.warn b { color: var(--sl-warn-ink); }
.chip.bad { background: var(--sl-leak-soft); border-color: color-mix(in srgb, var(--sl-leak) 35%, transparent); }
.chip.bad .el-icon, .chip.bad b { color: var(--sl-leak-ink); }
span.chip { cursor: default; }

.ib { display: inline-flex; align-items: center; justify-content: center; height: 32px; min-width: 32px; padding: 0 7px; border: 0; border-radius: var(--sl-r-md); background: transparent;
  color: var(--sl-text-2); cursor: pointer; font: inherit; font-size: var(--sl-fs-sm); }
.ib:hover { background: var(--sl-surface-3); color: var(--sl-text); }
.ib .el-icon { font-size: 17px; }
.lang { font-weight: 700; font-size: 12px; letter-spacing: 0.04em; }

.ai-btn { display: inline-flex; align-items: center; gap: 6px; height: 32px; padding: 0 12px 0 10px; margin-left: 4px; border-radius: var(--sl-r-pill); cursor: pointer; font: inherit; font-weight: 800;
  font-size: 12.5px; letter-spacing: 0.06em; color: var(--sl-ai-ink); border: 1px solid transparent;
  background: linear-gradient(var(--sl-surface), var(--sl-surface)) padding-box, var(--sl-ai-grad) border-box; }
.ai-btn .sp { width: 14px; height: 14px; background: var(--sl-ai-grad); clip-path: polygon(50% 0, 62% 38%, 100% 50%, 62% 62%, 50% 100%, 38% 62%, 0 50%, 38% 38%); }
.ai-btn.on { background: var(--sl-ai-grad) border-box; color: #fff; }
.ai-btn.on .sp { background: #fff; }
.ai-btn.off { background: linear-gradient(var(--sl-surface), var(--sl-surface)) padding-box, linear-gradient(var(--sl-border-strong), var(--sl-border-strong)) border-box; color: var(--sl-text-3); }
.ai-btn.off .sp { background: var(--sl-text-3); }
.ai-btn em { font-style: normal; font-size: 10.5px; background: var(--sl-amber); color: #fff; border-radius: var(--sl-r-pill); padding: 0 5px; line-height: 15px; letter-spacing: 0; }

.user { display: inline-flex; align-items: center; gap: 7px; height: 34px; padding: 0 6px 0 4px; margin-left: 4px; border: 0; border-radius: var(--sl-r-pill); background: transparent; cursor: pointer;
  font: inherit; color: var(--sl-text); }
.user:hover { background: var(--sl-surface-3); }
.av { width: 28px; height: 28px; border-radius: 50%; display: grid; place-items: center; font-size: 13px; font-weight: 700; color: #fff; background: linear-gradient(135deg, #f0a64e, #d97a1c); }
.un { font-size: var(--sl-fs-sm); max-width: 120px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.dd { font-size: 11px; color: var(--sl-text-3); }
.uh { display: flex; flex-direction: column; padding: 8px 16px 6px; font-size: 12px; color: var(--sl-text-3); gap: 1px; max-width: 260px; }
.uh b { font-size: 13.5px; color: var(--sl-text); }

@media (max-width: 1599px) { .chip .cl, .clock .dt { display: none; } .ent { width: 180px; } .ent-one { max-width: 140px; } }
@media (max-width: 1439px) { .un, .swl { display: none; } .swc::before { display: none; } .ent-one { display: none; } }
@media (max-width: 1100px) {
  .ph, kbd, .chip, .clock { display: none; }
  .cmd { flex: none; width: 36px; justify-content: center; padding: 0; }
  .ent { width: 150px; }
}
@media (max-width: 700px) {
  .top { gap: 4px; padding: 0 6px 0 0; }
  .brand { width: auto; padding-left: 4px; }
  .wm, .sysw .swc, .ent, .user .dd, .lang, .cmd .ai-mark { display: none; }
  .ai-btn, .user { margin: 0; }
}
</style>

<style>
.sl-switch-pop.el-popper { padding: 14px !important; border-radius: 14px !important; }
</style>
