<template>
  <Teleport to="body">
    <div v-if="open" class="fixed inset-0 z-[120] flex items-start justify-center bg-black/45 px-3 pt-[12vh] backdrop-blur-sm" @click.self="close">
      <section class="bg-base-100 border-base-300 w-full max-w-xl overflow-hidden rounded-2xl border shadow-2xl" role="dialog" aria-modal="true" aria-label="全局搜索">
        <div class="border-base-300 flex items-center gap-3 border-b px-4">
          <MagnifyingGlassIcon class="text-base-content/45 h-5 w-5 shrink-0" />
          <input ref="inputRef" v-model="query" class="h-14 min-w-0 flex-1 bg-transparent text-base outline-none" placeholder="搜索页面、设置或节点…" @keydown.down.prevent="move(1)" @keydown.up.prevent="move(-1)" @keydown.enter.prevent="activateSelected" @keydown.esc="close" />
          <kbd class="kbd kbd-sm">ESC</kbd>
        </div>
        <div class="max-h-[55vh] overflow-y-auto p-2">
          <p v-if="!filtered.length" class="text-base-content/50 px-3 py-8 text-center text-sm">没有匹配的页面或节点</p>
          <button v-for="(item, index) in filtered" :key="item.id" class="flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-left transition-colors" :class="index === selectedIndex ? 'bg-primary/12 text-primary' : 'hover:bg-base-200'" @mouseenter="selectedIndex = index" @click="activate(item)">
            <component :is="item.icon" class="h-5 w-5 shrink-0 opacity-70" />
            <span class="min-w-0 flex-1"><span class="block truncate text-sm font-medium">{{ item.label }}</span><span class="text-base-content/45 block truncate text-xs">{{ item.description }}</span></span>
            <span class="text-base-content/40 text-[10px]">{{ item.kind === 'node' ? '节点' : item.kind === 'section' ? '面板' : '页面' }}</span>
            <ArrowUpRightIcon v-if="index === selectedIndex" class="h-4 w-4 shrink-0" />
          </button>
        </div>
        <footer class="border-base-300 text-base-content/45 flex items-center justify-between border-t px-4 py-2 text-[11px]"><span>↑↓ 选择 · Enter 打开</span><span>Ctrl K / ⌘ K</span></footer>
      </section>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { fetchNodes, type PanelNodeRecord } from '@/api/panel'
import { ROUTE_NAME, SETTINGS_MENU_KEY } from '@/constant'
import {
  ArrowsRightLeftIcon, ArrowUpRightIcon, ChartBarIcon, Cog6ToothIcon,
  CommandLineIcon, DocumentTextIcon, FingerPrintIcon, GlobeAltIcon,
  MagnifyingGlassIcon, RssIcon, ServerStackIcon, Squares2X2Icon, SwatchIcon,
} from '@heroicons/vue/24/outline'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const open = ref(false)
const query = ref('')
const selectedIndex = ref(0)
const inputRef = ref<HTMLInputElement>()
const nodes = ref<PanelNodeRecord[]>([])
const nodesLoaded = ref(false)
const nodesLoading = ref(false)
const staticItems = [
  { id: 'overview', label: '总览', description: '流量、状态与核心指标', kind: 'route', icon: Squares2X2Icon, target: ROUTE_NAME.overview, keywords: 'dashboard overview' },
  { id: 'proxies', label: '代理节点', description: '代理组与节点选择', kind: 'route', icon: GlobeAltIcon, target: ROUTE_NAME.proxies, keywords: 'proxy' },
  { id: 'connections', label: '连接', description: '当前连接与流量', kind: 'route', icon: ArrowsRightLeftIcon, target: ROUTE_NAME.connections, keywords: 'connection' },
  { id: 'rules', label: '规则', description: '路由规则与匹配', kind: 'route', icon: SwatchIcon, target: ROUTE_NAME.rules, keywords: 'rule' },
  { id: 'logs', label: '日志', description: '运行日志', kind: 'route', icon: DocumentTextIcon, target: ROUTE_NAME.logs, keywords: 'log' },
  { id: 'history', label: '流量历史', description: '速率、流量总量与采样覆盖', kind: 'section', icon: ChartBarIcon, target: SETTINGS_MENU_KEY.panelHistory, keywords: 'traffic history' },
  { id: 'dns', label: 'DNS 管理', description: '上游、规则、探测与查询记录', kind: 'section', icon: CommandLineIcon, target: SETTINGS_MENU_KEY.panelDns, keywords: 'dns' },
  { id: 'nodes', label: '节点管理', description: '搜索 sing-box 出站节点', kind: 'section', icon: GlobeAltIcon, target: SETTINGS_MENU_KEY.panelNodes, keywords: 'node outbound' },
  { id: 'events', label: '事件中心', description: '配置、订阅与服务事件', kind: 'section', icon: DocumentTextIcon, target: SETTINGS_MENU_KEY.panelEvents, keywords: 'event journal' },
  { id: 'doctor', label: '系统健康检查', description: '服务、配置、DNS 与能力矩阵', kind: 'section', icon: FingerPrintIcon, target: SETTINGS_MENU_KEY.panelDoctor, keywords: 'health doctor status' },
  { id: 'policy', label: 'eBPF 策略', description: '按 UID 管理应用策略', kind: 'section', icon: FingerPrintIcon, target: SETTINGS_MENU_KEY.panelPolicy, keywords: 'ebpf uid application' },
  { id: 'subscriptions', label: '订阅管理', description: '订阅更新、配额与节点', kind: 'section', icon: RssIcon, target: SETTINGS_MENU_KEY.panelSubscriptions, keywords: 'subscription quota' },
  { id: 'service', label: '服务与配置', description: 'sing-box 配置、备份与服务控制', kind: 'section', icon: ServerStackIcon, target: SETTINGS_MENU_KEY.panelService, keywords: 'service config backup' },
  { id: 'route-test', label: '路由测试', description: '检查域名的规则命中路径', kind: 'section', icon: CommandLineIcon, target: SETTINGS_MENU_KEY.panelRouteTest, keywords: 'route test' },
  { id: 'settings', label: '设置', description: '外观、后端与面板设置', kind: 'route', icon: Cog6ToothIcon, target: ROUTE_NAME.settings, keywords: 'settings appearance' },
] as const

