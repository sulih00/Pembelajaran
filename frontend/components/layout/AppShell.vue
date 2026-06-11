<script setup lang="ts">
import ChildSwitcher from '~/components/layout/ChildSwitcher.vue'

defineProps<{
  title?: string
  subtitle?: string
}>()

const links = [
  { label: 'Beranda', to: '/' },
  { label: 'Aktivitas', to: '/aktivitas' },
  { label: 'Mewarnai', to: '/aktivitas/mewarnai' },
  { label: 'Menulis', to: '/aktivitas/menulis' },
  { label: 'Orang Tua', to: '/orang-tua' },
  { label: 'Profil Anak', to: '/orang-tua/anak' }
]
</script>

<template>
  <div class="page-shell">
    <header class="shell topbar">
      <NuxtLink class="brand" to="/">
        <span class="brand-badge"></span>
        <strong>PlayLab PAUD</strong>
      </NuxtLink>

      <div class="topbar-actions">
        <nav class="nav">
          <NuxtLink v-for="link in links" :key="link.to" :to="link.to">
            {{ link.label }}
          </NuxtLink>
        </nav>

        <ChildSwitcher />
      </div>
    </header>

    <section v-if="title || subtitle" class="shell page-hero">
      <div class="glass section-card">
        <h1 v-if="title" class="section-title">{{ title }}</h1>
        <p v-if="subtitle" class="section-copy">{{ subtitle }}</p>
      </div>
    </section>

    <slot />
  </div>
</template>

<style scoped>
.page-shell {
  padding-bottom: 28px;
}

.topbar {
  display: flex;
  justify-content: space-between;
  gap: 18px;
  align-items: center;
  padding: 18px 0 10px;
  flex-wrap: wrap;
}

.topbar-actions {
  display: flex;
  gap: 14px;
  align-items: center;
  flex-wrap: wrap;
  justify-content: flex-end;
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  font-family: var(--font-display);
  font-size: 1.35rem;
}

.brand-badge {
  width: 18px;
  height: 18px;
  border-radius: 999px;
  background: linear-gradient(135deg, var(--peach), var(--yellow));
  box-shadow: 0 0 0 8px rgba(255, 149, 97, 0.18);
}

.nav {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.nav a {
  padding: 10px 14px;
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.7);
  font-weight: 800;
}

.page-hero {
  padding: 8px 0 18px;
}
</style>
