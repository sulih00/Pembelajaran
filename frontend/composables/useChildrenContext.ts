import { computed, watch } from 'vue'
import { useApi } from '~/composables/useApi'
import { useBackendFallbacks, type ChildProfile } from '~/composables/useBackendFallbacks'

type ChildrenResponse = {
  children: ChildProfile[]
}

export const useChildrenContext = async () => {
  const { apiFetch } = useApi()
  const { children: fallbackChildren } = useBackendFallbacks()
  const selectedChildId = useState<string>('selected-child-id', () => fallbackChildren[0]?.id || '')

  const { data, pending, refresh } = await useAsyncData('children-context', async () => {
    try {
      return await apiFetch<ChildrenResponse>('/children')
    } catch {
      return { children: fallbackChildren }
    }
  })

  const children = computed(() => data.value?.children?.length ? data.value.children : fallbackChildren)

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
