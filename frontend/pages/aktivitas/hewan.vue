<script setup lang="ts">
import AppShell from '~/components/layout/AppShell.vue'
import AttemptHistory from '~/components/learning/AttemptHistory.vue'
import AttemptRecorder from '~/components/learning/AttemptRecorder.vue'
import ExerciseFeed from '~/components/learning/ExerciseFeed.vue'
import { ref, computed } from 'vue'
import { useBackendFallbacks } from '~/composables/useBackendFallbacks'

const { exercisesBySlug } = useBackendFallbacks()
const selectedExerciseId = ref('')
const historyRef = ref<{ refresh: () => Promise<void> } | null>(null)

const animals = [
  { 
    name: 'Singa', 
    sound: 'Roar!', 
    color: '#FFD180',
    svg: `<svg viewBox="0 0 100 100" class="animal-svg"><circle cx="50" cy="50" r="40" fill="#FFA726"/><circle cx="50" cy="52" r="30" fill="#FFCC80"/><circle cx="35" cy="45" r="5" fill="#333"/><circle cx="65" cy="45" r="5" fill="#333"/><path d="M45 60 Q50 65 55 60" fill="none" stroke="#333" stroke-width="2"/><path d="M30 20 Q50 0 70 20" fill="none" stroke="#E65100" stroke-width="8"/></svg>`
  },
  { 
    name: 'Gajah', 
    sound: 'Pawoo!', 
    color: '#CFD8DC',
    svg: `<svg viewBox="0 0 100 100" class="animal-svg"><circle cx="50" cy="50" r="35" fill="#90A4AE"/><circle cx="25" cy="50" r="15" fill="#90A4AE"/><circle cx="75" cy="50" r="15" fill="#90A4AE"/><circle cx="40" cy="45" r="4" fill="#333"/><circle cx="60" cy="45" r="4" fill="#333"/><path d="M50 55 v15 q0 5 -5 5" fill="none" stroke="#78909C" stroke-width="6" stroke-linecap="round"/></svg>`
  },
  { 
    name: 'Monyet', 
    sound: 'Ooh ooh aah aah!', 
    color: '#BCAEA4',
    svg: `<svg viewBox="0 0 100 100" class="animal-svg"><circle cx="50" cy="50" r="35" fill="#8D6E63"/><circle cx="20" cy="50" r="10" fill="#8D6E63"/><circle cx="80" cy="50" r="10" fill="#8D6E63"/><circle cx="50" cy="55" r="25" fill="#D7CCC8"/><circle cx="40" cy="45" r="4" fill="#333"/><circle cx="60" cy="45" r="4" fill="#333"/><path d="M45 65 Q50 70 55 65" fill="none" stroke="#333" stroke-width="2"/></svg>`
  },
  { 
    name: 'Sapi', 
    sound: 'Mooo!', 
    color: '#EEEEEE',
    svg: `<svg viewBox="0 0 100 100" class="animal-svg"><circle cx="50" cy="50" r="35" fill="#FFF"/><circle cx="65" cy="35" r="10" fill="#333"/><circle cx="35" cy="65" r="8" fill="#333"/><circle cx="40" cy="45" r="4" fill="#333"/><circle cx="60" cy="45" r="4" fill="#333"/><path d="M40 60 Q50 70 60 60" fill="#FFCDD2"/><path d="M35 25 Q50 15 65 25" fill="none" stroke="#BDBDBD" stroke-width="4"/></svg>`
  },
  { 
    name: 'Ayam', 
    sound: 'Kukuruyuk!', 
    color: '#FFECB3',
    svg: `<svg viewBox="0 0 100 100" class="animal-svg"><circle cx="50" cy="55" r="30" fill="#FFF"/><path d="M50 25 Q60 15 70 25" fill="#F44336"/><circle cx="42" cy="50" r="3" fill="#333"/><circle cx="58" cy="50" r="3" fill="#333"/><path d="M50 55 l5 5 l-5 5 z" fill="#FFB300"/></svg>`
  },
  { 
    name: 'Kucing', 
    sound: 'Meow!', 
    color: '#F8BBD0',
    svg: `<svg viewBox="0 0 100 100" class="animal-svg"><path d="M30 40 L50 20 L70 40 Z" fill="#EC407A"/><circle cx="50" cy="55" r="30" fill="#F06292"/><circle cx="40" cy="50" r="4" fill="#333"/><circle cx="60" cy="50" r="4" fill="#333"/><path d="M45 65 Q50 70 55 65" fill="none" stroke="#333" stroke-width="2"/><path d="M30 60 h-10 M70 60 h10" stroke="#333" stroke-width="1"/></svg>`
  },
  { 
    name: 'Anjing', 
    sound: 'Woof woof!', 
    color: '#D7CCC8',
    svg: `<svg viewBox="0 0 100 100" class="animal-svg"><circle cx="50" cy="50" r="35" fill="#A1887F"/><path d="M20 30 Q15 50 25 70" fill="#795548"/><path d="M80 30 Q85 50 75 70" fill="#795548"/><circle cx="40" cy="45" r="4" fill="#333"/><circle cx="60" cy="45" r="4" fill="#333"/><circle cx="50" cy="60" r="5" fill="#333"/></svg>`
  },
  { 
    name: 'Bebek', 
    sound: 'Quack quack!', 
    color: '#C8E6C9',
    svg: `<svg viewBox="0 0 100 100" class="animal-svg"><circle cx="50" cy="55" r="30" fill="#FFEB3B"/><circle cx="42" cy="50" r="3" fill="#333"/><circle cx="58" cy="50" r="3" fill="#333"/><path d="M45 60 h10 q5 0 5 5 t-5 5 h-10 q-5 0-5-5 t 5-5" fill="#FF9800"/></svg>`
  }
]

