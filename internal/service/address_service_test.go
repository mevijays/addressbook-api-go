package service

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/vijay/go-addressbook-api/internal/models"
)

// MockAddressRepository is a mock implementation of AddressRepository
type MockAddressRepository struct {
	mock.Mock
}

func (m *MockAddressRepository) Create(address *models.Address) (*models.Address, error) {
	args := m.Called(address)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Address), args.Error(1)
}

func (m *MockAddressRepository) FindByID(id int64) (*models.Address, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Address), args.Error(1)
}

func (m *MockAddressRepository) FindAll() ([]*models.Address, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Address), args.Error(1)
}

func (m *MockAddressRepository) Update(address *models.Address) (*models.Address, error) {
	args := m.Called(address)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Address), args.Error(1)
}

func (m *MockAddressRepository) Delete(id int64) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockAddressRepository) ExistsByID(id int64) bool {
	args := m.Called(id)
	return args.Bool(0)
}

func (m *MockAddressRepository) SearchByKeyword(keyword string) ([]*models.Address, error) {
	args := m.Called(keyword)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Address), args.Error(1)
}

func (m *MockAddressRepository) FindByNameContaining(name string) ([]*models.Address, error) {
	args := m.Called(name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Address), args.Error(1)
}

func (m *MockAddressRepository) FindByCity(city string) ([]*models.Address, error) {
	args := m.Called(city)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Address), args.Error(1)
}

func createTestRequest() *models.AddressRequest {
	return &models.AddressRequest{
		Name:    "John Doe",
		Phone:   "1234567890",
		Email:   "john@example.com",
		Street:  "123 Main St",
		City:    "New York",
		State:   "NY",
		ZipCode: "10001",
		Country: "USA",
	}
}

func createTestAddressEntity() *models.Address {
	now := time.Now()
	return &models.Address{
		ID:        1,
		Name:      "John Doe",
		Phone:     "1234567890",
		Email:     "john@example.com",
		Street:    "123 Main St",
		City:      "New York",
		State:     "NY",
		ZipCode:   "10001",
		Country:   "USA",
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestResourceNotFoundError(t *testing.T) {
	err := NewResourceNotFoundError("UserAddress", 123)

	assert.Equal(t, "UserAddress not found with id: 123", err.Error())
	assert.Equal(t, "UserAddress", err.ResourceName)
	assert.Equal(t, int64(123), err.ID)
}

func TestNewAddressService(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)

	assert.NotNil(t, service)
}

func TestCreate(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)
	req := createTestRequest()
	expected := createTestAddressEntity()

	mockRepo.On("Create", mock.AnythingOfType("*models.Address")).Return(expected, nil)

	result, err := service.Create(req)

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "John Doe", result.Name)
	mockRepo.AssertExpectations(t)
}

func TestCreateError(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)
	req := createTestRequest()

	mockRepo.On("Create", mock.AnythingOfType("*models.Address")).Return(nil, errors.New("db error"))

	result, err := service.Create(req)

	require.Error(t, err)
	assert.Nil(t, result)
}

func TestGetByID(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)
	expected := createTestAddressEntity()

	mockRepo.On("FindByID", int64(1)).Return(expected, nil)

	result, err := service.GetByID(1)

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(1), result.ID)
	mockRepo.AssertExpectations(t)
}

func TestGetByIDNotFound(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)

	mockRepo.On("FindByID", int64(999)).Return(nil, nil)

	result, err := service.GetByID(999)

	require.Error(t, err)
	assert.Nil(t, result)

	var notFoundErr *ResourceNotFoundError
	assert.True(t, errors.As(err, &notFoundErr))
	assert.Equal(t, int64(999), notFoundErr.ID)
}

func TestGetByIDError(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)

	mockRepo.On("FindByID", int64(1)).Return(nil, errors.New("db error"))

	result, err := service.GetByID(1)

	require.Error(t, err)
	assert.Nil(t, result)
}

