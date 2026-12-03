package models

import "time"

type Review struct {
	ID        int64     `json:"id"`
	RecipeID  int64     `json:"recipe_id"`
	Name      *string   `json:"name"`
	Rating    int64     `json:"rating"`
	Comment   *string   `json:"comment"`
	IPAddress string    `json:"-" db:"ip_address"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Recipe *Recipe `json:"recipe,omitzero" model:"belongs_to"`
}
