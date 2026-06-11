<script setup lang="ts">
defineProps<{
  modules: {
    id: string
    title: string
    summary: string
    bullets: string[]
    accent: string
  }[]
}>()
</script>

<template>
  <section class="shell section">
    <div class="heading">
      <div>
        <h2 class="section-title">Peta Modul Pembelajaran</h2>
        <p class="section-copy">
          Semua area besar dari README sudah dipetakan sebagai kerangka produk, jadi perbaikan
          berikutnya bisa fokus ke kualitas tiap modul tanpa kehilangan arah sistem.
        </p>
      </div>
    </div>

    <div class="grid-three">
      <article
        v-for="module in modules"
        :key="module.id"
        class="glass section-card module-card"
      >
        <div class="module-badge" :style="{ background: module.accent }"></div>
        <h3>{{ module.title }}</h3>
        <p>{{ module.summary }}</p>
        <ul>
          <li v-for="bullet in module.bullets" :key="bullet">{{ bullet }}</li>
        </ul>
      </article>
    </div>
  </section>
</template>

<style scoped>
.section {
  padding: 18px 0;
}

.heading {
  margin-bottom: 18px;
}

.module-card {
  display: grid;
  gap: 12px;
  align-content: start;
}

.module-badge {
  width: 58px;
  height: 58px;
  border-radius: 18px;
}

.module-card h3 {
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
</style>
