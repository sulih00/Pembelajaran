export type LearningTrack = {
  id: string
  title: string
  description: string
  accent: string
  stars: number
  route: string
}

export type ModuleBlueprint = {
  id: string
  title: string
  summary: string
  bullets: string[]
  accent: string
  route: string
}

export const useLearningData = () => {
  const tracks: LearningTrack[] = [
    {
      id: 'warna',
      title: 'Mewarnai Ceria',
      description: 'Belajar warna sambil menggerakkan jari lewat kanvas interaktif.',
      accent: 'var(--peach)',
      stars: 12,
      route: '/aktivitas/mewarnai'
    },
    {
      id: 'menulis',
      title: 'Tracing Huruf',
      description: 'Ikuti garis putus-putus untuk melatih motorik halus dan bentuk huruf.',
      accent: 'var(--mint)',
      stars: 16,
      route: '/aktivitas/menulis'
    },
    {
      id: 'hitung',
      title: 'Hitung Benda',
      description: 'Seret buah ke keranjang lalu cocokkan jumlahnya.',
      accent: 'var(--yellow)',
      stars: 9,
      route: '/aktivitas/berhitung'
    },
    {
      id: 'baca',
      title: 'Baca Suku Kata',
      description: 'Dengarkan, ulangi, lalu pilih gambar yang tepat.',
      accent: 'var(--sky)',
      stars: 7,
      route: '/aktivitas/membaca'
    },
    {
      id: 'tebak',
      title: 'Tebak Gambar',
      description: 'Pilih jawaban benar dari hewan, buah, warna, dan bentuk.',
      accent: 'var(--berry)',
      stars: 8,
      route: '/aktivitas/tebak-gambar'
    },
    {
      id: 'puzzle',
      title: 'Puzzle Edukasi',
      description: 'Latihan logika dengan potongan huruf, angka, dan gambar sederhana.',
      accent: '#8bd450',
      stars: 11,
      route: '/aktivitas/puzzle'
    }
  ]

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
      summary: 'Canvas anak, palet besar, simpan karya, dan efek suara sebagai arah modul inti.',
      bullets: ['Pilihan gambar hewan, buah, kendaraan, huruf', 'Undo, redo, reset, simpan PNG', 'Arah upload ke R2 dan pencatatan URL di backend'],
      accent: 'var(--peach)',
      route: '/aktivitas/mewarnai'
    },
    {
      id: 'menulis',
      title: 'Belajar Menulis',
      summary: 'Tracing huruf, angka, dan kata dengan scoring awal agar mudah diiterasi.',
      bullets: ['Touch, mouse, stylus support', 'Template huruf A-Z dan angka 0-9', 'Skor tracing siap diperdalam ke perbandingan path'],
      accent: 'var(--mint)',
      route: '/aktivitas/menulis'
    },
    {
      id: 'berhitung',
      title: 'Belajar Berhitung',
      summary: 'Kerangka untuk angka, hitung benda, tambah-kurang, dan drag-and-drop objek.',
      bullets: ['Mengenal angka', 'Menghitung benda visual', 'Penjumlahan dan pengurangan sederhana'],
      accent: 'var(--yellow)',
      route: '/aktivitas/berhitung'
    },
    {
      id: 'membaca',
      title: 'Belajar Membaca',
      summary: 'Ruang untuk vokal, konsonan, suku kata, dan audio pelafalan interaktif.',
      bullets: ['Huruf vokal dan konsonan', 'Mengeja suku kata', 'Pemutaran audio dari storage media'],
      accent: 'var(--sky)',
      route: '/aktivitas/membaca'
    },
    {
      id: 'tebak-gambar',
      title: 'Tebak Gambar',
      summary: 'Quiz singkat untuk menjaga ritme belajar tetap ringan dan menyenangkan.',
      bullets: ['Tebak nama hewan', 'Tebak buah dan warna', 'Tebak bentuk dasar'],
      accent: 'var(--berry)',
      route: '/aktivitas/tebak-gambar'
    },
    {
      id: 'puzzle',
      title: 'Puzzle Edukasi',
      summary: 'Aktivitas puzzle sebagai variasi fokus dan logika visual.',
      bullets: ['Puzzle huruf', 'Puzzle angka', 'Puzzle gambar hewan'],
      accent: '#8bd450',
      route: '/aktivitas/puzzle'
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

  return { tracks, milestones, parentStats, quizItems, moduleBlueprints, backendAreas }
}
