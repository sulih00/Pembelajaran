<script setup lang="ts">
import { reactive } from 'vue'

const props = defineProps<{
  quizItems: { emoji: string; answer: string; options: string[] }[]
  parentStats: { title: string; progress: number; note: string }[]
}>()

const selectedAnswers = reactive<Record<number, string>>({})

const scoreLabel = (index: number) => {
  return selectedAnswers[index] === props.quizItems[index].answer ? 'Benar' : 'Pilih jawaban'
}
</script>

<template>
  <section class="shell section">
    <div class="grid-three">
      <article id="hitung" class="glass section-card panel">
        <span class="eyebrow">Numerasi</span>
        <h2 class="section-title">Belajar Berhitung</h2>
        <p class="section-copy">Target hari ini: masukkan 5 apel ke keranjang dan sebutkan angkanya bersama.</p>
        <div class="count-play">
          <span v-for="item in 5" :key="item">🍎</span>
        </div>
        <div class="pill">Tahap lanjut: drag and drop objek ke keranjang</div>
      </article>

      <article id="membaca" class="glass section-card panel">
        <span class="eyebrow">Literacy</span>
        <h2 class="section-title">Belajar Membaca</h2>
        <p class="section-copy">Vokal, konsonan, dan suku kata sederhana ditampilkan dengan audio pelafalan.</p>
        <div class="syllables">
          <span>ba</span>
          <span>bi</span>
          <span>bu</span>
          <span>be</span>
          <span>bo</span>
        </div>
        <button class="cta cta-primary">Putar Audio Huruf</button>
      </article>

      <article class="glass section-card panel">
        <span class="eyebrow">Reward</span>
        <h2 class="section-title">Puzzle & Reward</h2>
        <p class="section-copy">Sistem bintang, badge, dan sertifikat menjaga motivasi anak tetap stabil.</p>
        <div class="reward-row">
          <span>⭐</span>
          <span>🏅</span>
          <span>🎓</span>
        </div>
        <div class="pill">3 badge aktif dan 1 sertifikat siap dicetak</div>
      </article>
    </div>

    <div class="grid-two lower-grid">
      <article id="kuis" class="glass section-card">
        <span class="eyebrow">Quiz Cepat</span>
        <h2 class="section-title">Tebak Gambar</h2>
        <div class="quiz-list">
          <div v-for="(item, index) in quizItems" :key="item.emoji" class="quiz-item">
            <div class="quiz-emoji">{{ item.emoji }}</div>
            <div class="quiz-copy">
              <div class="quiz-options">
                <button
                  v-for="option in item.options"
                  :key="option"
                  class="quiz-option"
                  @click="selectedAnswers[index] = option"
                >
                  {{ option }}
                </button>
              </div>
              <span class="quiz-status">{{ scoreLabel(index) }}</span>
            </div>
          </div>
        </div>
      </article>

      <article id="orang-tua" class="glass section-card">
        <span class="eyebrow">Orang Tua</span>
        <h2 class="section-title">Dashboard Orang Tua</h2>
        <p class="section-copy">Progress disajikan singkat, visual, dan mudah dipantau tanpa membebani orang tua.</p>
        <div class="stats-list">
          <div v-for="stat in parentStats" :key="stat.title" class="stat-item">
            <div class="stat-head">
              <strong>{{ stat.title }}</strong>
              <span>{{ stat.progress }}%</span>
            </div>
            <div class="progress-wrap">
              <div class="progress-bar" :style="{ width: `${stat.progress}%` }"></div>
            </div>
            <small>{{ stat.note }}</small>
          </div>
        </div>
      </article>
    </div>

    <div class="grid-two lower-grid">
      <article id="puzzle" class="glass section-card">
        <span class="eyebrow">Problem Solving</span>
        <h2 class="section-title">Puzzle Edukasi</h2>
        <p class="section-copy">
          Kerangka puzzle sudah disiapkan untuk huruf, angka, dan gambar hewan dengan potongan besar
          yang cocok untuk tablet anak.
        </p>
        <div class="puzzle-board">
          <span>A</span>
          <span>1</span>
          <span>🐘</span>
        </div>
      </article>

      <article class="glass section-card">
        <span class="eyebrow">Gamifikasi</span>
        <h2 class="section-title">Reward System</h2>
        <p class="section-copy">
          Bintang, badge, level, dan sertifikat digital ditata dulu di UI agar kontrak reward tidak
          berubah-ubah saat endpoint final menyusul.
        </p>
        <div class="reward-row">
          <span>⭐</span>
          <span>🏅</span>
          <span>📜</span>
          <span>🚀</span>
        </div>
      </article>
    </div>
  </section>
</template>

<style scoped>
.section {
  padding: 18px 0 34px;
}

.eyebrow {
  display: inline-flex;
  color: var(--muted);
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  font-weight: 900;
}

.panel {
  min-height: 280px;
}

.count-play,
.syllables,
.reward-row,
.puzzle-board {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin: 18px 0;
}

.count-play span,
.syllables span,
.reward-row span,
.puzzle-board span {
  display: inline-grid;
  place-items: center;
  min-width: 62px;
  min-height: 62px;
  padding: 8px 14px;
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.7);
  font-size: 1.8rem;
  font-weight: 900;
}

.syllables span {
  font-size: 1.4rem;
}

.lower-grid {
  margin-top: 24px;
}

.quiz-list {
  display: grid;
  gap: 14px;
}

.quiz-item {
  display: grid;
  grid-template-columns: 80px 1fr;
  gap: 14px;
  padding: 16px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.6);
}

.quiz-emoji {
  display: grid;
  place-items: center;
  font-size: 2.4rem;
}

.quiz-copy {
  display: grid;
  gap: 10px;
}

.quiz-options {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.quiz-option {
  border: 0;
  border-radius: 14px;
  background: #fff;
  padding: 10px 14px;
  cursor: pointer;
  font-weight: 800;
}

.quiz-status {
  color: var(--muted);
  font-weight: 800;
}

.stats-list {
  display: grid;
  gap: 16px;
  margin-top: 14px;
}

.stat-item {
  padding: 16px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.64);
}

.stat-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
}

small {
  display: inline-block;
  margin-top: 10px;
  color: var(--muted);
}

@media (max-width: 720px) {
  .quiz-item {
    grid-template-columns: 1fr;
  }
}
</style>
