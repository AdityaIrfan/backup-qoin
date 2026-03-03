package libs

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"

	"github.com/gorilla/websocket"
)

var WsConn *websocket.Conn

type KrakenDMessages struct {
	Url     string         `json:"url"`
	Session KrakenDSession `json:"session,omitempty"`
	Body    string         `json:"body"`
	Event   string         `json:"event"`
}

type KrakenDSession struct {
	Token            string `json:"Token,omitempty"`
	Key              string `json:"Key,omitempty"`
	ClientIp         string `json:"client_ip,omitempty"`
	Header_Token     string `json:"header_Token,omitempty"`
	Header_Signature string `json:"header_Signature,omitempty"`
	Signature        string `json:"Signature,omitempty"`
	Uuid             string `json:"uuid,omitempty"`
	ClientId         string `json:"ClientId,omitempty"`
}

type WsMessage struct {
	Type      string
	Message   string
	Url       string
	Token     string
	Signature string `json:"Signature,omitempty"`
	Date      string
}

var Upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin:     func(r *http.Request) bool { return true },
	Subprotocols:    []string{"OK"},
}

func PublishNotificationToWS(message *WsMessage, clientId int64) error {
	path := fmt.Sprintf("/ws/reconcile/publish/%v", clientId)
	scheme := os.Getenv("SCHEME_NOTIFICATION_WS")
	u := url.URL{Scheme: scheme, Host: os.Getenv("HOST_NOTIFICATION_WS"), Path: path}
	fmt.Println("url:", u.String())

	clientIdStr := strconv.Itoa((int(clientId)))
	clientIdBase64 := base64.StdEncoding.EncodeToString([]byte(clientIdStr))

	// requestHeader := http.Header{}
	// requestHeader["Token"] = "Bearer eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJDbGllbnRJZCI6MTk2LCJFbWFpbCI6ImVyd2luZGV2QHlvcG1haWwuY29tIiwiRXhwaXJlZCI6IjIwMjQtMTItMDkgMTI6NDQ6MTciLCJGdWxsbmFtZSI6IkVyd2luIFdlYiBDbGllbnQiLCJNZXJjaGFudElkIjowLCJQaG9uZSI6IjYyODk2MTYyMzcxMjMiLCJSb2xlIjoiQ2xpZW50cyBRb2luIFNlcnZpY2VzIiwiUm9sZVR5cGUiOiJjbGllbnRzIiwiU291cmNlIjoid2ViIiwiVXNlcklkIjo0ODMsIlVzZXJuYW1lIjoiZXJ3aW53ZWJjbGllbnQifQ.dmF1bHQ6djE6T3VMZTRHTWNmRkoxVjBnMDd0R2hIK05Pb0tHZFhkeDZvRHE0YVBvanpTakQwSzBuUDJyanIyWUJPeDNsSjMxVFUyRlJYTDJCTll5VTVPNDdkYkJxWW5aeWloM2hYN2d0REtwSW5PcTZkREs5OERPODZ6bnN5cmFlMlhQQ2ZRRi9ub04yVHpmTkZjdk80Um0rNkRya0IrRU5uZUpiQVVJMkhoMWVkR1lmNnZrTWtVZnlyRkxreXVKL2o4TnF4YXNUWklobDRXOEN3cmFZY1ZLcm05QlB1b3VROEN3eUxkeGtyVlZEMUY5R2Y5REhWZEdEUy9QMGhIeXAzb1lKUTd4L2xUTlFWRzdnOUZaSDdUTy9Vc1FGR1NXTkNHVWthZDBhWnVLc2NEcHQrc29EdE5NdXovL3ZNWWV5SlpHNmxRekZJUFVxNHZkNk1QQ0xzQm9HbzdLblBnPT0"
	// requestHeader.Header.Set("Token")
	// requestHeader.Header.Set("Signature", clientIdBase64)

	req := http.Request{}
	req.Header = http.Header{
		// "Token":     {"Bearer eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJDbGllbnRJZCI6MTk2LCJFbWFpbCI6ImVyd2luZGV2QHlvcG1haWwuY29tIiwiRXhwaXJlZCI6IjIwMjQtMTItMDkgMTI6NDQ6MTciLCJGdWxsbmFtZSI6IkVyd2luIFdlYiBDbGllbnQiLCJNZXJjaGFudElkIjowLCJQaG9uZSI6IjYyODk2MTYyMzcxMjMiLCJSb2xlIjoiQ2xpZW50cyBRb2luIFNlcnZpY2VzIiwiUm9sZVR5cGUiOiJjbGllbnRzIiwiU291cmNlIjoid2ViIiwiVXNlcklkIjo0ODMsIlVzZXJuYW1lIjoiZXJ3aW53ZWJjbGllbnQifQ.dmF1bHQ6djE6T3VMZTRHTWNmRkoxVjBnMDd0R2hIK05Pb0tHZFhkeDZvRHE0YVBvanpTakQwSzBuUDJyanIyWUJPeDNsSjMxVFUyRlJYTDJCTll5VTVPNDdkYkJxWW5aeWloM2hYN2d0REtwSW5PcTZkREs5OERPODZ6bnN5cmFlMlhQQ2ZRRi9ub04yVHpmTkZjdk80Um0rNkRya0IrRU5uZUpiQVVJMkhoMWVkR1lmNnZrTWtVZnlyRkxreXVKL2o4TnF4YXNUWklobDRXOEN3cmFZY1ZLcm05QlB1b3VROEN3eUxkeGtyVlZEMUY5R2Y5REhWZEdEUy9QMGhIeXAzb1lKUTd4L2xUTlFWRzdnOUZaSDdUTy9Vc1FGR1NXTkNHVWthZDBhWnVLc2NEcHQrc29EdE5NdXovL3ZNWWV5SlpHNmxRekZJUFVxNHZkNk1QQ0xzQm9HbzdLblBnPT0"},
		"Signature": {clientIdBase64},
	}

	c, _, err := websocket.DefaultDialer.Dial(u.String(), req.Header)
	if err != nil {
		log.Fatal("dial:", err)
	}
	defer c.Close()

	WsConn = c

	message.Signature = clientIdBase64
	fmt.Println(message)
	data, err := json.Marshal(message)
	if err != nil {
		log.Println(err)
		return err
	}
	base64Data := base64.StdEncoding.EncodeToString(data)
	newMessageKrakenD := KrakenDMessages{
		Url:  fmt.Sprintf("/ws/reconcile/%v", clientId),
		Body: base64Data,
		Session: KrakenDSession{
			Header_Signature: clientIdBase64,
			Signature:        clientIdBase64,
			ClientId:         strconv.Itoa(int(clientId)),
		},
	}

	err = WsConn.WriteJSON(newMessageKrakenD)
	if err != nil {
		log.Println(err)
		return err
	}

	log.Println("new message has been sent")
	return nil
}

// func PublishInitialConnectionMessage(message WsMessage, krakenD KrakenDMessages) {
// 	data, err := json.Marshal(message)
// 	if err != nil {
// 		log.Println(err)
// 	}

// 	base64Data := base64.StdEncoding.EncodeToString(data)
// 	krakenD.Body = base64Data

// 	if WsConn == nil {
// 		log.Println("connection not found")
// 	}

// 	log.Println("publish message : ", krakenD)

// 	err = WsConn.WriteJSON(krakenD)
// 	if err != nil {
// 		log.Println(err)
// 	}
// }

// func PublishError(krakenD KrakenDMessages, res WsMessage) {
// 	var conn *websocket.Conn

// 	conn = WsConn

// 	data, err := json.Marshal(res)
// 	if err != nil {
// 		log.Println(err)
// 	}

// 	base64Data := base64.StdEncoding.EncodeToString(data)
// 	krakenD.Body = base64Data

// 	log.Println("publish error: ", krakenD)
// 	err = conn.WriteJSON(krakenD)
// 	if err != nil {
// 		log.Println(err)
// 	}
// }
