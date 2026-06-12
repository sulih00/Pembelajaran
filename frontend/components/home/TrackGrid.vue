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
        <span class="eyebrow">Aktivitas Utama</span>
        <h2 class="section-title">Zona belajar yang bisa diuji sekarang</h2>
      </div>
      <p class="section-copy">
        Setiap kartu sudah diberi domain, jenjang, dan status delivery supaya kita mudah memisahkan
        mana yang benar-benar siap di localhost dan mana yang masih butuh backend lebih dalam.
      </p>
    </div>

    <div class="track-grid">
      <article
        v-for="track in tracks"
        :key="track.id"
        class="track glass section-card"
      >
        <div class="track-head">
          <div class="icon-wrap" :style="{ background: track.accent }"></div>
          <div class="track-meta">
            <span>{{ track.domain }}</span>
            <strong>{{ track.title }}</strong>
          </div>
        </div>

        <p>{{ track.description }}</p>

        <div class="track-tags">
          <span>{{ track.stage }}</span>
          <span>{{ track.delivery }}</span>
          <span>{{ track.stars }} bintang</span>
        </div>

        <footer>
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
  display: grid;
  grid-template-columns: 1.1fr 0.9fr;
  gap: 24px;
  align-items: end;
  margin-bottom: 18px;
}

.eyebrow {
  display: inline-flex;
  color: var(--muted);
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  font-weight: 900;
}

.track-grid {
  display: grid;
  gap: 18px;
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.track {
  position: relative;
  overflow: hidden;
  display: grid;
  gap: 16px;
  align-content: start;
}

.track::after {
  content: "";
  position: absolute;
  inset: auto -24px -24px auto;
  width: 160px;
  height: 160px;
  border-radius: 999px;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.12), rgba(255, 255, 255, 0.42));
}

.track-head {
  display: flex;
  gap: 14px;
  align-items: center;
}

.icon-wrap {
  width: 66px;
  height: 66px;
  border-radius: 20px;
  flex: 0 0 auto;
}

.track-meta {
  display: grid;
  gap: 4px;
}

.track-meta span,
.track p {
  color: var(--muted);
}

.track-meta span {
  font-weight: 900;
  font-size: 0.82rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.track-meta strong {
  font-size: 1.55rem;
  font-family: var(--font-display);
}

.track p {
  margin: 0;
  line-height: 1.7;
}

.track-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.track-tags span,
footer a {
  padding: 10px 14px;
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.78);
  font-weight: 800;
}

footer {
  display: flex;
  justify-content: flex-end;
}

@media (max-width: 960px) {
  .heading,
  .track-grid {
    grid-template-columns: 1fr;
  }
}
</style>
