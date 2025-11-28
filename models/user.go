package models

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name" validate:"required,min=3,max=100"`
	Email string `json:"email" validate:"required,email"`
}

type UserIDRequest struct {
	ID int `json:"id" validate:"required"`
}
