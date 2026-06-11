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
          <span>petualangan kecil untuk tumbuh besar.</span>
        </h1>
        <p class="section-copy">
          Satu aplikasi untuk mewarnai, tracing, berhitung, membaca, puzzle, dan reward system
          yang dirancang ramah sentuh, penuh warna, dan mudah dipahami anak PAUD.
        </p>
        <div class="hero-actions">
          <NuxtLink class="cta cta-primary" to="/aktivitas">Mulai Bermain</NuxtLink>
          <NuxtLink class="cta cta-secondary" to="/orang-tua">Lihat Dashboard Orang Tua</NuxtLink>
        </div>
      </div>

      <div class="mascot-card dot-grid">
        <div class="mascot-cloud cloud-one"></div>
        <div class="mascot-cloud cloud-two"></div>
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

.mascot-card {
  position: relative;
  min-height: 360px;
  overflow: hidden;
  border-radius: 28px;
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.72), rgba(255, 255, 255, 0.96)),
    linear-gradient(145deg, rgba(104, 201, 255, 0.3), rgba(255, 216, 90, 0.38));
  border: 1px solid rgba(255, 255, 255, 0.9);
}

.mascot-body {
  position: absolute;
  inset: auto 50% 42px auto;
  width: 180px;
  height: 180px;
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

.mascot-title {
  position: absolute;
  left: 24px;
  bottom: 22px;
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
  top: 88px;
  right: 32px;
}

@media (max-width: 900px) {
  .hero-panel {
    grid-template-columns: 1fr;
  }
}
</style>
