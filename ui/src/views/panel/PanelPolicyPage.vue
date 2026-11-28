<template>
  <div class="p-4">
    <h1 class="mb-4 text-xl font-medium">{{ t('panel-policy') }}</h1>

    <div class="card bg-base-100 border-base-300 mb-4 border p-4">
      <p class="text-base-content/60 mb-2 text-sm">{{ t('panelPolicyModeHint') }}</p>
      <div class="mb-2 flex flex-wrap gap-2">
        <button
          v-for="m in ['off', 'blacklist', 'whitelist']"
          :key="m"
          class="btn btn-sm"
          :class="mode === m ? 'btn-primary' : 'btn-ghost'"
          :disabled="busy"
          @click="mode = m"
        >
          {{ t(`panelPolicyMode_${m}`) }}
        </button>
      </div>
      <p
        v-if="present"
        class="text-base-content/60 text-xs"
      >
        {{ t('panelPolicyCurrent') }}:
        {{ t(`panelPolicyMode_${mode}`) }} · {{ uids.length }} uid
      </p>
      <p
        v-else
        class="text-base-content/40 text-xs"
      >
        {{ t('panelPolicyNoInbound') }}
      </p>
      <button
        class="btn btn-primary btn-sm mt-3"
        :disabled="busy || mode === 'off'"
        @click="save"
      >
        {{ t('panelPolicySave') }}
      </button>
    </div>

    <div class="card bg-base-100 border-base-300 mb-4 border p-4">
      <div class="mb-2 flex items-center justify-between">
        <h2 class="font-medium">{{ t('panelPolicyApps') }}</h2>
        <button
          class="btn btn-xs"
          :disabled="busy"
          @click="probe"
        >
          {{ t('panelPolicyProbe') }}
        </button>
      </div>
      <pre
        v-if="probeOutput"
        class="bg-base-200 scrollbar-hidden max-h-40 overflow-auto rounded p-2 font-mono text-xs"
      >{{ probeOutput }}</pre>
      <div
        v-if="loading"
        class="flex justify-center py-6"
      >
        <span class="loading loading-spinner" />
      </div>
      <p
        v-else-if="apps.length === 0"
        class="text-base-content/50 py-6 text-center text-sm"
      >
        {{ t('panelPolicyNoApps') }}
      </p>
      <ul
        v-else
        class="divide-base-200 divide-y"
      >
        <li
          v-for="app in apps"
          :key="app.uid"
          class="flex items-center gap-3 py-2"
        >
          <input
            type="checkbox"
            class="checkbox checkbox-sm"
            :checked="selected.has(app.uid)"
            :disabled="mode === 'off'"
            @change="toggle(app.uid)"
          />
          <div class="min-w-0 flex-1">
            <p class="truncate text-sm">{{ app.label }}</p>
            <p class="text-base-content/50 truncate font-mono text-xs">
              uid={{ app.uid }} · {{ (app.execs ?? []).join(', ') }}
            </p>
          </div>
          <span class="badge badge-ghost badge-sm">{{ (app.pids ?? []).length }} pid</span>
        </li>
      </ul>
    </div>
  </div>
</template>

<script setup lang="ts">
import { fetchApps, fetchPolicy, panelErrorMessage, probeEbpf, savePolicy } from '@/api/panel'
import { showNotification } from '@/helper/notification'
import { useI18n } from 'vue-i18n'
import { onMounted, ref } from 'vue'

const { t } = useI18n()
const mode = ref('off')
const uids = ref<number[]>([])
const present = ref(false)
const apps = ref<
  Array<{ uid: number; label: string; execs?: string[]; pids?: number[]; icon?: string }>
>([])
const selected = ref(new Set<number>())
const loading = ref(true)
const busy = ref(false)
const probeOutput = ref('')

const loadPolicy = async () => {
  const { data } = await fetchPolicy()
  mode.value = data.mode === 'none' ? 'off' : data.mode
  uids.value = data.uids ?? []
  present.value = !!data.present
  selected.value = new Set(uids.value)
}

const loadApps = async () => {
  const { data } = await fetchApps()
  apps.value = (data.apps ?? []) as typeof apps.value
}

const toggle = (uid: number) => {
  const next = new Set(selected.value)
  if (next.has(uid)) {
    next.delete(uid)
  } else {
    next.add(uid)
  }
  selected.value = next
}

const save = async () => {
  busy.value = true
  try {
    const payload =
      mode.value === 'off'
        ? { mode: 'off', uids: [] }
        : { mode: mode.value, uids: [...selected.value].sort((a, b) => a - b) }
    await savePolicy(payload.mode, payload.uids)
    showNotification({ content: t('panelPolicySaved'), type: 'alert-success' })
    await loadPolicy()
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

const probe = async () => {
  busy.value = true
  try {
    const { data } = await probeEbpf()
    probeOutput.value = JSON.stringify(data, null, 2)
  } catch (err: unknown) {
    probeOutput.value = `${t('panelActionFailed')}: ${panelErrorMessage(err)}`
  } finally {
    busy.value = false
  }
}

onMounted(async () => {
  try {
    await Promise.all([loadPolicy(), loadApps()])
  } finally {
    loading.value = false
  }
})
</script>
