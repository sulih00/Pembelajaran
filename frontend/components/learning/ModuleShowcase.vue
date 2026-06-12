<script setup lang="ts">
defineProps<{
  modules: {
    id: string
    title: string
    summary: string
    bullets: string[]
    accent: string
    route: string
    status?: 'live' | 'localhost' | 'next'
  }[]
}>()

const statusLabel = {
  live: 'Siap dipakai',
  localhost: 'Mode localhost',
  next: 'Tahap berikutnya'
}
</script>

<template>
  <section class="shell section">
    <div class="grid-three">
      <article
        v-for="module in modules"
        :key="module.id"
        class="glass section-card module-card"
      >
        <div class="module-head">
          <div class="badge" :style="{ background: module.accent }"></div>
          <span class="status-pill">{{ statusLabel[module.status || 'localhost'] }}</span>
        </div>
        <h2>{{ module.title }}</h2>
        <p>{{ module.summary }}</p>
        <ul>
          <li v-for="bullet in module.bullets" :key="bullet">{{ bullet }}</li>
        </ul>
        <NuxtLink class="cta cta-primary module-link" :to="module.route">Buka Modul</NuxtLink>
      </article>
    </div>
  </section>
</template>

<style scoped>
.section {
  padding: 18px 0;
}

.module-card {
  display: grid;
  gap: 12px;
  align-content: start;
}

.module-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: center;
}

.badge {
  width: 58px;
  height: 58px;
  border-radius: 18px;
}

.status-pill {
  padding: 8px 12px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.76);
  color: var(--muted);
  font-size: 0.78rem;
  font-weight: 900;
}

.module-card h2 {
  margin: 0;
  font-size: 1.45rem;
  font-family: var(--font-display);
}

.module-card p {
  margin: 0;
  color: var(--muted);
  line-height: 1.7;
}

.module-card ul {
  margin: 0;
  padding-left: 18px;
  color: var(--muted);
  line-height: 1.8;
}

.module-link {
  display: inline-flex;
  justify-content: center;
}
</style>
