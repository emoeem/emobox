<template>
  <div class="p-4">
    <div class="mb-4 flex items-center justify-between">
      <h1 class="text-xl font-medium">{{ t('panel-history') }}</h1>
      <div class="flex gap-1">
        <button
          v-for="range in RANGES"
          :key="range"
          class="btn btn-xs"
          :class="currentRange === range ? 'btn-primary' : 'btn-ghost'"
          @click="switchRange(range)"
        >
          {{ range }}
        </button>
      </div>
    </div>

    <div
      v-if="loading"
      class="flex justify-center py-16"
    >
      <span class="loading loading-spinner" />
    </div>
    <template v-else>
      <div class="card bg-base-100 border-base-300 mb-4 border p-4">
        <svg
          class="h-48 w-full"
          preserveAspectRatio="none"
          viewBox="0 0 100 40"
        >
          <polyline
            :points="downPath"
            class="stroke-info"
            fill="none"
            stroke-width="0.5"
          />
          <polyline
            :points="upPath"
            class="stroke-success"
            fill="none"
            stroke-width="0.5"
          />
        </svg>
        <div class="text-base-content/60 mt-2 flex gap-4 text-xs">
          <span class="text-info">↓ {{ t('panelHistoryDownload') }}</span>
          <span class="text-success">↑ {{ t('panelHistoryUpload') }}</span>
        </div>
      </div>

      <div class="mb-4 grid grid-cols-2 gap-3 sm:grid-cols-4">
        <div
          v-for="card in summaryCards"
          :key="card.label"
          class="card bg-base-100 border-base-300 border p-3"
        >
          <p class="text-base-content/60 text-xs">{{ card.label }}</p>
          <p class="font-medium">{{ card.value }}</p>
        </div>
      </div>

      <div class="card bg-base-100 border-base-300 border p-4">
        <h2 class="mb-2 font-medium">{{ t('panelHistoryPoints') }}</h2>
        <div class="scrollbar-hidden max-h-72 overflow-auto">
          <table class="table table-xs">
            <thead>
              <tr>
                <th>{{ t('panelHistoryTime') }}</th>
                <th>↓</th>
                <th>↑</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="point in points"
                :key="point.t"
              >
                <td class="font-mono text-xs">
                  {{ new Date(point.t * 1000).toLocaleTimeString() }}
                </td>
                <td>{{ prettyBytesHelper(point.down) }}/s</td>
                <td>{{ prettyBytesHelper(point.up) }}/s</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { fetchHistory } from '@/api/panel'
import { prettyBytesHelper } from '@/helper/utils'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const RANGES = ['1h', '6h', '24h', '7d'] as const
const currentRange = ref<(typeof RANGES)[number]>('1h')
const loading = ref(true)
const points = ref<Array<{ t: number; up: number; down: number }>>([])
const summary = ref<Record<string, number>>({})

const reload = async () => {
  loading.value = true
  try {
    const { data } = await fetchHistory({ range: currentRange.value })
    points.value = (data.points ?? []) as typeof points.value
    summary.value = data.summary ?? {}
  } finally {
    loading.value = false
  }
}

const switchRange = (range: (typeof RANGES)[number]) => {
  currentRange.value = range
  reload()
}

const peak = computed(() =>
  Math.max(1, ...points.value.map((point) => Math.max(point.up, point.down))),
)

// SVG path in a 100x40 viewBox; y=40 - normalized rate so zero sits on the floor.
const pathOf = (key: 'up' | 'down') => {
  if (points.value.length < 2) return ''
  const step = 100 / (points.value.length - 1)
  return points.value
    .map((point, index) => {
      const x = index * step
      const y = 40 - (point[key] / peak.value) * 38
      return `${x.toFixed(2)},${y.toFixed(2)}`
    })
    .join(' ')
}

const upPath = computed(() => pathOf('up'))
const downPath = computed(() => pathOf('down'))

const summaryCards = computed(() => [
  { label: '↓ peak', value: prettyBytesHelper(summary.value['down_peak'] ?? 0) + '/s' },
  { label: '↓ avg', value: prettyBytesHelper(summary.value['down_avg'] ?? 0) + '/s' },
  { label: '↑ peak', value: prettyBytesHelper(summary.value['up_peak'] ?? 0) + '/s' },
  { label: '↑ avg', value: prettyBytesHelper(summary.value['up_avg'] ?? 0) + '/s' },
])

onMounted(reload)
</script>
