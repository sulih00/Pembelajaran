<script setup lang="ts">
import HeroSection from '~/components/home/HeroSection.vue'
import AppShell from '~/components/layout/AppShell.vue'
import TrackGrid from '~/components/home/TrackGrid.vue'
import { useLearningData } from '~/composables/useLearningData'

const {
  tracks,
  milestones
} = useLearningData()

const entryPages = [
  {
    title: 'Roadmap Produk',
    description: 'Masuk ke sini kalau kamu ingin memahami urutan fase, siapa penggunanya, dan bagaimana produk ini berkembang dari MVP ke produksi.',
    to: '/roadmap',
    accent: 'linear-gradient(135deg, rgba(255, 149, 97, 0.18), rgba(255, 216, 90, 0.28))'
  },
  {
    title: 'Blueprint Arsitektur',
    description: 'Halaman ini jadi tempat membaca kontrak frontend-backend, struktur storage, dan area implementasi tanpa terganggu konten promosi.',
    to: '/arsitektur',
    accent: 'linear-gradient(135deg, rgba(104, 201, 255, 0.18), rgba(118, 214, 183, 0.24))'
  },
  {
    title: 'Demo & Eksplorasi',
    description: 'Semua eksperimen interaktif dikumpulkan di sini supaya demo tetap mudah dicoba tanpa membuat beranda terasa berat.',
    to: '/demo',
    accent: 'linear-gradient(135deg, rgba(255, 111, 145, 0.18), rgba(139, 212, 80, 0.24))'
  }
]

const userJourneys = [
  {
    step: '1',
    title: 'Kenali Produk',
    description: 'Beranda dan roadmap membantu tim atau stakeholder cepat paham posisi produk.'
  },
  {
    step: '2',
    title: 'Coba Aktivitas',
    description: 'Masuk ke katalog aktivitas atau halaman demo untuk melihat pengalaman belajar yang aktif.'
  },
  {
    step: '3',
    title: 'Uji Data Nyata',
    description: 'Pindah ke area orang tua dan lab backend saat waktunya menguji CRUD dan alur data.'
  }
]
</script>

<template>
  <AppShell>
    <main>
      <HeroSection :stars="milestones[0].value" />

      <section class="shell metrics">
        <div class="grid-three">
          <article
            v-for="metric in milestones"
            :key="metric.label"
            class="glass section-card metric-card"
          >
            <strong>{{ metric.value }}</strong>
            <span>{{ metric.label }}</span>
          </article>
        </div>
      </section>

      <section class="shell split-section">
        <div class="split-head">
          <div>
            <span class="eyebrow">Navigasi Baru</span>
            <h2 class="section-title">Landing page sekarang jadi titik masuk, bukan gudang semua konten</h2>
          </div>
          <p class="section-copy">
            Memaksa roadmap, blueprint, demo interaktif, dan katalog aktivitas berada di satu halaman itu
            bikin hirarki kabur. Sekarang tiap area punya halaman sendiri agar lebih rapi dan lebih mudah diuji.
          </p>
        </div>

        <div class="grid-three">
          <NuxtLink
            v-for="page in entryPages"
            :key="page.to"
            :to="page.to"
            class="glass section-card entry-card"
            :style="{ background: page.accent }"
          >
            <strong>{{ page.title }}</strong>
            <p>{{ page.description }}</p>
            <span>Buka halaman</span>
          </NuxtLink>
        </div>
      </section>

      <section class="shell journey-section">
        <div class="split-head">
          <div>
            <span class="eyebrow">Alur Produk</span>
            <h2 class="section-title">Tiga langkah supaya user tidak tersesat di dalam workspace</h2>
          </div>
          <p class="section-copy">
            Beranda sekarang tidak lagi mencoba menjelaskan semuanya sekaligus.
            Ia hanya mengarahkan user ke jalur yang sesuai dengan kebutuhannya.
          </p>
        </div>

        <div class="grid-three">
          <article v-for="item in userJourneys" :key="item.step" class="glass section-card journey-card">
            <span class="journey-step">{{ item.step }}</span>
            <strong>{{ item.title }}</strong>
            <p>{{ item.description }}</p>
          </article>
        </div>
      </section>

      <TrackGrid :tracks="tracks" />
    </main>
  </AppShell>
</template>

<style scoped>
.metrics,
.split-section,
.journey-section {
  padding: 12px 0 18px;
}

.metric-card {
  display: grid;
  gap: 8px;
  text-align: center;
}

.metric-card strong {
  font-family: var(--font-display);
  font-size: 2.3rem;
}

.metric-card span,
.eyebrow,
.entry-card span {
  color: var(--muted);
  font-weight: 800;
}

.split-head {
  display: grid;
  grid-template-columns: 1.15fr 0.85fr;
  gap: 24px;
  align-items: end;
  margin-bottom: 18px;
}

.eyebrow {
  display: inline-flex;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  font-size: 0.75rem;
}

.entry-card {
  display: grid;
  gap: 14px;
  color: var(--text);
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.92), rgba(255, 255, 255, 0.82));
}

.entry-card strong {
  font-family: var(--font-display);
  font-size: 1.7rem;
}

.entry-card p {
  margin: 0;
  line-height: 1.7;
  color: var(--muted);
}

.journey-card {
  display: grid;
  gap: 12px;
}

.journey-step {
  display: inline-grid;
  place-items: center;
  width: 56px;
  height: 56px;
  border-radius: 18px;
  background: linear-gradient(135deg, rgba(255, 149, 97, 0.18), rgba(104, 201, 255, 0.22));
  font-family: var(--font-display);
  font-size: 1.5rem;
}

.journey-card strong {
  font-family: var(--font-display);
  font-size: 1.55rem;
}

.journey-card p {
  margin: 0;
  line-height: 1.7;
  color: var(--muted);
}

@media (max-width: 960px) {
  .split-head {
    grid-template-columns: 1fr;
  }
}
</style>
