package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Item struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Title     string             `bson:"title" json:"title" validate:"required,min=2,max=100"`
	Content   string             `bson:"content" json:"content" validate:"required"`
	Category  string             `bson:"category" json:"category" validate:"required"`
	CreatedAt primitive.DateTime `bson:"createdAt" json:"createdAt"`
}

type QueryRequest struct {
	Category string `json:"category" validate:"omitempty"`
	Keyword  string `json:"keyword" validate:"omitempty"`
}
