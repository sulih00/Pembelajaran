<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import AppShell from '~/components/layout/AppShell.vue'
import { useApi } from '~/composables/useApi'
import { useChildrenContext } from '~/composables/useChildrenContext'
import { useBackendFallbacks, type ChildProfile } from '~/composables/useBackendFallbacks'

const { apiFetch } = useApi()
const { children, activeChild, activeChildId, refresh, setActiveChild } = await useChildrenContext()
const { mediaAssets: fallbackMediaAssets } = useBackendFallbacks()

const savingCreate = ref(false)
const savingEdit = ref(false)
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
const parentIdForCreate = computed(() => activeChild.value?.parent_id || childCards.value[0]?.parent_id || 'parent-1')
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
    return {
      assets: fallbackMediaAssets.filter((asset) => asset.child_id === activeChildId.value)
    }
  }
}, { watch: [activeChildId] })

const mediaCards = computed(() => mediaData.value?.assets ?? [])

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
    createStatus.value = 'Backend atau database belum siap penuh, tetapi form sudah terhubung.'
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
    editStatus.value = 'Perubahan belum tersimpan ke backend, tetapi alur edit sudah terhubung.'
  } finally {
    savingEdit.value = false
  }
}
</script>

<template>
  <AppShell
    title="Profil Anak"
    subtitle="Kelola daftar anak, pilih anak aktif, dan ubah data dasar tanpa meninggalkan alur dashboard orang tua."
  >
    <section class="shell section">
      <div class="grid-two">
        <article class="glass section-card">
          <h2 class="section-title">Daftar Anak</h2>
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

        <article class="glass section-card">
          <h2 class="section-title">Tambah Anak</h2>
          <div class="form-grid">
            <input v-model="createForm.full_name" type="text" placeholder="Nama anak" />
            <input v-model="createForm.birth_date" type="date" />
            <input v-model.number="createForm.learning_level" type="number" min="1" max="10" />
            <input v-model="createForm.avatar_url" type="text" placeholder="URL avatar opsional" />
          </div>
          <div class="action-box">
            <button class="cta cta-primary" :disabled="savingCreate" @click="createChild">Tambah Profil Anak</button>
            <span>{{ createStatus }}</span>
          </div>
        </article>
      </div>

      <div class="lower-grid">
        <article class="glass section-card">
          <h2 class="section-title">Edit Anak Aktif</h2>
          <div class="form-grid">
            <input v-model="editForm.full_name" type="text" placeholder="Nama anak" />
            <input v-model="editForm.birth_date" type="date" />
            <input v-model.number="editForm.learning_level" type="number" min="1" max="10" />
            <input v-model="editForm.avatar_url" type="text" placeholder="URL avatar opsional" />
          </div>
          <div class="action-box">
            <button class="cta cta-secondary" :disabled="savingEdit" @click="updateChild">Simpan Perubahan</button>
            <span>{{ editStatus }}</span>
          </div>
        </article>
      </div>

      <div class="lower-grid">
        <article class="glass section-card">
          <h2 class="section-title">Riwayat Media Anak</h2>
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
}

.child-card.active {
  outline: 3px solid var(--mint);
}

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
</style>
