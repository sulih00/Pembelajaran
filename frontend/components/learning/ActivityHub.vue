<script setup lang="ts">
defineProps<{
  modules: {
    id: string
    title: string
    summary: string
    bullets: string[]
    accent: string
    route: string
  }[]
}>()
</script>

<template>
  <section class="shell section">
    <div class="grid-three">
      <article
        v-for="module in modules"
        :key="module.id"
        class="glass section-card module-card"
      >
        <div class="badge" :style="{ background: module.accent }"></div>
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

.badge {
  width: 58px;
  height: 58px;
  border-radius: 18px;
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
