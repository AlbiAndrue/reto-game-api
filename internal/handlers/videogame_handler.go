package handlers

import (
	"net/http"
	"strconv"

	"github.com/YOUR-USERNAME/retro-game-exchange-api/internal/database"
	"github.com/YOUR-USERNAME/retro-game-exchange-api/internal/models"
	"github.com/YOUR-USERNAME/retro-game-exchange-api/internal/utils"
	"github.com/gin-gonic/gin"
)

type VideoGameHandler struct {
	repo *database.VideoGameRepository
}

func NewVideoGameHandler(repo *database.VideoGameRepository) *VideoGameHandler {
	return &VideoGameHandler{repo: repo}
}

// CreateGame handles POST /games
func (h *VideoGameHandler) CreateGame(c *gin.Context) {
	var create models.VideoGameCreate

	// Parse and validate JSON
	if err := c.ShouldBindJSON(&create); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
			Status:  http.StatusBadRequest,
		})
		return
	}

	// For now, get owner ID from query parameter
	// Later (Phase 12), we'll get this from JWT authentication
	ownerID, _ := strconv.ParseInt(c.Query("ownerId"), 10, 64)
	if ownerID == 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Missing owner",
			Message: "ownerId query parameter required for now",
			Status:  http.StatusBadRequest,
		})
		return
	}

	// Create game object
	game := &models.VideoGame{
		Name:           create.Name,
		Publisher:      create.Publisher,
		YearPublished:  create.YearPublished,
		GamingSystem:   create.GamingSystem,
		Condition:      create.Condition,
		PreviousOwners: create.PreviousOwners,
		OwnerID:        ownerID,
	}

	// Save to database
	if err := h.repo.Create(game); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Server error",
			Message: "Could not create game",
			Status:  http.StatusInternalServerError,
		})
		return
	}

	// Return created game with HATEOAS links
	baseURL := "http://" + c.Request.Host + "/api/v1"
	response := models.VideoGameResponse{
		VideoGame: *game,
		Links:     utils.BuildVideoGameLinks(game.ID, baseURL),
	}

	c.JSON(http.StatusCreated, response)
}

// GetGame handles GET /games/:id
func (h *VideoGameHandler) GetGame(c *gin.Context) {
	// Parse game ID from URL
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid ID",
			Message: "Game ID must be a number",
			Status:  http.StatusBadRequest,
		})
		return
	}

	// Get game from database
	game, err := h.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "Not found",
			Message: "Game not found",
			Status:  http.StatusNotFound,
		})
		return
	}

	// Return game with HATEOAS links
	baseURL := "http://" + c.Request.Host + "/api/v1"
	response := models.VideoGameResponse{
		VideoGame: *game,
		Links:     utils.BuildVideoGameLinks(game.ID, baseURL),
	}

	c.JSON(http.StatusOK, response)
}

// GetAllGames handles GET /games
func (h *VideoGameHandler) GetAllGames(c *gin.Context) {
	// Get all games from database
	games, err := h.repo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Server error",
			Message: "Could not retrieve games",
			Status:  http.StatusInternalServerError,
		})
		return
	}

	// Build array of games with HATEOAS links
	baseURL := "http://" + c.Request.Host + "/api/v1"
	var responses []models.VideoGameResponse
	for _, game := range games {
		responses = append(responses, models.VideoGameResponse{
			VideoGame: *game,
			Links:     utils.BuildVideoGameLinks(game.ID, baseURL),
		})
	}

	c.JSON(http.StatusOK, responses)
}

// UpdateGame handles PUT /games/:id
func (h *VideoGameHandler) UpdateGame(c *gin.Context) {
	// Parse game ID
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid ID",
			Message: "Game ID must be a number",
			Status:  http.StatusBadRequest,
		})
		return
	}

	// Parse update data
	var update models.VideoGameUpdate
	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
			Status:  http.StatusBadRequest,
		})
		return
	}

	// Get existing game
	game, err := h.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "Not found",
			Message: "Game not found",
			Status:  http.StatusNotFound,
		})
		return
	}

	// Update all fields
	game.Name = update.Name
	game.Publisher = update.Publisher
	game.YearPublished = update.YearPublished
	game.GamingSystem = update.GamingSystem
	game.Condition = update.Condition
	game.PreviousOwners = update.PreviousOwners

	// Save to database
	if err := h.repo.Update(game); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Server error",
			Message: "Could not update game",
			Status:  http.StatusInternalServerError,
		})
		return
	}

	// Return updated game
	baseURL := "http://" + c.Request.Host + "/api/v1"
	response := models.VideoGameResponse{
		VideoGame: *game,
		Links:     utils.BuildVideoGameLinks(game.ID, baseURL),
	}

	c.JSON(http.StatusOK, response)
}

// DeleteGame handles DELETE /games/:id
func (h *VideoGameHandler) DeleteGame(c *gin.Context) {
	// Parse game ID
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid ID",
			Message: "Game ID must be a number",
			Status:  http.StatusBadRequest,
		})
		return
	}

	// Delete from database
	if err := h.repo.Delete(id); err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "Not found",
			Message: "Game not found",
			Status:  http.StatusNotFound,
		})
		return
	}

	// Return 204 No Content (successful deletion)
	c.JSON(http.StatusNoContent, nil)
}