const filtered = computed(() => {
  const term = query.value.trim().toLocaleLowerCase()
  const nodeItems = nodes.value.map((node) => ({
    id: `node:${node.tag}`, label: node.tag, description: `${node.type} · ${node.server}${node.server_port ? ':' + node.server_port : ''}`,
    kind: 'node' as const, icon: GlobeAltIcon, target: SETTINGS_MENU_KEY.panelNodes,
    keywords: `${node.tag} ${node.type} ${node.server} ${node.server_port}`,
  }))
  const all = [...staticItems, ...nodeItems]
  if (!term) return all.slice(0, 12)
  return all.filter((item) => `${item.label} ${item.description} ${item.keywords}`.toLocaleLowerCase().includes(term)).slice(0, 30)
})

const close = () => { open.value = false; query.value = ''; selectedIndex.value = 0 }
const show = async () => {
  open.value = true
  selectedIndex.value = 0
  await nextTick()
  inputRef.value?.focus()
  if (!nodesLoaded.value && !nodesLoading.value) {
    nodesLoading.value = true
    void fetchNodes().then(({ data }) => { if (data.ok) { nodes.value = data.nodes ?? []; nodesLoaded.value = true } }).catch(() => { /* page search remains available offline; retry on next open */ }).finally(() => { nodesLoading.value = false })
  }
}
const move = (delta: number) => { selectedIndex.value = (selectedIndex.value + delta + filtered.value.length) % Math.max(filtered.value.length, 1) }
const activate = async (item: (typeof filtered.value)[number]) => {
  close()
  if (item.kind === 'route') await router.push({ name: item.target as string })
  else await router.push({ name: ROUTE_NAME.settings, query: { section: item.target as string } })
}
const activateSelected = () => { const item = filtered.value[selectedIndex.value]; if (item) void activate(item) }
const onKeydown = (event: KeyboardEvent) => {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') { event.preventDefault(); if (open.value) close(); else void show() }
  if (event.key === 'Escape' && open.value) close()
}
watch(query, () => { selectedIndex.value = 0 })
const onOpenEvent = () => { void show() }
onMounted(() => { window.addEventListener('keydown', onKeydown); window.addEventListener('emobox:open-command-palette', onOpenEvent) })
onBeforeUnmount(() => { window.removeEventListener('keydown', onKeydown); window.removeEventListener('emobox:open-command-palette', onOpenEvent) })
</script>
