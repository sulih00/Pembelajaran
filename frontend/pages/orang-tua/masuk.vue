<script setup lang="ts">
import { reactive, ref } from 'vue'
import AppShell from '~/components/layout/AppShell.vue'

const route = useRoute()
const { backendFallbacksEnabled } = useBackendMode()
const { login, register, isLoggedIn } = useAuth()

const activePanel = ref<'login' | 'register'>('login')
const loading = ref(false)
const status = ref('Masuk untuk membuka dashboard orang tua dan konteks multi-anak.')

const loginForm = reactive({
  email: 'bunda@example.com',
  password: 'password123'
})

const registerForm = reactive({
  full_name: '',
  email: '',
  password: ''
})

if (isLoggedIn.value) {
  await navigateTo('/orang-tua')
}

const targetPath = computed(() => {
  const redirect = route.query.redirect
  return typeof redirect === 'string' && redirect.startsWith('/') ? redirect : '/orang-tua'
})

const submitLogin = async () => {
  loading.value = true
  status.value = 'Memeriksa akun orang tua...'

  try {
    await login(loginForm.email, loginForm.password)
    status.value = 'Sesi aktif. Mengarahkan ke dashboard orang tua...'
    await navigateTo(targetPath.value)
  } catch {
    status.value = 'Login belum berhasil. Cek email dan password lalu coba lagi.'
  } finally {
    loading.value = false
  }
}

const submitRegister = async () => {
  loading.value = true
  status.value = 'Mendaftarkan akun orang tua...'

  try {
    const result = await register(registerForm.full_name, registerForm.email, registerForm.password)
    status.value = result.message || 'Akun dibuat. Sekarang masuk dengan kredensial tersebut.'
    activePanel.value = 'login'
    loginForm.email = registerForm.email
    loginForm.password = registerForm.password
  } catch {
    status.value = 'Registrasi belum berhasil. Pastikan semua field terisi dengan benar.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <AppShell
    title="Masuk Orang Tua"
    subtitle="Slice beta ini menyambungkan login parent dengan dashboard dan profil multi-anak yang sudah ada."
  >
    <section class="shell auth-section">
      <div class="auth-grid">
        <article class="glass section-card auth-card intro-card">
          <span class="eyebrow">Beta slice</span>
          <h2 class="section-title">Jangan anggap multi-anak selesai kalau sesi parent belum rapi.</h2>
          <p class="section-copy">
            Halaman ini menutup celah itu: orang tua bisa daftar, masuk, lalu langsung diarahkan ke dashboard dan pengelolaan profil anak.
          </p>
          <ul class="feature-list">
            <li>Refresh token disimpan bersama sesi frontend.</li>
            <li>Route orang tua diarahkan ke login jika sesi belum aktif.</li>
            <li>{{ backendFallbacksEnabled ? 'Fallback lokal masih bisa dipakai saat backend auth belum penuh.' : 'Mode backend-only aktif agar login localhost gagal jujur jika API bermasalah.' }}</li>
          </ul>
        </article>

        <article class="glass section-card auth-card">
          <div class="tab-row">
            <button type="button" :class="{ active: activePanel === 'login' }" @click="activePanel = 'login'">Masuk</button>
            <button type="button" :class="{ active: activePanel === 'register' }" @click="activePanel = 'register'">Daftar</button>
          </div>

          <form v-if="activePanel === 'login'" class="form-grid" @submit.prevent="submitLogin">
            <input v-model="loginForm.email" type="email" placeholder="Email orang tua" autocomplete="email" />
            <input v-model="loginForm.password" type="password" placeholder="Password" autocomplete="current-password" />
            <button class="cta cta-primary" type="submit" :disabled="loading">Masuk ke Dashboard</button>
          </form>

          <form v-else class="form-grid" @submit.prevent="submitRegister">
            <input v-model="registerForm.full_name" type="text" placeholder="Nama lengkap" autocomplete="name" />
            <input v-model="registerForm.email" type="email" placeholder="Email orang tua" autocomplete="email" />
            <input v-model="registerForm.password" type="password" placeholder="Password" autocomplete="new-password" />
            <button class="cta cta-secondary" type="submit" :disabled="loading">Buat Akun Orang Tua</button>
          </form>

          <p class="status-copy">{{ status }}</p>
        </article>
      </div>
    </section>
  </AppShell>
</template>

<style scoped>
.auth-section {
  padding: 18px 0 28px;
}

.auth-grid {
  display: grid;
  grid-template-columns: 1.05fr 0.95fr;
  gap: 24px;
}

.auth-card {
  min-height: 100%;
}

.intro-card {
  background:
    radial-gradient(circle at top left, rgba(104, 201, 255, 0.2), transparent 42%),
    radial-gradient(circle at bottom right, rgba(255, 149, 97, 0.18), transparent 36%),
    rgba(255, 255, 255, 0.9);
}

.eyebrow {
  display: inline-block;
  margin-bottom: 12px;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  font-size: 0.76rem;
  font-weight: 900;
  color: var(--muted);
}

.feature-list,
.form-grid {
  display: grid;
  gap: 14px;
}

.feature-list {
  margin: 18px 0 0;
  padding-left: 20px;
  color: var(--muted);
  line-height: 1.7;
}

.tab-row {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 10px;
  margin-bottom: 16px;
}

.tab-row button {
  border: 0;
  border-radius: 16px;
  padding: 12px 14px;
  background: rgba(255, 255, 255, 0.7);
  font-weight: 900;
  cursor: pointer;
}

.tab-row button.active {
  background: linear-gradient(135deg, rgba(255, 149, 97, 0.18), rgba(104, 201, 255, 0.24));
}

.form-grid input {
  border: 0;
  border-radius: 16px;
  padding: 14px 16px;
  background: rgba(255, 255, 255, 0.82);
}

.status-copy {
  margin: 18px 0 0;
  color: var(--muted);
  font-weight: 800;
  line-height: 1.7;
}

@media (max-width: 900px) {
  .auth-grid {
    grid-template-columns: 1fr;
  }
}
</style>
