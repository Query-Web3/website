package health

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"

	"gorm.io/gorm"
)

// HealthStatus represents the health status of a component
type HealthStatus struct {
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Details   map[string]string `json:"details,omitempty"`
}

// HealthChecker interface defines health checking operations
type HealthChecker interface {
	Check(ctx context.Context) HealthStatus
	Name() string
}

// DatabaseHealthChecker checks database health
type DatabaseHealthChecker struct {
	db *gorm.DB
}

// NewDatabaseHealthChecker creates a new database health checker
func NewDatabaseHealthChecker(db *gorm.DB) *DatabaseHealthChecker {
	return &DatabaseHealthChecker{db: db}
}

// Check performs database health check
func (d *DatabaseHealthChecker) Check(ctx context.Context) HealthStatus {
	status := HealthStatus{
		Status:    "healthy",
		Timestamp: time.Now(),
		Details:   make(map[string]string),
	}

	// Get underlying sql.DB
	sqlDB, err := d.db.DB()
	if err != nil {
		status.Status = "unhealthy"
		status.Details["error"] = fmt.Sprintf("Failed to get database instance: %v", err)
		return status
	}

	// Check connection pool stats
	stats := sqlDB.Stats()
	status.Details["open_connections"] = fmt.Sprintf("%d", stats.OpenConnections)
	status.Details["in_use"] = fmt.Sprintf("%d", stats.InUse)
	status.Details["idle"] = fmt.Sprintf("%d", stats.Idle)
	status.Details["max_open_connections"] = fmt.Sprintf("%d", stats.MaxOpenConnections)

	// Test connection with timeout
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		status.Status = "unhealthy"
		status.Details["error"] = fmt.Sprintf("Database ping failed: %v", err)
		return status
	}

	return status
}

// Name returns the checker name
func (d *DatabaseHealthChecker) Name() string {
	return "database"
}

// MemoryHealthChecker checks memory usage
type MemoryHealthChecker struct {
	maxMemoryUsage uint64 // in bytes
}

// NewMemoryHealthChecker creates a new memory health checker
func NewMemoryHealthChecker(maxMemoryUsage uint64) *MemoryHealthChecker {
	return &MemoryHealthChecker{maxMemoryUsage: maxMemoryUsage}
}

// Check performs memory health check
func (m *MemoryHealthChecker) Check(ctx context.Context) HealthStatus {
	status := HealthStatus{
		Status:    "healthy",
		Timestamp: time.Now(),
		Details:   make(map[string]string),
	}

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	// Convert to MB for readability
	allocMB := float64(memStats.Alloc) / 1024 / 1024
	sysMB := float64(memStats.Sys) / 1024 / 1024
	heapAllocMB := float64(memStats.HeapAlloc) / 1024 / 1024
	heapSysMB := float64(memStats.HeapSys) / 1024 / 1024

	status.Details["alloc_mb"] = fmt.Sprintf("%.2f", allocMB)
	status.Details["sys_mb"] = fmt.Sprintf("%.2f", sysMB)
	status.Details["heap_alloc_mb"] = fmt.Sprintf("%.2f", heapAllocMB)
	status.Details["heap_sys_mb"] = fmt.Sprintf("%.2f", heapSysMB)
	status.Details["goroutines"] = fmt.Sprintf("%d", runtime.NumGoroutine())

	// Check if memory usage exceeds threshold
	if m.maxMemoryUsage > 0 && memStats.Alloc > m.maxMemoryUsage {
		status.Status = "warning"
		status.Details["warning"] = "Memory usage approaching limit"
	}

	return status
}

// Name returns the checker name
func (m *MemoryHealthChecker) Name() string {
	return "memory"
}

// SystemHealthChecker checks system-level health
type SystemHealthChecker struct{}

// NewSystemHealthChecker creates a new system health checker
func NewSystemHealthChecker() *SystemHealthChecker {
	return &SystemHealthChecker{}
}

