package api

import (
	"databunker-go/types"
	"databunker-go/utils"
	"fmt"
	"net/http"
	"time"
)

type UsersAPI struct {
	base *BaseAPI
}

func NewUsersAPI(base *BaseAPI) *UsersAPI {
	return &UsersAPI{
		base: base,
	}
}

// Create creates a new user record
//
// It takes 1 parameters *types.CreateUserRequest.
//
//	type CreateUserRequest struct {
//		Email     string
//		Phone     string
//		Login     string
//		Firstname string
//		Lastname  string
//		Country   string
//		Custom    map[string]interface{}
//		CreatedAt time.Time
//	}
//
// It returns user response and error if request failed
//
//	user response : &types.UserResponse{
//						Status string -> "ok",
//						Token  string -> "4bf97756-f83d-ec2b-e5bd-6c4407e9a34e"
//				  	}
func (u *UsersAPI) Create(req *types.CreateUserRequest) (*types.UserResponse, error) {
	if err := utils.ValidateCreateUserRequest(req); err != nil {
		return nil, err
	}

	req.CreatedAt = time.Now()
	var result types.UserResponse
	if err := u.base.makeRequest(http.MethodPost, "/v1/user", req, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetByToken retrieves a user by their token
//
// It takes 1 parameters of string:
//
//	token: user's token
//
// It returns user data and error if request failed
//
//	user data : &User{
//		Token     string
//		Email     string
//		Phone     string
//		Login     string
//		Firstname string
//		Lastname  string
//		Country   string
//		Custom    map[string]interface{}
//		CreatedAt time.Time
//		UpdatedAt time.Time
//	}
func (u *UsersAPI) GetByToken(token string) (*types.User, error) {
	if token == "" {
		return nil, fmt.Errorf("token cannot be empty")
	}

	var result types.UserResponse
	path := fmt.Sprintf("/v1/user/token/%s", token)
	if err := u.base.makeRequest(http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return result.User, nil
}

// GetByEmail retrieves a user by their email.
//
// It takes 1 parameters of string:
//
//	email: user's email
//
// It returns user data and error if request failed
//
//	user data : &User{
//		Token     string
//		Email     string
//		Phone     string
//		Login     string
//		Firstname string
//		Lastname  string
//		Country   string
//		Custom    map[string]interface{}
//		CreatedAt time.Time
//		UpdatedAt time.Time
//	}
func (u *UsersAPI) GetByEmail(email string) (*types.User, error) {
	// if !utils.IsValidEmail(email) {
	// return nil, fmt.Errorf("invalid email format")
	// }

	var result types.UserResponse
	path := fmt.Sprintf("/v1/user/email/%s", email)
	err := u.base.makeRequest("GET", path, nil, &result)
	if err != nil {
		return nil, err
	}

	return result.User, nil
}

// GetByEmail retrieves a user by their phone.
//
// It takes 1 parameters of string:
//
//	phone: user's phone
//
// It returns user data and error if request failed
//
//	user data : &User{
//		Token     string
//		Email     string
//		Phone     string
//		Login     string
//		Firstname string
//		Lastname  string
//		Country   string
//		Custom    map[string]interface{}
//		CreatedAt time.Time
//		UpdatedAt time.Time
//	}
func (u *UsersAPI) GetByPhone(phone string) (*types.User, error) {
	// if !utils.IsValidEmail(email) {
	// return nil, fmt.Errorf("invalid email format")
	// }

	var result types.UserResponse
	path := fmt.Sprintf("/v1/user/phone/%s", phone)
	err := u.base.makeRequest("GET", path, nil, &result)
	if err != nil {
		return nil, err
	}

	return result.User, nil
}

// GetByEmail retrieves a user by their phone
//
// It takes 1 parameters of string:
//
//	login: user's login(username)
//
// It returns user data and error if request failed
//
//	user data : &User{
//		Token     string
//		Email     string
//		Phone     string
//		Login     string
//		Firstname string
//		Lastname  string
//		Country   string
//		Custom    map[string]interface{}
//		CreatedAt time.Time
//		UpdatedAt time.Time
//	}
func (u *UsersAPI) GetByLogin(login string) (*types.User, error) {
	// if !utils.IsValidEmail(email) {
	// return nil, fmt.Errorf("invalid email format")
	// }

	var result types.UserResponse
	path := fmt.Sprintf("/v1/user/login/%s", login)
	err := u.base.makeRequest("GET", path, nil, &result)
	if err != nil {
		return nil, err
	}

	return result.User, nil
}

// Update updates a user by their token
//
// It takes 1 parameters *types.UpdateUserRequest.
//
//	type UpdateUserRequest struct {
//		Email     *string
//		Phone     *string
//		Login     *string
//		Firstname *string
//		Lastname  *string
//		Country   *string
//		Custom    map[string]interface{}
//		UpdatedAt time.Time
//	}
//
// It returns user response and error if request failed
//
//	user response : &types.UserResponse{
//						Status string -> "ok",
//						Token  string -> "4bf97756-f83d-ec2b-e5bd-6c4407e9a34e"
//				  	}
func (u *UsersAPI) Update(token string, req *types.UpdateUserRequest) (*types.UserResponse, error) {
	if token == "" {
		return nil, fmt.Errorf("token cannot be empty")
	}

	req.UpdatedAt = time.Now()
	var result types.UserResponse
	path := fmt.Sprintf("/v1/user/token/%s", token)
	err := u.base.makeRequest("PUT", path, req, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Delete deletes a user by their token
//
// It takes 1 parameters of string:
//
//	token: user's token
//
// It returns error if request failed
func (u *UsersAPI) Delete(token string) error {
	if token == "" {
		return fmt.Errorf("token cannot be empty")
	}

	path := fmt.Sprintf("/v1/user/token/%s", token)
	return u.base.makeRequest("DELETE", path, nil, nil)
}
