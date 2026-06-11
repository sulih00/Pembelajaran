<script setup lang="ts">
import AppShell from '~/components/layout/AppShell.vue'
import AttemptRecorder from '~/components/learning/AttemptRecorder.vue'
import ExerciseFeed from '~/components/learning/ExerciseFeed.vue'
import { useBackendFallbacks } from '~/composables/useBackendFallbacks'

const { exercisesBySlug } = useBackendFallbacks()
</script>

<template>
  <AppShell
    title="Belajar Berhitung"
    subtitle="Halaman ini disiapkan untuk modul angka, hitung benda, penjumlahan, pengurangan, dan drag-and-drop."
  >
    <section class="shell section">
      <div class="grid-two">
        <article class="glass section-card">
          <h2 class="section-title">Kerangka Modul</h2>
          <p class="section-copy">Target awalnya angka 1-10, hitung benda, dan operasi sederhana berbasis objek visual besar.</p>
          <div class="token-row">
            <span>1</span>
            <span>2</span>
            <span>3</span>
            <span>🍎</span>
            <span>🍌</span>
          </div>
        </article>

        <article class="glass section-card">
          <h2 class="section-title">Langkah Berikutnya</h2>
          <ul class="checklist">
            <li>Tambahkan drag-and-drop ke keranjang hitung</li>
            <li>Hubungkan skor ke `exercise_attempts`</li>
            <li>Tambahkan audio angka dasar</li>
          </ul>
          <div class="recorder">
            <AttemptRecorder exercise-id="ex-count-apples" button-label="Rekam Hasil Berhitung" />
          </div>
        </article>
      </div>

      <div class="lower-grid">
        <article class="glass section-card">
          <ExerciseFeed slug="berhitung" :fallback-exercises="exercisesBySlug.berhitung" />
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

.token-row span {
  min-width: 64px;
  min-height: 64px;
  display: grid;
  place-items: center;
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.72);
  font-size: 1.8rem;
  font-weight: 900;
}

.checklist {
  margin: 0;
  padding-left: 18px;
  color: var(--muted);
  line-height: 1.9;
}

.recorder,
.lower-grid {
  margin-top: 18px;
}
</style>
