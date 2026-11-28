<template>
  <div class="panel-page">
    <header class="panel-page-header">
      <div>
        <h1>事件中心</h1>
        <p class="panel-page-subtitle">面板事件队列 · 手动刷新，不是实时推送；失败、未记录和空结果分别显示</p>
      </div>
      <div class="flex items-center gap-2">
      <span class="badge badge-ghost text-xs">{{ collectionStatus }}</span>
      <button
        class="btn btn-sm"
        :disabled="loading"
        @click="reload"
      >
        <span
          v-if="loading"
          class="loading loading-spinner loading-xs"
        />
        刷新
      </button>
      </div>
    </header>

    <div v-if="error" class="alert alert-error mb-4 text-sm">{{ error }} · 读取失败不代表没有事件记录</div>

    <section class="mb-4 grid grid-cols-2 gap-3 sm:grid-cols-4">
      <div class="panel-kpi">
        <p class="panel-kpi-label">当前记录</p>
        <p class="panel-kpi-value">{{ entries.length }}</p>
      </div>
      <div class="panel-kpi">
        <p class="panel-kpi-label">错误</p>
        <p class="panel-kpi-value text-error">{{ errorCount }}</p>
      </div>
      <div class="panel-kpi">
        <p class="panel-kpi-label">警告</p>
        <p class="panel-kpi-value text-warning">{{ warningCount }}</p>
      </div>
      <div class="panel-kpi">
        <p class="panel-kpi-label">操作</p>
        <p class="panel-kpi-value">{{ operationCount }}</p>
      </div>
    </section>

    <section class="card p-4">
      <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
        <p class="text-base-content/45 text-xs">最近成功读取：{{ lastLoadedAt ? new Date(lastLoadedAt).toLocaleString() : '尚未成功读取' }} · 最多读取 200 条面板事件</p>
        <div class="flex flex-wrap gap-2">
        <select
          v-model="category"
          class="select select-bordered select-sm"
          @change="reload"
        >
          <option value="">全部类别</option>
          <option value="operation">操作记录</option>
          <option value="event">状态事件</option>
        </select>
        <select
          v-model="severity"
          class="select select-bordered select-sm"
          @change="reload"
        >
          <option value="">全部级别</option>
          <option value="info">信息</option>
          <option value="warn">警告</option>
          <option value="error">错误</option>
        </select>
          <span class="badge badge-ghost self-center">{{ entries.length }} 条记录</span>
        </div>
      </div>

      <div v-if="loading && !entries.length" class="space-y-4 py-3">
        <div v-for="index in 5" :key="index" class="flex items-center gap-3"><div class="skeleton h-3 w-3 rounded-full" /><div class="flex-1 space-y-2"><div class="skeleton h-3 w-1/3" /><div class="skeleton h-3 w-4/5" /></div><div class="skeleton h-3 w-24" /></div>
      </div>
      <div
        v-else-if="entries.length"
        class="divide-base-300/60 divide-y"
      >
        <article
          v-for="(entry, index) in entries"
          :key="String(entry.t) + entry.title + index"
          class="flex cursor-pointer gap-3 py-3 first:pt-1 last:pb-1 hover:bg-base-200/40"
          role="button" tabindex="0"
          @click="selectedEntry = entry"
          @keydown.enter="selectedEntry = entry"
        >
          <span
            class="mt-1 h-2.5 w-2.5 shrink-0 rounded-full"
            :class="
              entry.severity === 'error'
                ? 'bg-error'
                : entry.severity === 'warn'
                  ? 'bg-warning'
                  : 'bg-info'
            "
          />
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <p class="text-sm font-semibold">{{ entry.title }}</p>
              <span
                class="badge badge-xs"
                :class="
                  entry.severity === 'error'
                    ? 'badge-error'
                    : entry.severity === 'warn'
                      ? 'badge-warning'
                      : 'badge-ghost'
                "
              >
                {{ severityLabel(entry.severity) }}
              </span>
              <span class="badge badge-ghost badge-xs">{{
                entry.category === 'operation' ? '操作' : '事件'
              }}</span>
            </div>
            <p
              v-if="entry.detail"
              class="text-base-content/60 mt-1 text-xs leading-5 break-words"
            >
              {{ entry.detail }}
            </p>
            <p class="text-base-content/40 mt-1 font-mono text-[11px]">
              {{ new Date(entry.t * 1000).toLocaleString() }} · {{ entry.kind }} ·
              {{ entry.source }}
            </p>
          </div>
        </article>
      </div>
      <div v-else class="panel-empty">
        {{ error ? '读取失败，不能将其解释为没有事件' : '当前筛选条件下没有记录；这不代表系统 journal 中不存在其他日志' }}
      </div>
    </section>
    <dialog :class="selectedEntry ? 'modal-open' : ''" class="modal">
      <div class="modal-box max-w-xl">
        <div class="mb-3 flex items-center justify-between"><h2 class="font-semibold">事件详情</h2><button class="btn btn-circle btn-ghost btn-sm" @click="selectedEntry = null">✕</button></div>
        <h3 class="text-base font-semibold">{{ selectedEntry?.title }}</h3>
        <p class="text-base-content/50 mt-1 text-xs">{{ selectedEntry ? new Date(selectedEntry.t * 1000).toLocaleString() : '' }}</p>
        <p class="mt-3 text-sm break-words">{{ selectedEntry?.detail || '没有额外详情' }}</p>
        <pre class="panel-code mt-3 max-h-64 overflow-auto whitespace-pre-wrap">{{ JSON.stringify(selectedEntry, null, 2) }}</pre>
        <div class="modal-action"><button class="btn btn-sm" @click="selectedEntry = null">关闭</button></div>
      </div><div class="modal-backdrop" @click="selectedEntry = null" />
    </dialog>
  </div>
</template>

<script setup lang="ts">
import { fetchJournal, panelErrorMessage, type PanelJournalEntry } from '@/api/panel'
import { computed, onMounted, ref } from 'vue'

const entries = ref<PanelJournalEntry[]>([])
const loading = ref(true)
const error = ref('')
const category = ref('')
const severity = ref('')
const selectedEntry = ref<PanelJournalEntry | null>(null)
const lastLoadedAt = ref<number | null>(null)
const collectionStatus = computed(() => loading.value ? '读取中' : error.value ? '读取失败' : entries.value.length ? `读取成功 · ${entries.value.length} 条` : '读取成功 · 当前筛选无记录')
const errorCount = computed(
  () => entries.value.filter((entry) => entry.severity === 'error').length,
)
const warningCount = computed(
  () => entries.value.filter((entry) => entry.severity === 'warn').length,
)
const operationCount = computed(
  () => entries.value.filter((entry) => entry.category === 'operation').length,
)
const severityLabel = (value: string) =>
  value === 'error' ? '错误' : value === 'warn' ? '警告' : '信息'

const reload = async () => {
  loading.value = true
  error.value = ''
  try {
    const { data } = await fetchJournal({
      limit: 200,
      category: category.value,
      severity: severity.value,
    })
    if (data.ok === false) throw new Error('读取事件失败')
    entries.value = data.entries ?? []
    lastLoadedAt.value = Date.now()
  } catch (err) {
    entries.value = []
    error.value = panelErrorMessage(err)
  } finally {
    loading.value = false
  }
}

onMounted(reload)
</script>
