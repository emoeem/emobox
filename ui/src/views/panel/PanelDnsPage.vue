<template>
  <div class="panel-page">
    <div class="panel-actions">
      <button
        class="btn btn-sm"
        :disabled="loading || probing"
        @click="reload"
      >
        <span
          v-if="loading"
          class="loading loading-spinner loading-xs"
        />
        刷新
      </button>
      <button
        class="btn btn-sm btn-primary"
        :disabled="probing"
        @click="runProbe"
      >
        <span
          v-if="probing"
          class="loading loading-spinner loading-xs"
        />
        测试 DNS
      </button>
    </div>

    <div
      v-if="error"
      class="alert alert-error mb-4 text-sm"
    >
      {{ error }}
    </div>
    <div
      v-if="loading && !dns"
      class="grid gap-3 py-4 sm:grid-cols-2"
    >
      <div v-for="index in 4" :key="index" class="panel-surface space-y-3 p-4"><div class="skeleton h-4 w-1/3" /><div class="skeleton h-3 w-2/3" /><div class="skeleton h-3 w-1/2" /></div>
    </div>

    <template v-else-if="dns">
      <section class="mb-4 grid grid-cols-2 gap-3 xl:grid-cols-4">
        <div class="panel-kpi">
          <p class="panel-kpi-label">DNS 上游</p>
          <p class="panel-kpi-value">{{ servers.length }}</p>
        </div>
        <div class="panel-kpi">
          <p class="panel-kpi-label">DNS 规则</p>
          <p class="panel-kpi-value">{{ rules.length }}</p>
        </div>
        <div class="panel-kpi">
          <p class="panel-kpi-label">查询日志</p>
          <p class="panel-kpi-value">{{ queries.length }}</p>
        </div>
        <div class="panel-kpi">
          <p class="panel-kpi-label">日志级别</p>
          <p class="panel-kpi-value text-base">{{ dns.log_level || '未配置' }}</p>
        </div>
      </section>

      <section class="card mb-4 p-4">
        <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2>{{ t('panelDnsServers') }}</h2>
            <p class="panel-page-subtitle">当前配置中的上游服务器及实时连通性</p>
          </div>
          <span class="badge badge-ghost">Final: {{ dns.final || '-' }}</span>
        </div>
        <div
          v-if="servers.length"
          class="grid gap-2 md:grid-cols-2"
        >
          <article
            v-for="(server, index) in servers"
            :key="index"
            class="panel-surface min-w-0 p-3"
          >
            <div class="mb-2 flex items-center justify-between gap-2">
              <span class="font-mono text-sm font-semibold">{{ serverTag(server, index) }}</span>
              <span
                v-if="probeByTag(serverTag(server, index))"
                class="badge badge-sm"
                :class="probeByTag(serverTag(server, index))?.ok ? 'badge-success' : 'badge-error'"
              >
                {{ probeByTag(serverTag(server, index))?.ok ? '可用' : '异常' }}
              </span>
              <span
                v-else
                class="badge badge-ghost badge-sm"
                >{{ probeCompleted ? '不适用 / 未探测' : '未测试' }}</span
              >
            </div>
            <div
              v-if="serverKind(server) === 'hosts'"
              class="flex flex-col gap-1.5"
            >
              <div
                v-for="[host, values] in serverHosts(server)"
                :key="host"
                class="flex flex-wrap items-center gap-x-1.5 gap-y-1 text-xs"
              >
                <span class="text-base-content/75 font-mono">{{ host }}</span>
                <span class="text-base-content/35">→</span>
                <span
                  v-for="ip in Array.isArray(values) ? values : [values]"
                  :key="String(ip)"
                  class="badge badge-ghost badge-sm font-mono"
                  >{{ ip }}</span
                >
              </div>
            </div>
            <div
              v-else-if="serverKind(server) === 'group'"
              class="flex flex-wrap gap-1"
            >
              <span
                v-for="member in serverMembers(server)"
                :key="member"
                class="badge badge-ghost badge-sm font-mono"
                >{{ member }}</span
              >
              <p class="text-base-content/45 mt-1 w-full text-xs">
                故障转移组 · 按列表顺序尝试
              </p>
            </div>
            <p
              v-else
              class="text-base-content/60 font-mono text-xs break-all"
            >
              {{ serverAddress(server) }}
            </p>
            <p
              v-if="probeByTag(serverTag(server, index))"
              class="mt-2 text-xs tabular-nums"
            >
              {{ probeByTag(serverTag(server, index))?.elapsed_ms }} ms
              <span
                v-if="probeByTag(serverTag(server, index))?.error"
                class="text-error"
                >· {{ probeByTag(serverTag(server, index))?.error }}</span
              >
            </p>
          </article>
        </div>
        <div
          v-else
          class="panel-empty"
        >
          没有配置 DNS 上游服务器
        </div>
      </section>

      <section class="card mb-4 p-4">
        <div class="mb-3 flex items-center justify-between gap-2">
          <div>
            <h2>{{ t('panelDnsRules') }}</h2>
            <p class="panel-page-subtitle">按配置顺序展示 DNS 分流规则</p>
          </div>
          <span class="badge badge-ghost">{{ rules.length }} 条</span>
        </div>
        <div
          v-if="rules.length"
          class="flex flex-col gap-2"
        >
          <article
            v-for="(rule, index) in rules"
            :key="index"
            class="panel-surface p-3"
          >
            <div class="mb-1.5 flex items-center justify-between gap-2">
              <span class="text-xs font-semibold">规则 {{ index + 1 }}</span>
              <span class="badge badge-primary badge-sm">{{ ruleTarget(rule) }}</span>
            </div>
            <div class="flex flex-wrap gap-1">
              <span
                v-for="chip in ruleChips(rule)"
                :key="chip"
                class="badge badge-ghost badge-sm font-mono"
                >{{ chip }}</span
              >
              <span
                v-if="!ruleChips(rule).length"
                class="text-base-content/45 text-xs"
                >无条件规则</span
              >
            </div>
          </article>
        </div>
        <div
          v-else
          class="panel-empty"
        >
          {{ t('panelDnsNoRules') }}
        </div>
      </section>

      <section class="card p-4">
        <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2>DNS 查询记录</h2>
            <p class="panel-page-subtitle">{{ queryNote || '显示实际从 journal 解析出的 DNS 记录；未知状态不会推断为成功' }}</p>
          </div>
          <div class="flex gap-2">
            <select
              v-model.number="minutes"
              class="select select-bordered select-sm"
              @change="loadQueries"
            >
              <option :value="15">最近 15 分钟</option>
              <option :value="60">最近 1 小时</option>
              <option :value="360">最近 6 小时</option>
              <option :value="1440">最近 24 小时</option>
            </select>
            <button
              class="btn btn-sm btn-ghost"
              :disabled="queryLoading"
              @click="loadQueries"
            >
              刷新
            </button>
          </div>
        </div>
        <div
          v-if="!dns.debug_logging"
          class="alert mb-3 text-xs"
        >
          当前 sing-box 日志级别不是 debug/trace，可能不会产生逐条 DNS
          查询记录。这里只显示实际采集到的数据，不会伪造历史记录。
        </div>
        <div v-if="queryError" class="alert alert-error mb-3 text-xs">{{ queryError }}</div>
        <div
          v-if="queryLoading"
          class="flex justify-center py-8"
        >
          <span class="loading loading-spinner loading-sm" />
        </div>
        <div
          v-else-if="queries.length"
          class="overflow-x-auto"
        >
          <table class="table-sm table">
            <thead>
              <tr>
                <th>时间</th>
                <th>域名</th>
                <th>类型</th>
                <th>上游</th>
                <th>耗时</th>
                <th>状态</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="(entry, index) in queries"
                :key="String(entry.at) + entry.domain + index"
                class="cursor-pointer hover"
                tabindex="0"
                @click="selectedQuery = entry"
                @keydown.enter="selectedQuery = entry"
              >
                <td class="font-mono text-xs whitespace-nowrap">
                  {{ new Date(entry.at).toLocaleTimeString() }}
                </td>
                <td class="max-w-64 truncate font-mono text-xs">{{ entry.domain }}</td>
                <td>
                  <span class="badge badge-ghost badge-sm">{{ entry.type }}</span>
                </td>
                <td class="max-w-40 truncate font-mono text-xs">{{ entry.upstream || '-' }}</td>
                <td class="tabular-nums">{{ entry.elapsed_ms }} ms</td>
                <td>
                  <span
                    class="badge badge-sm"
                    :class="
                      entry.status === 'ok' ? 'badge-success' : entry.status === 'nxdomain' ? 'badge-warning' : entry.status === 'failed' ? 'badge-error' : 'badge-ghost'
                    "
                    >{{ entry.status === 'ok' ? '成功' : entry.status === 'nxdomain' ? 'NXDOMAIN' : entry.status === 'failed' ? '失败' : '未知' }}</span
                  >
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div
          v-else
          class="panel-empty"
        >
          {{ queryError ? '读取失败，不能将其解释为零条记录' : (queryNote || '所选时间范围内没有可解析的 DNS 查询记录') }}
        </div>
      </section>
    </template>
    <dialog :class="selectedQuery ? 'modal-open' : ''" class="modal">
      <div class="modal-box max-w-xl">
        <div class="mb-3 flex items-center justify-between"><h2 class="font-semibold">DNS 查询详情</h2><button class="btn btn-circle btn-ghost btn-sm" @click="selectedQuery = null">✕</button></div>
        <dl class="grid grid-cols-[6rem_minmax(0,1fr)] gap-2 text-sm">
          <dt class="text-base-content/50">域名</dt><dd class="font-mono break-all">{{ selectedQuery?.domain }}</dd>
          <dt class="text-base-content/50">时间</dt><dd>{{ selectedQuery ? new Date(selectedQuery.at).toLocaleString() : '-' }}</dd>
          <dt class="text-base-content/50">类型</dt><dd>{{ selectedQuery?.type || '-' }}</dd>
          <dt class="text-base-content/50">客户端</dt><dd class="font-mono break-all">{{ selectedQuery?.client || '-' }}</dd>
          <dt class="text-base-content/50">上游</dt><dd class="font-mono break-all">{{ selectedQuery?.upstream || '-' }}</dd>
          <dt class="text-base-content/50">耗时</dt><dd>{{ selectedQuery?.elapsed_ms ?? 0 }} ms</dd>
          <dt class="text-base-content/50">状态</dt><dd>{{ selectedQuery?.status || 'unknown' }}</dd>
        </dl>
        <div class="modal-action justify-between"><button class="btn btn-sm btn-primary" @click="openRuleDraft">从此域名生成规则草稿</button><button class="btn btn-sm" @click="selectedQuery = null">关闭</button></div>
      </div><div class="modal-backdrop" @click="selectedQuery = null" />
    </dialog>
    <dialog :class="ruleDraftOpen ? 'modal-open' : ''" class="modal">
      <div class="modal-box max-w-xl">
        <div class="mb-3 flex items-center justify-between"><h2 class="font-semibold">分流规则草稿</h2><button class="btn btn-circle btn-ghost btn-sm" @click="ruleDraftOpen = false">✕</button></div>
        <p class="text-base-content/60 mb-3 text-xs">只生成 sing-box route rule JSON，不会修改或应用当前配置。复制后请在服务配置编辑器中核对规则顺序和目标。</p>
        <label class="form-control mb-3"><span class="label-text mb-1 text-xs">域名</span><input v-model="ruleDomain" class="input input-bordered input-sm font-mono" /></label>
        <label class="form-control mb-3"><span class="label-text mb-1 text-xs">目标出站</span><select v-model="ruleOutbound" class="select select-bordered select-sm"><option v-for="node in ruleOutbounds" :key="node.tag" :value="node.tag">{{ node.tag }} · {{ node.type }}</option></select></label>
        <div v-if="ruleDraftLoading" class="text-base-content/50 mb-2 text-xs">正在读取出站节点…</div>
        <div v-if="ruleDraftError" class="alert alert-error mb-3 text-xs">{{ ruleDraftError }}</div>
        <pre class="panel-code max-h-56 overflow-auto whitespace-pre-wrap">{{ ruleDraftText }}</pre>
        <div class="modal-action flex-wrap"><button class="btn btn-sm btn-ghost" :disabled="!ruleOutbound || !ruleDomain.trim()" @click="openServiceConfig">打开服务配置</button><button class="btn btn-sm btn-primary" :disabled="!ruleOutbound || !ruleDomain.trim()" @click="copyRuleDraft">{{ ruleDraftCopied ? '已复制' : '复制 JSON 草稿' }}</button></div>
      </div><div class="modal-backdrop" @click="ruleDraftOpen = false" />
    </dialog>
  </div>
