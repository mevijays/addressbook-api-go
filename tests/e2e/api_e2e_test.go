package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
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

func setupE2EServer() *httptest.Server {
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
	return httptest.NewServer(handler)
}

// TestE2E_CompleteUserFlow tests the full CRUD workflow
func TestE2E_CompleteUserFlow(t *testing.T) {
	server := setupE2EServer()
	defer server.Close()

	// Step 1: Verify server is healthy
	resp, err := http.Get(server.URL + "/actuator/health")
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Step 2: Create a new address
	createReq := models.AddressRequest{
		Name:    "E2E Test User",
		Phone:   "5551234567",
		Email:   "e2e@test.com",
		Street:  "789 E2E Blvd",
		City:    "Test City",
		State:   "TS",
		ZipCode: "12345",
		Country: "USA",
	}
	body, _ := json.Marshal(createReq)

	createResp, err := http.Post(server.URL+"/api/addresses", "application/json", bytes.NewBuffer(body))
	require.NoError(t, err)
	defer createResp.Body.Close()
	assert.Equal(t, http.StatusCreated, createResp.StatusCode)

	var createdAddress models.Address
	json.NewDecoder(createResp.Body).Decode(&createdAddress)
	assert.Equal(t, int64(1), createdAddress.ID)
	assert.Equal(t, "E2E Test User", createdAddress.Name)

	// Step 3: Read the address back
	getResp, err := http.Get(fmt.Sprintf("%s/api/addresses/%d", server.URL, createdAddress.ID))
	require.NoError(t, err)
	defer getResp.Body.Close()
	assert.Equal(t, http.StatusOK, getResp.StatusCode)

	var fetchedAddress models.Address
	json.NewDecoder(getResp.Body).Decode(&fetchedAddress)
	assert.Equal(t, createdAddress.ID, fetchedAddress.ID)
	assert.Equal(t, "E2E Test User", fetchedAddress.Name)

	// Step 4: Update the address
	updateReq := models.AddressRequest{
		Name:    "E2E Updated User",
		Phone:   "5559876543",
		Email:   "e2e.updated@test.com",
		Street:  "Updated Street",
		City:    "Updated City",
		State:   "UC",
		ZipCode: "54321",
		Country: "USA",
	}
	updateBody, _ := json.Marshal(updateReq)

	putReq, _ := http.NewRequest("PUT", fmt.Sprintf("%s/api/addresses/%d", server.URL, createdAddress.ID), bytes.NewBuffer(updateBody))
	putReq.Header.Set("Content-Type", "application/json")
	updateResp, err := http.DefaultClient.Do(putReq)
	require.NoError(t, err)
	defer updateResp.Body.Close()
	assert.Equal(t, http.StatusOK, updateResp.StatusCode)

	var updatedAddress models.Address
	json.NewDecoder(updateResp.Body).Decode(&updatedAddress)
	assert.Equal(t, "E2E Updated User", updatedAddress.Name)
	assert.Equal(t, "Updated City", updatedAddress.City)

	// Step 5: Verify update persisted
	verifyResp, err := http.Get(fmt.Sprintf("%s/api/addresses/%d", server.URL, createdAddress.ID))
	require.NoError(t, err)
	defer verifyResp.Body.Close()

	var verifiedAddress models.Address
	json.NewDecoder(verifyResp.Body).Decode(&verifiedAddress)
	assert.Equal(t, "E2E Updated User", verifiedAddress.Name)

	// Step 6: Delete the address
	delReq, _ := http.NewRequest("DELETE", fmt.Sprintf("%s/api/addresses/%d", server.URL, createdAddress.ID), nil)
	delResp, err := http.DefaultClient.Do(delReq)
	require.NoError(t, err)
	defer delResp.Body.Close()
	assert.Equal(t, http.StatusNoContent, delResp.StatusCode)

	// Step 7: Verify deletion
	verifyDelResp, err := http.Get(fmt.Sprintf("%s/api/addresses/%d", server.URL, createdAddress.ID))
	require.NoError(t, err)
	defer verifyDelResp.Body.Close()
	assert.Equal(t, http.StatusNotFound, verifyDelResp.StatusCode)
}

// TestE2E_SearchWorkflow tests the full search workflow
func TestE2E_SearchWorkflow(t *testing.T) {
	server := setupE2EServer()
	defer server.Close()

	// Create multiple addresses
	addresses := []models.AddressRequest{
		{Name: "Alice Smith", Email: "alice@test.com", City: "New York"},
		{Name: "Bob Johnson", Email: "bob@test.com", City: "Los Angeles"},
		{Name: "Alice Brown", Email: "aliceb@test.com", City: "New York"},
		{Name: "Charlie Davis", Email: "charlie@test.com", City: "Chicago"},
	}

	for _, addr := range addresses {
		body, _ := json.Marshal(addr)
		resp, err := http.Post(server.URL+"/api/addresses", "application/json", bytes.NewBuffer(body))
		require.NoError(t, err)
		resp.Body.Close()
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	}

	// Test 1: Get all addresses
	allResp, err := http.Get(server.URL + "/api/addresses")
	require.NoError(t, err)
	defer allResp.Body.Close()

	var allAddresses []models.Address
	json.NewDecoder(allResp.Body).Decode(&allAddresses)
	assert.Len(t, allAddresses, 4)

	// Test 2: Search by keyword
	searchResp, err := http.Get(server.URL + "/api/addresses/search?q=Alice")
	require.NoError(t, err)
	defer searchResp.Body.Close()

	var searchResults []models.Address
	json.NewDecoder(searchResp.Body).Decode(&searchResults)
	assert.Len(t, searchResults, 2) // Alice Smith and Alice Brown

	// Test 3: Search by name
	nameResp, err := http.Get(server.URL + "/api/addresses/search/name?name=Johnson")
	require.NoError(t, err)
	defer nameResp.Body.Close()

	var nameResults []models.Address
	json.NewDecoder(nameResp.Body).Decode(&nameResults)
	assert.Len(t, nameResults, 1)
	assert.Equal(t, "Bob Johnson", nameResults[0].Name)

	// Test 4: Search by city (use URL encoding for spaces)
	cityResp, err := http.Get(server.URL + "/api/addresses/search/city?city=New%20York")
	require.NoError(t, err)
	defer cityResp.Body.Close()

	var cityResults []models.Address
	json.NewDecoder(cityResp.Body).Decode(&cityResults)
	assert.Len(t, cityResults, 2) // Alice Smith and Alice Brown
}

