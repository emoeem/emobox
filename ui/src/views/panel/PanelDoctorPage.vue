<template>
  <div class="panel-page">
    <div class="panel-actions">
      <button
        class="btn btn-sm"
        :disabled="loading"
        @click="reload"
      >
        <span
          v-if="loading"
          class="loading loading-spinner loading-xs"
        />
        重新检查
      </button>
      <button
        class="btn btn-sm btn-primary"
        :disabled="probing"
        @click="runDnsProbe"
      >
        <span
          v-if="probing"
          class="loading loading-spinner loading-xs"
        />
        DNS 连通性测试
      </button>
    </div>

    <div
      v-if="error"
      class="alert alert-error mb-4 text-sm"
    >
      {{ error }}
    </div>

    <section class="mb-4 grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-6">
      <div class="panel-kpi">
        <p class="panel-kpi-label">sing-box</p>
        <p
          class="panel-kpi-value font-mono"
          :title="state?.version"
        >
          {{ state?.version || '未知' }}
        </p>
      </div>
      <div class="panel-kpi">
        <p class="panel-kpi-label">服务状态</p>
        <p
          class="panel-kpi-value"
          :class="serviceActive ? 'text-success' : 'text-warning'"
          :title="serviceLabel"
        >
          {{ serviceLabel }}
        </p>
      </div>
      <div class="panel-kpi">
        <p class="panel-kpi-label">配置状态</p>
        <p
          class="panel-kpi-value"
          :class="state?.config_error ? 'text-error' : 'text-success'"
          :title="state?.config_error || '可读取'"
        >
          {{ state?.config_error ? '异常' : '可读取' }}
        </p>
      </div>
      <div class="panel-kpi">
        <p class="panel-kpi-label">DNS 上游</p>
        <p class="panel-kpi-value">{{ dnsServers.length }}</p>
      </div>
      <div class="panel-kpi">
        <p class="panel-kpi-label">进程 RSS 合计</p>
        <p
          class="panel-kpi-value"
          :title="memoryBreakdown"
        >
          {{ memoryLabel }}
        </p>
      </div>
      <div class="panel-kpi">
        <p class="panel-kpi-label">本机 IPv4</p>
        <p
          class="panel-kpi-value font-mono"
          :title="localIP"
        >
          {{ localIP || '-' }}
        </p>
      </div>
    </section>

    <section class="card mb-4 p-4">
      <div class="mb-3 flex items-center justify-between gap-2">
        <div>
          <h2>检查结果</h2>
          <p class="panel-page-subtitle">不修改配置、不重启服务、不触发 eBPF 加载操作</p>
        </div>
        <span
          class="badge"
          :class="issueCount ? 'badge-warning' : 'badge-success'"
          >{{ error ? '部分检查不可用' : issueCount ? issueCount + ' 项需关注' : '未发现明显问题' }}</span
        >
      </div>
      <div class="flex flex-col gap-2">
        <article
          v-for="item in checks"
          :key="item.key"
          class="panel-surface flex items-start gap-3 p-3"
        >
          <span
            class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-lg"
            :class="
              item.status === 'ok'
                ? 'bg-success/12 text-success'
                : item.status === 'warn'
                  ? 'bg-warning/12 text-warning'
                  : item.status === 'na'
                    ? 'bg-base-200 text-base-content/50'
                    : 'bg-error/12 text-error'
            "
          >
            <span v-if="item.status === 'ok'">✓</span
            ><span v-else-if="item.status === 'warn'">!</span><span v-else-if="item.status === 'na'">—</span><span v-else>×</span>
          </span>
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <p class="text-sm font-semibold">{{ item.title }}</p>
              <span
                class="badge badge-xs"
                :class="
                  item.status === 'ok'
                    ? 'badge-success'
                    : item.status === 'warn'
                      ? 'badge-warning'
                      : item.status === 'na' ? 'badge-ghost' : item.status === 'pending' ? 'badge-warning' : 'badge-error'
                "
                >{{ statusLabel(item.status) }}</span
              >
            </div>
            <p class="text-base-content/60 mt-1 text-xs leading-5 break-words">{{ item.detail }}</p>
          </div>
        </article>
      </div>
    </section>

    <section class="card mb-4 p-4">
      <div class="mb-3"><h2>后端能力矩阵</h2><p class="panel-page-subtitle">依据当前 API 返回的 capabilities 字段；未声明的能力不会假定可用</p></div>
      <div class="grid gap-2 sm:grid-cols-2 xl:grid-cols-3">
        <div v-for="feature in featureRows" :key="feature.key" class="panel-surface flex items-start justify-between gap-3 p-3">
          <div class="min-w-0"><p class="text-sm font-medium">{{ feature.label }}</p><p class="text-base-content/50 mt-1 text-xs">{{ feature.key }}</p></div>
          <span class="badge badge-sm shrink-0" :class="feature.available ? 'badge-success' : 'badge-ghost'">{{ feature.available ? '已提供' : '未声明' }}</span>
        </div>
      </div>
    </section>

    <section class="grid gap-4 xl:grid-cols-2">
      <div class="card p-4">
        <div class="mb-3">
          <h2>运行环境</h2>
          <p class="panel-page-subtitle">当前面板和 sing-box 的基本信息</p>
        </div>
        <dl class="grid grid-cols-[7rem_minmax(0,1fr)] gap-x-3 gap-y-2 text-xs">
          <dt class="text-base-content/50">emobox 版本</dt>
          <dd class="font-mono break-all">{{ state?.panel_version || '-' }}</dd>
          <dt class="text-base-content/50">API 版本</dt>
          <dd class="font-mono">{{ state?.api_version ?? '-' }}</dd>
          <dt class="text-base-content/50">运行模式</dt>
          <dd>{{ state?.mode || '-' }}{{ state?.dry_run ? '（dry-run）' : '' }}</dd>
          <dt class="text-base-content/50">入站类型</dt>
          <dd class="break-words">{{ inboundLabel }}</dd>
          <dt class="text-base-content/50">配置文件</dt>
          <dd class="font-mono break-all">{{ state?.config_path || '-' }}</dd>
          <dt class="text-base-content/50">配置大小</dt>
          <dd class="font-mono">{{ configSize }}</dd>
          <dt class="text-base-content/50">配置修改</dt>
          <dd>{{ configMtime }}</dd>
          <dt class="text-base-content/50">检测时间</dt>
          <dd>{{ checkedAt || '-' }}</dd>
        </dl>
      </div>

      <div class="card p-4">
        <div class="mb-3">
          <h2>DNS 上游检测</h2>
          <p class="panel-page-subtitle">通过真实 DNS 往返测试检测配置中的上游</p>
        </div>
        <div
          v-if="dnsProbes.length"
          class="flex flex-col gap-2"
        >
          <div
            v-for="probe in dnsProbes"
            :key="probe.tag"
            class="panel-surface flex items-center justify-between gap-3 p-3"
          >
            <div class="min-w-0">
              <p class="truncate text-sm font-semibold">{{ probe.tag }}</p>
              <p class="text-base-content/50 truncate font-mono text-xs">{{ probe.server }}</p>
              <p
                v-if="probe.error"
                class="text-error mt-1 text-xs"
              >
                {{ probe.error }}
              </p>
            </div>
            <div class="text-right">
              <span
                class="badge badge-sm"
                :class="probe.ok ? 'badge-success' : 'badge-error'"
                >{{ probe.ok ? '可用' : '失败' }}</span
              >
              <p class="mt-1 font-mono text-xs tabular-nums">{{ probe.elapsed_ms }} ms</p>
            </div>
          </div>
        </div>
        <div
          v-else
          class="panel-empty"
        >
          尚未执行 DNS 连通性测试
        </div>
      </div>
    </section>

    <div class="mt-4 flex justify-end">
      <button
        class="btn btn-sm btn-ghost"
        :disabled="!state"
        @click="copyReport"
      >
        复制脱敏诊断报告
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  fetchDns,
  fetchLocalIP,
  fetchMemory,
  fetchPanelState,
  panelErrorMessage,
  probeDns,
  type DnsProbeResult,
  type PanelState,
} from '@/api/panel'
import { prettyBytesHelper } from '@/helper/utils'
import { computed, onMounted, ref } from 'vue'

