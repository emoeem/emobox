<template>
  <div
    v-if="panelState"
    class="panel-overview-card"
  >
    <div class="mb-3 flex items-center justify-between">
      <h2 class="font-medium">{{ t('panelOverviewTitle') }}</h2>
      <span
        class="badge badge-sm"
        :class="serviceActive ? 'badge-success' : 'badge-error'"
      >
        {{ serviceActive ? t('panelServiceActive') : t('panelServiceInactive') }}
      </span>
    </div>
    <div class="grid grid-cols-2 gap-2 text-sm sm:grid-cols-3 xl:grid-cols-6">
      <div class="panel-overview-metric">
        <p class="text-base-content/50 text-xs">{{ t('panelOverviewPolicy') }}</p>
        <p class="font-medium">{{ policyLabel }}</p>
      </div>
      <div class="panel-overview-metric">
        <p class="text-base-content/50 text-xs">sing-box 出站</p>
        <p class="font-medium">{{ nodesError ? '读取失败' : (nodeCount ?? '-') }}</p>
      </div>
      <div class="panel-overview-metric">
        <p class="text-base-content/50 text-xs">{{ t('panelOverviewSubs') }}</p>
        <p class="font-medium">{{ subscriptionsError ? '读取失败' : (subs?.length ?? 0) }}</p>
      </div>
      <div class="panel-overview-metric">
        <p class="text-base-content/50 text-xs">订阅配额汇总</p>
        <p class="font-medium">{{ subscriptionsError ? '读取失败' : quota }}</p>
      </div>
      <div class="panel-overview-metric">
        <p class="text-base-content/50 text-xs">面板 + sing-box RSS</p>
        <p class="font-medium">{{ memoryLabel }}</p>
        <p class="text-base-content/40 text-[10px]">emobox {{ appMemoryLabel }} · sing-box {{ coreMemoryLabel }}</p>
      </div>
      <div class="panel-overview-metric">
        <p class="text-base-content/50 text-xs">本机 IPv4</p>
        <p class="font-mono text-sm font-medium">{{ localIP || '-' }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { fetchLocalIP, fetchMemory, fetchNodes, fetchSubscriptions, type Subscription } from '@/api/panel'
import { panelState } from '@/assembly/panel'
import { prettyBytesHelper } from '@/helper/utils'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const subs = ref<Subscription[] | null>(null)
const nodeCount = ref<number | null>(null)
const nodesError = ref(false)
const memoryBytes = ref<number | null>(null)
const appMemoryBytes = ref<number | null>(null)
const coreMemoryBytes = ref<number | null>(null)
const subscriptionsError = ref(false)
const localIP = ref('')
const memoryLabel = computed(() => (memoryBytes.value !== null ? prettyBytesHelper(memoryBytes.value) : '未知'))
const appMemoryLabel = computed(() => (appMemoryBytes.value !== null ? prettyBytesHelper(appMemoryBytes.value) : '未知'))
const coreMemoryLabel = computed(() => (coreMemoryBytes.value !== null ? prettyBytesHelper(coreMemoryBytes.value) : '未知'))

const serviceActive = computed(() => {
  const service = panelState.value?.service as Record<string, unknown> | undefined
  return !!service?.['active']
})

const policyLabel = computed(() => {
  const capture = panelState.value?.capture as { ebpf?: { mode?: string } } | undefined
  const mode = capture?.ebpf?.mode ?? 'off'
  if (mode === 'none' || mode === 'off') return t('panelPolicyMode_off')
  return t(`panelPolicyMode_${mode}`)
})

const quota = computed(() => {
  let total = 0
  let used = 0
  for (const sub of subs.value ?? []) {
    total += sub.userinfo?.total ?? 0
    used += (sub.userinfo?.upload ?? 0) + (sub.userinfo?.download ?? 0)
  }
  if (total === 0) return '-'
  return `${prettyBytesHelper(used)} / ${prettyBytesHelper(total)}`
})

onMounted(async () => {
  const [subscriptionResult, nodesResult, memoryResult, ipResult] = await Promise.allSettled([
    fetchSubscriptions(),
    fetchNodes(),
    fetchMemory(),
    fetchLocalIP(),
  ])
  if (subscriptionResult.status === 'fulfilled') {
    subs.value = subscriptionResult.value.data.subscriptions ?? []
    subscriptionsError.value = subscriptionResult.value.data.ok === false
  } else {
    subs.value = null
    subscriptionsError.value = true
  }
  if (nodesResult.status === 'fulfilled' && nodesResult.value.data.ok) {
    nodeCount.value = nodesResult.value.data.nodes?.length ?? 0
    nodesError.value = false
  } else {
    nodeCount.value = null
    nodesError.value = true
  }
  if (memoryResult.status === 'fulfilled') {
    memoryBytes.value = memoryResult.value.data.total ?? null
    appMemoryBytes.value = memoryResult.value.data.app ?? null
    coreMemoryBytes.value = memoryResult.value.data.kernel ?? null
  }
  if (ipResult.status === 'fulfilled') {
    localIP.value = ipResult.value.data.ip ?? ''
  }
})
</script>
