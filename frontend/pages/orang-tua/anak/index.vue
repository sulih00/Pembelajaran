<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import AppShell from '~/components/layout/AppShell.vue'
import { useApi } from '~/composables/useApi'
import { useBackendMode } from '~/composables/useBackendMode'
import { useChildrenContext } from '~/composables/useChildrenContext'
import { useBackendFallbacks, type ChildProfile } from '~/composables/useBackendFallbacks'

definePageMeta({
  middleware: ['parent-auth']
})

const { apiFetch } = useApi()
const { backendFallbacksEnabled } = useBackendMode()
const { children, activeChild, activeChildId, refresh, setActiveChild } = await useChildrenContext()
const { mediaAssets: fallbackMediaAssets } = useBackendFallbacks()

const savingCreate = ref(false)
const savingEdit = ref(false)
const deletingChild = ref(false)
const createStatus = ref('Siap menambahkan profil anak baru.')
const editStatus = ref('Pilih anak aktif lalu ubah data dasarnya.')

const createForm = reactive({
  full_name: '',
  birth_date: '',
  learning_level: 1,
  avatar_url: ''
})

const editForm = reactive({
  full_name: '',
  birth_date: '',
  learning_level: 1,
  avatar_url: ''
})

watch(
  activeChild,
  (child) => {
    if (!child) {
      return
    }

    editForm.full_name = child.full_name
    editForm.birth_date = child.birth_date
    editForm.learning_level = child.learning_level
    editForm.avatar_url = child.avatar_url || ''
  },
  { immediate: true }
)

const childCards = computed(() => children.value as ChildProfile[])
const parentIdForCreate = computed(() => activeChild.value?.parent_id || childCards.value[0]?.parent_id || '')
const mediaBaseUrl = useRuntimeConfig().public.apiBase.replace(/\/api\/v1$/, '')

type MediaResponse = {
  assets: {
    id: string
    asset_type: string
    public_url: string
    mime_type: string
    exercise_attempt_id?: string
    child_id?: string
  }[]
}

const { data: mediaData, refresh: refreshMedia } = await useAsyncData('children-media-history', async () => {
  if (!activeChildId.value) {
    return { assets: [] }
  }

  try {
    return await apiFetch<MediaResponse>(`/children/${activeChildId.value}/media`)
  } catch {
    if (!backendFallbacksEnabled.value) {
      throw new Error('children media unavailable')
    }

    return {
      assets: fallbackMediaAssets.filter((asset) => asset.child_id === activeChildId.value)
    }
  }
}, { watch: [activeChildId] })

const mediaCards = computed(() => mediaData.value?.assets ?? [])
const totalChildren = computed(() => childCards.value.length)
const averageLevel = computed(() => {
  if (!childCards.value.length) {
    return 0
  }

  const total = childCards.value.reduce((sum, child) => sum + Number(child.learning_level || 0), 0)
  return Math.round((total / childCards.value.length) * 10) / 10
})
const activeMediaCount = computed(() => mediaCards.value.length)
const activeChildLabel = computed(() => activeChild.value?.full_name || 'Belum ada anak aktif')

const createChild = async () => {
  savingCreate.value = true
  createStatus.value = 'Menyimpan profil anak...'

  try {
    const child = await apiFetch<ChildProfile>('/children', {
      method: 'POST',
      body: {
        parent_id: parentIdForCreate.value,
        full_name: createForm.full_name,
        birth_date: createForm.birth_date,
        learning_level: createForm.learning_level,
        avatar_url: createForm.avatar_url
      }
    })

    await refresh()
    await refreshMedia()
    setActiveChild(child.id)

    createForm.full_name = ''
    createForm.birth_date = ''
    createForm.learning_level = 1
    createForm.avatar_url = ''
    createStatus.value = 'Profil anak berhasil ditambahkan.'
  } catch {
    createStatus.value = backendFallbacksEnabled.value
      ? 'Backend atau database belum siap penuh, tetapi form sudah terhubung.'
      : 'Gagal menyimpan profil anak ke backend localhost.'
  } finally {
    savingCreate.value = false
  }
}

const updateChild = async () => {
  if (!activeChildId.value) {
    editStatus.value = 'Pilih anak aktif dulu.'
    return
  }

  savingEdit.value = true
  editStatus.value = 'Menyimpan perubahan profil...'

  try {
    await apiFetch<ChildProfile>(`/children/${activeChildId.value}`, {
      method: 'PATCH',
      body: {
        full_name: editForm.full_name,
        birth_date: editForm.birth_date,
        learning_level: editForm.learning_level,
        avatar_url: editForm.avatar_url
      }
    })

    await refresh()
    await refreshMedia()
    editStatus.value = 'Perubahan profil berhasil disimpan.'
  } catch {
    editStatus.value = backendFallbacksEnabled.value
      ? 'Perubahan belum tersimpan ke backend, tetapi alur edit sudah terhubung.'
      : 'Gagal menyimpan perubahan profil ke backend localhost.'
  } finally {
    savingEdit.value = false
  }
}

