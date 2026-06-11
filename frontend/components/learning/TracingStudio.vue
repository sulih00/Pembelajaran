<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'

type TracingMetrics = {
  score: number
  stars_earned: number
  duration_seconds: number
  completed: boolean
  letter: string
  progress: number
}

const emit = defineEmits<{
  metrics: [payload: TracingMetrics]
}>()

const canvasRef = ref<HTMLCanvasElement | null>(null)
const letters = ['A', 'B', 'C', 'D', 'E', 'F']
const activeLetter = ref('A')
const drawing = ref(false)
const progress = ref(0)
const score = computed(() => Math.min(100, 40 + progress.value))
const sessionStartedAt = ref(0)

const getContext = () => canvasRef.value?.getContext('2d') ?? null

const renderGuide = () => {
  const ctx = getContext()
  const canvas = canvasRef.value

  if (!ctx || !canvas) {
    return
  }

  ctx.clearRect(0, 0, canvas.width, canvas.height)
  ctx.fillStyle = '#fffdf7'
  ctx.fillRect(0, 0, canvas.width, canvas.height)
  ctx.strokeStyle = '#d7dfe8'
  ctx.setLineDash([16, 10])
  ctx.lineWidth = 10
  ctx.lineCap = 'round'
  ctx.lineJoin = 'round'
  ctx.font = 'bold 260px "Baloo 2", sans-serif'
  ctx.textAlign = 'center'
  ctx.strokeText(activeLetter.value, canvas.width / 2, 300)
  ctx.setLineDash([])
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
  ctx.strokeStyle = '#68c9ff'
  ctx.lineWidth = 18
  ctx.lineCap = 'round'
  ctx.lineJoin = 'round'
  ctx.lineTo(x, y)
  ctx.stroke()
  progress.value = Math.min(60, progress.value + 1)
}

const stopDrawing = (event: PointerEvent) => {
  if (!drawing.value || !canvasRef.value) {
    return
  }

  canvasRef.value.releasePointerCapture(event.pointerId)
  drawing.value = false
  emitMetrics()
}

const reset = () => {
  progress.value = 0
  sessionStartedAt.value = Date.now()
  renderGuide()
  emitMetrics()
}

const emitMetrics = () => {
  const durationSeconds = sessionStartedAt.value
    ? Math.max(5, Math.round((Date.now() - sessionStartedAt.value) / 1000))
    : 5
  const derivedStars = Math.min(5, Math.max(1, Math.round(score.value / 20)))

  emit('metrics', {
    score: score.value,
    stars_earned: derivedStars,
    duration_seconds: durationSeconds,
    completed: progress.value >= 20,
    letter: activeLetter.value,
    progress: progress.value
  })
}

watch(activeLetter, () => {
  reset()
})

watch(progress, () => {
  emitMetrics()
})

onMounted(() => {
  sessionStartedAt.value = Date.now()
  renderGuide()
  emitMetrics()
})

const exportImageDataUrl = () => {
  return canvasRef.value?.toDataURL('image/png') ?? ''
}

defineExpose({
  exportImageDataUrl
})
</script>

<template>
  <section id="tracing" class="shell section">
    <div class="grid-two">
      <div class="glass section-card">
        <div class="heading-row">
          <div>
            <h2 class="section-title">Belajar Menulis</h2>
            <p class="section-copy">
              Anak menebalkan huruf dengan mouse, touch, atau stylus. Skor awal ini dihitung dari
              penyelesaian jalur sebagai dasar MVP.
            </p>
          </div>
          <div class="score-card">
            <strong>{{ score }}</strong>
            <span>skor tracing</span>
          </div>
        </div>

        <div class="letter-row">
          <button
            v-for="letter in letters"
            :key="letter"
            class="letter-chip"
            :class="{ selected: activeLetter === letter }"
            @click="activeLetter = letter"
          >
            {{ letter }}
          </button>
        </div>

        <div class="canvas-frame">
          <canvas
            ref="canvasRef"
            width="460"
            height="380"
            @pointerdown="startDrawing"
            @pointermove="draw"
            @pointerup="stopDrawing"
            @pointerleave="stopDrawing"
          />
        </div>

        <div class="progress-wrap">
          <div class="progress-bar" :style="{ width: `${progress + 40}%` }"></div>
        </div>

        <div class="action-row">
          <button class="cta cta-secondary" @click="reset">Ulangi Huruf</button>
          <button class="cta cta-primary">Simpan Hasil Tracing</button>
        </div>
      </div>

      <aside class="glass section-card tips">
        <h3>Catatan Evaluasi</h3>
        <ul>
          <li>Untuk produksi, skor tracing perlu berbasis path comparison, bukan hitungan sapuan.</li>
          <li>Hasil PNG bisa diambil dari `canvas.toDataURL()` lalu dikirim ke backend.</li>
          <li>Huruf, angka, dan kata sederhana sebaiknya memakai template SVG agar konsisten.</li>
        </ul>
      </aside>
    </div>
  </section>
</template>

<style scoped>
.section {
  padding: 18px 0;
}

.heading-row {
  display: flex;
  justify-content: space-between;
  gap: 18px;
}

.score-card {
  min-width: 110px;
  padding: 14px;
  border-radius: 20px;
  background: linear-gradient(180deg, rgba(104, 201, 255, 0.18), rgba(104, 201, 255, 0.05));
  display: grid;
  text-align: center;
}

.score-card strong {
  font-size: 2rem;
  font-family: var(--font-display);
}

.score-card span {
  font-weight: 800;
  color: var(--muted);
}

.letter-row {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin: 20px 0;
}

.letter-chip {
  border: 0;
  border-radius: 18px;
  width: 54px;
  height: 54px;
  background: #fff;
  font-weight: 900;
  font-size: 1.1rem;
  cursor: pointer;
}

.letter-chip.selected {
  background: var(--mint);
  color: #0f3b2f;
}

.canvas-frame {
  padding: 16px;
  border-radius: 28px;
  background: linear-gradient(180deg, #ffffff, #f0fbff);
}

canvas {
  width: 100%;
  max-width: 460px;
  display: block;
  margin: 0 auto;
  border-radius: 20px;
  touch-action: none;
}

.progress-wrap {
  margin-top: 18px;
  height: 18px;
  border-radius: 999px;
  background: #fff;
  overflow: hidden;
}

.progress-bar {
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(90deg, var(--mint), var(--sky));
  transition: width 160ms ease;
}

.action-row {
  margin-top: 18px;
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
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
