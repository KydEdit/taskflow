import { useCallback, useEffect, useState } from 'react'
import { authApi } from './api'
import AuthScreen from './components/AuthScreen'
import Workspace from './components/Workspace'

export default function App() {
  const [user, setUser] = useState(null)
  const [loading, setLoading] = useState(true)

  const logout = useCallback(() => {
    localStorage.removeItem('taskflow_token')
    setUser(null)
  }, [])

  useEffect(() => {
    const restore = async () => {
      if (!localStorage.getItem('taskflow_token')) {
        setLoading(false)
        return
      }
      try {
        setUser(await authApi.me())
      } catch {
        logout()
      } finally {
        setLoading(false)
      }
    }
    restore()
    window.addEventListener('taskflow:unauthorized', logout)
    return () => window.removeEventListener('taskflow:unauthorized', logout)
  }, [logout])

  if (loading) {
    return <div className="app-loader"><span className="logo-mark">T</span><span className="loader-line" /></div>
  }
  if (!user) {
    return <AuthScreen onAuthenticated={setUser} />
  }
  return <Workspace user={user} onLogout={logout} />
}