const removeChild = async () => {
  if (!activeChildId.value) {
    editStatus.value = 'Pilih anak aktif dulu.'
    return
  }

  if (import.meta.client && !window.confirm(`Hapus profil ${activeChild.value?.full_name || 'anak ini'}?`)) {
    return
  }

  deletingChild.value = true
  editStatus.value = 'Menghapus profil anak...'

  try {
    await apiFetch(`/children/${activeChildId.value}`, {
      method: 'DELETE'
    })

    await refresh()
    await refreshMedia()
    editStatus.value = 'Profil anak berhasil dihapus.'
  } catch {
    editStatus.value = backendFallbacksEnabled.value
      ? 'Penghapusan belum tersimpan ke backend, tetapi tombol sudah terhubung.'
      : 'Gagal menghapus profil anak di backend localhost.'
  } finally {
    deletingChild.value = false
  }
}
</script>

<template>
  <AppShell
    title="Profil Anak"
    subtitle="Kelola daftar anak, pilih anak aktif, dan ubah data dasar tanpa meninggalkan alur dashboard orang tua."
  >
    <section class="shell section">
      <div class="profile-hero">
        <article class="glass section-card hero-card">
          <span class="eyebrow">Manajemen Profil</span>
          <h2>{{ activeChildLabel }}</h2>
          <p>
            Halaman ini saya pecah supaya user bisa fokus mengelola identitas anak, mengganti anak aktif, dan menguji alur CRUD tanpa tercampur dengan dashboard progres.
          </p>
          <div class="hero-chips">
            <span>{{ totalChildren }} profil terdaftar</span>
            <span>Rata-rata level {{ averageLevel }}</span>
            <span>{{ activeMediaCount }} media aktif</span>
          </div>
        </article>

        <article class="glass section-card status-card">
          <span class="eyebrow">Kesiapan Uji Coba</span>
          <div class="status-stack">
            <div>
              <small>Tambah profil</small>
              <strong>{{ createStatus }}</strong>
            </div>
            <div>
              <small>Edit profil</small>
              <strong>{{ editStatus }}</strong>
            </div>
          </div>
        </article>
      </div>

      <div class="grid-two">
        <article class="glass section-card content-panel">
          <div class="panel-heading">
            <div>
              <span class="eyebrow">Pilihan Cepat</span>
              <h2 class="section-title">Daftar Anak</h2>
            </div>
            <p>Pilih kartu anak untuk langsung mengubah konteks dashboard dan seluruh endpoint yang sedang diuji.</p>
          </div>
          <div class="child-list">
            <button
              v-for="child in childCards"
              :key="child.id"
              class="child-card"
              :class="{ active: child.id === activeChildId }"
              @click="setActiveChild(child.id)"
            >
              <strong>{{ child.full_name }}</strong>
              <span>{{ child.birth_date }} • Level {{ child.learning_level }}</span>
            </button>
          </div>
        </article>

        <article class="glass section-card content-panel">
          <div class="panel-heading">
            <div>
              <span class="eyebrow">Aksi Baru</span>
              <h2 class="section-title">Tambah Anak</h2>
            </div>
            <p>Form dibuat ringkas agar user bisa langsung menambah data lalu mengecek hasilnya pada daftar dan dashboard.</p>
          </div>
          <div class="form-grid">
            <label class="field">
              <span>Nama anak</span>
              <input v-model="createForm.full_name" type="text" placeholder="Nama anak" />
            </label>
            <label class="field">
              <span>Tanggal lahir</span>
              <input v-model="createForm.birth_date" type="date" />
            </label>
            <label class="field">
              <span>Level belajar</span>
              <input v-model.number="createForm.learning_level" type="number" min="1" max="10" />
            </label>
            <label class="field">
              <span>Avatar opsional</span>
              <input v-model="createForm.avatar_url" type="text" placeholder="URL avatar opsional" />
            </label>
          </div>
          <div class="action-box">
            <button class="cta cta-primary" :disabled="savingCreate" @click="createChild">Tambah Profil Anak</button>
            <span>{{ createStatus }}</span>
          </div>
        </article>
      </div>

      <div class="grid-two lower-grid">
        <article class="glass section-card content-panel">
          <div class="panel-heading">
            <div>
              <span class="eyebrow">Perubahan Data</span>
              <h2 class="section-title">Edit Anak Aktif</h2>
            </div>
            <p>Bagian edit dipisah agar user tidak salah menimpa data saat sedang menambahkan profil baru.</p>
          </div>
          <div class="form-grid">
            <label class="field">
              <span>Nama anak</span>
              <input v-model="editForm.full_name" type="text" placeholder="Nama anak" />
            </label>
            <label class="field">
              <span>Tanggal lahir</span>
              <input v-model="editForm.birth_date" type="date" />
            </label>
            <label class="field">
              <span>Level belajar</span>
              <input v-model.number="editForm.learning_level" type="number" min="1" max="10" />
            </label>
            <label class="field">
              <span>Avatar opsional</span>
              <input v-model="editForm.avatar_url" type="text" placeholder="URL avatar opsional" />
            </label>
          </div>
          <div class="action-box">
            <button class="cta cta-secondary" :disabled="savingEdit" @click="updateChild">Simpan Perubahan</button>
            <button class="cta danger-button" :disabled="deletingChild || !activeChildId" @click="removeChild">Hapus Anak Aktif</button>
            <span>{{ editStatus }}</span>
          </div>
        </article>

        <article class="glass section-card content-panel">
          <div class="panel-heading">
            <div>
              <span class="eyebrow">Riwayat Karya</span>
              <h2 class="section-title">Media Anak Aktif</h2>
            </div>
            <p>Output dari endpoint media dipajang di halaman yang sama agar perubahan backend mudah diverifikasi user.</p>
          </div>
          <div class="media-list">
            <div v-for="asset in mediaCards" :key="asset.id" class="media-card">
              <strong>{{ asset.asset_type }}</strong>
              <span>{{ asset.exercise_attempt_id || 'tanpa attempt' }}</span>
              <a :href="`${mediaBaseUrl}${asset.public_url}`" target="_blank" rel="noreferrer">Buka file</a>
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