</template>

<script setup lang="ts">
import {
  fetchDns,
  fetchDnsQueries,
  fetchNodes,
  panelErrorMessage,
  type PanelNodeRecord,
  probeDns,
  type DnsProbeResult,
  type DnsQueryEntry,
} from '@/api/panel'
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ROUTE_NAME, SETTINGS_MENU_KEY } from '@/constant'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const router = useRouter()
const loading = ref(true)
const probing = ref(false)
const queryLoading = ref(false)
const error = ref('')
const dns = ref<Record<string, unknown> | null>(null)
const servers = computed<Array<Record<string, unknown>>>(
  () => (dns.value?.servers as Array<Record<string, unknown>> | undefined) ?? [],
)
const rules = computed<Array<Record<string, unknown>>>(
  () => (dns.value?.rules as Array<Record<string, unknown>> | undefined) ?? [],
)
const probes = ref<DnsProbeResult[]>([])
const probeCompleted = ref(false)
const queries = ref<DnsQueryEntry[]>([])
const queryNote = ref('')
const queryError = ref('')
const selectedQuery = ref<DnsQueryEntry | null>(null)
const ruleDraftOpen = ref(false)
const ruleDraftLoading = ref(false)
const ruleDraftError = ref('')
const ruleDraftCopied = ref(false)
const ruleDomain = ref('')
const ruleOutbound = ref('')
const ruleOutbounds = ref<PanelNodeRecord[]>([])
const ruleDraftText = computed(() => JSON.stringify({ domain: [ruleDomain.value.trim()], outbound: ruleOutbound.value }, null, 2))
const minutes = ref(60)

