package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
	"github.com/vijay/go-addressbook-api/internal/models"
	"github.com/vijay/go-addressbook-api/internal/service"
)

// AddressHandler handles HTTP requests for address operations
type AddressHandler struct {
	service   *service.AddressService
	validator *validator.Validate
}

// NewAddressHandler creates a new AddressHandler
func NewAddressHandler(svc *service.AddressService) *AddressHandler {
	return &AddressHandler{
		service:   svc,
		validator: validator.New(),
	}
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Timestamp string            `json:"timestamp"`
	Status    int               `json:"status"`
	Error     string            `json:"error"`
	Message   string            `json:"message,omitempty"`
	Errors    map[string]string `json:"errors,omitempty"`
}

// Create handles POST /api/addresses
// @Summary      Create a new address
// @Description  Creates a new user address entry
// @Tags         addresses
// @Accept       json
// @Produce      json
// @Param        address  body      models.AddressRequest  true  "Address to create"
// @Success      201      {object}  models.Address
// @Failure      400      {object}  ErrorResponse
// @Failure      500      {object}  ErrorResponse
// @Router       /api/addresses [post]
func (h *AddressHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.AddressRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Bad Request", "Invalid JSON format")
		return
	}

	if err := h.validator.Struct(req); err != nil {
		h.writeValidationError(w, err)
		return
	}

	address, err := h.service.Create(&req)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(address)
}

// GetByID handles GET /api/addresses/{id}
// @Summary      Get address by ID
// @Description  Retrieves a user address by its ID
// @Tags         addresses
// @Produce      json
// @Param        id   path      int  true  "Address ID"
// @Success      200  {object}  models.Address
// @Failure      404  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /api/addresses/{id} [get]
func (h *AddressHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseID(r)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Bad Request", "Invalid ID format")
		return
	}

	address, err := h.service.GetByID(id)
	if err != nil {
		if _, ok := err.(*service.ResourceNotFoundError); ok {
			h.writeErrorResponse(w, http.StatusNotFound, "Not Found", err.Error())
			return
		}
		h.writeErrorResponse(w, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}

	json.NewEncoder(w).Encode(address)
}

// GetAll handles GET /api/addresses
// @Summary      Get all addresses
// @Description  Retrieves all user addresses
// @Tags         addresses
// @Produce      json
// @Success      200  {array}   models.Address
// @Failure      500  {object}  ErrorResponse
// @Router       /api/addresses [get]
func (h *AddressHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	addresses, err := h.service.GetAll()
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}

	json.NewEncoder(w).Encode(addresses)
}

// Update handles PUT /api/addresses/{id}
// @Summary      Update address
// @Description  Updates an existing user address
// @Tags         addresses
// @Accept       json
// @Produce      json
// @Param        id       path      int                    true  "Address ID"
// @Param        address  body      models.AddressRequest  true  "Updated address data"
// @Success      200      {object}  models.Address
// @Failure      400      {object}  ErrorResponse
// @Failure      404      {object}  ErrorResponse
// @Failure      500      {object}  ErrorResponse
// @Router       /api/addresses/{id} [put]
func (h *AddressHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseID(r)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Bad Request", "Invalid ID format")
		return
	}

	var req models.AddressRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Bad Request", "Invalid JSON format")
		return
	}

	if err := h.validator.Struct(req); err != nil {
		h.writeValidationError(w, err)
		return
	}

	address, err := h.service.Update(id, &req)
	if err != nil {
		if _, ok := err.(*service.ResourceNotFoundError); ok {
			h.writeErrorResponse(w, http.StatusNotFound, "Not Found", err.Error())
			return
		}
		h.writeErrorResponse(w, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}

	json.NewEncoder(w).Encode(address)
}

// Delete handles DELETE /api/addresses/{id}
// @Summary      Delete address
// @Description  Deletes a user address
// @Tags         addresses
// @Param        id   path      int  true  "Address ID"
// @Success      204  "No Content"
// @Failure      404  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /api/addresses/{id} [delete]
func (h *AddressHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseID(r)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Bad Request", "Invalid ID format")
		return
	}

	err = h.service.Delete(id)
	if err != nil {
		if _, ok := err.(*service.ResourceNotFoundError); ok {
			h.writeErrorResponse(w, http.StatusNotFound, "Not Found", err.Error())
			return
		}
		h.writeErrorResponse(w, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Search handles GET /api/addresses/search?q={keyword}
// @Summary      Search addresses
// @Description  Searches addresses by keyword across all fields
// @Tags         addresses
// @Produce      json
// @Param        q    query     string  false  "Search keyword"
// @Success      200  {array}   models.Address
// @Failure      500  {object}  ErrorResponse
// @Router       /api/addresses/search [get]
func (h *AddressHandler) Search(w http.ResponseWriter, r *http.Request) {
	keyword := r.URL.Query().Get("q")

	addresses, err := h.service.Search(keyword)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}

	json.NewEncoder(w).Encode(addresses)
}

// SearchByName handles GET /api/addresses/search/name?name={name}
// @Summary      Search by name
// @Description  Searches addresses by name
// @Tags         addresses
// @Produce      json
// @Param        name  query     string  true  "Name to search"
// @Success      200   {array}   models.Address
// @Failure      500   {object}  ErrorResponse
// @Router       /api/addresses/search/name [get]
func (h *AddressHandler) SearchByName(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	addresses, err := h.service.FindByName(name)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}

	json.NewEncoder(w).Encode(addresses)
}

// SearchByCity handles GET /api/addresses/search/city?city={city}
// @Summary      Search by city
// @Description  Searches addresses by city
// @Tags         addresses
// @Produce      json
// @Param        city  query     string  true  "City to search"
// @Success      200   {array}   models.Address
// @Failure      500   {object}  ErrorResponse
// @Router       /api/addresses/search/city [get]
func (h *AddressHandler) SearchByCity(w http.ResponseWriter, r *http.Request) {
	city := r.URL.Query().Get("city")

	addresses, err := h.service.FindByCity(city)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}

	json.NewEncoder(w).Encode(addresses)
}

// parseID parses the ID from the URL path
func (h *AddressHandler) parseID(r *http.Request) (int64, error) {
	vars := mux.Vars(r)
	return strconv.ParseInt(vars["id"], 10, 64)
}

// writeErrorResponse writes an error response
func (h *AddressHandler) writeErrorResponse(w http.ResponseWriter, status int, errorType, message string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{
		Timestamp: time.Now().Format(time.RFC3339),
		Status:    status,
		Error:     errorType,
		Message:   message,
	})
}

// writeValidationError writes a validation error response
func (h *AddressHandler) writeValidationError(w http.ResponseWriter, err error) {
	errors := make(map[string]string)

	for _, e := range err.(validator.ValidationErrors) {
		field := e.Field()
		switch e.Tag() {
		case "required":
			errors[field] = field + " is required"
		case "email":
			errors[field] = "Email must be valid"
		case "max":
			errors[field] = field + " must not exceed " + e.Param() + " characters"
		default:
			errors[field] = "Invalid value for " + field
		}
	}

	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(ErrorResponse{
		Timestamp: time.Now().Format(time.RFC3339),
		Status:    http.StatusBadRequest,
		Error:     "Validation Failed",
		Errors:    errors,
	})
}
