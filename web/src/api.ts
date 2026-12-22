// Thin wrapper over fetch. Cookie session; every write carries the X-SmartLDAR header (CSRF).
import { t, tMsg } from './i18n'

export class ApiError extends Error {
  constructor(public status: number, public code: string, message: string, public field?: string, public problems?: any[]) {
    super(message)
  }
}

let onUnauthorized: () => void = () => {}
export function setUnauthorizedHandler(f: () => void) {
  onUnauthorized = f
}

async function request<T>(method: string, path: string, body?: unknown, raw = false): Promise<T> {
  const init: RequestInit = { method, credentials: 'same-origin', headers: {} }
  const h = init.headers as Record<string, string>
  if (method !== 'GET') h['X-SmartLDAR'] = '1'
  if (body instanceof FormData) {
    init.body = body
  } else if (body !== undefined) {
    h['Content-Type'] = 'application/json'
    init.body = JSON.stringify(body)
  }
  const res = await fetch(path, init)
  if (res.status === 401 && !path.startsWith('/api/auth/login')) onUnauthorized()
  if (!res.ok) {
    let code = 'error'
    let msg = t('请求失败（{p0}）', { p0: res.status })
    let field: string | undefined
    let problems: any[] | undefined
    try {
      const j = await res.json()
      code = j.error?.code ?? code
      msg = j.error?.message ?? msg
      field = j.error?.field
      problems = j.error?.problems
    } catch {
      /* not json */
    }
    throw new ApiError(res.status, code, msg, field, problems)
  }
  if (raw) return res as unknown as T
  const ct = res.headers.get('Content-Type') ?? ''
  return (ct.includes('application/json') ? res.json() : res.text()) as Promise<T>
}

export const api = {
  get: <T = any>(path: string, params?: Record<string, unknown>) => request<T>('GET', withQuery(path, params)),
  post: <T = any>(path: string, body?: unknown) => request<T>('POST', path, body ?? {}),
  put: <T = any>(path: string, body?: unknown) => request<T>('PUT', path, body),
  patch: <T = any>(path: string, body?: unknown) => request<T>('PATCH', path, body),
  del: <T = any>(path: string) => request<T>('DELETE', path),
  upload: async (file: File | Blob, name = 'file') => {
    const fd = new FormData()
    fd.append('file', file, (file as File).name ?? name)
    return request<{ sha256: string; width?: number; height?: number; mime: string }>('POST', '/api/files', fd)
  },
}

// saveFile downloads a file the server makes (a report). Fetched rather than linked, so an error
// shows as a message instead of a broken page.
export async function saveFile(path: string, params?: Record<string, unknown>) {
  const res = await request<Response>('GET', withQuery(path, params), undefined, true)
  const blob = await res.blob()
  const cd = res.headers.get('Content-Disposition') ?? ''
  const link = document.createElement('a')
  link.href = URL.createObjectURL(blob)
  link.download = decodeURIComponent(cd.split("''")[1] ?? 'download')
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 30000)
}

export function withQuery(path: string, params?: Record<string, unknown>) {
  if (!params) return path
  const q = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === null || v === '') continue
    if (Array.isArray(v)) v.forEach((x) => q.append(k, String(x)))
    else q.set(k, String(v))
  }
  const s = q.toString()
  return s ? `${path}?${s}` : path
}

export function errMsg(e: unknown) {
  if (e instanceof ApiError) return tMsg(e.message)
  if (e instanceof Error) return e.message
  return String(e)
}

// uuid works on plain-HTTP intranet deployments too (crypto.randomUUID needs a secure context).
export function uuid(): string {
  if (typeof crypto.randomUUID === 'function') return crypto.randomUUID()
  const b = crypto.getRandomValues(new Uint8Array(16))
  b[6] = (b[6] & 0x0f) | 0x40
  b[8] = (b[8] & 0x3f) | 0x80
  const h = Array.from(b, (x) => x.toString(16).padStart(2, '0')).join('')
  return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`
}
