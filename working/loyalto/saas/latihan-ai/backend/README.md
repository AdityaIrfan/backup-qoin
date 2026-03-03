# Login Feature Backend

A Go-based login feature implementation with comprehensive validation, JWT authentication, and password security.

## Project Structure

The project follows the structure of `saas-be-voucherengine-module`:

```
backend/
├── main.go                          # Application entry point
├── go.mod                           # Go module definition
├── .env                             # Environment configuration
├── .env.example                     # Example environment configuration
├── controllers/                     # HTTP controllers
│   └── auth_controller.go          # Authentication controller
├── databases/                       # Database connection setup
│   ├── mariadb.go                  # Database initialization
│   └── mock_data.sql               # Mock SQL data
├── errors/                          # Error definitions
│   └── errors.go                   # Custom error types
├── helpers/                         # Utility functions
│   ├── jwt.go                      # JWT token generation/validation
│   └── password.go                 # Password hashing and validation
├── models/                          # Data models
│   ├── user.go                     # User model
│   ├── request.go                  # Request DTOs
│   ├── response.go                 # Response DTOs
│   └── repository/                 # Repository implementations
│       └── user_repository.go      # User repository
│       └── user_repository_test.go # Repository tests
├── service/                         # Business logic
│   └── user_service.go             # User service
├── contracts/                       # Interface definitions
│   ├── repositories.go             # Repository interfaces
│   └── services.go                 # Service interfaces
└── test/                           # Tests
    ├── service/
    │   └── user_service_test.go    # Service tests
    └── api_tests.sh                # API curl tests
```

## Database Schema

### Users Table

```sql
CREATE TABLE users (
    id CHAR(36) PRIMARY KEY,
    username VARCHAR(25) NOT NULL UNIQUE,
    password_hash VARCHAR(100) NOT NULL,
    password_salt VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## API Endpoints

### 1. Register

**POST** `/api/v1/register`

Register a new user.

**Request Body:**
```json
{
  "username": "john_doe",
  "password": "Test@12345",
  "password_confirmation": "Test@12345"
}
```

**Validation Rules:**
- Username: 5-10 characters
- Password: 10-20 characters
- Password must contain:
  - At least 1 uppercase letter
  - At least 1 number
  - At least 1 special character
- Password confirmation must match password

**Response (200 OK):**
```json
{
  "message": "registration successful"
}
```

**Response (400 Bad Request):**
```json
{
  "error": "validation failed",
  "details": [
    {
      "field": "password",
      "message": "password must contain at least one uppercase letter"
    }
  ]
}
```

### 2. Login

**POST** `/api/v1/login`

Authenticate a user and receive a JWT token.

**Request Body:**
```json
{
  "username": "john_doe",
  "password": "Test@12345",
  "password_confirmation": "Test@12345"
}
```

**Response (200 OK):**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response (400 Bad Request):**
```json
{
  "error": "username not found, please register first"
}
```

**Response (401 Unauthorized):**
```json
{
  "error": "invalid credentials"
}
```

## Setup Instructions

### 1. Install Dependencies

```bash
go mod tidy
```

### 2. Configure Environment

Copy `.env.example` to `.env` and update the values:

```bash
cp .env.example .env
```

Edit `.env` with your database and JWT configuration:

```env
PORT=8080
DB_HOST=localhost
DB_PORT=3306
DB_USERNAME=root
DB_PASSWORD=password
DB_NAME=login_db
JWT_SECRET=your-secret-key-here
JWT_EXPIRATION=24h
```

### 3. Create Database

Create a MySQL database:

```sql
CREATE DATABASE login_db;
```

### 4. Run the Application

```bash
go run main.go
```

The server will start on `http://localhost:8080`

## Testing

### Run Repository Tests

```bash
go test ./models/repository -v
```

### Run Service Tests

```bash
go test ./test/service -v
```

### Run API Tests

First, start the server:

```bash
go run main.go
```

Then, in another terminal, run the API tests:

```bash
./test/api_tests.sh
```

## Example Usage with curl

### Register a new user:

```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "password": "Test@12345",
    "password_confirmation": "Test@12345"
  }'
```

### Login:

```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "password": "Test@12345",
    "password_confirmation": "Test@12345"
  }'
```

## Password Security

- Passwords are hashed using SHA-256 with a unique salt per user
- Salt is generated using `crypto/rand` for 32 bytes of randomness
- Salt is concatenated with password before hashing
- Password and salt are stored separately in the database

## JWT Authentication

- JWT tokens are signed using HS256 algorithm
- Tokens include user ID and username in claims
- Token expiration is configurable (default: 24 hours)
- Use the `Authorization` header with `Bearer <token>` for authenticated requests

## Mock Data

To populate the database with mock data, you can use the provided SQL file:

```bash
mysql -u root -p login_db < databases/mock_data.sql
```

**Note:** The mock data uses example hashes. For real usage, generate hashes using the helper functions in `helpers/password.go`.

## Dependencies

- `github.com/gin-gonic/gin` - Web framework
- `github.com/golang-jwt/jwt/v5` - JWT implementation
- `github.com/google/uuid` - UUID generation
- `github.com/joho/godotenv` - Environment variable loading
- `gorm.io/gorm` - ORM
- `gorm.io/driver/mysql` - MySQL driver
- `gorm.io/driver/sqlite` - SQLite driver (for testing)
- `golang.org/x/crypto` - Cryptographic functions
