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
  Sparkles,
  Users,
  Wrench,
} from 'lucide-react'

// One registry drives React Router and app navigation.
export const routeRegistry = [
  {
    id: 'login', path: '/login', label: 'Sign in', group: 'Account', roles: [],
    icon: Gauge, nav: false, shell: 'auth',
    description: 'Sign in with the account created for your buyer, manufacturer, or admin role.',
  },
  {
    id: 'register', path: '/register', label: 'Create account', group: 'Account', roles: [],
    icon: Users, nav: false, shell: 'auth',
    description: 'Create a buyer or manufacturer account. Admin accounts are created by FactoryMatch.',
  },
  {
    id: 'forgot-password', path: '/forgot-password', label: 'Forgot password', group: 'Account', roles: [],
    icon: Gauge, nav: false, shell: 'auth',
    description: 'Request a password reset link.',
  },
  {
    id: 'reset-password', path: '/reset-password', label: 'Reset password', group: 'Account', roles: [],
    icon: Gauge, nav: false, shell: 'auth',
    description: 'Choose a new password.',
  },
  {
    id: 'account', path: '/account', label: 'Account status', group: 'Account', roles: ['buyer', 'manufacturer', 'admin'],
    icon: Gauge, nav: false, shell: 'app', activeNav: null,
    description: 'Check the registration details and current status for your FactoryMatch account.',
  },
  {
    id: 'search', path: '/search', label: 'Search workshops', group: 'Discover', roles: [],
    icon: Search, nav: true, shell: 'app',
    description: 'Find verified workshops by process, material, district, and keyword.',
  },
  {
    id: 'workshop-profile', path: '/workshops/:id', label: 'Workshop profile', group: 'Discover', roles: [],
    icon: Factory, nav: false, activeNav: 'search', shell: 'app',
    description: 'Read a verified workshop profile, its capabilities, and previous-work photos.',
  },
  {
    id: 'shortlist', path: '/shortlist', label: 'Shortlist', group: 'Discover', roles: ['buyer'],
    icon: Heart, nav: true, shell: 'app',
    description: 'Keep verified workshops you want to invite when an RFQ is ready.',
  },
  {
    id: 'buyer', path: '/buyer', label: 'Buyer dashboard', group: 'Buyer', roles: ['buyer'],
    icon: LayoutDashboard, nav: false, activeNav: 'rfqs', shell: 'app',
    description: 'Maintain your organization profile and review RFQ and order history.',
  },
  {
    id: 'buyer-profile', path: '/buyer-profile', label: 'Organization profile', group: 'Buyer', roles: ['buyer'],
    icon: Building2, nav: true, shell: 'app',
    description: 'Maintain the organization profile manufacturers see when you invite them to quote.',
  },
  {
    id: 'ai-assistant', path: '/ai-assistant', label: 'AI Assistant', group: 'Buyer', roles: ['buyer'],
    icon: Sparkles, nav: true, shell: 'app',
    description: 'Get AI-powered manufacturing guidance, budget planning and workshop recommendations.',
  },
  {
    id: 'rfqs', path: '/rfqs', label: 'My RFQs', group: 'Buyer', roles: ['buyer'],
    icon: FileText, nav: true, shell: 'app',
    description: 'Track each request for quotation from draft to award.',
  },
  {
    id: 'rfq-create', path: '/rfqs/new', label: 'Create RFQ', group: 'Buyer', roles: ['buyer'],
    icon: FilePlus2, nav: false, activeNav: 'rfqs', shell: 'app',
    description: 'Describe the part, quantity, material, tolerances, delivery location, and deadline.',
  },
  {
    id: 'rfq-edit', path: '/rfqs/:id/edit', label: 'Edit RFQ draft', group: 'Buyer', roles: ['buyer'],
    icon: FilePlus2, nav: false, activeNav: 'rfqs', shell: 'app',
    description: 'Edit the request and quotation deadline while it is a draft.',
  },
  {
    id: 'rfq-detail', path: '/rfqs/:id', label: 'RFQ detail', group: 'Buyer', roles: ['buyer', 'manufacturer'],
    icon: ClipboardList, nav: false, activeNav: { buyer: 'rfqs', manufacturer: 'manufacturer-invitations' }, shell: 'app',
    description: 'Review capability matches, workshop invitations, clarification conversations, and RFQ status.',
  },
  {
    id: 'quotations', path: '/quotations', label: 'Quotations', group: 'Buyer', roles: ['buyer'],
    icon: Scale, nav: true, shell: 'app',
    description: 'Compare received quotations by total price, quantity, lead time, validity, and conditions.',
  },
  {
    id: 'quotation-compare', path: '/rfqs/:id/quotations/compare', label: 'Compare quotations', group: 'Buyer', roles: ['buyer'],
    icon: Scale, nav: false, activeNav: 'quotations', shell: 'app',
    description: 'Compare current quotations and review previous quotation versions.',
  },
  {
  id: 'order-dashboard', path: '/dashboard/orders', label: 'Order dashboard', group: 'Workspace', roles: ['buyer', 'manufacturer'],
  icon: LayoutDashboard, nav: true, shell: 'app',
  description: 'Review sourcing activity, orders, production statuses, overdue milestones and completed deliveries.',
  },
  {
    id: 'orders', path: '/orders', label: 'Orders', group: 'Workspace', roles: ['buyer', 'manufacturer'],
    icon: PackageCheck, nav: true, shell: 'app',
    description: 'Review manufacturing orders created from awarded quotations.',
  },
  {
    id: 'manufacturer', path: '/manufacturer', label: 'Manufacturer dashboard', group: 'Manufacturer', roles: ['manufacturer'],
    icon: Gauge, nav: false, activeNav: 'my-workshop', shell: 'app',
    description: 'See your workshop status and move to profile, capabilities, orders, and production.',
  },
  {
    id: 'my-workshop', path: '/my-workshop', label: 'My workshop', group: 'Manufacturer', roles: ['manufacturer'],
    icon: Wrench, nav: true, shell: 'app',
    description: 'Edit your workshop profile, upload previous-work photos, and check verification.',
  },
  {
    id: 'manufacturer-invitations', path: '/manufacturer/invitations', label: 'RFQ invitations', group: 'Manufacturer', roles: ['manufacturer'],
    icon: MailOpen, nav: true, shell: 'app',
    description: 'Review RFQs, respond to invitations, discuss requirements, submit, revise and withdraw quotations.',
  },
  {
    id: 'capabilities', path: '/capabilities', label: 'Capabilities', group: 'Manufacturer', roles: ['manufacturer'],
    icon: Settings2, nav: true, shell: 'app',
    description: 'List supported processes, materials, machines, dimensions, minimum quantities, and lead times.',
  },
  {
    id: 'production', path: '/production', label: 'Production', group: 'Manufacturer', roles: ['manufacturer'],
    icon: ClipboardCheck, nav: true, shell: 'app',
    description: 'Track samples, milestones, inspections, delivery, and order performance.',
  },
  {
    id: 'production-milestones', path: '/production/milestones', label: 'Production milestones', group: 'Workspace', roles: ['buyer', 'manufacturer'],
    icon: ClipboardList, nav: false, activeNav: { buyer: 'orders', manufacturer: 'production' }, shell: 'app',
    description: 'Track production stages and evidence for an existing manufacturing order.',
  },
  {
    id: 'admin', path: '/admin', label: 'Admin dashboard', group: 'Admin', roles: ['admin'],
    icon: ShieldCheck, nav: true, shell: 'app',
    description: 'Review workshop verification and manage account access.',
  },
  {
    id: 'verification', path: '/admin/verification', label: 'Verification queue', group: 'Admin', roles: ['admin'],
    icon: Building2, nav: true, shell: 'app',
    description: 'Approve workshops, request corrections, reject submissions, or start a review.',
  },
  {
    id: 'admin-users', path: '/admin/users', label: 'User access', group: 'Admin', roles: ['admin'],
    icon: Users, nav: true, shell: 'app',
    description: 'Filter users by role and status, then suspend or reactivate accounts.',
  },
]

