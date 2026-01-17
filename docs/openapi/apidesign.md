# API Endpoints

## User Management
- POST /users - Register new user
- GET /users/{id} - Get user details
- PUT /users/{id} - Update user details
- GET /users/{id}/games - Get games owned by user

## Video Games
- POST /games - Create new game listing
- GET /games - Search/list all games
- GET /games/{id} - Get specific game
- PUT /games/{id} - Update game details
- DELETE /games/{id} - Remove game listing

## Authentication (Extra Credit)
- POST /auth/login - Login and receive token
- POST /auth/logout - Logout