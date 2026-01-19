package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestAddressRequestToAddress(t *testing.T) {
	before := time.Now()

	req := &AddressRequest{
		Name:    "John Doe",
		Phone:   "1234567890",
		Email:   "john@example.com",
		Street:  "123 Main St",
		City:    "New York",
		State:   "NY",
		ZipCode: "10001",
		Country: "USA",
	}

	addr := req.ToAddress()

	assert.NotNil(t, addr)
	assert.Equal(t, "John Doe", addr.Name)
	assert.Equal(t, "1234567890", addr.Phone)
	assert.Equal(t, "john@example.com", addr.Email)
	assert.Equal(t, "123 Main St", addr.Street)
	assert.Equal(t, "New York", addr.City)
	assert.Equal(t, "NY", addr.State)
	assert.Equal(t, "10001", addr.ZipCode)
	assert.Equal(t, "USA", addr.Country)
	assert.True(t, addr.CreatedAt.After(before) || addr.CreatedAt.Equal(before))
	assert.True(t, addr.UpdatedAt.After(before) || addr.UpdatedAt.Equal(before))
}

func TestAddressUpdateFrom(t *testing.T) {
	originalCreated := time.Now().Add(-time.Hour)
	addr := &Address{
		ID:        1,
		Name:      "Original Name",
		Phone:     "0000000000",
		Email:     "original@example.com",
		Street:    "Original St",
		City:      "Original City",
		State:     "OC",
		ZipCode:   "00000",
		Country:   "Original",
		CreatedAt: originalCreated,
		UpdatedAt: originalCreated,
	}

	req := &AddressRequest{
		Name:    "Updated Name",
		Phone:   "1111111111",
		Email:   "updated@example.com",
		Street:  "Updated St",
		City:    "Updated City",
		State:   "UC",
		ZipCode: "11111",
		Country: "Updated",
	}

	before := time.Now()
	addr.UpdateFrom(req)

	assert.Equal(t, int64(1), addr.ID) // ID should not change
	assert.Equal(t, "Updated Name", addr.Name)
	assert.Equal(t, "1111111111", addr.Phone)
	assert.Equal(t, "updated@example.com", addr.Email)
	assert.Equal(t, "Updated St", addr.Street)
	assert.Equal(t, "Updated City", addr.City)
	assert.Equal(t, "UC", addr.State)
	assert.Equal(t, "11111", addr.ZipCode)
	assert.Equal(t, "Updated", addr.Country)
	assert.Equal(t, originalCreated, addr.CreatedAt) // CreatedAt should not change
	assert.True(t, addr.UpdatedAt.After(before) || addr.UpdatedAt.Equal(before))
}

func TestAddressRequestToAddressWithEmptyFields(t *testing.T) {
	req := &AddressRequest{
		Name: "Only Name",
	}

	addr := req.ToAddress()

	assert.Equal(t, "Only Name", addr.Name)
	assert.Empty(t, addr.Phone)
	assert.Empty(t, addr.Email)
	assert.Empty(t, addr.Street)
	assert.Empty(t, addr.City)
	assert.Empty(t, addr.State)
	assert.Empty(t, addr.ZipCode)
	assert.Empty(t, addr.Country)
}
