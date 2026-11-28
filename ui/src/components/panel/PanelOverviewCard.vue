<template>
  <div
    v-if="panelState"
    class="bg-base-100 border-base-300 rounded-2xl border p-4"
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
    <div class="text-base-content/70 grid grid-cols-2 gap-2 text-sm sm:grid-cols-4">
      <div>
        <p class="text-base-content/50 text-xs">{{ t('panelOverviewPolicy') }}</p>
        <p class="font-medium">{{ policyLabel }}</p>
      </div>
      <div>
        <p class="text-base-content/50 text-xs">{{ t('panelSubsNodes') }}</p>
        <p class="font-medium">{{ nodeCount ?? '-' }}</p>
      </div>
      <div>
        <p class="text-base-content/50 text-xs">{{ t('panelOverviewSubs') }}</p>
        <p class="font-medium">{{ subs?.length ?? 0 }}</p>
      </div>
      <div>
        <p class="text-base-content/50 text-xs">{{ t('panelOverviewQuota') }}</p>
        <p class="font-medium">{{ quota }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { fetchSubscriptions, type Subscription } from '@/api/panel'
import { panelState } from '@/assembly/panel'
import { prettyBytesHelper } from '@/helper/utils'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const subs = ref<Subscription[] | null>(null)
const nodeCount = ref<number | null>(null)

const serviceActive = computed(() => {
  const service = panelState.value?.service as Record<string, unknown> | undefined
  return !!service?.['active']
})

const policyLabel = computed(() => {
  const capture = panelState.value?.capture as
    | { ebpf?: { mode?: string } }
    | undefined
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
  try {
    const { data } = await fetchSubscriptions()
    subs.value = data.subscriptions ?? []
    nodeCount.value = (data.subscriptions ?? []).reduce(
      (sum: number, sub: { node_count?: number }) => sum + (sub.node_count ?? 0),
      0,
    )
  } catch {
    subs.value = []
  }
})
</script>
