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

	userCreateRequest := &types.CreateUserRequest{
		Email:     "email3@email.com",
		Phone:     "+6281412256123",
		Login:     "username3",
		Firstname: "firstname",
		Lastname:  "lastname",
		Country:   "Indonesia",
		Custom: map[string]interface{}{
			"Company": "PT QOIN DIGITAL INDONESIA",
			"Address": "Jakarta",
		},
	}

	// Create user
	resCreate, err := client.Users.Create(userCreateRequest)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to create user: %w", err))
	}

	fmt.Println("=== Result create user ====")
	utils.PrintPrettyStruct(resCreate)
	fmt.Println("======================")

	appRecordCreateRequest := map[string]interface{}{
		"payment_method":  "CC",
		"payment_channel": "VISA",
		"value":           "12345678910",
	}
	resCreateAppRecord, err := client.AppRecord.Create("token", resCreate.Token, "payments", appRecordCreateRequest)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to create app record: %w", err))
	}

	fmt.Println("=== Result create app record ====")
	utils.PrintPrettyStruct(resCreateAppRecord)
	fmt.Println("======================")

	resGetDetail, err := client.AppRecord.Get("token", resCreate.Token, "payments")
	if err != nil {
		log.Fatal(fmt.Errorf("failed to get detail app record: %w", err))
	}

	fmt.Println("=== Result get detail app record ====")
	utils.PrintPrettyStruct(resGetDetail)
	fmt.Println("======================")

	appRecordUpdateRequest := map[string]interface{}{
		"payment_method":  "VA",
		"payment_channel": "BCA",
		"value":           "987654321",
	}
	resUpdate, err := client.AppRecord.Update("token", resCreate.Token, "payments", appRecordUpdateRequest)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to update app record: %w", err))
	}

	fmt.Println("=== Result get detail app record ====")
	utils.PrintPrettyStruct(resUpdate)
	fmt.Println("======================")

	resGetDetail, err = client.AppRecord.Get("token", resCreate.Token, "payments")
	if err != nil {
		log.Fatal(fmt.Errorf("failed to get detail app record after update: %w", err))
	}

	fmt.Println("=== Result get detail app record after update ====")
	utils.PrintPrettyStruct(resGetDetail)
	fmt.Println("======================")

	resDelete, err := client.AppRecord.Delete("token", resCreate.Token, "payments")
	if err != nil {
		log.Fatal(fmt.Errorf("failed to delete app record: %w", err))
	}

	fmt.Println("=== Result get delete app record ====")
	utils.PrintPrettyStruct(resDelete)
	fmt.Println("======================")
}
