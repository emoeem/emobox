import {
  clearPanelToken,
  fetchPanelPing,
  fetchPanelState,
  getPanelToken,
  panel,
  setPanelToken,
  type PanelState,
} from '@/api/panel'
import { autoTheme, darkTheme, defaultTheme } from '@/store/settings'
import { activeUuid, addBackend, backendList, setActiveBackend, updateBackend } from '@/store/setup'
import type { Backend } from '@/types'
import { ref } from 'vue'

// Panel session assembly: the backend serves this UI on the same origin, so the
// only credential the user needs is the panel token (file token, 0600). Once a
// token verifies, /api/state doubles as the bootstrap document: it carries the
// clash_api endpoint + secret so the clash pages connect without manual setup.
export const panelGateVisible = ref(false)
// Keep dashboard/backend requests paused until the panel token and authoritative
// backend settings have been loaded. This prevents stale localStorage credentials
// from triggering a Clash 401 modal during application startup.
export const panelSessionReady = ref(false)
// True only for a same-origin panel that requires a token: the RouterView stays
// deferred while the gate is up. Any other deployment (standalone clash, mock or
// test harness) renders immediately.
export const panelGateRequired = ref(false)
export const panelState = ref<PanelState | null>(null)

// Dark palettes from the upstream theme list; anything else lands on the
// light-mode slot. Advisory only: a user-picked theme always wins because we
// skip application unless the settings are still pristine.
const KNOWN_DARK_THEMES = [
  'dracula',
  'night',
  'abyss',
  'forest',
  'dim',
  'dark',
  'dark-neutral',
  'catppuccin-mocha',
]

const applyAdvisoryTheme = (name: string) => {
  if (!name) return
  const pristine = defaultTheme.value === 'light' && darkTheme.value === 'dark' && autoTheme.value
  if (!pristine) return
  if (KNOWN_DARK_THEMES.includes(name)) {
    darkTheme.value = name
  } else {
    defaultTheme.value = name
  }
}

const seedClashBackend = (state: PanelState) => {
  try {
    const url = new URL(state.clash_api)
    if (url.protocol !== 'http:' && url.protocol !== 'https:') return

    const backend: Omit<Backend, 'uuid'> = {
      type: 'clash',
      protocol: url.protocol.slice(0, -1),
      host: url.hostname,
      port: url.port || (url.protocol === 'https:' ? '443' : '80'),
      secondaryPath: url.pathname === '/' ? '' : url.pathname.replace(/\/$/, ''),
      password: state.clash_secret || '',
      label: 'emobox',
    }

    const normalizeHost = (host: string) => host.replace(/^\[|\]$/g, '').toLowerCase()
    const existing = backendList.value.find(
      (item) =>
        item.type === 'clash' &&
        item.protocol.toLowerCase() === backend.protocol &&
        normalizeHost(item.host) === normalizeHost(backend.host) &&
        String(item.port) === backend.port &&
        (item.secondaryPath || '').replace(/\/$/, '') === backend.secondaryPath,
    )

    if (existing) {
      // The panel state is authoritative for its own endpoint. Preserve UUID,
      // user label and unrelated backend options while refreshing credentials.
      updateBackend(existing.uuid, {
        ...existing,
        password: backend.password,
        label: existing.label || 'emobox',
      })
      if (!activeUuid.value || activeUuid.value === existing.uuid) {
        setActiveBackend(existing.uuid)
      }
      return
    }

    // Add the panel endpoint without stealing an explicitly selected, unrelated
    // backend. addBackend selects new entries, so restore the previous selection.
    const previousActive = activeUuid.value
    const created = addBackend(backend)
    if (previousActive) setActiveBackend(previousActive)
    else setActiveBackend(created)
  } catch {
    // Malformed clash_api in panel.json: leave backend setup to the user.
  }
}

const consumePanelState = (state: PanelState) => {
  panelState.value = state
  panelGateVisible.value = false
  panelGateRequired.value = false
  seedClashBackend(state)
  applyAdvisoryTheme(state.default_theme)
  panelSessionReady.value = true
}

export const verifyPanelToken = async (token: string): Promise<PanelState> => {
  setPanelToken(token.trim())
  try {
    const { data } = await fetchPanelState()
    consumePanelState(data)
    return data
  } catch (err) {
    clearPanelToken()
    panelGateVisible.value = true
    panelSessionReady.value = false
    throw err
  }
}

export const bootstrapPanelSession = async () => {
  // Same-origin panel detection: /api/ping is unauthenticated. A plain clash
  // setup (standalone deployment, mock/test harness) answers 404 here and must
  // never be masked by the token gate; the panel answers {ok, auth_required}.
  let panelPresence = false
  let authRequired = false
  try {
    const { data } = await fetchPanelPing()
    panelPresence = data?.ok === true
    authRequired = data?.auth_required === true
  } catch {
    panelPresence = false
  }
  if (!panelPresence) {
    panelGateRequired.value = false
    panelSessionReady.value = false
    return
  }
  const token = getPanelToken()
  if (!token) {
    panelGateRequired.value = authRequired
    if (authRequired) panelGateVisible.value = true
    panelSessionReady.value = false
    return
  }
  try {
    const { data } = await fetchPanelState()
    consumePanelState(data)
  } catch {
    // Expired/rotated token or backend down: show the gate again.
    clearPanelToken()
    panelGateRequired.value = authRequired
    panelGateVisible.value = authRequired
    panelSessionReady.value = false
  }
}

// Panel API 401 anywhere in the app (panel pages probing /api in a tokenless
// environment) opens the gate instead of leaving the page broken.
panel.interceptors.response.use(undefined, (error) => {
  if (error?.response?.status === 401) panelGateVisible.value = true
  return Promise.reject(error)
})
