<script setup lang="ts">
import AppShell from '~/components/layout/AppShell.vue'
import ColoringStudio from '~/components/learning/ColoringStudio.vue'
import TracingStudio from '~/components/learning/TracingStudio.vue'
import LearningExtras from '~/components/learning/LearningExtras.vue'
import ModuleShowcase from '~/components/learning/ModuleShowcase.vue'
import { useLearningData } from '~/composables/useLearningData'

const {
  parentStats,
  quizItems,
  moduleBlueprints
} = useLearningData()
</script>

<template>
  <AppShell
    title="Demo & Eksplorasi"
    subtitle="Semua percobaan interaktif dikumpulkan di sini agar tim bisa mengecek rasa produk, eksperimen UI, dan modul showcase tanpa membebani beranda."
  >
    <ModuleShowcase :modules="moduleBlueprints" />
    <ColoringStudio />
    <TracingStudio />
    <LearningExtras :quiz-items="quizItems" :parent-stats="parentStats" />
  </AppShell>
</template>
