package models

import "time"

type Client struct {
	ID           int        `json:"id"`
	Name         string     `json:"name"`
	Slug         string     `json:"slug"`
	IsProject    string     `json:"is_project"`
	SelfCapture  string     `json:"self_capture"`
	ClientPrefix string     `json:"client_prefix,omitempty"`
	ClientLogo   string     `json:"client_logo"`
	Address      *string    `json:"address,omitempty"`
	PhoneNumber  *string    `json:"phone_number,omitempty"`
	City         *string    `json:"city,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}

type ClientRequest struct {
	Name         string  `json:"name" binding:"required"`
	Slug         string  `json:"slug" binding:"required"`
	IsProject    *string `json:"is_project"`
	SelfCapture  *string `json:"self_capture"`
	ClientPrefix string  `json:"client_prefix"`
	ClientLogo   *string `json:"client_logo"`
	Address      *string `json:"address"`
	PhoneNumber  *string `json:"phone_number"`
	City         *string `json:"city"`
}
