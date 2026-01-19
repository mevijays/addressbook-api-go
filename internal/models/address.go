package models

import (
	"time"
)

// Address represents a user address entity in the database
type Address struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name" validate:"required,max=100"`
	Phone     string    `json:"phone,omitempty" validate:"max=20"`
	Email     string    `json:"email,omitempty" validate:"omitempty,email,max=100"`
	Street    string    `json:"street,omitempty" validate:"max=255"`
	City      string    `json:"city,omitempty" validate:"max=100"`
	State     string    `json:"state,omitempty" validate:"max=100"`
	ZipCode   string    `json:"zipCode,omitempty" validate:"max=20"`
	Country   string    `json:"country,omitempty" validate:"max=100"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// AddressRequest represents the input DTO for creating/updating an address
type AddressRequest struct {
	Name    string `json:"name" validate:"required,max=100"`
	Phone   string `json:"phone,omitempty" validate:"max=20"`
	Email   string `json:"email,omitempty" validate:"omitempty,email,max=100"`
	Street  string `json:"street,omitempty" validate:"max=255"`
	City    string `json:"city,omitempty" validate:"max=100"`
	State   string `json:"state,omitempty" validate:"max=100"`
	ZipCode string `json:"zipCode,omitempty" validate:"max=20"`
	Country string `json:"country,omitempty" validate:"max=100"`
}

// ToAddress converts AddressRequest to Address entity
func (r *AddressRequest) ToAddress() *Address {
	now := time.Now()
	return &Address{
		Name:      r.Name,
		Phone:     r.Phone,
		Email:     r.Email,
		Street:    r.Street,
		City:      r.City,
		State:     r.State,
		ZipCode:   r.ZipCode,
		Country:   r.Country,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// UpdateFrom updates the address entity from the request
func (a *Address) UpdateFrom(r *AddressRequest) {
	a.Name = r.Name
	a.Phone = r.Phone
	a.Email = r.Email
	a.Street = r.Street
	a.City = r.City
	a.State = r.State
	a.ZipCode = r.ZipCode
	a.Country = r.Country
	a.UpdatedAt = time.Now()
}
