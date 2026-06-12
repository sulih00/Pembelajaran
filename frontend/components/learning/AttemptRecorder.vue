<script setup lang="ts">
import { computed, ref } from 'vue'
import { useApi } from '~/composables/useApi'
import { useBackendMode } from '~/composables/useBackendMode'
import { useBackendFallbacks } from '~/composables/useBackendFallbacks'
import { useChildrenContext } from '~/composables/useChildrenContext'

type AttemptPayload = {
  score?: number
  stars_earned?: number
  duration_seconds?: number
  completed?: boolean
}

type AttemptResponse = {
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
  exerciseSlug?: string
  fallbackExerciseId?: string
  buttonLabel?: string
  payload?: AttemptPayload
}>()

const emit = defineEmits<{
  saved: [attempt: AttemptResponse]
}>()

const { apiFetch } = useApi()
const { backendFallbacksEnabled } = useBackendMode()
const { exercisesBySlug } = useBackendFallbacks()
const { activeChildId, activeChild } = await useChildrenContext()
const state = ref<'idle' | 'saving' | 'saved' | 'fallback'>('idle')
const lastAttempt = ref<AttemptResponse | null>(null)

type ExerciseResponse = {
  exercises: {
    id: string
    title: string
    difficulty: number
    kind: string
  }[]
}

const resolvedChildId = computed(() => props.childId || activeChildId.value)
const fallbackExercises = computed(() => {
  if (!props.exerciseSlug) {
    return []
  }

  return exercisesBySlug[props.exerciseSlug] || []
})
const { data: exercisesData } = await useAsyncData(
  () => `attempt-recorder-${props.exerciseSlug || props.exerciseId || 'manual'}`,
  async () => {
    if (!props.exerciseSlug || props.exerciseId) {
      return { exercises: [] }
    }

    try {
      return await apiFetch<ExerciseResponse>(`/learning/tracks/${props.exerciseSlug}/exercises`)
    } catch {
      if (!backendFallbacksEnabled.value) {
        throw new Error(`exercise options unavailable for ${props.exerciseSlug}`)
      }

      return { exercises: fallbackExercises.value }
    }
  }
)
const resolvedExerciseId = computed(() => {
  if (props.exerciseId) {
    return props.exerciseId
  }

  return exercisesData.value?.exercises?.[0]?.id || props.fallbackExerciseId || fallbackExercises.value[0]?.id || ''
})
const resolvedPayload = computed(() => ({
  score: props.payload?.score ?? 80,
  stars_earned: props.payload?.stars_earned ?? 3,
  duration_seconds: props.payload?.duration_seconds ?? 120,
  completed: props.payload?.completed ?? true
}))

const submitAttempt = async () => {
  if (!resolvedChildId.value) {
    state.value = 'fallback'
    return
  }

  if (!resolvedExerciseId.value) {
    state.value = 'fallback'
    return
  }

  state.value = 'saving'

  try {
    const response = await apiFetch<AttemptResponse>('/exercise-attempts', {
      method: 'POST',
      body: {
        child_id: resolvedChildId.value,
        exercise_id: resolvedExerciseId.value,
        score: resolvedPayload.value.score,
        stars_earned: resolvedPayload.value.stars_earned,
        duration_seconds: resolvedPayload.value.duration_seconds,
        completed: resolvedPayload.value.completed
      }
    })
    lastAttempt.value = response
    emit('saved', response)
    state.value = 'saved'
  } catch {
    state.value = 'fallback'
  }
}

const statusText = computed(() => {
  if (state.value === 'saved') {
    return `Latihan berhasil direkam ke backend${lastAttempt.value?.id ? ` (${lastAttempt.value.id})` : ''}.`
  }

  if (state.value === 'fallback') {
    return 'Backend belum siap, tapi alur tombol sudah terhubung.'
  }

  if (state.value === 'saving') {
    return 'Menyimpan latihan...'
  }

  if (!resolvedChildId.value) {
    return 'Pilih profil anak dulu sebelum merekam latihan.'
  }

  if (!resolvedExerciseId.value) {
    return 'Latihan belum tersedia dari katalog backend.'
  }

  return `Siap merekam hasil latihan untuk ${activeChild.value?.full_name || 'anak aktif'}.`
})
</script>

<template>
  <div class="attempt-box">
    <button class="cta cta-primary" :disabled="state === 'saving'" @click="submitAttempt">
      {{ buttonLabel || 'Rekam Latihan' }}
    </button>
    <span>{{ statusText }}</span>
  </div>
</template>

<style scoped>
.attempt-box {
  display: grid;
  gap: 10px;
}

.attempt-box span {
  color: var(--muted);
  font-weight: 800;
}
</style>
