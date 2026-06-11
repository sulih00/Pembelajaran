<script setup lang="ts">
import AppShell from '~/components/layout/AppShell.vue'
import { useApi } from '~/composables/useApi'
import { useBackendFallbacks } from '~/composables/useBackendFallbacks'
import { useChildrenContext } from '~/composables/useChildrenContext'
import { useLearningData } from '~/composables/useLearningData'

const { parentStats, milestones } = useLearningData()
const { apiFetch } = useApi()
const { activeChild, activeChildId } = await useChildrenContext()
const {
  dashboardSummary: fallbackSummary,
  dashboardActivities: fallbackActivities,
  recommendations: fallbackRecommendations,
  mediaAssets: fallbackMediaAssets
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
    return { ...fallbackSummary, child_id: activeChildId.value || fallbackSummary.child_id }
  }
}, { watch: [activeChildId] })

const { data: activitiesData } = await useAsyncData('dashboard-activities', async () => {
  try {
    return await apiFetch<ActivitiesResponse>(`/parent-dashboard/activities?child_id=${activeChildId.value}`)
  } catch {
    return {
      activities: fallbackActivities.map((activity) => ({
        ...activity,
        child_id: activeChildId.value || activity.child_id
      }))
    }
  }
}, { watch: [activeChildId] })

const { data: recommendationsData } = await useAsyncData('dashboard-recommendations', async () => {
  try {
    return await apiFetch<RecommendationsResponse>('/parent-dashboard/recommendations')
  } catch {
    return { recommendations: fallbackRecommendations }
  }
})

const { data: mediaData } = await useAsyncData('dashboard-media', async () => {
  try {
    return await apiFetch<MediaResponse>(`/children/${activeChildId.value}/media`)
  } catch {
    return {
      assets: fallbackMediaAssets.filter((asset) => asset.child_id === (activeChildId.value || 'child-1'))
    }
  }
}, { watch: [activeChildId] })

const liveMilestones = computed(() => [
  { label: 'Bintang hari ini', value: summaryData.value?.stars_today ?? milestones[0].value },
  { label: 'Durasi fokus', value: `${summaryData.value?.duration_minutes ?? 22} menit` },
  { label: 'Latihan selesai', value: summaryData.value?.completed_lessons ?? milestones[2].value },
  { label: 'Level anak', value: summaryData.value?.current_level ?? 2 }
])

const activityCards = computed(() => activitiesData.value?.activities ?? fallbackActivities)
const recommendationList = computed(() => recommendationsData.value?.recommendations ?? fallbackRecommendations)
const mediaCards = computed(() => mediaData.value?.assets ?? fallbackMediaAssets)
const mediaBaseUrl = useRuntimeConfig().public.apiBase.replace(/\/api\/v1$/, '')
</script>

<template>
  <AppShell
    title="Dashboard Orang Tua"
    subtitle="Route terpisah untuk progress anak, statistik perkembangan, dan rekomendasi belajar berikutnya."
  >
    <section class="shell section">
      <div class="glass section-card child-banner">
        <strong>{{ activeChild?.full_name || 'Profil anak belum dipilih' }}</strong>
        <span>
          {{ activeChild ? `Tanggal lahir ${activeChild.birth_date} • Level ${activeChild.learning_level}` : 'Pilih anak aktif dari header.' }}
        </span>
      </div>

      <div class="grid-three">
        <article v-for="metric in liveMilestones" :key="metric.label" class="glass section-card metric-card">
          <strong>{{ metric.value }}</strong>
          <span>{{ metric.label }}</span>
        </article>
      </div>

      <div class="grid-two lower-grid">
        <article class="glass section-card">
          <h2 class="section-title">Perkembangan</h2>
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

        <article class="glass section-card">
          <h2 class="section-title">Fokus Selanjutnya</h2>
          <ul class="checklist">
            <li v-for="item in recommendationList" :key="item">{{ item }}</li>
          </ul>
        </article>
      </div>

      <div class="lower-grid">
        <article class="glass section-card">
          <h2 class="section-title">Aktivitas Terakhir</h2>
          <div class="activity-list">
            <div v-for="activity in activityCards" :key="activity.id" class="activity-item">
              <strong>{{ activity.exercise_id }}</strong>
              <span>Skor {{ activity.score }} • {{ activity.stars_earned }} bintang • {{ activity.duration_seconds }} detik</span>
            </div>
          </div>
        </article>
      </div>

      <div class="lower-grid">
        <article class="glass section-card">
          <h2 class="section-title">Hasil Karya Terakhir</h2>
          <div class="media-list">
            <div v-for="asset in mediaCards" :key="asset.id" class="media-item">
              <strong>{{ asset.asset_type }}</strong>
              <span>{{ asset.exercise_attempt_id || 'tanpa attempt' }}</span>
              <a :href="`${mediaBaseUrl}${asset.public_url}`" target="_blank" rel="noreferrer">Buka hasil</a>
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

.metric-card {
  display: grid;
  gap: 8px;
  text-align: center;
}

.child-banner {
  display: grid;
  gap: 6px;
  margin-bottom: 24px;
}

.child-banner span {
  color: var(--muted);
  font-weight: 800;
}

.metric-card strong {
  font-family: var(--font-display);
  font-size: 2.3rem;
}

.metric-card span,
small {
  color: var(--muted);
  font-weight: 800;
}

.lower-grid {
  margin-top: 24px;
}

.stats-list {
  display: grid;
  gap: 16px;
}

.activity-list {
  display: grid;
  gap: 14px;
}

.activity-item {
  padding: 16px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.64);
  display: grid;
  gap: 6px;
}

.activity-item span {
  color: var(--muted);
  font-weight: 800;
}

.media-list {
  display: grid;
  gap: 14px;
}

.media-item {
  padding: 16px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.64);
  display: grid;
  gap: 6px;
}

.media-item span,
.media-item a {
  color: var(--muted);
  font-weight: 800;
}

.stat-item {
  padding: 16px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.64);
}

.head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
}

.progress-wrap {
  height: 14px;
  border-radius: 999px;
  background: #fff;
  overflow: hidden;
}

.progress-bar {
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(90deg, var(--peach), var(--mint));
}

.checklist {
  margin: 0;
  padding-left: 18px;
  color: var(--muted);
  line-height: 1.9;
}
</style>
