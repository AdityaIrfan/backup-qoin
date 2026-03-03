package testcase

type requestVoucherInternal struct {
	TicketId      string      `json:"TicketId"`
	CommandAction string      `json:"CommandAction"`
	MemberId      int64       `json:"MemberId"`
	ClientId      int64       `json:"ClientId"`
	MerchantCode  string      `json:"MerchantCode"`
	Data          interface{} `json:"Data"`
}

type internalResponse struct {
	TicketId      string      `json:"TicketId"`
	CommandAction string      `json:"CommandAction"`
	MemberId      int64       `json:"MemberId"`
	ClientId      int64       `json:"ClientId"`
	MerchantId    int64       `json:"MerchantId"`
	StatusCode    int         `json:"StatusCode"`
	Status        string      `json:"Status"`
	StatusMessage string      `json:"StatusMessage"`
	Data          interface{} `json:"Data"`
}
