<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import AppShell from '~/components/layout/AppShell.vue'
import { useApi } from '~/composables/useApi'
import { useBackendMode } from '~/composables/useBackendMode'
import { useChildrenContext } from '~/composables/useChildrenContext'

definePageMeta({
  middleware: ['parent-auth']
})

type TrackItem = {
  id: string
  slug: string
  title: string
  category: string
  description?: string
  is_active?: boolean
}

type ExerciseItem = {
  id: string
  track_id?: string
  track_slug?: string
  title: string
  difficulty: number
  kind: string
}

type AchievementItem = {
  id: string
  code: string
  title: string
  description: string
  badge_url?: string
}

const { apiFetch } = useApi()
const { backendFallbacksEnabled } = useBackendMode()
const { activeChild, activeChildId } = await useChildrenContext()

const trackStatus = ref('Muat katalog track untuk mulai uji CRUD backend.')
const exerciseStatus = ref('Pilih track lalu kelola daftar latihan dari backend.')
const achievementStatus = ref('Kelola badge dan uji pemberian achievement ke anak aktif.')

const trackForm = reactive({
  slug: '',
  title: '',
  category: 'custom',
  description: '',
  is_active: true
})

const trackEditForm = reactive({
  slug: '',
  title: '',
  category: '',
  description: '',
  is_active: true
})

const exerciseForm = reactive({
  title: '',
  difficulty: 1,
  kind: 'custom'
})

const exerciseEditForm = reactive({
  title: '',
  difficulty: 1,
  kind: ''
})

const achievementForm = reactive({
  code: '',
  title: '',
  description: '',
  badge_url: ''
})

const achievementEditForm = reactive({
  code: '',
  title: '',
  description: '',
  badge_url: ''
})

const selectedTrackSlug = ref('')
const selectedExerciseId = ref('')
const selectedAchievementId = ref('')
const savingTrack = ref(false)
const savingExercise = ref(false)
const savingAchievement = ref(false)

const loadTracks = async () => {
  try {
    const response = await apiFetch<{ tracks: TrackItem[] }>('/learning/tracks')
    return response.tracks
  } catch {
    if (!backendFallbacksEnabled.value) {
      throw new Error('track catalog unavailable')
    }

    return []
  }
}

const { data: tracksData, refresh: refreshTracks } = await useAsyncData('backend-lab-tracks', loadTracks)

const tracks = computed(() => tracksData.value || [])
const selectedTrack = computed(() => tracks.value.find((track) => track.slug === selectedTrackSlug.value) || null)

watch(
  tracks,
  (items) => {
    if (!selectedTrackSlug.value && items.length) {
      selectedTrackSlug.value = items[0].slug
    }

    if (selectedTrackSlug.value && !items.some((track) => track.slug === selectedTrackSlug.value)) {
      selectedTrackSlug.value = items[0]?.slug || ''
    }
  },
  { immediate: true }
)

watch(
  selectedTrack,
  (track) => {
    trackEditForm.slug = track?.slug || ''
    trackEditForm.title = track?.title || ''
    trackEditForm.category = track?.category || ''
    trackEditForm.description = track?.description || ''
    trackEditForm.is_active = track?.is_active ?? true
  },
  { immediate: true }
)

const { data: exercisesData, refresh: refreshExercises } = await useAsyncData(
  `backend-lab-exercises-${selectedTrackSlug.value}`,
  async () => {
    if (!selectedTrackSlug.value) {
      return []
    }

    try {
      const response = await apiFetch<{ exercises: ExerciseItem[] }>(`/learning/tracks/${selectedTrackSlug.value}/exercises`)
      return response.exercises
    } catch {
      if (!backendFallbacksEnabled.value) {
        throw new Error('track exercises unavailable')
      }

      return []
    }
  },
  { watch: [selectedTrackSlug] }
)

const exercises = computed(() => exercisesData.value || [])
const selectedExercise = computed(() => exercises.value.find((exercise) => exercise.id === selectedExerciseId.value) || null)

