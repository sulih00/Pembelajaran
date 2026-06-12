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
const targetCount = ref(3)
const countedItems = ref(0)

const countingPayload = computed(() => {
  const accuracy = Math.max(0, 100 - Math.abs(targetCount.value - countedItems.value) * 25)
  return {
    score: accuracy,
    stars_earned: Math.min(5, Math.max(1, Math.round(accuracy / 20))),
    duration_seconds: Math.max(5, countedItems.value * 4),
    completed: countedItems.value > 0
  }
})

const resetCounting = () => {
  countedItems.value = 0
}

const handleAttemptSaved = () => {
  historyRef.value?.refresh()
}
</script>

<template>
  <AppShell
    title="Belajar Berhitung"
    subtitle="Halaman ini disiapkan untuk modul angka, hitung benda, penjumlahan, pengurangan, dan drag-and-drop."
  >
    <section class="shell section">
      <div class="grid-two">
        <article class="glass section-card">
          <h2 class="section-title">Studio Berhitung</h2>
          <p class="section-copy">Pilih target angka lalu tekan buah sampai jumlahnya sesuai. Skor attempt diambil dari akurasi hitungan user.</p>
          <div class="counter-panel">
            <label class="counter-label">
              <span>Target angka</span>
              <select v-model.number="targetCount">
                <option v-for="value in [1, 2, 3, 4, 5]" :key="value" :value="value">{{ value }}</option>
              </select>
            </label>
            <div class="counter-score">
              <strong>{{ countedItems }}</strong>
              <span>benda dipilih</span>
            </div>
          </div>
          <div class="token-row">
            <button v-for="item in ['🍎', '🍌', '🍐', '🍊', '🍓']" :key="item" type="button" @click="countedItems += 1">{{ item }}</button>
          </div>
          <div class="action-row">
            <span class="pill">Akurasi {{ countingPayload.score }}</span>
            <button class="cta cta-secondary" @click="resetCounting">Ulangi Hitungan</button>
          </div>
        </article>

        <article class="glass section-card">
          <ExerciseFeed
            v-model:selected-exercise-id="selectedExerciseId"
            slug="berhitung"
            :fallback-exercises="exercisesBySlug.berhitung"
          />
          <div class="recorder">
            <AttemptRecorder
              :exercise-id="selectedExerciseId"
              exercise-slug="berhitung"
              fallback-exercise-id="ex-count-apples"
              button-label="Rekam Hasil Berhitung"
              :payload="countingPayload"
              @saved="handleAttemptSaved"
            />
          </div>
        </article>
      </div>

      <div class="lower-grid">
        <article class="glass section-card">
          <AttemptHistory
            ref="historyRef"
            :exercise-id="selectedExerciseId"
            title="Riwayat Berhitung dari Endpoint"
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

.token-row {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  margin-top: 18px;
}

.token-row button {
  min-width: 64px;
  min-height: 64px;
  display: grid;
  place-items: center;
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.72);
  font-size: 1.8rem;
  font-weight: 900;
  border: 0;
  cursor: pointer;
}

.counter-panel,
.action-row {
  display: flex;
  justify-content: space-between;
  gap: 14px;
  align-items: center;
  flex-wrap: wrap;
  margin-top: 18px;
}

.counter-label {
  display: grid;
  gap: 8px;
  color: var(--muted);
  font-weight: 800;
}

.counter-label select {
  border: 0;
  border-radius: 14px;
  padding: 10px 14px;
  background: rgba(255, 255, 255, 0.8);
}

.counter-score {
  min-width: 110px;
  padding: 14px 18px;
  border-radius: 18px;
  background: rgba(255, 255, 255, 0.72);
  display: grid;
  text-align: center;
}

.counter-score strong {
  font-size: 2rem;
  font-family: var(--font-display);
}

.counter-score span {
  color: var(--muted);
  font-weight: 800;
}

.recorder,
.lower-grid {
  margin-top: 18px;
}
</style>
