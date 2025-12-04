package util

import (
	"encoding/json"
	"fmt"
	"reflect"
)

// CommonError 微信返回的通用错误 json
type CommonError struct {
	apiName string
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (c *CommonError) Error() string {
	return fmt.Sprintf("%s Error , errcode=%s , errmsg=%s", c.apiName, c.Code, c.Message)
}

// NewCommonError 新建 CommonError 错误，对于无 errcode 和 errmsg 的返回也可以返回该通用错误
func NewCommonError(apiName string, code string, msg string) *CommonError {
	return &CommonError{
		apiName: apiName,
		Code:    code,
		Message: msg,
	}
}

// DecodeWithCommonError 将返回值按照 CommonError 解析
func DecodeWithCommonError(response []byte, apiName string) (err error) {
	var commError CommonError
	err = json.Unmarshal(response, &commError)
	if err != nil {
		return
	}
	commError.apiName = apiName
	if commError.Code != "200" {
		return &commError
	}
	return nil
}

// DecodeWithError 将返回值按照解析
func DecodeWithError(response []byte, obj interface{}, apiName string) error {
	err := json.Unmarshal(response, obj)
	if err != nil {
		return fmt.Errorf("json Unmarshal Error, err=%v", err)
	}
	responseObj := reflect.ValueOf(obj)
	if !responseObj.IsValid() {
		return fmt.Errorf("obj is invalid")
	}
	commonError := responseObj.Elem().FieldByName("CommonError")
	if !commonError.IsValid() || commonError.Kind() != reflect.Struct {
		return fmt.Errorf("commonError is invalid or not struct")
	}
	errCode := commonError.FieldByName("Code")
	errMsg := commonError.FieldByName("Message")
	if !errCode.IsValid() || !errMsg.IsValid() {
		return fmt.Errorf("code or message is invalid")
	}
	if errCode.String() != "200" {
		return &CommonError{
			apiName: apiName,
			Code:    errCode.String(),
			Message: errMsg.String(),
		}
	}
	return nil
}

// HandleFileResponse 通用处理微信等接口返回：有时 JSON 错误，有时文件内容
func HandleFileResponse(response []byte, apiName string) ([]byte, error) {
	var commErr CommonError
	if err := json.Unmarshal(response, &commErr); err == nil {
		// 能解析成 JSON，判断是否为错误
		if commErr.Code != "200" {
			commErr.apiName = apiName
			return nil, &commErr
		}
		// 能解析成 JSON 且没错误码，极少情况（比如返回的业务数据是 JSON 但无 errcode 字段），可根据需要调整
	}
	// 不能解析成 JSON，或没错误码，直接返回原始内容
	return response, nil
}
