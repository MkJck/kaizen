# Kaizen Setup Instructions

## Quick Start

### 1. Prerequisites
- Go 1.24.4 or higher
- PostgreSQL 12 or higher

### 2. Database Setup
```sql
-- Connect to PostgreSQL and run:
CREATE DATABASE kaizen;
CREATE USER kaizen_user WITH PASSWORD 'your_password';
GRANT ALL PRIVILEGES ON DATABASE kaizen TO kaizen_user;
```

### 3. Environment Configuration
```bash
# Copy the example environment file
cp env.example .env

# Edit .env with your database credentials:
DB_HOST=localhost
DB_PORT=5432
DB_USER=kaizen_user
DB_PASSWORD=your_password
DB_NAME=kaizen
DB_SSLMODE=disable
SERVER_PORT=8080
JWT_SECRET=your-secret-key-here
```

### 4. Install Dependencies
```bash
go mod tidy
```

### 5. Build and Run
```bash
# Build the application
go build -o kaizen.exe .

# Run the application
./kaizen.exe
# or
go run main.go
```

The server will start on `http://localhost:8080`

### 6. Test the API
```powershell
# Run the test script (PowerShell)
.\test_api.ps1
```

## API Endpoints

### Health Check
- `GET /health` - Check if service is running

### User Management
- `POST /api/v1/users/register` - Register new user
- `POST /api/v1/users/login` - Login user
- `GET /api/v1/users/profile` - Get user profile
- `PUT /api/v1/users/profile` - Update user profile

### Workout Management
- `POST /api/v1/workouts/` - Create workout
- `GET /api/v1/workouts/` - Get all workouts
- `GET /api/v1/workouts/:id` - Get specific workout
- `PUT /api/v1/workouts/:id` - Update workout
- `DELETE /api/v1/workouts/:id` - Delete workout

## Example Usage

### Register a user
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
          }
        ]
      }
    ]
  }'
```

## Troubleshooting

### Database Connection Issues
- Ensure PostgreSQL is running
- Check database credentials in `.env`
- Verify database exists and user has permissions

### Port Already in Use
- Change `SERVER_PORT` in `.env`
- Or kill the process using the port

### Build Errors
- Run `go mod tidy` to ensure dependencies are correct
- Check Go version compatibility

## Development

### Enable Debug Mode
Edit `main.go` and change:
```go
gin.SetMode(gin.DebugMode)
```

### Database Logging
GORM logging is enabled by default. Database queries will be logged to console.

### Hot Reload (Optional)
Install `air` for hot reloading:
```bash
go install github.com/cosmtrek/air@latest
air
``` 