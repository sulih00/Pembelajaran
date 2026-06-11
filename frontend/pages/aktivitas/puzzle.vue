<script setup lang="ts">
import AppShell from '~/components/layout/AppShell.vue'
import AttemptRecorder from '~/components/learning/AttemptRecorder.vue'
import ExerciseFeed from '~/components/learning/ExerciseFeed.vue'
import { useBackendFallbacks } from '~/composables/useBackendFallbacks'

const { exercisesBySlug } = useBackendFallbacks()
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
            <span>A</span>
            <span>B</span>
            <span>1</span>
            <span>2</span>
          </div>
        </article>

        <article class="glass section-card">
          <h2 class="section-title">Puzzle Hewan</h2>
          <div class="piece-row">
            <span>🐘</span>
            <span>🦁</span>
            <span>🐢</span>
          </div>
          <div class="recorder">
            <AttemptRecorder exercise-id="ex-puzzle-letter" button-label="Rekam Hasil Puzzle" />
          </div>
        </article>
      </div>

      <div class="lower-grid">
        <article class="glass section-card">
          <ExerciseFeed slug="puzzle" :fallback-exercises="exercisesBySlug.puzzle" />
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

.piece-row span {
  min-width: 72px;
  min-height: 72px;
  display: grid;
  place-items: center;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.72);
  font-size: 1.9rem;
  font-weight: 900;
}

.recorder,
.lower-grid {
  margin-top: 18px;
}
</style>
