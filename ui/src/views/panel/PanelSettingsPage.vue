<template>
  <div class="panel-page">
    <div class="card mb-4 p-4">
      <h2>{{ t('panelBackendVersions') }}</h2>
      <div class="text-base-content/60 mt-2 grid grid-cols-1 gap-1 text-sm sm:grid-cols-2">
        <span>emobox: {{ panelState?.panel_version || '-' }}</span>
        <span>sing-box: {{ panelState?.version || '-' }}</span>
        <span
          >{{ t('panelDnsFinal') }}/{{ t('panelBackendMode') }}: {{ panelState?.mode || '-' }}</span
        >
        <span
          >{{ t('panelBackendCapture') }}:
          {{ (panelState?.capture?.inbounds ?? []).join(', ') || '-' }}</span
        >
      </div>
    </div>

    <div
      v-if="loading"
      class="flex justify-center py-10"
    >
      <span class="loading loading-spinner" />
    </div>
    <template v-else>
      <p class="settings-section-label">{{ t('panelBackendMixed') }}</p>
      <div class="settings-grid mb-4">
        <label class="setting-item cursor-pointer">
          <div class="setting-item-label">mixed-in · {{ t('panelBackendMixedPort') }}</div>
          <input
            v-model.number="mixedPort"
            type="number"
            class="input input-bordered input-sm w-36 font-mono"
            :disabled="!settings?.mixed_present"
          />
        </label>
      </div>

      <p class="settings-section-label">{{ t('panelBackendEbpf') }}</p>
      <div
        v-if="!settings?.ebpf_present"
        class="card mb-4 p-4"
      >
        <span class="text-base-content/50 text-sm">{{ t('panelPolicyNoInbound') }}</span>
      </div>
      <div
        v-else
        class="settings-grid mb-4"
      >
        <label class="setting-item cursor-pointer">
          <div class="setting-item-label">
            {{ t('panelBackendDnsMode') }}
            <span class="setting-item-summary">dns_mode</span>
          </div>
          <select
            v-model="dnsMode"
            class="select select-bordered select-sm w-44"
          >
            <option value="hijack">hijack</option>
            <option value="respect_policy">respect_policy</option>
            <option value="off">off</option>
          </select>
        </label>
        <label class="setting-item cursor-pointer">
          <div class="setting-item-label">
            {{ t('panelBackendDataPlane') }}
            <span class="setting-item-summary">data_plane</span>
          </div>
          <select
            v-model="dataPlane"
            class="select select-bordered select-sm w-44"
          >
            <option value="cgroup">cgroup</option>
            <option value="socket_assign">socket_assign</option>
          </select>
        </label>
        <label class="setting-item cursor-pointer">
          <div class="setting-item-label">IPv6</div>
          <input
            v-model="ipv6"
            type="checkbox"
            class="toggle toggle-sm"
          />
        </label>
        <label class="setting-item cursor-pointer">
          <div class="setting-item-label">{{ t('panelBackendBypassPrivate') }}</div>
          <input
            v-model="bypassPrivate"
            type="checkbox"
            class="toggle toggle-sm"
          />
        </label>
      </div>

      <p class="settings-section-label">QUIC</p>
      <div class="settings-grid mb-4">
        <label class="setting-item cursor-pointer">
          <div class="setting-item-label">
            {{ t('panelBackendBlockQuic') }}
            <span class="setting-item-summary">{{ t('panelBackendBlockQuicHint') }}</span>
          </div>
          <input
            v-model="blockQuic"
            type="checkbox"
            class="toggle toggle-sm"
          />
        </label>
      </div>

      <div class="flex items-center gap-3">
        <button
          class="btn btn-primary btn-sm"
          :disabled="busy"
          @click="apply"
        >
          <span
            v-if="busy"
            class="loading loading-spinner loading-xs"
          />
          {{ t('panelServiceSaveApply') }}
        </button>
        <p
          v-if="applyMessage"
          class="text-base-content/60 text-xs"
        >
          {{ applyMessage }}
        </p>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { assertPanelSuccess, fetchPanelSettings, savePanelSettings, type PanelSettings } from '@/api/panel'
import { panelErrorMessage } from '@/api/panel'
import { panelState } from '@/assembly/panel'
import { showNotification } from '@/helper/notification'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const settings = ref<PanelSettings | null>(null)
const loading = ref(true)
const busy = ref(false)
const applyMessage = ref('')

const mixedPort = ref(0)
const dnsMode = ref('hijack')
const dataPlane = ref('cgroup')
const ipv6 = ref(true)
const bypassPrivate = ref(true)
const blockQuic = ref(false)

const ebpfChanged = computed(
  () =>
    settings.value != null &&
    (dnsMode.value !== settings.value.ebpf.dns_mode ||
      dataPlane.value !== settings.value.ebpf.data_plane ||
      ipv6.value !== settings.value.ebpf.ipv6 ||
      bypassPrivate.value !== settings.value.ebpf.bypass_private_address),
)

const reload = async () => {
  loading.value = true
  try {
    const { data } = await fetchPanelSettings()
    settings.value = data
    mixedPort.value = data.mixed_port
    dnsMode.value = data.ebpf.dns_mode || 'hijack'
    dataPlane.value = data.ebpf.data_plane || 'cgroup'
    ipv6.value = data.ebpf.ipv6
    bypassPrivate.value = data.ebpf.bypass_private_address
    blockQuic.value = data.block_quic
  } finally {
    loading.value = false
  }
}

const apply = async () => {
  busy.value = true
  applyMessage.value = ''
  try {
    const payload: {
      mixed_port?: number
      ebpf?: Record<string, unknown>
      block_quic?: boolean
    } = {}
    if (settings.value?.mixed_present && mixedPort.value !== settings.value.mixed_port) {
      payload.mixed_port = mixedPort.value
    }
    if (settings.value?.ebpf_present && ebpfChanged.value) {
      payload.ebpf = {
        dns_mode: dnsMode.value,
        data_plane: dataPlane.value,
        ipv6: ipv6.value,
        bypass_private_address: bypassPrivate.value,
      }
    }
    if (settings.value && blockQuic.value !== settings.value.block_quic) {
      payload.block_quic = blockQuic.value
    }
    const response = await savePanelSettings(payload)
    assertPanelSuccess(response)
    const { data: result } = response
    showNotification({ content: t('panelServiceApplied'), type: 'alert-success' })
    applyMessage.value = String(result.message ?? '')
    await reload()
  } catch (err: unknown) {
    showNotification({
      content: `${t('panelActionFailed')}: ${panelErrorMessage(err)}`,
      type: 'alert-error',
      timeout: 6000,
    })
  } finally {
    busy.value = false
  }
}

onMounted(reload)
</script>
