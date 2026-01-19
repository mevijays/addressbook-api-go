package repository

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vijay/go-addressbook-api/internal/models"
)

func createTestAddress(name, email, city string) *models.Address {
	now := time.Now()
	return &models.Address{
		Name:      name,
		Email:     email,
		City:      city,
		Phone:     "1234567890",
		Street:    "123 Main St",
		State:     "NY",
		ZipCode:   "10001",
		Country:   "USA",
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestNewInMemoryAddressRepository(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	assert.NotNil(t, repo)
	assert.NotNil(t, repo.addresses)
}

func TestCreate(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	address := createTestAddress("John Doe", "john@example.com", "New York")

	created, err := repo.Create(address)

	require.NoError(t, err)
	assert.NotNil(t, created)
	assert.Equal(t, int64(1), created.ID)
	assert.Equal(t, "John Doe", created.Name)
}

func TestCreateMultiple(t *testing.T) {
	repo := NewInMemoryAddressRepository()

	addr1, _ := repo.Create(createTestAddress("John", "john@test.com", "NYC"))
	addr2, _ := repo.Create(createTestAddress("Jane", "jane@test.com", "LA"))

	assert.Equal(t, int64(1), addr1.ID)
	assert.Equal(t, int64(2), addr2.ID)
}

func TestFindByID(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	address := createTestAddress("John Doe", "john@example.com", "New York")
	created, _ := repo.Create(address)

	found, err := repo.FindByID(created.ID)

	require.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, created.ID, found.ID)
	assert.Equal(t, "John Doe", found.Name)
}

func TestFindByIDNotFound(t *testing.T) {
	repo := NewInMemoryAddressRepository()

	found, err := repo.FindByID(999)

	require.NoError(t, err)
	assert.Nil(t, found)
}

func TestFindAll(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	repo.Create(createTestAddress("John", "john@test.com", "NYC"))
	repo.Create(createTestAddress("Jane", "jane@test.com", "LA"))

	all, err := repo.FindAll()

	require.NoError(t, err)
	assert.Len(t, all, 2)
}

func TestFindAllEmpty(t *testing.T) {
	repo := NewInMemoryAddressRepository()

	all, err := repo.FindAll()

	require.NoError(t, err)
	assert.Empty(t, all)
}

func TestUpdate(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	address := createTestAddress("John Doe", "john@example.com", "New York")
	created, _ := repo.Create(address)

	created.Name = "John Updated"
	created.City = "Boston"
	updated, err := repo.Update(created)

	require.NoError(t, err)
	assert.NotNil(t, updated)
	assert.Equal(t, "John Updated", updated.Name)
	assert.Equal(t, "Boston", updated.City)

	// Verify persistence
	found, _ := repo.FindByID(created.ID)
	assert.Equal(t, "John Updated", found.Name)
}

func TestUpdateNotFound(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	address := createTestAddress("John", "john@test.com", "NYC")
	address.ID = 999

	updated, err := repo.Update(address)

	require.NoError(t, err)
	assert.Nil(t, updated)
}

func TestDelete(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	created, _ := repo.Create(createTestAddress("John", "john@test.com", "NYC"))

	err := repo.Delete(created.ID)

	require.NoError(t, err)
	assert.False(t, repo.ExistsByID(created.ID))
}

func TestDeleteNonExistent(t *testing.T) {
	repo := NewInMemoryAddressRepository()

	err := repo.Delete(999)

	require.NoError(t, err) // Delete is idempotent
}

func TestExistsByID(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	created, _ := repo.Create(createTestAddress("John", "john@test.com", "NYC"))

	assert.True(t, repo.ExistsByID(created.ID))
	assert.False(t, repo.ExistsByID(999))
}

func TestSearchByKeyword(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	repo.Create(createTestAddress("John Smith", "john@test.com", "New York"))
	repo.Create(createTestAddress("Jane Doe", "jane@test.com", "Los Angeles"))

	// Search by name
	results, err := repo.SearchByKeyword("john")
	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "John Smith", results[0].Name)

	// Search by city
	results, err = repo.SearchByKeyword("angeles")
	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Jane Doe", results[0].Name)

	// Search no results
	results, err = repo.SearchByKeyword("xyz")
	require.NoError(t, err)
	assert.Empty(t, results)
}

func TestSearchByKeywordCaseInsensitive(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	repo.Create(createTestAddress("JOHN SMITH", "john@test.com", "NEW YORK"))

	results, err := repo.SearchByKeyword("john smith")
	require.NoError(t, err)
	assert.Len(t, results, 1)
}

func TestFindByNameContaining(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	repo.Create(createTestAddress("John Smith", "john@test.com", "NYC"))
	repo.Create(createTestAddress("John Doe", "johnd@test.com", "LA"))
	repo.Create(createTestAddress("Jane Doe", "jane@test.com", "Chicago"))

	results, err := repo.FindByNameContaining("John")
	require.NoError(t, err)
	assert.Len(t, results, 2)
}

func TestFindByNameContainingCaseInsensitive(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	repo.Create(createTestAddress("JOHN SMITH", "john@test.com", "NYC"))

	results, err := repo.FindByNameContaining("john")
	require.NoError(t, err)
	assert.Len(t, results, 1)
}

func TestFindByCity(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	repo.Create(createTestAddress("John", "john@test.com", "New York"))
	repo.Create(createTestAddress("Jane", "jane@test.com", "new york"))
	repo.Create(createTestAddress("Bob", "bob@test.com", "Chicago"))

	results, err := repo.FindByCity("New York")
	require.NoError(t, err)
	assert.Len(t, results, 2) // Case-insensitive match
}

func TestFindByCityNoResults(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	repo.Create(createTestAddress("John", "john@test.com", "New York"))

	results, err := repo.FindByCity("Chicago")
	require.NoError(t, err)
	assert.Empty(t, results)
}

func TestDeleteAll(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	repo.Create(createTestAddress("John", "john@test.com", "NYC"))
	repo.Create(createTestAddress("Jane", "jane@test.com", "LA"))

	repo.DeleteAll()

	all, _ := repo.FindAll()
	assert.Empty(t, all)
}

func TestConcurrentAccess(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	var wg sync.WaitGroup

	// Concurrent creates
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			repo.Create(createTestAddress("User", "user@test.com", "City"))
		}(i)
	}
	wg.Wait()

	all, err := repo.FindAll()
	require.NoError(t, err)
	assert.Len(t, all, 100)
}

func TestConcurrentReadWrite(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	created, _ := repo.Create(createTestAddress("Initial", "init@test.com", "NYC"))

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		// Reader
		go func() {
			defer wg.Done()
			repo.FindByID(created.ID)
		}()
		// Writer
		go func() {
			defer wg.Done()
			addr := createTestAddress("User", "user@test.com", "City")
			addr.ID = created.ID
			repo.Update(addr)
		}()
	}
	wg.Wait()
}

func TestImmutabilityOfReturnedAddresses(t *testing.T) {
	repo := NewInMemoryAddressRepository()
	original := createTestAddress("Original", "original@test.com", "NYC")
	created, _ := repo.Create(original)

	// Get the address
	found, _ := repo.FindByID(created.ID)

	// Modify the returned address
	found.Name = "Modified"

	// Fetch again and verify original is unchanged
	foundAgain, _ := repo.FindByID(created.ID)
	assert.Equal(t, "Original", foundAgain.Name)
}