// TestE2E_ErrorHandling tests error scenarios
func TestE2E_ErrorHandling(t *testing.T) {
	server := setupE2EServer()
	defer server.Close()

	// Test 1: Get non-existent address
	resp, err := http.Get(server.URL + "/api/addresses/999")
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	// Test 2: Update non-existent address
	updateReq := models.AddressRequest{Name: "Updated"}
	body, _ := json.Marshal(updateReq)
	putReq, _ := http.NewRequest("PUT", server.URL+"/api/addresses/999", bytes.NewBuffer(body))
	putReq.Header.Set("Content-Type", "application/json")
	putResp, err := http.DefaultClient.Do(putReq)
	require.NoError(t, err)
	defer putResp.Body.Close()
	assert.Equal(t, http.StatusNotFound, putResp.StatusCode)

	// Test 3: Delete non-existent address
	delReq, _ := http.NewRequest("DELETE", server.URL+"/api/addresses/999", nil)
	delResp, err := http.DefaultClient.Do(delReq)
	require.NoError(t, err)
	defer delResp.Body.Close()
	assert.Equal(t, http.StatusNotFound, delResp.StatusCode)

	// Test 4: Create with invalid data
	invalidReq := models.AddressRequest{Name: "", Email: "invalid-email"}
	invalidBody, _ := json.Marshal(invalidReq)
	invalidResp, err := http.Post(server.URL+"/api/addresses", "application/json", bytes.NewBuffer(invalidBody))
	require.NoError(t, err)
	defer invalidResp.Body.Close()
	assert.Equal(t, http.StatusBadRequest, invalidResp.StatusCode)

	// Test 5: Create with invalid JSON
	badResp, err := http.Post(server.URL+"/api/addresses", "application/json", bytes.NewBufferString("not json"))
	require.NoError(t, err)
	defer badResp.Body.Close()
	assert.Equal(t, http.StatusBadRequest, badResp.StatusCode)
}

// TestE2E_DataPersistence tests that data persists across requests
func TestE2E_DataPersistence(t *testing.T) {
	server := setupE2EServer()
	defer server.Close()

	// Create an address
	createReq := models.AddressRequest{Name: "Persistent User", Email: "persist@test.com"}
	body, _ := json.Marshal(createReq)
	createResp, err := http.Post(server.URL+"/api/addresses", "application/json", bytes.NewBuffer(body))
	require.NoError(t, err)
	defer createResp.Body.Close()

	var created models.Address
	json.NewDecoder(createResp.Body).Decode(&created)

	// Make multiple read requests to ensure data persists
	for i := 0; i < 5; i++ {
		getResp, err := http.Get(fmt.Sprintf("%s/api/addresses/%d", server.URL, created.ID))
		require.NoError(t, err)
		defer getResp.Body.Close()
		assert.Equal(t, http.StatusOK, getResp.StatusCode)

		var fetched models.Address
		json.NewDecoder(getResp.Body).Decode(&fetched)
		assert.Equal(t, "Persistent User", fetched.Name)
	}
}

// TestE2E_MultipleAddresses tests handling multiple addresses
func TestE2E_MultipleAddresses(t *testing.T) {
	server := setupE2EServer()
	defer server.Close()

	// Create 10 addresses
	for i := 1; i <= 10; i++ {
		req := models.AddressRequest{
			Name:  fmt.Sprintf("User %d", i),
			Email: fmt.Sprintf("user%d@test.com", i),
			City:  fmt.Sprintf("City %d", i%3),
		}
		body, _ := json.Marshal(req)
		resp, err := http.Post(server.URL+"/api/addresses", "application/json", bytes.NewBuffer(body))
		require.NoError(t, err)
		resp.Body.Close()
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	}

	// Verify all 10 exist
	allResp, err := http.Get(server.URL + "/api/addresses")
	require.NoError(t, err)
	defer allResp.Body.Close()

	var all []models.Address
	json.NewDecoder(allResp.Body).Decode(&all)
	assert.Len(t, all, 10)

	// Delete even IDs
	for i := int64(2); i <= 10; i += 2 {
		delReq, _ := http.NewRequest("DELETE", fmt.Sprintf("%s/api/addresses/%d", server.URL, i), nil)
		delResp, err := http.DefaultClient.Do(delReq)
		require.NoError(t, err)
		delResp.Body.Close()
		assert.Equal(t, http.StatusNoContent, delResp.StatusCode)
	}

	// Verify only 5 remain
	remainResp, err := http.Get(server.URL + "/api/addresses")
	require.NoError(t, err)
	defer remainResp.Body.Close()

	var remaining []models.Address
	json.NewDecoder(remainResp.Body).Decode(&remaining)
	assert.Len(t, remaining, 5)
}
