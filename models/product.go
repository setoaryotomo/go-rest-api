package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Product struct {
	ID    primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Name  string             `json:"name" validate:"required,min=3,max=100"`
	Price float64            `json:"price" validate:"required,min=0"`
}

type ProductIDRequest struct {
	ID string `json:"id" validate:"required"`
}
