<template>
  <div class="panel-page">
    <header class="panel-page-header">
      <div>
        <h1>{{ t('panel-subscriptions') }}</h1>
        <p class="panel-page-subtitle">管理订阅源、更新计划、流量额度和节点变更</p>
      </div>
      <div class="flex gap-2">
        <button
          class="btn btn-sm"
          :disabled="busy"
          @click="updateAll"
        >
          {{ t('panelSubsUpdateAll') }}
        </button>
        <button
          class="btn btn-sm btn-primary"
          :disabled="busy"
          @click="apply"
        >
          {{ t('panelSubsApply') }}
        </button>
      </div>
    </header>

    <section class="mb-4 grid grid-cols-2 gap-3 sm:grid-cols-3">
      <div class="panel-kpi">
        <p class="panel-kpi-label">订阅总数</p>
        <p class="panel-kpi-value">{{ subs.length }}</p>
      </div>
      <div class="panel-kpi">
        <p class="panel-kpi-label">已启用</p>
        <p class="panel-kpi-value">{{ subs.filter((item) => item.enabled).length }}</p>
      </div>
      <div class="panel-kpi col-span-2 sm:col-span-1">
        <p class="panel-kpi-label">节点总数</p>
        <p class="panel-kpi-value">
          {{ subs.reduce((sum, item) => sum + (item.node_count || 0), 0) }}
        </p>
      </div>
    </section>

    <form
      class="card mb-4 p-4"
      @submit.prevent="add"
    >
      <div class="flex flex-col gap-2 sm:flex-row">
        <input
          v-model="formName"
          class="input input-bordered input-sm sm:w-48"
          :placeholder="t('panelSubsName')"
        />
        <input
          v-model="formUrl"
          class="input input-bordered input-sm flex-1 font-mono"
          :placeholder="t('panelSubsUrl')"
        />
        <button
          type="submit"
          class="btn btn-sm btn-secondary"
          :disabled="!formUrl.trim() || busy"
        >
          {{ t('panelSubsAdd') }}
        </button>
      </div>
    </form>

    <div
      v-if="loading"
      class="flex justify-center py-10"
    >
      <span class="loading loading-spinner" />
    </div>
    <p
      v-else-if="subs.length === 0"
      class="text-base-content/60 py-10 text-center text-sm"
    >
      {{ t('panelSubsEmpty') }}
    </p>
    <div
      v-else
      class="flex flex-col gap-3"
    >
      <div
        v-for="sub in subs"
        :key="sub.id"
        class="card p-4"
      >
        <div class="flex items-center justify-between gap-2">
          <div class="min-w-0">
            <p class="truncate font-medium">{{ sub.name || sub.url }}</p>
            <p class="text-base-content/50 truncate font-mono text-xs">{{ sub.url }}</p>
          </div>
          <div class="flex flex-none flex-wrap items-center justify-end gap-1">
            <input
              type="checkbox"
              class="toggle toggle-xs"
              :checked="sub.enabled"
              :title="t('panelSubsEnabled')"
              :disabled="busy"
              @change="setEnabled(sub, ($event.target as HTMLInputElement).checked)"
            />
            <button
              class="btn btn-xs"
              :disabled="busy"
              @click="showQr(sub)"
            >
              {{ t('panelSubsQr') }}
            </button>
            <button
              class="btn btn-xs"
              :disabled="busy"
              @click="toggleChips(sub)"
            >
              {{ t('panelSubsChips') }}
            </button>
            <button
              class="btn btn-xs"
              :disabled="busy"
              @click="update(sub)"
            >
              {{ t('panelSubsUpdate') }}
            </button>
            <button
              class="btn btn-xs btn-error btn-outline"
              :disabled="busy"
              @click="remove(sub)"
            >
              {{ t('panelSubsDelete') }}
            </button>
          </div>
        </div>
        <div class="text-base-content/60 mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs">
          <span>{{ t('panelSubsNodes') }}: {{ sub.node_count }}</span>
          <span v-if="sub.next_update > 0">
            {{ t('panelSubsNextUpdate') }}: {{ fromNow(sub.next_update * 1000) }}
          </span>
          <label class="flex items-center gap-1">
            {{ t('panelSubsSchedule') }}
            <select
              class="select select-bordered select-xs"
              :value="sub.update_interval"
              @change="schedule(sub, $event)"
            >
              <option :value="0">{{ t('panelSubsScheduleOff') }}</option>
              <option :value="1800">30m</option>
              <option :value="3600">1h</option>
              <option :value="21600">6h</option>
              <option :value="86400">24h</option>
            </select>
          </label>
        </div>
        <div
          v-if="chipsFor(sub.id).length"
          class="mt-2 flex flex-wrap gap-1"
        >
          <span
            v-for="(chip, index) in chipsFor(sub.id).slice(0, 12)"
            :key="index"
            class="badge badge-ghost badge-sm font-mono"
          >
            {{ chip.label }}<span class="text-base-content/40"> · {{ chip.type }}</span>
          </span>
          <span
            v-if="chipsFor(sub.id).length > 12"
            class="badge badge-ghost badge-sm"
          >
            +{{ chipsFor(sub.id).length - 12 }}
          </span>
        </div>
        <div
          v-if="sub.userinfo && (sub.userinfo.total ?? 0) > 0"
          class="mt-2"
        >
          <progress
            class="progress progress-primary w-full"
            :value="(sub.userinfo.upload ?? 0) + (sub.userinfo.download ?? 0)"
            :max="sub.userinfo.total ?? 0"
          />
          <p class="text-base-content/50 mt-1 text-xs">
            {{ prettyBytesHelper((sub.userinfo.upload ?? 0) + (sub.userinfo.download ?? 0)) }} /
            {{ prettyBytesHelper(sub.userinfo.total ?? 0) }}
            <template v-if="(sub.userinfo.expire ?? 0) > 0">
              · {{ t('panelSubsExpire') }}:
              {{ new Date((sub.userinfo.expire ?? 0) * 1000).toLocaleDateString() }}
            </template>
          </p>
        </div>
      </div>
    </div>

    <dialog
      :class="qrOpen ? 'modal-open' : ''"
      class="modal"
    >
      <div class="modal-box">
        <h3 class="text-lg font-medium">{{ t('panelSubsQr') }}</h3>
        <div
          class="mt-4 grid place-items-center"
          v-html="qrSvg"
        />
        <p class="text-base-content/50 mt-3 truncate font-mono text-xs">{{ qrUrl }}</p>
        <div class="modal-action">
          <button
            class="btn btn-sm"
            @click="qrOpen = false"
          >
            {{ t('close') }}
          </button>
          <button
            class="btn btn-primary btn-sm"
            @click="copyQr"
          >
            {{ t('panelSubsCopyUrl') }}
          </button>
        </div>
      </div>
      <div
        class="modal-backdrop"
        @click="qrOpen = false"
      />
    </dialog>
  </div>
