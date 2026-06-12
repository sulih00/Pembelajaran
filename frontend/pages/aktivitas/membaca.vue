<script setup lang="ts">
import { computed, ref } from 'vue'
import AppShell from '~/components/layout/AppShell.vue'
import AttemptHistory from '~/components/learning/AttemptHistory.vue'
import AttemptRecorder from '~/components/learning/AttemptRecorder.vue'
import ExerciseFeed from '~/components/learning/ExerciseFeed.vue'
import { useBackendFallbacks } from '~/composables/useBackendFallbacks'

const { exercisesBySlug } = useBackendFallbacks()
const selectedExerciseId = ref('')
const historyRef = ref<{ refresh: () => Promise<void> } | null>(null)
const syllables = ['ba', 'bi', 'bu', 'be', 'bo']
const activeSyllable = ref('ba')
const listenCount = ref(0)

const readingPayload = computed(() => {
  const score = Math.min(100, 40 + listenCount.value * 12)
  return {
    score,
    stars_earned: Math.min(5, Math.max(1, Math.round(score / 20))),
    duration_seconds: Math.max(5, listenCount.value * 5),
    completed: listenCount.value > 0
  }
})

const chooseSyllable = (syllable: string) => {
  activeSyllable.value = syllable
  listenCount.value += 1
}

const handleAttemptSaved = () => {
  historyRef.value?.refresh()
}
</script>

<template>
  <AppShell
    title="Belajar Membaca"
    subtitle="Halaman ini menjadi tempat vokal, konsonan, suku kata, kata sederhana, dan audio pelafalan."
  >
    <section class="shell section">
      <div class="grid-two">
        <article class="glass section-card">
          <h2 class="section-title">Suku Kata Dasar</h2>
          <div class="syllables">
            <button
              v-for="syllable in syllables"
              :key="syllable"
              type="button"
              :class="{ active: activeSyllable === syllable }"
              @click="chooseSyllable(syllable)"
            >
              {{ syllable }}
            </button>
          </div>
          <p class="section-copy">Klik suku kata untuk latihan fokus. Attempt akan merekam interaksi yang dipilih user pada sesi membaca aktif.</p>
          <div class="reader-status">
            <span class="pill">Fokus {{ activeSyllable.toUpperCase() }}</span>
            <span class="pill">{{ listenCount }} interaksi</span>
          </div>
          <AttemptRecorder
            :exercise-id="selectedExerciseId"
            exercise-slug="membaca"
            fallback-exercise-id="ex-read-ba"
            button-label="Rekam Latihan Membaca"
            :payload="readingPayload"
            @saved="handleAttemptSaved"
          />
        </article>

        <article class="glass section-card">
          <ExerciseFeed
            v-model:selected-exercise-id="selectedExerciseId"
            slug="membaca"
            :fallback-exercises="exercisesBySlug.membaca"
          />
        </article>
      </div>

      <div class="lower-grid">
        <article class="glass section-card">
          <AttemptHistory
            ref="historyRef"
            :exercise-id="selectedExerciseId"
            title="Riwayat Membaca dari Endpoint"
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

.syllables {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin: 18px 0;
}

.syllables button {
  min-width: 68px;
  min-height: 68px;
  display: grid;
  place-items: center;
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.72);
  font-size: 1.45rem;
  font-weight: 900;
  border: 0;
  cursor: pointer;
}

.syllables button.active {
  outline: 3px solid var(--mint);
}

.reader-status,
.lower-grid {
  margin-top: 18px;
}

.reader-status {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}
</style>
