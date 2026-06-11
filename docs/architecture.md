# Arsitektur Aplikasi

## Kritik atas asumsi awal

Arsitektur di README cukup ambisius untuk versi pertama. Jika semua fitur dikerjakan sekaligus, risiko utamanya adalah UI terlihat penuh tetapi kualitas interaksi anak rendah. Untuk MVP, prioritas yang lebih sehat adalah memastikan 2 aktivitas inti benar-benar enak dipakai: `mewarnai` dan `tracing`.

## Arsitektur yang disarankan

### Frontend

- `Nuxt 3`
- Rendering utama `SPA/CSR` untuk modul kanvas interaktif.
- Struktur:
  - `pages/` untuk route utama
  - `components/home/` untuk landing dan navigasi aktivitas
  - `components/learning/` untuk modul interaktif
  - `composables/` untuk state dan data presentasi

### Backend

- `Golang + Gin`
- Lapisan:
  - `http` untuk routing dan request validation
  - `service` untuk business rules
  - `models` untuk DTO dan entity
  - `repository` untuk akses Supabase PostgreSQL
  - `storage` untuk upload media ke R2

### Infra

- `Supabase PostgreSQL` untuk user, sesi, hasil latihan, reward
- `Cloudflare R2` untuk hasil PNG, audio, video
- `JWT + refresh token` untuk parent login
- `Redis` opsional hanya setelah benar-benar ada bottleneck session/cache

## Alur data penting

1. Anak menyelesaikan aktivitas di frontend.
2. Frontend mengubah hasil canvas ke PNG.
3. Backend menerima multipart upload.
4. Backend mengunggah file ke R2.
5. Backend menyimpan metadata hasil, skor, dan URL file ke Supabase PostgreSQL.
6. Dashboard orang tua membaca ringkasan progres dari backend.

## Catatan integrasi Supabase

- Jika backend tetap `Golang + Gin`, anggap Supabase terutama sebagai managed PostgreSQL, bukan pengganti total backend.
- Jangan campur `service_role` key Supabase ke frontend.
- Untuk MVP ini, pilihan paling aman tetap:
  - frontend memanggil backend Go
  - backend Go mengakses PostgreSQL Supabase
  - backend Go yang mengelola JWT aplikasi sendiri
