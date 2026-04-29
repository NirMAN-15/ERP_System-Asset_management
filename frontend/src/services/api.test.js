import { describe, it, expect, beforeEach } from 'vitest'
import { resetFetchState, fetchState } from '../../vitest.setup.js'
import { api } from './api.js'

describe('API Service', () => {
  beforeEach(() => {
    // Reset in-memory store and load with a clean slate
    resetFetchState({
      assets: [
        { id: 1, name: 'MacBook Pro', category: 'Laptop', purchaseDate: '2023-01-01', purchasePrice: 2000, currentValue: 1800, status: 'Active', depreciationMethod: 'Straight-line' },
      ],
      employees: [
        { id: 1, name: 'John Doe', department: 'Engineering' },
        { id: 2, name: 'Jane Smith', department: 'HR' },
      ],
    })
  })

  // ── Assets ───────────────────────────────────────────────────────────────

  describe('getAssets', () => {
    it('returns a list of assets', async () => {
      const assets = await api.getAssets()
      expect(Array.isArray(assets)).toBe(true)
      expect(assets.length).toBeGreaterThan(0)
      expect(assets[0]).toHaveProperty('id')
      expect(assets[0]).toHaveProperty('name')
    })

    it('each asset has required fields', async () => {
      const assets = await api.getAssets()
      const a = assets[0]
      expect(a).toHaveProperty('name')
      expect(a).toHaveProperty('category')
      expect(a).toHaveProperty('purchaseDate')
      expect(a).toHaveProperty('purchasePrice')
      expect(a).toHaveProperty('status')
    })
  })

  describe('createAsset', () => {
    it('creates an asset and returns it with an id', async () => {
      const newAsset = {
        name: 'Dell XPS 15',
        category: 'Laptop',
        purchaseDate: '2024-01-15',
        purchasePrice: 1500,
        depreciationMethod: 'Straight-line',
      }
      const result = await api.createAsset(newAsset)

      expect(result).toHaveProperty('id')
      expect(result.name).toBe('Dell XPS 15')
      expect(result.status).toBe('Active')
      expect(result.currentValue).toBe(1500)
    })

    it('preserves explicit status when provided', async () => {
      const draft = {
        name: 'Draft Laptop',
        category: 'Laptop',
        purchaseDate: '2024-02-01',
        purchasePrice: 999,
        status: 'Draft',
        depreciationMethod: 'Straight-line',
      }
      const result = await api.createAsset(draft)
      expect(result.status).toBe('Draft')
    })

    it('creates asset with default status=Active when status is omitted', async () => {
      const result = await api.createAsset({
        name: 'Test',
        category: 'Test',
        purchaseDate: '2024-01-01',
        purchasePrice: 100,
        depreciationMethod: 'Straight-line',
      })
      expect(result.status).toBe('Active')
    })
  })

  // ── Employees ───────────────────────────────────────────────────────────

  describe('getEmployees', () => {
    it('returns a list of employees', async () => {
      const emps = await api.getEmployees()
      expect(Array.isArray(emps)).toBe(true)
      expect(emps.length).toBe(2)
      expect(emps[0]).toHaveProperty('name')
      expect(emps[0]).toHaveProperty('department')
    })
  })

  // ── Allocations ─────────────────────────────────────────────────────────

  describe('getAllocations', () => {
    it('returns an array (initially empty in our test state)', async () => {
      const allocs = await api.getAllocations()
      expect(Array.isArray(allocs)).toBe(true)
    })
  })

  describe('createAllocation', () => {
    it('creates an allocation and returns it with an id', async () => {
      const alloc = {
        assetId: 1,
        employeeId: 1,
        checkoutDate: '2024-03-01',
      }
      const result = await api.createAllocation(alloc)
      expect(result).toHaveProperty('id')
      expect(result.assetId).toBe(1)
      expect(result.employeeId).toBe(1)
    })
  })

  // ── Maintenance ─────────────────────────────────────────────────────────

  describe('getMaintenanceLogs', () => {
    it('returns an array', async () => {
      const logs = await api.getMaintenanceLogs()
      expect(Array.isArray(logs)).toBe(true)
    })
  })

  describe('createMaintenanceLog', () => {
    it('creates a maintenance log with numeric cost', async () => {
      const log = {
        assetId: 1,
        date: '2024-05-10',
        cost: '125.50',  // string from form input
        comments: 'Screen replacement',
      }
      const result = await api.createMaintenanceLog(log)
      expect(result).toHaveProperty('id')
      expect(typeof result.cost).toBe('number')
      expect(result.cost).toBe(125.5)
      expect(result.comments).toBe('Screen replacement')
    })
  })

  // ── Offline fallback ─────────────────────────────────────────────────────

  describe('offline fallback', () => {
    it('getAssets returns mock data when fetch throws', async () => {
      // Override fetch to throw
      const originalFetch = globalThis.fetch
      globalThis.fetch = async () => { throw new Error('network error') }

      const assets = await api.getAssets()
      expect(Array.isArray(assets)).toBe(true)
      // api.js fallback should return mockAssets
      expect(assets.length).toBeGreaterThan(0)

      globalThis.fetch = originalFetch
    })
  })
})
