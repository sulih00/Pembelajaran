<script setup lang="ts">
defineProps<{
  stars: number | string
}>()
</script>

<template>
  <section class="hero shell">
    <div class="hero-panel glass section-card bounce-in">
      <div class="hero-copy">
        <span class="pill">Belajar sambil bermain untuk usia 3-6 tahun</span>
        <h1 class="hero-title">
          PlayLab
          <span>membuat roadmap PAUD terasa hidup di localhost.</span>
        </h1>
        <p class="section-copy">
          Produk ini sekarang dibaca lewat jalur yang lebih jelas:
          mulai dari beranda, masuk ke aktivitas, lanjut ke roadmap atau arsitektur saat butuh konteks,
          lalu pindah ke area orang tua untuk pengujian data nyata.
        </p>

        <div class="hero-strip">
          <div class="hero-stat">
            <strong>6 modul</strong>
            <span>aktif untuk iterasi UI</span>
          </div>
          <div class="hero-stat">
            <strong>4 role</strong>
            <span>siap dipetakan ke RBAC</span>
          </div>
          <div class="hero-stat">
            <strong>3 jenjang</strong>
            <span>PAUD sampai TK B</span>
          </div>
        </div>

        <div class="hero-actions">
          <NuxtLink class="cta cta-primary" to="/aktivitas">Mulai Bermain</NuxtLink>
          <NuxtLink class="cta cta-secondary" to="/roadmap">Lihat Peta Produk</NuxtLink>
        </div>
      </div>

      <div class="mascot-card dot-grid">
        <div class="cloud-wrap">
          <div class="mascot-cloud cloud-one"></div>
          <div class="mascot-cloud cloud-two"></div>
          <div class="mascot-cloud cloud-three"></div>
        </div>

        <div class="trackline">
          <span></span>
          <span></span>
          <span></span>
        </div>

        <div class="mascot-body">
          <div class="mascot-face">
            <span></span>
            <span></span>
          </div>
          <div class="mascot-smile"></div>
        </div>

        <div class="star-badge">
          <strong>{{ stars }}</strong>
          <small>bintang</small>
        </div>

        <div class="badge-stack">
          <span>Localhost mode</span>
          <span>Backend fallback ready</span>
        </div>

        <p class="mascot-title">Halo, teman pintar!</p>
      </div>
    </div>
  </section>
</template>

<style scoped>
.hero {
  padding: 28px 0 18px;
}

.hero-panel {
  display: grid;
  gap: 24px;
  grid-template-columns: 1.2fr 0.8fr;
  align-items: center;
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.95), rgba(255, 248, 227, 0.92)),
    linear-gradient(135deg, rgba(104, 201, 255, 0.2), rgba(255, 149, 97, 0.12));
}

.hero-copy {
  display: grid;
  gap: 20px;
}

.hero-title span {
  display: block;
  color: var(--berry);
}

.hero-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
}

.hero-strip {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.hero-stat {
  padding: 16px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.74);
  border: 1px solid rgba(255, 255, 255, 0.9);
  display: grid;
  gap: 6px;
}

.hero-stat strong {
  font-family: var(--font-display);
  font-size: 1.5rem;
}

.hero-stat span {
  color: var(--muted);
  font-weight: 800;
}

.mascot-card {
  position: relative;
  min-height: 410px;
  overflow: hidden;
  border-radius: 28px;
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.78), rgba(255, 255, 255, 0.96)),
    linear-gradient(145deg, rgba(104, 201, 255, 0.34), rgba(255, 216, 90, 0.4));
  border: 1px solid rgba(255, 255, 255, 0.9);
}

.trackline {
  position: absolute;
  inset: 92px 36px auto 36px;
  display: grid;
  gap: 14px;
}

.trackline span {
  height: 14px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.52);
}

.trackline span:nth-child(2) {
  width: 76%;
}

.trackline span:nth-child(3) {
  width: 48%;
}

.mascot-body {
  position: absolute;
  inset: auto 50% 52px auto;
  width: 190px;
  height: 190px;
  transform: translateX(50%);
  border-radius: 46% 54% 45% 55%;
  background: linear-gradient(180deg, #ffb36f 0%, var(--peach) 100%);
  box-shadow: inset 0 -18px 0 rgba(255, 255, 255, 0.18);
}

.mascot-face {
  display: flex;
  justify-content: center;
  gap: 24px;
  padding-top: 58px;
}

.mascot-face span {
  width: 16px;
  height: 22px;
  border-radius: 999px;
  background: var(--text);
}

.mascot-smile {
  width: 70px;
  height: 34px;
  margin: 18px auto 0;
  border-bottom: 8px solid var(--text);
  border-radius: 0 0 50px 50px;
}

.star-badge {
  position: absolute;
  top: 22px;
  right: 20px;
  display: grid;
  place-items: center;
  width: 96px;
  height: 96px;
  border-radius: 28px;
  background: linear-gradient(180deg, #fff7cf, var(--yellow));
  box-shadow: 0 16px 28px rgba(255, 216, 90, 0.35);
}

.star-badge strong {
  font-size: 2rem;
  line-height: 1;
  font-family: var(--font-display);
}

.star-badge small {
  font-weight: 800;
}

.badge-stack {
  position: absolute;
  left: 22px;
  top: 24px;
  display: grid;
  gap: 10px;
}

.badge-stack span {
  display: inline-flex;
  width: fit-content;
  padding: 9px 12px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.82);
  color: var(--muted);
  font-size: 0.82rem;
  font-weight: 900;
}

.mascot-title {
  position: absolute;
  left: 24px;
  bottom: 24px;
  font-size: 2rem;
  margin: 0;
}

.mascot-cloud {
  position: absolute;
  width: 92px;
  height: 42px;
  background: rgba(255, 255, 255, 0.76);
  border-radius: 999px;
}

.cloud-one {
  top: 28px;
  left: 26px;
}

.cloud-two {
  top: 118px;
  right: 32px;
}

.cloud-three {
  top: 72px;
  right: 126px;
  width: 66px;
}

@media (max-width: 900px) {
  .hero-panel,
  .hero-strip {
    grid-template-columns: 1fr;
  }
}
</style>
