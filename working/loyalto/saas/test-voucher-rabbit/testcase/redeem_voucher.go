package testcase

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type requestRedeemOrCancelVoucher struct {
	QrisCode         string  `json:"QrisCode"`
	VoucherType      int32   `json:"VoucherType"`
	VoucherCode      string  `json:"VoucherCode"`
	TotalTransaction float64 `json:"TotalTransaction"`
}

type responseRedeemOrCancelVoucher struct {
	VoucherNo            string  `json:"VoucherNo"`
	VoucherName          string  `json:"VoucherName"`
	VoucherCode          string  `json:"VoucherCode"`
	VoucherType          int32   `json:"VoucherType"`
	VoucherDiscountType  int32   `json:"VoucherDiscountType"`
	VoucherDiscountValue float64 `json:"VoucherDiscountValue"`
	UsedAmount           float64 `json:"UsedAmount"`
}

type testCaseRedeemVoucher struct {
	Name     string
	Base     requestVoucherInternal
	Data     requestRedeemOrCancelVoucher
	Expected internalResponse
}

var cacheRedeemVoucher = map[string]testCaseRedeemVoucher{}

func RedeemVoucherValidation() {
	commandAction := "validate_voucher"
	qrisCode := "qris-code-here"
	validVoucherCode := "GEN01-TEST1"
	voucherType := int32(2) // QRIS
	ticketId := "asdanewdkankdnawdk"
	validMemberId := 1562
	validClientId := 118
	validMerchantCode := "SJS-S0812KJS"

	testCases := []testCaseRedeemVoucher{
		// {
		// 	Name: "do not have permission for buy voucher due to no member found by wrong member id",
		// 	Base: requestVoucherInternal{
		// 		TicketId:      ticketId,
		// 		CommandAction: commandAction,
		// 		MemberId:      1231312321323,
		// 		ClientId:      118,
		// 	},
		// 	Data: requestRedeemOrCancelVoucher{
		// 		VoucherCode:      validVoucherCode,
		// 		VoucherType:      voucherType,
		// 		QrisCode:         qrisCode,
		// 		TotalTransaction: 1000000,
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
		// 		TicketId:      ticketId,
		// 		CommandAction: commandAction,
		// 		MemberId:      1231312321323,
		// 		ClientId:      118,
		// 	},
		// 	Data: requestRedeemOrCancelVoucher{
		// 		VoucherCode:      validVoucherCode,
		// 		VoucherType:      voucherType,
		// 		QrisCode:         qrisCode,
		// 		TotalTransaction: 1000000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusForbidden,
		// 		Status:        "FAILED",
		// 		StatusMessage: "you don't have permission for this access",
		// 	},
		// },
		// {
		// 	Name: "merchant id is required due to qris transaction",
		// 	Base: requestVoucherInternal{
		// 		TicketId:      ticketId,
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 	},
		// 	Data: requestRedeemOrCancelVoucher{
		// 		VoucherCode:      validVoucherCode,
		// 		VoucherType:      voucherType,
		// 		QrisCode:         qrisCode,
		// 		TotalTransaction: 1000000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusBadRequest,
		// 		Status:        "FAILED",
		// 		StatusMessage: "MerchantId is required",
		// 	},
		// },
		// {
		// 	Name: "invalid voucher type",
		// 	Base: requestVoucherInternal{
		// 		TicketId:      ticketId,
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 	},
		// 	Data: requestRedeemOrCancelVoucher{
		// 		VoucherCode:      validVoucherCode,
		// 		QrisCode:         qrisCode,
		// 		TotalTransaction: 1000000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusBadRequest,
		// 		Status:        "FAILED",
		// 		StatusMessage: "invalid VoucherType",
		// 	},
		// },
		// {
		// 	Name: "voucher not found due to invalid voucher code",
		// 	Base: requestVoucherInternal{
		// 		TicketId:      ticketId,
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 		MerchantId:    int64(validMerchantId),
		// 	},
		// 	Data: requestRedeemOrCancelVoucher{
		// 		VoucherCode:      "asdadas",
		// 		VoucherType:      voucherType,
		// 		QrisCode:         qrisCode,
		// 		TotalTransaction: 1000000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusNotFound,
		// 		Status:        "FAILED",
		// 		StatusMessage: "voucher not found",
		// 	},
		// },
		// {
		// 	Name: "voucher not found due to invalid client id",
		// 	Base: requestVoucherInternal{
		// 		TicketId:      ticketId,
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(135),
		// 		ClientId:      int64(999),
		// 		MerchantId:    int64(validMerchantId),
		// 	},
		// 	Data: requestRedeemOrCancelVoucher{
		// 		VoucherCode:      validVoucherCode,
		// 		VoucherType:      voucherType,
		// 		QrisCode:         qrisCode,
		// 		TotalTransaction: 1000000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusNotFound,
		// 		Status:        "FAILED",
		// 		StatusMessage: "voucher not found",
		// 	},
		// },
		// {
		// 	Name: "voucher not found due to invalid merchant id",
		// 	Base: requestVoucherInternal{
		// 		TicketId:      ticketId,
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 		MerchantId:    123,
		// 	},
		// 	Data: requestRedeemOrCancelVoucher{
		// 		VoucherCode:      validVoucherCode,
		// 		VoucherType:      voucherType,
		// 		QrisCode:         qrisCode,
		// 		TotalTransaction: 1000000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusNotFound,
		// 		Status:        "FAILED",
		// 		StatusMessage: "voucher not found",
		// 	},
		// },
		// {
		// 	Name: "total transaction below the minimum price",
		// 	Base: requestVoucherInternal{
		// 		TicketId:      ticketId,
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 		MerchantId:    int64(validMerchantId),
		// 	},
		// 	Data: requestRedeemOrCancelVoucher{
		// 		VoucherCode:      validVoucherCode,
		// 		VoucherType:      voucherType,
		// 		QrisCode:         qrisCode,
		// 		TotalTransaction: 100,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusBadRequest,
		// 		Status:        "FAILED",
		// 		StatusMessage: "total transactions below the minimum price",
		// 	},
		// },
		// {
		// 	Name: "total transaction exceeds the the maximum price",
		// 	Base: requestVoucherInternal{
		// 		TicketId:      ticketId,
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 		MerchantId:    int64(validMerchantId),
		// 	},
		// 	Data: requestRedeemOrCancelVoucher{
		// 		VoucherCode:      validVoucherCode,
		// 		VoucherType:      voucherType,
		// 		QrisCode:         qrisCode,
		// 		TotalTransaction: 150000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusBadRequest,
		// 		Status:        "FAILED",
		// 		StatusMessage: "total transactions exceeds the maximum price",
		// 	},
		// },
		// {
		// 	Name: "voucher cannot be used yet",
		// 	Base: requestVoucherInternal{
		// 		TicketId:      ticketId,
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 		MerchantId:    int64(validMerchantId),
		// 	},
		// 	Data: requestRedeemOrCancelVoucher{
		// 		VoucherCode:      validVoucherCode,
		// 		VoucherType:      voucherType,
		// 		QrisCode:         qrisCode,
		// 		TotalTransaction: 50000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusBadRequest,
		// 		Status:        "FAILED",
		// 		StatusMessage: "voucher cannot be used yet",
		// 	},
		// },
		// {
		// 	Name: "voucher has expired",
		// 	Base: requestVoucherInternal{
		// 		TicketId:      ticketId,
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 		MerchantId:    int64(validMerchantId),
		// 	},
		// 	Data: requestRedeemOrCancelVoucher{
		// 		VoucherCode:      validVoucherCode,
		// 		VoucherType:      voucherType,
		// 		QrisCode:         qrisCode,
		// 		TotalTransaction: 50000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusBadRequest,
		// 		Status:        "FAILED",
		// 		StatusMessage: "voucher has expired",
		// 	},
		// },
		// {
		// 	Name: "no purchased voucher found",
		// 	Base: requestVoucherInternal{
		// 		TicketId:      ticketId,
		// 		CommandAction: commandAction,
		// 		MemberId:      int64(validMemberId),
		// 		ClientId:      int64(validClientId),
		// 		MerchantId:    int64(validMerchantId),
		// 	},
		// 	Data: requestRedeemOrCancelVoucher{
		// 		VoucherCode:      validVoucherCode,
		// 		VoucherType:      voucherType,
		// 		QrisCode:         qrisCode,
		// 		TotalTransaction: 50000,
		// 	},
		// 	Expected: internalResponse{
		// 		StatusCode:    http.StatusNotFound,
		// 		Status:        "FAILED",
		// 		StatusMessage: "no purchased voucher found",
		// 	},
		// },
		{
			Name: "validation OK",
			Base: requestVoucherInternal{
				TicketId:      ticketId,
				CommandAction: commandAction,
				MemberId:      int64(validMemberId),
				ClientId:      int64(validClientId),
				MerchantCode:  validMerchantCode,
			},
			Data: requestRedeemOrCancelVoucher{
				VoucherCode:      validVoucherCode,
				VoucherType:      voucherType,
				QrisCode:         qrisCode,
				TotalTransaction: 50000,
			},
			Expected: internalResponse{
				StatusCode:    http.StatusOK,
				Status:        "SUCCESS",
				StatusMessage: "validation OK",
			},
		},
	}

	for i, tc := range testCases {
		tc.Base.TicketId = fmt.Sprintf("%s_%d", tc.Base.TicketId, i)
		cacheRedeemVoucher[tc.Base.TicketId] = tc

		req := tc.Base
		req.Data = tc.Data

		// send to rabbitmq
		NewQoinRmq().RpcClientOnce(req)
	}
}

