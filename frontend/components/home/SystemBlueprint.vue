<script setup lang="ts">
defineProps<{
  backendAreas: { title: string; description: string }[]
}>()
</script>

<template>
  <section class="shell section">
    <div class="grid-two">
      <article class="glass section-card">
        <h2 class="section-title">Kerangka Sistem</h2>
        <p class="section-copy">
          Fondasi awal dibagi menjadi pengalaman anak di frontend, API backend yang modular, dan
          integrasi Supabase serta storage media untuk hasil belajar.
        </p>

        <div class="stack-map">
          <div class="stack-box">
            <strong>Frontend Nuxt</strong>
            <span>Beranda, aktivitas, dashboard orang tua, gamifikasi</span>
          </div>
          <div class="stack-arrow">↓</div>
          <div class="stack-box">
            <strong>Backend Go</strong>
            <span>Auth, children, learning tracks, attempts, rewards, media</span>
          </div>
          <div class="stack-arrow">↓</div>
          <div class="stack-box">
            <strong>Supabase + R2</strong>
            <span>PostgreSQL untuk data belajar dan object storage untuk aset hasil</span>
          </div>
        </div>
      </article>

      <article class="glass section-card">
        <h2 class="section-title">Area Backend</h2>
        <div class="backend-grid">
          <div v-for="area in backendAreas" :key="area.title" class="backend-card">
            <strong>{{ area.title }}</strong>
            <p>{{ area.description }}</p>
          </div>
        </div>
      </article>
    </div>
  </section>
</template>

<style scoped>
.section {
  padding: 18px 0;
}

.stack-map {
  display: grid;
  gap: 12px;
  margin-top: 20px;
}

.stack-box {
  padding: 18px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.7);
  display: grid;
  gap: 8px;
}

.stack-box strong,
.backend-card strong {
  font-size: 1.1rem;
}

.stack-box span,
.backend-card p {
  color: var(--muted);
  line-height: 1.6;
  margin: 0;
}

.stack-arrow {
  text-align: center;
  font-size: 1.6rem;
  font-weight: 900;
  color: var(--berry);
}

.backend-grid {
  display: grid;
  gap: 14px;
  margin-top: 18px;
}

.backend-card {
  padding: 16px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.6);
}
</style>
