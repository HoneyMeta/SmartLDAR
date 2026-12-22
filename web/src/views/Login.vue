<template>
  <div class="login" :class="{ dark: isDark }">
    <div class="art" aria-hidden="true">
      <img :src="isDark ? artDark : artLight" alt="" draggable="false" />
      <svg viewBox="0 0 1536 1024" preserveAspectRatio="xMaxYMid slice" focusable="false">
        <g v-for="(p, i) in spots.pins" :key="i" :transform="`translate(${p[0]} ${p[1]})`">
          <circle r="16" class="pin-ring" :style="{ animationDelay: `${0.7 + i * 0.55}s` }" />
        </g>
        <g :transform="`translate(${spots.leak[0]} ${spots.leak[1]})`">
          <circle r="44" class="leak-glow" />
          <circle r="22" class="leak-ring" />
          <circle r="22" class="leak-ring" style="animation-delay: 1.1s" />
        </g>
      </svg>
    </div>

    <div class="tools">
      <button type="button" class="tb" @click="setLocale(isEn ? 'zh' : 'en')">{{ isEn ? '中文' : 'English' }}</button>
      <button type="button" class="tb" :aria-label="t('切换主题')" @click="toggleTheme"><el-icon><Sunny v-if="isDark" /><Moon v-else /></el-icon></button>
    </div>

    <main class="side">
      <div class="brand">
        <BrandMark :size="44" animated />
        <div class="wm">
          <div class="name"><template v-if="isEn">Smart<b>LDAR</b></template><template v-else>蜂元智能<b>LDAR</b></template></div>
          <div class="sub" :class="{ en: isEn }">{{ t('泄漏检测与修复') }}</div>
        </div>
      </div>

      <h1>{{ t('欢迎使用') }}</h1>
      <p class="lead">{{ t('检测、维修、质控和排放核算，一处管好。') }}</p>

      <el-form :model="form" label-position="top" class="form" @submit.prevent="submit">
        <el-form-item :label="t('用户名')">
          <el-input v-model="form.username" size="large" autocomplete="username" autofocus :prefix-icon="User" />
        </el-form-item>
        <el-form-item :label="t('密码')">
          <el-input v-model="form.password" size="large" type="password" autocomplete="current-password" show-password :prefix-icon="Lock" @keyup="caps = $event.getModifierState?.('CapsLock') ?? false" />
          <div v-if="caps" class="caps"><el-icon><WarningFilled /></el-icon>{{ t('大写锁定已打开') }}</div>
        </el-form-item>
        <el-alert v-if="error" :title="error" type="error" :closable="false" show-icon class="err" />
        <el-button type="primary" size="large" native-type="submit" :loading="busy" class="go">{{ t('登录') }}</el-button>
      </el-form>

      <div v-if="session.health?.demo" class="demo"><el-icon><InfoFilled /></el-icon>{{ t('演示环境 · 数据均为虚构') }}</div>

      <ul class="points">
        <li><span class="d" />{{ t('群组照片标点，手机离线检测') }}</li>
        <li><span class="d" />{{ t('发现泄漏自动派修，按时限提醒') }}</li>
        <li><span class="d ai" />{{ t('AI 只查询和解释，不生成也不修改检测数据') }}</li>
      </ul>

      <footer class="foot">
        <span v-if="session.health">{{ t('版本 {p0}', { p0: session.health.version }) }}</span>
        <span v-if="session.health?.edition === 'commercial'">{{ t('商业版') }}</span>
        <span v-else>{{ t('开源版') }} · AGPL-3.0</span>
        <span>© 2026 {{ t('蜂元科技') }}</span>
      </footer>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { InfoFilled, Lock, Moon, Sunny, User, WarningFilled } from '@element-plus/icons-vue'
import { api, errMsg } from '@/api'
import { session, loadSession } from '@/store'
import { t, isEn, setLocale } from '@/i18n'
import { isDark, toggleTheme } from '@/theme'
import BrandMark from '@/components/BrandMark.vue'
import artLight from '@/assets/art/login-light.webp'
import artDark from '@/assets/art/login-dark.webp'

const router = useRouter()
const route = useRoute()
const form = reactive({ username: '', password: '' })
const busy = ref(false)
const error = ref('')
const caps = ref(false)

// Where the pins and the leak sit in each picture (1536 × 1024 pixel space).
const SPOTS = {
  light: { leak: [922, 515], pins: [[673, 322], [858, 345], [1133, 455], [1333, 612]] },
  dark: { leak: [1057, 505], pins: [[717, 533], [927, 313], [1137, 313], [1303, 424], [1256, 651]] },
}
const spots = computed(() => (isDark.value ? SPOTS.dark : SPOTS.light))

