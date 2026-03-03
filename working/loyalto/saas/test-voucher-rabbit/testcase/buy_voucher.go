package testcase

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type requestBuyOrCancelVoucher struct { // Buy or cancel buy
	VoucherCode             string  `json:"VoucherCode"`
	Quantity                int64   `json:"Quantity"`
	PriceAmountAccumulation float64 `json:"PriceAmountAccumulation"`
}

type responseBuyOrCancelVoucher struct {
	VoucherNo                      []string `json:"VoucherNo"`
	VoucherName                    string   `json:"VoucherName"`
	AmountPriceVoucher             float64  `json:"AmountPriceVoucher"`
	AmountPriceVoucherAccumulation float64  `json:"AmountPriceVoucherAccumulation"`
	VoucherType                    int32    `json:"VoucherType"`
	VoucherDiscountType            int32    `json:"VoucherDiscountType"`
	VoucherDiscountValue           float64  `json:"VoucherDiscountValue"`
	Quantity                       int64    `json:"Quantity"`
}

type testCaseBuyVoucher struct {
	Name     string
	Base     requestVoucherInternal
	Data     requestBuyOrCancelVoucher
	Expected internalResponse
}

var cacheBuyVoucher = map[string]testCaseBuyVoucher{}

func BuyVoucherRequest() {
	commandAction := "buy_voucher"
	validClientId := 118
	validMemberId := 2482
	validVoucherCode := "GEN01-TEST1"
	pricePerVoucher := 100000

	testCase := []testCaseBuyVoucher{
		// {
		// 	Name: "do not have permission for buy voucher due to no member found by wrong member id",
		// 	Base: requestVoucherInternal{
		// 		CommandAction: commandAction,
		// 		MemberId:      1231312321323,
		// 		ClientId:      118,
		// 	},
		// 	Data: requestBuyOrCancelVoucher{
		// 		VoucherCode:             voucherCode,
		// 		Quantity:                1,
		// 		PriceAmountAccumulation: 1000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusForbidden,
		// 		Status:        "FAILED",
		// 		StatusMessage: "you don't have permission for this access",
		// 	},
		// },
		// {
		// 	Name: "do not have permission for buy voucher due to no member found by wrong client id",
		// 	Base: requestVoucherInternal{
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      112,
		// 	},
		// 	Data: requestBuyOrCancelVoucher{
		// 		VoucherCode:             voucherCode,
		// 		Quantity:                1,
		// 		PriceAmountAccumulation: 1000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusForbidden,
		// 		Status:        "FAILED",
		// 		StatusMessage: "you don't have permission for this access",
		// 	},
		// },
		// {
		// 	Name: "voucher not found",
		// 	Base: requestVoucherInternal{
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 	},
		// 	Data: requestBuyOrCancelVoucher{
		// 		VoucherCode:             "dkanednasknda9uad9jaek",
		// 		Quantity:                1,
		// 		PriceAmountAccumulation: 1000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusNotFound,
		// 		Status:        "FAILED",
		// 		StatusMessage: "voucher not found",
		// 	},
		// },
		// {
		// 	Name: "voucher has not been published",
		// 	Base: requestVoucherInternal{
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 	},
		// 	Data: requestBuyOrCancelVoucher{
		// 		VoucherCode:             validVoucherCode,
		// 		Quantity:                1,
		// 		PriceAmountAccumulation: float64(1 * pricePerVoucher),
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusBadRequest,
		// 		Status:        "FAILED",
		// 		StatusMessage: "voucher has not been published",
		// 	},
		// },
		// {
		// 	Name: "invalid voucher price",
		// 	Base: requestVoucherInternal{
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 	},
		// 	Data: requestBuyOrCancelVoucher{
		// 		VoucherCode:             validVoucherCode,
		// 		Quantity:                1,
		// 		PriceAmountAccumulation: 10001,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusBadRequest,
		// 		Status:        "FAILED",
		// 		StatusMessage: "invalid price",
		// 	},
		// },
		// {
		// 	Name: "quantity exceeds voucher stock [0 voucher left]",
		// 	Base: requestVoucherInternal{
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 	},
		// 	Data: requestBuyOrCancelVoucher{
		// 		VoucherCode:             validVoucherCode,
		// 		Quantity:                1,
		// 		PriceAmountAccumulation: 10000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusBadRequest,
		// 		Status:        "FAILED",
		// 		StatusMessage: "sorry, we only have 0 voucher left",
		// 	},
		// },
		// {
		// 	Name: "quantity exceeds voucher stock [1 voucher left]",
		// 	Base: requestVoucherInternal{
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 	},
		// 	Data: requestBuyOrCancelVoucher{
		// 		VoucherCode:             validVoucherCode,
		// 		Quantity:                2,
		// 		PriceAmountAccumulation: 20000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusBadRequest,
		// 		Status:        "FAILED",
		// 		StatusMessage: "sorry, we only have 1 voucher left",
		// 	},
		// },
		// {
		// 	Name: "quantity exceeds voucher stock [2 vouchers left]",
		// 	Base: requestVoucherInternal{
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 	},
		// 	Data: requestBuyOrCancelVoucher{
		// 		VoucherCode:             validVoucherCode,
		// 		Quantity:                3,
		// 		PriceAmountAccumulation: 30000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusBadRequest,
		// 		Status:        "FAILED",
		// 		StatusMessage: "sorry, we only have 2 vouchers left",
		// 	},
		// },
		// {
		// 	Name: "success create 1 voucher",
		// 	Base: requestVoucherInternal{
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 	},
		// 	Data: requestBuyOrCancelVoucher{
		// 		VoucherCode:             validVoucherCode,
		// 		Quantity:                1,
		// 		PriceAmountAccumulation: float64(1 * pricePerVoucher),
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusBadRequest,
		// 		Status:        "SUCCESS",
		// 		StatusMessage: "success buy voucher",
		// 	},
		// },
		{
			Name: "success create 2 voucher",
			Base: requestVoucherInternal{
				CommandAction: commandAction,
				MemberId:      int64(validMemberId),
				ClientId:      int64(validClientId),
			},
			Data: requestBuyOrCancelVoucher{
				VoucherCode:             validVoucherCode,
				Quantity:                2,
				PriceAmountAccumulation: float64(2 * pricePerVoucher),
			},
			Expected: internalResponse{
				StatusCode:    http.StatusOK,
				Status:        "SUCCESS",
				StatusMessage: "success buy voucher",
			},
		},
	}

	for i, tc := range testCase {
		tc.Base.TicketId = fmt.Sprintf("%d", i)
		cacheBuyVoucher[tc.Base.TicketId] = tc

		req := tc.Base
		req.Data = tc.Data

		// send to rabbitmq
		NewQoinRmq().RpcClientOnce(req)
	}
}

