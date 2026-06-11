<script setup lang="ts">
import { computed } from 'vue'
import { useApi } from '~/composables/useApi'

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

const { apiFetch } = useApi()

const { data, pending } = await useAsyncData(`exercises-${props.slug}`, async () => {
  try {
    return await apiFetch<{ exercises: Exercise[] }>(`/learning/tracks/${props.slug}/exercises`)
  } catch {
    return { exercises: props.fallbackExercises }
  }
})

const exercises = computed(() => data.value?.exercises ?? props.fallbackExercises)
</script>

<template>
  <section class="exercise-section">
    <div class="exercise-head">
      <h2 class="section-title">Daftar Latihan</h2>
      <span class="pill">{{ pending ? 'Memuat...' : `${exercises.length} latihan` }}</span>
    </div>

    <div class="exercise-list">
      <article v-for="exercise in exercises" :key="exercise.id" class="exercise-card">
        <strong>{{ exercise.title }}</strong>
        <span>Jenis {{ exercise.kind }} • Level {{ exercise.difficulty }}</span>
      </article>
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
  padding: 16px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.64);
  display: grid;
  gap: 6px;
}

.exercise-card span {
  color: var(--muted);
  font-weight: 800;
}
</style>
