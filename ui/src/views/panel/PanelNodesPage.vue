<template>
  <div class="panel-page">
    <header class="panel-page-header">
      <div>
        <h1>节点管理</h1>
        <p class="panel-page-subtitle">统一查看 sing-box 出站节点，区分手动配置与订阅托管节点</p>
      </div>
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
    </header>

    <section class="mb-4 grid grid-cols-2 gap-3 sm:grid-cols-3">
      <div class="panel-kpi">
        <p class="panel-kpi-label">节点总数</p>
        <p class="panel-kpi-value">{{ nodes.length }}</p>
      </div>
      <div class="panel-kpi">
        <p class="panel-kpi-label">订阅托管</p>
        <p class="panel-kpi-value">{{ managedCount }}</p>
      </div>
      <div class="panel-kpi col-span-2 sm:col-span-1">
        <p class="panel-kpi-label">手动配置</p>
        <p class="panel-kpi-value">{{ nodes.length - managedCount }}</p>
      </div>
    </section>

    <section class="card p-4">
      <div class="mb-3 flex flex-wrap items-center gap-2">
        <input
          v-model="search"
          class="input input-bordered input-sm min-w-48 flex-1"
          placeholder="搜索节点名称、服务器或协议"
        />
        <select
          v-model="origin"
          class="select select-bordered select-sm"
        >
          <option value="all">全部来源</option>
          <option value="managed">订阅托管</option>
          <option value="manual">手动配置</option>
        </select>
        <span class="badge badge-ghost">{{ filtered.length }} / {{ nodes.length }}</span>
      </div>

      <div
        v-if="error"
        class="alert alert-error mb-3 text-sm"
      >
        {{ error }}
      </div>
      <div v-if="loading && !nodes.length" class="space-y-3 py-3">
        <div v-for="index in 6" :key="index" class="grid grid-cols-5 items-center gap-3 py-2"><div class="skeleton h-3 w-4/5" /><div class="skeleton h-3 w-2/3" /><div class="skeleton h-3 w-4/5" /><div class="skeleton h-3 w-1/2" /><div class="skeleton h-6 w-12" /></div>
      </div>
      <div
        v-else-if="filtered.length"
        class="overflow-x-auto"
      >
        <table class="table-sm table">
          <thead>
            <tr>
              <th>节点名称</th>
              <th>协议</th>
              <th>服务器</th>
              <th>端口</th>
              <th>来源</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="node in filtered"
              :key="node.tag"
            >
              <td class="max-w-64 truncate font-medium">{{ node.tag }}</td>
              <td>
                <span class="badge badge-ghost badge-sm">{{ node.type }}</span>
              </td>
              <td class="max-w-56 truncate font-mono text-xs">{{ node.server || '-' }}</td>
              <td class="font-mono text-xs tabular-nums">{{ node.server_port || '-' }}</td>
              <td>
                <span
                  class="badge badge-sm"
                  :class="node.origin === 'managed' ? 'badge-info' : 'badge-ghost'"
                  >{{ node.origin === 'managed' ? '订阅' : '手动' }}</span
                >
              </td>
              <td>
                <button
                  class="btn btn-xs btn-ghost"
                  @click="inspect(node)"
                >
                  查看
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div
        v-else
        class="panel-empty"
      >
        没有符合筛选条件的节点
      </div>
    </section>

    <dialog
      :class="selectedNode ? 'modal-open' : ''"
      class="modal"
    >
      <div class="modal-box max-w-2xl">
        <div class="mb-3 flex items-center justify-between gap-2">
          <h2 class="text-lg font-semibold">{{ selectedNode?.tag || '节点详情' }}</h2>
          <button
            class="btn btn-sm btn-circle btn-ghost"
            aria-label="关闭"
            @click="selectedNode = null"
          >
            ✕
          </button>
        </div>
        <p class="panel-page-subtitle mb-3">
          敏感字段由后端默认脱敏，不会在列表或详情中展示明文密钥。
        </p>
        <div
          v-if="detailLoading"
          class="flex justify-center py-8"
        >
          <span class="loading loading-spinner" />
        </div>
        <pre
          v-else
          class="panel-code max-h-[60vh] overflow-auto whitespace-pre-wrap"
          >{{ JSON.stringify(detail, null, 2) }}</pre>
        <div class="modal-action">
          <button
            class="btn btn-sm"
            @click="selectedNode = null"
          >
            关闭
          </button>
        </div>
      </div>
      <div
        class="modal-backdrop"
        @click="selectedNode = null"
      />
    </dialog>
  </div>
</template>

<script setup lang="ts">
import { fetchNode, fetchNodes, panelErrorMessage, type PanelNodeRecord } from '@/api/panel'
import { computed, onMounted, ref } from 'vue'

const nodes = ref<PanelNodeRecord[]>([])
const search = ref('')
const origin = ref('all')
const loading = ref(true)
const error = ref('')
const selectedNode = ref<PanelNodeRecord | null>(null)
const detail = ref<Record<string, unknown> | null>(null)
const detailLoading = ref(false)
const managedCount = computed(() => nodes.value.filter((node) => node.origin === 'managed').length)
const filtered = computed(() => {
  const query = search.value.trim().toLocaleLowerCase()
  return nodes.value.filter((node) => {
    if (origin.value !== 'all' && node.origin !== origin.value) return false
    if (!query) return true
    return [node.tag, node.server, node.type, String(node.server_port)]
      .join(' ')
      .toLocaleLowerCase()
      .includes(query)
  })
})

const reload = async () => {
  loading.value = true
  error.value = ''
  try {
    const { data } = await fetchNodes()
    if (data.ok === false) throw new Error('读取节点列表失败')
    nodes.value = data.nodes ?? []
  } catch (err) {
    error.value = panelErrorMessage(err)
  } finally {
    loading.value = false
  }
}

const inspect = async (node: PanelNodeRecord) => {
  selectedNode.value = node
  detail.value = null
  detailLoading.value = true
  try {
    const { data } = await fetchNode(node.tag)
    detail.value = data.node ?? {}
  } catch (err) {
    detail.value = { error: panelErrorMessage(err) }
  } finally {
    detailLoading.value = false
  }
}

onMounted(reload)
</script>
