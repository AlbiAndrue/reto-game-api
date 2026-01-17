package handlers

import (
	"net/http"
	"strconv"

	"github.com/YOUR-USERNAME/retro-game-exchange-api/internal/database"
	"github.com/YOUR-USERNAME/retro-game-exchange-api/internal/models"
	"github.com/YOUR-USERNAME/retro-game-exchange-api/internal/utils"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userRepo      *database.UserRepository
	videoGameRepo *database.VideoGameRepository
}

func NewUserHandler(userRepo *database.UserRepository, videoGameRepo *database.VideoGameRepository) *UserHandler {
	return &UserHandler{
		userRepo:      userRepo,
		videoGameRepo: videoGameRepo,
	}
}

// RegisterUser handles POST /users
func (h *UserHandler) RegisterUser(c *gin.Context) {
	var registration models.UserRegistration

	// Bind and validate incoming JSON
	if err := c.ShouldBindJSON(&registration); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
			Status:  http.StatusBadRequest,
		})
		return
	}

	// Check if email already exists
	existingUser, _ := h.userRepo.GetByEmail(registration.Email)
	if existingUser != nil {
		c.JSON(http.StatusConflict, models.ErrorResponse{
			Error:   "Email already registered",
			Message: "A user with this email already exists",
			Status:  http.StatusConflict,
		})
		return
	}

	// Hash password
	passwordHash, err := utils.HashPassword(registration.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Server error",
			Message: "Could not process password",
			Status:  http.StatusInternalServerError,
		})
		return
	}

	// Create user
	user := &models.User{
		Name:          registration.Name,
		Email:         registration.Email,
		PasswordHash:  passwordHash,
		StreetAddress: registration.StreetAddress,
	}

	if err := h.userRepo.Create(user); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Server error",
			Message: "Could not create user",
			Status:  http.StatusInternalServerError,
		})
		return
	}

	// Build response with HATEOAS links
	baseURL := "http://" + c.Request.Host + "/api/v1"
	response := models.UserResponse{
		User:  *user,
		Links: utils.BuildUserLinks(user.ID, baseURL),
	}

	c.JSON(http.StatusCreated, response)
}

// GetUser handles GET /users/:id
func (h *UserHandler) GetUser(c *gin.Context) {
	// Parse ID from URL parameter
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid ID",
			Message: "User ID must be a number",
			Status:  http.StatusBadRequest,
		})
		return
	}

	// Get user from database
	user, err := h.userRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "Not found",
			Message: "User not found",
			Status:  http.StatusNotFound,
		})
		return
	}

	// Build response with HATEOAS links
	baseURL := "http://" + c.Request.Host + "/api/v1"
	response := models.UserResponse{
		User:  *user,
		Links: utils.BuildUserLinks(user.ID, baseURL),
	}

	c.JSON(http.StatusOK, response)
}

// UpdateUser handles PUT /users/:id
func (h *UserHandler) UpdateUser(c *gin.Context) {
	// Parse ID from URL
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid ID",
			Message: "User ID must be a number",
			Status:  http.StatusBadRequest,
		})
		return
	}

	// Parse update data
	var update models.UserUpdate
	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
			Status:  http.StatusBadRequest,
		})
		return
	}

	// Get existing user
	user, err := h.userRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "Not found",
			Message: "User not found",
			Status:  http.StatusNotFound,
		})
		return
	}

	// Update fields (email cannot be changed per requirements)
	user.Name = update.Name
	user.StreetAddress = update.StreetAddress

	// Save to database
	if err := h.userRepo.Update(user); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Server error",
			Message: "Could not update user",
			Status:  http.StatusInternalServerError,
		})
		return
	}

	// Return updated user
	baseURL := "http://" + c.Request.Host + "/api/v1"
	response := models.UserResponse{
		User:  *user,
		Links: utils.BuildUserLinks(user.ID, baseURL),
	}

	c.JSON(http.StatusOK, response)
}

// GetUserGames handles GET /users/:id/games
func (h *UserHandler) GetUserGames(c *gin.Context) {
	// Parse user ID
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid ID",
			Message: "User ID must be a number",
			Status:  http.StatusBadRequest,
		})
		return
	}

	// Verify user exists
	_, err = h.userRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "Not found",
			Message: "User not found",
			Status:  http.StatusNotFound,
		})
		return
	}

	// Get all games owned by this user
	games, err := h.videoGameRepo.GetByOwnerID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Server error",
			Message: "Could not retrieve games",
			Status:  http.StatusInternalServerError,
		})
		return
	}

	// Build response with HATEOAS links for each game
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