</template>

<script setup lang="ts">
import {
  assertPanelSuccess,
  addSubscription,
  applySubscriptions,
  deleteSubscription,
  fetchSubNodes,
  fetchSubscriptions,
  panelErrorMessage,
  scheduleSubscription,
  updateAllSubscriptions,
  updateSubscription,
  type Subscription,
} from '@/api/panel'
import { showNotification } from '@/helper/notification'
import { prettyBytesHelper, fromNow } from '@/helper/utils'
import { renderSVG } from 'uqr'
import { useI18n } from 'vue-i18n'
import { onMounted, ref } from 'vue'

const { t } = useI18n()
const subs = ref<Subscription[]>([])
const loading = ref(true)
const busy = ref(false)
const formName = ref('')
const formUrl = ref('')
const chipsCache = ref<Record<string, Array<{ label: string; type: string }>>>({})
const qrOpen = ref(false)
const qrUrl = ref('')
const qrSvg = ref('')

const chipsFor = (id: string) => chipsCache.value[id] ?? []

const toggleChips = async (sub: Subscription) => {
  if (chipsFor(sub.id).length) {
    const next = { ...chipsCache.value }
    delete next[sub.id]
    chipsCache.value = next
    return
  }
  try {
    const { data } = await fetchSubNodes(sub.id)
    chipsCache.value = {
      ...chipsCache.value,
      [sub.id]: (data.nodes ?? []).map((node) => ({
        label: String(node.tag ?? node.name ?? '?'),
        type: String(node.type ?? ''),
      })),
    }
  } catch (err: unknown) {
    showNotification({
      content: `${t('panelActionFailed')}: ${panelErrorMessage(err)}`,
      type: 'alert-error',
      timeout: 6000,
    })
  }
}

const showQr = (sub: Subscription) => {
  qrUrl.value = sub.url
  qrSvg.value = renderSVG(sub.url, { border: 1 })
  qrOpen.value = true
}

const copyQr = async () => {
  await navigator.clipboard.writeText(qrUrl.value)
  showNotification({ content: t('panelSubsCopied'), type: 'alert-success' })
}

const setEnabled = async (sub: Subscription, enabled: boolean) => {
  await guard(
    () => scheduleSubscription(sub.id, sub.update_interval, enabled),
    t('panelSubsScheduled'),
  )
}

const reload = async () => {
  loading.value = true
  try {
    const { data } = await fetchSubscriptions()
    subs.value = data.subscriptions ?? []
  } finally {
    loading.value = false
  }
}

const guard = async (action: () => Promise<unknown>, successText: string) => {
  busy.value = true
  try {
    const response = await action()
    if (response && typeof response === 'object' && 'data' in response) assertPanelSuccess(response as { data: unknown })
    showNotification({ content: successText, type: 'alert-success' })
    await reload()
  } catch (err: unknown) {
    showNotification({
      content: `${t('panelActionFailed')}: ${panelErrorMessage(err)}`,
      type: 'alert-error',
      timeout: 6000,
    })
  } finally {
    busy.value = false
  }
}

const add = () => {
  const url = formUrl.value.trim()
  if (!url) return
  return guard(
    () => addSubscription({ name: formName.value.trim(), url }),
    t('panelSubsAdded'),
  ).then(() => {
    formName.value = ''
    formUrl.value = ''
  })
}

const update = (sub: Subscription) => guard(() => updateSubscription(sub.id), t('panelSubsUpdated'))

const remove = (sub: Subscription) => guard(() => deleteSubscription(sub.id), t('panelSubsDeleted'))

const schedule = (sub: Subscription, event: Event) =>
  guard(
    () => scheduleSubscription(sub.id, Number((event.target as HTMLSelectElement).value)),
    t('panelSubsScheduled'),
  )

const updateAll = () => guard(() => updateAllSubscriptions(), t('panelSubsUpdatedAll'))

const apply = () => guard(() => applySubscriptions(), t('panelSubsApplied'))

onMounted(reload)
</script>
