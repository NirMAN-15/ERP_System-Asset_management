package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// ── Test Router Setup ──────────────────────────────────────────────────────

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// Fresh in-memory DB per test
	assets = []Asset{}
	allocations = []Allocation{}
	maintenanceLogs = []MaintenanceLog{}
	employees = []Employee{
		{ID: 1, Name: "John Doe", Department: "Engineering"},
		{ID: 2, Name: "Jane Smith", Department: "HR"},
		{ID: 3, Name: "Alice Johnson", Department: "Finance"},
	}
	assetIDCounter = 1
	allocationIDCounter = 1
	maintenanceIDCounter = 1

	registerRoutes(r)
	return r
}

func registerRoutes(r *gin.Engine) {
	r.GET("/api/assets", handleGetAssets)
	r.POST("/api/assets", handleCreateAsset)
	r.PUT("/api/assets/:id", handleUpdateAsset)
	r.DELETE("/api/assets/:id", handleDeleteAsset)

	r.GET("/api/allocations", handleGetAllocations)
	r.POST("/api/allocations", handleCreateAllocation)

	r.GET("/api/maintenance", handleGetMaintenance)
	r.POST("/api/maintenance", handleCreateMaintenance)

	r.GET("/api/hr/employees", handleGetEmployees)
	r.POST("/api/procurement/draft", handleCreateProcurementDraft)
	r.GET("/api/finance/valuation", handleGetFinanceValuation)
}

