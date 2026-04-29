const API_URL = 'http://localhost:8080/api';

// Mock data fallbacks for UI demonstration if backend is down
let mockAssets = [
  { id: 1, name: 'MacBook Pro M2', category: 'Laptop', purchaseDate: '2023-01-15', purchasePrice: 2000, currentValue: 1800, status: 'Active', depreciationMethod: 'Straight-line' },
  { id: 2, name: 'Dell XPS 15', category: 'Laptop', purchaseDate: '2022-06-10', purchasePrice: 1500, currentValue: 1100, status: 'Maintenance', depreciationMethod: 'Double-declining' }
];

let mockAllocations = [
  { id: 1, assetId: 1, employeeId: 1, checkoutDate: '2023-02-01', returnDate: '' }
];

let mockMaintenance = [];

export const api = {
  async getAssets() {
    try {
      const res = await fetch(`${API_URL}/assets`);
      if (!res.ok) throw new Error('Network response was not ok');
      return await res.json();
    } catch (error) {
      console.warn('Backend unavailable, using mock assets');
      return [...mockAssets];
    }
  },
  
  async createAsset(asset) {
    try {
      const res = await fetch(`${API_URL}/assets`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(asset)
      });
      if (!res.ok) throw new Error('Network response was not ok');
      return await res.json();
    } catch (error) {
      const newAsset = { ...asset, id: Date.now(), status: asset.status || 'Active', currentValue: asset.purchasePrice };
      mockAssets.push(newAsset);
      return newAsset;
    }
  },

  async getEmployees() {
    try {
      const res = await fetch(`${API_URL}/hr/employees`);
      if (!res.ok) throw new Error('Network response was not ok');
      return await res.json();
    } catch (error) {
      return [
        { id: 1, name: 'John Doe', department: 'Engineering' },
        { id: 2, name: 'Jane Smith', department: 'HR' }
      ];
    }
  },

  async getAllocations() {
    try {
      const res = await fetch(`${API_URL}/allocations`);
      if (!res.ok) throw new Error('Network response was not ok');
      return await res.json();
    } catch (error) {
      return [...mockAllocations];
    }
  },

  async createAllocation(alloc) {
    try {
      const res = await fetch(`${API_URL}/allocations`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(alloc)
      });
      if (!res.ok) throw new Error('Network response was not ok');
      return await res.json();
    } catch (error) {
      const newAlloc = { ...alloc, id: Date.now() };
      mockAllocations.push(newAlloc);
      return newAlloc;
    }
  },

  async getMaintenanceLogs() {
    try {
      const res = await fetch(`${API_URL}/maintenance`);
      if (!res.ok) throw new Error('Network response was not ok');
      return await res.json();
    } catch (error) {
      return [...mockMaintenance];
    }
  },

  async createMaintenanceLog(log) {
    try {
      const res = await fetch(`${API_URL}/maintenance`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(log)
      });
      if (!res.ok) throw new Error('Network response was not ok');
      return await res.json();
    } catch (error) {
      const newLog = { ...log, id: Date.now() };
      mockMaintenance.push(newLog);
      return newLog;
    }
  }
};
