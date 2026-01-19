package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vijay/go-addressbook-api/internal/models"
	"github.com/vijay/go-addressbook-api/internal/repository"
	"github.com/vijay/go-addressbook-api/internal/service"
)

func setupTestHandler() (*AddressHandler, *repository.InMemoryAddressRepository) {
	repo := repository.NewInMemoryAddressRepository()
	svc := service.NewAddressService(repo)
	handler := NewAddressHandler(svc)
	return handler, repo
}

func setupTestRouter(handler *AddressHandler) *mux.Router {
	router := mux.NewRouter()
	api := router.PathPrefix("/api/addresses").Subrouter()

	api.HandleFunc("/search", handler.Search).Methods("GET")
	api.HandleFunc("/search/name", handler.SearchByName).Methods("GET")
	api.HandleFunc("/search/city", handler.SearchByCity).Methods("GET")
	api.HandleFunc("", handler.Create).Methods("POST")
	api.HandleFunc("", handler.GetAll).Methods("GET")
	api.HandleFunc("/{id:[0-9]+}", handler.GetByID).Methods("GET")
	api.HandleFunc("/{id:[0-9]+}", handler.Update).Methods("PUT")
	api.HandleFunc("/{id:[0-9]+}", handler.Delete).Methods("DELETE")

	return router
}