watch(
  exercises,
  (items) => {
    if (!selectedExerciseId.value && items.length) {
      selectedExerciseId.value = items[0].id
    }

    if (selectedExerciseId.value && !items.some((exercise) => exercise.id === selectedExerciseId.value)) {
      selectedExerciseId.value = items[0]?.id || ''
    }
  },
  { immediate: true }
)

watch(
  selectedExercise,
  (exercise) => {
    exerciseEditForm.title = exercise?.title || ''
    exerciseEditForm.difficulty = exercise?.difficulty || 1
    exerciseEditForm.kind = exercise?.kind || ''
  },
  { immediate: true }
)

const { data: achievementsData, refresh: refreshAchievements } = await useAsyncData(
  'backend-lab-achievements',
  async () => {
    try {
      const response = await apiFetch<{ achievements: AchievementItem[] }>('/achievements')
      return response.achievements
    } catch {
      if (!backendFallbacksEnabled.value) {
        throw new Error('achievement catalog unavailable')
      }

      return []
    }
  }
)

const achievements = computed(() => achievementsData.value || [])
const selectedAchievement = computed(() => achievements.value.find((item) => item.id === selectedAchievementId.value) || null)

watch(
  achievements,
  (items) => {
    if (!selectedAchievementId.value && items.length) {
      selectedAchievementId.value = items[0].id
    }

    if (selectedAchievementId.value && !items.some((item) => item.id === selectedAchievementId.value)) {
      selectedAchievementId.value = items[0]?.id || ''
    }
  },
  { immediate: true }
)

watch(
  selectedAchievement,
  (item) => {
    achievementEditForm.code = item?.code || ''
    achievementEditForm.title = item?.title || ''
    achievementEditForm.description = item?.description || ''
    achievementEditForm.badge_url = item?.badge_url || ''
  },
  { immediate: true }
)

const createTrack = async () => {
  savingTrack.value = true
  trackStatus.value = 'Menyimpan track baru ke backend...'
  try {
    await apiFetch('/learning/tracks', {
      method: 'POST',
      body: { ...trackForm }
    })
    await refreshTracks()
    trackStatus.value = 'Track baru berhasil dibuat.'
    trackForm.slug = ''
    trackForm.title = ''
    trackForm.category = 'custom'
    trackForm.description = ''
    trackForm.is_active = true
  } catch {
    trackStatus.value = 'Gagal membuat track dari frontend.'
  } finally {
    savingTrack.value = false
  }
}

const updateTrack = async () => {
  if (!selectedTrackSlug.value) {
    trackStatus.value = 'Pilih track yang ingin diubah.'
    return
  }

  savingTrack.value = true
  trackStatus.value = 'Menyimpan perubahan track...'
  try {
    await apiFetch(`/learning/tracks/${selectedTrackSlug.value}`, {
      method: 'PATCH',
      body: { ...trackEditForm }
    })
    await refreshTracks()
    selectedTrackSlug.value = trackEditForm.slug || selectedTrackSlug.value
    trackStatus.value = 'Track berhasil diperbarui.'
  } catch {
    trackStatus.value = 'Gagal memperbarui track.'
  } finally {
    savingTrack.value = false
  }
}

const deleteTrack = async () => {
  if (!selectedTrackSlug.value) {
    trackStatus.value = 'Pilih track yang ingin dihapus.'
    return
  }

  if (import.meta.client && !window.confirm(`Hapus track ${selectedTrackSlug.value}?`)) {
    return
  }

  savingTrack.value = true
  trackStatus.value = 'Menghapus track...'
  try {
    await apiFetch(`/learning/tracks/${selectedTrackSlug.value}`, { method: 'DELETE' })
    await refreshTracks()
    await refreshExercises()
    trackStatus.value = 'Track berhasil dihapus.'
  } catch {
    trackStatus.value = 'Gagal menghapus track.'
  } finally {
    savingTrack.value = false
  }
}

