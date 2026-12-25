import { Navigate, Route, Routes } from 'react-router'
import AppShell from './components/AppShell.jsx'
import PageShell from './components/PageShell.jsx'
import ProtectedRoute from './components/ProtectedRoute.jsx'
import AuthPage from './features/auth/AuthPage.jsx'
import PasswordResetPage from './features/auth/PasswordResetPage.jsx'
import AccountStatusPage from './features/auth/AccountStatusPage.jsx'
import Home from './pages/Home.jsx'
import RFQDetailPage from './features/rfq-status/RFQDetailPage.jsx'
import { RFQEditorPage, RFQListPage } from './features/rfq-status/RFQPages.jsx'
import ProductionMilestonesPage from './features/production-milestones/ProductionMilestonesPage.jsx'
import OrdersPage from './features/orders/OrdersPage.jsx'
import CapabilitiesPage from './features/capabilities/CapabilitiesPage.jsx'
import ManufacturerInvitationsPage from './features/rfq-invitations/ManufacturerInvitationsPage.jsx'
import SupplierComparisonPage from './features/supplier-award/SupplierComparisonPage.jsx'
import { ShortlistPage } from './features/shortlist/ShortlistPage.jsx'
import { WorkshopProfilePage } from './features/workshops/WorkshopProfilePage.jsx'
import { WorkshopSearchPage } from './features/workshops/WorkshopSearchPage.jsx'
import { MyWorkshopPage } from './features/workshops/MyWorkshopPage.jsx'
import { AdminDashboardPage } from './features/admin/AdminDashboardPage.jsx'
import { AdminUsersPage } from './features/admin/AdminUsersPage.jsx'
import { AdminVerificationPage } from './features/admin/AdminVerificationPage.jsx'
import { appRoutes, authRoutes } from './routes/registry.js'
import OrderDashboardPage from './features/order-dashboard/OrderDashboardPage.jsx'
import AIAssistantPage from './features/ai-assistant/AIAssistantPage.jsx'
import { BuyerProfilePage } from './features/buyer-profile/BuyerProfilePage.jsx'


const pages = {
  account: <AccountStatusPage />,
  search: <WorkshopSearchPage />,
  'workshop-profile': <WorkshopProfilePage />,
  shortlist: <ShortlistPage />,
  buyer: <Navigate to="/rfqs" replace />,
  'buyer-profile': <BuyerProfilePage />,
  rfqs: <RFQListPage />,
  'rfq-create': <RFQEditorPage />,
  'rfq-edit': <RFQEditorPage />,
  'rfq-detail': <RFQDetailPage />,
  quotations: <RFQListPage comparison />,
  'quotation-compare': <SupplierComparisonPage />,
  'order-dashboard': <OrderDashboardPage />,
  'ai-assistant': <AIAssistantPage />,
  orders: <OrdersPage />,
  manufacturer: <Navigate to="/my-workshop" replace />,
  'my-workshop': <MyWorkshopPage />,
  'manufacturer-invitations': <ManufacturerInvitationsPage />,
  capabilities: <CapabilitiesPage />,
  production: <Navigate to="/production/milestones" replace />,
  'production-milestones': <ProductionMilestonesPage />,
  admin: <AdminDashboardPage />,
  verification: <AdminVerificationPage />,
  'admin-users': <AdminUsersPage />,
}

export default function App() {
  return (
    <Routes>
      <Route path="/" element={<Home />} />
      {authRoutes.map((route) => (
        <Route key={route.id} path={route.path} element={route.id === 'forgot-password' ? <PasswordResetPage mode="forgot" /> : route.id === 'reset-password' ? <PasswordResetPage mode="reset" /> : <AuthPage route={route} />} />
      ))}
      <Route element={<AppShell />}>
        {appRoutes.map((route) => {
          const page = pages[route.id] || <PageShell route={route} />
          const element = route.roles.length ? <ProtectedRoute roles={route.roles}>{page}</ProtectedRoute> : page
          return <Route key={route.id} path={route.path} element={element} />
        })}
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