func CancelBuyVoucherRequest() {
	commandAction := "cancelbuy"
	validClientId := 118
	validMemberId := 1562
	validVoucherCode := "GEN01-TEST1"
	// pricePerVoucher := 100000

	testCase := []testCaseBuyVoucher{
		// {
		// 	Name: "do not have permission for buy voucher due to no member found by wrong member id",
		// 	Base: requestVoucherInternal{
		// 		CommandAction: commandAction,
		// 		MemberId:      1231312321323,
		// 		ClientId:      118,
		// 	},
		// 	Data: requestBuyOrCancelVoucher{
		// 		VoucherCode:             validVoucherCode,
		// 		Quantity:                1,
		// 		PriceAmountAccumulation: 1000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusForbidden,
		// 		Status:        "FAILED",
		// 		StatusMessage: "you don't have permission for this access",
		// 	},
		// },
		// {
		// 	Name: "do not have permission for buy voucher due to no member found by wrong client id",
		// 	Base: requestVoucherInternal{
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      112,
		// 	},
		// 	Data: requestBuyOrCancelVoucher{
		// 		VoucherCode:             validVoucherCode,
		// 		Quantity:                1,
		// 		PriceAmountAccumulation: 1000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusForbidden,
		// 		Status:        "FAILED",
		// 		StatusMessage: "you don't have permission for this access",
		// 	},
		// },
		// {
		// 	Name: "voucher not found",
		// 	Base: requestVoucherInternal{
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 	},
		// 	Data: requestBuyOrCancelVoucher{
		// 		VoucherCode:             "dkanednasknda9uad9jaek",
		// 		Quantity:                1,
		// 		PriceAmountAccumulation: 1000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusNotFound,
		// 		Status:        "FAILED",
		// 		StatusMessage: "voucher not found",
		// 	},
		// },
		// {
		// 	Name: "no voucher found to be canceled",
		// 	Base: requestVoucherInternal{
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 	},
		// 	Data: requestBuyOrCancelVoucher{
		// 		VoucherCode:             validVoucherCode,
		// 		Quantity:                1,
		// 		PriceAmountAccumulation: 1000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusBadRequest,
		// 		Status:        "FAILED",
		// 		StatusMessage: "no purchased voucher found",
		// 	},
		// },
		{
			Name: "quantity exceeds total purchased voucher that to be canceled",
			Base: requestVoucherInternal{
				CommandAction: commandAction,
				MemberId:      int64(validMemberId),
				ClientId:      int64(validClientId),
			},
			Data: requestBuyOrCancelVoucher{
				VoucherCode: validVoucherCode,
				Quantity:    10,
			},
			Expected: internalResponse{
				StatusCode:    http.StatusBadRequest,
				Status:        "FAILED",
				StatusMessage: "quantity exceeds total vouchers",
			},
		},
		{
			Name: "success cancel voucher",
			Base: requestVoucherInternal{
				CommandAction: commandAction,
				MemberId:      int64(validMemberId),
				ClientId:      int64(validClientId),
			},
			Data: requestBuyOrCancelVoucher{
				VoucherCode: validVoucherCode,
				Quantity:    10,
			},
			Expected: internalResponse{
				StatusCode:    http.StatusBadRequest,
				Status:        "FAILED",
				StatusMessage: "quantity exceeds total vouchers",
			},
		},
	}

	for i, tc := range testCase {
		tc.Base.TicketId = fmt.Sprintf("%d", i)
		cacheBuyVoucher[tc.Base.TicketId] = tc

		req := tc.Base
		req.Data = tc.Data

		// send to rabbitmq
		NewQoinRmq().RpcClientOnce(req)
	}
}

