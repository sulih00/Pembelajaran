export type Parent = {
  id: string
  full_name: string
  email: string
}

export type AuthState = {
  parent: Parent | null
  accessToken: string | null
  refreshToken: string | null
}

export const useAuth = () => {
  const config = useRuntimeConfig()
  const apiBase = config.public.apiBase.replace(/\/$/, '')
  const { backendFallbacksEnabled } = useBackendMode()

  const parent = useState<Parent | null>('auth:parent', () => null)
  const accessToken = useState<string | null>('auth:token', () => null)
  const refreshToken = useState<string | null>('auth:refresh-token', () => null)
  const hydrated = useState<boolean>('auth:hydrated', () => false)

  const persistState = () => {
    if (!import.meta.client) {
      return
    }

    if (parent.value) {
      localStorage.setItem('auth:parent', JSON.stringify(parent.value))
    } else {
      localStorage.removeItem('auth:parent')
    }

    if (accessToken.value) {
      localStorage.setItem('auth:token', accessToken.value)
    } else {
      localStorage.removeItem('auth:token')
    }

    if (refreshToken.value) {
      localStorage.setItem('auth:refresh-token', refreshToken.value)
    } else {
      localStorage.removeItem('auth:refresh-token')
    }
  }

  // Restore from localStorage on client
  if (import.meta.client) {
    onMounted(() => {
      if (hydrated.value) {
        return
      }

      const storedParent = localStorage.getItem('auth:parent')
      const storedAccessToken = localStorage.getItem('auth:token')
      const storedRefreshToken = localStorage.getItem('auth:refresh-token')

      if (storedParent) {
        parent.value = JSON.parse(storedParent)
      }
      if (storedAccessToken) {
        accessToken.value = storedAccessToken
      }
      if (storedRefreshToken) {
        refreshToken.value = storedRefreshToken
      }

      hydrated.value = true
    })
  }

  const isLoggedIn = computed(() => !!accessToken.value)

  const login = async (email: string, password: string) => {
    try {
      const res = await $fetch<{ access_token: string; refresh_token: string; parent: Parent }>(
        `${apiBase}/auth/login-parent`,
        {
          method: 'POST',
          body: { email, password }
        }
      )

      accessToken.value = res.access_token
      refreshToken.value = res.refresh_token
      parent.value = res.parent
      persistState()
      return res
    } catch {
      if (!backendFallbacksEnabled.value) {
        throw new Error('backend login failed')
      }

      const fallbackParent = {
        id: 'parent-localhost',
        full_name: 'Demo Orang Tua',
        email
      }

      accessToken.value = 'local-dev-token'
      refreshToken.value = 'local-dev-refresh-token'
      parent.value = fallbackParent
      persistState()

      return {
        access_token: accessToken.value,
        refresh_token: refreshToken.value,
        parent: fallbackParent
      }
    }
  }

  const register = async (full_name: string, email: string, password: string) => {
    try {
      return await $fetch<{ message: string }>(
        `${apiBase}/auth/register-parent`,
        {
          method: 'POST',
          body: { full_name, email, password }
        }
      )
    } catch {
      if (!backendFallbacksEnabled.value) {
        throw new Error('backend register failed')
      }

      return { message: `Mode localhost aktif untuk ${full_name}. Akun tersimpan sebagai simulasi.` }
    }
  }

  const refreshSession = async () => {
    if (!refreshToken.value) {
      return null
    }

    try {
      const res = await $fetch<{ access_token: string; refresh_token?: string }>(
        `${apiBase}/auth/refresh`,
        {
          method: 'POST',
          body: { refresh_token: refreshToken.value }
        }
      )

      accessToken.value = res.access_token
      refreshToken.value = res.refresh_token || refreshToken.value
      persistState()
      return accessToken.value
    } catch {
      await logout()
      return null
    }
  }

  const logout = async () => {
    try {
      await $fetch(`${apiBase}/auth/logout`, {
        method: 'POST',
        body: { refresh_token: refreshToken.value }
      })
    } catch {}
    accessToken.value = null
    refreshToken.value = null
    parent.value = null
    persistState()
  }

  return { parent, accessToken, refreshToken, hydrated, isLoggedIn, login, register, refreshSession, logout }
}
