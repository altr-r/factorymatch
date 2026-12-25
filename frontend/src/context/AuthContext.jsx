import { useCallback, useEffect, useMemo, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { AuthContext } from './auth-context.js'
import {
  getCurrentUser,
  login as loginRequest,
  logout as logoutRequest,
  register as registerRequest,
} from '../features/auth/api.js'

const TOKEN_KEY = 'token'

function readStoredToken() {
  try {
    return localStorage.getItem(TOKEN_KEY)
  } catch {
    return null
  }
}

function storeToken(token) {
  try {
    if (token) localStorage.setItem(TOKEN_KEY, token)
    else localStorage.removeItem(TOKEN_KEY)
  } catch {
    // Session state still works for this page load if storage is unavailable.
  }
}

export function AuthProvider({ children }) {
  const queryClient = useQueryClient()
  const [user, setUser] = useState(null)
  const [token, setToken] = useState(readStoredToken)
  const [loading, setLoading] = useState(() => Boolean(readStoredToken()))

  const clearSession = useCallback(() => {
    queryClient.clear()
    storeToken(null)
    setToken(null)
    setUser(null)
  }, [queryClient])

  const establishSession = useCallback(({ user: nextUser, token: nextToken }) => {
    queryClient.clear()
    storeToken(nextToken)
    setToken(nextToken)
    setUser(nextUser)
    setLoading(false)
    return nextUser
  }, [queryClient])

  useEffect(() => {
    const storedToken = readStoredToken()
    if (!storedToken) return undefined

    let cancelled = false
    getCurrentUser()
      .then((currentUser) => {
        if (cancelled) return
        if (currentUser.status !== 'active') {
          clearSession()
          return
        }
        setToken(storedToken)
        setUser(currentUser)
      })
      .catch(() => {
        if (!cancelled) clearSession()
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })

    return () => {
      cancelled = true
    }
  }, [clearSession])

  const login = useCallback(async (email, password) => {
    const session = await loginRequest(email, password)
    return establishSession(session)
  }, [establishSession])

  const register = useCallback(async (details) => {
    const session = await registerRequest(details)
    return establishSession(session)
  }, [establishSession])

  const logout = useCallback(async () => {
    try {
      if (readStoredToken()) await logoutRequest()
    } catch {
      // Local sign-out must still complete if the token is already invalid
      // or the server cannot be reached.
    } finally {
      clearSession()
      setLoading(false)
    }
  }, [clearSession])

  const updateUserName = useCallback((name) => {
    setUser((current) => (current ? { ...current, name } : current))
  }, [])

  const value = useMemo(() => ({
    user,
    token,
    loading,
    login,
    register,
    logout,
    updateUserName,
  }), [user, token, loading, login, register, logout, updateUserName])

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
