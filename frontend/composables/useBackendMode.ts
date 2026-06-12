export const useBackendMode = () => {
  const config = useRuntimeConfig()

  const backendFallbacksEnabled = computed(() => Boolean(config.public.enableBackendFallbacks))

  return {
    backendFallbacksEnabled
  }
}