// Check performs system health check
func (s *SystemHealthChecker) Check(ctx context.Context) HealthStatus {
	status := HealthStatus{
		Status:    "healthy",
		Timestamp: time.Now(),
		Details:   make(map[string]string),
	}

	// Get number of CPUs
	status.Details["cpu_cores"] = fmt.Sprintf("%d", runtime.NumCPU())

	// Get Go version
	status.Details["go_version"] = runtime.Version()

	// Get number of goroutines
	status.Details["goroutines"] = fmt.Sprintf("%d", runtime.NumGoroutine())

	// Get GC stats
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	status.Details["gc_count"] = fmt.Sprintf("%d", memStats.NumGC)
	status.Details["last_gc"] = fmt.Sprintf("%d", memStats.LastGC)

	return status
}

// Name returns the checker name
func (s *SystemHealthChecker) Name() string {
	return "system"
}

// HealthMonitor manages multiple health checkers
type HealthMonitor struct {
	checkers []HealthChecker
	mu       sync.RWMutex
}

// NewHealthMonitor creates a new health monitor
func NewHealthMonitor() *HealthMonitor {
	return &HealthMonitor{
		checkers: make([]HealthChecker, 0),
	}
}

// RegisterChecker registers a new health checker
func (h *HealthMonitor) RegisterChecker(checker HealthChecker) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.checkers = append(h.checkers, checker)
}

// CheckAll performs all health checks
func (h *HealthMonitor) CheckAll(ctx context.Context) map[string]HealthStatus {
	h.mu.RLock()
	defer h.mu.RUnlock()

	results := make(map[string]HealthStatus)
	for _, checker := range h.checkers {
		results[checker.Name()] = checker.Check(ctx)
	}

	return results
}

// OverallStatus returns the overall health status
func (h *HealthMonitor) OverallStatus(ctx context.Context) HealthStatus {
	results := h.CheckAll(ctx)

	overallStatus := "healthy"
	details := make(map[string]string)

	for name, status := range results {
		if status.Status == "unhealthy" {
			overallStatus = "unhealthy"
		} else if status.Status == "warning" && overallStatus == "healthy" {
			overallStatus = "warning"
		}

		// Include component status in details
		details[name] = status.Status
	}

	return HealthStatus{
		Status:    overallStatus,
		Timestamp: time.Now(),
		Details:   details,
	}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string                  `json:"status"`
	Timestamp time.Time               `json:"timestamp"`
	Version   string                  `json:"version"`
	Uptime    string                  `json:"uptime"`
	Checks    map[string]HealthStatus `json:"checks,omitempty"`
}

// HealthHandler handles health check requests
type HealthHandler struct {
	monitor   *HealthMonitor
	startTime time.Time
	version   string
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(monitor *HealthMonitor, version string) *HealthHandler {
	return &HealthHandler{
		monitor:   monitor,
		startTime: time.Now(),
		version:   version,
	}
}

// GetHealth returns comprehensive health status
func (h *HealthHandler) GetHealth(ctx context.Context) HealthResponse {
	checks := h.monitor.CheckAll(ctx)
	overallStatus := h.monitor.OverallStatus(ctx)

	uptime := time.Since(h.startTime).String()

	return HealthResponse{
		Status:    overallStatus.Status,
		Timestamp: time.Now(),
		Version:   h.version,
		Uptime:    uptime,
		Checks:    checks,
	}
}

// GetReadiness returns readiness status (for load balancers)
func (h *HealthHandler) GetReadiness(ctx context.Context) HealthResponse {
	overallStatus := h.monitor.OverallStatus(ctx)
	uptime := time.Since(h.startTime).String()

	return HealthResponse{
		Status:    overallStatus.Status,
		Timestamp: time.Now(),
		Version:   h.version,
		Uptime:    uptime,
	}
}

// GetLiveness returns liveness status (for Kubernetes)
func (h *HealthHandler) GetLiveness(ctx context.Context) HealthResponse {
	overallStatus := h.monitor.OverallStatus(ctx)
	uptime := time.Since(h.startTime).String()

	return HealthResponse{
		Status:    overallStatus.Status,
		Timestamp: time.Now(),
		Version:   h.version,
		Uptime:    uptime,
	}
}
