// Shell state shared by the top bar, side menu, AI panel and status strip: viewport width,
// menu and panel preferences, and the live counts from /api/pulse.
import { reactive, ref } from 'vue'
import { api, ApiError } from '@/api'
import { session } from '@/store'

export interface Pulse {
  as_of: string
  repairs_overdue?: number
  repairs_due_soon?: number
  tasks_overdue?: number
  period?: { total: number; done: number; plans: number }
  calibration_due?: number
  calibration_expired?: number
  gas_expiring?: number
  devices?: number
  devices_stale?: number
  ai_drafts?: number
}

const NAV_KEY = 'smartldar.nav.collapsed'
const DOCK_KEY = 'smartldar.dock'
const DOCK_W_KEY = 'smartldar.dock.w'
export const DOCK_MIN = 340
export const DOCK_MAX = 680
const clampW = (w: number) => Math.min(DOCK_MAX, Math.max(DOCK_MIN, Math.round(w)))

export const shell = reactive({
  vw: window.innerWidth,
  navCollapsed: localStorage.getItem(NAV_KEY) === '1',
  navTabletOpen: false,
  navDrawer: false,
  switcher: false,
  dockWidth: clampW(Number(localStorage.getItem(DOCK_W_KEY)) || 400),
  pulse: null as Pulse | null,
  // false when the last pulse could not reach the server
  online: true,
})

// Wall clock for the top bar and status strip, ticking once a second.
export const now = ref(new Date())

let raf = 0
window.addEventListener('resize', () => {
  cancelAnimationFrame(raf)
  raf = requestAnimationFrame(() => (shell.vw = window.innerWidth))
}, { passive: true })

export function setNavCollapsed(v: boolean) {
  shell.navCollapsed = v
  localStorage.setItem(NAV_KEY, v ? '1' : '0')
}

export function setDockWidth(w: number) {
  shell.dockWidth = clampW(w)
  localStorage.setItem(DOCK_W_KEY, String(shell.dockWidth))
}

// The AI panel's remembered state: null until the user opens or closes it once.
export function dockPref(): boolean | null {
  const v = localStorage.getItem(DOCK_KEY)
  return v === null ? null : v === '1'
}
export function saveDockPref(open: boolean) {
  localStorage.setItem(DOCK_KEY, open ? '1' : '0')
}

export async function refreshPulse() {
  if (!session.user || !session.user.perms?.['ledger.read']) return
  try {
    shell.pulse = await api.get<Pulse>('/api/pulse', { enterprise_id: session.enterprise })
    shell.online = true
  } catch (e) {
    // an error answer still means the server is reachable
    shell.online = e instanceof ApiError && e.status < 500
  }
}

let pulseTimer = 0
let clockTimer = 0
function onVisibility() {
  if (!document.hidden) refreshPulse()
}
export function startShell() {
  stopShell()
  refreshPulse()
  pulseTimer = window.setInterval(() => !document.hidden && refreshPulse(), 90_000)
  clockTimer = window.setInterval(() => (now.value = new Date()), 1000)
  document.addEventListener('visibilitychange', onVisibility)
}
export function stopShell() {
  clearInterval(pulseTimer)
  clearInterval(clockTimer)
  document.removeEventListener('visibilitychange', onVisibility)
}
