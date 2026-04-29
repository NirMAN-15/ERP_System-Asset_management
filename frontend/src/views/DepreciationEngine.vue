<script setup>
import { ref, onMounted, computed } from 'vue'
import { api } from '../services/api'

const assets = ref([])

onMounted(async () => {
  assets.value = await api.getAssets()
})

const calculateDepreciation = (asset) => {
  // Simple mock logic for demonstration
  const purchaseYear = new Date(asset.purchaseDate).getFullYear()
  const currentYear = new Date().getFullYear()
  const years = Math.max(0, currentYear - purchaseYear)
  
  if (asset.depreciationMethod === 'Straight-line') {
    // Assume 5 year life, 10% salvage value
    const annualDepreciation = (asset.purchasePrice - (asset.purchasePrice * 0.1)) / 5
    return Math.max(asset.purchasePrice * 0.1, asset.purchasePrice - (annualDepreciation * years))
  } else {
    // Double-declining (20% per year for demo)
    return asset.purchasePrice * Math.pow(0.8, years)
  }
}
</script>

<template>
  <div class="glass-panel">
    <h2>Depreciation Engine</h2>
    <p style="margin-bottom: 2rem;">Real-time valuation of all registered assets based on their selected depreciation method.</p>

    <div style="display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); gap: 1.5rem;">
      <div v-for="asset in assets" :key="asset.id" class="glass-panel" style="background: rgba(0,0,0,0.2);">
        <div style="display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 1rem;">
          <h3 style="margin: 0; font-size: 1.1rem;">{{ asset.name }}</h3>
          <span class="badge badge-draft">{{ asset.depreciationMethod }}</span>
        </div>
        
        <div style="display: flex; flex-direction: column; gap: 0.5rem; color: var(--text-secondary); font-size: 0.9rem;">
          <div style="display: flex; justify-content: space-between;">
            <span>Purchase Price:</span>
            <span>${{ asset.purchasePrice.toFixed(2) }}</span>
          </div>
          <div style="display: flex; justify-content: space-between;">
            <span>Purchase Date:</span>
            <span>{{ asset.purchaseDate }}</span>
          </div>
          <div style="display: flex; justify-content: space-between; margin-top: 0.5rem; padding-top: 0.5rem; border-top: 1px solid var(--panel-border);">
            <span style="color: var(--text-primary); font-weight: 500;">Current Value:</span>
            <span style="color: var(--success-color); font-weight: 600; font-size: 1.1rem;">
              ${{ calculateDepreciation(asset).toFixed(2) }}
            </span>
          </div>
        </div>
      </div>
      
      <div v-if="assets.length === 0" style="grid-column: 1 / -1; text-align: center; padding: 2rem; color: var(--text-secondary);">
        No assets available for valuation.
      </div>
    </div>
  </div>
</template>
