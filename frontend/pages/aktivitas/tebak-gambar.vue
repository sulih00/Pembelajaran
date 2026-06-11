<script setup lang="ts">
import AppShell from '~/components/layout/AppShell.vue'
import AttemptRecorder from '~/components/learning/AttemptRecorder.vue'
import ExerciseFeed from '~/components/learning/ExerciseFeed.vue'
import { reactive } from 'vue'
import { useBackendFallbacks } from '~/composables/useBackendFallbacks'
import { useLearningData } from '~/composables/useLearningData'

const { quizItems } = useLearningData()
const { exercisesBySlug } = useBackendFallbacks()
const selectedAnswers = reactive<Record<number, string>>({})

const labelFor = (index: number) =>
  selectedAnswers[index] === quizItems[index].answer ? 'Benar' : 'Pilih jawaban'
</script>

<template>
  <AppShell
    title="Tebak Gambar"
    subtitle="Quiz singkat dipisah ke halaman sendiri agar bank soal dan audio hint bisa ditambah dengan aman."
  >
    <section class="shell section">
      <div class="grid-two">
        <article class="glass section-card quiz-list">
          <div v-for="(item, index) in quizItems" :key="item.emoji" class="quiz-item">
            <div class="emoji">{{ item.emoji }}</div>
            <div class="body">
              <div class="options">
                <button v-for="option in item.options" :key="option" @click="selectedAnswers[index] = option">
                  {{ option }}
                </button>
              </div>
              <strong>{{ labelFor(index) }}</strong>
            </div>
          </div>
          <AttemptRecorder exercise-id="ex-guess-animal" button-label="Rekam Tebak Gambar" />
        </article>

        <article class="glass section-card">
          <ExerciseFeed slug="tebak-gambar" :fallback-exercises="exercisesBySlug['tebak-gambar']" />
        </article>
      </div>
    </section>
  </AppShell>
</template>

<style scoped>
.section {
  padding: 18px 0;
}

.quiz-list {
  display: grid;
  gap: 14px;
}

.quiz-item {
  display: grid;
  grid-template-columns: 88px 1fr;
  gap: 14px;
  padding: 16px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.65);
}

.emoji {
  display: grid;
  place-items: center;
  font-size: 2.5rem;
}

.body {
  display: grid;
  gap: 10px;
}

.options {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.options button {
  border: 0;
  border-radius: 14px;
  padding: 10px 14px;
  background: #fff;
  font-weight: 800;
  cursor: pointer;
}

@media (max-width: 720px) {
  .quiz-item {
    grid-template-columns: 1fr;
  }
}
</style>
