package main

import (
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// Models
type Asset struct {
	ID             int       `json:"id"`
	Name           string    `json:"name"`
	Category       string    `json:"category"`
	PurchaseDate   string    `json:"purchaseDate"`
	PurchasePrice  float64   `json:"purchasePrice"`
	CurrentValue   float64   `json:"currentValue"`
	Status         string    `json:"status"` // Active, Maintenance, Retired, Draft
	Depreciation   string    `json:"depreciationMethod"`
}

type Employee struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Department string `json:"department"`
}

type Allocation struct {
	ID           int    `json:"id"`
	AssetID      int    `json:"assetId"`
	EmployeeID   int    `json:"employeeId"`
	CheckoutDate string `json:"checkoutDate"`
	ReturnDate   string `json:"returnDate"`
}

type MaintenanceLog struct {
	ID          int     `json:"id"`
	AssetID     int     `json:"assetId"`
	Date        string  `json:"date"`
	Cost        float64 `json:"cost"`
	Comments    string  `json:"comments"`
}

// In-memory Database
var (
	assets          = []Asset{}
	allocations     = []Allocation{}
	maintenanceLogs = []MaintenanceLog{}
	employees       = []Employee{
		{ID: 1, Name: "John Doe", Department: "Engineering"},
		{ID: 2, Name: "Jane Smith", Department: "HR"},
		{ID: 3, Name: "Alice Johnson", Department: "Finance"},
	}

	assetIDCounter       = 1
	allocationIDCounter  = 1
	maintenanceIDCounter = 1

	mu sync.Mutex
)

func main() {
	r := gin.Default()

	// CORS Configuration
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// --- Asset Registry API ---
	r.GET("/api/assets", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		c.JSON(http.StatusOK, assets)
	})

	r.POST("/api/assets", func(c *gin.Context) {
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
		newAsset.CurrentValue = newAsset.PurchasePrice // Initially
		assets = append(assets, newAsset)
		c.JSON(http.StatusCreated, newAsset)
	})

	r.PUT("/api/assets/:id", func(c *gin.Context) {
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
	})

	r.DELETE("/api/assets/:id", func(c *gin.Context) {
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
	})

	// --- Allocation System API ---
	r.GET("/api/allocations", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		c.JSON(http.StatusOK, allocations)
	})

	r.POST("/api/allocations", func(c *gin.Context) {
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
	})

	// --- Maintenance Tracker API ---
	r.GET("/api/maintenance", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		c.JSON(http.StatusOK, maintenanceLogs)
	})

	r.POST("/api/maintenance", func(c *gin.Context) {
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
	})

	// --- Mock Integrations ---
	
	// HR Module Mock
	r.GET("/api/hr/employees", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		c.JSON(http.StatusOK, employees)
	})

	// Procurement Module Mock (Creates a draft asset)
	r.POST("/api/procurement/draft", func(c *gin.Context) {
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
	})

	// Finance Module Mock (Depreciation calculation)
	r.GET("/api/finance/valuation", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		// Simple valuation logic for demonstration
		c.JSON(http.StatusOK, assets)
	})

	log.Println("Server starting on :8080")
	r.Run(":8080")
}
