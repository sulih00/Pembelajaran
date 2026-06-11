<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

type ColoringMetrics = {
  score: number
  stars_earned: number
  duration_seconds: number
  completed: boolean
  strokes: number
  selected_color: string
}

const emit = defineEmits<{
  metrics: [payload: ColoringMetrics]
}>()

const canvasRef = ref<HTMLCanvasElement | null>(null)
const activeColor = ref('#ff7b54')
const history = ref<ImageData[]>([])
const future = ref<ImageData[]>([])
const drawing = ref(false)
const lineWidth = ref(22)
const strokeCount = ref(0)
const sessionStartedAt = ref(0)

const palette = ['#ff7b54', '#ffd166', '#6fd3c0', '#55c0ff', '#a47cf3', '#fb6f92', '#5f6caf']
const strokes = computed(() => strokeCount.value)

const getContext = () => canvasRef.value?.getContext('2d') ?? null

const drawGuide = () => {
  const ctx = getContext()

  if (!ctx || !canvasRef.value) {
    return
  }

  ctx.clearRect(0, 0, canvasRef.value.width, canvasRef.value.height)
  ctx.fillStyle = '#fffdf7'
  ctx.fillRect(0, 0, canvasRef.value.width, canvasRef.value.height)
  ctx.strokeStyle = '#d5e3ea'
  ctx.lineWidth = 6
  ctx.lineJoin = 'round'
  ctx.lineCap = 'round'

  ctx.beginPath()
  ctx.arc(230, 170, 78, 0, Math.PI * 2)
  ctx.stroke()

  ctx.beginPath()
  ctx.moveTo(170, 250)
  ctx.quadraticCurveTo(232, 214, 294, 250)
  ctx.stroke()

  ctx.beginPath()
  ctx.moveTo(165, 320)
  ctx.lineTo(220, 372)
  ctx.lineTo(220, 452)
  ctx.stroke()

  ctx.beginPath()
  ctx.moveTo(298, 320)
  ctx.lineTo(244, 372)
  ctx.lineTo(244, 452)
  ctx.stroke()

  ctx.beginPath()
  ctx.arc(230, 146, 16, 0, Math.PI * 2)
  ctx.stroke()

  saveState()
}

const saveState = () => {
  const ctx = getContext()

  if (!ctx || !canvasRef.value) {
    return
  }

  history.value.push(ctx.getImageData(0, 0, canvasRef.value.width, canvasRef.value.height))

  if (history.value.length > 30) {
    history.value.shift()
  }
}

const restoreState = (snapshot: ImageData | undefined) => {
  const ctx = getContext()

  if (!ctx || !snapshot) {
    return
  }

  ctx.putImageData(snapshot, 0, 0)
}

const pointerPosition = (event: PointerEvent) => {
  const canvas = canvasRef.value

  if (!canvas) {
    return { x: 0, y: 0 }
  }

  const rect = canvas.getBoundingClientRect()

  return {
    x: (event.clientX - rect.left) * (canvas.width / rect.width),
    y: (event.clientY - rect.top) * (canvas.height / rect.height)
  }
}

const startDrawing = (event: PointerEvent) => {
  const ctx = getContext()
  const canvas = canvasRef.value

  if (!ctx || !canvas) {
    return
  }

  canvas.setPointerCapture(event.pointerId)
  drawing.value = true
  future.value = []
  if (!sessionStartedAt.value) {
    sessionStartedAt.value = Date.now()
  }

  const { x, y } = pointerPosition(event)
  ctx.beginPath()
  ctx.moveTo(x, y)
}

const draw = (event: PointerEvent) => {
  const ctx = getContext()

  if (!ctx || !drawing.value) {
    return
  }

  const { x, y } = pointerPosition(event)
  ctx.strokeStyle = activeColor.value
  ctx.lineWidth = lineWidth.value
  ctx.lineCap = 'round'
  ctx.lineJoin = 'round'
  ctx.lineTo(x, y)
  ctx.stroke()
}

const stopDrawing = (event: PointerEvent) => {
  if (!drawing.value || !canvasRef.value) {
    return
  }

  canvasRef.value.releasePointerCapture(event.pointerId)
  drawing.value = false
  strokeCount.value += 1
  saveState()
  emitMetrics()
}

const undo = () => {
  if (history.value.length <= 1) {
    return
  }

  const current = history.value.pop()

  if (current) {
    future.value.push(current)
  }

  restoreState(history.value[history.value.length - 1])
}

const redo = () => {
  const next = future.value.pop()

  if (!next) {
    return
  }

  history.value.push(next)
  restoreState(next)
}