const interactionCount = ref(0)
const lastAnimal = ref('')

const playAnimalSound = (animal: typeof animals[0]) => {
  lastAnimal.value = animal.name
  interactionCount.value++
  
  if (import.meta.client) {
    const utterance = new SpeechSynthesisUtterance(`${animal.name}. ${animal.sound}`)
    utterance.lang = 'id-ID'
    window.speechSynthesis.speak(utterance)
  }
}

const animalPayload = computed(() => {
  return {
    score: Math.min(100, interactionCount.value * 10),
    stars_earned: Math.min(5, Math.max(1, Math.floor(interactionCount.value / 2))),
    duration_seconds: interactionCount.value * 3,
    completed: interactionCount.value >= 5
  }
})

const handleAttemptSaved = () => {
  historyRef.value?.refresh()
}
</script>

<template>
  <AppShell
    title="Suara Hewan"
    subtitle="Klik hewan untuk mendengarkan nama dan bunyinya. Aktivitas ini melatih pengenalan audio-visual dasar."
  >
    <section class="shell section">
      <div class="grid-two">
        <article class="glass section-card">
          <h2 class="section-title">Kebun Binatang Interaktif</h2>
          <p class="section-copy">Ketuk pada hewan untuk mendengarkan suaranya.</p>
          
          <div class="animal-grid">
            <button 
              v-for="animal in animals" 
              :key="animal.name" 
              class="animal-card"
              :style="{ backgroundColor: animal.color }"
              @click="playAnimalSound(animal)"
            >
              <div class="animal-illustration" v-html="animal.svg"></div>
              <span class="animal-name">{{ animal.name }}</span>
            </button>
          </div>
          
          <div v-if="lastAnimal" class="interaction-hint">
            Terakhir diklik: <strong>{{ lastAnimal }}</strong>
          </div>
        </article>

        <article class="glass section-card">
          <h2 class="section-title">Rekam Progress</h2>
          <p class="section-copy">Simpan aktivitas belajar anak ke dashboard orang tua.</p>
          
          <div class="stats-preview">
            <div class="stat">
              <small>Klik</small>
              <strong>{{ interactionCount }}</strong>
            </div>
            <div class="stat">
              <small>Status</small>
              <strong>{{ interactionCount >= 5 ? 'Siap Simpan' : 'Eksplorasi lagi' }}</strong>
            </div>
          </div>

          <AttemptRecorder
            :exercise-id="selectedExerciseId"
            exercise-slug="hewan"
            fallback-exercise-id="ex-guess-animal"
            button-label="Simpan Progres Belajar"
            :payload="animalPayload"
            @saved="handleAttemptSaved"
          />

          <ExerciseFeed
            v-slot="{ exercises }"
            v-model:selected-exercise-id="selectedExerciseId"
            slug="hewan"
            :fallback-exercises="exercisesBySlug['tebak-gambar']"
          >
            <!-- Custom slot usage if needed, but ExerciseFeed handles it -->
          </ExerciseFeed>
        </article>
      </div>

      <div class="lower-grid">
        <article class="glass section-card">
          <AttemptHistory
            ref="historyRef"
            :exercise-id="selectedExerciseId"
            title="Riwayat Belajar Hewan"
          />
        </article>
      </div>
    </section>
  </AppShell>
</template>

<style scoped>
.section {
  padding: 18px 0;
}

.animal-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 16px;
  margin: 20px 0;
}

.animal-card {
  border: 0;
  border-radius: 24px;
  padding: 24px 16px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
  box-shadow: 0 4px 6px rgba(0,0,0,0.05);
}

.animal-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 8px 15px rgba(0,0,0,0.1);
}

.animal-illustration {
  width: 100px;
  height: 100px;
  display: flex;
  align-items: center;
  justify-content: center;
}

:deep(.animal-svg) {
  width: 100%;
  height: 100%;
}

.animal-name {
  font-weight: 800;
  font-size: 1.1rem;
  color: #333;
}

.interaction-hint {
  margin-top: 20px;
  padding: 12px;
  background: rgba(255, 255, 255, 0.5);
  border-radius: 12px;
  text-align: center;
  color: var(--muted);
}

.stats-preview {
  display: flex;
  gap: 20px;
  margin-bottom: 20px;
}

.stat {
  display: grid;
  gap: 4px;
}

.stat small {
  color: var(--muted);
  text-transform: uppercase;
  font-size: 0.7rem;
  font-weight: 800;
}

.lower-grid {
  margin-top: 24px;
}

@media (max-width: 600px) {
  .animal-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>
