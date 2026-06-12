<script setup lang="ts">
import AppShell from '~/components/layout/AppShell.vue'
import ActivityHub from '~/components/learning/ActivityHub.vue'
import { useLearningData } from '~/composables/useLearningData'
import { useApi } from '~/composables/useApi'
import { useBackendMode } from '~/composables/useBackendMode'

const { moduleBlueprints } = useLearningData()
const { apiFetch } = useApi()
const { backendFallbacksEnabled } = useBackendMode()

type TrackResponse = {
  tracks: {
    slug?: string
    title: string
    category?: string
    description?: string
  }[]
}

const { data: tracksData } = await useAsyncData('activity-tracks', async () => {
  try {
    return await apiFetch<TrackResponse>('/learning/tracks')
  } catch {
    if (!backendFallbacksEnabled.value) {
      throw new Error('activity tracks unavailable')
    }

    return null
  }
})

const modules = computed(() => {
  const responseTracks = tracksData.value?.tracks
  if (!responseTracks?.length) {
    return moduleBlueprints
  }

  return moduleBlueprints.map((module) => {
    const matched = responseTracks.find((track) => track.slug === module.id || track.title === module.title)
    if (!matched) {
      return module
    }

    return {
      ...module,
      title: matched.title,
      summary: matched.description || module.summary
    }
  })
})

const readyCount = computed(() => modules.value.filter((module) => module.status === 'live').length)
</script>

<template>
  <AppShell
    title="Semua Aktivitas"
    subtitle="Setiap modul punya halaman sendiri agar pengembangan berikutnya bisa fokus per pengalaman belajar, tanpa menunggu semua integrasi backend selesai."
  >
    <section class="shell intro">
      <div class="glass section-card intro-card">
        <div>
          <strong>{{ readyCount }} modul siap dicoba sekarang</strong>
          <p>
            Aktivitas dipisah berdasarkan route agar lebih aman diiterasi per domain belajar, dan
            katalog sekarang mengikuti respons backend localhost saat fallback dimatikan.
          </p>
        </div>
      </div>
    </section>

    <ActivityHub :modules="modules" />
  </AppShell>
</template>

<style scoped>
.intro {
  padding: 8px 0 0;
}

.intro-card strong {
  display: block;
  font-family: var(--font-display);
  font-size: 2rem;
  margin-bottom: 8px;
}

.intro-card p {
  margin: 0;
  color: var(--muted);
  line-height: 1.7;
}
</style>
