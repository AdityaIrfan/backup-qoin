package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"saas-be-reconcilelistener-manager/caching"
	"saas-be-reconcilelistener-manager/libs"
	service "saas-be-reconcilelistener-manager/services"
	"time"

	"github.com/Qoin-Digital-Indonesia/qoingohelper"
	redis "github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	redisClient, err := caching.InitPool()
	if err != nil {
		return
	}

	defer redisClient.Close()

	libs.ModelsDb, err = libs.Connect()
	if err != nil {
		qoingohelper.LoggerError(errors.New("Error connection :" + err.Error()))
	}

	reconcileService := service.NewReconcileServiceClient(libs.ModelsDb, redisClient)
	go caching.Worker(redisClient.DB0, "reconcile", context.Background(), reconcileService.ReconcileProcess)

	forever := make(chan bool)
	<-forever
}

// producer pushes a new random item to the queue every second
func producer(redisClient *redis.Client) {
	ctx := context.Background()
	ticker := time.NewTicker(time.Second * 1)
	number := 1

	for {
		select {
		case <-ctx.Done():
			ticker.Stop()
			return
		case <-ticker.C:
			ticketId := uuid.New()

			value := map[string]interface{}{
				"TicketId": ticketId,
				"Number":   number,
			}

			jsonValue, _ := json.Marshal(value)

			// Push a random integer in the queue
			_, err := redisClient.LPush(context.Background(), "reconcile", jsonValue).Result()
			if err != nil {
				fmt.Printf("error pushing to queue: %v", err)
			}

			// fmt.Println("Success pushing ", ticketId)
		}

		if number == 10 {
			break
		}

		number++

		// time.Sleep(time.Second * 1)
	}

	// number := 1
	// for {
	// 	args := &redis.XAddArgs{
	// 		Stream: "reconcile",
	// 		Values: map[string]interface{}{
	// 			"TicketId": uuid.New().String(),
	// 			"Number":   number,
	// 		},
	// 	}
	// 	_, err := redisClient.XAdd(context.Background(), args).Result()
	// 	if err != nil {
	// 		fmt.Printf("Error producing to stream: %v\n", err)
	// 	}

	// 	if number == 10 {
	// 		break
	// 	}

	// 	number++
	// }
}
