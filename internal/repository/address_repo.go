package repository

import (
	"strings"
	"sync"
	"sync/atomic"

	"github.com/vijay/go-addressbook-api/internal/models"
)

// AddressRepository defines the interface for address data operations
type AddressRepository interface {
	Create(address *models.Address) (*models.Address, error)
	FindByID(id int64) (*models.Address, error)
	FindAll() ([]*models.Address, error)
	Update(address *models.Address) (*models.Address, error)
	Delete(id int64) error
	ExistsByID(id int64) bool
	SearchByKeyword(keyword string) ([]*models.Address, error)
	FindByNameContaining(name string) ([]*models.Address, error)
	FindByCity(city string) ([]*models.Address, error)
}

// InMemoryAddressRepository is a thread-safe in-memory implementation of AddressRepository
type InMemoryAddressRepository struct {
	mu        sync.RWMutex
	addresses map[int64]*models.Address
	nextID    int64
}

// NewInMemoryAddressRepository creates a new in-memory address repository
func NewInMemoryAddressRepository() *InMemoryAddressRepository {
	return &InMemoryAddressRepository{
		addresses: make(map[int64]*models.Address),
		nextID:    1,
	}
}

// Create adds a new address to the repository
func (r *InMemoryAddressRepository) Create(address *models.Address) (*models.Address, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	address.ID = atomic.AddInt64(&r.nextID, 1) - 1
	// Create a copy to prevent external mutations
	stored := *address
	r.addresses[address.ID] = &stored

	return address, nil
}

// FindByID retrieves an address by its ID
func (r *InMemoryAddressRepository) FindByID(id int64) (*models.Address, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if addr, ok := r.addresses[id]; ok {
		// Return a copy to prevent external mutations
		copy := *addr
		return &copy, nil
	}
	return nil, nil
}

// FindAll retrieves all addresses
func (r *InMemoryAddressRepository) FindAll() ([]*models.Address, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*models.Address, 0, len(r.addresses))
	for _, addr := range r.addresses {
		copy := *addr
		result = append(result, &copy)
	}
	return result, nil
}

// Update updates an existing address
func (r *InMemoryAddressRepository) Update(address *models.Address) (*models.Address, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.addresses[address.ID]; !ok {
		return nil, nil
	}

	stored := *address
	r.addresses[address.ID] = &stored
	return address, nil
}

// Delete removes an address by its ID
func (r *InMemoryAddressRepository) Delete(id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.addresses, id)
	return nil
}

// ExistsByID checks if an address exists by its ID
func (r *InMemoryAddressRepository) ExistsByID(id int64) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, ok := r.addresses[id]
	return ok
}

// SearchByKeyword searches addresses by keyword across multiple fields
func (r *InMemoryAddressRepository) SearchByKeyword(keyword string) ([]*models.Address, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	keyword = strings.ToLower(keyword)
	result := make([]*models.Address, 0)

	for _, addr := range r.addresses {
		if r.matchesKeyword(addr, keyword) {
			copy := *addr
			result = append(result, &copy)
		}
	}
	return result, nil
}

// matchesKeyword checks if an address matches the keyword
func (r *InMemoryAddressRepository) matchesKeyword(addr *models.Address, keyword string) bool {
	return strings.Contains(strings.ToLower(addr.Name), keyword) ||
		strings.Contains(strings.ToLower(addr.Phone), keyword) ||
		strings.Contains(strings.ToLower(addr.Email), keyword) ||
		strings.Contains(strings.ToLower(addr.Street), keyword) ||
		strings.Contains(strings.ToLower(addr.City), keyword) ||
		strings.Contains(strings.ToLower(addr.State), keyword) ||
		strings.Contains(strings.ToLower(addr.Country), keyword)
}

// FindByNameContaining finds addresses where name contains the given string (case-insensitive)
func (r *InMemoryAddressRepository) FindByNameContaining(name string) ([]*models.Address, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	name = strings.ToLower(name)
	result := make([]*models.Address, 0)

	for _, addr := range r.addresses {
		if strings.Contains(strings.ToLower(addr.Name), name) {
			copy := *addr
			result = append(result, &copy)
		}
	}
	return result, nil
}

// FindByCity finds addresses by city (case-insensitive)
func (r *InMemoryAddressRepository) FindByCity(city string) ([]*models.Address, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	city = strings.ToLower(city)
	result := make([]*models.Address, 0)

	for _, addr := range r.addresses {
		if strings.EqualFold(addr.City, city) {
			copy := *addr
			result = append(result, &copy)
		}
	}
	return result, nil
}

// DeleteAll removes all addresses (useful for testing)
func (r *InMemoryAddressRepository) DeleteAll() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.addresses = make(map[int64]*models.Address)
}
