# Kaizen - Workout Tracker

A RESTful API for tracking workouts, exercises, and sets built with Go, Gin, and PostgreSQL.

## Features

- **User Management**: Registration, login, and profile management
- **Workout Tracking**: Create, read, update, and delete workouts
- **Exercise Management**: Track exercises within workouts
- **Set Tracking**: Record sets with reps, weight, duration, and distance
- **RESTful API**: Clean and intuitive API endpoints
- **PostgreSQL**: Robust database with automatic migrations

## Tech Stack

- **Backend**: Go 1.24.4
- **Framework**: Gin
- **ORM**: GORM
- **Database**: PostgreSQL
- **Authentication**: bcrypt for password hashing

## Project Structure

```
kaizen/
├── config/          # Configuration management
├── database/        # Database connection and initialization
├── handlers/        # HTTP request handlers
├── models/          # Data models and structures
├── main.go          # Application entry point
├── go.mod           # Go module dependencies
├── go.sum           # Dependency checksums
└── env.example      # Environment variables template
```

## Installation

### Prerequisites

- Go 1.24.4 or higher
- PostgreSQL 12 or higher

### Setup

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd kaizen
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Set up PostgreSQL database**
   ```sql
   CREATE DATABASE kaizen;
   CREATE USER kaizen_user WITH PASSWORD 'your_password';
   GRANT ALL PRIVILEGES ON DATABASE kaizen TO kaizen_user;
   ```

4. **Configure environment variables**
   ```bash
   cp env.example .env
   # Edit .env with your database credentials
   ```

5. **Run the application**
   ```bash
   go run main.go
   ```

The server will start on `http://localhost:8080`

## API Endpoints

### Health Check
- `GET /health` - Check if the service is running

### User Management
- `POST /api/v1/users/register` - Register a new user
- `POST /api/v1/users/login` - Login user
- `GET /api/v1/users/profile` - Get user profile
- `PUT /api/v1/users/profile` - Update user profile

### Workout Management
- `POST /api/v1/workouts/` - Create a new workout
- `GET /api/v1/workouts/` - Get all workouts for user
- `GET /api/v1/workouts/:id` - Get specific workout
- `PUT /api/v1/workouts/:id` - Update workout
- `DELETE /api/v1/workouts/:id` - Delete workout

## Data Models

### User
```json
{
  "id": 1,
  "username": "john_doe",
  "email": "john@example.com",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### Workout
```json
{
  "id": 1,
  "user_id": 1,
  "name": "Upper Body Strength",
  "description": "Focus on chest and back",
  "date": "2024-01-01T00:00:00Z",
  "duration": 60,
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z",
  "exercises": [...]
}
```

### Exercise
```json
{
  "id": 1,
  "workout_id": 1,
  "name": "Bench Press",
  "description": "Flat bench press",
  "category": "strength",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z",
  "sets": [...]
}
```

### Set
```json
{
  "id": 1,
  "exercise_id": 1,
  "reps": 10,
  "weight": 80.5,
  "duration": 0,
  "distance": 0,
  "notes": "Felt strong today",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

## Example API Usage

### Register a new user
```bash
curl -X POST http://localhost:8080/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "email": "john@example.com",
    "password": "password123"
  }'
```

### Create a workout
```bash
curl -X POST http://localhost:8080/api/v1/workouts/ \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Upper Body Strength",
    "description": "Focus on chest and back",
    "date": "2024-01-01T00:00:00Z",
    "duration": 60,
    "exercises": [
      {
        "name": "Bench Press",
        "description": "Flat bench press",
        "category": "strength",
        "sets": [
          {
            "reps": 10,
            "weight": 80.5,
            "notes": "Warm up set"
          },
          {
            "reps": 8,
            "weight": 100.0,
            "notes": "Working set"
          }
        ]
      }
    ]
  }'
```

### Get all workouts
```bash
curl -X GET http://localhost:8080/api/v1/workouts/
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | Database username | `postgres` |
| `DB_PASSWORD` | Database password | `` |
| `DB_NAME` | Database name | `kaizen` |
| `DB_SSLMODE` | SSL mode | `disable` |
| `SERVER_PORT` | Server port | `8080` |
| `JWT_SECRET` | JWT secret key | `your-secret-key` |

## Development

### Running in Development Mode
```bash
gin.SetMode(gin.DebugMode)
```

### Database Migrations
The application automatically runs migrations on startup using GORM's `AutoMigrate` feature.

### Logging
GORM logging is enabled by default. Database queries will be logged to the console.

## Future Enhancements

- JWT authentication implementation
- Workout templates
- Progress tracking and analytics
- Exercise library
- Social features (sharing workouts)
- Mobile app support
- Export functionality (CSV, PDF)

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License. 