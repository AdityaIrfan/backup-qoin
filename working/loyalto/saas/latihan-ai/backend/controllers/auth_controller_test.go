package controllers

import (
	"backend/helpers"
	"backend/models"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// MockUserService is a mock implementation of UserService for controller testing
type MockUserServiceForController struct {
	users map[uuid.UUID]*models.User
}

func NewMockUserServiceForController() *MockUserServiceForController {
	return &MockUserServiceForController{
		users: make(map[uuid.UUID]*models.User),
	}
}

func (m *MockUserServiceForController) Login(username, password string) (string, error) {
	// Find user
	var foundUser *models.User
	for _, user := range m.users {
		if user.Username == username {
			foundUser = user
			break
		}
	}

	if foundUser == nil {
		return "", nil // User not found
	}

	// Validate password
	if !helpers.ValidatePassword(password, foundUser.PasswordSalt, foundUser.PasswordHash) {
		return "", nil // Invalid password
	}

	// Return mock token
	return "mock-jwt-token-" + username, nil
}

func (m *MockUserServiceForController) Register(username, password string) error {
	// Check duplicate
	for _, user := range m.users {
		if user.Username == username {
			return nil // Duplicate
		}
	}

	// Create user
	salt, _ := helpers.GenerateSalt()
	hash := helpers.HashPassword(password, salt)
	user := &models.User{
		ID:           uuid.New(),
		Username:     username,
		PasswordHash: hash,
		PasswordSalt: salt,
	}
	m.users[user.ID] = user
	return nil
}

func (m *MockUserServiceForController) GetUserByID(id uuid.UUID) (*models.User, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, nil
	}
	return user, nil
}

func (m *MockUserServiceForController) AddTestUser(username, password string) {
	salt, _ := helpers.GenerateSalt()
	hash := helpers.HashPassword(password, salt)
	user := &models.User{
		ID:           uuid.New(),
		Username:     username,
		PasswordHash: hash,
		PasswordSalt: salt,
	}
	m.users[user.ID] = user
}

func setupTestController(mockService *MockUserServiceForController) *AuthController {
	return NewAuthController(mockService)
}

func performRequest(r *gin.Engine, method, path string, body interface{}) *httptest.ResponseRecorder {
	var reqBody []byte
	if body != nil {
		reqBody, _ = json.Marshal(body)
	}

	req, _ := http.NewRequest(method, path, bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ============================================================================
// LOGIN CONTROLLER TESTS
// ============================================================================

func TestAuthController_Login_Success(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	mockService.AddTestUser("user01", "Test@12345")
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/login", controller.Login)

	// Act
	w := performRequest(router, "POST", "/login", map[string]string{
		"username":              "user01",
		"password":              "Test@12345",
		"password_confirmation": "Test@12345",
	})

	// Assert
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["token"] == "" {
		t.Error("Expected token in response")
	}
}

func TestAuthController_Login_PasswordConfirmationMismatch(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/login", controller.Login)

	// Act
	w := performRequest(router, "POST", "/login", map[string]string{
		"username":              "user01",
		"password":              "Test@12345",
		"password_confirmation": "Different@123",
	})

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["error"] == nil {
		t.Error("Expected error in response")
	}
}

// Username validation tests (5-10 characters)
func TestAuthController_Login_UsernameTooShort(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/login", controller.Login)

	// Act
	w := performRequest(router, "POST", "/login", map[string]string{
		"username":              "usr",
		"password":              "Test@12345",
		"password_confirmation": "Test@12345",
	})

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for username too short, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["error"] == nil {
		t.Error("Expected error in response")
	}
}

func TestAuthController_Login_UsernameTooLong(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/login", controller.Login)

	// Act
	w := performRequest(router, "POST", "/login", map[string]string{
		"username":              "verylonguser",
		"password":              "Test@12345",
		"password_confirmation": "Test@12345",
	})

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for username too long, got %d", w.Code)
	}
}

// Password validation tests (10-20 chars, 1 uppercase, 1 special, 1 number)
func TestAuthController_Login_PasswordTooShort(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/login", controller.Login)

	// Act
	w := performRequest(router, "POST", "/login", map[string]string{
		"username":              "user01",
		"password":              "Short1!",
		"password_confirmation": "Short1!",
	})

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for password too short, got %d", w.Code)
	}
}

