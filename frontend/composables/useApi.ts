export const useApi = () => {
  const config = useRuntimeConfig()
  const apiBase = config.public.apiBase.replace(/\/$/, '')
  const { accessToken, refreshSession } = useAuth()

  const apiFetch = async <T>(path: string, options: any = {}): Promise<T> => {
    const url = path.startsWith('http') ? path : `${apiBase}${path.startsWith('/') ? '' : '/'}${path}`

    const headers = {
      ...options.headers,
      Authorization: accessToken.value ? `Bearer ${accessToken.value}` : ''
    }

    try {
      return await $fetch<T>(url, {
        ...options,
        headers
      })
    } catch (err: any) {
      if (err.status === 401 && accessToken.value) {
        // Attempt token refresh
        const newToken = await refreshSession()
        if (newToken) {
          return await $fetch<T>(url, {
            ...options,
            headers: {
              ...headers,
              Authorization: `Bearer ${newToken}`
            }
          })
        }
      }
      throw err
    }
  }

  const resolveApiAsset = (url: string) => {
    if (!url) {
      return ''
    }
    if (url.startsWith('http') || url.startsWith('data:')) {
      return url
    }
    return `${apiBase}${url.startsWith('/') ? '' : '/'}${url}`
  }

  return {
    apiFetch,
    resolveApiAsset,
    fetch: apiFetch // Alias for backward compatibility if I used it elsewhere
  }
}