const state = ref<PanelState | null>(null)
const dns = ref<Record<string, unknown> | null>(null)
const memoryBytes = ref<number | null>(null)
const memoryApp = ref<number | null>(null)
const memoryCore = ref<number | null>(null)
const memoryError = ref('')
const dnsError = ref('')
const localIP = ref('')
const dnsProbes = ref<DnsProbeResult[]>([])
const dnsProbeCompleted = ref(false)
const loading = ref(true)
const probing = ref(false)
const error = ref('')
const checkedAt = ref('')

const service = computed<Record<string, unknown>>(
  () => (state.value?.service as Record<string, unknown>) ?? {},
)
const serviceActive = computed(
  () =>
    service.value.active === true ||
    service.value.active_state === 'active' ||
    service.value.status === 'active',
)
const serviceLabel = computed(() => String(service.value.active_state ?? service.value.status ?? service.value.raw ?? (state.value?.dry_run ? 'dry-run' : serviceActive.value ? 'active' : '未知')))
const dnsServers = computed(
  () => (dns.value?.servers as Array<Record<string, unknown>> | undefined) ?? [],
)
const inboundLabel = computed(() => {
  const list = state.value?.inbounds ?? state.value?.capture?.inbounds ?? []
  return Array.isArray(list) && list.length ? list.join(' / ') : '未配置'
})
const memoryLabel = computed(() => (memoryBytes.value !== null ? prettyBytesHelper(memoryBytes.value) : '未知'))
const memoryBreakdown = computed(() => `emobox ${memoryApp.value !== null ? prettyBytesHelper(memoryApp.value) : '未知'} · sing-box ${memoryCore.value !== null ? prettyBytesHelper(memoryCore.value) : '未知'}`)
const featureRows = computed(() => {
  const available = new Set(state.value?.features ?? [])
  return [
    ['history', '流量历史'], ['nodes', '节点清单'], ['dns.probe', 'DNS 上游探测'], ['dns.queries', 'DNS 查询日志'],
    ['journal', '事件日志'], ['subscriptions.schedule', '订阅定时更新'], ['subscriptions.userinfo', '订阅流量信息'],
    ['config.backup.download', '配置备份下载'], ['panel.settings', '面板设置'], ['route.test', '路由测试'],
  ].map(([key, label]) => ({ key, label, available: available.has(key) }))
})
const configSize = computed(() =>
  state.value?.config_bytes ? prettyBytesHelper(Number(state.value.config_bytes)) : '-',
)
const configMtime = computed(() =>
  state.value?.config_mtime
    ? new Date(Number(state.value.config_mtime) * 1000).toLocaleString()
    : '-',
)

