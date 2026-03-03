package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	rpc "websocket-notification/rpc"

	"google.golang.org/grpc"
)

var retryPolicy = `{
	"methodConfig": [{
		"waitForReady": true,
		"retryPolicy": {
			"MaxAttempts": 3,
			"InitialBackoff": ".01s",
			"MaxBackoff": ".01s",
			"BackoffMultiplier": 1.0,
			"RetryableStatusCodes": [ "UNAVAILABLE" ]
		}
	}]
}`

func NewNotificationManagerGrpc() (rpcConn *grpc.ClientConn, err error) {
	rpcAddress := fmt.Sprintf("%v:%v",
		"localhost",
		"9001",
	)

	rpcConn, err = grpc.Dial(rpcAddress, grpc.WithInsecure(), grpc.WithDefaultServiceConfig(retryPolicy))
	if err != nil {
		log.Fatalf("connection failure : %v", err)
	}
	return rpcConn, err
}

func PushSessionUserTokenExpired() {
	conn, err := NewNotificationManagerGrpc()
	if err != nil {
		return
	}

	sessionNotificationServer := rpc.NewSessionServiceClient(conn)
	res, err := sessionNotificationServer.RevokeUserPlatformTokenSessionDevice(context.Background(), &rpc.RequestRevokeUserPlatformTokenSessionDevice{
		PlatformKey: "testingvoucher",
		UserId:      1917,
		DeviceId:    "06dd3f8a1dbebdd0",
	})

	if err != nil {
		log.Fatal(err)
		return
	}
	if res.Code != http.StatusOK {
		log.Fatal(res.Message)
		return
	}

	fmt.Println("OK")
}

func main() {
	PushSessionUserTokenExpired()
}
