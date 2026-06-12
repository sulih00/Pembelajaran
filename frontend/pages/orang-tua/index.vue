<script setup lang="ts">
import AppShell from '~/components/layout/AppShell.vue'
import { useApi } from '~/composables/useApi'
import { useBackendFallbacks } from '~/composables/useBackendFallbacks'
import { useBackendMode } from '~/composables/useBackendMode'
import { useChildrenContext } from '~/composables/useChildrenContext'
import { useLearningData } from '~/composables/useLearningData'

definePageMeta({
  middleware: ['parent-auth']
})

const { parentStats, milestones } = useLearningData()
const { apiFetch, resolveApiAsset } = useApi()
const { backendFallbacksEnabled } = useBackendMode()
const { activeChild, activeChildId } = await useChildrenContext()
const {
  getDashboardSummary,
  getActivities,
  getRecommendations,
  getMediaAssets
} = useBackendFallbacks()

type SummaryResponse = {
  child_id: string
  stars_today: number
  duration_minutes: number
  completed_lessons: number
  current_level: number
}

type ActivitiesResponse = {
  activities: {
    id: string
    exercise_id: string
    score: number
    stars_earned: number
    duration_seconds: number
    status: string
  }[]
}

type RecommendationsResponse = {
  recommendations: string[]
}

type MediaResponse = {
  assets: {
    id: string
    asset_type: string
    public_url: string
    mime_type: string
    exercise_attempt_id?: string
  }[]
}

const { data: summaryData } = await useAsyncData('dashboard-summary', async () => {
  try {
    return await apiFetch<SummaryResponse>(`/parent-dashboard/summary?child_id=${activeChildId.value}`)
  } catch {
    if (!backendFallbacksEnabled.value) {
      throw new Error('dashboard summary unavailable')
    }

    return getDashboardSummary(activeChildId.value)
  }
}, { watch: [activeChildId] })

const { data: activitiesData } = await useAsyncData('dashboard-activities', async () => {
  try {
    return await apiFetch<ActivitiesResponse>(`/parent-dashboard/activities?child_id=${activeChildId.value}`)
  } catch {
    if (!backendFallbacksEnabled.value) {
      throw new Error('dashboard activities unavailable')
    }

    return {
      activities: getActivities(activeChildId.value)
    }
  }
}, { watch: [activeChildId] })

const { data: recommendationsData } = await useAsyncData('dashboard-recommendations', async () => {
  try {
    return await apiFetch<RecommendationsResponse>(`/parent-dashboard/recommendations?child_id=${activeChildId.value}`)
  } catch {
    if (!backendFallbacksEnabled.value) {
      throw new Error('dashboard recommendations unavailable')
    }

    return { recommendations: getRecommendations(activeChildId.value) }
  }
}, { watch: [activeChildId] })

const { data: mediaData } = await useAsyncData('dashboard-media', async () => {
  try {
    return await apiFetch<MediaResponse>(`/children/${activeChildId.value}/media`)
  } catch {
    if (!backendFallbacksEnabled.value) {
      throw new Error('dashboard media unavailable')
    }

    return {
      assets: getMediaAssets(activeChildId.value)
    }
  }
}, { watch: [activeChildId] })

const liveMilestones = computed(() => [
  { label: 'Bintang hari ini', value: summaryData.value?.stars_today ?? milestones[0].value },
  { label: 'Durasi fokus', value: `${summaryData.value?.duration_minutes ?? 22} menit` },
  { label: 'Latihan selesai', value: summaryData.value?.completed_lessons ?? milestones[2].value },
  { label: 'Level anak', value: summaryData.value?.current_level ?? 2 }
])

const activityCards = computed(() => activitiesData.value?.activities ?? getActivities(activeChildId.value))
const recommendationList = computed(() => recommendationsData.value?.recommendations ?? getRecommendations(activeChildId.value))
const mediaCards = computed(() => mediaData.value?.assets ?? getMediaAssets(activeChildId.value))
const totalStars = computed(() => activityCards.value.reduce((sum, activity) => sum + activity.stars_earned, 0))
const latestStatus = computed(() => activityCards.value[0]?.status ?? 'belum ada aktivitas')
const recommendationHeadline = computed(() => recommendationList.value[0] ?? 'Belum ada rekomendasi baru')

const childAgeLabel = computed(() => {
  if (!activeChild.value?.birth_date) {
    return 'Tanggal lahir belum tersedia'
  }

  const birthDate = new Date(activeChild.value.birth_date)
  if (Number.isNaN(birthDate.getTime())) {
    return activeChild.value.birth_date
  }

  const diffMonths = (new Date().getFullYear() - birthDate.getFullYear()) * 12
    + (new Date().getMonth() - birthDate.getMonth())

  const years = Math.max(0, Math.floor(diffMonths / 12))
  const months = Math.max(0, diffMonths % 12)
  return `${years} tahun ${months} bulan`
})
</script>

