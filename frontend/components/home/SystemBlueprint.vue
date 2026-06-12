<script setup lang="ts">
defineProps<{
  backendAreas: { title: string; description: string }[]
}>()
</script>

<template>
  <section class="shell section">
    <div class="grid-two">
      <article class="glass section-card blueprint-card">
        <span class="eyebrow">Arsitektur</span>
        <h2 class="section-title">Frontend boleh maju dulu, tapi kontrak backend tetap jelas</h2>
        <p class="section-copy">
          Mengandalkan Supabase sebagai alasan untuk menunda UI itu terlalu optimistis. Di slice ini,
          kita pakai fallback lokal agar produk tetap bisa diuji sambil menjaga bentuk endpoint, media,
          dan data progres tetap konsisten dengan PostgreSQL.
        </p>

        <div class="stack-map">
          <div class="stack-box">
            <strong>Nuxt 3 Frontend</strong>
            <span>Beranda, aktivitas anak, dashboard orang tua, konteks multi-anak, fallback data.</span>
          </div>
          <div class="stack-arrow">→</div>
          <div class="stack-box">
            <strong>Go REST API</strong>
            <span>Auth, children, dashboard, attempts, media, reward, dan katalog latihan.</span>
          </div>
          <div class="stack-arrow">→</div>
          <div class="stack-box">
            <strong>PostgreSQL + Storage</strong>
            <span>Migrasi SQL, relasi learning records, dan penyimpanan hasil PNG atau audio.</span>
          </div>
        </div>
      </article>

      <article class="glass section-card">
        <span class="eyebrow">Backend Areas</span>
        <h2 class="section-title">Area backend yang sudah punya tempat di UI</h2>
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

.eyebrow {
  display: inline-flex;
  color: var(--muted);
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  font-weight: 900;
}

.blueprint-card {
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.95), rgba(255, 245, 223, 0.92)),
    linear-gradient(135deg, rgba(255, 216, 90, 0.12), rgba(104, 201, 255, 0.14));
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
