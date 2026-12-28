package model

// Package model contains the data transfer objects (DTOs) for the auth module.
type GetUserCredentialPayload struct {
	UserName     string `json:"u" db:"user_name" validate:"required"`
	UserPassword string `json:"ph" db:"user_password" validate:"required"`
}

type GetUserCredentialResponse struct {
	UserName     string `json:"user_name"`
	UserPassword string `json:"user_password"`
}