func TestAuthController_Login_PasswordTooLong(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/login", controller.Login)

	// Act
	w := performRequest(router, "POST", "/login", map[string]string{
		"username":              "user01",
		"password":              "VeryLongPassword123!",
		"password_confirmation": "VeryLongPassword123!",
	})

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for password too long, got %d", w.Code)
	}
}

func TestAuthController_Login_PasswordNoUppercase(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/login", controller.Login)

	// Act
	w := performRequest(router, "POST", "/login", map[string]string{
		"username":              "user01",
		"password":              "lowercase1!",
		"password_confirmation": "lowercase1!",
	})

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for password without uppercase, got %d", w.Code)
	}
}

func TestAuthController_Login_PasswordNoNumber(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/login", controller.Login)

	// Act
	w := performRequest(router, "POST", "/login", map[string]string{
		"username":              "user01",
		"password":              "NoNumber!",
		"password_confirmation": "NoNumber!",
	})

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for password without number, got %d", w.Code)
	}
}

func TestAuthController_Login_PasswordNoSpecial(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/login", controller.Login)

	// Act
	w := performRequest(router, "POST", "/login", map[string]string{
		"username":              "user01",
		"password":              "NoSpecial123",
		"password_confirmation": "NoSpecial123",
	})

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for password without special char, got %d", w.Code)
	}
}

// ============================================================================
// REGISTER CONTROLLER TESTS
// ============================================================================

func TestAuthController_Register_Success(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/register", controller.Register)

	// Act
	w := performRequest(router, "POST", "/register", map[string]string{
		"username":              "user01",
		"password":              "Test@12345",
		"password_confirmation": "Test@12345",
	})

	// Assert
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["message"] != "registration successful" {
		t.Errorf("Expected 'registration successful', got '%s'", response["message"])
	}
}

func TestAuthController_Register_PasswordConfirmationMismatch(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/register", controller.Register)

	// Act
	w := performRequest(router, "POST", "/register", map[string]string{
		"username":              "user01",
		"password":              "Test@12345",
		"password_confirmation": "Different@123",
	})

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

// Username validation tests for registration
func TestAuthController_Register_UsernameTooShort(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/register", controller.Register)

	// Act
	w := performRequest(router, "POST", "/register", map[string]string{
		"username":              "usr",
		"password":              "Test@12345",
		"password_confirmation": "Test@12345",
	})

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for username too short, got %d", w.Code)
	}
}

func TestAuthController_Register_UsernameTooLong(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/register", controller.Register)

	// Act
	w := performRequest(router, "POST", "/register", map[string]string{
		"username":              "verylonguser",
		"password":              "Test@12345",
		"password_confirmation": "Test@12345",
	})

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for username too long, got %d", w.Code)
	}
}

// Password validation tests for registration
func TestAuthController_Register_PasswordTooShort(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/register", controller.Register)

	// Act
	w := performRequest(router, "POST", "/register", map[string]string{
		"username":              "user01",
		"password":              "Short1!",
		"password_confirmation": "Short1!",
	})

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for password too short, got %d", w.Code)
	}
}

func TestAuthController_Register_PasswordTooLong(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/register", controller.Register)

	// Act
	w := performRequest(router, "POST", "/register", map[string]string{
		"username":              "user01",
		"password":              "VeryLongPassword123!",
		"password_confirmation": "VeryLongPassword123!",
	})

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for password too long, got %d", w.Code)
	}
}

func TestAuthController_Register_PasswordNoUppercase(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/register", controller.Register)

	// Act
	w := performRequest(router, "POST", "/register", map[string]string{
		"username":              "user01",
		"password":              "lowercase1!",
		"password_confirmation": "lowercase1!",
	})

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for password without uppercase, got %d", w.Code)
	}
}

func TestAuthController_Register_PasswordNoNumber(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/register", controller.Register)

	// Act
	w := performRequest(router, "POST", "/register", map[string]string{
		"username":              "user01",
		"password":              "NoNumber!",
		"password_confirmation": "NoNumber!",
	})

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for password without number, got %d", w.Code)
	}
}

func TestAuthController_Register_PasswordNoSpecial(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	mockService := NewMockUserServiceForController()
	controller := setupTestController(mockService)
	router := gin.New()
	router.POST("/register", controller.Register)

	// Act
	w := performRequest(router, "POST", "/register", map[string]string{
		"username":              "user01",
		"password":              "NoSpecial123",
		"password_confirmation": "NoSpecial123",
	})

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for password without special char, got %d", w.Code)
	}
}
