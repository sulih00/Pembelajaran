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
const orderedPieces = ['A', 'B', '1', '2']
const assembledPieces = ref<string[]>([])

const addPiece = (piece: string) => {
  if (assembledPieces.value.includes(piece)) {
    return
  }

  assembledPieces.value = [...assembledPieces.value, piece]
}

const resetPuzzle = () => {
  assembledPieces.value = []
}

const puzzlePayload = computed(() => {
  const matches = assembledPieces.value.filter((piece, index) => orderedPieces[index] === piece).length
  const score = Math.min(100, matches * 25)

  return {
    score,
    stars_earned: Math.min(5, Math.max(1, Math.round(score / 20))),
    duration_seconds: Math.max(5, assembledPieces.value.length * 6),
    completed: assembledPieces.value.length > 0
  }
})

const handleAttemptSaved = () => {
  historyRef.value?.refresh()
}
</script>

<template>
  <AppShell
    title="Puzzle Edukasi"
    subtitle="Halaman puzzle dipisah agar nanti kita bisa menambah drag-and-snap, level kesulitan, dan aset hewan tanpa mencampur modul lain."
  >
    <section class="shell section">
      <div class="grid-two">
        <article class="glass section-card">
          <h2 class="section-title">Puzzle Huruf dan Angka</h2>
          <div class="piece-row">
            <button v-for="piece in orderedPieces" :key="piece" type="button" @click="addPiece(piece)">{{ piece }}</button>
          </div>
          <div class="assembled-strip">
            <strong>Susunan aktif</strong>
            <span>{{ assembledPieces.join(' - ') || 'belum ada potongan' }}</span>
          </div>
        </article>

        <article class="glass section-card">
          <h2 class="section-title">Puzzle Hewan</h2>
          <div class="piece-row">
            <span>🐘</span>
            <span>🦁</span>
            <span>🐢</span>
          </div>
          <div class="action-row">
            <span class="pill">Skor {{ puzzlePayload.score }}</span>
            <button class="cta cta-secondary" @click="resetPuzzle">Reset Puzzle</button>
          </div>
          <ExerciseFeed
            v-model:selected-exercise-id="selectedExerciseId"
            slug="puzzle"
            :fallback-exercises="exercisesBySlug.puzzle"
          />
          <div class="recorder">
            <AttemptRecorder
              :exercise-id="selectedExerciseId"
              exercise-slug="puzzle"
              fallback-exercise-id="ex-puzzle-letter"
              button-label="Rekam Hasil Puzzle"
              :payload="puzzlePayload"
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
            title="Riwayat Puzzle dari Endpoint"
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

.piece-row {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  margin-top: 18px;
}

.piece-row span,
.piece-row button {
  min-width: 72px;
  min-height: 72px;
  display: grid;
  place-items: center;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.72);
  font-size: 1.9rem;
  font-weight: 900;
}

.piece-row button {
  border: 0;
  cursor: pointer;
}

.recorder,
.lower-grid {
  margin-top: 18px;
}

.assembled-strip,
.action-row {
  margin-top: 18px;
}

.assembled-strip {
  display: grid;
  gap: 6px;
}

.assembled-strip span {
  color: var(--muted);
  font-weight: 800;
}

.action-row {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: center;
  flex-wrap: wrap;
}
</style>
