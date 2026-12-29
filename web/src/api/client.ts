import { t } from '../i18n'
export interface BootConfig {
  version: string
  csrf: string
  user: string
  port: number
}

export function boot(): BootConfig {
  const data = JSON.parse(document.getElementById('deck-bootstrap')?.textContent || '{}')
  return {
    version: data.version ?? 'dev',
    csrf: data.csrfToken ?? '',
    user: data.user ?? '',
    port: data.port ?? 48879,
  }
}

// Server errors arrive as {"error": "English"}, sometimes followed by ": detail".
export function errorText(body: string): string {
  let message = body.trim()
  try {
    message = JSON.parse(body).error ?? message
  } catch {
    // plain-text error
  }
  const [first, ...detail] = message.split(': ')
  const whole = t(message)
  return whole !== message || !detail.length ? whole : [t(first), ...detail].join(': ')
}

async function request<T>(
  method: string,
  path: string,
  body?: unknown,
): Promise<T> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  const csrf = boot().csrf
  if (csrf) headers['X-IPTVTunerr-CSRF'] = csrf

  const res = await fetch(path, {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })
  if (!res.ok) {
    const text = await res.text().catch(() => res.statusText)
    throw new Error(`${errorText(text)} (${method} ${path}: ${res.status})`)
  }
  if (res.status === 204) return undefined as T
  return res.json() as Promise<T>
}

export const api = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body),
  patch: <T>(path: string, body?: unknown) => request<T>('PATCH', path, body),
  del: <T>(path: string) => request<T>('DELETE', path),
}
