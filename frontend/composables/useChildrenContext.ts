import { computed, watch } from 'vue'
import { useApi } from '~/composables/useApi'
import { useBackendFallbacks, type ChildProfile } from '~/composables/useBackendFallbacks'

type ChildrenResponse = {
  children: ChildProfile[]
}

export const useChildrenContext = async () => {
  const { apiFetch } = useApi()
  const { backendFallbacksEnabled } = useBackendMode()
  const { children: fallbackChildren } = useBackendFallbacks()
  const selectedChildId = useState<string>('selected-child-id', () => {
    if (backendFallbacksEnabled.value) {
      return fallbackChildren[0]?.id || ''
    }

    return ''
  })

  const { data, pending, refresh } = await useAsyncData('children-context', async () => {
    try {
      return await apiFetch<ChildrenResponse>('/children')
    } catch {
      if (!backendFallbacksEnabled.value) {
        throw new Error('children endpoint unavailable')
      }

      return { children: fallbackChildren }
    }
  })

  const children = computed(() => {
    if (data.value?.children?.length) {
      return data.value.children
    }

    if (backendFallbacksEnabled.value) {
      return fallbackChildren
    }

    return []
  })

  watch(
    children,
    (list) => {
      if (!selectedChildId.value && list.length) {
        selectedChildId.value = list[0].id
        return
      }

      if (selectedChildId.value && !list.some((child) => child.id === selectedChildId.value) && list.length) {
        selectedChildId.value = list[0].id
      }
    },
    { immediate: true }
  )

  const activeChild = computed(() => {
    return children.value.find((child) => child.id === selectedChildId.value) || children.value[0] || null
  })

  const setActiveChild = (childId: string) => {
    selectedChildId.value = childId
  }

  return {
    children,
    activeChild,
    activeChildId: selectedChildId,
    pending,
    refresh,
    setActiveChild
  }
}
