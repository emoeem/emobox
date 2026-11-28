<template>
  <div class="p-4">
    <div class="mb-4 flex items-center justify-between">
      <h1 class="text-xl font-medium">{{ t('panel-subscriptions') }}</h1>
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
    </div>

    <form
      class="card bg-base-100 border-base-300 mb-4 border p-4"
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
        class="card bg-base-100 border-base-300 border p-4"
      >
        <div class="flex items-center justify-between gap-2">
          <div class="min-w-0">
            <p class="truncate font-medium">{{ sub.name || sub.url }}</p>
            <p class="text-base-content/50 truncate font-mono text-xs">{{ sub.url }}</p>
          </div>
          <div class="flex flex-none gap-1">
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
              · {{ t('panelSubsExpire') }}: {{ new Date((sub.userinfo.expire ?? 0) * 1000).toLocaleDateString() }}
            </template>
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  addSubscription,
  applySubscriptions,
  deleteSubscription,
  fetchSubscriptions,
  scheduleSubscription,
  updateAllSubscriptions,
  updateSubscription,
  type Subscription,
} from '@/api/panel'
import { showNotification } from '@/helper/notification'
import { prettyBytesHelper, fromNow } from '@/helper/utils'
import { panelErrorMessage } from '@/api/panel'
import { useI18n } from 'vue-i18n'
import { onMounted, ref } from 'vue'

const { t } = useI18n()
const subs = ref<Subscription[]>([])
const loading = ref(true)
const busy = ref(false)
const formName = ref('')
const formUrl = ref('')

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
    await action()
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
