package caching

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	redis "github.com/go-redis/redis/v8"
)

type RedisClient struct {
	DB0, DB3 *redis.Client
}

func InitPool() (*RedisClient, error) {
	redisDB0, err := initPoolDB0()
	if err != nil {
		return nil, err
	}

	redisDB3, err := initPoolDB3()
	if err != nil {
		return nil, err
	}

	return &RedisClient{
		DB0: redisDB0,
		DB3: redisDB3,
	}, nil
}

func (r *RedisClient) Close() {
	r.DB0.Close()
	r.DB3.Close()
}

func initPoolDB0() (*redis.Client, error) {
	redisDb, err := strconv.Atoi(os.Getenv("REDIS_DB0"))
	if err != nil {
		log.Println("error redis db 0 : ", err)
		return nil, err
	}

	log.Println(os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT"))

	client := redis.NewClient(&redis.Options{
		Addr:       os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT"),
		Password:   os.Getenv("REDIS_PWD"),
		DB:         redisDb,
		MaxRetries: 3,
		PoolSize:   50,
		MaxConnAge: 5 * time.Minute,
	})

	client.Do(context.Background(), "CLIENT", "SETNAME", "saas-be-reconcilelistener-manager-module")
	fmt.Println(client.ClientGetName(context.Background()))

	// ctx := context.Background()
	// _, err = redisPoolClient.Ping(ctx).Result()
	// if err != nil {
	// 	log.Fatal("error redis ping : ", err)
	// 	return
	// }

	return client, nil
}

func initPoolDB3() (*redis.Client, error) {
	redisDb, err := strconv.Atoi(os.Getenv("REDIS_DB3"))
	if err != nil {
		log.Println("error redis db 3 : ", err)
		return nil, err
	}

	log.Println(os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT"))

	client := redis.NewClient(&redis.Options{
		Addr:       os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT"),
		Password:   os.Getenv("REDIS_PWD"),
		DB:         redisDb,
		MaxRetries: 3,
		PoolSize:   50,
		MaxConnAge: 5 * time.Minute,
	})

	client.Do(context.Background(), "CLIENT", "SETNAME", "saas-be-reconcilelistener-manager-module")
	fmt.Println(client.ClientGetName(context.Background()))

	// ctx := context.Background()
	// _, err = redisPoolClient.Ping(ctx).Result()
	// if err != nil {
	// 	log.Fatal("error redis ping : ", err)
	// 	return
	// }

	return client, nil
}
