<template>
  <div class="panel-page">
    <header class="panel-page-header">
      <div>
        <h1>{{ t('panel-history') }}</h1>
        <p class="panel-page-subtitle">平均速率按成功采样时长计算；流量总量为采样期间估算值</p>
      </div>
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
    </header>

    <div
      v-if="loading"
      class="flex justify-center py-16"
    >
      <span class="loading loading-spinner" />
    </div>
    <div v-if="error" class="alert alert-error mb-4 text-sm">{{ error }}</div>
    <template v-else>
      <div class="card mb-4 p-4">
        <div class="mb-2 flex flex-wrap items-center justify-between gap-2"><h2 class="font-medium">{{ t('panelHistoryRates') }}</h2><span class="text-base-content/50 text-xs">单位：Bytes/s · 覆盖率 {{ Math.round(Number(summary.coverage ?? 0) * 100) }}%</span></div>
        <div
          ref="ratesChartRef"
          class="h-56 w-full"
        />
        <div class="text-base-content/60 mt-2 flex gap-4 text-xs">
          <span class="text-info">↓ {{ t('panelHistoryDownload') }}</span>
          <span class="text-success">↑ {{ t('panelHistoryUpload') }}</span>
        </div>
      </div>

      <div class="card mb-4 p-4">
        <div class="mb-2"><h2 class="font-medium">{{ t('panelHistoryByNode') }}</h2><p class="panel-page-subtitle">按连接快照累计的出站下载字节；不推算未采集区间的平均速率</p></div>
        <div
          ref="nodesChartRef"
          class="h-64 w-full"
        />
        <div class="mt-3 overflow-x-auto">
          <table class="table-xs table">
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

      <div class="card p-4">
        <h2 class="mb-2 font-medium">{{ t('panelHistoryPoints') }}</h2>
        <div class="scrollbar-hidden max-h-72 overflow-auto">
          <table class="table-xs table">
            <thead>
              <tr>
                <th>{{ t('panelHistoryTime') }}</th>
                <th>↓ 平均速率</th>
                <th>↑ 平均速率</th>
                <th>↓ 流量</th>
                <th>↑ 流量</th>
                <th>采样覆盖</th>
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
                <td>{{ point.samples ? prettyBytesHelper(point.down ?? 0) + '/s' : '—' }}</td>
                <td>{{ point.samples ? prettyBytesHelper(point.up ?? 0) + '/s' : '—' }}</td>
                <td>{{ prettyBytesHelper(point.down_bytes) }}</td>
                <td>{{ prettyBytesHelper(point.up_bytes) }}</td>
                <td>{{ Math.round((point.coverage ?? 0) * 100) }}%</td>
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
const RANGES = ['10m', '1h', '6h', '24h', '7d'] as const
const currentRange = ref<(typeof RANGES)[number]>('1h')
const loading = ref(true)
const error = ref('')
const points = ref<Array<{ t: number; up: number | null; down: number | null; up_bytes: number; down_bytes: number; samples: number; coverage: number; out?: Record<string, number> }>>([])
const summary = ref<Record<string, number>>({})

const ratesChartRef = ref<HTMLDivElement>()
const nodesChartRef = ref<HTMLDivElement>()
let ratesChart: echarts.ECharts | null = null
let nodesChart: echarts.ECharts | null = null

const reload = async () => {
  loading.value = true
  error.value = ''
  try {
    const { data } = await fetchHistory({ range: currentRange.value })
    if (data.ok === false) throw new Error(data.message || '读取历史数据失败')
    points.value = (data.points ?? []) as typeof points.value
    summary.value = data.summary ?? {}
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
    points.value = []
    summary.value = {}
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
  const timeLabels = points.value.map((point) => new Date(point.t * 1000).toLocaleTimeString())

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
          data: points.value.map((point) => point.samples > 0 ? point.down : null),
          showSymbol: false,
          smooth: true,
          lineStyle: { width: 1.5 },
        },
        {
          name: '↑',
          type: 'line',
          data: points.value.map((point) => point.samples > 0 ? point.up : null),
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
  { label: '↓ 峰值速率', value: summary.value['down_peak'] ? prettyBytesHelper(summary.value['down_peak']) + '/s' : '暂无可用峰值' },
  { label: '↓ 平均速率', value: prettyBytesHelper(summary.value['down_avg'] ?? 0) + '/s' },
  { label: '↑ 峰值速率', value: summary.value['up_peak'] ? prettyBytesHelper(summary.value['up_peak']) + '/s' : '暂无可用峰值' },
  { label: '↑ 平均速率', value: prettyBytesHelper(summary.value['up_avg'] ?? 0) + '/s' },
  { label: '↓ 流量总量', value: prettyBytesHelper(summary.value['down_bytes'] ?? 0) },
  { label: '↑ 流量总量', value: prettyBytesHelper(summary.value['up_bytes'] ?? 0) },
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
