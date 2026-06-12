<script setup lang="ts">
import { ref, watch } from 'vue'
import ChildSwitcher from '~/components/layout/ChildSwitcher.vue'
import { useAuth } from '~/composables/useAuth'

defineProps<{
  title?: string
  subtitle?: string
}>()

const productLinks = [
  { label: 'Beranda', to: '/' },
  { label: 'Aktivitas', to: '/aktivitas' },
  { label: 'Roadmap', to: '/roadmap' },
  { label: 'Arsitektur', to: '/arsitektur' },
  { label: 'Demo', to: '/demo' }
]

const parentLinks = [
  { label: 'Orang Tua', to: '/orang-tua' },
  { label: 'Profil Anak', to: '/orang-tua/anak' },
  { label: 'Lab Backend', to: '/orang-tua/lab-backend' }
]

const route = useRoute()
const { parent, isLoggedIn, logout } = useAuth()

const isParentArea = computed(() => route.path.startsWith('/orang-tua'))
const mobileMenuOpen = ref(false)
const parentMenuOpen = ref(false)

watch(
  () => route.fullPath,
  () => {
    mobileMenuOpen.value = false
    parentMenuOpen.value = false
  }
)
</script>

<template>
  <div class="page-shell">
    <header class="shell topbar">
      <div class="brand-wrap">
        <NuxtLink class="brand" to="/">
          <span class="brand-badge"></span>
          <span class="brand-copy">
            <strong>PlayLab PAUD</strong>
            <small>Localhost-first learning lab</small>
          </span>
        </NuxtLink>

        <button
          class="menu-toggle"
          type="button"
          :aria-expanded="mobileMenuOpen ? 'true' : 'false'"
          aria-controls="mobile-nav-panel"
          @click="mobileMenuOpen = !mobileMenuOpen"
        >
          {{ mobileMenuOpen ? 'Tutup Menu' : 'Buka Menu' }}
        </button>
      </div>

      <div class="topbar-actions desktop-actions">
        <nav class="nav nav-primary" aria-label="Navigasi produk">
          <NuxtLink v-for="link in productLinks" :key="link.to" :to="link.to">
            {{ link.label }}
          </NuxtLink>
        </nav>
        <div
          class="parent-menu"
          @mouseenter="parentMenuOpen = true"
          @mouseleave="parentMenuOpen = false"
        >
          <button
            class="parent-menu-trigger"
            type="button"
            :aria-expanded="parentMenuOpen ? 'true' : 'false'"
            aria-controls="desktop-parent-menu"
            @click="parentMenuOpen = !parentMenuOpen"
          >
            <span class="parent-menu-kicker">Workspace</span>
            <strong>Area Orang Tua</strong>
          </button>

          <div
            id="desktop-parent-menu"
            class="parent-menu-panel glass"
            :class="{ open: parentMenuOpen }"
          >
            <NuxtLink
              v-for="link in parentLinks"
              :key="link.to"
              :to="link.to"
              class="parent-menu-link"
            >
              <strong>{{ link.label }}</strong>
              <span>{{ link.to }}</span>
            </NuxtLink>
          </div>
        </div>
        <div class="session-box">
          <template v-if="isLoggedIn">
            <div class="session-pill">
              <strong>{{ parent?.full_name || 'Orang Tua Aktif' }}</strong>
              <small>{{ parent?.email || 'Sesi lokal aktif' }}</small>
            </div>
            <button class="session-action" type="button" @click="logout">Keluar</button>
          </template>
          <NuxtLink v-else-if="!isParentArea" class="session-action login-link" to="/orang-tua/masuk">
            Masuk Orang Tua
          </NuxtLink>
        </div>
      </div>

      <ChildSwitcher v-if="isLoggedIn" class="desktop-switcher" />
    </header>

    <section
      id="mobile-nav-panel"
      class="shell mobile-nav-shell"
      :class="{ open: mobileMenuOpen }"
    >
      <div class="glass section-card mobile-nav-card">
        <div class="mobile-group">
          <span class="mobile-label">Navigasi Produk</span>
          <nav class="mobile-links" aria-label="Navigasi produk mobile">
            <NuxtLink v-for="link in productLinks" :key="link.to" :to="link.to">
              {{ link.label }}
            </NuxtLink>
          </nav>
        </div>

        <div class="mobile-group">
          <span class="mobile-label">Area Orang Tua</span>
          <nav class="mobile-links" aria-label="Navigasi orang tua mobile">
            <NuxtLink v-for="link in parentLinks" :key="link.to" :to="link.to">
              {{ link.label }}
            </NuxtLink>
          </nav>
        </div>

        <div class="mobile-group mobile-session">
          <div v-if="isLoggedIn" class="session-pill">
            <strong>{{ parent?.full_name || 'Orang Tua Aktif' }}</strong>
            <small>{{ parent?.email || 'Sesi lokal aktif' }}</small>
          </div>
          <NuxtLink v-else-if="!isParentArea" class="session-action login-link" to="/orang-tua/masuk">
            Masuk Orang Tua
          </NuxtLink>
          <button v-if="isLoggedIn" class="session-action" type="button" @click="logout">Keluar</button>
          <ChildSwitcher v-if="isLoggedIn" class="mobile-switcher" />
        </div>
      </div>
    </section>

    <section v-if="title || subtitle" class="shell page-hero">
      <div class="glass section-card page-hero-card">
        <span class="page-kicker">Workspace aktif</span>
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

.brand-wrap,
.topbar-actions {
  display: flex;
  gap: 14px;
  align-items: center;
  flex-wrap: wrap;
}

.topbar-actions {
  justify-content: flex-end;
}

.desktop-actions,
.desktop-switcher {
  display: flex;
}

