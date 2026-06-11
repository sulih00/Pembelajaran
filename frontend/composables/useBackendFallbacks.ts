import type { LearningTrack } from '~/composables/useLearningData'

export type DashboardSummary = {
  child_id: string
  stars_today: number
  duration_minutes: number
  completed_lessons: number
  current_level: number
}

export type Attempt = {
  id: string
  child_id: string
  exercise_id: string
  score: number
  stars_earned: number
  duration_seconds: number
  status: string
}

export type ExerciseItem = {
  id: string
  title: string
  difficulty: number
  kind: string
}

export type MediaAssetItem = {
  id: string
  asset_type: string
  public_url: string
  mime_type: string
  storage_key?: string
  child_id?: string
  exercise_attempt_id?: string
}

export type ChildProfile = {
  id: string
  parent_id: string
  full_name: string
  birth_date: string
  learning_level: number
  avatar_url?: string
}

export const useBackendFallbacks = () => {
  const { tracks } = useLearningData()

  const dashboardSummary: DashboardSummary = {
    child_id: 'child-1',
    stars_today: 7,
    duration_minutes: 22,
    completed_lessons: 5,
    current_level: 2
  }

  const dashboardActivities: Attempt[] = [
    {
      id: 'attempt-1',
      child_id: 'child-1',
      exercise_id: 'ex-trace-a',
      score: 88,
      stars_earned: 3,
      duration_seconds: 180,
      status: 'completed'
    },
    {
      id: 'attempt-2',
      child_id: 'child-1',
      exercise_id: 'ex-count-apples',
      score: 92,
      stars_earned: 4,
      duration_seconds: 150,
      status: 'completed'
    }
  ]

  const recommendations = [
    'Lanjutkan tracing huruf B dan C',
    'Coba sesi berhitung dengan buah',
    'Putar audio vokal untuk penguatan membaca'
  ]

  const children: ChildProfile[] = [
    {
      id: 'child-1',
      parent_id: 'parent-1',
      full_name: 'Naya',
      birth_date: '2021-03-17',
      learning_level: 2,
      avatar_url: '/avatars/naya.png'
    }
  ]

  const trackCatalog: LearningTrack[] = tracks

  const exercisesBySlug: Record<string, ExerciseItem[]> = {
    mewarnai: [
      { id: 'ex-color-animal', title: 'Warnai Singa', difficulty: 1, kind: 'coloring' },
      { id: 'ex-color-fruit', title: 'Warnai Buah', difficulty: 1, kind: 'coloring' }
    ],
    menulis: [
      { id: 'ex-trace-a', title: 'Trace Huruf A', difficulty: 1, kind: 'tracing' },
      { id: 'ex-trace-1', title: 'Trace Angka 1', difficulty: 1, kind: 'tracing' }
    ],
    berhitung: [
      { id: 'ex-count-apples', title: 'Hitung Apel', difficulty: 1, kind: 'counting' }
    ],
    membaca: [
      { id: 'ex-read-ba', title: 'Baca Suku Kata BA', difficulty: 1, kind: 'reading' }
    ],
    'tebak-gambar': [
      { id: 'ex-guess-animal', title: 'Tebak Hewan', difficulty: 1, kind: 'quiz' }
    ],
    puzzle: [
      { id: 'ex-puzzle-letter', title: 'Puzzle Huruf', difficulty: 1, kind: 'puzzle' }
    ]
  }

  const mediaAssets: MediaAssetItem[] = [
    {
      id: 'media-1',
      asset_type: 'coloring-result',
      public_url: '/uploads/example-coloring.png',
      mime_type: 'image/png',
      storage_key: 'tmp_uploads/example-coloring.png',
      child_id: 'child-1',
      exercise_attempt_id: 'attempt-1'
    },
    {
      id: 'media-2',
      asset_type: 'tracing-result',
      public_url: '/uploads/example-tracing.png',
      mime_type: 'image/png',
      storage_key: 'tmp_uploads/example-tracing.png',
      child_id: 'child-1',
      exercise_attempt_id: 'attempt-2'
    }
  ]

  return { dashboardSummary, dashboardActivities, recommendations, trackCatalog, exercisesBySlug, children, mediaAssets }
}
