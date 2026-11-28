<template>
  <div class="panel-page">
    <header class="panel-page-header">
      <div>
        <h1>{{ t('panel-policy') }}</h1>
        <p class="panel-page-subtitle">按应用 UID 控制流量是否经过 emobox 的 eBPF 策略</p>
      </div>
      <span class="badge badge-ghost">{{ apps.length }} 个应用</span>
    </header>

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
        {{ t('panelPolicyCurrent') }}: {{ t(`panelPolicyMode_${mode}`) }} · {{ uids.length }} uid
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
      <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
        <div>
          <h2 class="font-medium">{{ t('panelPolicyApps') }}</h2>
          <p class="panel-page-subtitle">搜索应用名称、UID 或可执行文件；勾选后统一保存</p>
        </div>
        <button
          class="btn btn-xs"
          :disabled="busy"
          @click="probe"
        >
          {{ t('panelPolicyProbe') }}
        </button>
      </div>
      <div class="mb-3 flex flex-wrap gap-2">
        <input
          v-model="search"
          class="input input-bordered input-sm min-w-48 flex-1"
          placeholder="搜索应用、UID 或进程名"
        />
        <button
          class="btn btn-xs"
          :disabled="busy || mode === 'off' || filteredApps.length === 0"
          @click="selectVisible"
        >
          全选当前结果
        </button>
        <button
          class="btn btn-xs btn-ghost"
          :disabled="busy"
          @click="selected = new Set()"
        >
          清空选择
        </button>
      </div>
      <pre
        v-if="probeOutput"
        class="panel-code mb-3 max-h-40 overflow-auto whitespace-pre-wrap"
        >{{ probeOutput }}</pre>
      <div
        v-if="loading"
        class="flex justify-center py-6"
      >
        <span class="loading loading-spinner" />
      </div>
      <p
        v-else-if="filteredApps.length === 0"
        class="text-base-content/50 py-6 text-center text-sm"
      >
        {{ t('panelPolicyNoApps') }}
      </p>
      <ul
        v-else
        class="divide-base-200 divide-y"
      >
        <li
          v-for="app in filteredApps"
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
import { assertPanelSuccess, fetchApps, fetchPolicy, panelErrorMessage, probeEbpf, savePolicy } from '@/api/panel'
import { showNotification } from '@/helper/notification'
import { useI18n } from 'vue-i18n'
import { computed, onMounted, ref } from 'vue'

const { t } = useI18n()
const mode = ref('off')
const uids = ref<number[]>([])
const present = ref(false)
const apps = ref<
  Array<{ uid: number; label: string; execs?: string[]; pids?: number[]; icon?: string }>
>([])
const selected = ref(new Set<number>())
const search = ref('')
const filteredApps = computed(() => {
  const query = search.value.trim().toLocaleLowerCase()
  if (!query) return apps.value
  return apps.value.filter((app) =>
    [app.label, String(app.uid), ...(app.execs ?? [])]
      .join(' ')
      .toLocaleLowerCase()
      .includes(query),
  )
})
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

const selectVisible = () => {
  selected.value = new Set([...selected.value, ...filteredApps.value.map((app) => app.uid)])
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
    assertPanelSuccess(await savePolicy(payload.mode, payload.uids))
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
    const response = await probeEbpf()
    assertPanelSuccess(response)
    probeOutput.value = JSON.stringify(response.data, null, 2)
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
