import axios, { type AxiosInstance } from 'axios'

// emobox panel backend client. In production the UI is served by the panel
// itself (same origin, port 9096); in `pnpm dev` the vite origin differs, so
// the panel base URL can be overridden with VITE_PANEL_BASE_URL.
export const PANEL_BASE_URL = import.meta.env.PROD
  ? ''
  : ((import.meta.env.VITE_PANEL_BASE_URL as string | undefined) ?? 'http://127.0.0.1:9096')

const PANEL_TOKEN_KEY = 'emobox/panel-token'

export const getPanelToken = () => localStorage.getItem(PANEL_TOKEN_KEY) ?? ''

export const setPanelToken = (token: string) => {
  localStorage.setItem(PANEL_TOKEN_KEY, token)
  panel.defaults.headers.common['X-Panel-Token'] = token
}

export const clearPanelToken = () => {
  localStorage.removeItem(PANEL_TOKEN_KEY)
  delete panel.defaults.headers.common['X-Panel-Token']
}

export const panel: AxiosInstance = axios.create({
  baseURL: PANEL_BASE_URL,
  timeout: 120000,
})

panel.interceptors.request.use((config) => {
  const token = getPanelToken()
  if (token) {
    config.headers['X-Panel-Token'] = token
  } else {
    delete config.headers['X-Panel-Token']
  }
  return config
})

export interface PanelState {
  ok: boolean
  version: string
  panel_version: string
  api_version: number
  features: string[]
  default_theme: string
  mode: string
  clash_api: string
  clash_secret: string
  config_path: string
  config_error: string
  service: Record<string, unknown>
  capture?: {
    mode?: string
    inbounds?: string[]
    tun?: boolean
    proxy_ports?: number[]
    ebpf?: Record<string, unknown>
  }
  [key: string]: unknown
}

export const fetchPanelState = () => panel.get<PanelState>('/api/state')

// Unauthenticated liveness probe; used to tell a same-origin panel apart from
// a plain clash setup without touching the token gate.
export const fetchPanelPing = () =>
  panel.get<{ ok: boolean; version?: string; auth_required?: boolean }>('/api/ping')

export const fetchLocalIP = () => panel.get<{ ok: boolean; ip: string }>('/api/local-ip')
export const fetchMemory = () =>
  panel.get<{ ok: boolean; app?: number; kernel?: number; total?: number }>('/api/memory')

export const fetchApps = () => panel.get<{ ok: boolean; apps: unknown[] }>('/api/apps')

export interface EbpfPolicy {
  ok: boolean
  present: boolean
  mode: string
  uids: number[]
}

export const fetchPolicy = () => panel.get<EbpfPolicy>('/api/ebpf/policy')

export const savePolicy = (mode: string, uids: number[]) =>
  panel.post('/api/ebpf/policy', { mode, uids })

export const probeEbpf = (payload: Record<string, unknown> = {}) =>
  panel.post('/api/ebpf/probe', payload)

export interface Subscription {
  id: string
  name: string
  url: string
  enabled: boolean
  node_count: number
  update_interval: number
  last_attempt: number
  last_update: number
  next_update: number
  userinfo: {
    upload?: number
    download?: number
    total?: number
    expire?: number
  }
}

export const fetchSubscriptions = () =>
  panel.get<{ ok: boolean; subscriptions: Subscription[] }>('/api/subscriptions')

export const addSubscription = (payload: { name: string; url: string; enabled?: boolean }) =>
  panel.post('/api/subscriptions', payload)

export const deleteSubscription = (id: string) => panel.delete(`/api/subscriptions/${id}`)

export const updateSubscription = (id: string) => panel.post(`/api/subscriptions/${id}/update`, {})

export const scheduleSubscription = (id: string, updateInterval: number, enabled?: boolean) =>
  panel.post(`/api/subscriptions/${id}/schedule`, {
    update_interval: updateInterval,
    ...(enabled === undefined ? {} : { enabled }),
  })

export const updateAllSubscriptions = () => panel.post('/api/subscriptions/update_all', {})

export const applySubscriptions = () => panel.post('/api/subscriptions/apply', {})

export interface PanelConfig {
  ok: boolean
  path: string
  text: string
  mtime: number
  backups: Array<Record<string, unknown>>
}