<template>
  <AppShell
    title="Dashboard Orang Tua"
    subtitle="Route terpisah untuk progress anak, statistik perkembangan, dan rekomendasi belajar berikutnya."
  >
    <section class="shell section">
      <div class="dashboard-hero">
        <article class="glass section-card child-banner">
          <div class="banner-copy">
            <span class="eyebrow">Anak yang sedang dipantau</span>
            <strong>{{ activeChild?.full_name || 'Profil anak belum dipilih' }}</strong>
            <p class="banner-summary">
              {{ activeChild ? `${childAgeLabel} • Level ${activeChild.learning_level}` : 'Pilih anak aktif dari header untuk mulai memantau progres.' }}
            </p>
            <div class="hero-chips">
              <span>{{ activityCards.length }} aktivitas terekam</span>
              <span>{{ totalStars }} bintang terkumpul</span>
              <span>{{ mediaCards.length }} karya tersimpan</span>
            </div>
          </div>
          <div class="banner-note">
            <span>Mode Data</span>
            <p>
              {{ backendFallbacksEnabled
                ? 'UI tetap bisa direview walau backend belum lengkap, karena data lokal dipakai sebagai jaring pengaman.'
                : 'Mode backend-only aktif, jadi semua statistik dibaca langsung dari endpoint localhost.' }}
            </p>
            <div class="note-grid">
              <div>
                <small>Status terbaru</small>
                <strong>{{ latestStatus }}</strong>
              </div>
              <div>
                <small>Fokus utama</small>
                <strong>{{ recommendationHeadline }}</strong>
              </div>
            </div>
          </div>
        </article>

        <aside class="glass section-card spotlight-card">
          <span class="eyebrow">Sorotan Hari Ini</span>
          <h2>{{ summaryData?.stars_today ?? 0 }} bintang masuk ke sesi hari ini</h2>
          <p>
            Ritme belajar terlihat dari durasi fokus, jumlah latihan yang selesai, dan rekomendasi yang terus diperbarui dari endpoint aktif.
          </p>
          <div class="spotlight-rail">
            <div>
              <small>Durasi</small>
              <strong>{{ summaryData?.duration_minutes ?? 22 }} menit</strong>
            </div>
            <div>
              <small>Lesson</small>
              <strong>{{ summaryData?.completed_lessons ?? 0 }} selesai</strong>
            </div>
          </div>
        </aside>
      </div>

      <div class="grid-three">
        <article v-for="metric in liveMilestones" :key="metric.label" class="glass section-card metric-card">
          <strong>{{ metric.value }}</strong>
          <span>{{ metric.label }}</span>
        </article>
      </div>

      <div class="grid-two lower-grid">
        <article class="glass section-card content-panel">
          <div class="panel-heading">
            <div>
              <span class="eyebrow">Peta Perkembangan</span>
              <h2 class="section-title">Area yang sedang tumbuh</h2>
            </div>
            <p>Progress bar di bawah ini membantu orang tua melihat pola yang kuat dan area yang masih perlu pengulangan.</p>
          </div>
          <div class="stats-list">
            <div v-for="stat in parentStats" :key="stat.title" class="stat-item">
              <div class="head">
                <strong>{{ stat.title }}</strong>
                <span>{{ stat.progress }}%</span>
              </div>
              <div class="progress-wrap">
                <div class="progress-bar" :style="{ width: `${stat.progress}%` }"></div>
              </div>
              <small>{{ stat.note }}</small>
            </div>
          </div>
        </article>

        <article class="glass section-card content-panel">
          <div class="panel-heading">
            <div>
              <span class="eyebrow">Rencana Lanjut</span>
              <h2 class="section-title">Fokus Selanjutnya</h2>
            </div>
            <p>Rekomendasi ini bisa langsung dipakai untuk menentukan aktivitas berikutnya tanpa menebak-nebak.</p>
          </div>
          <ul class="checklist">
            <li v-for="item in recommendationList" :key="item">{{ item }}</li>
          </ul>
        </article>
      </div>

      <div class="grid-two lower-grid">
        <article class="glass section-card content-panel">
          <div class="panel-heading">
            <div>
              <span class="eyebrow">Jejak Aktivitas</span>
              <h2 class="section-title">Aktivitas Terakhir</h2>
            </div>
            <p>Bagian ini cocok untuk uji coba user karena perubahan data backend akan langsung kelihatan di daftar ini.</p>
          </div>
          <div class="activity-list">
            <div v-for="activity in activityCards" :key="activity.id" class="activity-item">
              <strong>{{ activity.exercise_id }}</strong>
              <span>Skor {{ activity.score }} • {{ activity.stars_earned }} bintang • {{ activity.duration_seconds }} detik</span>
              <small>Status {{ activity.status }}</small>
            </div>
          </div>
        </article>

        <article class="glass section-card content-panel">
          <div class="panel-heading">
            <div>
              <span class="eyebrow">Output Anak</span>
              <h2 class="section-title">Hasil Karya Terakhir</h2>
            </div>
            <p>Media yang diunggah dari aktivitas anak dirangkum di sini agar reviewer bisa cek hasil akhir tanpa pindah alur.</p>
          </div>
          <div class="media-list">
            <div v-for="asset in mediaCards" :key="asset.id" class="media-item">
              <strong>{{ asset.asset_type }}</strong>
              <span>{{ asset.exercise_attempt_id || 'tanpa attempt' }}</span>
              <a :href="resolveApiAsset(asset.public_url)" target="_blank" rel="noreferrer">Buka hasil</a>
            </div>
          </div>
        </article>
      </div>
    </section>
  </AppShell>
