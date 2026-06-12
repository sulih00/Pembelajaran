<script setup lang="ts">
import type {
  LearningDomain,
  LearningStage,
  ParentJourneyStep,
  RoadmapPhase,
  RoleProfile
} from '~/composables/useLearningData'

defineProps<{
  roadmapPhases: RoadmapPhase[]
  roles: RoleProfile[]
  stages: LearningStage[]
  learningDomains: LearningDomain[]
  parentJourney: ParentJourneyStep[]
}>()

const roadmapStatusLabel: Record<RoadmapPhase['status'], string> = {
  active: 'Sedang dikerjakan',
  next: 'Berikutnya',
  future: 'Jangka menengah'
}
</script>

<template>
  <section class="shell section">
    <div class="heading">
      <div>
        <span class="eyebrow">Roadmap Lokal</span>
        <h2 class="section-title">Slice produk yang bisa terasa utuh di localhost</h2>
      </div>
      <p class="section-copy">
        Yang kita tonjolkan sekarang bukan integrasi yang pura-pura lengkap, tetapi alur belajar,
        dashboard orang tua, dan struktur produk yang siap disambungkan ke PostgreSQL nanti.
      </p>
    </div>

    <div class="roadmap-grid">
      <article
        v-for="phase in roadmapPhases"
        :key="phase.id"
        class="glass section-card phase-card"
      >
        <div class="phase-head">
          <span class="status-pill" :style="{ '--phase-accent': phase.accent }">{{ roadmapStatusLabel[phase.status] }}</span>
          <strong>{{ phase.title }}</strong>
        </div>
        <p>{{ phase.focus }}</p>
        <ul>
          <li v-for="item in phase.items" :key="item">{{ item }}</li>
        </ul>
      </article>
    </div>

    <div class="grid-two lower-grid">
      <article class="glass section-card">
        <span class="eyebrow">Role & Dashboard</span>
        <h2 class="section-title">Empat role inti sudah punya arah yang jelas</h2>
        <div class="role-list">
          <NuxtLink
            v-for="role in roles"
            :key="role.id"
            class="role-card"
            :to="role.route"
            :style="{ '--role-accent': role.accent }"
          >
            <strong>{{ role.title }}</strong>
            <p>{{ role.summary }}</p>
            <span>{{ role.capabilities.join(' • ') }}</span>
          </NuxtLink>
        </div>
      </article>

      <article class="glass section-card">
        <span class="eyebrow">Jenjang</span>
        <h2 class="section-title">Kurikulum dibentangkan dari PAUD ke TK B</h2>
        <div class="stage-list">
          <div v-for="stage in stages" :key="stage.id" class="stage-card">
            <strong>{{ stage.title }}</strong>
            <span>{{ stage.ageRange }}</span>
            <p>{{ stage.summary }}</p>
          </div>
        </div>
      </article>
    </div>

    <div class="grid-two lower-grid">
      <article class="glass section-card">
        <span class="eyebrow">Domain Belajar</span>
        <h2 class="section-title">Modul tidak hanya akademik</h2>
        <div class="domain-grid">
          <div v-for="domain in learningDomains" :key="domain.id" class="domain-card">
            <strong>{{ domain.title }}</strong>
            <p>{{ domain.summary }}</p>
            <span>{{ domain.categories.join(' • ') }}</span>
          </div>
        </div>
      </article>

      <article class="glass section-card journey-card">
        <span class="eyebrow">User Flow</span>
        <h2 class="section-title">Alur orang tua tetap sederhana</h2>
        <div class="journey-list">
          <div v-for="step in parentJourney" :key="step.title" class="journey-step">
            <strong>{{ step.title }}</strong>
            <p>{{ step.description }}</p>
          </div>
        </div>
      </article>
    </div>
  </section>
</template>

<style scoped>
.section {
  padding: 18px 0 22px;
}

.heading {
  display: grid;
  grid-template-columns: 1.2fr 0.8fr;
  gap: 24px;
  align-items: end;
  margin-bottom: 18px;
}

.eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  font-weight: 900;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--muted);
  font-size: 0.75rem;
}

.roadmap-grid {
  display: grid;
  gap: 18px;
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.phase-card,
.role-card,
.stage-card,
.domain-card,
.journey-step {
  position: relative;
  overflow: hidden;
}

.phase-card {
  display: grid;
  gap: 14px;
}

.phase-head {
  display: grid;
  gap: 10px;
}

.phase-head strong {
  font-family: var(--font-display);
  font-size: 2rem;
}

.phase-card p,
.role-card p,
.stage-card p,
.domain-card p,
.journey-step p {
  margin: 0;
  color: var(--muted);
  line-height: 1.7;
}

.phase-card ul {
  margin: 0;
  padding-left: 18px;
  color: var(--muted);
  line-height: 1.8;
}

.status-pill {
  width: fit-content;
  padding: 8px 12px;
  border-radius: 999px;
  font-size: 0.78rem;
  font-weight: 900;
  color: var(--text);
  background: color-mix(in srgb, var(--phase-accent) 22%, white);
}

.lower-grid {
  margin-top: 24px;
}

.role-list,
.stage-list,
.journey-list {
  display: grid;
  gap: 14px;
  margin-top: 16px;
}

.role-card,
.stage-card,
.domain-card,
.journey-step {
  display: grid;
  gap: 8px;
  padding: 18px;
  border-radius: 24px;
  background: rgba(255, 255, 255, 0.66);
  border: 1px solid rgba(255, 255, 255, 0.84);
}

.role-card::before {
  content: "";
  position: absolute;
  inset: 0 auto 0 0;
  width: 6px;
  background: var(--role-accent);
}

.role-card strong,
.stage-card strong,
.domain-card strong,
.journey-step strong {
  font-size: 1.1rem;
}

.role-card span,
.stage-card span,
.domain-card span {
  color: var(--muted);
  font-weight: 800;
  line-height: 1.6;
}

.domain-grid {
  display: grid;
  gap: 14px;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  margin-top: 16px;
}

.journey-card {
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.92), rgba(255, 250, 235, 0.96)),
    linear-gradient(135deg, rgba(104, 201, 255, 0.16), rgba(255, 149, 97, 0.18));
}

@media (max-width: 960px) {
  .heading,
  .roadmap-grid,
  .domain-grid {
    grid-template-columns: 1fr;
  }
}
</style>
