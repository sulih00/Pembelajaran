<script setup lang="ts">
import AppShell from '~/components/layout/AppShell.vue'
import AttemptRecorder from '~/components/learning/AttemptRecorder.vue'
import ExerciseFeed from '~/components/learning/ExerciseFeed.vue'
import { useBackendFallbacks } from '~/composables/useBackendFallbacks'

const { exercisesBySlug } = useBackendFallbacks()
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
            <span>ba</span>
            <span>bi</span>
            <span>bu</span>
            <span>be</span>
            <span>bo</span>
          </div>
          <p class="section-copy">Struktur halaman ini siap untuk tombol audio, latihan pilih gambar, dan pelacakan progres membaca.</p>
          <AttemptRecorder exercise-id="ex-read-ba" button-label="Rekam Latihan Membaca" />
        </article>

        <article class="glass section-card">
          <ExerciseFeed slug="membaca" :fallback-exercises="exercisesBySlug.membaca" />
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

.syllables span {
  min-width: 68px;
  min-height: 68px;
  display: grid;
  place-items: center;
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.72);
  font-size: 1.45rem;
  font-weight: 900;
}
</style>
