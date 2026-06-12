<script setup lang="ts">
import { ref } from 'vue'
import AppShell from '~/components/layout/AppShell.vue'
import AttemptHistory from '~/components/learning/AttemptHistory.vue'
import AttemptRecorder from '~/components/learning/AttemptRecorder.vue'
import ExerciseFeed from '~/components/learning/ExerciseFeed.vue'
import MediaUploader from '~/components/learning/MediaUploader.vue'
import TracingStudio from '~/components/learning/TracingStudio.vue'
import { useBackendFallbacks } from '~/composables/useBackendFallbacks'

type TracingStudioRef = {
  exportImageDataUrl: () => string
}

type AttemptResponse = {
  id: string
}

const { exercisesBySlug } = useBackendFallbacks()
const studioRef = ref<TracingStudioRef | null>(null)
const historyRef = ref<{ refresh: () => Promise<void> } | null>(null)
const latestAttemptId = ref('')
const selectedExerciseId = ref('')
const tracingPayload = ref({
  score: 40,
  stars_earned: 1,
  duration_seconds: 5,
  completed: false
})

const updateTracingPayload = (payload: Record<string, unknown>) => {
  tracingPayload.value = {
    ...tracingPayload.value,
    ...payload
  }
}

const getTracingDataUrl = () => {
  return studioRef.value?.exportImageDataUrl() || ''
}

const handleAttemptSaved = (attempt: AttemptResponse) => {
  latestAttemptId.value = attempt.id
  historyRef.value?.refresh()
}
</script>

<template>
  <AppShell
    title="Belajar Menulis"
    subtitle="Halaman tracing khusus untuk huruf, angka, dan nantinya kata sederhana serta penilaian yang lebih akurat."
  >
    <TracingStudio ref="studioRef" @metrics="updateTracingPayload" />
    <section class="shell section">
      <div class="grid-two">
        <article class="glass section-card">
          <ExerciseFeed
            v-model:selected-exercise-id="selectedExerciseId"
            slug="menulis"
            :fallback-exercises="exercisesBySlug.menulis"
          />
        </article>
        <article class="glass section-card">
          <h2 class="section-title">Rekam Aktivitas</h2>
          <p class="section-copy">
            Recorder ini sudah memakai skor, progres, dan durasi sesi tracing yang berasal dari kanvas aktif.
          </p>
          <AttemptRecorder
            :exercise-id="selectedExerciseId"
            exercise-slug="menulis"
            fallback-exercise-id="ex-trace-a"
            button-label="Rekam Hasil Tracing"
            :payload="tracingPayload"
            @saved="handleAttemptSaved"
          />
          <MediaUploader
            asset-type="tracing-result"
            button-label="Unggah PNG Tracing"
            :get-data-url="getTracingDataUrl"
            :exercise-attempt-id="latestAttemptId"
          />
        </article>
      </div>

      <div class="lower-grid">
        <article class="glass section-card">
          <AttemptHistory
            ref="historyRef"
            :exercise-id="selectedExerciseId"
            title="Riwayat Tracing dari Endpoint"
          />
        </article>
      </div>
    </section>
  </AppShell>
</template>

<style scoped>
.section {
  padding: 18px 0;
}

.lower-grid {
  margin-top: 18px;
}
</style>
