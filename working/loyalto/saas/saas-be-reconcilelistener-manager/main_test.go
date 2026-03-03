package main_test

import (
	"errors"
	"saas-be-reconcilelistener-manager/caching"
	"saas-be-reconcilelistener-manager/libs"
	service "saas-be-reconcilelistener-manager/services"
	"testing"

	"github.com/Qoin-Digital-Indonesia/qoingohelper"
	"github.com/joho/godotenv"
)

func BenchmarkReconcileProcess(b *testing.B) {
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

	for i := 0; i < b.N; i++ {
		reconcileService.ReconcileProcess(map[string]interface{}{
			"TicketId": "50C135F2-07C4-4FD4-9286-281EED6EB2A3",
			"ClientId": float64(196),
		})
	}
}
