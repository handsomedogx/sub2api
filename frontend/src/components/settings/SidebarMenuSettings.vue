<template>
  <section class="card" data-testid="sidebar-menu-settings">
    <div class="flex items-center gap-2 border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <h2 id="settings-section-sidebar-menu" tabindex="-1" class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('admin.settings.features.sidebarMenus.title') }}</h2>
      <HelpTooltip :content="t('admin.settings.features.sidebarMenus.hint')" />
    </div>
    <div class="space-y-6 p-6">
      <div class="flex flex-wrap items-center gap-3">
        <input v-model="search" type="search" class="input min-w-0 flex-1 sm:max-w-xs" :placeholder="t('common.search')" :aria-label="t('admin.settings.features.sidebarMenus.search')" />
        <button type="button" class="btn btn-secondary" @click="setAll(true)">{{ t(search.trim() ? 'admin.settings.features.sidebarMenus.showMatches' : 'admin.settings.features.smartOpsSidebar.showAll') }}</button>
        <button type="button" class="btn btn-secondary" @click="setAll(false)">{{ t(search.trim() ? 'admin.settings.features.sidebarMenus.hideMatches' : 'admin.settings.features.smartOpsSidebar.hideAll') }}</button>
      </div>
      <div v-for="group in groups" :key="group.id" class="space-y-3">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ group.label }}</h3>
        <div class="grid gap-x-8 gap-y-4 md:grid-cols-2">
          <div v-for="item in group.items" :key="item.path" class="flex items-center justify-between gap-4">
            <label :for="toggleId(item.path)" class="text-sm text-gray-700 dark:text-gray-300">{{ item.label }}</label>
            <Toggle :id="toggleId(item.path)" :data-menu-path="item.path" :aria-label="`${group.label} · ${item.label}`" :model-value="isVisible(item.path)" @update:model-value="setVisible(item.path, $event)" />
          </div>
        </div>
      </div>
      <div class="flex items-center justify-between border-t border-gray-100 pt-4 text-sm text-gray-500 dark:border-dark-700 dark:text-gray-400">
        <span>{{ t('nav.settings') }}</span>
        <span>{{ t('admin.settings.features.sidebarMenus.alwaysVisible') }}</span>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Toggle from '@/components/common/Toggle.vue'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import { SIDEBAR_MENU_GROUPS } from '@/constants/sidebarMenus'
import { SMART_OPS_MENU_ITEMS } from '@/constants/smartOpsMenu'
import { getCustomMenuLabel } from '@/utils/customMenu'
import type { CustomMenuItem } from '@/types'

const props = defineProps<{ modelValue: string[]; smartOpsHidden: string[]; customMenus: CustomMenuItem[] }>()
const emit = defineEmits<{ 'update:modelValue': [value: string[]]; 'update:smartOpsHidden': [value: string[]] }>()
const { t, locale } = useI18n()
const search = ref('')
const legacyPaths = new Set<string>(SMART_OPS_MENU_ITEMS.map(item => item.path))
const catalog = computed(() => [
  ...SIDEBAR_MENU_GROUPS.map(group => ({ ...group, label: t(group.label), items: group.items.map(item => ({ path: item.path, label: t(item.label) })) })),
  { id: 'custom', label: t('admin.settings.features.sidebarMenus.custom'), items: props.customMenus.map(item => ({ path: `/custom/${item.id}`, label: getCustomMenuLabel(item, locale.value) })) },
])
const groups = computed(() => {
  const query = search.value.trim().toLocaleLowerCase()
  return catalog.value.map(group => ({ ...group, items: group.items.filter(item => !query || `${group.label} ${item.label} ${item.path}`.toLocaleLowerCase().includes(query)) })).filter(group => group.items.length)
})
const toggleId = (path: string) => `sidebar-menu-${encodeURIComponent(path)}`
const isVisible = (path: string) => !props.modelValue.includes(path) && (!legacyPaths.has(path) || !props.smartOpsHidden.includes(path))

function setVisible(path: string, visible: boolean) {
  if (legacyPaths.has(path)) {
    // Clearing both lists also restores imports written through the general API.
    emit('update:smartOpsHidden', visible ? props.smartOpsHidden.filter(item => item !== path) : [...new Set([...props.smartOpsHidden, path])])
    if (visible) emit('update:modelValue', props.modelValue.filter(item => item !== path))
  } else {
    emit('update:modelValue', visible ? props.modelValue.filter(item => item !== path) : [...new Set([...props.modelValue, path])])
  }
}
function setAll(visible: boolean) {
  const paths = groups.value.flatMap(group => group.items.map(item => item.path))
  const selected = new Set(paths)
  emit('update:modelValue', visible ? props.modelValue.filter(path => !selected.has(path)) : [...new Set([...props.modelValue, ...paths.filter(path => !legacyPaths.has(path))])])
  emit('update:smartOpsHidden', visible ? props.smartOpsHidden.filter(path => !selected.has(path)) : [...new Set([...props.smartOpsHidden, ...paths.filter(path => legacyPaths.has(path))])])
}
</script>