.profile-hero {
  display: grid;
  grid-template-columns: 1.25fr 0.75fr;
  gap: 20px;
  margin-bottom: 24px;
}

.hero-card,
.status-card,
.content-panel {
  display: grid;
  gap: 16px;
}

.hero-card h2 {
  margin: 0;
  font-family: var(--font-display);
  font-size: clamp(2rem, 4vw, 3.2rem);
}

.hero-card p,
.panel-heading p {
  margin: 0;
  color: var(--muted);
  line-height: 1.8;
}

.eyebrow {
  text-transform: uppercase;
  letter-spacing: 0.08em;
  font-size: 0.75rem;
  color: var(--muted);
  font-weight: 800;
}

.hero-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.hero-chips span {
  padding: 10px 14px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.74);
  font-weight: 800;
}

.status-card {
  align-content: start;
  background:
    radial-gradient(circle at top left, rgba(255, 214, 138, 0.42), transparent 48%),
    rgba(255, 255, 255, 0.64);
}

.status-stack {
  display: grid;
  gap: 12px;
}

.status-stack div {
  padding: 16px;
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.78);
  display: grid;
  gap: 6px;
}

.status-stack small {
  color: var(--muted);
  font-weight: 800;
}

.panel-heading {
  display: grid;
  gap: 8px;
}

.child-list,
.form-grid {
  display: grid;
  gap: 14px;
}

.child-card {
  border: 0;
  text-align: left;
  padding: 16px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.68);
  display: grid;
  gap: 6px;
  cursor: pointer;
  transition: transform 180ms ease, box-shadow 180ms ease;
}

.child-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-soft);
}

.child-card.active {
  outline: 3px solid var(--mint);
}

.field {
  display: grid;
  gap: 8px;
}

.field span,
.child-card span,
.action-box span {
  color: var(--muted);
  font-weight: 800;
}

.form-grid input {
  border: 0;
  border-radius: 16px;
  padding: 14px 16px;
  background: rgba(255, 255, 255, 0.76);
}

.action-box {
  display: grid;
  gap: 10px;
  margin-top: 18px;
}

.danger-button {
  background: rgba(182, 42, 42, 0.12);
  color: #8d1c1c;
}

.lower-grid {
  margin-top: 24px;
}

.media-list {
  display: grid;
  gap: 14px;
}

.media-card {
  padding: 16px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.68);
  display: grid;
  gap: 6px;
}

.media-card span,
.media-card a {
  color: var(--muted);
  font-weight: 800;
}

@media (max-width: 900px) {
  .profile-hero {
    grid-template-columns: 1fr;
  }
}
</style>
