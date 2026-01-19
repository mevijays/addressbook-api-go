package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vijay/go-addressbook-api/internal/handlers"
	"github.com/vijay/go-addressbook-api/internal/middleware"
	"github.com/vijay/go-addressbook-api/internal/models"
	"github.com/vijay/go-addressbook-api/internal/repository"
	"github.com/vijay/go-addressbook-api/internal/service"
)

func setupIntegrationServer() (*httptest.Server, *repository.InMemoryAddressRepository) {
	repo := repository.NewInMemoryAddressRepository()
	svc := service.NewAddressService(repo)
	addressHandler := handlers.NewAddressHandler(svc)
	healthHandler := handlers.NewHealthHandler()

	router := mux.NewRouter()

	// Health check endpoints
	router.HandleFunc("/actuator/health", healthHandler.Health).Methods("GET")
	router.HandleFunc("/actuator/info", healthHandler.Info).Methods("GET")

	// Address API endpoints
	api := router.PathPrefix("/api/addresses").Subrouter()
	api.HandleFunc("/search", addressHandler.Search).Methods("GET")
	api.HandleFunc("/search/name", addressHandler.SearchByName).Methods("GET")
	api.HandleFunc("/search/city", addressHandler.SearchByCity).Methods("GET")
	api.HandleFunc("", addressHandler.Create).Methods("POST")
	api.HandleFunc("", addressHandler.GetAll).Methods("GET")
	api.HandleFunc("/{id:[0-9]+}", addressHandler.GetByID).Methods("GET")
	api.HandleFunc("/{id:[0-9]+}", addressHandler.Update).Methods("PUT")
	api.HandleFunc("/{id:[0-9]+}", addressHandler.Delete).Methods("DELETE")

	handler := middleware.ContentType(middleware.CORS(router))
	server := httptest.NewServer(handler)

	return server, repo
}

func TestIntegration_HealthCheck(t *testing.T) {
	server, _ := setupIntegrationServer()
	defer server.Close()

	resp, err := http.Get(server.URL + "/actuator/health")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result handlers.HealthResponse
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "UP", result.Status)
}

func TestIntegration_Info(t *testing.T) {
	server, _ := setupIntegrationServer()
	defer server.Close()

	resp, err := http.Get(server.URL + "/actuator/info")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result handlers.InfoResponse
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "go-addressbook-api", result.App.Name)
}

func TestIntegration_CreateAddress(t *testing.T) {
	server, _ := setupIntegrationServer()
	defer server.Close()

	reqBody := models.AddressRequest{
		Name:    "Integration Test User",
		Phone:   "9876543210",
		Email:   "integration@test.com",
		Street:  "456 Test Ave",
		City:    "San Francisco",
		State:   "CA",
		ZipCode: "94102",
		Country: "USA",
	}
	body, _ := json.Marshal(reqBody)

	resp, err := http.Post(server.URL+"/api/addresses", "application/json", bytes.NewBuffer(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var result models.Address
	json.NewDecoder(resp.Body).Decode(&result)
	assert.NotZero(t, result.ID)
	assert.Equal(t, "Integration Test User", result.Name)
	assert.NotZero(t, result.CreatedAt)
}

func TestIntegration_GetAllAddresses(t *testing.T) {
	server, repo := setupIntegrationServer()
	defer server.Close()

	// Create test data directly in repo
	repo.Create(&models.Address{Name: "User 1", Email: "user1@test.com"})
	repo.Create(&models.Address{Name: "User 2", Email: "user2@test.com"})

	resp, err := http.Get(server.URL + "/api/addresses")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result []models.Address
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Len(t, result, 2)
}

func TestIntegration_GetAddressById(t *testing.T) {
	server, repo := setupIntegrationServer()
	defer server.Close()

	created, _ := repo.Create(&models.Address{
		Name:  "Find Me User",
		Email: "findme@test.com",
		City:  "Boston",
	})

	resp, err := http.Get(server.URL + "/api/addresses/1")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result models.Address
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, created.ID, result.ID)
	assert.Equal(t, "Find Me User", result.Name)
}

func TestIntegration_UpdateAddress(t *testing.T) {
	server, repo := setupIntegrationServer()
	defer server.Close()

	repo.Create(&models.Address{Name: "Original Name", Email: "original@test.com"})

	updateReq := models.AddressRequest{
		Name:  "Updated Name",
		Email: "updated@test.com",
		City:  "Updated City",
	}
	body, _ := json.Marshal(updateReq)

	req, _ := http.NewRequest("PUT", server.URL+"/api/addresses/1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result models.Address
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "Updated Name", result.Name)
	assert.Equal(t, "Updated City", result.City)
}

func TestIntegration_DeleteAddress(t *testing.T) {
	server, repo := setupIntegrationServer()
	defer server.Close()

	repo.Create(&models.Address{Name: "Delete Me", Email: "delete@test.com"})

	req, _ := http.NewRequest("DELETE", server.URL+"/api/addresses/1", nil)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusNoContent, resp.StatusCode)

	// Verify deleted
	getResp, err := http.Get(server.URL + "/api/addresses/1")
	require.NoError(t, err)
	defer getResp.Body.Close()
	assert.Equal(t, http.StatusNotFound, getResp.StatusCode)
}

func TestIntegration_SearchByKeyword(t *testing.T) {
	server, repo := setupIntegrationServer()
	defer server.Close()

	repo.Create(&models.Address{Name: "John Smith", Email: "john@test.com", City: "Chicago"})
	repo.Create(&models.Address{Name: "Jane Doe", Email: "jane@test.com", City: "New York"})

	resp, err := http.Get(server.URL + "/api/addresses/search?q=John")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result []models.Address
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Len(t, result, 1)
	assert.Equal(t, "John Smith", result[0].Name)
}

func TestIntegration_SearchByName(t *testing.T) {
	server, repo := setupIntegrationServer()
	defer server.Close()

	repo.Create(&models.Address{Name: "Alice Johnson", Email: "alice@test.com"})

	resp, err := http.Get(server.URL + "/api/addresses/search/name?name=Alice")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result []models.Address
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Len(t, result, 1)
}

func TestIntegration_SearchByCity(t *testing.T) {
	server, repo := setupIntegrationServer()
	defer server.Close()

	repo.Create(&models.Address{Name: "Bob Wilson", City: "Seattle"})

	resp, err := http.Get(server.URL + "/api/addresses/search/city?city=Seattle")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result []models.Address
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Len(t, result, 1)
}

func TestIntegration_Return404ForNonExistent(t *testing.T) {
	server, _ := setupIntegrationServer()
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/addresses/99999")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var errResp handlers.ErrorResponse
	json.NewDecoder(resp.Body).Decode(&errResp)
	assert.Contains(t, errResp.Message, "99999")
}

func TestIntegration_ValidationError(t *testing.T) {
	server, _ := setupIntegrationServer()
	defer server.Close()

	reqBody := models.AddressRequest{
		Name:  "", // Empty name - should fail validation
		Email: "not-an-email",
	}
	body, _ := json.Marshal(reqBody)

	resp, err := http.Post(server.URL+"/api/addresses", "application/json", bytes.NewBuffer(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errResp handlers.ErrorResponse
	json.NewDecoder(resp.Body).Decode(&errResp)
	assert.NotNil(t, errResp.Errors)
}

func TestIntegration_CORS(t *testing.T) {
	server, _ := setupIntegrationServer()
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/addresses")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, "*", resp.Header.Get("Access-Control-Allow-Origin"))
}

func TestIntegration_ContentType(t *testing.T) {
	server, _ := setupIntegrationServer()
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/addresses")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))
}