const serverTag = (server: Record<string, unknown>, index: number) =>
  String(server.tag ?? 'DNS ' + (index + 1))
const serverAddress = (server: Record<string, unknown>) => {
  const host = String(server.server ?? '')
  const port = server.server_port ? ':' + String(server.server_port) : ''
  const type = server.type ? ' (' + String(server.type) + ')' : ''
  return host ? host + port + type : JSON.stringify(server)
}
const serverKind = (server: Record<string, unknown>) =>
  server.type === 'hosts' ? 'hosts' : server.type === 'group' ? 'group' : 'remote'
const serverHosts = (server: Record<string, unknown>) =>
  Object.entries((server.predefined ?? {}) as Record<string, string | string[]>)
const serverMembers = (server: Record<string, unknown>) =>
  ((server.servers as Array<unknown> | undefined) ?? []).map(String)
const ruleChips = (rule: Record<string, unknown>) => {
  const reserved = new Set(['server', 'action', 'rcode'])
  const chips: string[] = []
  for (const [key, value] of Object.entries(rule)) {
    if (reserved.has(key)) continue
    if (Array.isArray(value)) chips.push(...value.map(String))
    else chips.push(String(value))
  }
  return chips
}
const ruleTarget = (rule: Record<string, unknown>) =>
  rule.server ? String(rule.server) : rule.rcode ? String(rule.rcode) : String(rule.action ?? '')
