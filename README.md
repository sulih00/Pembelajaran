# Pembelajaran
Bertindaklah sebagai Senior Product Manager, UI/UX Designer, dan Full Stack Developer.
Buatkan aplikasi pembelajaran PAUD berbasis web yang modern, interaktif, dan ramah anak usia 3–6 tahun.

## Localhost Cepat

Kalau ingin mulai dari localhost dulu tanpa Supabase:

1. `docker compose up -d postgres`
2. Copy `.env.example` menjadi `.env`
3. Jalankan backend dari folder `backend` dengan `go run ./cmd/server`
4. Cek `http://localhost:8080/api/v1/health/db`

Panduan lengkap ada di [docs/localhost-setup.md](/Applications/Documents/Pembelajaran/docs/localhost-setup.md).

## Keamanan Environment

- Gunakan `.env.example` sebagai template, lalu simpan secret nyata hanya di `.env` lokal yang sudah di-ignore git.
- Jangan pernah menaruh connection string, password database, service role key, atau JWT secret ke file tracked.
- Jika kredensial pernah masuk commit lama, anggap sudah bocor dan lakukan rotate key, bukan hanya edit file saat ini.

Tujuan aplikasi:

* Membantu anak belajar sambil bermain.
* Melatih motorik halus, kreativitas, kemampuan berhitung, membaca, dan menulis.
* Menggunakan animasi, suara, dan gamifikasi agar anak tidak cepat bosan.

Fitur utama:

1. Mewarnai Interaktif

* Pilihan gambar hewan, buah, kendaraan, dan huruf.
* Anak dapat memilih warna dari palet warna besar.
* Efek suara saat mewarnai.
* Tombol undo, redo, dan reset.
* Simpan hasil gambar.

2. Belajar Menulis

* Menebalkan huruf A-Z.
* Menebalkan angka 0-9.
* Menulis kata sederhana.
* Sistem tracing menggunakan mouse, touch screen, atau stylus.
* Penilaian otomatis berdasarkan ketepatan garis.

3. Belajar Berhitung

* Mengenal angka.
* Menghitung benda.
* Penjumlahan sederhana.
* Pengurangan sederhana.
* Drag and drop objek untuk menghitung.

4. Belajar Membaca

* Huruf vokal dan konsonan.
* Mengeja suku kata.
* Membaca kata sederhana.
* Audio pelafalan otomatis.

5. Tebak Gambar

* Menebak nama hewan.
* Menebak buah.
* Menebak warna.
* Menebak bentuk.

6. Puzzle Edukasi

* Puzzle huruf.
* Puzzle angka.
* Puzzle gambar hewan.

7. Reward System

* Bintang prestasi.
* Badge pencapaian.
* Level pembelajaran.
* Sertifikat digital.

Dashboard Orang Tua:

* Progress belajar anak.
* Durasi belajar.
* Nilai latihan.
* Statistik perkembangan.

Desain UI:

* Warna cerah dan ramah anak.
* Karakter maskot lucu.
* Ikon besar.
* Responsif untuk tablet dan smartphone.
* Menggunakan ilustrasi kartun modern.

Teknologi:

* Frontend: Nuxt 3 + Vue 3 + Tailwind CSS.
* Backend: Golang REST API.
* Database: PostgreSQL.
* Storage gambar: MinIO/S3.
* Authentication: JWT.

Buatkan:

1. Struktur database lengkap.
2. Arsitektur aplikasi.
3. User flow.
4. Wireframe setiap halaman.
5. Desain sistem komponen UI.
6. API endpoint lengkap.
7. Roadmap pengembangan MVP hingga versi produksi.
8. Contoh kode implementasi modul mewarnai dan tracing huruf.

Jadikan kualitas aplikasi setara dengan aplikasi edukasi anak kelas dunia seperti Khan Academy Kids, ABC Kids, Duolingo ABC, dan Ruangguru Kids. Fokus pada pengalaman belajar yang menyenangkan, animasi halus, suara interaktif, gamifikasi yang kuat, serta aksesibilitas untuk anak usia dini.

# Stack yang Saya Sarankan
Frontend: Nuxt 3 + Tailwind CSS
Backend: Golang + Gin
Database: supabase (PostgreSQL)
Cache: Redis (opsional)
Auth: JWT + Refresh Token
Deployment Backend: Railway atau Render
Deployment Frontend: Vercel

# Arsitektur Aplikasi
Saya ingin menggunakan arsitektur yang modular dan scalable, sehingga aplikasi ini dapat dengan mudah dikembangkan dan ditingkatkan di masa depan.

# User Flow
Saya ingin memastikan bahwa user flow aplikasi ini intuitif dan mudah dipahami oleh anak-anak. Saya ingin memastikan bahwa anak-anak dapat dengan mudah menavigasi aplikasi ini dan menemukan fitur yang mereka inginkan.
# Wireframe
Saya ingin membuat wireframe untuk setiap halaman aplikasi ini, sehingga saya dapat memastikan bahwa desainnya menarik dan mudah digunakan oleh anak-anak.

Mewarnai
Simpan hasil PNG ke R2
URL disimpan ke Supabase PostgreSQL
Menulis Huruf
Simpan hasil tracing sebagai PNG
Simpan nilai tracing ke Supabase PostgreSQL
Audio Interaktif
Audio huruf dan angka di R2
Streaming langsung ke browser
Video Edukasi
Simpan video MP4 di R2
Bisa diakses melalui CDN Cloudflare