func RedeemVoucher() {
	commandAction := "redeem_voucher"
	qrisCode := "qris-code-here"
	validVoucherCode := "GEN01-TEST1"
	voucherType := int32(2) // QRIS
	ticketId := fmt.Sprintf("%d", time.Now().Unix())
	validMemberId := 2482
	validClientId := 118
	// validMerchantId := 243

	// because of redeem voucher has the same process with redeem voucher validation
	// except changing status to be redeeem and insert some fields,
	// so there are no more test case except success in redeem voucher
	testCases := []testCaseRedeemVoucher{
		{
			Name: "success redeem voucher",
			Base: requestVoucherInternal{
				TicketId:      ticketId,
				CommandAction: commandAction,
				MemberId:      int64(validMemberId),
				ClientId:      int64(validClientId),
				// MerchantId:    int64(validMerchantId),
			},
			Data: requestRedeemOrCancelVoucher{
				VoucherCode:      validVoucherCode,
				VoucherType:      voucherType,
				QrisCode:         qrisCode,
				TotalTransaction: 50000,
			},
			Expected: internalResponse{
				StatusCode:    http.StatusOK,
				Status:        "SUCCESS",
				StatusMessage: "success redeem voucher",
			},
		},
	}

	for i, tc := range testCases {
		tc.Base.TicketId = fmt.Sprintf("%d", i)
		cacheRedeemVoucher[tc.Base.TicketId] = tc

		req := tc.Base
		req.Data = tc.Data

		// send to rabbitmq
		NewQoinRmq().RpcClientOnce(req)
	}
}

