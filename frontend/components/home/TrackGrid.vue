<script setup lang="ts">
import type { LearningTrack } from '~/composables/useLearningData'

defineProps<{
  tracks: LearningTrack[]
}>()
</script>

<template>
  <section class="shell section">
    <div class="heading">
      <div>
        <h2 class="section-title">Zona Belajar Utama</h2>
        <p class="section-copy">
          Aktivitas dibuat pendek, visual, dan penuh umpan balik agar anak tidak cepat lelah.
        </p>
      </div>
    </div>

    <div class="grid-two">
      <article
        v-for="track in tracks"
        :key="track.id"
        class="track glass section-card"
      >
        <div class="icon-wrap" :style="{ background: track.accent }"></div>
        <h3>{{ track.title }}</h3>
        <p>{{ track.description }}</p>
        <footer>
          <span>{{ track.stars }} bintang tersedia</span>
          <NuxtLink :to="track.route">Buka aktivitas</NuxtLink>
        </footer>
      </article>
    </div>
  </section>
</template>

<style scoped>
.section {
  padding: 18px 0;
}

.heading {
  display: flex;
  justify-content: space-between;
  gap: 20px;
  margin-bottom: 18px;
}

.track {
  position: relative;
  overflow: hidden;
  display: grid;
  gap: 14px;
}

.track::after {
  content: "";
  position: absolute;
  inset: auto -24px -24px auto;
  width: 160px;
  height: 160px;
  border-radius: 999px;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.1), rgba(255, 255, 255, 0.45));
}

.icon-wrap {
  width: 66px;
  height: 66px;
  border-radius: 20px;
}

.track h3 {
  margin: 0;
  font-size: 1.55rem;
  font-family: var(--font-display);
}

.track p {
  margin: 0;
  color: var(--muted);
  line-height: 1.7;
}

.track footer {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  align-items: center;
  font-weight: 800;
}

.track a {
  padding: 10px 14px;
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.78);
}
</style>
