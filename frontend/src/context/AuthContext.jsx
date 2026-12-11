import { AuthContext } from './auth-context.js'

// TODO: user state, login / register / logout, token in localStorage,
// restore the session on load (getMe). Until then this provider only fixes
// the value shape the rest of the app will consume.
export function AuthProvider({ children }) {
  const value = {
    user: null,
    loading: false,
    login: async () => {
      throw new Error('Auth is not implemented yet')
    },
    register: async () => {
      throw new Error('Auth is not implemented yet')
    },
    logout: () => {},
  }

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
