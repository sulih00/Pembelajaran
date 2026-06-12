export default defineNuxtRouteMiddleware(async (to) => {
  const { isLoggedIn, hydrated } = useAuth()

  if (import.meta.client && !hydrated.value) {
    await new Promise<void>((resolve) => {
      const stop = watch(hydrated, (ready) => {
        if (!ready) {
          return
        }

        stop()
        resolve()
      }, { immediate: true })
    })
  }

  if (isLoggedIn.value) {
    return
  }

  return navigateTo({
    path: '/orang-tua/masuk',
    query: { redirect: to.fullPath }
  })
})