func TestGetAll(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)
	addr1 := createTestAddressEntity()
	addr2 := createTestAddressEntity()
	addr2.ID = 2
	addr2.Name = "Jane Doe"
	expected := []*models.Address{addr1, addr2}

	mockRepo.On("FindAll").Return(expected, nil)

	result, err := service.GetAll()

	require.NoError(t, err)
	assert.Len(t, result, 2)
	mockRepo.AssertExpectations(t)
}

func TestGetAllError(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)

	mockRepo.On("FindAll").Return(nil, errors.New("db error"))

	result, err := service.GetAll()

	require.Error(t, err)
	assert.Nil(t, result)
}

func TestUpdate(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)
	existing := createTestAddressEntity()
	req := createTestRequest()
	req.Name = "John Updated"

	mockRepo.On("FindByID", int64(1)).Return(existing, nil)
	mockRepo.On("Update", mock.AnythingOfType("*models.Address")).Return(existing, nil)

	result, err := service.Update(1, req)

	require.NoError(t, err)
	assert.NotNil(t, result)
	mockRepo.AssertExpectations(t)
}

func TestUpdateNotFound(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)
	req := createTestRequest()

	mockRepo.On("FindByID", int64(999)).Return(nil, nil)

	result, err := service.Update(999, req)

	require.Error(t, err)
	assert.Nil(t, result)

	var notFoundErr *ResourceNotFoundError
	assert.True(t, errors.As(err, &notFoundErr))
}

func TestUpdateFindError(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)
	req := createTestRequest()

	mockRepo.On("FindByID", int64(1)).Return(nil, errors.New("db error"))

	result, err := service.Update(1, req)

	require.Error(t, err)
	assert.Nil(t, result)
}

func TestDelete(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)

	mockRepo.On("ExistsByID", int64(1)).Return(true)
	mockRepo.On("Delete", int64(1)).Return(nil)

	err := service.Delete(1)

	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestDeleteNotFound(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)

	mockRepo.On("ExistsByID", int64(999)).Return(false)

	err := service.Delete(999)

	require.Error(t, err)
	var notFoundErr *ResourceNotFoundError
	assert.True(t, errors.As(err, &notFoundErr))
}

func TestSearch(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)
	expected := []*models.Address{createTestAddressEntity()}

	mockRepo.On("SearchByKeyword", "john").Return(expected, nil)

	result, err := service.Search("john")

	require.NoError(t, err)
	assert.Len(t, result, 1)
	mockRepo.AssertExpectations(t)
}

func TestSearchEmpty(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)
	expected := []*models.Address{createTestAddressEntity()}

	mockRepo.On("FindAll").Return(expected, nil)

	result, err := service.Search("")

	require.NoError(t, err)
	assert.Len(t, result, 1)
}

func TestSearchWhitespace(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)
	expected := []*models.Address{createTestAddressEntity()}

	mockRepo.On("FindAll").Return(expected, nil)

	result, err := service.Search("   ")

	require.NoError(t, err)
	assert.Len(t, result, 1)
}

func TestSearchTrimsWhitespace(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)
	expected := []*models.Address{createTestAddressEntity()}

	mockRepo.On("SearchByKeyword", "john").Return(expected, nil)

	result, err := service.Search("  john  ")

	require.NoError(t, err)
	assert.Len(t, result, 1)
}

func TestFindByName(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)
	expected := []*models.Address{createTestAddressEntity()}

	mockRepo.On("FindByNameContaining", "John").Return(expected, nil)

	result, err := service.FindByName("John")

	require.NoError(t, err)
	assert.Len(t, result, 1)
	mockRepo.AssertExpectations(t)
}

func TestFindByCity(t *testing.T) {
	mockRepo := new(MockAddressRepository)
	service := NewAddressService(mockRepo)
	expected := []*models.Address{createTestAddressEntity()}

	mockRepo.On("FindByCity", "New York").Return(expected, nil)

	result, err := service.FindByCity("New York")

	require.NoError(t, err)
	assert.Len(t, result, 1)
	mockRepo.AssertExpectations(t)
}