const checks = computed(() => {
  const result: Array<{
    key: string
    title: string
    detail: string
    status: 'ok' | 'warn' | 'error' | 'na' | 'pending'
  }> = []
  if (state.value) {
    result.push({
      key: 'service',
      title: 'sing-box 服务',
      detail: state.value.dry_run ? 'dry-run：没有检查真实 systemd 服务' : serviceLabel.value,
      status: state.value.dry_run ? 'na' : serviceActive.value ? 'ok' : 'warn',
    })
    result.push({
      key: 'config',
      title: '配置文件',
      detail:
        state.value.config_error ||
        (state.value.config_path ? state.value.config_path : '未提供配置路径'),
      status: state.value.config_error ? 'error' : 'ok',
    })
    result.push({
      key: 'inbounds',
      title: '入站配置',
      detail: inboundLabel.value,
      status: inboundLabel.value === '未配置' ? 'warn' : 'ok',
    })
    const ebpf = state.value.capture?.ebpf
    result.push({
      key: 'ebpf',
      title: 'eBPF 策略',
      detail: ebpf
        ? (ebpf.mode === 'off' ? '已配置 eBPF 入站，但策略模式为 off' : JSON.stringify(ebpf))
        : '当前配置未使用 eBPF；该项不适用，不视为故障',
      status: ebpf ? (ebpf.mode === 'off' ? 'na' : 'ok') : 'na',
    })
  }
  result.push({
    key: 'dns',
    title: 'DNS 上游',
    detail: dnsError.value || (dnsServers.value.length ? (dnsProbes.value.length ? `已配置 ${dnsServers.value.length} 个上游；${dnsProbes.value.filter(p => p.ok).length}/${dnsProbes.value.length} 个探测成功` : `已配置 ${dnsServers.value.length} 个上游，但尚未执行连通性验证`) : '未读取到 DNS 上游'),
    status: dnsError.value ? 'warn' : !dnsServers.value.length ? 'warn' : !dnsProbes.value.length ? (dnsProbeCompleted.value ? 'na' : 'pending') : dnsProbes.value.some(p => !p.ok) ? 'error' : dnsProbes.value.length < dnsServers.value.length ? 'warn' : 'ok',
  })
  result.push({
    key: 'memory',
    title: '内存监控',
    detail: memoryError.value || (memoryBytes.value !== null ? `${memoryLabel.value}（${memoryBreakdown.value}，进程 RSS，不是整机内存）` : '无法读取进程内存（进程可能未运行或权限不足）'),
    status: memoryError.value || memoryBytes.value === null ? 'warn' : 'ok',
  })
  return result
})
const issueCount = computed(() => checks.value.filter((item) => item.status === 'warn' || item.status === 'error' || item.status === 'pending').length)
const statusLabel = (status: string) => status === 'ok' ? '正常' : status === 'warn' ? '注意' : status === 'na' ? '不适用' : status === 'pending' ? '未验证' : '异常'

