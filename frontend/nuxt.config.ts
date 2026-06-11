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
    public: {
      apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:8080/api/v1'
    }
  },
  compatibilityDate: '2025-01-01'
})