func CancelRedeemVoucher() {
	commandAction := "cancelredeem"
	qrisCode := "qris-code-here"
	validVoucherCode := "GEN01-TEST1"
	voucherType := int32(2) // QRIS
	ticketId := fmt.Sprintf("%d", time.Now().Unix())
	validMemberId := 1562
	validClientId := 118
	// validMerchantId := 243

	// because of cancel redeem voucher has the same process with redeem voucher validation
	// except changing status to be sold and insert some fields,
	// so there are no more test case except success in cancel redeem voucher
	testCases := []testCaseRedeemVoucher{
		{
			Name: "success cancel redeem voucher",
			Base: requestVoucherInternal{
				TicketId:      ticketId,
				CommandAction: commandAction,
				MemberId:      int64(validMemberId),
				ClientId:      int64(validClientId),
				// MerchantId:    int64(validMerchantId),
			},
			Data: requestRedeemOrCancelVoucher{
				VoucherCode:      validVoucherCode,
				VoucherType:      voucherType,
				QrisCode:         qrisCode,
				TotalTransaction: 50000,
			},
			Expected: internalResponse{
				StatusCode:    http.StatusOK,
				Status:        "SUCCESS",
				StatusMessage: "success cancel redeem voucher",
			},
		},
	}

	for i, tc := range testCases {
		tc.Base.TicketId = fmt.Sprintf("%d", i)
		cacheRedeemVoucher[tc.Base.TicketId] = tc

		req := tc.Base
		req.Data = tc.Data

		// send to rabbitmq
		NewQoinRmq().RpcClientOnce(req)
	}
}

func redeemVoucherOrCancelConsumer(in *internalResponse) {
	fmt.Println()

	request, ok := cacheRedeemVoucher[in.TicketId]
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
		var response *responseRedeemOrCancelVoucher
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
