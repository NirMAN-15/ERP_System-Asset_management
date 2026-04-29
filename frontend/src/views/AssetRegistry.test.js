import { describe, it, expect, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import AssetRegistry from './AssetRegistry.vue'
import { resetFetchState, flushPromises } from '../../vitest.setup.js'

describe('AssetRegistry.vue', () => {
  beforeEach(() => {
    resetFetchState({
      assets: [
        { id: 1, name: 'MacBook Pro', category: 'Laptop', purchaseDate: '2023-01-01', purchasePrice: 2000, currentValue: 1800, status: 'Active', depreciationMethod: 'Straight-line' },
        { id: 2, name: 'Dell Monitor', category: 'Monitor', purchaseDate: '2023-03-15', purchasePrice: 400, currentValue: 380, status: 'Active', depreciationMethod: 'Straight-line' },
        { id: 3, name: 'iPhone 14', category: 'Mobile', purchaseDate: '2023-06-01', purchasePrice: 999, currentValue: 900, status: 'Maintenance', depreciationMethod: 'Straight-line' },
      ],
    })
  })

  it('loads assets on mount', async () => {
    const wrapper = mount(AssetRegistry, { global: { stubs: { teleport: true } } })
    await flushPromises()
    expect(wrapper.vm.assets.length).toBe(3)
  })

  it('displays all assets in the table', async () => {
    const wrapper = mount(AssetRegistry, { global: { stubs: { teleport: true } } })
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('MacBook Pro')
    expect(text).toContain('Dell Monitor')
    expect(text).toContain('iPhone 14')
  })

  it('filters assets by name (case-insensitive)', async () => {
    const wrapper = mount(AssetRegistry, { global: { stubs: { teleport: true } } })
    await flushPromises()
    wrapper.vm.searchQuery = 'mac'
    expect(wrapper.vm.filteredAssets.length).toBe(1)
    expect(wrapper.vm.filteredAssets[0].name).toBe('MacBook Pro')
  })

  it('filters assets by category', async () => {
    const wrapper = mount(AssetRegistry, { global: { stubs: { teleport: true } } })
    await flushPromises()
    wrapper.vm.searchQuery = 'Mobile'
    expect(wrapper.vm.filteredAssets.length).toBe(1)
    expect(wrapper.vm.filteredAssets[0].category).toBe('Mobile')
  })

  it('filters by combined name + category', async () => {
    const wrapper = mount(AssetRegistry, { global: { stubs: { teleport: true } } })
    await flushPromises()
    wrapper.vm.searchQuery = 'monitor'
    expect(wrapper.vm.filteredAssets.length).toBe(1)
    expect(wrapper.vm.filteredAssets[0].name).toBe('Dell Monitor')
  })

  it('shows no results when filter matches nothing', async () => {
    const wrapper = mount(AssetRegistry, { global: { stubs: { teleport: true } } })
    await flushPromises()
    await wrapper.setData({ searchQuery: 'nonexistent' })
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.filteredAssets.length).toBe(0)
    expect(wrapper.text()).toContain('No assets found.')
  })

  it('opens the add modal when button is clicked', async () => {
    const wrapper = mount(AssetRegistry, { global: { stubs: { teleport: true } } })
    await flushPromises()
    await wrapper.find('button').trigger('click')
    expect(wrapper.vm.showAddModal).toBe(true)
    expect(wrapper.find('.modal-backdrop').exists()).toBe(true)
  })

  it('closes the modal when cancel is clicked', async () => {
    const wrapper = mount(AssetRegistry, { global: { stubs: { teleport: true } } })
    await flushPromises()
    await wrapper.find('button').trigger('click')
    await wrapper.findAll('button').at(1).trigger('click')
    expect(wrapper.vm.showAddModal).toBe(false)
  })

  it('calls createAsset, adds result to list, and closes modal', async () => {
    const wrapper = mount(AssetRegistry, { global: { stubs: { teleport: true } } })
    await flushPromises()
    const initialCount = wrapper.vm.assets.length

    await wrapper.find('button').trigger('click')
    wrapper.vm.form.name = 'iPad Air'
    wrapper.vm.form.category = 'Tablet'
    wrapper.vm.form.purchaseDate = '2024-01-01'
    wrapper.vm.form.purchasePrice = '600'
    wrapper.vm.form.depreciationMethod = 'Straight-line'

    await wrapper.vm.addAsset()
    await flushPromises()

    expect(wrapper.vm.assets.length).toBeGreaterThan(initialCount)
    expect(wrapper.vm.assets.some(a => a.name === 'iPad Air')).toBe(true)
    expect(wrapper.vm.showAddModal).toBe(false)
  })

  it('resets the form after successful creation', async () => {
    const wrapper = mount(AssetRegistry, { global: { stubs: { teleport: true } } })
    await flushPromises()

    await wrapper.find('button').trigger('click')
    wrapper.vm.form.name = 'Test Asset'
    wrapper.vm.form.category = 'Furniture'
    wrapper.vm.form.purchaseDate = '2024-01-01'
    wrapper.vm.form.purchasePrice = '100'
    wrapper.vm.form.depreciationMethod = 'Straight-line'

    await wrapper.vm.addAsset()
    await flushPromises()

    expect(wrapper.vm.form.name).toBe('')
    expect(wrapper.vm.form.category).toBe('')
    expect(wrapper.vm.form.purchasePrice).toBe('')
  })

  it('displays status badges correctly', async () => {
    const wrapper = mount(AssetRegistry, { global: { stubs: { teleport: true } } })
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('Active')
    expect(text).toContain('Maintenance')
  })
})