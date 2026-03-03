package main

import (
	d "databunker-go"
	"fmt"
	"log"
)

func main() {
	config := &d.Config{
		BaseURL: "http://localhost:3000",
		Token:   "DEMO",
		Debug:   true,
	}
	client, err := d.NewClient(config)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to initiate databunker client: %w", err))
	}

	if err := client.Ping(); err != nil {
		log.Fatal(err)
	}
}
