package main

import (
	"test-voucher-rabbit/testcase"

	"github.com/joho/godotenv"
)

// type RequestVoucherInternal struct {
// 	TicketId      string                 `json:"TicketId"`
// 	CommandAction string                 `json:"CommandAction"`
// 	MemberId      int64                  `json:"MemberId"`
// 	ClientId      int64                  `json:"ClientId"`
// 	Data          map[string]interface{} `json:"Data"`
// }

// type RequestBuyOrCancelVoucher struct { // Buy or cancel buy
// 	VoucherCode             string  `json:"VoucherCode"`
// 	Quantity                int64   `json:"Quantity"`
// 	PriceAmountAccumulation float64 `json:"PriceAmountAccumulation"`
// }

// type ResponseBuyOrCancelVoucher struct {
// 	VoucherNo                      []string `json:"VoucherNo"`
// 	VoucherName                    string   `json:"VoucherName"`
// 	AmountPriceVoucher             float64  `json:"AmountPriceVoucher"`
// 	AmountPriceVoucherAccumulation float64  `json:"AmountPriceVoucherAccumulation"`
// 	VoucherType                    int32    `json:"VoucherType"`
// 	VoucherDiscountType            int32    `json:"VoucherDiscountType"`
// 	VoucherDiscountValue           float64  `json:"VoucherDiscountValue"`
// 	Quantity                       int64    `json:"Quantity"`
// 	CommandAction                  string   `json:"CommandAction"`
// 	TicketId                       string   `json:"TicketId"`
// }

// type RequestRedeemVoucherValidation struct {
// 	MerchantId       int64   `json:"MerchantId"`
// 	QrisCode         string  `json:"QrisCode"`
// 	VoucherType      int32   `json:"VoucherType"`
// 	VoucherCode      string  `json:"VoucherCode"`
// 	TotalTransaction float64 `json:"TotalTransaction"`
// }

// type RequestRedeemOrCancelVoucher struct { // Redeem or cancel redeem
// 	MerchantId       int64   `json:"MerchantId"`
// 	QrisCode         string  `json:"QrisCode"`
// 	VoucherType      int32   `json:"VoucherType"`
// 	VoucherCode      string  `json:"VoucherCode"`
// 	TotalTransaction float64 `json:"TotalTransaction"`
// }

// type ResponseRedeemOrCancelVoucher struct {
// 	VoucherNo            string  `json:"VoucherNo"`
// 	VoucherName          string  `json:"VoucherName"`
// 	VoucherCode          string  `json:"VoucherCode"`
// 	VoucherType          int32   `json:"VoucherType"`
// 	VoucherDiscountType  int32   `json:"VoucherDiscountType"`
// 	VoucherDiscountValue string  `json:"VoucherDiscountValue"`
// 	UsedAmount           float64 `json:"UsedAmount"`
// 	CommandAction        string  `json:"CommandAction"`
// 	TicketId             string  `json:"TicketId"`
// }

func main() {

	err := godotenv.Load()
	if err != nil {
		panic("error when initialize godotenv : " + err.Error())
	}

	// testcase.BuyVoucherRequest()
	// testcase.CancelBuyVoucherRequest()
	testcase.RedeemVoucherValidation()
	// testcase.RedeemVoucher()
	// testcase.CancelRedeemVoucher()

	go testcase.NewQoinRmq().StartConsumerInternal()
	forever := make(chan bool)
	<-forever
}
