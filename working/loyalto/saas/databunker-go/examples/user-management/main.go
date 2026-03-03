package main

import (
	d "databunker-go"
	"databunker-go/types"
	"databunker-go/utils"
	"fmt"
	"log"
)

func main() {
	config := d.Config{
		BaseURL: "http://localhost:3000",
		Token:   "DEMO",
		Debug:   true,
	}

	client, err := d.NewClient(&config)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to initiate databunker client: %w", err))
	}

	user := &types.CreateUserRequest{
		Email:     "email@email.com",
		Phone:     "+6281412256123",
		Login:     "username",
		Firstname: "firstname",
		Lastname:  "lastname",
		Country:   "Indonesia",
		Custom: map[string]interface{}{
			"Company": "PT QOIN DIGITAL INDONESIA",
			"Address": "Jakarta",
		},
	}

	resCreate, err := client.Users.Create(user)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to create user: %w", err))
	}

	fmt.Println("=== Result create ====")
	utils.PrintPrettyStruct(resCreate)
	fmt.Println("======================")

	resGetUserByToken, err := client.Users.GetByToken(resCreate.Token)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to get user detail by token: %w", err))
	}

	fmt.Printf("\n=== Result get detail user by token %s ====\n", resCreate.Token)
	utils.PrintPrettyStruct(resGetUserByToken)
	fmt.Println("======================")

	resGetUserByPhone, err := client.Users.GetByPhone(user.Phone)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to get user detail by phone: %w", err))
	}

	fmt.Printf("\n=== Result get detail user by phone %s ====\n", user.Phone)
	utils.PrintPrettyStruct(resGetUserByPhone)
	fmt.Println("======================")

	resGetUserByLogin, err := client.Users.GetByLogin(user.Login)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to get user detail by login: %w", err))
	}

	fmt.Printf("\n=== Result get detail user by login %s ====\n", user.Login)
	utils.PrintPrettyStruct(resGetUserByLogin)
	fmt.Println("======================")

	resGetUserByEmail, err := client.Users.GetByEmail(user.Email)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to get user detail by email: %w", err))
	}

	fmt.Printf("\n=== Result get detail user by email %s ====\n", user.Email)
	utils.PrintPrettyStruct(resGetUserByEmail)
	fmt.Println("======================")

	emailUpdate := "emailupdate@email.com"
	updateReq := &types.UpdateUserRequest{
		Email: &emailUpdate,
	}

	resUpdate, err := client.Users.Update(resCreate.Token, updateReq)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to get user detail by email: %w", err))
	}

	fmt.Println("\n=== Result update ====")
	utils.PrintPrettyStruct(resUpdate)
	fmt.Println("======================")

	resGetUserByEmail, err = client.Users.GetByEmail(*updateReq.Email)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to get user detail by email after update: %w", err))
	}

	fmt.Printf("\n=== Result get detail user by email %s after update ====\n", user.Email)
	utils.PrintPrettyStruct(resGetUserByEmail)
	fmt.Println("======================")
}
