import { computed, ref, watchEffect } from 'vue'

// Light and dark themes. 'auto' follows the operating system.
export type ThemePref = 'light' | 'dark' | 'auto'

const KEY = 'smartldar.theme'
const saved = localStorage.getItem(KEY)
export const themePref = ref<ThemePref>(saved === 'light' || saved === 'dark' ? saved : 'auto')

const mq = window.matchMedia('(prefers-color-scheme: dark)')
const sysDark = ref(mq.matches)
mq.addEventListener('change', (e) => (sysDark.value = e.matches))

export const isDark = computed(() => themePref.value === 'dark' || (themePref.value === 'auto' && sysDark.value))

watchEffect(() => {
  document.documentElement.classList.toggle('dark', isDark.value)
  if (themePref.value === 'auto') localStorage.removeItem(KEY)
  else localStorage.setItem(KEY, themePref.value)
})

export function toggleTheme() {
  themePref.value = isDark.value ? 'light' : 'dark'
}
