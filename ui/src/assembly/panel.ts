import {
  clearPanelToken,
  fetchPanelState,
  getPanelToken,
  setPanelToken,
  type PanelState,
} from '@/api/panel'
import { addBackend, backendList, setActiveBackend } from '@/store/setup'
import { autoTheme, darkTheme, defaultTheme } from '@/store/settings'
import type { Backend } from '@/types'
import { ref } from 'vue'

// Panel session assembly: the backend serves this UI on the same origin, so the
// only credential the user needs is the panel token (file token, 0600). Once a
// token verifies, /api/state doubles as the bootstrap document: it carries the
// clash_api endpoint + secret so the clash pages connect without manual setup.
export const panelGateVisible = ref(!getPanelToken())
export const panelState = ref<PanelState | null>(null)

// Dark palettes from the upstream theme list; anything else lands on the
// light-mode slot. Advisory only: a user-picked theme always wins because we
// skip application unless the settings are still pristine.
const KNOWN_DARK_THEMES = ['dracula', 'night', 'abyss', 'forest', 'dim', 'dark', 'dark-neutral']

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
  if (backendList.value.length > 0) return
  try {
    const url = new URL(state.clash_api)
    const backend: Omit<Backend, 'uuid'> = {
      type: 'clash',
      protocol: url.protocol.replace(':', ''),
      host: url.hostname,
      port: url.port || '9090',
      secondaryPath: '',
      password: state.clash_secret || '',
      label: 'emobox',
    }
    setActiveBackend(addBackend(backend))
  } catch {
    // Malformed clash_api in panel.json: leave backend setup to the user.
  }
}

const consumePanelState = (state: PanelState) => {
  panelState.value = state
  panelGateVisible.value = false
  seedClashBackend(state)
  applyAdvisoryTheme(state.default_theme)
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
    throw err
  }
}

export const bootstrapPanelSession = async () => {
  if (!getPanelToken()) {
    panelGateVisible.value = true
    return
  }
  try {
    const { data } = await fetchPanelState()
    consumePanelState(data)
  } catch {
    // Expired/rotated token or backend down: show the gate again.
    clearPanelToken()
    panelGateVisible.value = true
  }
}
