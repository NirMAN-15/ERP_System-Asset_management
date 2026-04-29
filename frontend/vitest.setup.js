// vitest.setup.js
// Runs before each test file. Provides jsdom fetch and global test utilities.
import { vi, beforeEach, afterEach } from 'vitest'

// Make globalThis.fetch available in the jsdom environment
if (typeof globalThis.fetch === 'undefined') {
  globalThis.fetch = async () => {
    throw new Error('fetch not mocked')
  }
}

globalThis.fetch = async (url, options = {}) => {
  const method = (options.method || 'GET').toUpperCase()
  const body = options.body ? JSON.parse(options.body) : {}

  // ── /api/assets ────────────────────────────────────────────────────────────
  if (url.includes('/api/assets') && method === 'GET') {
    return { ok: true, json: async () => fetchState.assets }
  }
  if (url.includes('/api/assets') && method === 'POST') {
    const created = {
      ...body,
      id: fetchState.nextAssetId++,
      status: body.status || 'Active',
      currentValue: body.purchasePrice,
    }
    fetchState.assets.push(created)
    return { ok: true, json: async () => created }
  }

  // ── /api/allocations ─────────────────────────────────────────────────────
  if (url.includes('/api/allocations') && method === 'GET') {
    return { ok: true, json: async () => fetchState.allocations }
  }
  if (url.includes('/api/allocations') && method === 'POST') {
    const created = { ...body, id: fetchState.nextAllocId++ }
    fetchState.allocations.push(created)
    return { ok: true, json: async () => created }
  }

  // ── /api/maintenance ─────────────────────────────────────────────────────
  if (url.includes('/api/maintenance') && method === 'GET') {
    return { ok: true, json: async () => fetchState.maintenance }
  }
  if (url.includes('/api/maintenance') && method === 'POST') {
    const created = { ...body, id: fetchState.nextMaintId++, cost: typeof body.cost === 'string' ? parseFloat(body.cost) : body.cost }
    fetchState.maintenance.push(created)
    return { ok: true, json: async () => created }
  }

  // ── /api/hr/employees ────────────────────────────────────────────────────
  if (url.includes('/api/hr/employees')) {
    return { ok: true, json: async () => fetchState.employees }
  }

  return { ok: false, json: async () => ({ error: 'Not found' }) }
}

// Shared in-memory state used by the mock fetch above.
// Resets before each test via resetFetchState().
export const fetchState = {
  assets: [],
  allocations: [],
  maintenance: [],
  employees: [
    { id: 1, name: 'John Doe', department: 'Engineering' },
    { id: 2, name: 'Jane Smith', department: 'HR' },
  ],
  nextAssetId: 1,
  nextAllocId: 1,
  nextMaintId: 1,
}

export function resetFetchState(overrides = {}) {
  // Wipe all arrays so prior IT blocks don't leak into subsequent component tests
  fetchState.assets = []
  fetchState.allocations = []
  fetchState.maintenance = []
  fetchState.employees = [
    { id: 1, name: 'John Doe', department: 'Engineering' },
    { id: 2, name: 'Jane Smith', department: 'HR' },
  ]
  fetchState.nextAssetId = 1
  fetchState.nextAllocId = 1
  fetchState.nextMaintId = 1

  if (overrides.assets) fetchState.assets = overrides.assets
  if (overrides.allocations) fetchState.allocations = overrides.allocations
  if (overrides.maintenance) fetchState.maintenance = overrides.maintenance
  if (overrides.employees) fetchState.employees = overrides.employees
}

// Advances Promise microtasks so mock fetch results populate Vue refs
export const flushPromises = () => new Promise(r => setTimeout(r, 0))
