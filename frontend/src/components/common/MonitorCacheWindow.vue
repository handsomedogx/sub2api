<template>
  <div class="inline-flex items-center gap-2 text-xs" role="group" :aria-label="t('monitorCommon.cacheRateWindow')" data-testid="monitor-cache-window">
    <span class="text-gray-500 dark:text-gray-400">{{ t('monitorCommon.cacheRateWindow') }}</span>
    <div class="inline-flex rounded-xl border border-gray-200/60 bg-gray-100 p-0.5 dark:border-dark-700/60 dark:bg-dark-800">
      <button
        v-for="option in options"
        :key="option"
        type="button"
        class="rounded-lg px-3 py-1 transition-colors"
        :class="modelValue === option ? 'bg-white font-semibold text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white' : 'text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200'"
        :aria-pressed="modelValue === option"
        :disabled="!loaded || saving"
        :aria-busy="saving"
        :data-testid="`monitor-cache-window-${option}`"
        @click="save(option)"
      >{{ option.toUpperCase() }}</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { onMounted, ref } from 'vue'
import { getSettings, updateSettings } from '@/api/admin/settings'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

type MonitorCacheWindow = '1h' | '24h'
const props = defineProps<{ modelValue: MonitorCacheWindow }>()
const emit = defineEmits<{ 'update:modelValue': [value: MonitorCacheWindow] }>()

const { t } = useI18n()
const appStore = useAppStore()
const loaded = ref(false)
const saving = ref(false)
const options: MonitorCacheWindow[] = ['1h', '24h']

onMounted(async () => {
  try {
    const settings = await getSettings()
    emit('update:modelValue', settings.channel_monitor_cache_window === '24h' ? '24h' : '1h')
    loaded.value = true
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('admin.channelMonitor.loadError')))
  }
})

async function save(value: MonitorCacheWindow) {
  if (!loaded.value || saving.value || value === props.modelValue) return
  saving.value = true
  try {
    const settings = await updateSettings({ channel_monitor_cache_window: value })
    emit('update:modelValue', settings.channel_monitor_cache_window === '24h' ? '24h' : '1h')
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('monitorCommon.cacheWindowSaveFailed')))
  } finally {
    saving.value = false
  }
}
</script>
