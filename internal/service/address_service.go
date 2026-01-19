package service

import (
	"fmt"
	"strings"

	"github.com/vijay/go-addressbook-api/internal/models"
	"github.com/vijay/go-addressbook-api/internal/repository"
)

// ResourceNotFoundError represents an error when a resource is not found
type ResourceNotFoundError struct {
	ResourceName string
	ID           int64
}

func (e *ResourceNotFoundError) Error() string {
	return fmt.Sprintf("%s not found with id: %d", e.ResourceName, e.ID)
}

// NewResourceNotFoundError creates a new ResourceNotFoundError
func NewResourceNotFoundError(resourceName string, id int64) *ResourceNotFoundError {
	return &ResourceNotFoundError{
		ResourceName: resourceName,
		ID:           id,
	}
}

// AddressService handles business logic for addresses
type AddressService struct {
	repo repository.AddressRepository
}

// NewAddressService creates a new AddressService
func NewAddressService(repo repository.AddressRepository) *AddressService {
	return &AddressService{repo: repo}
}

// Create creates a new address
func (s *AddressService) Create(req *models.AddressRequest) (*models.Address, error) {
	address := req.ToAddress()
	return s.repo.Create(address)
}

// GetByID retrieves an address by ID
func (s *AddressService) GetByID(id int64) (*models.Address, error) {
	address, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if address == nil {
		return nil, NewResourceNotFoundError("UserAddress", id)
	}
	return address, nil
}

// GetAll retrieves all addresses
func (s *AddressService) GetAll() ([]*models.Address, error) {
	return s.repo.FindAll()
}

// Update updates an existing address
func (s *AddressService) Update(id int64, req *models.AddressRequest) (*models.Address, error) {
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, NewResourceNotFoundError("UserAddress", id)
	}

	existing.UpdateFrom(req)
	return s.repo.Update(existing)
}

// Delete deletes an address by ID
func (s *AddressService) Delete(id int64) error {
	if !s.repo.ExistsByID(id) {
		return NewResourceNotFoundError("UserAddress", id)
	}
	return s.repo.Delete(id)
}

// Search searches addresses by keyword
func (s *AddressService) Search(keyword string) ([]*models.Address, error) {
	if keyword == "" || strings.TrimSpace(keyword) == "" {
		return s.repo.FindAll()
	}
	return s.repo.SearchByKeyword(strings.TrimSpace(keyword))
}

// FindByName finds addresses by name
func (s *AddressService) FindByName(name string) ([]*models.Address, error) {
	return s.repo.FindByNameContaining(name)
}

// FindByCity finds addresses by city
func (s *AddressService) FindByCity(city string) ([]*models.Address, error) {
	return s.repo.FindByCity(city)
}
