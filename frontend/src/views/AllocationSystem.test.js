import { describe, it, expect, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import AllocationSystem from './AllocationSystem.vue'
import { resetFetchState, flushPromises } from '../../vitest.setup.js'

describe('AllocationSystem.vue', () => {
  beforeEach(() => {
    resetFetchState({
      assets: [
        { id: 1, name: 'MacBook Pro', category: 'Laptop', status: 'Active', purchasePrice: 2000, purchaseDate: '2023-01-01', depreciationMethod: 'Straight-line' },
        { id: 2, name: 'Dell Monitor', category: 'Monitor', status: 'Maintenance', purchasePrice: 400, purchaseDate: '2023-03-01', depreciationMethod: 'Straight-line' },
      ],
      employees: [
        { id: 1, name: 'John Doe', department: 'Engineering' },
        { id: 2, name: 'Jane Smith', department: 'HR' },
      ],
      allocations: [
        { id: 1, assetId: 1, employeeId: 1, checkoutDate: '2024-01-10', returnDate: '' },
      ],
    })
  })

  it('loads allocations, assets, and employees on mount', async () => {
    const wrapper = mount(AllocationSystem, { global: { stubs: { teleport: true } } })
    await flushPromises()
    expect(wrapper.vm.allocations.length).toBe(1)
    expect(wrapper.vm.assets.length).toBe(1)
    expect(wrapper.vm.employees.length).toBe(2)
  })

  it('displays existing allocations', async () => {
    const wrapper = mount(AllocationSystem, { global: { stubs: { teleport: true } } })
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('MacBook Pro')
    expect(text).toContain('John Doe')
    expect(text).toContain('2024-01-10')
  })

  it('shows In Use badge for unreturned allocations', async () => {
    const wrapper = mount(AllocationSystem, { global: { stubs: { teleport: true } } })
    await flushPromises()
    expect(wrapper.text()).toContain('In Use')
  })

  it('getAssetName resolves a valid ID to the asset name', async () => {
    const wrapper = mount(AllocationSystem, { global: { stubs: { teleport: true } } })
    await flushPromises()
    expect(wrapper.vm.getAssetName(1)).toBe('MacBook Pro')
  })

  it('getAssetName returns fallback for unknown ID', async () => {
    const wrapper = mount(AllocationSystem, { global: { stubs: { teleport: true } } })
    await flushPromises()
    expect(wrapper.vm.getAssetName(999)).toBe('Asset #999')
  })

  it('getEmployeeName returns fallback for unknown ID', async () => {
    const wrapper = mount(AllocationSystem, { global: { stubs: { teleport: true } } })
    await flushPromises()
    expect(wrapper.vm.getEmployeeName(999)).toBe('Employee #999')
  })

  it('createAllocation adds new allocation to the list', async () => {
    const wrapper = mount(AllocationSystem, { global: { stubs: { teleport: true } } })
    await flushPromises()
    const initialCount = wrapper.vm.allocations.length

    wrapper.vm.form.assetId = '1'
    wrapper.vm.form.employeeId = '2'
    wrapper.vm.form.checkoutDate = '2024-04-01'

    await wrapper.vm.allocateAsset()
    await flushPromises()

    // At least one new allocation was added
    expect(wrapper.vm.allocations.length).toBeGreaterThan(initialCount)
    const added = wrapper.vm.allocations.find(a => a.assetId === 1 && a.employeeId === 2)
    expect(added).toBeDefined()
  })

  it('resets form fields after allocation', async () => {
    const wrapper = mount(AllocationSystem, { global: { stubs: { teleport: true } } })
    await flushPromises()

    wrapper.vm.form.assetId = '1'
    wrapper.vm.form.employeeId = '1'
    wrapper.vm.form.checkoutDate = '2024-04-01'

    await wrapper.vm.allocateAsset()
    await flushPromises()

    expect(wrapper.vm.form.assetId).toBe('')
    expect(wrapper.vm.form.employeeId).toBe('')
  })
})