<script setup>
import { ref, onMounted } from 'vue'
import { api } from '../services/api'

const allocations = ref([])
const assets = ref([])
const employees = ref([])
const form = ref({
  assetId: '',
  employeeId: '',
  checkoutDate: new Date().toISOString().split('T')[0]
})

onMounted(async () => {
  const [allocData, assetsData, employeesData] = await Promise.all([
    api.getAllocations(),
    api.getAssets(),
    api.getEmployees()
  ])
  allocations.value = allocData
  assets.value = assetsData.filter(a => a.status === 'Active')
  employees.value = employeesData
})

const getAssetName = (id) => assets.value.find(a => a.id === id)?.name || `Asset #${id}`
const getEmployeeName = (id) => employees.value.find(e => e.id === id)?.name || `Employee #${id}`

const allocateAsset = async () => {
  const newAlloc = await api.createAllocation({
    ...form.value,
    assetId: parseInt(form.value.assetId),
    employeeId: parseInt(form.value.employeeId)
  })
  allocations.value.push(newAlloc)
  form.value = { assetId: '', employeeId: '', checkoutDate: new Date().toISOString().split('T')[0] }
}
</script>

<template>
  <div style="display: grid; grid-template-columns: 1fr 2fr; gap: 2rem;">
    <!-- Allocation Form -->
    <div class="glass-panel" style="height: fit-content;">
      <h2>Assign Asset</h2>
      <p style="margin-bottom: 1.5rem;">Check out an asset to an employee.</p>
      
      <form @submit.prevent="allocateAsset">
        <label>Select Asset</label>
        <select v-model="form.assetId" required>
          <option value="" disabled>Choose an asset</option>
          <option v-for="asset in assets" :key="asset.id" :value="asset.id">
            {{ asset.name }} ({{ asset.category }})
          </option>
        </select>
        
        <label>Assign To (Employee)</label>
        <select v-model="form.employeeId" required>
          <option value="" disabled>Choose an employee</option>
          <option v-for="emp in employees" :key="emp.id" :value="emp.id">
            {{ emp.name }} - {{ emp.department }}
          </option>
        </select>
        
        <label>Check-out Date</label>
        <input type="date" v-model="form.checkoutDate" required>
        
        <button type="submit" class="btn btn-primary" style="width: 100%; margin-top: 1rem;">
          Allocate Asset
        </button>
      </form>
    </div>

    <!-- Allocations List -->
    <div class="glass-panel">
      <h2>Current Allocations</h2>
      <div style="overflow-x: auto; margin-top: 1rem;">
        <table>
          <thead>
            <tr>
              <th>ID</th>
              <th>Asset</th>
              <th>Employee</th>
              <th>Checkout Date</th>
              <th>Return Date</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="alloc in allocations" :key="alloc.id">
              <td>#{{ alloc.id }}</td>
              <td style="font-weight: 500;">{{ getAssetName(alloc.assetId) }}</td>
              <td>{{ getEmployeeName(alloc.employeeId) }}</td>
              <td>{{ alloc.checkoutDate }}</td>
              <td>
                <span v-if="alloc.returnDate">{{ alloc.returnDate }}</span>
                <span v-else class="badge badge-active">In Use</span>
              </td>
            </tr>
            <tr v-if="allocations.length === 0">
              <td colspan="5" style="text-align: center; padding: 2rem; color: var(--text-secondary);">
                No active allocations found.
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
