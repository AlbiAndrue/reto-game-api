package database

import (
	"database/sql"
	"fmt"
	"github.com/YOUR-USERNAME/retro-game-exchange-api/internal/models"
)

type VideoGameRepository struct {
	db *DB
}

func NewVideoGameRepository(db *DB) *VideoGameRepository {
	return &VideoGameRepository{db: db}
}

func (r *VideoGameRepository) Create(game *models.VideoGame) error {
	query := `
        INSERT INTO video_games (name, publisher, year_published, gaming_system, condition, previous_owners, owner_id)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
        RETURNING id, created_at, updated_at
    `
	err := r.db.QueryRow(
		query,
		game.Name,
		game.Publisher,
		game.YearPublished,
		game.GamingSystem,
		game.Condition,
		game.PreviousOwners,
		game.OwnerID,
	).Scan(&game.ID, &game.CreatedAt, &game.UpdatedAt)

	if err != nil {
		return fmt.Errorf("error creating video game: %w", err)
	}
	return nil
}

func (r *VideoGameRepository) GetByID(id int64) (*models.VideoGame, error) {
	game := &models.VideoGame{}
	query := `
        SELECT id, name, publisher, year_published, gaming_system, condition, previous_owners, owner_id, created_at, updated_at
        FROM video_games
        WHERE id = $1
    `
	err := r.db.QueryRow(query, id).Scan(
		&game.ID,
		&game.Name,
		&game.Publisher,
		&game.YearPublished,
		&game.GamingSystem,
		&game.Condition,
		&game.PreviousOwners,
		&game.OwnerID,
		&game.CreatedAt,
		&game.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("video game not found")
	}
	if err != nil {
		return nil, fmt.Errorf("error getting video game: %w", err)
	}
	return game, nil
}

func (r *VideoGameRepository) GetAll() ([]*models.VideoGame, error) {
	query := `
        SELECT id, name, publisher, year_published, gaming_system, condition, previous_owners, owner_id, created_at, updated_at
        FROM video_games
        ORDER BY created_at DESC
    `
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error getting video games: %w", err)
	}
	defer rows.Close()

	var games []*models.VideoGame
	for rows.Next() {
		game := &models.VideoGame{}
		err := rows.Scan(
			&game.ID,
			&game.Name,
			&game.Publisher,
			&game.YearPublished,
			&game.GamingSystem,
			&game.Condition,
			&game.PreviousOwners,
			&game.OwnerID,
			&game.CreatedAt,
			&game.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning video game: %w", err)
		}
		games = append(games, game)
	}
	return games, nil
}

func (r *VideoGameRepository) GetByOwnerID(ownerID int64) ([]*models.VideoGame, error) {
	query := `
        SELECT id, name, publisher, year_published, gaming_system, condition, previous_owners, owner_id, created_at, updated_at
        FROM video_games
        WHERE owner_id = $1
        ORDER BY created_at DESC
    `
	rows, err := r.db.Query(query, ownerID)
	if err != nil {
		return nil, fmt.Errorf("error getting video games by owner: %w", err)
	}
	defer rows.Close()

	var games []*models.VideoGame
	for rows.Next() {
		game := &models.VideoGame{}
		err := rows.Scan(
			&game.ID,
			&game.Name,
			&game.Publisher,
			&game.YearPublished,
			&game.GamingSystem,
			&game.Condition,
			&game.PreviousOwners,
			&game.OwnerID,
			&game.CreatedAt,
			&game.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning video game: %w", err)
		}
		games = append(games, game)
	}
	return games, nil
}

func (r *VideoGameRepository) Update(game *models.VideoGame) error {
	query := `
        UPDATE video_games
        SET name = $1, publisher = $2, year_published = $3, gaming_system = $4, 
            condition = $5, previous_owners = $6, updated_at = CURRENT_TIMESTAMP
        WHERE id = $7
        RETURNING updated_at
    `
	err := r.db.QueryRow(
		query,
		game.Name,
		game.Publisher,
		game.YearPublished,
		game.GamingSystem,
		game.Condition,
		game.PreviousOwners,
		game.ID,
	).Scan(&game.UpdatedAt)

	if err != nil {
		return fmt.Errorf("error updating video game: %w", err)
	}
	return nil
}

func (r *VideoGameRepository) Delete(id int64) error {
	query := `DELETE FROM video_games WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("error deleting video game: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking deletion: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("video game not found")
	}
	return nil
}
