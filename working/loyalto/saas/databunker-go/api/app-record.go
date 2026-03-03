package api

import (
	"databunker-go/types"
	"databunker-go/utils"
	"fmt"
	"net/http"
)

type AppRecordAPI struct {
	base *BaseAPI
}

func NewAppRecordAPI(base *BaseAPI) *AppRecordAPI {
	return &AppRecordAPI{
		base: base,
	}
}

// Create creates a new user app record.
//
// It takes 3 parameters of string:
//
//	method: one of ['token', 'login', 'email', 'phone', 'custom'],
//	identity: represents value based on @method,
//	appname: represents unique scope of its data,
//
// and 1 parameter of map[string]interface{}:
//
//	req: This will be the data of app record
//
// It returns app record response and error if request failed
//
//	app record response : &types.AppRecordResponse{
//							Status string -> "ok",
//							Token  string -> "4bf97756-f83d-ec2b-e5bd-6c4407e9a34e"
//						  }
func (a *AppRecordAPI) Create(method, identity, appname string, req map[string]interface{}) (*types.AppRecordResponse, error) {
	if err := utils.ValidateMethodAppRecord(method); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("/v1/userapp/%s/%s/%s", method, identity, appname)

	var result types.AppRecordResponse
	if err := a.base.makeRequest(http.MethodPost, url, req, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Get gets detail a user app record.
//
// It takes 3 parameters of string:
//
//	method: one of ['token', 'login', 'email', 'phone', 'custom'],
//	identity: represents value based on @method,
//	appname: represents unique scope of its data,
//
// It returns app record data and error if request failed
//
//	app record data : map[string]interface{}{
//						"key1": value1,
//						"key2": value2,
//						...
//					  }
func (a *AppRecordAPI) Get(method, identity, appname string) (map[string]interface{}, error) {
	if err := utils.ValidateMethodAppRecord(method); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("/v1/userapp/%s/%s/%s", method, identity, appname)

	var result types.AppRecordResponse
	if err := a.base.makeRequest(http.MethodGet, url, nil, &result); err != nil {
		return nil, err
	}

	return result.Data, nil
}

// Update updates data user app record
//
// It takes 3 parameters of string:
//
//	method: one of ['token', 'login', 'email', 'phone', 'custom'],
//	identity: represents value based on @method,
//	appname: represents unique scope of its data,
//
// and 1 parameter of map[string]interface{}:
//
//	req: This will be the data of app record
//
// It returns app record response and error if request failed
//
//	app record response : &types.AppRecordResponse{
//							Status string -> "ok",
//							Token  string -> "4bf97756-f83d-ec2b-e5bd-6c4407e9a34e"
//						  }
func (a *AppRecordAPI) Update(method, identity, appname string, req map[string]interface{}) (*types.AppRecordResponse, error) {
	if err := utils.ValidateMethodAppRecord(method); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("/v1/userapp/%s/%s/%s", method, identity, appname)

	var result types.AppRecordResponse
	if err := a.base.makeRequest(http.MethodPut, url, req, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Delete detetes data user app record
//
// It takes 3 parameters of string:
//
//	method: one of ['token', 'login', 'email', 'phone', 'custom'],
//	identity: represents value based on @method,
//	appname: represents unique scope of its data,
//
// It returns app record response and error if request failed
//
//	app record response : &types.AppRecordResponse{
//							Status string -> "ok",
//							Token  string -> "4bf97756-f83d-ec2b-e5bd-6c4407e9a34e"
//						  }
func (a *AppRecordAPI) Delete(method, identity, appname string) (*types.AppRecordResponse, error) {
	if err := utils.ValidateMethodAppRecord(method); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("/v1/userapp/%s/%s/%s", method, identity, appname)

	var result types.AppRecordResponse
	if err := a.base.makeRequest(http.MethodDelete, url, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
