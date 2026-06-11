export default defineNuxtConfig({
  devtools: { enabled: true },
  css: ['~/assets/css/main.css'],
  app: {
    head: {
      title: 'PlayLab PAUD',
      meta: [
        {
          name: 'description',
          content:
            'Aplikasi pembelajaran PAUD modern dengan aktivitas mewarnai, tracing, berhitung, membaca, dan reward system.'
        },
        {
          name: 'viewport',
          content: 'width=device-width, initial-scale=1'
        }
      ]
    }
  },
  runtimeConfig: {
    // Private keys (hanya tersedia di server-side)
    supabaseServiceRoleKey: process.env.SUPABASE_SERVICE_ROLE_KEY || '',
    supabaseJwtSecret: process.env.SUPABASE_JWT_SECRET || '',

    // Public keys (tersedia di client-side dan Vercel)
    public: {
      apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:8080/api/v1',
      supabaseUrl: process.env.SUPABASE_URL || '',
      supabaseAnonKey: process.env.SUPABASE_ANON_KEY || '',
    }
  },
  compatibilityDate: '2025-01-01'
})