func buyVoucherOrCancelConsumer(in *internalResponse) {
	fmt.Println()

	request, ok := cacheBuyVoucher[in.TicketId]
	if !ok {
		fmt.Printf("ERROR ==> request data with ticket id %s is not found\n", in.TicketId)
	}

	fmt.Println("------ " + request.Name + " ---------")
	// compare with expected result
	if request.Expected.StatusCode != in.StatusCode {
		fmt.Printf("Expected : %d ---- Actual : %d\n", request.Expected.StatusCode, in.StatusCode)
	} else {
		fmt.Println("StatusCode [PASS]")
	}

	if request.Expected.Status != in.Status {
		fmt.Printf("Expected : %s ---- Actual : %s\n", request.Expected.Status, in.Status)
	} else {
		fmt.Println("Status [PASS]")
	}

	if request.Expected.StatusMessage != in.StatusMessage {
		fmt.Printf("Expected : %s ---- Actual : %s\n", request.Expected.StatusMessage, in.StatusMessage)
	} else {
		fmt.Println("StatusMessage [PASS]")
	}

	if in.Data != nil {
		dataJson, _ := json.Marshal(in.Data)
		var response *responseBuyOrCancelVoucher
		json.Unmarshal(dataJson, &response)
		jsonOutput, err := json.MarshalIndent(response, "", "  ")
		if err != nil {
			log.Fatal("error marshal indent : ", err.Error())
		} else {
			fmt.Println(string(jsonOutput))
		}
	}

	fmt.Println()
	// var response *responseBuyOrCancelVoucher
	// responseDataJson, _ := json.Marshal(in.Data)
	// json.Unmarshal(responseDataJson, &response)
}
