<script setup lang="ts">
import { computed, ref } from 'vue'
import { useApi } from '~/composables/useApi'
import { useChildrenContext } from '~/composables/useChildrenContext'

type UploadedAsset = {
  id: string
  asset_type: string
  public_url: string
  mime_type: string
  storage_key: string
  child_id: string
  exercise_attempt_id: string
}

const props = defineProps<{
  assetType: string
  buttonLabel?: string
  getDataUrl: () => string
  exerciseAttemptId?: string
}>()

const { apiFetch } = useApi()
const config = useRuntimeConfig()
const { activeChildId, activeChild } = await useChildrenContext()
const uploading = ref(false)
const status = ref('Siap mengunggah PNG hasil latihan.')
const uploadedAsset = ref<UploadedAsset | null>(null)

const assetUrl = computed(() => {
  if (!uploadedAsset.value?.public_url) {
    return ''
  }

  return `${config.public.apiBase.replace(/\/api\/v1$/, '')}${uploadedAsset.value.public_url}`
})

const upload = async () => {
  if (!activeChildId.value) {
    status.value = 'Pilih profil anak dulu sebelum upload media.'
    return
  }

  if (!props.exerciseAttemptId) {
    status.value = 'Rekam latihan dulu agar PNG bisa terhubung ke attempt yang benar.'
    return
  }

  const dataUrl = props.getDataUrl()
  if (!dataUrl) {
    status.value = 'PNG belum tersedia dari kanvas.'
    return
  }

  uploading.value = true
  status.value = 'Mengunggah PNG hasil latihan...'

  try {
    const blob = await fetch(dataUrl).then((response) => response.blob())
    const formData = new FormData()
    formData.append('file', blob, `${props.assetType}.png`)
    formData.append('asset_type', props.assetType)
    formData.append('child_id', activeChildId.value)
    if (props.exerciseAttemptId) {
      formData.append('exercise_attempt_id', props.exerciseAttemptId)
    }

    const response = await apiFetch<{ asset: UploadedAsset; message: string }>('/media/upload', {
      method: 'POST',
      body: formData
    })

    uploadedAsset.value = response.asset
    status.value = `PNG berhasil diunggah untuk ${activeChild.value?.full_name || 'anak aktif'}${props.exerciseAttemptId ? ' dan terhubung ke latihan.' : '.'}`
  } catch {
    status.value = 'Upload belum berhasil, tetapi alur frontend sudah terhubung.'
  } finally {
    uploading.value = false
  }
}
</script>

<template>
  <div class="upload-box">
    <button class="cta cta-secondary" :disabled="uploading" @click="upload">
      {{ buttonLabel || 'Unggah PNG' }}
    </button>
    <span>{{ status }}</span>
    <a v-if="assetUrl" :href="assetUrl" target="_blank" rel="noreferrer">Lihat hasil upload</a>
  </div>
</template>

<style scoped>
.upload-box {
  display: grid;
  gap: 10px;
}

.upload-box span,
.upload-box a {
  color: var(--muted);
  font-weight: 800;
}
</style>
