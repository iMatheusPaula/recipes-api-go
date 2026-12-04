package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Recipe struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Description  *string   `json:"description"`
	Ingredients  string    `json:"ingredients"`
	Instructions string    `json:"instructions"`
	UserID       int64     `json:"user_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	AverageRating *float64 `json:"average_rating" model:"avg=reviews.rating"`

	User    *User    `json:"user,omitzero" model:"belongs_to"`
	Reviews []Review `json:"reviews,omitzero" model:"has_many"`
}

func UpdateRecipe(recipe *Recipe) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == recipe.UserID)
	}
}

func DeleteRecipe(recipe *Recipe) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == recipe.UserID)
	}
}