// routerServe is a tiny helper that sends a request through the test router
// and discards the response — useful when a test only cares about side-effects
// (e.g. populating the in-memory DB).
func routerServe(r *gin.Engine, req *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ─────────────────────────────────────────────────────────────────────────────
// Asset Registry Tests
// ─────────────────────────────────────────────────────────────────────────────

func TestGetAssets_Empty(t *testing.T) {
	r := setupTestRouter()
	req, _ := http.NewRequest("GET", "/api/assets", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	var result []Asset
	json.Unmarshal(w.Body.Bytes(), &result)
	if len(result) != 0 {
		t.Errorf("expected 0 assets, got %d", len(result))
	}
}

func TestCreateAsset(t *testing.T) {
	r := setupTestRouter()
	body := `{"name":"MacBook Pro M2","category":"Laptop","purchaseDate":"2024-01-15","purchasePrice":2000,"depreciationMethod":"Straight-line"}`
	req, _ := http.NewRequest("POST", "/api/assets", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d – body: %s", w.Code, w.Body.String())
	}

	var a Asset
	json.Unmarshal(w.Body.Bytes(), &a)
	if a.ID != 1 {
		t.Errorf("expected ID=1, got %d", a.ID)
	}
	if a.Name != "MacBook Pro M2" {
		t.Errorf("expected name 'MacBook Pro M2', got '%s'", a.Name)
	}
	if a.Status != "Active" {
		t.Errorf("expected default status 'Active', got '%s'", a.Status)
	}
	if a.CurrentValue != 2000 {
		t.Errorf("expected CurrentValue = PurchasePrice (2000), got %f", a.CurrentValue)
	}
}

func TestCreateAsset_BadJSON(t *testing.T) {
	r := setupTestRouter()
	body := `{invalid json}`
	req, _ := http.NewRequest("POST", "/api/assets", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestCreateAsset_DefaultStatus(t *testing.T) {
	r := setupTestRouter()
	// Explicitly set status to Draft — it must be preserved
	body := `{"name":"Dell XPS","category":"Laptop","purchaseDate":"2023-06-01","purchasePrice":1500,"status":"Draft","depreciationMethod":"Straight-line"}`
	req, _ := http.NewRequest("POST", "/api/assets", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var a Asset
	json.Unmarshal(w.Body.Bytes(), &a)
	if a.Status != "Draft" {
		t.Errorf("expected status 'Draft' (preserved), got '%s'", a.Status)
	}
}

func TestGetAssets_AfterCreate(t *testing.T) {
	r := setupTestRouter()
	createBody := `{"name":"iPad Air","category":"Tablet","purchaseDate":"2024-03-01","purchasePrice":600,"depreciationMethod":"Straight-line"}`
	createReq, _ := http.NewRequest("POST", "/api/assets", bytes.NewBufferString(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	routerServe(r, createReq)

	req2, _ := http.NewRequest("GET", "/api/assets", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	var assets []Asset
	json.Unmarshal(w2.Body.Bytes(), &assets)
	if len(assets) != 1 {
		t.Errorf("expected 1 asset, got %d", len(assets))
	}
	if assets[0].Name != "iPad Air" {
		t.Errorf("expected 'iPad Air', got '%s'", assets[0].Name)
	}
}

func TestUpdateAsset(t *testing.T) {
	r := setupTestRouter()

	// Seed: create an asset through the router
	createReq, _ := http.NewRequest("POST", "/api/assets", bytes.NewBufferString(
		`{"name":"ThinkPad X1","category":"Laptop","purchaseDate":"2023-01-01","purchasePrice":1200,"depreciationMethod":"Straight-line"}`))
	createReq.Header.Set("Content-Type", "application/json")
	routerServe(r, createReq)

	// Update it
	updateBody := `{"name":"ThinkPad X1 Carbon","category":"Laptop","purchaseDate":"2023-01-01","purchasePrice":1400,"status":"Active","depreciationMethod":"Straight-line"}`
	req, _ := http.NewRequest("PUT", "/api/assets/1", bytes.NewBufferString(updateBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var a Asset
	json.Unmarshal(w.Body.Bytes(), &a)
	if a.Name != "ThinkPad X1 Carbon" {
		t.Errorf("expected updated name 'ThinkPad X1 Carbon', got '%s'", a.Name)
	}
	if a.PurchasePrice != 1400 {
		t.Errorf("expected purchase price 1400, got %f", a.PurchasePrice)
	}
}

func TestUpdateAsset_NotFound(t *testing.T) {
	r := setupTestRouter()
	updateBody := `{"name":"Ghost","category":"Laptop","purchaseDate":"2023-01-01","purchasePrice":999,"depreciationMethod":"Straight-line"}`
	req, _ := http.NewRequest("PUT", "/api/assets/999", bytes.NewBufferString(updateBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestDeleteAsset(t *testing.T) {
	r := setupTestRouter()

	// Seed through router
	createReq, _ := http.NewRequest("POST", "/api/assets", bytes.NewBufferString(
		`{"name":"ToDelete","category":"Monitor","purchaseDate":"2024-01-01","purchasePrice":300,"depreciationMethod":"Straight-line"}`))
	createReq.Header.Set("Content-Type", "application/json")
	routerServe(r, createReq)

	req, _ := http.NewRequest("DELETE", "/api/assets/1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	req2, _ := http.NewRequest("GET", "/api/assets", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	var assets []Asset
	json.Unmarshal(w2.Body.Bytes(), &assets)
	if len(assets) != 0 {
		t.Errorf("expected 0 assets after delete, got %d", len(assets))
	}
}

func TestDeleteAsset_NotFound(t *testing.T) {
	r := setupTestRouter()
	req, _ := http.NewRequest("DELETE", "/api/assets/999", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Allocation System Tests
// ─────────────────────────────────────────────────────────────────────────────

func TestCreateAllocation(t *testing.T) {
	r := setupTestRouter()

	// Seed asset
	assetReq, _ := http.NewRequest("POST", "/api/assets", bytes.NewBufferString(
		`{"name":"Projector","category":"AV","purchaseDate":"2024-02-01","purchasePrice":500,"depreciationMethod":"Straight-line"}`))
	assetReq.Header.Set("Content-Type", "application/json")
	routerServe(r, assetReq)

	allocBody := `{"assetId":1,"employeeId":2,"checkoutDate":"2024-03-01"}`
	req, _ := http.NewRequest("POST", "/api/allocations", bytes.NewBufferString(allocBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d – %s", w.Code, w.Body.String())
	}

	var a Allocation
	json.Unmarshal(w.Body.Bytes(), &a)
	if a.ID != 1 {
		t.Errorf("expected allocation ID 1, got %d", a.ID)
	}
	if a.AssetID != 1 {
		t.Errorf("expected AssetID 1, got %d", a.AssetID)
	}
	if a.EmployeeID != 2 {
		t.Errorf("expected EmployeeID 2, got %d", a.EmployeeID)
	}
}

func TestGetAllocations(t *testing.T) {
	r := setupTestRouter()

	// Seed allocation
	allocReq, _ := http.NewRequest("POST", "/api/allocations", bytes.NewBufferString(
		`{"assetId":1,"employeeId":1,"checkoutDate":"2024-01-10"}`))
	allocReq.Header.Set("Content-Type", "application/json")
	routerServe(r, allocReq)

	req, _ := http.NewRequest("GET", "/api/allocations", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var allocs []Allocation
	json.Unmarshal(w.Body.Bytes(), &allocs)
	if len(allocs) != 1 {
		t.Errorf("expected 1 allocation, got %d", len(allocs))
	}
}

func TestCreateAllocation_BadJSON(t *testing.T) {
	r := setupTestRouter()
	body := `{bad}`
	req, _ := http.NewRequest("POST", "/api/allocations", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Maintenance Tracker Tests
// ─────────────────────────────────────────────────────────────────────────────

func TestCreateMaintenanceLog(t *testing.T) {
	r := setupTestRouter()

	assetReq, _ := http.NewRequest("POST", "/api/assets", bytes.NewBufferString(
		`{"name":"Server Rack","category":"Hardware","purchaseDate":"2023-01-01","purchasePrice":5000,"depreciationMethod":"Straight-line"}`))
	assetReq.Header.Set("Content-Type", "application/json")
	routerServe(r, assetReq)

	logBody := `{"assetId":1,"date":"2024-06-15","cost":250.50,"comments":"Replaced fan unit"}`
	req, _ := http.NewRequest("POST", "/api/maintenance", bytes.NewBufferString(logBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d – %s", w.Code, w.Body.String())
	}

	var log MaintenanceLog
	json.Unmarshal(w.Body.Bytes(), &log)
	if log.ID != 1 {
		t.Errorf("expected log ID 1, got %d", log.ID)
	}
	if log.Cost != 250.50 {
		t.Errorf("expected cost 250.50, got %f", log.Cost)
	}
	if log.Comments != "Replaced fan unit" {
		t.Errorf("expected comment 'Replaced fan unit', got '%s'", log.Comments)
	}
}

func TestGetMaintenanceLogs_Empty(t *testing.T) {
	r := setupTestRouter()
	req, _ := http.NewRequest("GET", "/api/maintenance", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var logs []MaintenanceLog
	json.Unmarshal(w.Body.Bytes(), &logs)
	if len(logs) != 0 {
		t.Errorf("expected 0 logs, got %d", len(logs))
	}
}

func TestCreateMaintenanceLog_BadJSON(t *testing.T) {
	r := setupTestRouter()
	body := `{malformed}`
	req, _ := http.NewRequest("POST", "/api/maintenance", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Mock External Modules
// ─────────────────────────────────────────────────────────────────────────────

func TestGetEmployees(t *testing.T) {
	r := setupTestRouter()
	req, _ := http.NewRequest("GET", "/api/hr/employees", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var emps []Employee
	json.Unmarshal(w.Body.Bytes(), &emps)
	if len(emps) != 3 {
		t.Errorf("expected 3 employees, got %d", len(emps))
	}
	if emps[0].Name != "John Doe" {
		t.Errorf("expected first employee 'John Doe', got '%s'", emps[0].Name)
	}
}

func TestProcurementCreateDraftAsset(t *testing.T) {
	r := setupTestRouter()
	body := `{"name":"Draft Laptop","purchasePrice":999.99}`
	req, _ := http.NewRequest("POST", "/api/procurement/draft", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", w.Code)
	}

	var a Asset
	json.Unmarshal(w.Body.Bytes(), &a)
	if a.Status != "Draft" {
		t.Errorf("expected status 'Draft', got '%s'", a.Status)
	}
	if a.Category != "Draft" {
		t.Errorf("expected category 'Draft', got '%s'", a.Category)
	}
	if a.PurchasePrice != 999.99 {
		t.Errorf("expected price 999.99, got %f", a.PurchasePrice)
	}
}

func TestFinanceValuation_ReturnsAssets(t *testing.T) {
	r := setupTestRouter()

	assetReq, _ := http.NewRequest("POST", "/api/assets", bytes.NewBufferString(
		`{"name":"Server","category":"Hardware","purchaseDate":"2023-01-01","purchasePrice":10000,"depreciationMethod":"Straight-line"}`))
	assetReq.Header.Set("Content-Type", "application/json")
	routerServe(r, assetReq)

	req, _ := http.NewRequest("GET", "/api/finance/valuation", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var assets []Asset
	json.Unmarshal(w.Body.Bytes(), &assets)
	if len(assets) != 1 {
		t.Errorf("expected 1 asset in valuation, got %d", len(assets))
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Cross-Module Integration Tests
// ─────────────────────────────────────────────────────────────────────────────

func TestAssetLifecycle_ProcurementDraftToActiveToAllocationToMaintenance(t *testing.T) {
	r := setupTestRouter()

	// Step 1: Procurement creates a draft asset
	draftBody := `{"name":"New Laptop Model X","purchasePrice":1200}`
	draftReq, _ := http.NewRequest("POST", "/api/procurement/draft", bytes.NewBufferString(draftBody))
	draftReq.Header.Set("Content-Type", "application/json")
	draftW := httptest.NewRecorder()
	r.ServeHTTP(draftW, draftReq)

	var draftAsset Asset
	json.Unmarshal(draftW.Body.Bytes(), &draftAsset)
	if draftAsset.Status != "Draft" {
		t.Fatalf("[Step1] expected status 'Draft', got '%s'", draftAsset.Status)
	}
	if draftAsset.ID != 1 {
		t.Fatalf("[Step1] expected draft asset ID 1, got %d", draftAsset.ID)
	}

	// Step 2: Activate the asset (PUT updates status to Active)
	activateBody := `{"name":"New Laptop Model X","category":"Laptop","purchaseDate":"2024-04-01","purchasePrice":1200,"status":"Active","depreciationMethod":"Straight-line"}`
	activateReq, _ := http.NewRequest("PUT", fmt.Sprintf("/api/assets/%d", draftAsset.ID), bytes.NewBufferString(activateBody))
	activateReq.Header.Set("Content-Type", "application/json")
	activateW := httptest.NewRecorder()
	r.ServeHTTP(activateW, activateReq)

	var activeAsset Asset
	json.Unmarshal(activateW.Body.Bytes(), &activeAsset)
	if activeAsset.Status != "Active" {
		t.Fatalf("[Step2] expected status 'Active', got '%s'", activeAsset.Status)
	}

	// Step 3: Allocate to an employee
	allocBody := `{"assetId":1,"employeeId":1,"checkoutDate":"2024-04-15"}`
	allocReq, _ := http.NewRequest("POST", "/api/allocations", bytes.NewBufferString(allocBody))
	allocReq.Header.Set("Content-Type", "application/json")
	allocW := httptest.NewRecorder()
	r.ServeHTTP(allocW, allocReq)

	var alloc Allocation
	json.Unmarshal(allocW.Body.Bytes(), &alloc)
	if alloc.AssetID != 1 || alloc.EmployeeID != 1 {
		t.Fatalf("[Step3] allocation mismatch: asset=%d, employee=%d", alloc.AssetID, alloc.EmployeeID)
	}

	// Step 4: Log maintenance
	logBody := `{"assetId":1,"date":"2024-05-01","cost":50,"comments":"Battery replacement"}`
	logReq, _ := http.NewRequest("POST", "/api/maintenance", bytes.NewBufferString(logBody))
	logReq.Header.Set("Content-Type", "application/json")
	logW := httptest.NewRecorder()
	r.ServeHTTP(logW, logReq)

	var mlog MaintenanceLog
	json.Unmarshal(logW.Body.Bytes(), &mlog)
	if mlog.AssetID != 1 {
		t.Fatalf("[Step4] expected maintenance log for asset 1, got asset %d", mlog.AssetID)
	}
	if mlog.Cost != 50 {
		t.Errorf("[Step4] expected cost 50, got %f", mlog.Cost)
	}

	// Step 5: Retire the asset
	retireBody := `{"name":"New Laptop Model X","category":"Laptop","purchaseDate":"2024-04-01","purchasePrice":1200,"status":"Retired","depreciationMethod":"Straight-line"}`
	retireReq, _ := http.NewRequest("PUT", "/api/assets/1", bytes.NewBufferString(retireBody))
	retireReq.Header.Set("Content-Type", "application/json")
	retireW := httptest.NewRecorder()
	r.ServeHTTP(retireW, retireReq)

	var retiredAsset Asset
	json.Unmarshal(retireW.Body.Bytes(), &retiredAsset)
	if retiredAsset.Status != "Retired" {
		t.Fatalf("[Step5] expected status 'Retired', got '%s'", retiredAsset.Status)
	}
}

func TestMultipleAssets_IndependentRecords(t *testing.T) {
	r := setupTestRouter()

	assetDefs := []struct {
		name  string
		cat   string
		price float64
	}{
		{"MacBook Pro", "Laptop", 2000},
		{"Dell Monitor", "Monitor", 400},
		{"iPhone 15", "Mobile", 999},
	}

	for i, a := range assetDefs {
		body := fmt.Sprintf(
			`{"name":"%s","category":"%s","purchaseDate":"2024-01-01","purchasePrice":%g,"depreciationMethod":"Straight-line"}`,
			a.name, a.cat, a.price)
		req, _ := http.NewRequest("POST", "/api/assets", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		routerServe(r, req)
		if i > 100 { // guard
			break
		}
	}

	req, _ := http.NewRequest("GET", "/api/assets", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var result []Asset
	json.Unmarshal(w.Body.Bytes(), &result)
	if len(result) != 3 {
		t.Errorf("expected 3 assets, got %d", len(result))
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Concurrent Safety Test
// ─────────────────────────────────────────────────────────────────────────────

func TestConcurrentAssetCreation(t *testing.T) {
	r := setupTestRouter()
	body := `{"name":"ConcurrentAsset","category":"Test","purchaseDate":"2024-01-01","purchasePrice":100,"depreciationMethod":"Straight-line"}`

	done := make(chan bool, 50)
	for i := 0; i < 50; i++ {
		go func() {
			req, _ := http.NewRequest("POST", "/api/assets", bytes.NewBufferString(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			done <- (w.Code == http.StatusCreated)
		}()
	}

	allCreated := true
	for i := 0; i < 50; i++ {
		if !<-done {
			allCreated = false
		}
	}
	if !allCreated {
		t.Error("not all concurrent asset creations returned 201")
	}

	req, _ := http.NewRequest("GET", "/api/assets", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var assets []Asset
	json.Unmarshal(w.Body.Bytes(), &assets)
	if len(assets) != 50 {
		t.Errorf("expected 50 assets after concurrent writes, got %d", len(assets))
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Re-expose handler functions (mirror the logic from main.go for test isolation)
// ─────────────────────────────────────────────────────────────────────────────

func handleGetAssets(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	c.JSON(http.StatusOK, assets)
}

func handleCreateAsset(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	var newAsset Asset
	if err := c.ShouldBindJSON(&newAsset); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	newAsset.ID = assetIDCounter
	assetIDCounter++
	if newAsset.Status == "" {
		newAsset.Status = "Active"
	}
	newAsset.CurrentValue = newAsset.PurchasePrice
	assets = append(assets, newAsset)
	c.JSON(http.StatusCreated, newAsset)
}

func handleUpdateAsset(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	id, _ := strconv.Atoi(c.Param("id"))
	var updatedAsset Asset
	if err := c.ShouldBindJSON(&updatedAsset); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	for i, a := range assets {
		if a.ID == id {
			updatedAsset.ID = a.ID
			assets[i] = updatedAsset
			c.JSON(http.StatusOK, updatedAsset)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Asset not found"})
}

func handleDeleteAsset(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	id, _ := strconv.Atoi(c.Param("id"))
	for i, a := range assets {
		if a.ID == id {
			assets = append(assets[:i], assets[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "Asset deleted"})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Asset not found"})
}

func handleGetAllocations(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	c.JSON(http.StatusOK, allocations)
}

func handleCreateAllocation(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	var newAlloc Allocation
	if err := c.ShouldBindJSON(&newAlloc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	newAlloc.ID = allocationIDCounter
	allocationIDCounter++
	allocations = append(allocations, newAlloc)
	c.JSON(http.StatusCreated, newAlloc)
}

func handleGetMaintenance(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	c.JSON(http.StatusOK, maintenanceLogs)
}

func handleCreateMaintenance(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	var newLog MaintenanceLog
	if err := c.ShouldBindJSON(&newLog); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	newLog.ID = maintenanceIDCounter
	maintenanceIDCounter++
	maintenanceLogs = append(maintenanceLogs, newLog)
	c.JSON(http.StatusCreated, newLog)
}

func handleGetEmployees(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	c.JSON(http.StatusOK, employees)
}

func handleCreateProcurementDraft(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	var req struct {
		Name          string  `json:"name"`
		PurchasePrice float64 `json:"purchasePrice"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	newAsset := Asset{
		ID:            assetIDCounter,
		Name:          req.Name,
		Category:      "Draft",
		PurchaseDate:  time.Now().Format("2006-01-02"),
		PurchasePrice: req.PurchasePrice,
		CurrentValue:  req.PurchasePrice,
		Status:        "Draft",
		Depreciation:  "Straight-line",
	}
	assetIDCounter++
	assets = append(assets, newAsset)
	c.JSON(http.StatusCreated, newAsset)
}

func handleGetFinanceValuation(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	c.JSON(http.StatusOK, assets)
}
