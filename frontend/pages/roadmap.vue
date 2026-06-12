<script setup lang="ts">
import AppShell from '~/components/layout/AppShell.vue'
import RoadmapBoard from '~/components/home/RoadmapBoard.vue'
import { useLearningData } from '~/composables/useLearningData'

const {
  roadmapPhases,
  roles,
  stages,
  learningDomains,
  parentJourney
} = useLearningData()
</script>

<template>
  <AppShell
    title="Roadmap Produk"
    subtitle="Halaman ini dipakai saat kita ingin membahas arah produk: fase pengembangan, peran pengguna, jenjang belajar, domain konten, dan alur orang tua."
  >
    <RoadmapBoard
      :roadmap-phases="roadmapPhases"
      :roles="roles"
      :stages="stages"
      :learning-domains="learningDomains"
      :parent-journey="parentJourney"
    />
  </AppShell>
</template>
