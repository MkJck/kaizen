# Kaizen API Test Script
# Make sure the server is running before executing this script

$baseUrl = "http://localhost:8080"

Write-Host "Testing Kaizen Workout Tracker API" -ForegroundColor Green
Write-Host "==================================" -ForegroundColor Green

# Test health endpoint
Write-Host "`n1. Testing health endpoint..." -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$baseUrl/health" -Method GET
    Write-Host "Health check: $($response.status) - $($response.message)" -ForegroundColor Green
} catch {
    Write-Host "Health check failed: $($_.Exception.Message)" -ForegroundColor Red
}

# Test user registration
Write-Host "`n2. Testing user registration..." -ForegroundColor Yellow
$registerData = @{
    username = "testuser"
    email = "test@example.com"
    password = "password123"
} | ConvertTo-Json

try {
    $response = Invoke-RestMethod -Uri "$baseUrl/api/v1/users/register" -Method POST -Body $registerData -ContentType "application/json"
    Write-Host "User registered successfully: $($response.username)" -ForegroundColor Green
} catch {
    Write-Host "User registration failed: $($_.Exception.Message)" -ForegroundColor Red
}

# Test user login
Write-Host "`n3. Testing user login..." -ForegroundColor Yellow
$loginData = @{
    username = "testuser"
    password = "password123"
} | ConvertTo-Json

try {
    $response = Invoke-RestMethod -Uri "$baseUrl/api/v1/users/login" -Method POST -Body $loginData -ContentType "application/json"
    Write-Host "Login successful: $($response.message)" -ForegroundColor Green
} catch {
    Write-Host "Login failed: $($_.Exception.Message)" -ForegroundColor Red
}

# Test workout creation
Write-Host "`n4. Testing workout creation..." -ForegroundColor Yellow
$workoutData = @{
    name = "Upper Body Strength"
    description = "Focus on chest and back"
    date = "2024-01-01T00:00:00Z"
    duration = 60
    exercises = @(
        @{
            name = "Bench Press"
            description = "Flat bench press"
            category = "strength"
            sets = @(
                @{
                    reps = 10
                    weight = 80.5
                    notes = "Warm up set"
                },
                @{
                    reps = 8
                    weight = 100.0
                    notes = "Working set"
                }
            )
        }
    )
} | ConvertTo-Json -Depth 10

try {
    $response = Invoke-RestMethod -Uri "$baseUrl/api/v1/workouts/" -Method POST -Body $workoutData -ContentType "application/json"
    Write-Host "Workout created successfully: $($response.name)" -ForegroundColor Green
    $workoutId = $response.id
} catch {
    Write-Host "Workout creation failed: $($_.Exception.Message)" -ForegroundColor Red
}

# Test getting all workouts
Write-Host "`n5. Testing get all workouts..." -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$baseUrl/api/v1/workouts/" -Method GET
    Write-Host "Retrieved $($response.Count) workouts" -ForegroundColor Green
} catch {
    Write-Host "Get workouts failed: $($_.Exception.Message)" -ForegroundColor Red
}

# Test getting specific workout
if ($workoutId) {
    Write-Host "`n6. Testing get specific workout..." -ForegroundColor Yellow
    try {
        $response = Invoke-RestMethod -Uri "$baseUrl/api/v1/workouts/$workoutId" -Method GET
        Write-Host "Retrieved workout: $($response.name)" -ForegroundColor Green
    } catch {
        Write-Host "Get specific workout failed: $($_.Exception.Message)" -ForegroundColor Red
    }
}

Write-Host "`nAPI testing completed!" -ForegroundColor Green 