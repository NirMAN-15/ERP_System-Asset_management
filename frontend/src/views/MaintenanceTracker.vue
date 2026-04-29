<script setup>
import { ref, onMounted } from 'vue'
import { api } from '../services/api'

const logs = ref([])
const assets = ref([])
const form = ref({
  assetId: '',
  date: new Date().toISOString().split('T')[0],
  cost: '',
  comments: ''
})

onMounted(async () => {
  const [logsData, assetsData] = await Promise.all([
    api.getMaintenanceLogs(),
    api.getAssets()
  ])
  logs.value = logsData
  assets.value = assetsData
})

const getAssetName = (id) => assets.value.find(a => a.id === id)?.name || `Asset #${id}`

const logMaintenance = async () => {
  const newLog = await api.createMaintenanceLog({
    ...form.value,
    assetId: parseInt(form.value.assetId),
    cost: parseFloat(form.value.cost)
  })
  logs.value.push(newLog)
  form.value = { assetId: '', date: new Date().toISOString().split('T')[0], cost: '', comments: '' }
}
</script>

<template>
  <div class="glass-panel">
    <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 2rem;">
      <div>
        <h2>Maintenance Tracker</h2>
        <p>Log repairs and maintenance activities.</p>
      </div>
    </div>

    <div style="display: grid; grid-template-columns: 300px 1fr; gap: 2rem;">
      <!-- Form -->
      <form @submit.prevent="logMaintenance" style="background: rgba(0,0,0,0.2); padding: 1.5rem; border-radius: 12px; border: 1px solid var(--panel-border);">
        <label>Asset</label>
        <select v-model="form.assetId" required>
          <option value="" disabled>Select Asset</option>
          <option v-for="asset in assets" :key="asset.id" :value="asset.id">
            {{ asset.name }}
          </option>
        </select>

        <label>Maintenance Date</label>
        <input type="date" v-model="form.date" required>

        <label>Cost ($)</label>
        <input type="number" step="0.01" v-model="form.cost" required>

        <label>Comments / Description</label>
        <textarea v-model="form.comments" rows="3" required></textarea>

        <button type="submit" class="btn btn-primary" style="width: 100%; margin-top: 1rem;">Save Log</button>
      </form>

      <!-- Logs Table -->
      <div style="overflow-x: auto;">
        <table>
          <thead>
            <tr>
              <th>ID</th>
              <th>Asset</th>
              <th>Date</th>
              <th>Cost</th>
              <th>Comments</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="log in logs" :key="log.id">
              <td>#{{ log.id }}</td>
              <td style="font-weight: 500;">{{ getAssetName(log.assetId) }}</td>
              <td>{{ log.date }}</td>
              <td style="color: var(--danger-color); font-weight: 500;">${{ log.cost.toFixed(2) }}</td>
              <td style="max-width: 250px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">
                {{ log.comments }}
              </td>
            </tr>
            <tr v-if="logs.length === 0">
              <td colspan="5" style="text-align: center; padding: 2rem; color: var(--text-secondary);">
                No maintenance logs found.
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
