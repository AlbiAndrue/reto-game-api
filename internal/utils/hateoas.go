package utils

import (
	"fmt"

	"github.com/YOUR-USERNAME/retro-game-exchange-api/internal/models"
)

func BuildUserLinks(userID int64, baseURL string) map[string]models.Link {
	return map[string]models.Link{
		"self": {
			Href:   fmt.Sprintf("%s/users/%d", baseURL, userID),
			Method: "GET",
		},
		"update": {
			Href:   fmt.Sprintf("%s/users/%d", baseURL, userID),
			Method: "PUT",
		},
		"games": {
			Href:   fmt.Sprintf("%s/users/%d/games", baseURL, userID),
			Method: "GET",
		},
	}
}

func BuildVideoGameLinks(gameID int64, baseURL string) map[string]models.Link {
	return map[string]models.Link{
		"self": {
			Href:   fmt.Sprintf("%s/games/%d", baseURL, gameID),
			Method: "GET",
		},
		"update": {
			Href:   fmt.Sprintf("%s/games/%d", baseURL, gameID),
			Method: "PUT",
		},
		"delete": {
			Href:   fmt.Sprintf("%s/games/%d", baseURL, gameID),
			Method: "DELETE",
		},
		"all_games": {
			Href:   fmt.Sprintf("%s/games", baseURL),
			Method: "GET",
		},
	}
}
