package utils

import (
	"encoding/json"
	"fmt"
)

// PrintPrettyStruct prints data beautifully :).
// It takes 1 parameter of interface, it should be between struct or map.
func PrintPrettyStruct(data interface{}) {
	b, err := json.MarshalIndent(data, "", "  ") // Indent with two spaces
	if err != nil {
		fmt.Println("Error marshalling JSON:", err)
		return
	}
	fmt.Println(string(b))
}
