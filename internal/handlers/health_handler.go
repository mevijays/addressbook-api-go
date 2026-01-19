package handlers

import (
	"encoding/json"
	"net/http"
	"runtime"
	"time"
)

// HealthHandler handles health check endpoints
type HealthHandler struct {
	startTime time.Time
}

// NewHealthHandler creates a new HealthHandler
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{
		startTime: time.Now(),
	}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status string `json:"status"`
}

// InfoResponse represents the info endpoint response
type InfoResponse struct {
	App     AppInfo     `json:"app"`
	Runtime RuntimeInfo `json:"runtime"`
}

// AppInfo contains application information
type AppInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version"`
}

// RuntimeInfo contains runtime information
type RuntimeInfo struct {
	GoVersion string `json:"goVersion"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	Uptime    string `json:"uptime"`
}

// Health handles GET /actuator/health
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status: "UP",
	}
	json.NewEncoder(w).Encode(response)
}

// Info handles GET /actuator/info
func (h *HealthHandler) Info(w http.ResponseWriter, r *http.Request) {
	response := InfoResponse{
		App: AppInfo{
			Name:        "go-addressbook-api",
			Description: "User Address Directory API in Go",
			Version:     "1.0.0",
		},
		Runtime: RuntimeInfo{
			GoVersion: runtime.Version(),
			OS:        runtime.GOOS,
			Arch:      runtime.GOARCH,
			Uptime:    time.Since(h.startTime).String(),
		},
	}
	json.NewEncoder(w).Encode(response)
}
