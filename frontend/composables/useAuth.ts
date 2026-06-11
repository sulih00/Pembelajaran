export type Parent = {
  id: string
  full_name: string
  email: string
}

export type AuthState = {
  parent: Parent | null
  accessToken: string | null
}

export const useAuth = () => {
  const config = useRuntimeConfig()
  const apiBase = config.public.apiBase

  const parent = useState<Parent | null>('auth:parent', () => null)
  const accessToken = useState<string | null>('auth:token', () => null)

  // Restore from localStorage on client
  onMounted(() => {
    const stored = localStorage.getItem('auth:parent')
    const token = localStorage.getItem('auth:token')
    if (stored) parent.value = JSON.parse(stored)
    if (token) accessToken.value = token
  })

  const isLoggedIn = computed(() => !!accessToken.value)

  const login = async (email: string, password: string) => {
    const res = await $fetch<{ access_token: string; parent: Parent }>(
      `${apiBase}/auth/login-parent`,
      {
        method: 'POST',
        body: { email, password }
      }
    )
    accessToken.value = res.access_token
    parent.value = res.parent
    localStorage.setItem('auth:token', res.access_token)
    localStorage.setItem('auth:parent', JSON.stringify(res.parent))
    return res
  }

  const register = async (full_name: string, email: string, password: string) => {
    const res = await $fetch<{ message: string }>(
      `${apiBase}/auth/register-parent`,
      {
        method: 'POST',
        body: { full_name, email, password }
      }
    )
    return res
  }

  const logout = async () => {
    try {
      await $fetch(`${apiBase}/auth/logout`, {
        method: 'POST',
        headers: { Authorization: `Bearer ${accessToken.value}` }
      })
    } catch {}
    accessToken.value = null
    parent.value = null
    localStorage.removeItem('auth:token')
    localStorage.removeItem('auth:parent')
  }

  return { parent, accessToken, isLoggedIn, login, register, logout }
}