</template>

<style scoped>
.section {
  padding: 18px 0;
}

.dashboard-hero {
  display: grid;
  grid-template-columns: 1.3fr 0.7fr;
  gap: 20px;
  margin-bottom: 24px;
}

.metric-card {
  display: grid;
  gap: 8px;
  text-align: center;
  position: relative;
  overflow: hidden;
}

.child-banner {
  display: grid;
  grid-template-columns: 1.1fr 0.9fr;
  gap: 18px;
  align-items: center;
}

.banner-copy {
  display: grid;
  gap: 14px;
}

.child-banner strong {
  display: block;
  font-family: var(--font-display);
  font-size: 2.1rem;
}

.eyebrow {
  text-transform: uppercase;
  letter-spacing: 0.08em;
  font-size: 0.75rem;
  color: var(--muted);
  font-weight: 800;
}

.banner-summary {
  margin: 0;
  color: var(--muted);
  line-height: 1.8;
  font-weight: 700;
}

.hero-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.hero-chips span,
.spotlight-rail div,
.metric-card::after {
  border-radius: 999px;
}

.hero-chips span {
  padding: 10px 14px;
  background: rgba(255, 255, 255, 0.72);
  color: var(--text);
  font-weight: 800;
}

.banner-note {
  padding: 18px;
  border-radius: 24px;
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.82), rgba(255, 246, 223, 0.82));
  display: grid;
  gap: 12px;
}

.banner-note p {
  margin: 0;
  color: var(--muted);
  line-height: 1.7;
}

.note-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.note-grid div,
.spotlight-rail div {
  padding: 14px;
  border-radius: 18px;
  background: rgba(255, 255, 255, 0.78);
  display: grid;
  gap: 4px;
}

.note-grid small,
.spotlight-rail small {
  color: var(--muted);
  font-weight: 800;
}

.spotlight-card {
  display: grid;
  gap: 14px;
  align-content: start;
  background:
    radial-gradient(circle at top left, rgba(255, 214, 138, 0.46), transparent 42%),
    rgba(255, 255, 255, 0.64);
}

.spotlight-card h2,
.panel-heading h2 {
  margin: 0;
}

.spotlight-card p,
.panel-heading p {
  margin: 0;
  color: var(--muted);
  line-height: 1.8;
}

.spotlight-rail {
  display: grid;
  gap: 12px;
}

.metric-card strong {
  font-family: var(--font-display);
  font-size: 2.3rem;
}

.metric-card::after {
  content: '';
  position: absolute;
  inset: auto 12px 12px auto;
  width: 38px;
  height: 38px;
  background: linear-gradient(135deg, rgba(255, 204, 126, 0.4), rgba(255, 154, 103, 0.12));
}

.metric-card span,
small {
  color: var(--muted);
  font-weight: 800;
}

.lower-grid {
  margin-top: 24px;
}

.stats-list,
.activity-list,
.media-list {
  display: grid;
  gap: 16px;
}

.content-panel {
  display: grid;
  gap: 18px;
}

.panel-heading {
  display: grid;
  gap: 8px;
}

.activity-item,
.media-item,
.stat-item {
  padding: 16px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.64);
}

.activity-item,
.media-item {
  display: grid;
  gap: 6px;
}

.activity-item span,
.media-item span,
.media-item a {
  color: var(--muted);
  font-weight: 800;
}

.head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
}

.checklist {
  display: grid;
  gap: 12px;
  padding-left: 22px;
  margin: 0;
  color: var(--muted);
  line-height: 1.8;
}

@media (max-width: 900px) {
  .dashboard-hero,
  .child-banner {
    grid-template-columns: 1fr;
  }

  .note-grid {
    grid-template-columns: 1fr;
  }
}
</style>