const resetCanvas = () => {
  history.value = []
  future.value = []
  strokeCount.value = 0
  sessionStartedAt.value = Date.now()
  drawGuide()
  emitMetrics()
}

const download = () => {
  const canvas = canvasRef.value

  if (!canvas) {
    return
  }

  const link = document.createElement('a')
  link.download = 'playlab-mewarnai.png'
  link.href = canvas.toDataURL('image/png')
  link.click()
  emitMetrics()
}

const emitMetrics = () => {
  const durationSeconds = sessionStartedAt.value
    ? Math.max(5, Math.round((Date.now() - sessionStartedAt.value) / 1000))
    : 5
  const derivedScore = Math.min(100, 45 + strokeCount.value * 8)
  const derivedStars = Math.min(5, Math.max(1, Math.round(derivedScore / 20)))

  emit('metrics', {
    score: derivedScore,
    stars_earned: derivedStars,
    duration_seconds: durationSeconds,
    completed: strokeCount.value > 0,
    strokes: strokeCount.value,
    selected_color: activeColor.value
  })
}

onMounted(() => {
  sessionStartedAt.value = Date.now()
  drawGuide()
  emitMetrics()
})

const exportImageDataUrl = () => {
  return canvasRef.value?.toDataURL('image/png') ?? ''
}

defineExpose({
  exportImageDataUrl
})

onBeforeUnmount(() => {
  history.value = []
  future.value = []
})
</script>

<template>
  <section id="warna" class="shell section">
    <div class="studio grid-two">
      <div class="glass section-card">
        <div class="heading-row">
          <div>
            <h2 class="section-title">Mewarnai Interaktif</h2>
            <p class="section-copy">Pilih warna besar, gerakkan jari, lalu simpan hasilnya sebagai PNG.</p>
          </div>
          <span class="pill">{{ strokes }} sapuan</span>
        </div>

        <div class="toolbar">
          <button
            v-for="color in palette"
            :key="color"
            class="swatch"
            :class="{ active: activeColor === color }"
            :style="{ background: color }"
            :aria-label="`Pilih warna ${color}`"
            @click="activeColor = color"
          />
        </div>

        <label class="brush">
          Ketebalan kuas
          <input v-model="lineWidth" type="range" min="8" max="38" />
        </label>

        <div class="canvas-frame">
          <canvas
            ref="canvasRef"
            width="460"
            height="520"
            @pointerdown="startDrawing"
            @pointermove="draw"
            @pointerup="stopDrawing"
            @pointerleave="stopDrawing"
          />
        </div>

        <div class="action-row">
          <button class="cta cta-secondary" @click="undo">Undo</button>
          <button class="cta cta-secondary" @click="redo">Redo</button>
          <button class="cta cta-secondary" @click="resetCanvas">Reset</button>
          <button class="cta cta-primary" @click="download">Simpan PNG</button>
        </div>
      </div>

      <aside class="glass section-card tips">
        <h3>Catatan Produk</h3>
        <ul>
          <li>Canvas dipersiapkan untuk integrasi upload ke R2 atau S3.</li>
          <li>Undo dan redo disimpan sebagai snapshot agar mudah dipahami pada MVP.</li>
          <li>Audio efek kuas bisa dipicu dari event pointer untuk versi berikutnya.</li>
        </ul>
      </aside>
    </div>
  </section>
</template>

<style scoped>
.section {
  padding: 18px 0;
}

.studio {
  align-items: start;
}

.heading-row {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  align-items: start;
}

.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin: 18px 0;
}

.swatch {
  width: 54px;
  height: 54px;
  border-radius: 18px;
  border: 4px solid rgba(255, 255, 255, 0.8);
  cursor: pointer;
}

.swatch.active {
  outline: 3px solid var(--text);
}

.brush {
  display: grid;
  gap: 8px;
  font-weight: 800;
}

.brush input {
  width: 100%;
}

.canvas-frame {
  margin-top: 20px;
  padding: 16px;
  border-radius: 28px;
  background: linear-gradient(180deg, #ffffff, #fff7e9);
  border: 1px solid rgba(35, 64, 74, 0.08);
}

canvas {
  width: 100%;
  max-width: 460px;
  display: block;
  margin: 0 auto;
  border-radius: 20px;
  touch-action: none;
  background: #fffdf7;
}

.action-row {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  margin-top: 18px;
}

.tips h3 {
  margin-top: 0;
  font-family: var(--font-display);
  font-size: 1.8rem;
}

.tips ul {
  margin: 0;
  padding-left: 18px;
  color: var(--muted);
  line-height: 1.9;
}
</style>
