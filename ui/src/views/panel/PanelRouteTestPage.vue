<template>
  <div class="panel-page">
    <div class="mb-4">
      <h1>路由诊断</h1>
      <p class="panel-page-subtitle">同时查看规则模拟结果与真实网络请求链路</p>
    </div>
    <form
      class="mb-4 flex flex-col gap-2 sm:flex-row"
      @submit.prevent="run"
    >
      <input
        v-model="host"
        class="input input-bordered input-sm flex-1 font-mono"
        :placeholder="t('panelRouteTestPlaceholder')"
      />
      <button
        type="submit"
        class="btn btn-primary btn-sm"
        :disabled="!host.trim() || busy"
      >
        <span
          v-if="busy"
          class="loading loading-spinner loading-xs"
        />
        {{ t('panelRouteTestRun') }}
      </button>
    </form>

    <div
      v-if="result"
      class="grid grid-cols-1 gap-4 lg:grid-cols-2"
    >
      <div class="card p-4">
        <h2 class="mb-3 font-medium">{{ t('panelRouteTestSimulated') }}</h2>
        <ol class="relative">
          <li
            v-for="(step, index) in result.steps"
            :key="index"
            class="border-base-200 relative flex gap-3 border-l-2 pb-4 pl-4 last:border-l-transparent last:pb-0"
          >
            <span
              class="border-base-300 bg-base-100 absolute -left-[13px] flex h-6 w-6 items-center justify-center rounded-full border text-xs font-medium"
            >
              {{ index + 1 }}
            </span>
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-sm font-medium">{{ step.title }}</span>
                <span class="badge badge-ghost badge-sm">{{ step.badge }}</span>
                <span
                  v-if="step.outbound"
                  class="badge badge-primary badge-sm"
                >
                  {{ step.outbound }}
                </span>
              </div>
              <p class="text-base-content/60 mt-1 text-xs">{{ step.detail }}</p>
            </div>
          </li>
        </ol>
        <p
          v-if="result.chain && result.chain.length > 1"
          class="text-base-content/60 mt-3 text-xs"
        >
          {{ t('panelRouteTestChain') }}: {{ result.chain.join(' → ') }}
        </p>
      </div>

      <div class="card p-4">
        <h2 class="mb-3 font-medium">{{ t('panelRouteTestReal') }}</h2>
        <div
          v-if="!result.real"
          class="text-base-content/50 text-sm"
        >
          {{ t('panelRouteTestNoReal') }}
        </div>
        <template v-else>
          <div class="mb-2 flex flex-wrap items-center gap-2">
            <span
              class="badge"
              :class="result.real.ok ? 'badge-success' : 'badge-error'"
            >
              {{ result.real.ok ? `HTTP ${result.real.status}` : t('panelRouteTestFailed') }}
            </span>
            <span
              v-if="result.real.duration_ms != null"
              class="text-base-content/60 text-xs"
            >
              {{ result.real.duration_ms }} ms
            </span>
          </div>
          <p
            v-if="result.real.message"
            class="text-error text-xs"
          >
            {{ result.real.message }}
          </p>
          <div
            v-if="result.real.chains?.length"
            class="mt-3"
          >
            <p class="text-base-content/60 text-xs">{{ t('panelRouteTestChain') }}:</p>
            <p class="mt-1 flex flex-wrap items-center gap-1">
              <template
                v-for="(hop, index) in result.real.chains"
                :key="index"
              >
                <span class="badge badge-ghost badge-sm">{{ hop }}</span>
                <span
                  v-if="index < (result.real.chains?.length ?? 0) - 1"
                  class="text-base-content/30 text-xs"
                >
                  →
                </span>
              </template>
            </p>
            <p
              v-if="result.real.rule"
              class="text-base-content/60 mt-2 font-mono text-xs"
            >
              {{ result.real.rule }} {{ result.real.rule_payload }}
            </p>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { routeTest, type RouteTestResult } from '@/api/panel'
import { panelErrorMessage } from '@/api/panel'
import { showNotification } from '@/helper/notification'
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const host = ref('')
const busy = ref(false)
const result = ref<RouteTestResult | null>(null)

const run = async () => {
  busy.value = true
  try {
    const { data } = await routeTest(host.value.trim())
    result.value = data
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
</script>
