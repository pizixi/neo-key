package common

import (
	"fmt"
	"reflect"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type APIResponse struct {
	Code    int            `json:"code"`
	Message string         `json:"message"`
	Data    any            `json:"data,omitempty"`
	Params  map[string]any `json:"params,omitempty"`
}

func Success(data any) APIResponse {
	return APIResponse{Code: 0, Message: "Success", Data: normalizeJSONValue(data)}
}

func SuccessMessage(message string, data any) APIResponse {
	return APIResponse{Code: 0, Message: message, Data: normalizeJSONValue(data)}
}

func ErrorResponse(code int, message string, params map[string]any) APIResponse {
	return APIResponse{Code: code, Message: message, Params: normalizeJSONMap(params)}
}

func normalizeJSONMap(data map[string]any) map[string]any {
	if data == nil {
		return nil
	}

	result := make(map[string]any, len(data))
	for key, value := range data {
		result[key] = normalizeJSONValue(value)
	}
	return result
}

func normalizeJSONValue(value any) any {
	switch v := value.(type) {
	case nil:
		return nil
	case uuid.UUID:
		return v.String()
	case *uuid.UUID:
		if v == nil {
			return nil
		}
		return v.String()
	case decimal.Decimal:
		normalized, _ := v.Float64()
		return normalized
	case PageResult:
		return PageResult{
			List:       normalizeJSONValue(v.List),
			Pagination: v.Pagination,
		}
	case []any:
		result := make([]any, len(v))
		for i, item := range v {
			result[i] = normalizeJSONValue(item)
		}
		return result
	case map[string]any:
		return normalizeJSONMap(v)
	}

	rv := reflect.ValueOf(value)
	if !rv.IsValid() {
		return nil
	}

	switch rv.Kind() {
	case reflect.Map:
		result := make(map[string]any, rv.Len())
		for _, key := range rv.MapKeys() {
			result[fmt.Sprint(key.Interface())] = normalizeJSONValue(rv.MapIndex(key).Interface())
		}
		return result
	case reflect.Slice, reflect.Array:
		result := make([]any, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			result[i] = normalizeJSONValue(rv.Index(i).Interface())
		}
		return result
	default:
		return value
	}
}