func createAddress(t *testing.T, router *mux.Router, addr *models.AddressRequest) *models.Address {
	body, _ := json.Marshal(addr)
	req := httptest.NewRequest("POST", "/api/addresses", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	require.Equal(t, http.StatusCreated, rr.Code)

	var result models.Address
	json.NewDecoder(rr.Body).Decode(&result)
	return &result
}

func TestNewAddressHandler(t *testing.T) {
	handler, _ := setupTestHandler()
	assert.NotNil(t, handler)
}

func TestCreate(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	reqBody := models.AddressRequest{
		Name:    "John Doe",
		Email:   "john@example.com",
		Phone:   "1234567890",
		City:    "New York",
		State:   "NY",
		ZipCode: "10001",
		Country: "USA",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/api/addresses", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)

	var result models.Address
	err := json.NewDecoder(rr.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "John Doe", result.Name)
	assert.Equal(t, int64(1), result.ID)
}

func TestCreateInvalidJSON(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	req := httptest.NewRequest("POST", "/api/addresses", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestCreateValidationError(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	// Empty name should fail validation
	reqBody := models.AddressRequest{
		Name:  "",
		Email: "john@example.com",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/api/addresses", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)

	var errResp ErrorResponse
	json.NewDecoder(rr.Body).Decode(&errResp)
	assert.Equal(t, "Validation Failed", errResp.Error)
	assert.Contains(t, errResp.Errors, "Name")
}

func TestCreateInvalidEmail(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	reqBody := models.AddressRequest{
		Name:  "John Doe",
		Email: "not-an-email",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/api/addresses", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestGetByID(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	// Create an address first
	created := createAddress(t, router, &models.AddressRequest{
		Name:  "John Doe",
		Email: "john@example.com",
		City:  "New York",
	})

	req := httptest.NewRequest("GET", "/api/addresses/1", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var result models.Address
	json.NewDecoder(rr.Body).Decode(&result)
	assert.Equal(t, created.ID, result.ID)
	assert.Equal(t, "John Doe", result.Name)
}

func TestGetByIDNotFound(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	req := httptest.NewRequest("GET", "/api/addresses/999", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)

	var errResp ErrorResponse
	json.NewDecoder(rr.Body).Decode(&errResp)
	assert.Equal(t, "Not Found", errResp.Error)
	assert.Contains(t, errResp.Message, "999")
}

func TestGetAll(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	// Create some addresses
	createAddress(t, router, &models.AddressRequest{Name: "John", Email: "john@test.com"})
	createAddress(t, router, &models.AddressRequest{Name: "Jane", Email: "jane@test.com"})

	req := httptest.NewRequest("GET", "/api/addresses", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var result []models.Address
	json.NewDecoder(rr.Body).Decode(&result)
	assert.Len(t, result, 2)
}

func TestGetAllEmpty(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	req := httptest.NewRequest("GET", "/api/addresses", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var result []models.Address
	json.NewDecoder(rr.Body).Decode(&result)
	assert.Empty(t, result)
}

func TestUpdate(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	// Create an address first
	createAddress(t, router, &models.AddressRequest{
		Name:  "John Doe",
		Email: "john@example.com",
		City:  "New York",
	})

	updateReq := models.AddressRequest{
		Name:  "John Updated",
		Email: "updated@example.com",
		City:  "Boston",
	}
	body, _ := json.Marshal(updateReq)

	req := httptest.NewRequest("PUT", "/api/addresses/1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var result models.Address
	json.NewDecoder(rr.Body).Decode(&result)
	assert.Equal(t, "John Updated", result.Name)
	assert.Equal(t, "Boston", result.City)
}

func TestUpdateNotFound(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	updateReq := models.AddressRequest{
		Name:  "John Updated",
		Email: "updated@example.com",
	}
	body, _ := json.Marshal(updateReq)

	req := httptest.NewRequest("PUT", "/api/addresses/999", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)
}

func TestUpdateInvalidJSON(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	createAddress(t, router, &models.AddressRequest{Name: "John", Email: "john@test.com"})

	req := httptest.NewRequest("PUT", "/api/addresses/1", bytes.NewBufferString("invalid"))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestUpdateValidationError(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	createAddress(t, router, &models.AddressRequest{Name: "John", Email: "john@test.com"})

	updateReq := models.AddressRequest{Name: ""} // Empty name
	body, _ := json.Marshal(updateReq)

	req := httptest.NewRequest("PUT", "/api/addresses/1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestDelete(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	createAddress(t, router, &models.AddressRequest{Name: "John", Email: "john@test.com"})

	req := httptest.NewRequest("DELETE", "/api/addresses/1", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNoContent, rr.Code)

	// Verify deleted
	getReq := httptest.NewRequest("GET", "/api/addresses/1", nil)
	getRr := httptest.NewRecorder()
	router.ServeHTTP(getRr, getReq)
	assert.Equal(t, http.StatusNotFound, getRr.Code)
}

func TestDeleteNotFound(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	req := httptest.NewRequest("DELETE", "/api/addresses/999", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)
}

func TestSearch(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	createAddress(t, router, &models.AddressRequest{Name: "John Smith", City: "New York"})
	createAddress(t, router, &models.AddressRequest{Name: "Jane Doe", City: "Los Angeles"})

	req := httptest.NewRequest("GET", "/api/addresses/search?q=John", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var result []models.Address
	json.NewDecoder(rr.Body).Decode(&result)
	assert.Len(t, result, 1)
	assert.Equal(t, "John Smith", result[0].Name)
}

func TestSearchEmpty(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	createAddress(t, router, &models.AddressRequest{Name: "John"})
	createAddress(t, router, &models.AddressRequest{Name: "Jane"})

	req := httptest.NewRequest("GET", "/api/addresses/search?q=", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var result []models.Address
	json.NewDecoder(rr.Body).Decode(&result)
	assert.Len(t, result, 2) // Returns all when empty
}

func TestSearchByName(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	createAddress(t, router, &models.AddressRequest{Name: "John Smith"})
	createAddress(t, router, &models.AddressRequest{Name: "John Doe"})
	createAddress(t, router, &models.AddressRequest{Name: "Jane Doe"})

	req := httptest.NewRequest("GET", "/api/addresses/search/name?name=John", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var result []models.Address
	json.NewDecoder(rr.Body).Decode(&result)
	assert.Len(t, result, 2)
}

func TestSearchByCity(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	createAddress(t, router, &models.AddressRequest{Name: "John", City: "New York"})
	createAddress(t, router, &models.AddressRequest{Name: "Jane", City: "New York"})
	createAddress(t, router, &models.AddressRequest{Name: "Bob", City: "Chicago"})

	req := httptest.NewRequest("GET", "/api/addresses/search/city?city=New%20York", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var result []models.Address
	json.NewDecoder(rr.Body).Decode(&result)
	assert.Len(t, result, 2)
}

func TestHealthEndpoint(t *testing.T) {
	handler := NewHealthHandler()

	req := httptest.NewRequest("GET", "/actuator/health", nil)
	rr := httptest.NewRecorder()

	handler.Health(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var result HealthResponse
	json.NewDecoder(rr.Body).Decode(&result)
	assert.Equal(t, "UP", result.Status)
}

func TestInfoEndpoint(t *testing.T) {
	handler := NewHealthHandler()

	// Wait a little to have some uptime
	time.Sleep(10 * time.Millisecond)

	req := httptest.NewRequest("GET", "/actuator/info", nil)
	rr := httptest.NewRecorder()

	handler.Info(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var result InfoResponse
	json.NewDecoder(rr.Body).Decode(&result)
	assert.Equal(t, "go-addressbook-api", result.App.Name)
	assert.NotEmpty(t, result.Runtime.GoVersion)
	assert.NotEmpty(t, result.Runtime.Uptime)
}

func TestCreateNameTooLong(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	// Name exceeds 100 characters
	longName := ""
	for i := 0; i < 101; i++ {
		longName += "a"
	}

	reqBody := models.AddressRequest{
		Name:  longName,
		Email: "john@example.com",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/api/addresses", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)

	var errResp ErrorResponse
	json.NewDecoder(rr.Body).Decode(&errResp)
	assert.Contains(t, errResp.Errors["Name"], "100")
}

func TestSearchNoResults(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	createAddress(t, router, &models.AddressRequest{Name: "John Smith", City: "New York"})

	req := httptest.NewRequest("GET", "/api/addresses/search?q=NotFound", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var result []models.Address
	json.NewDecoder(rr.Body).Decode(&result)
	assert.Empty(t, result)
}

func TestSearchByNameEmpty(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	createAddress(t, router, &models.AddressRequest{Name: "John"})

	req := httptest.NewRequest("GET", "/api/addresses/search/name?name=", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
}

func TestSearchByCityEmpty(t *testing.T) {
	handler, _ := setupTestHandler()
	router := setupTestRouter(handler)

	createAddress(t, router, &models.AddressRequest{Name: "John", City: "NYC"})

	req := httptest.NewRequest("GET", "/api/addresses/search/city?city=", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
}

func TestNewHealthHandler(t *testing.T) {
	handler := NewHealthHandler()
	assert.NotNil(t, handler)
	assert.False(t, handler.startTime.IsZero())
}
