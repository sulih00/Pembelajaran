export type LearningTrack = {
  id: string
  title: string
  description: string
  accent: string
  stars: number
  route: string
  domain: string
  stage: string
  delivery: string
}

export type ModuleBlueprint = {
  id: string
  title: string
  summary: string
  bullets: string[]
  accent: string
  route: string
  status: 'live' | 'localhost' | 'next'
}

export type RoadmapPhase = {
  id: string
  title: string
  status: 'active' | 'next' | 'future'
  focus: string
  accent: string
  items: string[]
}

export type RoleProfile = {
  id: string
  title: string
  summary: string
  route: string
  accent: string
  capabilities: string[]
}

export type LearningStage = {
  id: string
  title: string
  ageRange: string
  summary: string
}

export type LearningDomain = {
  id: string
  title: string
  summary: string
  categories: string[]
}

export type ParentJourneyStep = {
  title: string
  description: string
}

export const useLearningData = () => {
  const { fetch } = useApi()

  const tracks = ref<LearningTrack[]>([
    {
      id: 'warna',
      title: 'Mewarnai Ceria',
      description: 'Belajar warna sambil menggerakkan jari lewat kanvas interaktif yang siap disimpan ke backend.',
      accent: 'var(--peach)',
      stars: 12,
      route: '/aktivitas/mewarnai',
      domain: 'Seni dan motorik halus',
      stage: 'PAUD - TK A',
      delivery: 'Siap localhost'
    },
    {
      id: 'menulis',
      title: 'Tracing Huruf',
      description: 'Ikuti garis putus-putus untuk melatih motorik halus, kontrol stylus, dan bentuk huruf dasar.',
      accent: 'var(--mint)',
      stars: 16,
      route: '/aktivitas/menulis',
      domain: 'Bahasa dan motorik halus',
      stage: 'PAUD - TK B',
      delivery: 'Siap localhost'
    },
    {
      id: 'hitung',
      title: 'Hitung Benda',
      description: 'Seret buah ke keranjang lalu cocokkan jumlahnya untuk pengenalan numerasi awal.',
      accent: 'var(--yellow)',
      stars: 9,
      route: '/aktivitas/berhitung',
      domain: 'Numerasi',
      stage: 'PAUD - TK B',
      delivery: 'Iterasi berikutnya'
    },
    {
      id: 'baca',
      title: 'Baca Suku Kata',
      description: 'Dengarkan, ulangi, lalu pilih gambar yang tepat sebagai jembatan membaca awal.',
      accent: 'var(--sky)',
      stars: 7,
      route: '/aktivitas/membaca',
      domain: 'Literacy',
      stage: 'TK A - TK B',
      delivery: 'Butuh audio backend'
    },
    {
      id: 'tebak',
      title: 'Tebak Gambar',
      description: 'Pilih jawaban benar dari hewan, buah, warna, dan bentuk untuk latihan fokus singkat.',
      accent: 'var(--berry)',
      stars: 8,
      route: '/aktivitas/tebak-gambar',
      domain: 'Kognitif',
      stage: 'PAUD - TK B',
      delivery: 'Siap localhost'
    },
    {
      id: 'hewan',
      title: 'Suara Hewan',
      description: 'Klik hewan untuk mendengar suaranya dan mengenal nama mereka lewat audio interaktif.',
      accent: '#ff9561',
      stars: 10,
      route: '/aktivitas/hewan',
      domain: 'Kognitif & Audio',
      stage: 'PAUD - TK A',
      delivery: 'Siap localhost'
    },
    {
      id: 'puzzle',
      title: 'Puzzle Edukasi',
      description: 'Latihan logika dengan potongan huruf, angka, dan gambar sederhana berukuran besar.',
      accent: '#8bd450',
      stars: 11,
      route: '/aktivitas/puzzle',
      domain: 'Problem solving',
      stage: 'PAUD - TK B',
      delivery: 'Beta'
    }
  ])

  // Map API category to CSS variable or color
  const categoryAccents: Record<string, string> = {
    art: 'var(--peach)',
    writing: 'var(--mint)',
    math: 'var(--yellow)',
    literacy: 'var(--sky)',
    quiz: 'var(--berry)',
    puzzle: '#8bd450'
  }

  const loadTracks = async () => {
    try {
      const response = await fetch('/learning/tracks') as { tracks: any[] }
      if (response && response.tracks) {
        // Create a map of existing tracks for merging
        const fallbackMap = new Map(tracks.value.map(t => [t.id, t]))

        tracks.value = response.tracks.map(t => {
          const fallback = fallbackMap.get(t.slug) || fallbackMap.get(t.id)
          return {
            id: t.id,
            title: t.title,
            description: t.description,
            accent: categoryAccents[t.category] || fallback?.accent || 'var(--mint)',
            stars: fallback?.stars || 0,
            route: `/aktivitas/${t.slug}`,
            domain: fallback?.domain || t.category,
            stage: fallback?.stage || 'PAUD - TK B',
            delivery: 'API'
          }
        })
      }
    } catch (e) {
      console.error('Failed to load tracks from API, using fallback data', e)
    }
  }

  // Initial load
  onMounted(() => {
    loadTracks()
  })

  const milestones = [
    { label: 'Bintang hari ini', value: 7 },
    { label: 'Durasi fokus', value: '22 menit' },
    { label: 'Latihan selesai', value: 5 },
    { label: 'Badge aktif', value: 3 }
  ]

  const parentStats = [
    { title: 'Koordinasi tangan', progress: 82, note: 'Naik 12% minggu ini' },
    { title: 'Pengenalan huruf', progress: 68, note: 'Sudah lancar A sampai M' },
    { title: 'Berhitung dasar', progress: 74, note: 'Siap lanjut tambah-kurang' }
  ]

  const quizItems = [
    { emoji: '🦁', answer: 'Singa', options: ['Singa', 'Apel', 'Kotak'] },
    { emoji: '🍓', answer: 'Merah', options: ['Hijau', 'Merah', 'Biru'] },
    { emoji: '🔺', answer: 'Segitiga', options: ['Lingkaran', 'Segitiga', 'Persegi'] }
  ]

  const moduleBlueprints: ModuleBlueprint[] = [
    {
      id: 'mewarnai',
      title: 'Mewarnai Interaktif',
      summary: 'Canvas anak, palet besar, simpan karya, dan jalur upload media untuk modul inti MVP.',
      bullets: ['Pilihan gambar hewan, buah, kendaraan, huruf', 'Undo, redo, reset, simpan PNG', 'Fallback localhost aktif saat storage belum tersambung'],
      accent: 'var(--peach)',
      route: '/aktivitas/mewarnai',
      status: 'live'
    },
    {
      id: 'menulis',
      title: 'Belajar Menulis',
      summary: 'Tracing huruf, angka, dan kata dengan scoring awal agar mudah diuji sebelum backend final.',
      bullets: ['Touch, mouse, stylus support', 'Template huruf A-Z dan angka 0-9', 'Skor tracing siap diperdalam ke perbandingan path'],
      accent: 'var(--mint)',
      route: '/aktivitas/menulis',
      status: 'live'
    },
    {
      id: 'hewan',
      title: 'Suara Hewan',
      summary: 'Modul pengenalan audio-visual untuk anak usia dini dengan suara interaktif.',
      bullets: ['Klik hewan untuk mendengar suara', 'Mengenal nama hewan dalam Bahasa Indonesia', 'Statistik interaktif untuk dashboard'],
      accent: '#ff9561',
      route: '/aktivitas/hewan',
      status: 'live'
    },
    {
      id: 'berhitung',
      title: 'Belajar Berhitung',
      summary: 'Kerangka untuk angka, hitung benda, tambah-kurang, dan drag-and-drop objek.',
      bullets: ['Mengenal angka', 'Menghitung benda visual', 'Penjumlahan dan pengurangan sederhana'],
      accent: 'var(--yellow)',
      route: '/aktivitas/berhitung',
      status: 'localhost'
    },
    {
      id: 'membaca',
      title: 'Belajar Membaca',
      summary: 'Ruang untuk vokal, konsonan, suku kata, dan audio pelafalan interaktif.',
      bullets: ['Huruf vokal dan konsonan', 'Mengeja suku kata', 'Pemutaran audio dari storage media'],
      accent: 'var(--sky)',
      route: '/aktivitas/membaca',
      status: 'localhost'
    },
    {
      id: 'tebak-gambar',
      title: 'Tebak Gambar',
      summary: 'Quiz singkat untuk menjaga ritme belajar tetap ringan dan menyenangkan.',
      bullets: ['Tebak nama hewan', 'Tebak buah dan warna', 'Tebak bentuk dasar'],
      accent: 'var(--berry)',
      route: '/aktivitas/tebak-gambar',
      status: 'live'
    },
    {
      id: 'puzzle',
      title: 'Puzzle Edukasi',
      summary: 'Aktivitas puzzle sebagai variasi fokus dan logika visual.',
      bullets: ['Puzzle huruf', 'Puzzle angka', 'Puzzle gambar hewan'],
      accent: '#8bd450',
      route: '/aktivitas/puzzle',
      status: 'next'
    }
  ]

  const roadmapPhases: RoadmapPhase[] = [
    {
      id: 'mvp',
      title: 'MVP',
      status: 'active',
      focus: 'Beranda, navigasi aktivitas, mewarnai, tracing, berhitung dasar, dashboard orang tua, dan upload hasil.',
      accent: 'var(--peach)',
      items: [
        'Beranda dan navigasi aktivitas',
        'Mewarnai interaktif',
        'Tracing huruf dasar',
        'Berhitung dasar tanpa multiplayer',
        'Dashboard orang tua ringkas',
        'Upload hasil PNG ke backend'
      ]
    },
    {
      id: 'beta',
      title: 'Beta',
      status: 'next',
      focus: 'Memperluas konten audio, puzzle, bank soal, reward system, dan multi-anak.',
      accent: 'var(--sky)',
      items: [
        'Audio pelafalan huruf dan angka',
        'Puzzle huruf, angka, gambar',
        'Tebak gambar dengan bank soal',
        'Reward system penuh',
        'Login orang tua dan profil multi-anak'
      ]
    },
    {
      id: 'production',
      title: 'Produksi',
      status: 'future',
      focus: 'Kurikulum personal, analitik mendalam, moderasi konten, sinkronisasi offline, dan monitoring.',
      accent: '#8bd450',
      items: [
        'Personalisasi kurikulum per usia',
        'Analitik perkembangan lebih detail',
        'Moderasi konten dan CMS latihan',
        'Sinkronisasi offline ringan',
        'Optimasi CDN dan monitoring error'
      ]
    }
  ]

  const roles: RoleProfile[] = [
    {
      id: 'super-admin',
      title: 'Super Admin',
      summary: 'Mengatur tenant, kualitas konten, dan kesehatan sistem pembelajaran.',
      route: '/',
      accent: 'var(--berry)',
      capabilities: ['RBAC lintas sekolah', 'Moderasi konten', 'Monitoring performa dan error']
    },
    {
      id: 'guru',
      title: 'Guru',
      summary: 'Menyusun aktivitas per kelas, memantau hasil, dan menyesuaikan objective.',
      route: '/aktivitas',
      accent: 'var(--sky)',
      capabilities: ['Buat materi', 'Lihat hasil siswa', 'Mapping ke domain perkembangan']
    },
    {
      id: 'orang-tua',
      title: 'Orang Tua',
      summary: 'Memantau progres mingguan, kekuatan anak, dan rekomendasi aktivitas rumah.',
      route: '/orang-tua',
      accent: 'var(--mint)',
      capabilities: ['Dashboard progres', 'Riwayat hasil karya', 'Rekomendasi latihan']
    },
    {
      id: 'siswa',
      title: 'Siswa',
      summary: 'Masuk ke aktivitas sentuh, visual besar, dan ritme belajar yang tidak melelahkan.',
      route: '/aktivitas',
      accent: 'var(--yellow)',
      capabilities: ['Akses modul belajar', 'Reward dan badge', 'Navigasi ramah anak']
    }
  ]

  const stages: LearningStage[] = [
    {
      id: 'paud',
      title: 'PAUD',
      ageRange: 'Usia 3-4 tahun',
      summary: 'Fokus pada eksplorasi sensorik, koordinasi dasar, kosakata awal, dan rutinitas belajar ringan.'
    },
    {
      id: 'tka',
      title: 'TK A',
      ageRange: 'Usia 4-5 tahun',
      summary: 'Mulai transisi ke tracing, hitung benda, pengelompokan bentuk, dan penguatan instruksi sederhana.'
    },
    {
      id: 'tkb',
      title: 'TK B',
      ageRange: 'Usia 5-6 tahun',
      summary: 'Lebih siap untuk suku kata, tambah-kurang dasar, puzzle berurutan, dan target belajar mingguan.'
    }
  ]

  const learningDomains: LearningDomain[] = [
    {
      id: 'language',
      title: 'Bahasa / Literacy',
      summary: 'Huruf, suku kata, kosakata, dan komunikasi awal.',
      categories: ['Huruf', 'Membaca', 'Audio pelafalan']
    },
    {
      id: 'numeracy',
      title: 'Numerasi / Mathematics',
      summary: 'Pengenalan angka, jumlah, urutan, dan operasi sederhana.',
      categories: ['Angka', 'Hitung benda', 'Tambah-kurang']
    },
    {
      id: 'cognitive',
      title: 'Kognitif / Problem Solving',
      summary: 'Mencocokkan, menyusun, mengenali pola, dan menyelesaikan puzzle.',
      categories: ['Puzzle', 'Cocokkan gambar', 'Urutan']
    },
    {
      id: 'motoric',
      title: 'Motorik Halus & Kasar',
      summary: 'Kontrol tangan, tracing, koordinasi sentuh, dan akurasi gerak.',
      categories: ['Tracing', 'Mewarnai', 'Drag and drop']
    },
    {
      id: 'social',
      title: 'Sosial Emosional',
      summary: 'Mengenal emosi, menerima umpan balik, dan ritme reward yang sehat.',
      categories: ['Emosi', 'Badge', 'Penguatan positif']
    },
    {
      id: 'creative',
      title: 'Seni / Creative Expression',
      summary: 'Warna, ekspresi visual, dan hasil karya yang bisa disimpan.',
      categories: ['Warna', 'Mewarnai', 'Galeri hasil']
    }
  ]

  const parentJourney: ParentJourneyStep[] = [
    {
      title: 'Pilih anak aktif',
      description: 'Header mempertahankan konteks anak agar dashboard dan aktivitas tetap sinkron.'
    },
    {
      title: 'Mulai sesi pendek',
      description: 'Aktivitas dirancang 3-7 menit per blok agar cocok untuk fokus anak usia dini.'
    },
    {
      title: 'Lihat bukti belajar',
      description: 'Dashboard memuat skor, durasi, karya terakhir, dan area yang perlu diperkuat.'
    },
    {
      title: 'Lanjutkan dari rumah',
      description: 'Rekomendasi aktivitas rumah membantu orang tua mengulang latihan tanpa membuka admin panel.'
    }
  ]

  const backendAreas = [
    { title: 'Auth & Parent', description: 'Registrasi, login JWT, refresh token, dan dashboard orang tua.' },
    { title: 'Children', description: 'Profil anak, level belajar, avatar, dan relasi ke aktivitas.' },
    { title: 'Learning Catalog', description: 'Track belajar, daftar exercise, dan konfigurasi konten.' },
    { title: 'Exercise Attempts', description: 'Pencatatan skor, durasi, status, dan bintang per latihan.' },
    { title: 'Media Storage', description: 'Upload PNG tracing atau mewarnai lalu simpan metadata URL.' },
    { title: 'Rewards', description: 'Badge, achievement, level, dan sertifikat digital.' }
  ]

  return {
    tracks,
    milestones,
    parentStats,
    quizItems,
    moduleBlueprints,
    roadmapPhases,
    roles,
    stages,
    learningDomains,
    parentJourney,
    backendAreas
  }
}
