<script setup lang="ts">
import AppShell from '~/components/layout/AppShell.vue'
import ActivityHub from '~/components/learning/ActivityHub.vue'
import { useLearningData } from '~/composables/useLearningData'
import { useApi } from '~/composables/useApi'

const { moduleBlueprints } = useLearningData()
const { apiFetch } = useApi()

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
</script>

<template>
  <AppShell
    title="Semua Aktivitas"
    subtitle="Setiap modul punya halaman sendiri agar pengembangan berikutnya bisa fokus per pengalaman belajar."
  >
    <ActivityHub :modules="modules" />
  </AppShell>
</template>
