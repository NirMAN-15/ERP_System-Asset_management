import { createRouter, createWebHistory } from 'vue-router'
import AssetRegistry from '../views/AssetRegistry.vue'
import AllocationSystem from '../views/AllocationSystem.vue'
import MaintenanceTracker from '../views/MaintenanceTracker.vue'
import DepreciationEngine from '../views/DepreciationEngine.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      redirect: '/registry'
    },
    {
      path: '/registry',
      name: 'registry',
      component: AssetRegistry
    },
    {
      path: '/allocation',
      name: 'allocation',
      component: AllocationSystem
    },
    {
      path: '/maintenance',
      name: 'maintenance',
      component: MaintenanceTracker
    },
    {
      path: '/depreciation',
      name: 'depreciation',
      component: DepreciationEngine
    }
  ]
})

export default router
