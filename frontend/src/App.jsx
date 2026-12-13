import { Navigate, Route, Routes } from 'react-router'
import AppShell from './components/AppShell.jsx'
import PageShell from './components/PageShell.jsx'
import ProtectedRoute from './components/ProtectedRoute.jsx'
import AuthPage from './pages/AuthPage.jsx'
import Home from './pages/Home.jsx'
import RFQDetailPage from './features/rfq-status/RFQDetailPage.jsx'
import ProductionMilestonesPage from './features/production-milestones/ProductionMilestonesPage.jsx'
import CapabilitiesPage from './features/capabilities/CapabilitiesPage.jsx'
import ManufacturerInvitationsPage from './features/rfq-invitations/ManufacturerInvitationsPage.jsx'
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
                  {route.id === 'rfq-detail' ? (
                    <RFQDetailPage />
                  ) : route.id === 'production-milestones' ? (
                    <ProductionMilestonesPage />
                  ) : route.id === 'capabilities' ? (
                    <CapabilitiesPage />
                  ) : route.id === 'manufacturer-invitations' ? (
                    <ManufacturerInvitationsPage />
                  ) : (
                    <PageShell route={route} />
                  )}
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
