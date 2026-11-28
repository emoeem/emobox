<template>
  <div>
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
        <h2 class="mb-2 font-medium">{{ t('panelHistoryRates') }}</h2>
        <div
          ref="ratesChartRef"
          class="h-56 w-full"
        />
        <div class="text-base-content/60 mt-2 flex gap-4 text-xs">
          <span class="text-info">↓ {{ t('panelHistoryDownload') }}</span>
          <span class="text-success">↑ {{ t('panelHistoryUpload') }}</span>
        </div>
      </div>

      <div class="card bg-base-100 border-base-300 mb-4 border p-4">
        <h2 class="mb-2 font-medium">{{ t('panelHistoryByNode') }}</h2>
        <div
          ref="nodesChartRef"
          class="h-64 w-full"
        />
        <div class="mt-3 overflow-x-auto">
          <table class="table table-xs">
            <thead>
              <tr>
                <th>{{ t('panelHistoryNode') }}</th>
                <th>{{ t('panelHistoryDownload') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="row in nodeRanking"
                :key="row.tag"
              >
                <td class="max-w-60 truncate font-mono text-xs">{{ row.tag }}</td>
                <td>{{ prettyBytesHelper(row.total) }}</td>
              </tr>
            </tbody>
          </table>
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
import * as echarts from 'echarts'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const RANGES = ['1h', '6h', '24h', '7d'] as const
const currentRange = ref<(typeof RANGES)[number]>('1h')
const loading = ref(true)
const points = ref<Array<{ t: number; up: number; down: number; out?: Record<string, number> }>>([])
const summary = ref<Record<string, number>>({})

const ratesChartRef = ref<HTMLDivElement>()
const nodesChartRef = ref<HTMLDivElement>()
let ratesChart: echarts.ECharts | null = null
let nodesChart: echarts.ECharts | null = null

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

// Aggregate per-outbound down bytes across buckets; points.out carries the
// per-tag breakdown the sampler already recorded.
const nodeTotals = computed(() => {
  const totals = new Map<string, number>()
  for (const point of points.value) {
    for (const [tag, bytes] of Object.entries(point.out ?? {})) {
      totals.set(tag, (totals.get(tag) ?? 0) + bytes)
    }
  }
  return [...totals.entries()]
    .map(([tag, total]) => ({ tag, total }))
    .sort((a, b) => b.total - a.total)
})

const nodeRanking = computed(() => nodeTotals.value.slice(0, 20))

const renderCharts = () => {
  const timeLabels = points.value.map((point) =>
    new Date(point.t * 1000).toLocaleTimeString(),
  )

  if (ratesChartRef.value) {
    ratesChart ??= echarts.init(ratesChartRef.value)
    ratesChart.setOption({
      animation: false,
      grid: { left: 56, right: 12, top: 12, bottom: 24 },
      xAxis: { type: 'category', data: timeLabels, axisLabel: { fontSize: 10 } },
      yAxis: {
        type: 'value',
        axisLabel: { fontSize: 10, formatter: (v: number) => prettyBytesHelper(v) },
        splitLine: { lineStyle: { opacity: 0.3 } },
      },
      series: [
        {
          name: '↓',
          type: 'line',
          data: points.value.map((point) => point.down),
          showSymbol: false,
          smooth: true,
          lineStyle: { width: 1.5 },
        },
        {
          name: '↑',
          type: 'line',
          data: points.value.map((point) => point.up),
          showSymbol: false,
          smooth: true,
          lineStyle: { width: 1.5 },
        },
      ],
      tooltip: {
        trigger: 'axis',
        valueFormatter: (v: number) => `${prettyBytesHelper(v)}/s`,
      },
    })
  }

  if (nodesChartRef.value) {
    nodesChart ??= echarts.init(nodesChartRef.value)
    const top = nodeRanking.value
    const legend = top.map((row) => row.tag)
    nodesChart.setOption({
      animation: false,
      grid: { left: 56, right: 12, top: 28, bottom: 24 },
      legend: { data: legend, type: 'scroll', textStyle: { fontSize: 10 } },
      xAxis: { type: 'category', data: timeLabels, axisLabel: { fontSize: 10 } },
      yAxis: {
        type: 'value',
        axisLabel: { fontSize: 10, formatter: (v: number) => prettyBytesHelper(v) },
        splitLine: { lineStyle: { opacity: 0.3 } },
      },
      series: top.map((row) => ({
        name: row.tag,
        type: 'bar',
        stack: 'down',
        barMaxWidth: 18,
        data: points.value.map((point) => point.out?.[row.tag] ?? 0),
      })),
      tooltip: {
        trigger: 'axis',
        valueFormatter: (v: number) => prettyBytesHelper(v),
      },
    })
  }
}

watch([points, loading], () => {
  if (loading.value) return
  void nextTick(renderCharts)
})

const onResize = () => {
  ratesChart?.resize()
  nodesChart?.resize()
}

const summaryCards = computed(() => [
  { label: '↓ peak', value: prettyBytesHelper(summary.value['down_peak'] ?? 0) + '/s' },
  { label: '↓ avg', value: prettyBytesHelper(summary.value['down_avg'] ?? 0) + '/s' },
  { label: '↑ peak', value: prettyBytesHelper(summary.value['up_peak'] ?? 0) + '/s' },
  { label: '↑ avg', value: prettyBytesHelper(summary.value['up_avg'] ?? 0) + '/s' },
])

onMounted(() => {
  window.addEventListener('resize', onResize)
  reload()
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  ratesChart?.dispose()
  nodesChart?.dispose()
})
</script>
