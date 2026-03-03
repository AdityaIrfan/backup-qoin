NAME: "voucher availability"

request:
{
    "VoucherCode": "X1M2X-Y92GM",
    "Quantity": 1,
    "UserType": "phone",
    "UserValue": "62813316774123"
}

expected response:
- message "quantity exceed" dengan status code 400 bad request