export const navGroups = ['Discover', 'Buyer', 'Manufacturer', 'Workspace', 'Admin']
export const appRoutes = routeRegistry.filter((route) => route.shell === 'app')
export const authRoutes = routeRegistry.filter((route) => route.shell === 'auth')
export const navRoutes = routeRegistry.filter((route) => route.nav)


export const roleHomePaths = {
  buyer: '/rfqs',
  manufacturer: '/my-workshop',
  admin: '/admin',
}

export const roleOnboardingPaths = {
  buyer: '/search',
  manufacturer: '/my-workshop',
  admin: '/admin',
}

export function roleOnboardingPath(role) {
  return roleOnboardingPaths[role] || '/'
}

export function roleHomePath(role) {
  return roleHomePaths[role] || '/'
}

export function routeAllowsRole(pathname, role) {
  const route = matchRoute(pathname)
  if (!route) return false
  return route.roles.length === 0 || route.roles.includes(role)
}

function matchRoute(pathname) {
  const parts = pathname.split('/').filter(Boolean)
  return routeRegistry.find((candidate) => {
    const pattern = candidate.path.split('/').filter(Boolean)
    return pattern.length === parts.length
      && pattern.every((part, index) => part.startsWith(':') || part === parts[index])
  })
}

// Sidebar highlight follows feature ownership, not URL prefix:
// /rfqs/:id/quotations/compare belongs to Quotations, and
// /admin/verification highlights only Verification queue, not Admin dashboard.
export function activeNavId(pathname, role) {
  const route = matchRoute(pathname)
  if (!route) return null
  if (route.nav) return route.id
  if (!route.activeNav) return null
  return typeof route.activeNav === 'string' ? route.activeNav : route.activeNav[role] || null
}