const createExercise = async () => {
  if (!selectedTrackSlug.value) {
    exerciseStatus.value = 'Pilih track dulu sebelum menambah latihan.'
    return
  }

  savingExercise.value = true
  exerciseStatus.value = 'Menyimpan latihan baru...'
  try {
    await apiFetch('/learning/exercises', {
      method: 'POST',
      body: {
        track_slug: selectedTrackSlug.value,
        title: exerciseForm.title,
        difficulty: exerciseForm.difficulty,
        kind: exerciseForm.kind
      }
    })
    await refreshExercises()
    exerciseStatus.value = 'Latihan berhasil dibuat.'
    exerciseForm.title = ''
    exerciseForm.difficulty = 1
    exerciseForm.kind = 'custom'
  } catch {
    exerciseStatus.value = 'Gagal membuat latihan.'
  } finally {
    savingExercise.value = false
  }
}

const updateExercise = async () => {
  if (!selectedExerciseId.value) {
    exerciseStatus.value = 'Pilih latihan yang ingin diubah.'
    return
  }

  savingExercise.value = true
  exerciseStatus.value = 'Menyimpan perubahan latihan...'
  try {
    await apiFetch(`/learning/exercises/${selectedExerciseId.value}`, {
      method: 'PATCH',
      body: {
        title: exerciseEditForm.title,
        difficulty: exerciseEditForm.difficulty,
        kind: exerciseEditForm.kind
      }
    })
    await refreshExercises()
    exerciseStatus.value = 'Latihan berhasil diperbarui.'
  } catch {
    exerciseStatus.value = 'Gagal memperbarui latihan.'
  } finally {
    savingExercise.value = false
  }
}

const deleteExercise = async () => {
  if (!selectedExerciseId.value) {
    exerciseStatus.value = 'Pilih latihan yang ingin dihapus.'
    return
  }

  if (import.meta.client && !window.confirm('Hapus latihan terpilih?')) {
    return
  }

  savingExercise.value = true
  exerciseStatus.value = 'Menghapus latihan...'
  try {
    await apiFetch(`/learning/exercises/${selectedExerciseId.value}`, { method: 'DELETE' })
    await refreshExercises()
    exerciseStatus.value = 'Latihan berhasil dihapus.'
  } catch {
    exerciseStatus.value = 'Gagal menghapus latihan.'
  } finally {
    savingExercise.value = false
  }
}

const createAchievement = async () => {
  savingAchievement.value = true
  achievementStatus.value = 'Menyimpan badge baru...'
  try {
    await apiFetch('/achievements', {
      method: 'POST',
      body: { ...achievementForm }
    })
    await refreshAchievements()
    achievementStatus.value = 'Badge berhasil dibuat.'
    achievementForm.code = ''
    achievementForm.title = ''
    achievementForm.description = ''
    achievementForm.badge_url = ''
  } catch {
    achievementStatus.value = 'Gagal membuat badge.'
  } finally {
    savingAchievement.value = false
  }
}

const updateAchievement = async () => {
  if (!selectedAchievementId.value) {
    achievementStatus.value = 'Pilih badge yang ingin diubah.'
    return
  }

  savingAchievement.value = true
  achievementStatus.value = 'Menyimpan perubahan badge...'
  try {
    await apiFetch(`/achievements/${selectedAchievementId.value}`, {
      method: 'PATCH',
      body: { ...achievementEditForm }
    })
    await refreshAchievements()
    achievementStatus.value = 'Badge berhasil diperbarui.'
  } catch {
    achievementStatus.value = 'Gagal memperbarui badge.'
  } finally {
    savingAchievement.value = false
  }
}