async function submit() {
  error.value = ''
  busy.value = true
  try {
    await api.post('/api/auth/login', { username: form.username.trim(), password: form.password })
    await loadSession()
    const next = typeof route.query.next === 'string' && route.query.next.startsWith('/') ? route.query.next : '/'
    router.replace(next)
  } catch (e) {
    error.value = errMsg(e)
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.login { --lg-bg: #fefdfe; position: relative; min-height: 100vh; display: flex; background: var(--lg-bg); overflow: hidden; color: var(--sl-text); }
.login.dark { --lg-bg: #09161b; }
.art { position: absolute; inset: 0 0 0 auto; width: min(100%, 152vh); }
.art img, .art svg { position: absolute; inset: 0; width: 100%; height: 100%; }
.art img { object-fit: cover; object-position: right center; user-select: none; animation: lg-in 1.2s var(--sl-ease, ease) both; }
.pin-ring { fill: none; stroke: var(--sl-cyan); stroke-width: 2.5; transform-box: fill-box; transform-origin: center; opacity: 0; animation: lg-pin 3.6s ease-out infinite; }
.leak-ring { fill: none; stroke: var(--sl-amber); stroke-width: 3; transform-box: fill-box; transform-origin: center; animation: lg-leak 2.2s ease-out infinite; }
.leak-glow { fill: var(--sl-amber); opacity: 0.12; transform-box: fill-box; transform-origin: center; animation: lg-glow 2.2s ease-in-out infinite; }
@keyframes lg-in { from { opacity: 0; transform: scale(1.015); } }
@keyframes lg-pin { 0% { transform: scale(0.4); opacity: 0.85; } 60%, 100% { transform: scale(2.2); opacity: 0; } }
@keyframes lg-leak { 0% { transform: scale(0.5); opacity: 0.95; } 100% { transform: scale(2.6); opacity: 0; } }
@keyframes lg-glow { 50% { opacity: 0.26; transform: scale(1.15); } }

.tools { position: absolute; top: 18px; right: 22px; z-index: 2; display: flex; gap: 6px; }
.tb { height: 32px; min-width: 32px; padding: 0 12px; display: inline-flex; align-items: center; justify-content: center; border-radius: var(--sl-r-pill); border: 1px solid var(--sl-border); cursor: pointer;
  font: inherit; font-size: var(--sl-fs-sm); color: var(--sl-text-2); background: color-mix(in srgb, var(--sl-surface) 82%, transparent); backdrop-filter: blur(8px); }
.tb:hover { color: var(--sl-primary-text); border-color: var(--sl-primary); }

.side { box-sizing: border-box; position: relative; z-index: 1; width: min(100%, 520px); min-height: 100vh; padding: clamp(28px, 7vh, 72px) clamp(24px, 5vw, 72px) 28px; display: flex; flex-direction: column; justify-content: center;
  background: linear-gradient(90deg, var(--lg-bg) 0%, var(--lg-bg) 78%, transparent 100%); }
.brand { display: flex; align-items: center; gap: 12px; margin-bottom: clamp(24px, 6vh, 56px); }
.wm .name { font-size: 22px; font-weight: 800; letter-spacing: 0.01em; line-height: 1.1; }
.wm .name b { color: var(--sl-primary-text); font-weight: 800; }
.wm .sub { color: var(--sl-text-3); font-size: 12px; letter-spacing: 0.32em; margin-top: 3px; }
.wm .sub.en { letter-spacing: 0.06em; }
h1 { margin: 0; font-size: 30px; font-weight: 800; letter-spacing: 0.02em; }
.lead { margin: 8px 0 26px; color: var(--sl-text-2); font-size: var(--sl-fs-md); }
.form { max-width: 380px; }
.form :deep(.el-form-item__label) { font-weight: 600; color: var(--sl-text-2); }
.form :deep(.el-input__wrapper) { border-radius: 10px; }
.caps { display: flex; align-items: center; gap: 4px; margin-top: 4px; font-size: var(--sl-fs-xs); color: var(--sl-warn-ink); }
.err { margin-bottom: 14px; }
.go { width: 100%; height: 44px; border-radius: 10px; font-weight: 700; letter-spacing: 0.2em; margin-top: 6px; box-shadow: 0 6px 18px color-mix(in srgb, var(--sl-primary) 28%, transparent); }
.demo { box-sizing: border-box; max-width: 380px; display: flex; align-items: center; gap: 6px; margin-top: 14px; padding: 8px 12px; border-radius: 10px; font-size: var(--sl-fs-sm);
  color: var(--sl-warn-ink); background: var(--sl-warn-soft); }
.points { list-style: none; margin: clamp(22px, 5vh, 44px) 0 0; padding: 0; display: grid; gap: 8px; font-size: var(--sl-fs-sm); color: var(--sl-text-2); }
.points li { display: flex; align-items: center; gap: 10px; }
.points .d { width: 8px; height: 8px; flex: none; background: var(--sl-primary); clip-path: polygon(50% 0, 100% 25%, 100% 75%, 50% 100%, 0 75%, 0 25%); }
.points .d.ai { background: var(--sl-ai-grad); }
.foot { margin-top: auto; padding-top: 28px; display: flex; flex-wrap: wrap; gap: 4px 14px; font-size: var(--sl-fs-xs); color: var(--sl-text-3); }

@media (max-width: 900px) {
  .art { width: 100%; opacity: 0.14; }
  .side { width: 100%; align-items: center; background: none; }
  .side > * { width: min(100%, 400px); }
  .form, .demo { max-width: none; }
}
@media (prefers-reduced-motion: reduce) {
  .art img, .pin-ring, .leak-ring, .leak-glow { animation: none; }
  .pin-ring { opacity: 0; }
}
</style>
