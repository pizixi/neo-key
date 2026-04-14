package common

import "net/http"

type BusinessError struct {
	Code       int
	Message    string
	HTTPStatus int
	Params     map[string]any
}

func (e *BusinessError) Error() string {
	return e.Message
}

func NewError(code int, message string) *BusinessError {
	return &BusinessError{Code: code, Message: message, HTTPStatus: http.StatusBadRequest}
}

func NewHTTPError(code int, message string, httpStatus int) *BusinessError {
	return &BusinessError{Code: code, Message: message, HTTPStatus: httpStatus}
}

func NewErrorWithParams(code int, message string, params map[string]any) *BusinessError {
	return &BusinessError{Code: code, Message: message, HTTPStatus: http.StatusBadRequest, Params: params}
}
