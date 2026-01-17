-- Users table
CREATE TABLE users (
                       id SERIAL PRIMARY KEY,
                       name VARCHAR(255) NOT NULL,
                       email VARCHAR(255) UNIQUE NOT NULL,
                       password_hash VARCHAR(255) NOT NULL,
                       street_address TEXT NOT NULL,
                       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                       updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Video games table
CREATE TABLE video_games (
                             id SERIAL PRIMARY KEY,
                             name VARCHAR(255) NOT NULL,
                             publisher VARCHAR(255) NOT NULL,
                             year_published INTEGER NOT NULL,
                             gaming_system VARCHAR(100) NOT NULL,
                             condition VARCHAR(20) NOT NULL CHECK (condition IN ('mint', 'good', 'fair', 'poor')),
                             previous_owners INTEGER,
                             owner_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                             created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                             updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for better query performance
CREATE INDEX idx_video_games_owner_id ON video_games(owner_id);
CREATE INDEX idx_video_games_name ON video_games(name);
CREATE INDEX idx_video_games_gaming_system ON video_games(gaming_system);