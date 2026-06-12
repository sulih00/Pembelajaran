<script setup lang="ts">
import { computed, watch } from 'vue'
import { useApi } from '~/composables/useApi'
import { useBackendMode } from '~/composables/useBackendMode'

type Exercise = {
  id: string
  track_slug?: string
  title: string
  difficulty: number
  kind: string
}

const props = defineProps<{
  slug: string
  fallbackExercises: Exercise[]
}>()

const selectedExerciseId = defineModel<string>('selectedExerciseId', { default: '' })
const { apiFetch } = useApi()
const { backendFallbacksEnabled } = useBackendMode()

const { data, pending } = await useAsyncData(`exercises-${props.slug}`, async () => {
  try {
    return await apiFetch<{ exercises: Exercise[] }>(`/learning/tracks/${props.slug}/exercises`)
  } catch {
    if (!backendFallbacksEnabled.value) {
      throw new Error(`exercise feed unavailable for ${props.slug}`)
    }

    return { exercises: props.fallbackExercises }
  }
})

const exercises = computed(() => {
  if (data.value?.exercises) {
    return data.value.exercises
  }

  if (backendFallbacksEnabled.value) {
    return props.fallbackExercises
  }

  return []
})

watch(
  exercises,
  (items) => {
    if (!items.length) {
      selectedExerciseId.value = ''
      return
    }

    const stillExists = items.some((exercise) => exercise.id === selectedExerciseId.value)
    if (!stillExists) {
      selectedExerciseId.value = items[0].id
    }
  },
  { immediate: true }
)
</script>

<template>
  <section class="exercise-section">
    <div class="exercise-head">
      <h2 class="section-title">Daftar Latihan</h2>
      <span class="pill">{{ pending ? 'Memuat...' : `${exercises.length} latihan` }}</span>
    </div>

    <div class="exercise-list">
      <button
        v-for="exercise in exercises"
        :key="exercise.id"
        type="button"
        class="exercise-card"
        :class="{ active: exercise.id === selectedExerciseId }"
        @click="selectedExerciseId = exercise.id"
      >
        <strong>{{ exercise.title }}</strong>
        <span>Jenis {{ exercise.kind }} • Level {{ exercise.difficulty }}</span>
      </button>
    </div>
  </section>
</template>

<style scoped>
.exercise-section {
  display: grid;
  gap: 16px;
}

.exercise-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: center;
  flex-wrap: wrap;
}

.exercise-list {
  display: grid;
  gap: 14px;
}

.exercise-card {
  border: 0;
  text-align: left;
  padding: 16px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.64);
  display: grid;
  gap: 6px;
  cursor: pointer;
  transition: transform 160ms ease, box-shadow 160ms ease, outline-color 160ms ease;
}

.exercise-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-soft);
}

.exercise-card.active {
  outline: 3px solid var(--mint);
}

.exercise-card span {
  color: var(--muted);
  font-weight: 800;
}
</style>
