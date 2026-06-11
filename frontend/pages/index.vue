<script setup lang="ts">
import HeroSection from '~/components/home/HeroSection.vue'
import AppShell from '~/components/layout/AppShell.vue'
import SystemBlueprint from '~/components/home/SystemBlueprint.vue'
import TrackGrid from '~/components/home/TrackGrid.vue'
import ColoringStudio from '~/components/learning/ColoringStudio.vue'
import TracingStudio from '~/components/learning/TracingStudio.vue'
import LearningExtras from '~/components/learning/LearningExtras.vue'
import ModuleShowcase from '~/components/learning/ModuleShowcase.vue'
import { useLearningData } from '~/composables/useLearningData'

const { tracks, milestones, parentStats, quizItems, moduleBlueprints, backendAreas } = useLearningData()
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

      <TrackGrid :tracks="tracks" />
      <SystemBlueprint :backend-areas="backendAreas" />
      <ModuleShowcase :modules="moduleBlueprints" />
      <ColoringStudio />
      <TracingStudio />
      <LearningExtras :quiz-items="quizItems" :parent-stats="parentStats" />
    </main>
  </AppShell>
</template>

<style scoped>
.metrics {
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

.metric-card span {
  color: var(--muted);
  font-weight: 800;
}
</style>
