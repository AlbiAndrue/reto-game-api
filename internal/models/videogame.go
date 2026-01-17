package models

import "time"

type Condition string

const (
	ConditionMint Condition = "mint"
	ConditionGood Condition = "good"
	ConditionFair Condition = "fair"
	ConditionPoor Condition = "poor"
)

type VideoGame struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	Publisher      string    `json:"publisher"`
	YearPublished  int       `json:"yearPublished"`
	GamingSystem   string    `json:"gamingSystem"`
	Condition      Condition `json:"condition"`
	PreviousOwners *int      `json:"previousOwners,omitempty"`
	OwnerID        int64     `json:"ownerId"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// VideoGameCreate is for incoming game creation requests
type VideoGameCreate struct {
	Name           string    `json:"name" binding:"required"`
	Publisher      string    `json:"publisher" binding:"required"`
	YearPublished  int       `json:"yearPublished" binding:"required,min=1970,max=2030"`
	GamingSystem   string    `json:"gamingSystem" binding:"required"`
	Condition      Condition `json:"condition" binding:"required,oneof=mint good fair poor"`
	PreviousOwners *int      `json:"previousOwners"`
}

// VideoGameUpdate is for updating game information
type VideoGameUpdate struct {
	Name           string    `json:"name" binding:"required"`
	Publisher      string    `json:"publisher" binding:"required"`
	YearPublished  int       `json:"yearPublished" binding:"required"`
	GamingSystem   string    `json:"gamingSystem" binding:"required"`
	Condition      Condition `json:"condition" binding:"required,oneof=mint good fair poor"`
	PreviousOwners *int      `json:"previousOwners"`
}

// VideoGameResponse includes HATEOAS links
type VideoGameResponse struct {
	VideoGame
	Links map[string]Link `json:"_links"`
}
