package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func main() {

	http.HandleFunc("/webhook", func(w http.ResponseWriter, r *http.Request) {
		// bodyResponse := map[string]interface{}{
		// 	"msg": "success",
		// }
		bodyResponse := "success"
		res, _ := json.Marshal(bodyResponse)
		// w.Header().Set("Content-Type", "application/json")
		w.Write(res)
		w.WriteHeader(http.StatusOK)
	})

	port := "8080"
	fmt.Println("server running on " + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
