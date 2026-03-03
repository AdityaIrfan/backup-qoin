package utils

import (
	"databunker-go/types"
	"fmt"
)

func ValidateCreateUserRequest(req *types.CreateUserRequest) error {
	return nil
}

// ValidateMethodAppRecord validates method that databunker provides.
//
// It takes 1 parameter os string:
//
//	method: one of ['token', 'login', 'email', 'phone', 'custom'].
//
// It returns error 'method is not available' if method doesn't match with one of those methods above
func ValidateMethodAppRecord(method string) error {
	switch method {
	case "token":
		return nil
	case "login":
		return nil
	case "email":
		return nil
	case "phone":
		return nil
	case "custom":
		return nil
	default:
		return fmt.Errorf("method is not available")
	}
}
