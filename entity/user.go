package entity

import "time"

type User struct {
	ID         uint      `json:"id"`
	ProviderID string    `json:"provider_id"`
	Provider   string    `json:"provider"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Picture    string    `json:"picture"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	DeletedAt  time.Time `json:"deleted_at"`
}
