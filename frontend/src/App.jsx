import { Navigate, Route, Routes } from 'react-router'
import AppShell from './components/AppShell.jsx'
import PageShell from './components/PageShell.jsx'
import ProtectedRoute from './components/ProtectedRoute.jsx'
import AuthPage from './pages/AuthPage.jsx'
import Home from './pages/Home.jsx'
import { appRoutes, authRoutes } from './routes/registry.js'

export default function App() {
  return (
    <Routes>
      <Route path="/" element={<Home />} />
      {authRoutes.map((route) => (
        <Route key={route.id} path={route.path} element={<AuthPage route={route} />} />
      ))}
      <Route element={<AppShell />}>
        {appRoutes.map((route) => (
          <Route
            key={route.id}
            path={route.path}
            element={
              route.roles.length ? (
                <ProtectedRoute roles={route.roles}>
                  <PageShell route={route} />
                </ProtectedRoute>
              ) : (
                <PageShell route={route} />
              )
            }
          />
        ))}
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
