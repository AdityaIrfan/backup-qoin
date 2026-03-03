package caching

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	redis "github.com/go-redis/redis/v8"
)

func Worker(client *redis.Client, workerName string, ctx context.Context, executedFunction func(res map[string]interface{})) {
	for {
		result, err := client.BRPop(ctx, 0, workerName).Result()
		if err != nil {
			fmt.Printf("error popping from queue: %v\n", err)
			continue
		}

		var res map[string]interface{}
		json.Unmarshal([]byte(result[1]), &res)

		fmt.Println("POP : ", res)

		// Execute function
		executedFunction(res)
	}
}

func GetRedis(redisClient *redis.Client, id string) (result string, err error) {

	// _, err = client.Ping(client.Context()).Result()
	// if err != nil {
	// 	log.Fatal("error redis ping : ", err)
	// 	return
	// }

	ctx := context.Background()
	getRedis := redisClient.Get(ctx, id)

	if getRedis == nil {
		return
	}

	if err = getRedis.Err(); err != nil {
		return

	}

	return getRedis.Result()
}

func StoreRedis(redisClient *redis.Client, id string, data interface{}, duration time.Duration) (err error) {

	log.Printf("store into redis. key : %v, data : %v, duration : %v\n", id, data, duration)

	// _, err = client.Ping(client.Context()).Result()
	// if err != nil {
	// 	log.Fatal("error redis ping : ", err)
	// 	return
	// }

	jsonData, _ := json.Marshal(data)

	if duration == 0 {
		ctx := context.Background()
		err = redisClient.Set(ctx, id, string(jsonData), 0).Err()
		if err != nil {
			log.Println("redis error : ", err)
		}
		return
	} else {
		ctx := context.Background()
		err = redisClient.Set(ctx, id, string(jsonData), duration).Err()
		if err != nil {
			log.Println("redis error : ", err)
		}

		return
	}

}

func DeleteRedis(redisClient *redis.Client, id string) (err error) {
	// _, err = client.Ping(client.Context()).Result()
	// if err != nil {
	// 	log.Fatal("error redis ping : ", err)
	// 	return
	// }

	ctx := context.Background()
	err = redisClient.Del(ctx, id).Err()
	if err != nil {
		log.Println("Error Delete Redis : ", err)
		return
	}

	return
}

func UpdateKeyValue(redisClient *redis.Client, oldId string, newId string, newValue interface{}, duration time.Duration) (err error) {
	err = DeleteRedis(redisClient, oldId)
	if err != nil {
		return
	}

	err = StoreRedis(redisClient, newId, newValue, duration)
	if err != nil {
		return
	}

	return
}
