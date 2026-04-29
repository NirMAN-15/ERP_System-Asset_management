# Asset Management System — Testing Plan

## System Overview

```
┌─────────────────────────────────────────────────────────┐
│                     Vue 3 Frontend                       │
│  AssetRegistry | AllocationSystem | MaintenanceTracker │
│              DepreciationEngine                          │
└──────────────────────┬──────────────────────────────────┘
                      │ fetch / API
┌──────────────────────▼──────────────────────────────────┐
│                   Go + Gin Backend                       │
│                                                          │
│  /api/assets        → Asset Registry CRUD               │
│  /api/allocations   → Asset Allocation CRUD             │
│  /api/maintenance   → Maintenance Log CRUD              │
│  /api/hr/employees  → Mock HR module                    │
│  /api/procurement/draft → Mock Procurement (draft asset)│
│  /api/finance/valuation → Mock Finance (valuation)      │
└─────────────────────────────────────────────────────────┘
```

---

## Test Strategy

### 1. Unit Tests
- **Go Handlers** — each handler function tested in isolation with mock gin context
- **Vue Components** — each view tested with stubbed API responses
- **Depreciation Logic** — core calculation logic isolated and tested

### 2. Integration Tests
- **API Workflows** — full HTTP request/response cycles (Go test server)
- **Frontend → Backend** — Vue components hitting real (or test-server) endpoints
- **Cross-Module Flows** — e.g., draft asset from procurement → activate in registry

### 3. End-to-End Tests
- **Full Workflow** — asset registration → allocation → maintenance → depreciation → retirement
- **cURL scripts** simulating real user sequences

---

## Tools

| Layer | Tool |
|---|---|
| Go unit/integration | `go test`, `net/http/httptest` |
| Vue unit/component | Vitest + @vue/test-utils |
| API integration | cURL + `scripts/api_tests.sh` |
| Test report | Markdown table per module |

---

## Test Files

```
AI automation/
├── backend/
│   ├── main_test.go          ← Go unit + integration tests
│   └── main.go
├── frontend/
│   ├── package.json          ← Vitest added
│   ├── vite.config.js        ← Vitest configured
│   └── src/
│       ├── services/
│       │   └── api.test.js   ← API service tests
│       └── views/
│           ├── AssetRegistry.test.js
│           ├── AllocationSystem.test.js
│           ├── MaintenanceTracker.test.js
│           └── DepreciationEngine.test.js
└── scripts/
    └── api_tests.sh         ← cURL E2E test scripts
```

---

## Test Matrix

| Feature | Unit | Integration | E2E | Tool |
|---|---|---|---|---|
| Asset CRUD | ✅ | ✅ | ✅ | go test / Vitest / cURL |
| Asset Search/Filter | ✅ | ✅ | — | Vitest |
| Allocation CRUD | ✅ | ✅ | ✅ | go test / cURL |
| Maintenance CRUD | ✅ | ✅ | ✅ | go test / cURL |
| HR Employees Mock | ✅ | ✅ | — | go test |
| Procurement Draft | ✅ | ✅ | ✅ | go test / cURL |
| Finance Valuation | ✅ | ✅ | — | go test |
| Depreciation Calc | ✅ | ✅ | ✅ | Vitest / cURL |
| Mock → Real Fallback | ✅ | ✅ | — | Vitest |
| Full Asset Lifecycle | — | — | ✅ | cURL |