const reload = async () => {
  loading.value = true
  error.value = ''
  const [stateResult, dnsResult, memoryResult, ipResult] = await Promise.allSettled([
    fetchPanelState(),
    fetchDns(),
    fetchMemory(),
    fetchLocalIP(),
  ])
  if (stateResult.status === 'fulfilled' && stateResult.value.data.ok !== false) state.value = stateResult.value.data
  else if (stateResult.status === 'fulfilled') error.value = '面板状态接口返回失败'
  else error.value = panelErrorMessage(stateResult.reason)
  if (dnsResult.status === 'fulfilled') { dns.value = dnsResult.value.data; dnsError.value = dnsResult.value.data.ok === false ? 'DNS 配置接口返回失败' : '' } else dnsError.value = panelErrorMessage(dnsResult.reason)
  if (memoryResult.status === 'fulfilled') { memoryBytes.value = memoryResult.value.data.total ?? null; memoryApp.value = memoryResult.value.data.app ?? null; memoryCore.value = memoryResult.value.data.kernel ?? null; memoryError.value = memoryBytes.value === null ? '没有可用的进程 RSS 数据' : '' } else memoryError.value = panelErrorMessage(memoryResult.reason)
  if (ipResult.status === 'fulfilled') localIP.value = ipResult.value.data.ip ?? ''
  checkedAt.value = new Date().toLocaleString()
  loading.value = false
}

const runDnsProbe = async () => {
  probing.value = true
  try {
    const { data } = await probeDns(true)
    if (data.ok === false) throw new Error(data.message || 'DNS 探测失败')
    dnsProbes.value = data.servers ?? []
    dnsProbeCompleted.value = true
  } catch (err) {
    error.value = panelErrorMessage(err)
  } finally {
    probing.value = false
  }
}

const copyReport = async () => {
  const report = {
    generated_at: new Date().toISOString(),
    version: state.value?.version,
    panel_version: state.value?.panel_version,
    api_version: state.value?.api_version,
    service: service.value,
    config_path: state.value?.config_path,
    config_error: state.value?.config_error,
    config_bytes: state.value?.config_bytes,
    config_mtime: state.value?.config_mtime,
    mode: state.value?.mode,
    inbounds: inboundLabel.value,
    capture: state.value?.capture,
    dns_servers: dnsServers.value,
    dns_probes: dnsProbes.value,
    memory_bytes: memoryBytes.value,
    memory_app_bytes: memoryApp.value,
    memory_sing_box_bytes: memoryCore.value,
  }
  try {
    await navigator.clipboard.writeText(JSON.stringify(report, null, 2))
  } catch (err) {
    error.value = panelErrorMessage(err)
  }
}

onMounted(reload)
</script>
