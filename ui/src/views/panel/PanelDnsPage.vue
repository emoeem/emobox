<template>
  <div class="p-4">
    <h1 class="mb-4 text-xl font-medium">{{ t('panel-dns') }}</h1>

    <div
      v-if="loading"
      class="flex justify-center py-16"
    >
      <span class="loading loading-spinner" />
    </div>
    <template v-else>
      <div class="card bg-base-100 border-base-300 mb-4 border p-4">
        <h2 class="mb-2 font-medium">{{ t('panelDnsServers') }}</h2>
        <p class="text-base-content/60 text-xs">{{ t('panelDnsFinal') }}: {{ final || '-' }}</p>
        <ul class="mt-2 flex flex-col gap-1">
          <li
            v-for="(server, index) in servers"
            :key="index"
            class="bg-base-200 rounded p-2 font-mono text-xs"
          >
            {{ JSON.stringify(server) }}
          </li>
        </ul>
      </div>

      <div class="card bg-base-100 border-base-300 border p-4">
        <h2 class="mb-2 font-medium">{{ t('panelDnsRules') }}</h2>
        <p
          v-if="rules.length === 0"
          class="text-base-content/50 text-sm"
        >
          {{ t('panelDnsNoRules') }}
        </p>
        <ul class="flex flex-col gap-1">
          <li
            v-for="(rule, index) in rules"
            :key="index"
            class="bg-base-200 rounded p-2 font-mono text-xs break-all"
          >
            {{ JSON.stringify(rule) }}
          </li>
        </ul>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { fetchDns } from '@/api/panel'
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const loading = ref(true)
const servers = ref<unknown[]>([])
const rules = ref<unknown[]>([])
const final = ref('')

onMounted(async () => {
  try {
    const { data } = await fetchDns()
    servers.value = (data.servers ?? []) as unknown[]
    rules.value = (data.rules ?? []) as unknown[]
    final.value = String(data.final ?? '')
  } finally {
    loading.value = false
  }
})
</script>
