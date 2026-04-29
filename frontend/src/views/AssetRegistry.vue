<script setup>
import { ref, onMounted, computed } from 'vue'
import { api } from '../services/api'

const assets = ref([])
const showAddModal = ref(false)
const searchQuery = ref('')
const form = ref({
  name: '',
  category: '',
  purchaseDate: '',
  purchasePrice: '',
  depreciationMethod: 'Straight-line'
})

onMounted(async () => {
  assets.value = await api.getAssets()
})

const filteredAssets = computed(() => {
  return assets.value.filter(a => 
    a.name.toLowerCase().includes(searchQuery.value.toLowerCase()) || 
    a.category.toLowerCase().includes(searchQuery.value.toLowerCase())
  )
})

const addAsset = async () => {
  const newAsset = await api.createAsset({
    ...form.value,
    purchasePrice: parseFloat(form.value.purchasePrice)
  })
  assets.value.push(newAsset)
  showAddModal.value = false
  form.value = { name: '', category: '', purchaseDate: '', purchasePrice: '', depreciationMethod: 'Straight-line' }
}
</script>

<template>
  <div class="glass-panel">
    <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 2rem;">
      <div>
        <h2>Asset Registry</h2>
        <p>Manage your organization's physical and digital assets.</p>
      </div>
      <button class="btn btn-primary" @click="showAddModal = true">+ Add Asset</button>
    </div>

    <input 
      type="text" 
      v-model="searchQuery" 
      placeholder="Search assets by name or category..." 
      style="max-width: 400px;"
    >

    <div style="overflow-x: auto;">
      <table>
        <thead>
          <tr>
            <th>ID</th>
            <th>Name</th>
            <th>Category</th>
            <th>Purchase Date</th>
            <th>Price</th>
            <th>Status</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="asset in filteredAssets" :key="asset.id">
            <td>#{{ asset.id }}</td>
            <td style="font-weight: 500;">{{ asset.name }}</td>
            <td>{{ asset.category }}</td>
            <td>{{ asset.purchaseDate }}</td>
            <td>${{ asset.purchasePrice }}</td>
            <td>
              <span :class="['badge', `badge-${asset.status.toLowerCase()}`]">
                {{ asset.status }}
              </span>
            </td>
          </tr>
          <tr v-if="filteredAssets.length === 0">
            <td colspan="6" style="text-align: center; padding: 2rem; color: var(--text-secondary);">
              No assets found.
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Add Asset Modal -->
    <div v-if="showAddModal" class="modal-backdrop" @click.self="showAddModal = false">
      <div class="modal-content glass-panel">
        <h3>Add New Asset</h3>
        <form @submit.prevent="addAsset" style="margin-top: 1.5rem;">
          <label>Asset Name</label>
          <input type="text" v-model="form.name" required>
          
          <label>Category</label>
          <select v-model="form.category" required>
            <option value="" disabled>Select Category</option>
            <option>Laptop</option>
            <option>Desktop</option>
            <option>Mobile Device</option>
            <option>Software</option>
            <option>Furniture</option>
          </select>
          
          <label>Purchase Date</label>
          <input type="date" v-model="form.purchaseDate" required>
          
          <label>Purchase Price ($)</label>
          <input type="number" step="0.01" v-model="form.purchasePrice" required>

          <label>Depreciation Method</label>
          <select v-model="form.depreciationMethod">
            <option>Straight-line</option>
            <option>Double-declining</option>
          </select>
          
          <div style="display: flex; gap: 1rem; margin-top: 1.5rem; justify-content: flex-end;">
            <button type="button" class="btn btn-secondary" @click="showAddModal = false">Cancel</button>
            <button type="submit" class="btn btn-primary">Save Asset</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>
