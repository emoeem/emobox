<template>
  <div
    v-if="panelGateVisible"
    class="fixed inset-0 z-[100] grid place-items-center bg-base-300/80 backdrop-blur-sm"
  >
    <form
      class="bg-base-100 border-base-300 w-90 max-w-[90vw] rounded-box border p-6 shadow-xl"
      @submit.prevent="submit"
    >
      <h2 class="text-lg font-medium">{{ t('panelGateTitle') }}</h2>
      <p class="text-base-content/60 mt-2 text-sm">{{ t('panelGateHint') }}</p>
      <code
        class="bg-base-200 text-base-content/70 mt-3 block truncate rounded px-2 py-1 font-mono text-xs"
      >
        sudo cat /var/lib/emobox/token
      </code>
      <input
        v-model="tokenInput"
        type="password"
        class="input input-bordered mt-4 w-full font-mono"
        :placeholder="t('panelTokenPlaceholder')"
        autofocus
        @paste="onPaste"
      />
      <p
        v-if="errorText"
        class="text-error mt-2 text-sm"
      >
        {{ errorText }}
      </p>
      <button
        type="submit"
        class="btn btn-primary mt-4 w-full"
        :disabled="!tokenInput.trim() || busy"
      >
        <span
          v-if="busy"
          class="loading loading-spinner loading-sm"
        />
        {{ t('panelGateUnlock') }}
      </button>
    </form>
  </div>
</template>

<script setup lang="ts">
import { panelGateVisible, verifyPanelToken } from '@/assembly/panel'
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const tokenInput = ref('')
const busy = ref(false)
const errorText = ref('')

// Pasting a token usually brings a trailing newline from `cat`.
const onPaste = () => {
  requestAnimationFrame(() => {
    tokenInput.value = tokenInput.value.trim()
  })
}

const submit = async () => {
  busy.value = true
  errorText.value = ''
  try {
    await verifyPanelToken(tokenInput.value)
    tokenInput.value = ''
  } catch (err: unknown) {
    const status = (err as { response?: { status?: number } })?.response?.status
    errorText.value = status === 401 ? t('panelGateRejected') : t('panelGateUnreachable')
  } finally {
    busy.value = false
  }
}
</script>
