import { describe, it, expect, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import DepreciationEngine from './DepreciationEngine.vue'
import { resetFetchState, flushPromises } from '../../vitest.setup.js'

const fixedAssets = [
  { id: 1, name: 'MacBook Pro', category: 'Laptop', purchaseDate: '2022-01-01', purchasePrice: 2000, status: 'Active', depreciationMethod: 'Straight-line' },
  { id: 2, name: 'Dell Server', category: 'Hardware', purchaseDate: '2023-01-01', purchasePrice: 5000, status: 'Active', depreciationMethod: 'Double-declining' },
]

describe('DepreciationEngine.vue', () => {
  beforeEach(() => {
    resetFetchState({ assets: [...fixedAssets] })
  })

  it('loads assets on mount', async () => {
    const wrapper = mount(DepreciationEngine, { global: { stubs: { teleport: true } } })
    await flushPromises()
    expect(wrapper.vm.assets.length).toBe(2)
  })

  it('displays all assets with valuation cards', async () => {
    const wrapper = mount(DepreciationEngine, { global: { stubs: { teleport: true } } })
    await flushPromises()
    expect(wrapper.text()).toContain('MacBook Pro')
    expect(wrapper.text()).toContain('Dell Server')
    expect(wrapper.text()).toContain('Straight-line')
    expect(wrapper.text()).toContain('Double-declining')
  })

  it('shows purchase price and current value', async () => {
    const wrapper = mount(DepreciationEngine, { global: { stubs: { teleport: true } } })
    await flushPromises()
    expect(wrapper.text()).toContain('$2000.00')
    expect(wrapper.text()).toContain('Current Value')
  })

  it('shows empty-state message when no assets', async () => {
    resetFetchState({ assets: [] })
    const wrapper = mount(DepreciationEngine, { global: { stubs: { teleport: true } } })
    await flushPromises()
    expect(wrapper.text()).toContain('No assets available')
  })

  it('straight-line depreciation: result is less than purchase price', async () => {
    const wrapper = mount(DepreciationEngine, { global: { stubs: { teleport: true } } })
    await flushPromises()
    const result = wrapper.vm.calculateDepreciation(fixedAssets[0])
    expect(result).toBeLessThan(fixedAssets[0].purchasePrice)
    expect(result).toBeGreaterThan(0)
  })

  it('double-declining depreciation: result is less than purchase price', async () => {
    const wrapper = mount(DepreciationEngine, { global: { stubs: { teleport: true } } })
    await flushPromises()
    const result = wrapper.vm.calculateDepreciation(fixedAssets[1])
    expect(result).toBeLessThan(fixedAssets[1].purchasePrice)
    expect(result).toBeGreaterThan(0)
  })

  it('brand-new asset returns near-full purchase price', async () => {
    const wrapper = mount(DepreciationEngine, { global: { stubs: { teleport: true } } })
    await flushPromises()
    const currentYear = new Date().getFullYear()
    const brandNew = { ...fixedAssets[0], purchaseDate: `${currentYear}-01-01` }
    const result = wrapper.vm.calculateDepreciation(brandNew)
    expect(result).toBeCloseTo(brandNew.purchasePrice, 0)
  })
})