export const fetchConfig = () => panel.get<PanelConfig>('/api/config')

export const saveConfig = (text: string) => panel.post('/api/config', { text })

export const validateConfig = (text: string) => panel.post('/api/config/validate', { text })

export const backupConfig = () => panel.post('/api/config/backup', {})

export const restoreConfig = (payload: Record<string, unknown>) =>
  panel.post('/api/config/restore', payload)

export const controlService = (action: 'start' | 'stop' | 'restart' | 'reload') =>
  panel.post('/api/service', { action })

export const fetchHistory = (params: { range?: string; bucket?: string } = {}) =>
  panel.get('/api/history', { params })

export const fetchDns = () => panel.get('/api/dns')

export interface DnsProbeResult {
  tag: string
  type: string
  server: string
  ok: boolean
  elapsed_ms: number
  error?: string
}

export interface DnsQueryEntry {
  at: number
  domain: string
  type: string
  client: string
  upstream: string
  status: string
  elapsed_ms: number
}

export const probeDns = (force = false) =>
  panel.get<{ ok: boolean; servers: DnsProbeResult[]; note?: string; message?: string }>('/api/dns/probe', {
    params: force ? { force: 1 } : undefined,
  })

export const fetchDnsQueries = (params: { minutes?: number; limit?: number } = {}) =>
  panel.get<{ ok: boolean; entries: DnsQueryEntry[]; note?: string; source?: string; message?: string }>(
    '/api/dns/queries',
    { params },
  )

export interface PanelJournalEntry {
  t: number
  kind: string
  severity: 'info' | 'warn' | 'error' | string
  category: 'operation' | 'event' | string
  source: string
  title: string
  detail?: string
  ok: boolean
}

export const fetchJournal = (
  params: { limit?: number; category?: string; severity?: string } = {},
) => panel.get<{ ok: boolean; entries: PanelJournalEntry[] }>('/api/journal', { params })

export interface PanelNodeRecord {
  tag: string
  type: string
  server: string
  server_port: number
  origin: 'manual' | 'managed' | string
}

export const fetchNodes = () => panel.get<{ ok: boolean; nodes: PanelNodeRecord[] }>('/api/nodes')
export const fetchNode = (tag: string) =>
  panel.get<{ ok: boolean; node: Record<string, unknown> }>('/api/nodes/' + encodeURIComponent(tag))

export interface PanelSettings {
  ok: boolean
  mixed_present: boolean
  mixed_port: number
  ebpf_present: boolean
  ebpf: {
    dns_mode: string
    data_plane: string
    ipv6: boolean
    bypass_private_address: boolean
  }
  block_quic: boolean
}

export const fetchPanelSettings = () => panel.get<PanelSettings>('/api/panel-settings')

export const savePanelSettings = (payload: {
  mixed_port?: number
  ebpf?: Record<string, unknown>
  block_quic?: boolean
}) => panel.post('/api/panel-settings', payload)

export interface RouteTestStep {
  title: string
  badge: string
  detail: string
  outbound?: string
  server?: string
}

export interface RouteTestResult {
  ok: boolean
  steps: RouteTestStep[]
  outbound: string
  chain?: string[]
  real?: {
    ok: boolean
    status?: number
    duration_ms?: number
    message?: string
    chains?: string[]
    rule?: string
    rule_payload?: string
  }
}

export const routeTest = (host: string) => panel.post<RouteTestResult>('/api/route-test', { host })

export interface PanelNode {
  tag?: string
  name?: string
  type?: string
  [key: string]: unknown
}

export const fetchSubNodes = (id: string) =>
  panel.get<{ ok: boolean; nodes: PanelNode[] }>(`/api/subscriptions/${id}/nodes`)

export const assertPanelSuccess = <T>(response: { data: T }) => {
  const data = response.data as T & { ok?: boolean; message?: string; error?: string }
  if (data && typeof data === 'object' && data.ok === false) {
    throw new Error(data.message || data.error || '面板操作失败')
  }
  return response
}

export const panelErrorMessage = (err: unknown) => {
  const responseData = (err as { response?: { data?: { message?: string; error?: string } } })?.response?.data
  const message = responseData?.message ?? responseData?.error
  return String(message ?? err)
}