const probeByTag = (tag: string) => probes.value.find((probe) => probe.tag === tag)

const reload = async () => {
  loading.value = true
  error.value = ''
  try {
    const { data } = await fetchDns()
    if (data.ok === false) throw new Error(data.message || '读取 DNS 配置失败')
    dns.value = data
    await loadQueries()
  } catch (err) {
    error.value = panelErrorMessage(err)
  } finally {
    loading.value = false
  }
}

const loadQueries = async () => {
  queryLoading.value = true
  queryError.value = ''
  try {
    const { data } = await fetchDnsQueries({ minutes: minutes.value, limit: 300 })
    if (data.ok === false) throw new Error(data.message || data.note || '读取 DNS 查询日志失败')
    queries.value = data.entries ?? []
    queryNote.value = data.note ?? data.source ?? ''
  } catch (err) {
    queryError.value = panelErrorMessage(err)
    queries.value = []
  } finally {
    queryLoading.value = false
  }
}

const openRuleDraft = async () => {
  if (!selectedQuery.value) return
  ruleDomain.value = selectedQuery.value.domain
  selectedQuery.value = null
  ruleDraftError.value = ''
  ruleDraftCopied.value = false
  ruleDraftOpen.value = true
  ruleDraftLoading.value = true
  try {
    const { data } = await fetchNodes()
    if (data.ok === false) throw new Error('无法读取 sing-box 出站节点')
    ruleOutbounds.value = data.nodes ?? []
    ruleOutbound.value = ruleOutbounds.value.find((node) => node.tag.toLowerCase() === 'direct')?.tag ?? ruleOutbounds.value[0]?.tag ?? ''
    if (!ruleOutbound.value) ruleDraftError.value = '当前配置没有可用出站目标'
  } catch (err) {
    ruleDraftError.value = panelErrorMessage(err)
  } finally {
    ruleDraftLoading.value = false
  }
}

const copyRuleDraft = async () => {
  try {
    await navigator.clipboard.writeText(ruleDraftText.value)
    ruleDraftCopied.value = true
  } catch {
    ruleDraftError.value = '剪贴板不可用，请手动复制 JSON 内容'
  }
}

const openServiceConfig = async () => {
  ruleDraftOpen.value = false
  await router.push({ name: ROUTE_NAME.settings, query: { section: SETTINGS_MENU_KEY.panelService } })
}

const runProbe = async () => {
  probing.value = true
  try {
    const { data } = await probeDns(true)
    if (data.ok === false) throw new Error(data.message || 'DNS 探测失败')
    probes.value = data.servers ?? []
    probeCompleted.value = true
    if (data.note) queryNote.value = data.note
  } catch (err) {
    error.value = panelErrorMessage(err)
  } finally {
    probing.value = false
  }
}

onMounted(reload)
</script>