.session-box {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  font-family: var(--font-display);
  font-size: 1.35rem;
}

.menu-toggle {
  display: none;
  border: 0;
  border-radius: 14px;
  padding: 11px 14px;
  background: rgba(255, 255, 255, 0.84);
  box-shadow: var(--shadow-soft);
  font-weight: 900;
  color: var(--text);
  cursor: pointer;
}

.brand-copy {
  display: grid;
}

.brand-copy small,
.page-kicker {
  font-family: var(--font-body);
  color: var(--muted);
  font-size: 0.8rem;
  font-weight: 800;
  letter-spacing: 0.05em;
  text-transform: uppercase;
}

.brand-badge {
  width: 18px;
  height: 18px;
  border-radius: 999px;
  background: linear-gradient(135deg, var(--peach), var(--yellow));
  box-shadow: 0 0 0 8px rgba(255, 149, 97, 0.18);
}

.env-pill {
  padding: 10px 14px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.72);
  border: 1px solid rgba(255, 255, 255, 0.88);
  font-size: 0.82rem;
  font-weight: 900;
  color: var(--muted);
}

.session-pill {
  padding: 10px 14px;
  border-radius: 16px;
  background: rgba(255, 255, 255, 0.78);
  border: 1px solid rgba(255, 255, 255, 0.88);
  display: grid;
  gap: 2px;
}

.session-pill strong {
  font-size: 0.92rem;
}

.session-pill small {
  color: var(--muted);
  font-size: 0.76rem;
  font-weight: 800;
}

.session-action {
  border: 0;
  border-radius: 14px;
  padding: 11px 14px;
  background: rgba(255, 255, 255, 0.84);
  box-shadow: var(--shadow-soft);
  font-weight: 900;
  color: var(--text);
  cursor: pointer;
}

.login-link {
  display: inline-flex;
  align-items: center;
}

.nav {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.nav-parent a {
  background: rgba(255, 249, 232, 0.86);
}

.nav a {
  padding: 10px 14px;
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.7);
  font-weight: 800;
  border: 1px solid rgba(255, 255, 255, 0.8);
  box-shadow: var(--shadow-soft);
}

.nav a.router-link-exact-active {
  background: linear-gradient(135deg, rgba(255, 149, 97, 0.18), rgba(255, 216, 90, 0.34));
  color: var(--text);
}

.page-hero {
  padding: 8px 0 18px;
}

.page-hero-card {
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.94), rgba(255, 249, 232, 0.92)),
    linear-gradient(135deg, rgba(104, 201, 255, 0.18), rgba(255, 149, 97, 0.16));
}

.parent-menu {
  position: relative;
}

.parent-menu-trigger {
  min-width: 180px;
  border: 0;
  border-radius: 18px;
  padding: 11px 16px;
  background:
    linear-gradient(180deg, rgba(255, 249, 232, 0.92), rgba(255, 255, 255, 0.82)),
    linear-gradient(135deg, rgba(255, 149, 97, 0.12), rgba(255, 216, 90, 0.18));
  border: 1px solid rgba(255, 255, 255, 0.88);
  box-shadow: var(--shadow-soft);
  display: grid;
  gap: 2px;
  text-align: left;
  cursor: pointer;
}

.parent-menu-kicker {
  color: var(--muted);
  font-size: 0.72rem;
  font-weight: 900;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.parent-menu-trigger strong {
  font-size: 0.95rem;
  font-family: var(--font-display);
}

.parent-menu-panel {
  position: absolute;
  top: calc(100% + 12px);
  right: 0;
  width: 280px;
  padding: 14px;
  border-radius: 24px;
  display: grid;
  gap: 10px;
  opacity: 0;
  pointer-events: none;
  transform: translateY(10px) scale(0.98);
  transition: opacity 180ms ease, transform 180ms ease;
  z-index: 30;
}

.parent-menu-panel.open {
  opacity: 1;
  pointer-events: auto;
  transform: translateY(0) scale(1);
}

.parent-menu-link {
  display: grid;
  gap: 4px;
  padding: 14px;
  border-radius: 18px;
  background: rgba(255, 255, 255, 0.74);
  border: 1px solid rgba(255, 255, 255, 0.88);
}

.parent-menu-link strong {
  font-size: 1rem;
}

.parent-menu-link span {
  color: var(--muted);
  font-size: 0.78rem;
  font-weight: 800;
}

.parent-menu-link.router-link-exact-active {
  background: linear-gradient(135deg, rgba(255, 149, 97, 0.18), rgba(255, 216, 90, 0.3));
}

.mobile-nav-shell {
  display: none;
  padding: 0 0 12px;
}

.mobile-nav-shell.open {
  display: block;
}

.mobile-nav-card {
  display: grid;
  gap: 18px;
}

.mobile-group {
  display: grid;
  gap: 10px;
}

.mobile-label {
  color: var(--muted);
  font-size: 0.76rem;
  font-weight: 900;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.mobile-links {
  display: grid;
  gap: 10px;
}

.mobile-links a {
  padding: 12px 14px;
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.78);
  border: 1px solid rgba(255, 255, 255, 0.84);
  box-shadow: var(--shadow-soft);
  font-weight: 800;
}

.mobile-links a.router-link-exact-active {
  background: linear-gradient(135deg, rgba(255, 149, 97, 0.18), rgba(255, 216, 90, 0.34));
}

.mobile-session {
  align-items: start;
}

@media (max-width: 900px) {
  .menu-toggle,
  .mobile-nav-shell {
    display: block;
  }

  .desktop-actions,
  .desktop-switcher {
    display: none;
  }

  .topbar-actions {
    justify-content: flex-start;
  }

  .brand-wrap {
    width: 100%;
    justify-content: space-between;
  }
}
</style>
