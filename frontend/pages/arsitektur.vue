<script setup lang="ts">
import AppShell from '~/components/layout/AppShell.vue'
import SystemBlueprint from '~/components/home/SystemBlueprint.vue'
import { useLearningData } from '~/composables/useLearningData'

const { backendAreas } = useLearningData()
</script>

<template>
  <AppShell
    title="Blueprint Arsitektur"
    subtitle="Masuk ke halaman ini saat fokus berpindah dari pengalaman produk ke struktur teknis: kontrak API, backend area, storage, dan alur data."
  >
    <SystemBlueprint :backend-areas="backendAreas" />
  </AppShell>
</template>
