package libs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

type NtfyMessage struct {
	Type    string
	Message string
	Url     string
}

func SendNotifcation(message *NtfyMessage) {
	token := os.Getenv("NTFY_TOKEN")
	host := os.Getenv("NTFY_HOST")
	topic := os.Getenv("NTFY_RECONCILE_TOPIC")
	title := os.Getenv("NTFY_RECONCILE_TITLE")
	url := fmt.Sprintf("%v%v", host, topic)

	// jsonMsg, _ := json.Marshal(message)

	buf := new(bytes.Buffer)
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(message)
	jsonMsgStr := string(buf.String())

	req, _ := http.NewRequest("POST", url,
		strings.NewReader(jsonMsgStr))
	req.Header.Set("Title", title)
	req.Header.Set("Priority", "default")
	req.Header.Set("Tags", "heavy_check_mark")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	result, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println(err.Error())
	}
	fmt.Println(result)
}
