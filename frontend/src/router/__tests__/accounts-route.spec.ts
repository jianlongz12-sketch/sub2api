import { afterEach, describe, expect, it, vi } from 'vitest'

const auth = { checkAuth: vi.fn(), isAuthenticated: true, isAdmin: true, isSuperAdmin: false }
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ siteName: 'Sub2API', backendModeEnabled: false }) }))
vi.mock('@/stores/adminSettings', () => ({ useAdminSettingsStore: () => ({ customMenuItems: [] }) }))
vi.mock('@/stores/adminCompliance', () => ({ useAdminComplianceStore: () => ({ initialized: true }) }))
vi.mock('@/composables/useNavigationLoading', () => ({
  useNavigationLoadingState: () => ({ startNavigation: vi.fn(), endNavigation: vi.fn() })
}))
vi.mock('@/composables/useRoutePrefetch', () => ({ useRoutePrefetch: () => ({ triggerPrefetch: vi.fn() }) }))
vi.mock('@/views/auth/LoginView.vue', () => ({ default: { template: '<div>Login</div>' } }))
vi.mock('@/views/user/DashboardView.vue', () => ({ default: { template: '<div>Dashboard</div>' } }))
vi.mock('@/views/admin/DashboardView.vue', () => ({ default: { template: '<div>Admin dashboard</div>' } }))
vi.mock('@/views/admin/AccountsView.vue', () => ({ default: { template: '<div>Accounts</div>' } }))
vi.mock('@/router/title', () => ({ resolveRouteDocumentTitle: () => 'Sub2API' }))

afterEach(() => { vi.restoreAllMocks() })

describe('account management route', () => {
  it.each([
    [false, false, false, '/login'],
    [true, false, false, '/dashboard'],
    [true, true, false, '/admin/dashboard'],
    [true, true, true, '/admin/accounts'],
  ] as const)('checks access on direct navigation (authenticated: %s, admin: %s, super admin: %s)', async (isAuthenticated, isAdmin, isSuperAdmin, path) => {
    vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
    Object.assign(auth, { isAuthenticated, isAdmin, isSuperAdmin })
    const { default: router } = await import('@/router')
    await router.push('/admin/accounts?search=example')
    expect(router.currentRoute.value.path).toBe(path)
    if (!isAuthenticated) expect(router.currentRoute.value.query.redirect).toBe('/admin/accounts?search=example')
  })
})
