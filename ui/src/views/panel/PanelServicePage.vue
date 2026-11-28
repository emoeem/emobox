<template>
  <div class="p-4">
    <h1 class="mb-4 text-xl font-medium">{{ t('panel-service') }}</h1>

    <div class="card bg-base-100 border-base-300 mb-4 border p-4">
      <div class="flex flex-wrap items-center gap-2">
        <span
          class="badge"
          :class="serviceActive ? 'badge-success' : 'badge-error'"
        >
          {{ serviceActive ? t('panelServiceActive') : t('panelServiceInactive') }}
        </span>
        <button
          v-for="action in ['start', 'stop', 'restart', 'reload']"
          :key="action"
          class="btn btn-xs"
          :disabled="busy"
          @click="control(action as 'start' | 'stop' | 'restart' | 'reload')"
        >
          {{ t(`panelService_${action}`) }}
        </button>
      </div>
      <p
        v-if="serviceError"
        class="text-error mt-2 text-xs"
      >
        {{ serviceError }}
      </p>
    </div>

    <div class="card bg-base-100 border-base-300 mb-4 border p-4">
      <div class="mb-2 flex items-center justify-between">
        <h2 class="font-medium">{{ t('panelServiceConfig') }}</h2>
        <div class="flex gap-1">
          <button
            class="btn btn-xs"
            :disabled="busy"
            @click="validate"
          >
            {{ t('panelServiceValidate') }}
          </button>
          <button
            class="btn btn-xs"
            :disabled="busy"
            @click="backup"
          >
            {{ t('panelServiceBackup') }}
          </button>
          <button
            class="btn btn-xs btn-primary"
            :disabled="busy"
            @click="save"
          >
            {{ t('panelServiceSaveApply') }}
          </button>
        </div>
      </div>
      <textarea
        v-model="configText"
        class="textarea textarea-bordered w-full font-mono text-xs"
        rows="14"
        spellcheck="false"
      />
      <p
        v-if="validateResult"
        class="mt-2 text-xs"
        :class="validateOk ? 'text-success' : 'text-error'"
      >
        {{ validateResult }}
      </p>
    </div>

    <div class="card bg-base-100 border-base-300 mb-4 border p-4">
      <h2 class="mb-2 font-medium">{{ t('panelServiceBackups') }}</h2>
      <p
        v-if="backups.length === 0"
        class="text-base-content/50 text-sm"
      >
        {{ t('panelServiceNoBackups') }}
      </p>
      <ul
        v-else
        class="divide-base-200 divide-y"
      >
        <li
          v-for="backup in backups"
          :key="String(backup.name)"
          class="flex items-center justify-between py-2"
        >
          <span class="truncate font-mono text-xs">{{ backup.name }}</span>
          <button
            class="btn btn-xs btn-warning btn-outline"
            :disabled="busy"
            @click="restore(String(backup.name))"
          >
            {{ t('panelServiceRestore') }}
          </button>
        </li>
      </ul>
    </div>

    <div class="card bg-base-100 border-base-300 border p-4">
      <h2 class="mb-2 font-medium">{{ t('panelServiceJournal') }}</h2>
      <div class="scrollbar-hidden max-h-80 overflow-auto">
        <p
          v-for="(entry, index) in journal"
          :key="index"
          class="border-base-200 border-b py-1 font-mono text-xs whitespace-pre-wrap"
        >
          {{ entry }}
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { backupConfig, controlService, fetchConfig, fetchJournal, panelErrorMessage, restoreConfig, saveConfig, validateConfig } from '@/api/panel'
import { showNotification } from '@/helper/notification'
import { fetchPanelState } from '@/api/panel'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const busy = ref(false)
const configText = ref('')
const backups = ref<Array<Record<string, unknown>>>([])
const journal = ref<string[]>([])
const validateResult = ref('')
const validateOk = ref(false)
const serviceState = ref<Record<string, unknown>>({})

const serviceActive = computed(() => !!serviceState.value['active'])
const serviceError = computed(() => String(serviceState.value['error'] ?? ''))

const reloadConfig = async () => {
  const { data } = await fetchConfig()
  configText.value = data.text ?? ''
  backups.value = data.backups ?? []
}

const reloadJournal = async () => {
  const { data } = await fetchJournal({ limit: 50 })
  journal.value = (data.entries ?? []).map(
    (entry: Record<string, unknown>) => `${entry.time ?? ''} ${entry.message ?? ''}`.trim(),
  )
}

const reloadService = async () => {
  const { data } = await fetchPanelState()
  serviceState.value = data.service ?? {}
}

const guard = async (action: () => Promise<unknown>, successText: string) => {
  busy.value = true
  try {
    await action()
    showNotification({ content: successText, type: 'alert-success' })
    await Promise.all([reloadConfig(), reloadJournal(), reloadService()])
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

const control = (action: 'start' | 'stop' | 'restart' | 'reload') =>
  guard(() => controlService(action), t('panelServiceControlled'))

const validate = async () => {
  busy.value = true
  try {
    const { data } = await validateConfig(configText.value)
    validateOk.value = !!data.ok
    validateResult.value = data.ok ? t('panelServiceValidateOk') : String(data.message ?? '')
  } catch (err: unknown) {
    validateOk.value = false
    validateResult.value = panelErrorMessage(err)
  } finally {
    busy.value = false
  }
}

const backup = () => guard(() => backupConfig(), t('panelServiceBackedUp'))

const save = () => guard(() => saveConfig(configText.value), t('panelServiceApplied'))

const restore = (name: string) => guard(() => restoreConfig({ name }), t('panelServiceRestored'))

onMounted(async () => {
  try {
    await Promise.all([reloadConfig(), reloadJournal(), reloadService()])
  } finally {
    busy.value = false
  }
})
</script>
