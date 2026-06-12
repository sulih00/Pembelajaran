<script setup lang="ts">
import { computed } from 'vue'
import { useApi } from '~/composables/useApi'
import { useBackendMode } from '~/composables/useBackendMode'
import { useBackendFallbacks } from '~/composables/useBackendFallbacks'
import { useChildrenContext } from '~/composables/useChildrenContext'

type AttemptItem = {
  id: string
  child_id: string
  exercise_id: string
  score: number
  stars_earned: number
  duration_seconds: number
  status: string
}

const props = defineProps<{
  childId?: string
  exerciseId?: string
  title?: string
}>()

const { apiFetch } = useApi()
const { backendFallbacksEnabled } = useBackendMode()
const { getActivities } = useBackendFallbacks()
const { activeChildId } = await useChildrenContext()

const resolvedChildId = computed(() => props.childId || activeChildId.value)

const { data, refresh } = await useAsyncData(
  `attempt-history-${resolvedChildId.value || 'none'}-${props.exerciseId || 'all'}`,
  async () => {
    if (!resolvedChildId.value) {
      return { attempts: [] as AttemptItem[] }
    }

    try {
      return await apiFetch<{ attempts: AttemptItem[] }>(`/children/${resolvedChildId.value}/exercise-attempts`)
    } catch {
      if (!backendFallbacksEnabled.value) {
        throw new Error('attempt history unavailable')
      }

      return {
        attempts: getActivities(resolvedChildId.value)
      }
    }
  },
  { watch: [resolvedChildId, () => props.exerciseId] }
)

const attempts = computed(() => {
  const items = data.value?.attempts || []
  if (!props.exerciseId) {
    return items
  }

  return items.filter((attempt) => attempt.exercise_id === props.exerciseId)
})

defineExpose({
  refresh
})
</script>

<template>
  <section class="history-box">
    <div class="history-head">
      <h3>{{ title || 'Riwayat Attempt' }}</h3>
      <span class="pill">{{ attempts.length }} data</span>
    </div>

    <div v-if="attempts.length" class="history-list">
      <article v-for="attempt in attempts" :key="attempt.id" class="history-card">
        <strong>{{ attempt.exercise_id }}</strong>
        <span>Skor {{ attempt.score }} • {{ attempt.stars_earned }} bintang • {{ attempt.duration_seconds }} detik</span>
        <small>Status {{ attempt.status }} • {{ attempt.id }}</small>
      </article>
    </div>

    <p v-else class="history-empty">
      Belum ada hasil yang tersimpan untuk latihan ini.
    </p>
  </section>
</template>

<style scoped>
.history-box {
  display: grid;
  gap: 14px;
}

.history-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: center;
  flex-wrap: wrap;
}

.history-head h3 {
  margin: 0;
  font-size: 1rem;
}

.history-list {
  display: grid;
  gap: 12px;
}

.history-card {
  padding: 14px 16px;
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.66);
  display: grid;
  gap: 6px;
}

.history-card span,
.history-card small,
.history-empty {
  color: var(--muted);
  font-weight: 800;
}

.history-empty {
  margin: 0;
}
</style>
