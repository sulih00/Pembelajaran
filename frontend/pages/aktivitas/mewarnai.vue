<script setup lang="ts">
import { ref } from 'vue'
import AppShell from '~/components/layout/AppShell.vue'
import AttemptHistory from '~/components/learning/AttemptHistory.vue'
import AttemptRecorder from '~/components/learning/AttemptRecorder.vue'
import ColoringStudio from '~/components/learning/ColoringStudio.vue'
import ExerciseFeed from '~/components/learning/ExerciseFeed.vue'
import MediaUploader from '~/components/learning/MediaUploader.vue'
import { useBackendFallbacks } from '~/composables/useBackendFallbacks'

type ColoringStudioRef = {
  exportImageDataUrl: () => string
}

type AttemptResponse = {
  id: string
}

const { exercisesBySlug } = useBackendFallbacks()
const studioRef = ref<ColoringStudioRef | null>(null)
const historyRef = ref<{ refresh: () => Promise<void> } | null>(null)
const latestAttemptId = ref('')
const selectedExerciseId = ref('')
const coloringPayload = ref({
  score: 45,
  stars_earned: 1,
  duration_seconds: 5,
  completed: false
})

const updateColoringPayload = (payload: Record<string, unknown>) => {
  coloringPayload.value = {
    ...coloringPayload.value,
    ...payload
  }
}

const getColoringDataUrl = () => {
  return studioRef.value?.exportImageDataUrl() || ''
}

const handleAttemptSaved = (attempt: AttemptResponse) => {
  latestAttemptId.value = attempt.id
  historyRef.value?.refresh()
}
</script>

<template>
  <AppShell
    title="Mewarnai Interaktif"
    subtitle="Kerangka halaman khusus mewarnai sudah dipisah agar upload hasil, audio, dan galeri bisa dikembangkan tanpa mengganggu modul lain."
  >
    <ColoringStudio ref="studioRef" @metrics="updateColoringPayload" />
    <section class="shell section">
      <div class="grid-two">
        <article class="glass section-card">
          <ExerciseFeed
            v-model:selected-exercise-id="selectedExerciseId"
            slug="mewarnai"
            :fallback-exercises="exercisesBySlug.mewarnai"
          />
        </article>
        <article class="glass section-card">
          <h2 class="section-title">Rekam Aktivitas</h2>
          <p class="section-copy">
            Tombol ini sekarang memakai hasil sesi nyata: jumlah sapuan, durasi, dan skor turunan dari aktivitas mewarnai.
          </p>
          <AttemptRecorder
            :exercise-id="selectedExerciseId"
            exercise-slug="mewarnai"
            fallback-exercise-id="ex-color-animal"
            button-label="Rekam Hasil Mewarnai"
            :payload="coloringPayload"
            @saved="handleAttemptSaved"
          />
          <MediaUploader
            asset-type="coloring-result"
            button-label="Unggah PNG Mewarnai"
            :get-data-url="getColoringDataUrl"
            :exercise-attempt-id="latestAttemptId"
          />
        </article>
      </div>

      <div class="lower-grid">
        <article class="glass section-card">
          <AttemptHistory
            ref="historyRef"
            :exercise-id="selectedExerciseId"
            title="Riwayat Mewarnai dari Endpoint"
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
