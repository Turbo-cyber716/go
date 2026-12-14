export default defineNuxtConfig({
  compatibilityDate: '2026-12-14',
  devtools: { enabled: true },
  runtimeConfig: {
    public: { apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:8080' },
  },
  app: { head: { title: 'TCL Remote Care', meta: [{ name: 'description', content: 'Android TV remote assistance and control' }, { name: 'viewport', content: 'width=device-width, initial-scale=1' }] } },
})
