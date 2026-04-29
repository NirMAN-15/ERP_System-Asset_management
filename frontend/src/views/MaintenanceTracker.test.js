import { describe, it, expect, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import MaintenanceTracker from './MaintenanceTracker.vue'
import { resetFetchState, flushPromises } from '../../vitest.setup.js'

describe('MaintenanceTracker.vue', () => {
  beforeEach(() => {
    resetFetchState({
      assets: [
        { id: 1, name: 'MacBook Pro', category: 'Laptop', status: 'Active', purchasePrice: 2000, purchaseDate: '2023-01-01', depreciationMethod: 'Straight-line' },
        { id: 2, name: 'Dell Monitor', category: 'Monitor', status: 'Active', purchasePrice: 400, purchaseDate: '2023-03-01', depreciationMethod: 'Straight-line' },
      ],
      maintenance: [
        { id: 1, assetId: 1, date: '2024-05-01', cost: 150, comments: 'Battery replacement' },
      ],
    })
  })

  it('loads logs and assets on mount', async () => {
    const wrapper = mount(MaintenanceTracker, { global: { stubs: { teleport: true } } })
    await flushPromises()
    expect(wrapper.vm.logs.length).toBe(1)
    expect(wrapper.vm.assets.length).toBe(2)
  })

  it('displays maintenance logs in the table', async () => {
    const wrapper = mount(MaintenanceTracker, { global: { stubs: { teleport: true } } })
    await flushPromises()
    expect(wrapper.text()).toContain('MacBook Pro')
    expect(wrapper.text()).toContain('$150.00')
    expect(wrapper.text()).toContain('Battery replacement')
  })

  it('getAssetName returns correct name for valid ID', async () => {
    const wrapper = mount(MaintenanceTracker, { global: { stubs: { teleport: true } } })
    await flushPromises()
    expect(wrapper.vm.getAssetName(1)).toBe('MacBook Pro')
    expect(wrapper.vm.getAssetName(2)).toBe('Dell Monitor')
  })

  it('getAssetName returns fallback for unknown ID', async () => {
    const wrapper = mount(MaintenanceTracker, { global: { stubs: { teleport: true } } })
    await flushPromises()
    expect(wrapper.vm.getAssetName(999)).toBe('Asset #999')
  })

  it('submitting form creates a log, adds it to list, resets form', async () => {
    const wrapper = mount(MaintenanceTracker, { global: { stubs: { teleport: true } } })
    await flushPromises()
    const initialCount = wrapper.vm.logs.length

    wrapper.vm.form.assetId = '2'
    wrapper.vm.form.date = '2024-06-01'
    wrapper.vm.form.cost = '75'
    wrapper.vm.form.comments = 'Cable replacement'

    await wrapper.vm.logMaintenance()
    await flushPromises()

    expect(wrapper.vm.logs.length).toBeGreaterThan(initialCount)
    expect(wrapper.vm.form.assetId).toBe('')
    expect(wrapper.vm.form.cost).toBe('')
    expect(wrapper.vm.form.comments).toBe('')
  })

  it('cost is parsed as float before sending', async () => {
    const wrapper = mount(MaintenanceTracker, { global: { stubs: { teleport: true } } })
    await flushPromises()

    wrapper.vm.form.assetId = '1'
    wrapper.vm.form.date = '2024-07-01'
    wrapper.vm.form.cost = '199.99'
    wrapper.vm.form.comments = 'Keyboard repair'

    await wrapper.vm.logMaintenance()
    await flushPromises()

    const added = wrapper.vm.logs.find(l => l.comments === 'Keyboard repair')
    expect(added).toBeDefined()
    expect(typeof added.cost).toBe('number')
    expect(added.cost).toBe(199.99)
  })
})