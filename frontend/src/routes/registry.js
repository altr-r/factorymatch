import {
  Building2,
  ClipboardCheck,
  ClipboardList,
  Factory,
  FilePlus2,
  FileText,
  Gauge,
  Heart,
  LayoutDashboard,
  MailOpen,
  PackageCheck,
  Scale,
  Search,
  Settings2,
  ShieldCheck,
  Users,
  Wrench,
} from 'lucide-react'

// One registry drives React Router and the app navigation. Add a feature
// here once; do not duplicate its path, label, roles, or status elsewhere.
//
// status: ready = backend endpoint exists, partial = some backend exists,
// planned = backend feature is not implemented yet.
export const routeRegistry = [
  {
    id: 'login', path: '/login', label: 'Sign in', group: 'Account', roles: [],
    icon: Gauge, feature: 'C.1', status: 'ready', nav: false, shell: 'auth',
    owner: 'Arafat Rahman Siam',
    description: 'Sign in with the account created for your buyer, manufacturer, or admin role.',
    nextStep: 'Sign in with a buyer, manufacturer, or admin account. Your session is restored on refresh.',
  },
  {
    id: 'register', path: '/register', label: 'Create account', group: 'Account', roles: [],
    icon: Users, feature: 'C.1', status: 'ready', nav: false, shell: 'auth',
    owner: 'Arafat Rahman Siam',
    description: 'Create a buyer or manufacturer account. Admin accounts are created by FactoryMatch.',
    nextStep: 'Create a buyer or manufacturer account, then continue to your role workspace.',
  },
  {
    id: 'account', path: '/account', label: 'Account status', group: 'Account', roles: ['buyer', 'manufacturer', 'admin'],
    icon: Gauge, feature: 'C.1', status: 'ready', nav: false, shell: 'app',
    owner: 'Arafat Rahman Siam',
    description: 'Check the registration details and current status for your FactoryMatch account.',
    nextStep: 'Review your account role and status.',
  },
  {
    id: 'search', path: '/search', label: 'Search workshops', group: 'Discover', roles: [],
    icon: Search, feature: '1.4', status: 'ready', nav: true, shell: 'app',
    owner: 'Abdullah Al Noman',
    description: 'Find verified workshops by process, material, district, and keyword.',
    nextStep: 'Search approved workshops and save suppliers to your shortlist.',
  },
  {
    id: 'workshop-profile', path: '/workshops/:id', label: 'Workshop profile', group: 'Discover', roles: [],
    icon: Factory, feature: '1.2', status: 'ready', nav: false, shell: 'app',
    owner: 'Arafat Rahman Siam',
    description: 'Read a verified workshop profile, its capabilities, and previous-work photos.',
    nextStep: 'Review a workshop and save it for an RFQ.',
  },
  {
    id: 'shortlist', path: '/shortlist', label: 'Shortlist', group: 'Discover', roles: ['buyer'],
    icon: Heart, feature: '1.5', status: 'ready', nav: true, shell: 'app',
    owner: 'Abrar Md. Mohtasim Mahir',
    description: 'Keep verified workshops you want to invite when an RFQ is ready.',
    nextStep: 'Invite saved workshops from any open RFQ.',
  },
  {
    id: 'buyer', path: '/buyer', label: 'Buyer dashboard', group: 'Buyer', roles: ['buyer'],
    icon: LayoutDashboard, feature: '1.1', status: 'partial', nav: true, shell: 'app',
    owner: 'Abdullah Al Noman',
    description: 'Maintain your organization profile and review RFQ and order history.',
    nextStep: 'Connect the profile endpoints first. History fills in when RFQ and order creation exist.',
  },
  {
    id: 'rfqs', path: '/rfqs', label: 'My RFQs', group: 'Buyer', roles: ['buyer'],
    icon: FileText, feature: '2.1 / 2.5', status: 'ready', nav: true, shell: 'app',
    owner: 'Abdullah Al Noman',
    description: 'Track each request for quotation from draft to award.',
    nextStep: 'Create an RFQ or open one to manage its quotation window.',
  },
  {
    id: 'rfq-create', path: '/rfqs/new', label: 'Create RFQ', group: 'Buyer', roles: ['buyer'],
    icon: FilePlus2, feature: '2.1', status: 'ready', nav: false, shell: 'app',
    owner: 'Abdullah Al Noman',
    description: 'Describe the part, quantity, material, tolerances, delivery location, and deadline.',
    nextStep: 'Save a draft before publishing.',
  },
  {
    id: 'rfq-edit', path: '/rfqs/:id/edit', label: 'Edit RFQ draft', group: 'Buyer', roles: ['buyer'],
    icon: FilePlus2, feature: '2.1', status: 'ready', nav: false, shell: 'app',
    owner: 'Abdullah Al Noman',
    description: 'Edit the request and quotation deadline while it is a draft.',
    nextStep: 'Save your changes and review the RFQ before publishing.',
  },
  {
    id: 'rfq-detail', path: '/rfqs/:id', label: 'RFQ detail', group: 'Buyer', roles: ['buyer', 'manufacturer'],
    icon: ClipboardList, feature: '2.3 / 2.4 / 2.5', status: 'partial', nav: false, shell: 'app',
    owner: 'Unassigned',
    description: 'Review capability matches, workshop invitations, clarification conversations, and RFQ status.',
    nextStep: 'Invite workshops, manage the deadline window, and review offers.',
  },
  {
    id: 'quotations', path: '/quotations', label: 'Quotations', group: 'Buyer', roles: ['buyer'],
    icon: Scale, feature: '3.3', status: 'ready', nav: true, shell: 'app',
    owner: 'Unassigned',
    description: 'Compare received quotations by total price, quantity, lead time, validity, and conditions.',
    nextStep: 'Choose an RFQ to compare offers.',
  },
  {
    id: 'quotation-compare', path: '/rfqs/:id/quotations/compare', label: 'Compare quotations', group: 'Buyer', roles: ['buyer'],
    icon: Scale, feature: '3.3 / 3.4', status: 'ready', nav: false, shell: 'app',
    owner: 'Unassigned',
    description: 'Compare the latest quotation from each workshop for one RFQ.',
    nextStep: 'Compare the latest offers and confirm the selected supplier.',
  },
  {
    id: 'orders', path: '/orders', label: 'Orders', group: 'Buyer', roles: ['buyer', 'manufacturer'],
    icon: PackageCheck, feature: '3.5', status: 'ready', nav: true, shell: 'app',
    owner: 'Unassigned',
    description: 'Review manufacturing orders created from awarded quotations.',
    nextStep: 'Confirm an award order and view its production timeline.',
  },
  {
    id: 'manufacturer', path: '/manufacturer', label: 'Manufacturer dashboard', group: 'Manufacturer', roles: ['manufacturer'],
    icon: Gauge, feature: '1.2', status: 'partial', nav: true, shell: 'app',
    owner: 'Arafat Rahman Siam',
    description: 'See your workshop status and move to profile, capabilities, orders, and production.',
    nextStep: 'Load the signed-in workshop and show its verification state.',
  },
  {
    id: 'my-workshop', path: '/my-workshop', label: 'My workshop', group: 'Manufacturer', roles: ['manufacturer'],
    icon: Wrench, feature: '1.2', status: 'ready', nav: true, shell: 'app',
    owner: 'Arafat Rahman Siam',
    description: 'Edit your workshop profile, upload previous-work photos, and check verification.',
    nextStep: 'Save profile details for workshop verification.',
  },
  {
    id: 'manufacturer-invitations', path: '/manufacturer/invitations', label: 'RFQ invitations', group: 'Manufacturer', roles: ['manufacturer'],
    icon: MailOpen, feature: '2.3 / 2.4 / 3.1', status: 'ready', nav: true, shell: 'app',
    owner: 'Unassigned',
    description: 'Review RFQs, respond to invitations, and discuss requirements with each buyer.',
    nextStep: 'Accept an invitation to submit a quotation.',
  },
  {
    id: 'capabilities', path: '/capabilities', label: 'Capabilities', group: 'Manufacturer', roles: ['manufacturer'],
    icon: Settings2, feature: '1.3', status: 'ready', nav: true, shell: 'app',
    owner: 'Ziaur Rahman Zia',
    description: 'List supported processes, materials, machines, dimensions, minimum quantities, and lead times.',
    nextStep: 'Keep capability records current for buyer matching.',
  },
  {
    id: 'production', path: '/production', label: 'Production', group: 'Manufacturer', roles: ['manufacturer'],
    icon: ClipboardCheck, feature: 'Module 4', status: 'planned', nav: true, shell: 'app',
    owner: 'Unassigned',
    description: 'Track samples, milestones, inspections, delivery, and order performance.',
    nextStep: 'Start with milestone and inspection records against an existing order.',
  },
  {
    id: 'production-milestones', path: '/production/milestones', label: 'Production milestones', group: 'Buyer', roles: ['buyer', 'manufacturer'],
    icon: ClipboardList, feature: '4.2', status: 'ready', nav: true, shell: 'app',
    owner: 'Abrar Md. Mohtasim Mahir',
    description: 'Track production stages and evidence for an existing manufacturing order.',
    nextStep: 'Select a confirmed order to view milestones.',
  },
  {
    id: 'admin', path: '/admin', label: 'Admin dashboard', group: 'Admin', roles: ['admin'],
    icon: ShieldCheck, feature: 'C.2', status: 'ready', nav: true, shell: 'app',
    owner: 'Arafat Rahman Siam',
    description: 'Review workshop verification and manage account access.',
    nextStep: 'Link the dashboard cards to the verification queue and user access pages.',
  },
  {
    id: 'verification', path: '/admin/verification', label: 'Verification queue', group: 'Admin', roles: ['admin'],
    icon: Building2, feature: 'C.2', status: 'ready', nav: true, shell: 'app',
    owner: 'Arafat Rahman Siam',
    description: 'Approve workshops, request corrections, reject submissions, or start a review.',
    nextStep: 'Review workshop details and approve eligible profiles.',
  },
  {
    id: 'admin-users', path: '/admin/users', label: 'User access', group: 'Admin', roles: ['admin'],
    icon: Users, feature: 'C.2', status: 'ready', nav: true, shell: 'app',
    owner: 'Arafat Rahman Siam',
    description: 'Filter users by role and status, then suspend or reactivate accounts.',
    nextStep: 'Connect the user list and status endpoint. Add PATCH to backend CORS first.',
  },
]

export const navGroups = ['Discover', 'Buyer', 'Manufacturer', 'Admin']
export const appRoutes = routeRegistry.filter((route) => route.shell === 'app')
export const authRoutes = routeRegistry.filter((route) => route.shell === 'auth')
export const navRoutes = routeRegistry.filter((route) => route.nav)

export const statusCopy = {
  ready: 'Backend ready',
  partial: 'Backend partial',
  planned: 'Backend planned',
}

export const roleHomePaths = {
  buyer: '/buyer',
  manufacturer: '/manufacturer',
  admin: '/admin',
}

export function roleHomePath(role) {
  return roleHomePaths[role] || '/'
}

export function routeAllowsRole(pathname, role) {
  const route = routeRegistry.find((candidate) => {
    const pattern = candidate.path.split('/').filter(Boolean)
    const parts = pathname.split('/').filter(Boolean)
    return pattern.length === parts.length
      && pattern.every((part, index) => part.startsWith(':') || part === parts[index])
  })
  if (!route) return false
  return route.roles.length === 0 || route.roles.includes(role)
}
