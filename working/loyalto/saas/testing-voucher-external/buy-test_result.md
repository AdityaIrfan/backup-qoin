# API Test Report: BUY-VOUCHER

**Date:** 2026-01-15T11:38:52.437

---

## Test Summary

| Metric | Value |
|--------|-------|
| Action | buy-voucher |
| TicketId | 3132342d31-d2f0ff9b-ad36-4c6c-b69b-5417e3d0c187 |
| Idempotency-Key | a27125ba716d63226736d7de8c355e3a |
| API IN Status | success |
| API OUT Status | FAILED |
| Test Result | ❌ FAILED |

## API IN Request

### Request

```json
{
  "Action": "buy-voucher",
  "Data": {
    "Quantity": 1,
    "UserType": "phone",
    "UserValue": "62813316774123",
    "VoucherCode": "X1M2X-Y92GM"
  },
  "Resource": "data",
  "ResourceId": "data",
  "ResourceType": "data",
  "Subject": "master",
  "SubjectIdentifier": "engine",
  "SubjectType": "voucher"
}
```

### Response

```json
{
  "TicketId": "3132342d31-d2f0ff9b-ad36-4c6c-b69b-5417e3d0c187",
  "Subject": "master",
  "SubjectType": "voucher",
  "SubjectIdentifier": "engine",
  "Action": "buy-voucher",
  "ResourceType": "data",
  "Resource": "data",
  "ResourceId": "data",
  "Result": null,
  "Status": "success",
  "Message": "Success request on process",
  "StatusCode": 200
}
```

## API OUT Request

### Request

```json
{
  "Subject": "master",
  "SubjectIdentifier": "engine",
  "SubjectType": "voucher",
  "TicketId": "3132342d31-d2f0ff9b-ad36-4c6c-b69b-5417e3d0c187"
}
```

### Response

```json
{
  "TicketId": "3132342d31-d2f0ff9b-ad36-4c6c-b69b-5417e3d0c187",
  "Subject": "master",
  "SubjectType": "voucher",
  "SubjectIdentifier": "engine",
  "Action": "buy-voucher",
  "ResourceType": "data",
  "Resource": "data",
  "ResourceId": "data",
  "Result": null,
  "Status": "FAILED",
  "Message": "failed to buy voucher",
  "StatusCode": 422
}
```

## Curl Commands

### API IN

```bash
curl -X POST "https://staging-saas-apipg.qoin.id/saas/requestin" \
  -H "Api-key: c2lnbmF0dXJlX2NyZWF0ZQ==-eyJjbGllbnRfaWQiOiIxMjQiLCJjbGllbnRfbmFtZSI6IlFvaW4gVGVzdGVycyIsImNsaWVudF9zZWNyZXQiOiJRVFMiLCJjcmVhdGVkX2F0IjoiMjAyNC0wMi0wMiAxMTo0MDoyMyArMDcwMCBXSUIiLCJtZW1iZXJfaWQiOiIwIiwidXNlcl9pZCI6IjI4NyJ9-fe2b3db7cd6bbe13a3800c635a8e97b238af5cddfb9bdf23d5c4bad266cbf2e7" \
  -H "Idempotency-Key: a27125ba716d63226736d7de8c355e3a" \
  -H "Content-Type: application/json" \
  -d '{
    "Action": "buy-voucher",
    "Data": {
      "Quantity": 1,
      "UserType": "phone",
      "UserValue": "62813316774123",
      "VoucherCode": "X1M2X-Y92GM"
    },
    "Resource": "data",
    "ResourceId": "data",
    "ResourceType": "data",
    "Subject": "master",
    "SubjectIdentifier": "engine",
    "SubjectType": "voucher"
  }'
```

### API OUT

```bash
curl -X POST "https://staging-saas-apipg.qoin.id/saas/requestout" \
  -H "Api-key: c2lnbmF0dXJlX2NyZWF0ZQ==-eyJjbGllbnRfaWQiOiIxMjQiLCJjbGllbnRfbmFtZSI6IlFvaW4gVGVzdGVycyIsImNsaWVudF9zZWNyZXQiOiJRVFMiLCJjcmVhdGVkX2F0IjoiMjAyNC0wMi0wMiAxMTo0MDoyMyArMDcwMCBXSUIiLCJtZW1iZXJfaWQiOiIwIiwidXNlcl9pZCI6IjI4NyJ9-fe2b3db7cd6bbe13a3800c635a8e97b238af5cddfb9bdf23d5c4bad266cbf2e7" \
  -H "Content-Type: application/json" \
  -d '{
    "Subject": "master",
    "SubjectIdentifier": "engine",
    "SubjectType": "voucher",
    "TicketId": "3132342d31-d2f0ff9b-ad36-4c6c-b69b-5417e3d0c187"
  }'
```

## Result Analysis

Transaction failed: 