const deleteAchievement = async () => {
  if (!selectedAchievementId.value) {
    achievementStatus.value = 'Pilih badge yang ingin dihapus.'
    return
  }

  if (import.meta.client && !window.confirm('Hapus badge terpilih?')) {
    return
  }

  savingAchievement.value = true
  achievementStatus.value = 'Menghapus badge...'
  try {
    await apiFetch(`/achievements/${selectedAchievementId.value}`, { method: 'DELETE' })
    await refreshAchievements()
    achievementStatus.value = 'Badge berhasil dihapus.'
  } catch {
    achievementStatus.value = 'Gagal menghapus badge.'
  } finally {
    savingAchievement.value = false
  }
}

const grantAchievement = async () => {
  if (!activeChildId.value || !selectedAchievementId.value) {
    achievementStatus.value = 'Pilih anak aktif dan badge yang ingin diberikan.'
    return
  }

  savingAchievement.value = true
  achievementStatus.value = 'Memberikan badge ke anak aktif...'
  try {
    await apiFetch(`/children/${activeChildId.value}/achievements/grant`, {
      method: 'POST',
      body: { achievement_id: selectedAchievementId.value }
    })
    achievementStatus.value = `Badge berhasil diberikan ke ${activeChild.value?.full_name || 'anak aktif'}.`
  } catch {
    achievementStatus.value = 'Gagal memberikan badge ke anak aktif.'
  } finally {
    savingAchievement.value = false
  }
}
</script>

<template>
  <AppShell
    title="Lab Backend"
    subtitle="Panel ini memakai endpoint CRUD backend secara langsung supaya user bisa uji data master tanpa keluar dari frontend."
  >
    <section class="shell section">
      <div class="grid-two">
        <article class="glass section-card">
          <h2 class="section-title">Learning Tracks</h2>
          <div class="stack">
            <select v-model="selectedTrackSlug">
              <option disabled value="">Pilih track</option>
              <option v-for="track in tracks" :key="track.id" :value="track.slug">
                {{ track.title }} • {{ track.slug }}
              </option>
            </select>

            <div class="form-grid">
              <input v-model="trackForm.slug" type="text" placeholder="slug track baru" />
              <input v-model="trackForm.title" type="text" placeholder="judul track baru" />
              <input v-model="trackForm.category" type="text" placeholder="kategori track" />
              <textarea v-model="trackForm.description" rows="3" placeholder="deskripsi track"></textarea>
            </div>
            <button class="cta cta-primary" :disabled="savingTrack" @click="createTrack">Buat Track</button>

            <div v-if="selectedTrack" class="editor-box">
              <h3>Edit Track</h3>
              <div class="form-grid">
                <input v-model="trackEditForm.slug" type="text" placeholder="slug" />
                <input v-model="trackEditForm.title" type="text" placeholder="judul" />
                <input v-model="trackEditForm.category" type="text" placeholder="kategori" />
                <textarea v-model="trackEditForm.description" rows="3" placeholder="deskripsi"></textarea>
              </div>
              <div class="action-row">
                <button class="cta cta-secondary" :disabled="savingTrack" @click="updateTrack">Update Track</button>
                <button class="cta danger-button" :disabled="savingTrack" @click="deleteTrack">Hapus Track</button>
              </div>
            </div>

            <span class="status-copy">{{ trackStatus }}</span>
          </div>
        </article>

        <article class="glass section-card">
          <h2 class="section-title">Exercises per Track</h2>
          <div class="stack">
            <select v-model="selectedExerciseId" :disabled="!exercises.length">
              <option disabled value="">Pilih latihan</option>
              <option v-for="exercise in exercises" :key="exercise.id" :value="exercise.id">
                {{ exercise.title }} • {{ exercise.kind }}
              </option>
            </select>

            <div class="form-grid">
              <input v-model="exerciseForm.title" type="text" placeholder="judul latihan baru" />
              <input v-model.number="exerciseForm.difficulty" type="number" min="1" max="10" placeholder="difficulty" />
              <input v-model="exerciseForm.kind" type="text" placeholder="jenis latihan" />
            </div>
            <button class="cta cta-primary" :disabled="savingExercise" @click="createExercise">Buat Latihan</button>

            <div v-if="selectedExercise" class="editor-box">
              <h3>Edit Latihan</h3>
              <div class="form-grid">
                <input v-model="exerciseEditForm.title" type="text" placeholder="judul latihan" />
                <input v-model.number="exerciseEditForm.difficulty" type="number" min="1" max="10" placeholder="difficulty" />
                <input v-model="exerciseEditForm.kind" type="text" placeholder="jenis latihan" />
              </div>
              <div class="action-row">
                <button class="cta cta-secondary" :disabled="savingExercise" @click="updateExercise">Update Latihan</button>
                <button class="cta danger-button" :disabled="savingExercise" @click="deleteExercise">Hapus Latihan</button>
              </div>
            </div>

            <span class="status-copy">{{ exerciseStatus }}</span>
          </div>
        </article>
      </div>

      <div class="lower-grid">
        <article class="glass section-card">
          <h2 class="section-title">Achievement Catalog</h2>
          <p class="section-copy">
            Anak aktif sekarang: <strong>{{ activeChild?.full_name || 'belum dipilih' }}</strong>.
          </p>
          <div class="stack">
            <select v-model="selectedAchievementId">
              <option disabled value="">Pilih badge</option>
              <option v-for="achievement in achievements" :key="achievement.id" :value="achievement.id">
                {{ achievement.title }} • {{ achievement.code }}
              </option>
            </select>

            <div class="form-grid">
              <input v-model="achievementForm.code" type="text" placeholder="kode badge baru" />
              <input v-model="achievementForm.title" type="text" placeholder="judul badge baru" />
              <textarea v-model="achievementForm.description" rows="3" placeholder="deskripsi badge"></textarea>
              <input v-model="achievementForm.badge_url" type="text" placeholder="URL badge opsional" />
            </div>
            <button class="cta cta-primary" :disabled="savingAchievement" @click="createAchievement">Buat Badge</button>

            <div v-if="selectedAchievement" class="editor-box">
              <h3>Edit Badge</h3>
              <div class="form-grid">
                <input v-model="achievementEditForm.code" type="text" placeholder="kode badge" />
                <input v-model="achievementEditForm.title" type="text" placeholder="judul badge" />
                <textarea v-model="achievementEditForm.description" rows="3" placeholder="deskripsi badge"></textarea>
                <input v-model="achievementEditForm.badge_url" type="text" placeholder="URL badge" />
              </div>
              <div class="action-row">
                <button class="cta cta-secondary" :disabled="savingAchievement" @click="updateAchievement">Update Badge</button>
                <button class="cta cta-secondary" :disabled="savingAchievement || !activeChildId" @click="grantAchievement">Berikan ke Anak Aktif</button>
                <button class="cta danger-button" :disabled="savingAchievement" @click="deleteAchievement">Hapus Badge</button>
              </div>
            </div>

            <span class="status-copy">{{ achievementStatus }}</span>
          </div>
        </article>
      </div>
    </section>
  </AppShell>
</template>

<style scoped>
.section {
  padding: 18px 0 28px;
}

.lower-grid {
  margin-top: 24px;
}

.stack,
.form-grid {
  display: grid;
  gap: 14px;
}

select,
input,
textarea {
  border: 0;
  border-radius: 16px;
  padding: 14px 16px;
  background: rgba(255, 255, 255, 0.78);
  color: var(--text);
}

textarea {
  resize: vertical;
}

.editor-box {
  padding: 18px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.62);
  display: grid;
  gap: 14px;
}

.editor-box h3 {
  margin: 0;
  font-family: var(--font-display);
}

.action-row {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}

.status-copy {
  color: var(--muted);
  font-weight: 800;
  line-height: 1.7;
}

.danger-button {
  background: rgba(182, 42, 42, 0.12);
  color: #8d1c1c;
}
</style>
